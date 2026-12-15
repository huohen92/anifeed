package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/huohen92/anifeed/config"
	"golang.org/x/net/websocket"
)

type wecomBotRuntime struct {
	id          string
	channel     config.NotifyChannel
	fingerprint string
	cancel      context.CancelFunc

	connMu sync.RWMutex
	conn   *websocket.Conn

	writeMu   sync.Mutex
	pendingMu sync.Mutex
	pending   map[string]chan wecomWSFrame
}

type wecomBotIncoming struct {
	MsgID    string `json:"msgid"`
	ChatID   string `json:"chatid"`
	ChatType string `json:"chattype"`
	MsgType  string `json:"msgtype"`
	From     struct {
		UserID string `json:"userid"`
	} `json:"from"`
	Text struct {
		Content string `json:"content"`
	} `json:"text"`
	Event struct {
		EventType         string `json:"eventtype"`
		EventKey          string `json:"eventkey"`
		TemplateCardEvent struct {
			TaskID   string `json:"task_id"`
			EventKey string `json:"event_key"`
		} `json:"template_card_event"`
	} `json:"event"`
}

func (rt *wecomBotRuntime) setConn(conn *websocket.Conn) {
	rt.connMu.Lock()
	rt.conn = conn
	rt.connMu.Unlock()
}

func (rt *wecomBotRuntime) currentConn() *websocket.Conn {
	rt.connMu.RLock()
	defer rt.connMu.RUnlock()
	return rt.conn
}

func (rt *wecomBotRuntime) writeFrame(frame wecomWSFrame) error {
	conn := rt.currentConn()
	if conn == nil {
		return fmt.Errorf("企业微信机器人尚未连接")
	}
	rt.writeMu.Lock()
	defer rt.writeMu.Unlock()
	conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	return websocket.JSON.Send(conn, frame)
}

func (rt *wecomBotRuntime) resolvePending(reqID string, frame wecomWSFrame) bool {
	rt.pendingMu.Lock()
	ch, ok := rt.pending[reqID]
	if ok {
		delete(rt.pending, reqID)
	}
	rt.pendingMu.Unlock()
	if ok {
		select {
		case ch <- frame:
		default:
		}
	}
	return ok
}

