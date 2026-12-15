package webui

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/huohen92/anifeed/config"
)

type wecomCallbackEnvelope struct {
	XMLName    xml.Name `xml:"xml"`
	ToUserName string   `xml:"ToUserName"`
	AgentID    string   `xml:"AgentID"`
	Encrypt    string   `xml:"Encrypt"`
}

type wecomCallbackMessage struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string   `xml:"ToUserName"`
	FromUserName string   `xml:"FromUserName"`
	CreateTime   int64    `xml:"CreateTime"`
	MsgType      string   `xml:"MsgType"`
	Content      string   `xml:"Content"`
	MsgID        string   `xml:"MsgId"`
	AgentID      string   `xml:"AgentID"`
	Event        string   `xml:"Event"`
	EventKey     string   `xml:"EventKey"`
}

func wecomSignature(token, timestamp, nonce, encrypt string) string {
	values := []string{token, timestamp, nonce, encrypt}
	sort.Strings(values)
	sum := sha1.Sum([]byte(strings.Join(values, "")))
	return fmt.Sprintf("%x", sum)
}

func wecomDecrypt(aesKey, ciphertext string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(aesKey) + "=")
	if err != nil || len(key) != 32 {
		return "", fmt.Errorf("EncodingAESKey 无效")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(ciphertext))
	if err != nil || len(raw) < aes.BlockSize || len(raw)%aes.BlockSize != 0 {
		return "", fmt.Errorf("callback 密文无效")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	plain := make([]byte, len(raw))
	cipher.NewCBCDecrypter(block, key[:aes.BlockSize]).CryptBlocks(plain, raw)
	pad := int(plain[len(plain)-1])
	if pad < 1 || pad > 32 || pad > len(plain) {
		return "", fmt.Errorf("callback 填充无效")
	}
	plain = plain[:len(plain)-pad]
	if len(plain) < 20 {
		return "", fmt.Errorf("callback 明文无效")
	}
	msgLen := int(binary.BigEndian.Uint32(plain[16:20]))
	if msgLen < 0 || 20+msgLen > len(plain) {
		return "", fmt.Errorf("callback 消息长度无效")
	}
	return string(plain[20 : 20+msgLen]), nil
}

