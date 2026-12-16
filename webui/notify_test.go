package webui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
)

func TestWeComNotificationPayload(t *testing.T) {
	var got struct {
		MsgType string `json:"msgtype"`
		Text    struct {
			Content string `json:"content"`
		} `json:"text"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer server.Close()

	payload := notifyPayload{Event: "test", Title: "AniFeed 测试通知", Status: "success", FeedCount: 1, Matched: 2, Added: 1, Timestamp: "2026-10-19T12:00:00+08:00"}
	err := postNotification(config.NotifyConfig{Type: "wecom", Webhook: server.URL}, payload)
	if err != nil {
		t.Fatal(err)
	}
	if got.MsgType != "text" || !strings.Contains(got.Text.Content, "AniFeed 测试通知") || !strings.Contains(got.Text.Content, "提交 1") {
		t.Fatalf("payload = %+v", got)
	}
}

func TestWeComNotificationReportsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":93000,"errmsg":"invalid webhook url"}`))
	}))
	defer server.Close()
	err := postNotification(config.NotifyConfig{Type: "wecom", Webhook: server.URL}, notifyPayload{Title: "x", Status: "success"})
	if err == nil || !strings.Contains(err.Error(), "93000") {
		t.Fatalf("err = %v", err)
	}
}

func TestWeComAutoDetection(t *testing.T) {
	if isWeComNotifier(config.NotifyConfig{Webhook: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=abc"}) {
		t.Fatal("auto detection was removed; type must be explicit")
	}
	if !isWeComNotifier(config.NotifyConfig{Type: "wecom", Webhook: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=abc"}) {
		t.Fatal("explicit wecom type should use WeCom notifier")
	}
	if isWeComNotifier(config.NotifyConfig{Webhook: "https://example.com/hook"}) {
		t.Fatal("generic URL should not be wecom")
	}
}

func TestNotificationContentSelection(t *testing.T) {
	payload := notifyPayload{Title: "运行完成", Status: "success", FeedCount: 1, Matched: 2, Added: 1, Timestamp: "2026-10-19T12:00:00+08:00", Results: []p115.FeedRunResult{{Name: "番剧", Matched: 2, Added: 1, AddedTitles: []string{"番剧 - 01"}}}}
	text := notificationText(config.NotifyConfig{Content: []string{"summary"}}, payload)
	if !strings.Contains(text, "状态：成功") || strings.Contains(text, "订阅更新") || strings.Contains(text, "时间：") {
		t.Fatalf("summary text = %q", text)
	}
	text = notificationText(config.NotifyConfig{Content: []string{"details", "time"}}, payload)
	parsed, _ := time.Parse(time.RFC3339, payload.Timestamp)
	wantTime := parsed.Local().Format("2006-01-02 15:04")
	if !strings.Contains(text, "更新：") || !strings.Contains(text, "番剧") || !strings.Contains(text, "番剧 - 01") || !strings.Contains(text, "时间："+wantTime) {
		t.Fatalf("details text = %q", text)
	}
}

func TestNotificationIdleReminder(t *testing.T) {
	payload := notifyPayload{Title: "AniFeed 摸鱼提示", Status: "success", IdleDays: 7, IdleFeeds: []string{"青之箱（最后更新：2026-10-01）"}}
	text := notificationText(config.NotifyConfig{Content: []string{"summary"}}, payload)
	if !strings.Contains(text, "超过 7 天未更新") || !strings.Contains(text, "青之箱") {
		t.Fatalf("idle text = %q", text)
	}
}

func TestNotifyTemplateRendering(t *testing.T) {
	fields := map[string]string{
		"action": "添加至云下载", "title": "冰之城墙 [tmdbid=283428]", "score": "7.4",
		"themoviedbName": "冰之城墙", "bgmUrl": "https://bgm.tv/subject/665390",
		"season": "2", "episode": "16", "subgroup": "LoliHouse",
		"currentEpisodeNumber": "3", "totalEpisodeNumber": "0",
		"year": "2026", "month": "10", "date": "1", "text": "已更新", "bgmEpisodeTitle": "S02E16",
	}
	text := renderNotifyTemplate(config.DefaultNotifyTemplate(), fields)
	for _, want := range []string{"添加至云下载", "冰之城墙 [tmdbid=283428]", "评分: 7.4", "LoliHouse", "进度: 3/0", "首播:  2026年10月1日", "BGM: https://bgm.tv/subject/665390"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if got := bgmURL("https://anibt.net/rss/anime.xml?bgmId=665390&groupSlug=x"); got != "https://bgm.tv/subject/665390" {
		t.Fatalf("bgmURL = %q", got)
	}
}

func TestSendItemNotificationTemplate(t *testing.T) {
	var got string
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()
	s, _ := newTestServerWith(t, nil)
	cfg := &config.Config{
		Notify: config.NotifyConfig{Webhook: webhook.URL, Type: "generic", OnSuccess: true, OnError: true, Events: config.DefaultNotifyEvents(), Template: config.DefaultNotifyTemplate()},
		Rename: config.RenameConfig{Enabled: true, Template: "${title} S${seasonFormat}E${episodeFormat}[${subgroup}]"},
		RSS:    map[string][]config.RssConfig{"anibt.net": {{Name: "冰之城墙", Url: "https://anibt.net/rss/anime.xml?bgmId=665390", RenameSeason: 2}}},
	}
	s.sendItemNotification(cfg, "冰之城墙", "https://anibt.net/rss/anime.xml?bgmId=665390", "[LoliHouse] 冰之城墙 - 16 [WebRip 1080p]", "添加至云下载", "", true)
	for _, want := range []string{"添加至云下载", "冰之城墙", "BGM: https://bgm.tv/subject/665390", "字幕组: LoliHouse", "集: 16", "事件: 冰之城墙 S02E16[LoliHouse]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestEpisodeTitleFallback(t *testing.T) {
	s, _ := newTestServerWith(t, nil)
	cfg := &config.Config{}
	feed := &config.RssConfig{Name: "测试", Url: "https://anibt.net/rss/anime.xml"}
	if got := s.resolveEpisodeTitle(cfg, feed, 2, 16); got != "第16集" {
		t.Fatalf("title = %q", got)
	}
}

func TestItemNotificationAppliesEpisodeOffset(t *testing.T) {
	var got string
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()
	s, _ := newTestServerWith(t, nil)
	cfg := &config.Config{
		Notify: config.NotifyConfig{Webhook: webhook.URL, Type: "generic", OnSuccess: true, Events: config.DefaultNotifyEvents(), Template: config.DefaultNotifyTemplate()},
		RSS:    map[string][]config.RssConfig{"anibt.net": {{Name: "青之箱", Url: "https://example.com/rss", RenameOffset: 25, TotalEpisodes: 37}}},
	}
	s.sendItemNotification(cfg, "青之箱", "https://example.com/rss", "【今晚月色真美】[青之箱 第二季][03][WebRip]", "添加至云下载", "", true)
	if !strings.Contains(got, "进度: 28/37") {
		t.Fatalf("progress missing in:\n%s", got)
	}
}

func TestNotificationErrorShowsURLAndReason(t *testing.T) {
	payload := notifyPayload{Title: "运行完成", Status: "error", FeedCount: 1, Results: []p115.FeedRunResult{{
		Name:  "青之箱",
		URL:   "https://anibt.net/rss/anime.xml?bgmId=548156",
		Error: `get rss from https://anibt.net/rss/anime.xml: Get "https://anibt.net/rss/anime.xml": dial tcp4: lookup anibt.net on 127.0.0.11:53: no such host`,
	}}}
	text := notificationText(config.NotifyConfig{Content: []string{"errors"}}, payload)
	for _, want := range []string{"青之箱：域名解析失败，无法解析 anibt.net"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "dial tcp4") {
		t.Fatalf("raw error leaked:\n%s", text)
	}
}

func TestAddedNotificationsBatch(t *testing.T) {
	var count int
	var content string
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		body, _ := io.ReadAll(r.Body)
		content = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()
	s, _ := newTestServerWith(t, nil)
	cfg := &config.Config{Notify: config.NotifyConfig{Webhook: webhook.URL, Type: "generic", OnSuccess: true, Events: config.DefaultNotifyEvents()}}
	s.sendAddedNotifications(cfg, []p115.FeedRunResult{{Name: "番剧", AddedTitles: []string{"番剧 - 01", "番剧 - 02"}}})
	if count != 1 || !strings.Contains(content, "AniFeed 新增 2 集") || !strings.Contains(content, "番剧 - 01") || !strings.Contains(content, "番剧 - 02") {
		t.Fatalf("requests = %d content = %s", count, content)
	}
}

func TestTriggerWebhookPayload(t *testing.T) {
	type captured struct {
		method string
		auth   string
		body   map[string]any
	}
	var got captured
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method = r.Method
		got.auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&got.body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	s, _ := newTestServerWith(t, nil)
	cfg := config.NotifyConfig{Trigger: config.TriggerWebhookConfig{
		Enabled: true, URL: server.URL, Method: "POST", ContentType: "application/json",
		Headers: "Authorization: Bearer test-token", Body: config.DefaultTriggerWebhookConfig().Body,
		Events: config.DefaultNotifyEvents(), TimeoutSeconds: 5,
	}}
	payload := notifyPayload{Event: "run", Title: "运行", Status: "success", Added: 1}
	if err := s.sendTriggerWebhook(cfg, "run", payload.Title, payload.Status, "第一行\n第二行", payload); err != nil {
		t.Fatal(err)
	}
	if got.method != http.MethodPost || got.auth != "Bearer test-token" {
		t.Fatalf("method=%s auth=%s", got.method, got.auth)
	}
	if got.body["event"] != "run" || got.body["text"] != "第一行\n第二行" || got.body["title"] != "运行" {
		t.Fatalf("body=%+v", got.body)
	}
}

func TestIdleNotificationWithBackupStatuses(t *testing.T) {
	cfg := config.NotifyConfig{Content: config.DefaultNotifyContent(), Events: config.DefaultNotifyEvents()}
	payload := notifyPayload{
		Event: "idle", Title: "AniFeed 摸鱼提示", Status: "success",
		FeedCount: 1, Timestamp: "2026-12-08T00:23:00+08:00", IdleDays: 7,
		IdleItems: []idleFeedStatus{{
			Name: "学生会也有洞！", MainUpdated: "2026-11-27",
			Backups: []idleBackupStatus{{Name: "LoliHouse", Updated: "2026-12-01"}},
		}},
	}
	text := notificationText(cfg, payload)
	for _, want := range []string{"超过 7 天未更新", "学生会也有洞！-- 主RSS（最后更新：2026-11-27）", "备RSS：LoliHouse（最后更新：2026-12-01）", "状态：成功", "订阅 1"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
}

func TestStageNotifyEvents(t *testing.T) {
	events := config.DefaultNotifyEvents()
	for _, want := range []string{"completed", "renamed", "moved"} {
		found := false
		for _, event := range events {
			if event == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %s in %v", want, events)
		}
	}
}

func TestTestNotificationUsesTemplate(t *testing.T) {
	var got string
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()

	s, _ := newTestServer(t)
	s.cfg.Notify.Webhook = webhook.URL
	s.cfg.Notify.Type = "generic"
	s.cfg.Notify.Template = "${eventEmoji} ${action}\n标题: ${title}\n集: ${episode}"
	if err := s.sendTestNotification(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"📥", "添加至云下载", "标题: 青之箱", "集: 6"} {
		if !strings.Contains(got, want) {
			t.Fatalf("test notification = %q, want %q", got, want)
		}
	}
}

func TestNotificationEmojiToggle(t *testing.T) {
	payload := notifyPayload{
		Title: "AniFeed 运行完成", Status: "success", FeedCount: 1, Matched: 1, Added: 1,
		Timestamp: "2026-12-13T16:40:00+08:00",
		Results:   []p115.FeedRunResult{{Name: "青之箱", Added: 1, AddedTitles: []string{"青之箱 第 25 集"}}},
	}
	withEmoji := notificationText(config.NotifyConfig{Content: config.DefaultNotifyContent(), EmojiEnabled: true}, payload)
	withoutEmoji := notificationText(config.NotifyConfig{Content: config.DefaultNotifyContent(), EmojiEnabled: false}, payload)
	for _, want := range []string{"✅ 状态：成功", "📊 订阅 1", "🕒 时间：", "📺 更新："} {
		if !strings.Contains(withEmoji, want) {
			t.Fatalf("emoji notification = %q, want %q", withEmoji, want)
		}
	}
	for _, unwanted := range []string{"✅", "📊", "🕒", "📺"} {
		if strings.Contains(withoutEmoji, unwanted) {
			t.Fatalf("plain notification contains %q: %q", unwanted, withoutEmoji)
		}
	}
}

func TestMultiChannelRunNotification(t *testing.T) {
	var firstBody, secondBody string
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		firstBody = string(data)
	}))
	defer first.Close()
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		secondBody = string(data)
	}))
	defer second.Close()

	s, _ := newTestServer(t)
	s.cfg.Notify.Channels = []config.NotifyChannel{
		{ID: "one", Name: "渠道一", Enabled: true, Type: "generic", Webhook: first.URL, Events: []string{"run"}, EmojiEnabled: true, Template: config.DefaultNotifyTemplate()},
		{ID: "two", Name: "渠道二", Enabled: true, Type: "generic", Webhook: second.URL, Events: []string{"run"}, EmojiEnabled: false, Template: config.DefaultNotifyTemplate()},
	}
	payload := notifyPayload{Event: "run", Title: "AniFeed 运行完成", Status: "success", FeedCount: 1, Matched: 1, Added: 1, Timestamp: "2026-12-13T16:40:00+08:00"}
	s.sendRunNotification(s.cfg, payload)
	if !strings.Contains(firstBody, "✅ 状态：成功") {
		t.Fatalf("first channel body = %q", firstBody)
	}
	if secondBody == "" || strings.Contains(secondBody, "✅") {
		t.Fatalf("second channel body = %q", secondBody)
	}
}