func (rt *wecomBotRuntime) sendAndWait(ctx context.Context, frame wecomWSFrame, reqID string, timeout time.Duration) error {
	rt.pendingMu.Lock()
	if rt.pending == nil {
		rt.pending = make(map[string]chan wecomWSFrame)
	}
	ch := make(chan wecomWSFrame, 1)
	rt.pending[reqID] = ch
	rt.pendingMu.Unlock()
	defer func() {
		rt.pendingMu.Lock()
		delete(rt.pending, reqID)
		rt.pendingMu.Unlock()
	}()
	if err := rt.writeFrame(frame); err != nil {
		return err
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case ack := <-ch:
		if ack.ErrCode != 0 {
			return fmt.Errorf("企业微信机器人返回错误 %d: %s", ack.ErrCode, ack.ErrMsg)
		}
		return nil
	case <-timer.C:
		return fmt.Errorf("等待企业微信机器人回执超时")
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (rt *wecomBotRuntime) sendText(targets []string, text string) error {
	if len(targets) == 0 {
		return fmt.Errorf("企业微信智能机器人未配置推送目标 Chat ID")
	}
	for _, target := range targets {
		reqID := wecomWSReqID("aibot_send_msg")
		if err := rt.sendAndWait(context.Background(), wecomWSFrame{
			Cmd:     "aibot_send_msg",
			Headers: map[string]string{"req_id": reqID},
			Body: map[string]any{
				"chatid": target, "msgtype": "markdown", "markdown": map[string]string{"content": text},
			},
		}, reqID, 20*time.Second); err != nil {
			return err
		}
	}
	return nil
}

func (rt *wecomBotRuntime) replyStream(ctx context.Context, replyReqID, streamID, content string, finish bool) error {
	return rt.sendAndWait(ctx, wecomWSFrame{
		Cmd:     "aibot_respond_msg",
		Headers: map[string]string{"req_id": replyReqID},
		Body: map[string]any{
			"msgtype": "stream",
			"stream": map[string]any{
				"id": streamID, "finish": finish, "content": content,
			},
		},
	}, replyReqID, 25*time.Second)
}

func (rt *wecomBotRuntime) replyWelcome(ctx context.Context, replyReqID, content string) error {
	return rt.sendAndWait(ctx, wecomWSFrame{
		Cmd:     "aibot_respond_welcome_msg",
		Headers: map[string]string{"req_id": replyReqID},
		Body:    map[string]any{"msgtype": "text", "text": map[string]string{"content": content}},
	}, replyReqID, 15*time.Second)
}

func (rt *wecomBotRuntime) replyWelcomeCard(ctx context.Context, replyReqID, label string) error {
	return rt.sendAndWait(ctx, wecomWSFrame{
		Cmd:     "aibot_respond_welcome_msg",
		Headers: map[string]string{"req_id": replyReqID},
		Body: map[string]any{
			"msgtype": "template_card",
			"template_card": map[string]any{
				"card_type": "button_interaction",
				"task_id":   "anifeed_trigger_webhook",
				"main_title": map[string]string{
					"title": "AniFeed",
					"desc":  "手动触发 Webhook",
				},
				"button_list": []map[string]any{{"text": label, "key": "triggerwebhook", "style": 1}},
			},
		},
	}, replyReqID, 15*time.Second)
}

func (s *Server) startWeComBotSupervisor(ctx context.Context) {
	s.syncWeComBotRuntimes(ctx)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.wecomBotMu.Lock()
			for id, rt := range s.wecomBotRuntimes {
				if rt.cancel != nil {
					rt.cancel()
				}
				delete(s.wecomBotRuntimes, id)
			}
			s.wecomBotMu.Unlock()
			return
		case <-ticker.C:
			s.syncWeComBotRuntimes(ctx)
		}
	}
}

func (s *Server) syncWeComBotRuntimes(ctx context.Context) {
	cfg := s.configSnapshot()
	desired := make(map[string]config.NotifyChannel)
	if cfg != nil {
		for _, ch := range cfg.Notify.Channels {
			if !strings.EqualFold(strings.TrimSpace(ch.Type), "wecom_ws") || !ch.Enabled {
				continue
			}
			if strings.TrimSpace(ch.WeComBotID) == "" || strings.TrimSpace(ch.WeComBotSecret) == "" {
				continue
			}
			desired[ch.ID] = ch
		}
	}
	desiredFP := make(map[string]string, len(desired))
	for id, ch := range desired {
		desiredFP[id] = strings.Join([]string{
			strings.TrimSpace(ch.WeComBotID), strings.TrimSpace(ch.WeComBotSecret),
			strings.TrimSpace(ch.WeComBotWSURL), fmt.Sprintf("%t", ch.WeComUseAI),
		}, "|")
	}
	s.wecomBotMu.Lock()
	defer s.wecomBotMu.Unlock()
	for id, rt := range s.wecomBotRuntimes {
		fp, ok := desiredFP[id]
		if !ok || fp != rt.fingerprint {
			if rt.cancel != nil {
				rt.cancel()
			}
			delete(s.wecomBotRuntimes, id)
		}
	}
	for id, ch := range desired {
		if _, ok := s.wecomBotRuntimes[id]; ok {
			continue
		}
		rctx, cancel := context.WithCancel(ctx)
		rt := &wecomBotRuntime{id: id, channel: ch, fingerprint: desiredFP[id], cancel: cancel, pending: make(map[string]chan wecomWSFrame)}
		s.wecomBotRuntimes[id] = rt
		go s.runWeComBot(rctx, rt)
	}
}

