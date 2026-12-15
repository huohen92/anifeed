package webui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
	"github.com/huohen92/anifeed/request"
)

func triggerEventEnabled(cfg config.NotifyConfig, event string) bool {
	events := cfg.Trigger.Events
	if len(events) == 0 {
		events = config.DefaultNotifyEvents()
	}
	for _, value := range events {
		if value == event {
			return true
		}
	}
	return false
}

func triggerJSONString(value string) string {
	data, err := json.Marshal(value)
	if err != nil {
		return `""`
	}
	return string(data)
}

// sendTriggerWebhook sends an independent JSON request after a notification
// event. It is intentionally generic so the destination can be a bot, a
// webhook relay, or the Tgto OpenAPI.
func (s *Server) sendTriggerWebhook(cfg config.NotifyConfig, event, title, status, text string, payload any) error {
	trigger := cfg.Trigger
	if !trigger.Enabled || strings.TrimSpace(trigger.URL) == "" || (event != "test" && !triggerEventEnabled(cfg, event)) {
		return nil
	}
	bodyTemplate := strings.TrimSpace(trigger.Body)
	if bodyTemplate == "" {
		bodyTemplate = config.DefaultTriggerWebhookConfig().Body
	}
	payloadJSON := "{}"
	if payload != nil {
		if data, err := json.Marshal(payload); err == nil {
			payloadJSON = string(data)
		}
	}
	textJSON := triggerJSONString(text)
	fields := map[string]string{
		"${event}":        event,
		"${title}":        title,
		"${status}":       status,
		"${text}":         text,
		"${text_json}":    textJSON,
		"${timestamp}":    time.Now().Format(time.RFC3339),
		"${payload}":      payloadJSON,
		"${payload_json}": payloadJSON,
	}
	render := func(value string) string {
		for key, replacement := range fields {
			value = strings.ReplaceAll(value, key, replacement)
		}
		return value
	}
	target := render(strings.TrimSpace(trigger.URL))
	method := strings.ToUpper(strings.TrimSpace(trigger.Method))
	if method == "" {
		method = http.MethodPost
	}
	var body io.Reader
	if method != http.MethodGet && method != http.MethodHead {
		body = bytes.NewBufferString(render(bodyTemplate))
	}
	req, err := http.NewRequest(method, target, body)
	if err != nil {
		return fmt.Errorf("创建触发 Webhook 请求失败: %w", err)
	}
	contentType := strings.TrimSpace(trigger.ContentType)
	if contentType == "" {
		contentType = "application/json"
	}
	req.Header.Set("Content-Type", contentType)
	for _, line := range strings.Split(trigger.Headers, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) == "" {
			continue
		}
		req.Header.Set(strings.TrimSpace(key), render(strings.TrimSpace(value)))
	}
	timeout := trigger.TimeoutSeconds
	if timeout <= 0 {
		timeout = 10
	}
	client := request.NewIPv4Client(time.Duration(timeout) * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("触发 Webhook 请求失败: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(data))
		if len([]rune(message)) > 160 {
			message = string([]rune(message)[:160]) + "…"
		}
		return fmt.Errorf("触发 Webhook 返回 %d: %s", resp.StatusCode, message)
	}
	return nil
}

func (s *Server) sendTriggerTest() error {
	cfg := s.configSnapshot()
	if cfg == nil || !cfg.Notify.Trigger.Enabled || strings.TrimSpace(cfg.Notify.Trigger.URL) == "" {
		return fmt.Errorf("尚未启用或配置触发 Webhook")
	}
	payload := notifyPayload{
		Event: "test", Title: "AniFeed 触发测试", Status: "success",
		FeedCount: 1, Matched: 1, Added: 1,
		Timestamp: time.Now().Format(time.RFC3339),
		Results:   []p115.FeedRunResult{{Name: "测试订阅", Matched: 1, Added: 1, AddedTitles: []string{"测试条目 - 01"}}},
	}
	return s.sendTriggerWebhook(cfg.Notify, "test", payload.Title, payload.Status, notificationText(cfg.Notify, payload), payload)
}

// triggerWebhookName returns the display name of the configured trigger
// webhook. It is used for manual-trigger buttons in the Web UI and bots.
func triggerWebhookName(cfg *config.Config) string {
	if cfg == nil {
		return "触发 Webhook"
	}
	for _, ch := range cfg.Notify.EffectiveChannels() {
		if strings.EqualFold(strings.TrimSpace(ch.Type), "trigger") && strings.TrimSpace(ch.Name) != "" {
			return strings.TrimSpace(ch.Name)
		}
	}
	return "触发 Webhook"
}

func triggerWebhookReady(cfg *config.Config) bool {
	return cfg != nil && cfg.Notify.Trigger.Enabled && strings.TrimSpace(cfg.Notify.Trigger.URL) != ""
}