func TestWeComPosterSendsNews(t *testing.T) {
	var types []string
	var descriptions []string
	var picURLs []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			MsgType string `json:"msgtype"`
			News    struct {
				Articles []struct {
					Description string `json:"description"`
					PicURL      string `json:"picurl"`
				} `json:"articles"`
			} `json:"news"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		types = append(types, payload.MsgType)
		if payload.MsgType == "news" {
			for _, article := range payload.News.Articles {
				descriptions = append(descriptions, article.Description)
				picURLs = append(picURLs, article.PicURL)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 0, "errmsg": "ok"})
	}))
	defer server.Close()
	cfg := &config.Config{}
	ch := config.NotifyChannel{ID: "wecom", Name: "企业微信", Enabled: true, Type: "wecom", Webhook: server.URL, PosterEnabled: true}
	s := New(cfg, nil)
	s.sendChannelMessageWithPoster(cfg, ch, "通知内容\n🖼️ 海报: https://example.com/poster.jpg", "")
	if len(types) != 1 || types[0] != "news" {
		t.Fatalf("message types = %v", types)
	}
	if len(descriptions) != 1 || strings.Contains(descriptions[0], "海报") {
		t.Fatalf("description = %v", descriptions)
	}
	if len(picURLs) != 1 || picURLs[0] == "" {
		t.Fatalf("picurl = %v", picURLs)
	}
}

func TestWeComTextModeSkipsNews(t *testing.T) {
	var types []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			MsgType string `json:"msgtype"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		types = append(types, payload.MsgType)
		_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 0, "errmsg": "ok"})
	}))
	defer server.Close()
	cfg := &config.Config{}
	ch := config.NotifyChannel{ID: "wecom", Name: "企业微信", Enabled: true, Type: "wecom", Webhook: server.URL, PosterEnabled: true, WeComMode: "text"}
	s := New(cfg, nil)
	s.sendChannelMessageWithPoster(cfg, ch, "纯文本通知", "")
	if len(types) != 1 || types[0] != "text" {
		t.Fatalf("WeCom text mode sent %v", types)
	}
}