func (s *Server) runWeComBot(ctx context.Context, rt *wecomBotRuntime) {
	defer func() {
		s.wecomBotMu.Lock()
		if s.wecomBotRuntimes[rt.id] == rt {
			delete(s.wecomBotRuntimes, rt.id)
		}
		s.wecomBotMu.Unlock()
	}()
	for {
		if ctx.Err() != nil {
			return
		}
		err := s.runWeComBotSession(ctx, rt)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("[wecom_ws] 机器人连接异常 channel=%s: %v", rt.channel.Name, err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func (s *Server) runWeComBotSession(ctx context.Context, rt *wecomBotRuntime) error {
	conn, err := s.wecomWSConnect(rt.channel)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Time{})
	rt.setConn(conn)
	defer func() {
		rt.setConn(nil)
		conn.Close()
	}()
	log.Printf("[wecom_ws] 机器人已连接 channel=%s", rt.channel.Name)

	frames := make(chan wecomWSFrame, 16)
	errCh := make(chan error, 1)
	go func() {
		for {
			var frame wecomWSFrame
			if err := websocket.JSON.Receive(conn, &frame); err != nil {
				select {
				case errCh <- err:
				default:
				}
				return
			}
			select {
			case frames <- frame:
			case <-ctx.Done():
				return
			}
		}
	}()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errCh:
			return err
		case frame := <-frames:
			if frame.Cmd == "aibot_msg_callback" || frame.Cmd == "aibot_event_callback" {
				go s.handleWeComBotIncoming(ctx, rt, frame)
				continue
			}
			rt.resolvePending(frame.Headers["req_id"], frame)
		case <-ticker.C:
			reqID := wecomWSReqID("ping")
			if err := rt.writeFrame(wecomWSFrame{Cmd: "ping", Headers: map[string]string{"req_id": reqID}}); err != nil {
				return err
			}
		}
	}
}

func (s *Server) handleWeComBotIncoming(ctx context.Context, rt *wecomBotRuntime, frame wecomWSFrame) {
	reqID := strings.TrimSpace(frame.Headers["req_id"])
	if reqID == "" {
		return
	}
	raw, err := json.Marshal(frame.Body)
	if err != nil {
		return
	}
	var incoming wecomBotIncoming
	if err := json.Unmarshal(raw, &incoming); err != nil {
		return
	}
	cfg := s.configSnapshot()
	if cfg == nil {
		return
	}
	channel := rt.channel
	if frame.Cmd == "aibot_event_callback" {
		log.Printf("[wecom_ws] event received channel=%s user=%s type=%s", channel.Name, incoming.From.UserID, incoming.Event.EventType)
		switch strings.ToLower(strings.TrimSpace(incoming.Event.EventType)) {
		case "enter_chat":
			if triggerWebhookReady(cfg) {
				label := triggerWebhookName(cfg)
				if len([]rune(label)) > 32 {
					label = string([]rune(label)[:32]) + "…"
				}
				if err := rt.replyWelcomeCard(ctx, reqID, label); err == nil {
					return
				}
			}
			_ = rt.replyWelcome(ctx, reqID, "AniFeed 已连接。发送 /help 查看命令。")
		case "template_card_event":
			key := strings.TrimSpace(incoming.Event.TemplateCardEvent.EventKey)
			if key == "" {
				key = strings.TrimSpace(incoming.Event.EventKey)
			}
			if key != "triggerwebhook" {
				return
			}
			target := strings.TrimSpace(incoming.ChatID)
			if target == "" {
				target = strings.TrimSpace(incoming.From.UserID)
			}
			if target == "" {
				return
			}
			message := "已手动触发 Webhook：" + triggerWebhookName(cfg)
			if !triggerWebhookReady(cfg) {
				message = "尚未启用或配置触发 Webhook"
			} else if err := s.sendTriggerTest(); err != nil {
				message = "手动触发 Webhook 失败：" + err.Error()
			}
			_ = rt.sendText([]string{target}, message)
		default:
			if strings.TrimSpace(incoming.Event.EventKey) != "" {
				message := wecomCallbackMessage{FromUserName: incoming.From.UserID, MsgType: "text", Content: strings.TrimSpace(incoming.Event.EventKey)}
				if reply, handled := s.handleBotAutoSave(cfg, channel, message.Content); handled {
					if reply != "" {
						_ = rt.replyStream(ctx, reqID, wecomWSReqID("stream"), reply, true)
					}
					return
				}
				reply, handled := s.wecomCommandReply(cfg, channel, message)
				if handled && reply != "" {
					_ = rt.replyStream(ctx, reqID, wecomWSReqID("stream"), reply, true)
				}
			}
		}
		return
	}
	log.Printf("[wecom_ws] message received channel=%s user=%s chatid=%s type=%s", channel.Name, incoming.From.UserID, incoming.ChatID, incoming.MsgType)
	message := wecomCallbackMessage{
		FromUserName: incoming.From.UserID, MsgType: incoming.MsgType,
		Content: incoming.Text.Content, MsgID: incoming.MsgID,
	}
	if strings.TrimSpace(incoming.MsgType) != "text" {
		_ = rt.replyStream(ctx, reqID, wecomWSReqID("stream"), "目前仅支持文字消息。发送 /help 查看命令。", true)
		return
	}
	if reply, handled := s.handleBotAutoSave(cfg, channel, message.Content); handled {
		if reply != "" {
			_ = rt.replyStream(ctx, reqID, wecomWSReqID("stream"), reply, true)
		}
		return
	}
	reply, handled := s.wecomCommandReply(cfg, channel, message)
	if handled {
		if reply != "" {
			_ = rt.replyStream(ctx, reqID, wecomWSReqID("stream"), reply, true)
		}
		return
	}
	if !channel.WeComUseAI {
		_ = rt.replyStream(ctx, reqID, wecomWSReqID("stream"), "AniFeed 企业微信助手\n可用命令：/id、/status、/feeds、/feed 名称、/tasks、/history、/find 关键词、/help", true)
		return
	}
	s.wecomBotAI(ctx, rt, reqID, channel, message)
}

