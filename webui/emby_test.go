package webui

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/huohen92/anifeed/config"
)

func TestEmbyParseEmbyMovieAndJellyfinEpisode(t *testing.T) {
	movie := embyIncoming{
		Event: "library.new",
		Item: embyIncomingItem{
			ID: "movie-1", Name: "测试电影", Type: "Movie", ProductionYear: 2026,
			ProviderIds: map[string]string{"Tmdb": "12345"},
		},
	}
	event, ok := embyParseIncoming(&movie)
	if !ok || event.Kind != "movie" || event.Title != "测试电影" || event.Year != 2026 || event.ProviderIDs["Tmdb"] != "12345" {
		t.Fatalf("unexpected movie event: %+v ok=%v", event, ok)
	}

	episode := embyIncoming{
		NotificationType: "ItemAdded", ItemType: "Episode",
		Name: "第 2 集", SeriesName: "测试剧集", SeasonNumber: 1, EpisodeNumber: 2,
		ProviderTmdb: "67890", ServerName: "Jellyfin",
	}
	event, ok = embyParseIncoming(&episode)
	if !ok || event.Kind != "episode" || event.SeriesName != "测试剧集" || event.Season != 1 || event.Episode != 2 {
		t.Fatalf("unexpected jellyfin event: %+v ok=%v", event, ok)
	}
	event.Episodes = []embyEpisode{{Number: 1}, {Number: 2}, {Number: 3}}
	if got := embyEpisodeLabel(event); got != "S01E01-E03" {
		t.Fatalf("episode label = %q", got)
	}
}

func TestEmbyWebhookEndpoint(t *testing.T) {
	s, _ := newTestServer(t)
	s.cfg.Emby.Enabled = true
	s.cfg.Server.AccessToken = "emby-secret"
	body := map[string]any{"Event": "library.new", "Item": map[string]any{"Id": "m1", "Name": "Webhook 电影", "Type": "Movie", "ProductionYear": 2026}}
	rec, _ := doRequest(t, s, http.MethodPost, "/api/v1/emby/webhook?token=wrong", body, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("wrong token status = %d", rec.Code)
	}
	rec, _ = doRequest(t, s, http.MethodPost, "/api/v1/emby/webhook?token=emby-secret", body, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid webhook status = %d body = %s", rec.Code, rec.Body.String())
	}
	select {
	case event := <-s.embyQueue:
		if event.Title != "Webhook 电影" || event.Kind != "movie" {
			t.Fatalf("unexpected queued event: %+v", event)
		}
	default:
		t.Fatal("movie event was not queued")
	}
	select {
	case <-s.embyQueue:
		t.Fatal("duplicate movie event was queued")
	default:
	}
}

func TestEmbyTemplateSelection(t *testing.T) {
	event := embyEvent{Kind: "movie", Title: "测试电影", Year: 2026, Rating: 8.4, Overview: "简介"}
	if got := embyTemplateForChannel(config.NotifyChannel{Type: "wecom_ws"}, event); !strings.Contains(got, "### 🎬") {
		t.Fatalf("wecom ws template = %q", got)
	}
	custom := "自定义 ${title}"
	got := embyTemplateForChannel(config.NotifyChannel{Type: "generic", Template: custom}, event)
	if got == custom || !strings.Contains(got, "🎬 Emby 入库通知") {
		t.Fatalf("Emby push must use its built-in template, got %q", got)
	}
	fields := embyTemplateFields(event)
	if fields["title"] != "测试电影" || fields["score"] != "8.4" {
		t.Fatalf("fields = %+v", fields)
	}
}

func TestEmbyConfigPersists(t *testing.T) {
	s, _ := newTestServer(t)
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	resp.Config.Emby.Enabled = true
	resp.Config.Emby.APIKey = "emby-token"
	resp.Config.Emby.AIEnabled = true
	resp.Config.Emby.ServerURL = "http://emby.local:8096"
	resp.Config.Emby.MergeWindowSeconds = 12
	resp.Config.Emby.DedupeWindowSeconds = 24
	if _, err := s.saveEditable(&resp.Config); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.Config.Emby
	if !got.Enabled || got.APIKey != "emby-token" || !got.AIEnabled || got.ServerURL != "http://emby.local:8096" || got.MergeWindowSeconds != 12 || got.DedupeWindowSeconds != 24 {
		t.Fatalf("Emby config not persisted: %+v", got)
	}
}

func TestNotifyTypeAcceptsAllChannelTypes(t *testing.T) {
	s, _ := newTestServer(t)
	for _, typ := range []string{"generic", "wecom", "wecom_app", "wecom_ws", "telegram", "trigger"} {
		resp, err := s.loadEditable()
		if err != nil {
			t.Fatal(err)
		}
		resp.Config.Notify.Type = typ
		if _, err := s.saveEditable(&resp.Config); err != nil {
			t.Fatalf("notify type %q rejected: %v", typ, err)
		}
	}
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	resp.Config.Notify.Type = "auto"
	if _, err := s.saveEditable(&resp.Config); err == nil {
		t.Fatal("legacy auto notify type should no longer be accepted")
	}
}

