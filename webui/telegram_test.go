package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/huohen92/anifeed/config"
)

func TestTelegramGetMeAndSend(t *testing.T) {
	var sent bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/getMe") && !strings.HasSuffix(r.URL.Path, "/sendMessage") {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/getMe") {
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": map[string]any{"id": 1, "username": "anifeed_test_bot"}})
			return
		}
		sent = true
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload["chat_id"].(float64) != 123 {
			t.Errorf("chat_id=%v", payload["chat_id"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
	}))
	defer server.Close()
	cfg := &config.Config{}
	cfg.Telegram.API = server.URL
	s := New(cfg, nil)
	name, err := s.telegramGetMe(context.Background(), cfg, server.URL, "123:abc")
	if err != nil || name != "@anifeed_test_bot" {
		t.Fatalf("getMe name=%q err=%v", name, err)
	}
	if err := s.telegramSend(context.Background(), cfg, config.TelegramConfig{API: server.URL, Token: "123:abc"}, 123, "hello", nil); err != nil {
		t.Fatal(err)
	}
	if !sent {
		t.Fatal("sendMessage was not called")
	}
}

func TestTelegramChatAllowlist(t *testing.T) {
	cfg := config.TelegramConfig{AllowedChatIDs: []string{"123", "-100456"}}
	if !telegramChatIDAllowed(cfg, 123) || !telegramChatIDAllowed(cfg, -100456) {
		t.Fatal("allowed chat rejected")
	}
	if telegramChatIDAllowed(cfg, 999) {
		t.Fatal("unknown chat allowed")
	}
	if telegramChatIDAllowed(config.TelegramConfig{}, 123) {
		t.Fatal("empty allowlist should reject")
	}
}

func TestTelegramCommandParsing(t *testing.T) {
	for _, test := range []struct{ in, command, args string }{
		{"/start", "/start", ""},
		{"/run@anifeed_bot 冰之城墙", "/run", "冰之城墙"},
		{"/find 代理认证", "/find", "代理认证"},
		{"普通问题", "", ""},
	} {
		command, args := splitTelegramCommand(test.in)
		if command != test.command || args != test.args {
			t.Errorf("%q => %q %q", test.in, command, args)
		}
	}
}

func TestTelegramBotHandlesStatus(t *testing.T) {
	sent := make(chan string, 1)
	first := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/getUpdates"):
			if first {
				first = false
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": []map[string]any{{
					"update_id": 1,
					"message":   map[string]any{"message_id": 1, "chat": map[string]any{"id": 42}, "from": map[string]any{"id": 42}, "text": "/status"},
				}}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": []any{}})
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			var payload struct {
				Text string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			select {
			case sent <- payload.Text:
			default:
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	cfg := &config.Config{Telegram: config.TelegramConfig{Enabled: true, Token: "123:abc", API: server.URL, AllowedChatIDs: []string{"42"}}}
	s := New(cfg, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.startTelegramLoop(ctx)
	select {
	case text := <-sent:
		if !strings.Contains(text, "AniFeed v") {
			t.Fatalf("unexpected status: %s", text)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("bot did not reply")
	}
}

func TestTelegramFeedsPageButtonsAndFuzzyRun(t *testing.T) {
	var messages []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") {
			http.NotFound(w, r)
			return
		}
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		messages = append(messages, payload)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
	}))
	defer server.Close()

	cfg := &config.Config{
		Telegram: config.TelegramConfig{Enabled: true, Token: "123:abc", API: server.URL, AllowedChatIDs: []string{"42"}},
		RSS: map[string][]config.RssConfig{
			"mikan": {{Name: "青之箱", Url: "https://example.com/blue-box.xml", Source: "mikan"}},
			"anibt": {{Name: "冰之城墙", Url: "https://example.com/ice-wall.xml", Source: "anibt"}},
		},
	}
	s := New(cfg, nil)
	ctx := context.Background()
	s.telegramSendFeedsPage(ctx, cfg, cfg.Telegram, 42, 0)
	if len(messages) != 1 {
		t.Fatalf("feeds page sends=%d", len(messages))
	}
	first, _ := messages[0]["text"].(string)
	if !strings.Contains(first, "青之箱") || !strings.Contains(first, "冰之城墙") {
		t.Fatalf("feeds page text=%q", first)
	}
	markup, _ := messages[0]["reply_markup"].(map[string]any)
	if markup == nil {
		t.Fatalf("feeds page missing inline keyboard: %#v", messages[0])
	}

	s.handleTelegramMessage(ctx, cfg, cfg.Telegram, telegramMessage{Chat: telegramChat{ID: 42}, Text: "/run 青之"})
	if len(messages) != 2 {
		t.Fatalf("fuzzy run sends=%d", len(messages))
	}
	runText, _ := messages[1]["text"].(string)
	if !strings.Contains(runText, "确认运行订阅「青之箱」") {
		t.Fatalf("fuzzy run text=%q", runText)
	}
}

func TestTelegramStatusSendsText(t *testing.T) {
	message := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/sendMessage") {
			message = true
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	cfg := &config.Config{Telegram: config.TelegramConfig{API: server.URL, Token: "123:abc", AllowedChatIDs: []string{"42"}}}
	s := New(cfg, nil)
	s.telegramStatusWithButtons(context.Background(), cfg, cfg.Telegram, 42)
	if !message {
		t.Fatal("status did not send text")
	}
}

func TestTelegramCallbackEditsOriginalCard(t *testing.T) {
	edited := false
	sent := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/editMessageText"):
			edited = true
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if payload["text"] == nil || payload["message_id"] == nil {
				t.Errorf("bad edit payload: %#v", payload)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			sent = true
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
		}
	}))
	defer server.Close()
	cfg := &config.Config{Telegram: config.TelegramConfig{API: server.URL, Token: "123:abc", AllowedChatIDs: []string{"42"}}}
	s := New(cfg, nil)
	s.handleTelegramCallback(context.Background(), cfg, cfg.Telegram, telegramCallback{
		ID: "cb1", Data: "status", From: telegramFrom{ID: 42},
		Message: &telegramMessage{MessageID: 7, Chat: telegramChat{ID: 42}},
	})
	if !edited || sent {
		t.Fatalf("edited=%v sent=%v", edited, sent)
	}
}

func TestRedactTelegramToken(t *testing.T) {
	got := redactTelegramToken("Post https://example/bot123:ABC/getUpdates: dial tcp", "123:ABC")
	if strings.Contains(got, "123:ABC") || !strings.Contains(got, "***") {
		t.Fatalf("token was not redacted: %s", got)
	}
}

func TestTelegramStatusIncludesResourceUsage(t *testing.T) {
	s, _ := newTestServer(t)
	text := s.telegramStatusText(s.configSnapshot())
	for _, want := range []string{"当前占用", "内存", "CPU", "协程"} {
		if !strings.Contains(text, want) {
			t.Fatalf("status missing %q:\n%s", want, text)
		}
	}
}