func (s *Server) wecomBotAI(ctx context.Context, rt *wecomBotRuntime, replyReqID string, channel config.NotifyChannel, message wecomCallbackMessage) {
	streamID := wecomWSReqID("stream")
	_ = rt.replyStream(ctx, replyReqID, streamID, "思考中…", false)
	aiCfg, err := s.aiClientConfig()
	if err != nil {
		_ = rt.replyStream(ctx, replyReqID, streamID, "AI 不可用："+err.Error(), true)
		return
	}
	text := strings.TrimSpace(message.Content)
	key := strings.TrimSpace(channel.ID) + ":" + strings.TrimSpace(message.FromUserName)
	s.telegramMu.Lock()
	history := append([]aiMessage(nil), s.wecomAIHistory[key]...)
	s.telegramMu.Unlock()
	messages := []aiAPIMessage{{Role: "system", Content: s.aiSystemPrompt(aiCfg)}}
	for _, item := range history {
		if item.Role == "user" || item.Role == "assistant" {
			messages = append(messages, aiAPIMessage{Role: item.Role, Content: item.Content})
		}
	}
	messages = append(messages, aiAPIMessage{Role: "user", Content: text})
	resp, err := s.runAIChat(ctx, aiCfg, messages)
	if err != nil {
		log.Printf("[wecom_ws] AI 请求失败 channel=%s: %v", channel.Name, err)
		_ = rt.replyStream(ctx, replyReqID, streamID, "AI 请求失败："+err.Error(), true)
		return
	}
	s.telegramMu.Lock()
	history = append(history, aiMessage{Role: "user", Content: text}, aiMessage{Role: "assistant", Content: resp.Reply})
	if len(history) > 20 {
		history = history[len(history)-20:]
	}
	s.wecomAIHistory[key] = history
	s.telegramMu.Unlock()
	reply := strings.TrimSpace(resp.Reply)
	if reply == "" {
		reply = "（AI 没有返回内容）"
	}
	if resp.Pending != nil {
		reply += "\n\n操作需要确认，请在 Web UI 的 AI 助手中确认执行。"
	}
	if err := rt.replyStream(ctx, replyReqID, streamID, reply, true); err != nil {
		log.Printf("[wecom_ws] AI 回复失败: %v", err)
	}
}
