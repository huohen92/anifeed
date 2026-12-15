package webui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	"golang.org/x/net/websocket"
)

const defaultWeComBotWSURL = "wss://openws.work.weixin.qq.com"

type wecomWSFrame struct {
	Cmd     string            `json:"cmd,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    any               `json:"body,omitempty"`
	ErrCode int               `json:"errcode,omitempty"`
	ErrMsg  string            `json:"errmsg,omitempty"`
}

func wecomWSReqID(prefix string) string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(buf)
}

func wecomFallbackResolver() *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var lastErr error
			for _, server := range []string{"223.5.5.5:53", "119.29.29.29:53", "8.8.8.8:53"} {
				dialer := net.Dialer{Timeout: 3 * time.Second}
				conn, err := dialer.DialContext(ctx, network, server)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
}

func wecomWSDial(rawURL string) (*websocket.Conn, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		rawURL = defaultWeComBotWSURL
	}
	location, err := url.Parse(rawURL)
	if err != nil || (location.Scheme != "ws" && location.Scheme != "wss") {
		return nil, fmt.Errorf("企业微信机器人 WebSocket 地址无效")
	}
	originScheme := "https"
	if location.Scheme == "ws" {
		originScheme = "http"
	}
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	resolveCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_, resolveErr := net.DefaultResolver.LookupHost(resolveCtx, location.Hostname())
	cancel()
	if resolveErr != nil {
		log.Printf("[wecom_ws] 系统 DNS 解析 %s 失败，尝试公共 DNS: %v", location.Hostname(), resolveErr)
		dialer.Resolver = wecomFallbackResolver()
	}
	cfg := &websocket.Config{
		Location: location,
		Origin:   &url.URL{Scheme: originScheme, Host: location.Host},
		Version:  websocket.ProtocolVersionHybi13,
		Dialer:   dialer,
	}
	return websocket.DialConfig(cfg)
}

func wecomWSSend(conn *websocket.Conn, frame wecomWSFrame) error {
	conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	return websocket.JSON.Send(conn, frame)
}

func wecomWSWaitAck(conn *websocket.Conn, reqID string) error {
	conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	for {
		var frame wecomWSFrame
		if err := websocket.JSON.Receive(conn, &frame); err != nil {
			return fmt.Errorf("等待企业微信 WebSocket 回执失败: %w", err)
		}
		if frame.Headers["req_id"] != reqID {
			// 连接期间可能收到回调帧，主动推送模式直接忽略。
			continue
		}
		if frame.ErrCode != 0 {
			return fmt.Errorf("企业微信 WebSocket 返回错误 %d: %s", frame.ErrCode, frame.ErrMsg)
		}
		return nil
	}
}

func (s *Server) wecomWSConnect(ch config.NotifyChannel) (*websocket.Conn, error) {
	botID := strings.TrimSpace(ch.WeComBotID)
	secret := strings.TrimSpace(ch.WeComBotSecret)
	if botID == "" || secret == "" {
		return nil, fmt.Errorf("企业微信智能机器人未配置 Bot ID 或 Secret")
	}
	conn, err := wecomWSDial(ch.WeComBotWSURL)
	if err != nil {
		return nil, fmt.Errorf("企业微信 WebSocket 连接失败: %w", err)
	}
	reqID := wecomWSReqID("aibot_subscribe")
	if err := wecomWSSend(conn, wecomWSFrame{
		Cmd:     "aibot_subscribe",
		Headers: map[string]string{"req_id": reqID},
		Body: map[string]string{
			"bot_id": botID,
			"secret": secret,
		},
	}); err != nil {
		conn.Close()
		return nil, fmt.Errorf("企业微信 WebSocket 认证发送失败: %w", err)
	}
	if err := wecomWSWaitAck(conn, reqID); err != nil {
		conn.Close()
		return nil, fmt.Errorf("企业微信 WebSocket 认证失败: %w", err)
	}
	return conn, nil
}

func (s *Server) sendWeComBotText(ch config.NotifyChannel, text string) error {
	targets := make([]string, 0, len(ch.WeComBotChatIDs))
	for _, target := range ch.WeComBotChatIDs {
		if value := strings.TrimSpace(target); value != "" {
			targets = append(targets, value)
		}
	}
	if len(targets) == 0 {
		return fmt.Errorf("企业微信智能机器人未配置推送目标 Chat ID")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len([]rune(text)) > 18000 {
		text = string([]rune(text)[:18000]) + "\n…"
	}
	if id := strings.TrimSpace(ch.ID); id != "" {
		s.wecomBotMu.Lock()
		rt := s.wecomBotRuntimes[id]
		s.wecomBotMu.Unlock()
		if rt != nil {
			for i := 0; i < 40 && rt.currentConn() == nil; i++ {
				time.Sleep(250 * time.Millisecond)
			}
			if rt.currentConn() == nil {
				return fmt.Errorf("企业微信智能机器人正在连接，请稍后重试")
			}
			if err := rt.sendText(targets, text); err != nil {
				return fmt.Errorf("企业微信智能机器人推送失败: %w", err)
			}
			log.Printf("[wecom_ws] 已通过 WebSocket 主动推送 %d 个目标", len(targets))
			return nil
		}
	}
	conn, err := s.wecomWSConnect(ch)
	if err != nil {
		return err
	}
	defer conn.Close()
	for _, target := range targets {
		reqID := wecomWSReqID("aibot_send_msg")
		if err := wecomWSSend(conn, wecomWSFrame{
			Cmd:     "aibot_send_msg",
			Headers: map[string]string{"req_id": reqID},
			Body: map[string]any{
				"chatid":  target,
				"msgtype": "markdown",
				"markdown": map[string]string{
					"content": text,
				},
			},
		}); err != nil {
			return fmt.Errorf("企业微信智能机器人推送失败: %w", err)
		}
		if err := wecomWSWaitAck(conn, reqID); err != nil {
			return fmt.Errorf("企业微信智能机器人推送失败: %w", err)
		}
	}
	log.Printf("[wecom_ws] 已通过 WebSocket 主动推送 %d 个目标", len(targets))
	return nil
}
