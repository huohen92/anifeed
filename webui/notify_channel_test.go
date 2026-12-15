package webui

import (
	"net/http"
	"testing"
)

func TestNotifyChannelSavePersistsWeComCallback(t *testing.T) {
	s, _ := newTestServerWith(t, nil)
	payload := map[string]any{
		"id": "ch_callback_test", "name": "回调测试", "enabled": true, "type": "wecom_app",
		"wecom_callback_enabled": true, "wecom_callback_token": "callback-token", "wecom_callback_aes_key": "callback-aes-key",
		"wecom_use_ai": true, "wecom_ai_thinking": true, "wecom_menu": `{"button":[{"type":"click","name":"状态","key":"/status"}]}`,
	}
	rec, body := doRequest(t, s, http.MethodPost, "/api/notify/channel", payload, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("save channel = %d %s", rec.Code, body)
	}
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ch := range resp.Config.Notify.Channels {
		if ch.ID != "ch_callback_test" {
			continue
		}
		found = true
		if !ch.WeComCallbackEnabled || ch.WeComCallbackToken != "callback-token" || ch.WeComCallbackAESKey != "callback-aes-key" || !ch.WeComUseAI || !ch.WeComAIThinking || ch.WeComMenu == "" {
			t.Fatalf("callback fields not persisted: %+v", ch)
		}
	}
	if !found {
		t.Fatal("saved channel not found")
	}
}