func (s *Server) handleWeComCallback(w http.ResponseWriter, r *http.Request) {
	cfg := s.configSnapshot()
	log.Printf("[wecom] callback request method=%s path=%s remote=%s", r.Method, r.URL.Path, r.RemoteAddr)
	if cfg == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	channelID := strings.TrimSpace(r.URL.Query().Get("channel"))
	if strings.HasPrefix(r.URL.Path, "/api/v1/message/") {
		expected := strings.TrimSpace(cfg.Server.AccessToken)
		provided := strings.TrimSpace(r.URL.Query().Get("token"))
		if expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) != 1 {
			log.Printf("[wecom] callback rejected: access token mismatch path=%s", r.URL.Path)
			http.Error(w, "invalid access token", http.StatusForbidden)
			return
		}
		channelID = ""
	}
	var channel *config.NotifyChannel
	for i := range cfg.Notify.Channels {
		ch := &cfg.Notify.Channels[i]
		if !strings.EqualFold(strings.TrimSpace(ch.Type), "wecom_app") || !ch.WeComCallbackEnabled {
			continue
		}
		if channelID == "" || strings.EqualFold(strings.TrimSpace(ch.ID), channelID) || strings.EqualFold(strings.TrimSpace(ch.Name), channelID) {
			channel = ch
			break
		}
	}
	if channel == nil {
		log.Printf("[wecom] callback rejected: no enabled wecom_app channel with callback enabled path=%s token_present=%t", r.URL.Path, strings.TrimSpace(r.URL.Query().Get("token")) != "")
		http.Error(w, "callback disabled: no enabled wecom_app channel with callback enabled", http.StatusNotFound)
		return
	}
	token := strings.TrimSpace(channel.WeComCallbackToken)
	aesKey := strings.TrimSpace(channel.WeComCallbackAESKey)
	if token == "" || aesKey == "" {
		log.Printf("[wecom] callback not configured: channel=%s missing callback token or AES key", channel.Name)
		http.Error(w, "callback not configured", http.StatusBadRequest)
		return
	}
	query := r.URL.Query()
	signature := strings.TrimSpace(query.Get("msg_signature"))
	timestamp := strings.TrimSpace(query.Get("timestamp"))
	nonce := strings.TrimSpace(query.Get("nonce"))
	if r.Method == http.MethodGet {
		echostr := strings.TrimSpace(query.Get("echostr"))
		if subtle.ConstantTimeCompare([]byte(signature), []byte(wecomSignature(token, timestamp, nonce, echostr))) != 1 {
			log.Printf("[wecom] callback verification failed: signature mismatch channel=%s", channel.Name)
			http.Error(w, "invalid signature", http.StatusForbidden)
			return
		}
		plain, err := wecomDecrypt(aesKey, echostr)
		if err != nil {
			log.Printf("[wecom] callback verification decrypt failed channel=%s: %v", channel.Name, err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("[wecom] callback verification succeeded channel=%s remote=%s", channel.Name, r.RemoteAddr)
		_, _ = w.Write([]byte(plain))
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	var envelope wecomCallbackEnvelope
	if err := xml.Unmarshal(body, &envelope); err != nil || strings.TrimSpace(envelope.Encrypt) == "" {
		http.Error(w, "invalid xml", http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare([]byte(signature), []byte(wecomSignature(token, timestamp, nonce, envelope.Encrypt))) != 1 {
		log.Printf("[wecom] callback message rejected: signature mismatch channel=%s", channel.Name)
		http.Error(w, "invalid signature", http.StatusForbidden)
		return
	}
	plain, err := wecomDecrypt(aesKey, envelope.Encrypt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var message wecomCallbackMessage
	if err := xml.Unmarshal([]byte(plain), &message); err != nil {
		http.Error(w, "invalid message", http.StatusBadRequest)
		return
	}
	log.Printf("[wecom] callback message received channel=%s user=%s type=%s event=%s content=%q", channel.Name, message.FromUserName, message.MsgType, message.Event, message.Content)
	replyChannel := *channel
	if strings.TrimSpace(message.FromUserName) != "" {
		replyChannel.WeComAppToUser = strings.TrimSpace(message.FromUserName)
	}
	go s.handleWeComCallbackText(cfg, replyChannel, message)
	_, _ = w.Write([]byte("success"))
}

func (s *Server) handleWeComCallbackText(cfg *config.Config, channel config.NotifyChannel, message wecomCallbackMessage) {
	text := strings.TrimSpace(message.Content)
	if message.MsgType == "event" {
		if strings.EqualFold(message.Event, "CLICK") && strings.TrimSpace(message.EventKey) != "" {
			text = strings.TrimSpace(message.EventKey)
			message.Content = text
		} else {
			s.sendWeComAppText(channel, "AniFeed 已连接。发送 /help 查看命令。")
			return
		}
	}
	if reply, handled := s.handleBotAutoSave(cfg, channel, text); handled {
		if err := s.sendWeComAppText(channel, reply); err != nil {
			log.Printf("[wecom] 自动转存回复失败: %v", err)
		}
		return
	}
	reply, handled := s.wecomCommandReply(cfg, channel, message)
	if !handled {
		if channel.WeComUseAI {
			s.wecomAI(channel, message)
			return
		}
		reply = "AniFeed 企业微信助手\n可用命令：/id、/status、/feeds、/feed 名称、/tasks、/history、/find 关键词、/help"
	}
	if reply == "" {
		return
	}
	if err := s.sendWeComAppText(channel, reply); err != nil {
		log.Printf("[wecom] 回调回复失败: %v", err)
	}
}

func (s *Server) wecomCommandReply(cfg *config.Config, channel config.NotifyChannel, message wecomCallbackMessage) (string, bool) {
	text := strings.TrimSpace(message.Content)
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "AniFeed 企业微信助手\n可用命令：/id、/status、/feeds、/feed 名称、/tasks、/history、/find 关键词、/help", true
	}
	command, args := strings.ToLower(fields[0]), ""
	if len(fields) > 1 {
		args = strings.TrimSpace(text[len(fields[0]):])
	}
	switch command {
	case "/id":
		return "您的企业微信用户 ID：" + message.FromUserName, true
	case "/status":
		return s.telegramStatusText(cfg), true
	case "/feeds":
		return s.telegramFeedsText(cfg), true
	case "/tasks":
		return s.telegramTasksText(), true
	case "/history":
		return s.telegramHistoryText(), true
	case "/feed":
		if strings.TrimSpace(args) == "" {
			return "用法：/feed 订阅名称", true
		}
		if detail, _, err := s.telegramFeedDetailText(cfg, args); err != nil {
			return "读取订阅失败：" + err.Error(), true
		} else {
			return detail, true
		}
	case "/find":
		if strings.TrimSpace(args) == "" {
			return "用法：/find 关键词", true
		}
		results := aiSearchSettings(args, 8)
		lines := []string{"设置搜索结果："}
		for _, item := range results {
			if path, _ := item["path"].(string); path != "" {
				lines = append(lines, "• "+path)
			}
		}
		if len(results) == 0 {
			lines = append(lines, "没有找到匹配项")
		}
		return strings.Join(lines, "\n"), true
	case "/help":
		return "AniFeed 企业微信助手\n可用命令：/id、/status、/feeds、/feed 名称、/tasks、/history、/find 关键词、/triggerwebhook", true
	case "/triggerwebhook", "/trigger":
		if !triggerWebhookReady(cfg) {
			return "尚未启用或配置触发 Webhook", true
		}
		if err := s.sendTriggerTest(); err != nil {
			return "手动触发 Webhook 失败：" + err.Error(), true
		}
		return "已手动触发 Webhook：" + triggerWebhookName(cfg), true
	default:
		if strings.HasPrefix(command, "/") {
			return "AniFeed 企业微信助手\n可用命令：/id、/status、/feeds、/feed 名称、/tasks、/history、/find 关键词、/help", true
		}
		return "", false
	}
}

func (s *Server) wecomAI(channel config.NotifyChannel, message wecomCallbackMessage) {
	aiCfg, err := s.aiClientConfig()
	if err != nil {
		_ = s.sendWeComAppText(channel, "AI 不可用："+err.Error())
		return
	}
	if channel.WeComAIThinking {
		_ = s.sendWeComAppText(channel, "思考中…")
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
	resp, err := s.runAIChat(context.Background(), aiCfg, messages)
	if err != nil {
		_ = s.sendWeComAppText(channel, "AI 请求失败："+err.Error())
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
	if err := s.sendWeComAppText(channel, reply); err != nil {
		log.Printf("[wecom] AI 回复失败: %v", err)
	}
}