func TestEmbyChannelEventPersists(t *testing.T) {
	s, _ := newTestServer(t)
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Config.Notify.Channels) == 0 {
		resp.Config.Notify.Channels = []EditableNotifyChannel{{ID: "ch-test", Name: "测试渠道", Enabled: true, Type: "generic"}}
	}
	channel := &resp.Config.Notify.Channels[0]
	if !containsString(channel.Events, "emby_added") {
		channel.Events = append(channel.Events, "emby_added")
	}
	if _, err := s.saveEditable(&resp.Config); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ch := range loaded.Config.Notify.Channels {
		if ch.ID == channel.ID && containsString(ch.Events, "emby_added") {
			found = true
		}
	}
	if !found {
		t.Fatalf("emby_added event was not persisted for channel %q", channel.ID)
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func TestEmbyExtractMultipart(t *testing.T) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormField("data")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(`{"Event":"system.webhooktest"}`)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	payload, err := embyExtractPayload(writer.FormDataContentType(), buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var incoming embyIncoming
	if err := json.Unmarshal(payload, &incoming); err != nil {
		t.Fatal(err)
	}
	if incoming.Event != "system.webhooktest" {
		t.Fatalf("event = %q", incoming.Event)
	}
}

func TestEmbyTestWebhookForwardsToEnabledChannels(t *testing.T) {
	s, _ := newTestServer(t)
	s.cfg.Emby.Enabled = true
	s.cfg.Server.AccessToken = "emby-secret"
	requests := make(chan string, 4)
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()
	s.cfg.Notify.Channels = []config.NotifyChannel{
		{ID: "emby-on", Name: "Emby on", Enabled: true, Type: "generic", Webhook: webhook.URL, Events: []string{"emby_added"}, PosterEnabled: false},
		{ID: "emby-off", Name: "Emby off", Enabled: true, Type: "generic", Webhook: webhook.URL, Events: []string{"run"}, PosterEnabled: false},
	}
	rec, _ := doRequest(t, s, http.MethodPost, "/api/v1/emby/webhook?token=emby-secret", map[string]any{
		"Event": "system.notificationtest", "Title": "Test Notification", "Description": "Test Description",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("test webhook status = %d body = %s", rec.Code, rec.Body.String())
	}
	select {
	case body := <-requests:
		if !strings.Contains(body, "🎬Emby测试通知") || !strings.Contains(body, "这是一条测试信息") {
			t.Fatalf("test notification body = %q", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("test notification was not forwarded")
	}
	select {
	case extra := <-requests:
		t.Fatalf("channel without emby switch received test notification: %q", extra)
	default:
	}
}

func TestEmbyConnectionTest(t *testing.T) {
	s, _ := newTestServer(t)
	var sawToken string
	emby := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawToken = r.Header.Get("X-Emby-Token")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ServerName":"Test Emby","Version":"4.8.0","ProductName":"Emby Server"}`)
	}))
	defer emby.Close()
	rec, _ := doRequest(t, s, http.MethodPost, "/api/emby/test", map[string]any{
		"server_url": emby.URL, "api_key": "emby-api-key",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("connection test status = %d body = %s", rec.Code, rec.Body.String())
	}
	if sawToken != "emby-api-key" {
		t.Fatalf("API key was not sent to Emby: %q", sawToken)
	}
	if !strings.Contains(rec.Body.String(), `"authenticated":true`) || !strings.Contains(rec.Body.String(), `"version":"4.8.0"`) {
		t.Fatalf("connection test response = %s", rec.Body.String())
	}
}

func TestEmbyAPIEnrichmentMovie(t *testing.T) {
	s, _ := newTestServer(t)
	s.cfg.Emby.ServerURL = "http://emby.test"
	s.cfg.Emby.APIKey = "api-key"
	emby := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Emby-Token") != "api-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/Users") {
			_, _ = io.WriteString(w, `[{"Id":"user-1"}]`)
			return
		}
		_, _ = io.WriteString(w, `{"Id":"movie-1","Type":"Movie","Overview":"API 简介","Genres":["动作","剧情"],"Actors":[{"Name":"演员甲"}],"ProductionYear":2024,"ProviderIds":{"Tmdb":"12345"}}`)
	}))
	defer emby.Close()
	s.cfg.Emby.ServerURL = emby.URL
	event := embyEvent{Kind: "movie", ItemID: "movie-1", Title: "测试电影"}
	s.enrichEmbyFromAPI(s.cfg, &event)
	if event.Overview != "API 简介" || event.Year != 2024 || event.ProviderIDs["Tmdb"] != "12345" || len(event.Actors) != 1 {
		t.Fatalf("API enrichment result = %+v", event)
	}
}

