package webui

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAIActionSummary(t *testing.T) {
	tests := []struct {
		action string
		args   map[string]any
		want   string
	}{
		{"run_all", map[string]any{}, "运行全部"},
		{"add_feed", map[string]any{"name": "测试", "url": "https://example.com/rss"}, "添加订阅「测试」"},
		{"update_feed", map[string]any{"name": "测试", "enabled": true}, "修改订阅「测试」"},
		{"update_settings", map[string]any{"settings": map[string]any{"auto_enabled": true, "proxy_url": "http://127.0.0.1:1080"}}, "修改应用设置"},
	}
	for _, test := range tests {
		got, err := aiActionSummary(test.action, test.args)
		if err != nil {
			t.Fatalf("%s: %v", test.action, err)
		}
		if !strings.Contains(got, test.want) {
			t.Errorf("%s: got %q, want contains %q", test.action, got, test.want)
		}
	}
}

func TestAIUpdateSettings(t *testing.T) {
	s, _ := newTestServerWith(t, nil)
	if _, err := s.aiUpdateSettings(map[string]any{"settings": map[string]any{
		"auto_interval_minutes": float64(42),
		"bgm_api":               "https://example.com/bgm",
		"lab_auto_offset":       true,
	}}); err != nil {
		t.Fatal(err)
	}
	cfg := s.configSnapshot()
	if cfg.Auto.IntervalMinutes != 42 || cfg.BGM.API != "https://example.com/bgm" || !cfg.Lab.AutoOffset {
		t.Fatalf("settings not applied: auto=%d bgm=%q offset=%v", cfg.Auto.IntervalMinutes, cfg.BGM.API, cfg.Lab.AutoOffset)
	}
}

func TestAIAddAndUpdateFeed(t *testing.T) {
	s, _ := newTestServerWith(t, nil)
	if _, err := s.aiAddFeed(map[string]any{
		"name": "AI 测试订阅", "url": "https://example.com/rss.xml",
		"total_episodes": float64(12), "rename_offset": float64(2),
	}); err != nil {
		t.Fatal(err)
	}
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	index, err := aiFindEditableFeed(resp, "AI 测试订阅")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Config.RSS[index].TotalEpisodes != 12 {
		t.Fatalf("total=%d", resp.Config.RSS[index].TotalEpisodes)
	}
	if _, err := s.aiUpdateFeed(map[string]any{
		"name": "AI 测试订阅", "new_name": "AI 测试订阅改名", "enabled": true,
		"filter": "1080p", "auto_offset": true,
	}); err != nil {
		t.Fatal(err)
	}
	resp, err = s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	index, err = aiFindEditableFeed(resp, "AI 测试订阅改名")
	if err != nil {
		t.Fatal(err)
	}
}

func TestAIGetSettingsMasksSecrets(t *testing.T) {
	s, _ := newTestServerWith(t, nil)
	value, err := s.aiGetSettings()
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(value)
	text := string(raw)
	if strings.Contains(text, "api_key") || strings.Contains(text, "password") && !strings.Contains(text, "has_password") {
		t.Fatalf("settings leaked secret field: %s", text)
	}
}

func TestAISearchSettings(t *testing.T) {
	results := aiSearchSettings("代理认证", 12)
	if len(results) == 0 {
		t.Fatal("no results")
	}
	path, _ := results[0]["path"].(string)
	if !strings.Contains(path, "网络代理") {
		t.Fatalf("unexpected path: %s", path)
	}
}
