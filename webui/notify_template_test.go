package webui

import (
	"strings"
	"testing"

	"github.com/huohen92/anifeed/config"
)

func TestWeComWebSocketTemplateDefaultsToMarkdown(t *testing.T) {
	ch := config.NotifyChannel{Type: "wecom_ws", TemplateWeCom: config.DefaultNotifyTemplate()}
	got := channelTemplate(ch)
	if got != config.DefaultWeComWSTemplate() {
		t.Fatalf("expected WebSocket Markdown template, got %q", got)
	}
	if !strings.Contains(got, "### ${eventEmoji} ${title}") || !strings.Contains(got, "**事件类型：**") {
		t.Fatalf("template is not Markdown: %q", got)
	}
	ch.TemplateWeCom = "custom ${title}"
	if got := channelTemplate(ch); got != ch.TemplateWeCom {
		t.Fatalf("custom template was replaced: %q", got)
	}
	group := config.NotifyChannel{Type: "wecom", TemplateWeCom: config.DefaultNotifyTemplate()}
	if got := channelTemplate(group); got != config.DefaultNotifyTemplate() {
		t.Fatalf("group robot template changed: %q", got)
	}
}