func TestEmbyAPIEnrichmentEpisodeSeries(t *testing.T) {
	s, _ := newTestServer(t)
	emby := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/Users") {
			_, _ = io.WriteString(w, `[{"Id":"user-1"}]`)
			return
		}
		if strings.Contains(r.URL.Path, "/Items/ep-1") {
			_, _ = io.WriteString(w, `{"Id":"ep-1","Name":"第 2 集","Type":"Episode","SeriesName":"测试剧集","SeriesId":"series-1","Overview":"单集简介","ProviderIds":{"Tvdb":"ep-tvdb"}}`)
			return
		}
		if strings.Contains(r.URL.Path, "/Items/series-1") {
			_, _ = io.WriteString(w, `{"Id":"series-1","Name":"测试剧集","Overview":"剧集简介","ProviderIds":{"Tmdb":"99999"},"Genres":["动画"],"Actors":[{"Name":"声优甲"}]}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer emby.Close()
	s.cfg.Emby.ServerURL = emby.URL
	s.cfg.Emby.APIKey = "api-key"
	event := embyEvent{Kind: "episode", ItemID: "ep-1", SeriesName: "测试剧集", Title: "测试剧集", EpisodeName: "第 1 集", Season: 1, Episode: 1}
	s.enrichEmbyFromAPI(s.cfg, &event)
	if event.SeriesProviderIDs["Tmdb"] != "99999" || event.Overview != "单集简介" || len(event.Genres) != 1 || len(event.Actors) != 1 {
		t.Fatalf("episode API enrichment result = %+v", event)
	}
	if event.ProviderIDs["Tvdb"] == "ep-tvdb" {
		t.Fatal("episode ProviderIds must not be treated as series ProviderIds")
	}
}

func TestEmbyAIToolsAccessGate(t *testing.T) {
	s, _ := newTestServer(t)
	base := len(s.aiTools())
	if _, err := s.runAIReadTool("emby_list_libraries", "{}"); err == nil {
		t.Fatal("Emby AI tools should be disabled by default")
	}
	s.cfg.Emby.AIEnabled = true
	if got := len(s.aiTools()); got != base+5 {
		t.Fatalf("AI tools count with Emby = %d, want %d", got, base+5)
	}
	s.cfg.Emby.ServerURL = "http://emby.test"
	s.cfg.Emby.APIKey = "api-key"
	if _, err := s.runAIReadTool("emby_list_libraries", "{}"); err == nil {
		t.Fatal("fake Emby endpoint should be reachable only in a test server")
	}
}

func TestEmbyAIReadTools(t *testing.T) {
	s, _ := newTestServer(t)
	emby := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/Library/VirtualFolders"):
			_, _ = io.WriteString(w, `[{"Name":"电影","ItemId":"lib-1","CollectionType":"movies"},{"Name":"剧集","ItemId":"lib-2","CollectionType":"tvshows"}]`)
		case strings.HasSuffix(r.URL.Path, "/Sessions"):
			_, _ = io.WriteString(w, `[{"Id":"s1","UserName":"Ada","DeviceName":"Web","Client":"Emby Web","PlayState":{"PositionTicks":1200000000,"IsPaused":false},"NowPlayingItem":{"Id":"m1","Name":"测试电影","Type":"Movie"}}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer emby.Close()
	s.cfg.Emby.Enabled = true
	s.cfg.Emby.AIEnabled = true
	s.cfg.Emby.APIKey = "api-key"
	s.cfg.Emby.ServerURL = emby.URL
	libraries, err := s.runAIReadTool("emby_list_libraries", "{}")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(libraries)
	if !strings.Contains(string(data), "电影") || !strings.Contains(string(data), "lib-2") {
		t.Fatalf("libraries result = %s", data)
	}
	playback, err := s.runAIReadTool("emby_get_playback", "{}")
	if err != nil {
		t.Fatal(err)
	}
	data, _ = json.Marshal(playback)
	if !strings.Contains(string(data), "Ada") || !strings.Contains(string(data), "120") {
		t.Fatalf("playback result = %s", data)
	}
}

func TestBotAutoSaveConfigPersists(t *testing.T) {
	s, _ := newTestServer(t)
	resp, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	resp.Config.Offline.BotSaveCid = "bot-folder-cid"
	if len(resp.Config.Notify.Channels) == 0 {
		resp.Config.Notify.Channels = []EditableNotifyChannel{{ID: "tg-test", Name: "Telegram", Enabled: true, Type: "telegram"}}
	}
	resp.Config.Notify.Channels[0].AutoSaveEnabled = true
	if _, err := s.saveEditable(&resp.Config); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.loadEditable()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Config.Offline.BotSaveCid != "bot-folder-cid" || !loaded.Config.Notify.Channels[0].AutoSaveEnabled {
		t.Fatalf("bot auto-save config not persisted: offline=%q channel=%+v", loaded.Config.Offline.BotSaveCid, loaded.Config.Notify.Channels[0])
	}
}
