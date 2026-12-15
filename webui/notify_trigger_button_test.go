package webui

import (
	"testing"

	"github.com/huohen92/anifeed/config"
)

func TestTriggerWebhookButtonLabel(t *testing.T) {
	cfg := &config.Config{Notify: config.NotifyConfig{
		Trigger:  config.TriggerWebhookConfig{Enabled: true, URL: "https://example.com/hook"},
		Channels: []config.NotifyChannel{{ID: "trigger-1", Name: "发布通知", Enabled: true, Type: "trigger", Webhook: "https://example.com/hook"}},
	}}
	if got := triggerWebhookName(cfg); got != "发布通知" {
		t.Fatalf("label = %q", got)
	}
	if !triggerWebhookReady(cfg) {
		t.Fatal("trigger should be ready")
	}
	row := telegramTriggerKeyboardRow(cfg)
	if len(row) != 1 || row[0].Text != "发布通知" || row[0].CallbackData != "triggerwebhook" {
		t.Fatalf("telegram row = %+v", row)
	}
	cfg.Notify.Trigger.Enabled = false
	if row := telegramTriggerKeyboardRow(cfg); row != nil {
		t.Fatalf("disabled trigger row = %+v", row)
	}
}