func TestChannelWithoutEventsDoesNotSend(t *testing.T) {
	var count int
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()
	s, _ := newTestServer(t)
	cfg := &config.Config{Notify: config.NotifyConfig{Channels: []config.NotifyChannel{{
		ID: "empty-events", Name: "未选事件", Enabled: true, Type: "generic",
		Webhook: webhook.URL, Template: config.DefaultNotifyTemplate(),
	}}}}
	payload := notifyPayload{Event: "run", Title: "AniFeed 运行完成", Status: "success", FeedCount: 1, Matched: 1, Added: 1}
	s.sendRunNotification(cfg, payload)
	if count != 0 {
		t.Fatalf("channel without selected events sent %d request(s)", count)
	}
}

func TestEmptyChannelEventsPersist(t *testing.T) {
	s, _ := newTestServer(t)
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	resp.Config.Notify.Events = config.DefaultNotifyEvents()
	resp.Config.Notify.Channels = []EditableNotifyChannel{
		{ID: "with-events", Name: "有事件", Enabled: true, Type: "generic", Webhook: "https://example.com/a", Events: []string{"run"}},
		{ID: "no-events", Name: "无事件", Enabled: true, Type: "generic", Webhook: "https://example.com/b", Events: nil},
	}
	if _, err := s.saveEditable(&resp.Config); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range loaded.Config.Notify.Channels {
		if ch.ID == "no-events" && len(ch.Events) != 0 {
			t.Fatalf("empty events were filled on save: %v", ch.Events)
		}
	}
}
