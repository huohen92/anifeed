package webui

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
)

const (
	embyDefaultMergeWindow  = 30
	embyDefaultDedupeWindow = 60
	embyQueueSize           = 64
	embyMaxPendingBatches   = 256
	embyMaxDedupeEntries    = 2048
	embyMaxWebhookBytes     = 512 * 1024
)

type embyEvent struct {
	Kind              string
	ItemID            string
	Title             string
	EpisodeName       string
	SeriesName        string
	EpisodeNames      []string
	Season            int
	Episode           int
	Episodes          []embyEpisode
	Overview          string
	Date              string
	Year              int
	Rating            float64
	Poster            string
	TMDBID            string
	TMDBURL           string
	ServerName        string
	ServerURL         string
	ServerType        string
	ServerID          string
	Genres            []string
	Actors            []string
	Fingerprint       string
	ProviderIDs       map[string]string
	SeriesProviderIDs map[string]string
}

type embyEpisode struct {
	Number int
	Name   string
}

type embyBatch struct {
	Event    embyEvent
	Episodes []embyEpisode
	Deadline time.Time
}

type embyIncomingItem struct {
	ID                string            `json:"Id"`
	Name              string            `json:"Name"`
	Type              string            `json:"Type"`
	SeriesName        string            `json:"SeriesName"`
	SeriesID          string            `json:"SeriesId"`
	Overview          string            `json:"Overview"`
	PremiereDate      string            `json:"PremiereDate"`
	ProductionYear    int               `json:"ProductionYear"`
	ParentIndexNumber int               `json:"ParentIndexNumber"`
	IndexNumber       int               `json:"IndexNumber"`
	ProviderIds       map[string]string `json:"ProviderIds"`
	SeriesProviderIds map[string]string `json:"SeriesProviderIds"`
	Genres            []string          `json:"Genres"`
	Actors            []struct {
		Name string `json:"Name"`
	} `json:"Actors"`
	ImageTags map[string]string `json:"ImageTags"`
}

type embyIncomingServer struct {
	Name    string `json:"Name"`
	ID      string `json:"Id"`
	Version string `json:"Version"`
	Type    string `json:"Type"`
	URL     string `json:"Url"`
}

type embyIncoming struct {
	Event            string             `json:"Event"`
	NotificationType string             `json:"NotificationType"`
	ItemType         string             `json:"ItemType"`
	Name             string             `json:"Name"`
	SeriesName       string             `json:"SeriesName"`
	SeasonNumber     int                `json:"SeasonNumber"`
	EpisodeNumber    int                `json:"EpisodeNumber"`
	Title            string             `json:"Title"`
	Description      string             `json:"Description"`
	ItemID           string             `json:"ItemId"`
	ProviderTmdb     string             `json:"Provider_tmdb"`
	ProviderImdb     string             `json:"Provider_imdb"`
	ProviderTvdb     string             `json:"Provider_tvdb"`
	ServerName       string             `json:"ServerName"`
	ServerURL        string             `json:"ServerUrl"`
	ServerID         string             `json:"ServerId"`
	Item             embyIncomingItem   `json:"Item"`
	Server           embyIncomingServer `json:"Server"`
}

func embyProviderID(ids map[string]string, key string) string {
	if ids == nil {
		return ""
	}
	for name, value := range ids {
		if strings.EqualFold(strings.TrimSpace(name), key) {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func embyYearFromDate(value string) int {
	value = strings.TrimSpace(value)
	if len(value) >= 4 {
		if year, err := strconv.Atoi(value[:4]); err == nil {
			return year
		}
	}
	return 0
}

func embyAsString(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func embyParseIncoming(in *embyIncoming) (embyEvent, bool) {
	if in == nil {
		return embyEvent{}, false
	}
	// Emby sends library.new; Jellyfin's generic webhook uses ItemAdded.
	isJellyfin := strings.TrimSpace(in.NotificationType) != ""
	if isJellyfin {
		if !strings.EqualFold(strings.TrimSpace(in.NotificationType), "ItemAdded") {
			return embyEvent{}, false
		}
	} else if !strings.EqualFold(strings.TrimSpace(in.Event), "library.new") {
		return embyEvent{}, false
	}
	itemType := strings.TrimSpace(in.Item.Type)
	if itemType == "" {
		itemType = strings.TrimSpace(in.ItemType)
	}
	if !strings.EqualFold(itemType, "Movie") && !strings.EqualFold(itemType, "Episode") {
		return embyEvent{}, false
	}
	item := in.Item
	if item.Name == "" {
		item.Name = in.Name
	}
	if item.SeriesName == "" {
		item.SeriesName = in.SeriesName
	}
	if item.SeriesName == "" {
		item.SeriesName = item.Name
	}
	if item.ParentIndexNumber == 0 {
		item.ParentIndexNumber = in.SeasonNumber
	}
	if item.IndexNumber == 0 {
		item.IndexNumber = in.EpisodeNumber
	}
	if item.SeriesID == "" {
		item.SeriesID = in.Item.SeriesID
	}
	if item.ID == "" {
		item.ID = in.Item.ID
	}
	if in.ItemID != "" && item.ID == "" {
		item.ID = in.ItemID
	}
	if item.ProviderIds == nil {
		item.ProviderIds = map[string]string{}
	}
	if in.ProviderTmdb != "" {
		item.ProviderIds["Tmdb"] = in.ProviderTmdb
	}
	if in.ProviderImdb != "" {
		item.ProviderIds["Imdb"] = in.ProviderImdb
	}
	if in.ProviderTvdb != "" {
		item.ProviderIds["Tvdb"] = in.ProviderTvdb
	}
	server := in.Server
	if server.Name == "" {
		server.Name = in.ServerName
	}
	if server.URL == "" {
		server.URL = in.ServerURL
	}
	if server.ID == "" {
		server.ID = in.ServerID
	}
	serverType := "Emby"
	if isJellyfin {
		serverType = "Jellyfin"
	} else if strings.TrimSpace(server.Type) != "" {
		serverType = strings.TrimSpace(server.Type)
	}
	ev := embyEvent{
		Kind:        strings.ToLower(itemType),
		ItemID:      strings.TrimSpace(item.ID),
		Title:       strings.TrimSpace(item.Name),
		EpisodeName: strings.TrimSpace(item.Name),
		SeriesName:  strings.TrimSpace(item.SeriesName),
		Season:      item.ParentIndexNumber,
		Episode:     item.IndexNumber,
		Overview:    strings.TrimSpace(item.Overview),
		Date:        strings.TrimSpace(item.PremiereDate),
		Year:        item.ProductionYear,
		ServerName:  strings.TrimSpace(server.Name),
		ServerURL:   strings.TrimSpace(server.URL),
		ServerType:  serverType,
		ServerID:    strings.TrimSpace(server.ID),
		ProviderIDs: item.ProviderIds, SeriesProviderIDs: item.SeriesProviderIds,
	}
	if ev.Year == 0 {
		ev.Year = embyYearFromDate(ev.Date)
	}
	for _, genre := range item.Genres {
		if value := strings.TrimSpace(genre); value != "" {
			ev.Genres = append(ev.Genres, value)
		}
	}
	for _, actor := range item.Actors {
		if value := strings.TrimSpace(actor.Name); value != "" {
			ev.Actors = append(ev.Actors, value)
		}
	}
	if ev.Kind == "episode" {
		ev.Title = ev.SeriesName
	}
	if ev.Kind == "movie" {
		ev.Fingerprint = "movie:" + strings.TrimSpace(embyProviderID(item.ProviderIds, "Tmdb")) + ":" + strings.TrimSpace(ev.Title)
	} else {
		ev.Fingerprint = fmt.Sprintf("episode:%s:%d:%d", strings.TrimSpace(ev.SeriesName), ev.Season, ev.Episode)
	}
	return ev, true
}

func embyExtractPayload(contentType string, body []byte) ([]byte, error) {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	trimmed := bytes.TrimSpace(body)
	if strings.HasPrefix(ct, "multipart/form-data") {
		payload, err := embyMultipartPayload(contentType, body)
		if err == nil {
			return payload, nil
		}
		if len(trimmed) > 0 && trimmed[0] == '{' {
			return trimmed, nil
		}
		return nil, err
	}
	if len(trimmed) > 0 && trimmed[0] == '{' {
		return trimmed, nil
	}
	// Some Emby versions label the request application/json but still wrap the
	// body in a single multipart form-data part named "data".
	if len(trimmed) > 0 && bytes.HasPrefix(trimmed, []byte("--")) {
		firstLine := string(trimmed)
		if idx := strings.IndexAny(firstLine, "\r\n"); idx > 0 {
			firstLine = firstLine[:idx]
		}
		boundary := strings.TrimPrefix(strings.TrimSpace(firstLine), "--")
		if boundary != "" {
			payload, err := embyMultipartPayload("multipart/form-data; boundary="+boundary, body)
			if err == nil {
				return payload, nil
			}
		}
	}
	if idx := bytes.IndexByte(body, '{'); idx >= 0 {
		if end := bytes.LastIndexByte(body, '}'); end > idx {
			return bytes.TrimSpace(body[idx : end+1]), nil
		}
	}
	return trimmed, nil
}

func embyMultipartPayload(contentType string, body []byte) ([]byte, error) {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, err
	}
	boundary := params["boundary"]
	if boundary == "" {
		return nil, fmt.Errorf("multipart missing boundary")
	}
	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		data, readErr := io.ReadAll(io.LimitReader(part, embyMaxWebhookBytes))
		_ = part.Close()
		if readErr != nil {
			return nil, readErr
		}
		name := strings.TrimSpace(part.FormName())
		if name == "data" || name == "" || bytes.Contains(data, []byte(`"Event"`)) || bytes.Contains(data, []byte(`"NotificationType"`)) {
			if len(bytes.TrimSpace(data)) > 0 {
				return bytes.TrimSpace(data), nil
			}
		}
	}
	return nil, fmt.Errorf("multipart body missing data part")
}

func embyIsTestWebhook(in *embyIncoming) bool {
	if in == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(in.Event), "system.webhooktest") || strings.EqualFold(strings.TrimSpace(in.Event), "system.notificationtest") || strings.EqualFold(strings.TrimSpace(in.NotificationType), "Test")
}

func (s *Server) sendEmbyTestNotification(cfg *config.Config) {
	const title = "Emby测试通知"
	text := "🎬Emby测试通知\n这是一条测试信息"
	sent := 0
	for _, ch := range cfg.Notify.EffectiveChannels() {
		if !ch.Enabled || !channelEventEnabled(ch, "emby_added") || strings.EqualFold(ch.Type, "trigger") {
			continue
		}
		s.sendChannelMessage(cfg, ch, text)
		sent++
		log.Printf("[emby] test notification sent channel=%s type=%s title=%s", ch.Name, ch.Type, title)
	}
	if config.TriggerEventEnabled(cfg.Notify, "emby_added") {
		if err := s.sendTriggerWebhook(cfg.Notify, "emby_added", title, "success", text, map[string]any{"test": true, "event": "emby_added"}); err != nil {
			log.Printf("[emby] test trigger webhook failed: %v", err)
		} else {
			log.Printf("[notify] 触发 Webhook 已发送 event=emby_added (test)")
		}
	}
	log.Printf("[emby] test webhook processed title=%s channels=%d", title, sent)
}

type embyTestRequest struct {
	ServerURL string `json:"server_url"`
	APIKey    string `json:"api_key"`
}

func (s *Server) handleEmbyTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload embyTestRequest
	if err := decodeJSON(w, r, &payload); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	serverURL := strings.TrimSpace(payload.ServerURL)
	apiKey := strings.TrimSpace(payload.APIKey)
	if serverURL == "" {
		cfg := s.configSnapshot()
		if cfg != nil {
			serverURL = strings.TrimSpace(cfg.Emby.ServerURL)
			if apiKey == "" {
				apiKey = strings.TrimSpace(cfg.Emby.APIKey)
			}
		}
	}
	if serverURL == "" {
		writeAPIError(w, http.StatusBadRequest, "请填写 Emby/Jellyfin 服务器地址")
		return
	}
	parsed, err := url.Parse(serverURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		writeAPIError(w, http.StatusBadRequest, "服务器地址必须是 http 或 https 地址")
		return
	}
	serverURL = strings.TrimRight(serverURL, "/")
	path := "/System/Info/Public"
	if apiKey != "" {
		path = "/System/Info"
	}
	start := time.Now()
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, serverURL+path, nil)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "无法创建连接请求")
		return
	}
	if apiKey != "" {
		req.Header.Set("X-Emby-Token", apiKey)
		req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%q", apiKey))
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[emby] connection test failed url=%s: %v", serverURL, err)
		writeAPIError(w, http.StatusBadGateway, "连接失败: "+err.Error())
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("[emby] connection test HTTP %d url=%s", resp.StatusCode, serverURL)
		writeAPIError(w, http.StatusBadGateway, fmt.Sprintf("Emby/Jellyfin 返回 HTTP %d", resp.StatusCode))
		return
	}
	var info struct {
		ServerName  string `json:"ServerName"`
		Version     string `json:"Version"`
		ProductName string `json:"ProductName"`
	}
	_ = json.Unmarshal(body, &info)
	latency := time.Since(start).Milliseconds()
	log.Printf("[emby] connection test ok server=%s version=%s api_key=%t", serverURL, info.Version, apiKey != "")
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "server_name": info.ServerName, "version": info.Version,
		"product_name": info.ProductName, "latency_ms": latency, "authenticated": apiKey != "",
	})
}

func (s *Server) handleEmbyWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg := s.configSnapshot()
	if cfg == nil || !cfg.Emby.Enabled {
		log.Printf("[emby] webhook rejected: notifications disabled remote=%s", r.RemoteAddr)
		http.Error(w, "emby notifications disabled", http.StatusNotFound)
		return
	}
	expected := strings.TrimSpace(cfg.Server.AccessToken)
	provided := strings.TrimSpace(r.URL.Query().Get("token"))
	if expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) != 1 {
		log.Printf("[emby] webhook rejected: invalid token remote=%s", r.RemoteAddr)
		http.Error(w, "invalid token", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, embyMaxWebhookBytes)
	body, err := io.ReadAll(io.LimitReader(r.Body, embyMaxWebhookBytes))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	payload, err := embyExtractPayload(r.Header.Get("Content-Type"), body)
	if err != nil {
		log.Printf("[emby] webhook payload parse failed remote=%s: %v", r.RemoteAddr, err)
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	var incoming embyIncoming
	if err := json.Unmarshal(payload, &incoming); err != nil {
		log.Printf("[emby] webhook invalid json remote=%s: %v", r.RemoteAddr, err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	log.Printf("[emby] webhook received event=%q notification=%q itemType=%q name=%q remote=%s", incoming.Event, incoming.NotificationType, incoming.ItemType, firstNonEmpty(incoming.Title, incoming.Item.Name, incoming.Name), r.RemoteAddr)
	if embyIsTestWebhook(&incoming) {
		s.sendEmbyTestNotification(cfg)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
		return
	}
	event, ok := embyParseIncoming(&incoming)
	if !ok {
		// Acknowledge unsupported Emby events so the webhook endpoint does not retry them.
		log.Printf("[emby] webhook ignored unsupported event=%q notification=%q itemType=%q", incoming.Event, incoming.NotificationType, incoming.ItemType)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ignored"))
		return
	}
	log.Printf("[emby] webhook accepted kind=%s title=%s season=%d episode=%d", event.Kind, event.Title, event.Season, event.Episode)
	mergeWindow := time.Duration(cfg.Emby.MergeWindowSeconds) * time.Second
	if mergeWindow <= 0 {
		mergeWindow = time.Duration(embyDefaultMergeWindow) * time.Second
	}
	dedupeWindow := time.Duration(cfg.Emby.DedupeWindowSeconds) * time.Second
	if dedupeWindow <= 0 {
		dedupeWindow = time.Duration(embyDefaultDedupeWindow) * time.Second
	}
	if !s.acceptEmbyEvent(event, mergeWindow, dedupeWindow) {
		log.Printf("[emby] duplicate or queue-full event ignored: %s", event.Title)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) acceptEmbyEvent(event embyEvent, mergeWindow, dedupeWindow time.Duration) bool {
	now := time.Now()
	s.embyMu.Lock()
	if s.embyDedup == nil {
		s.embyDedup = make(map[string]time.Time)
	}
	if s.embyPending == nil {
		s.embyPending = make(map[string]*embyBatch)
	}
	for key, at := range s.embyDedup {
		if now.Sub(at) > dedupeWindow {
			delete(s.embyDedup, key)
		}
	}
	if len(s.embyDedup) >= embyMaxDedupeEntries {
		for key := range s.embyDedup {
			delete(s.embyDedup, key)
			if len(s.embyDedup) < embyMaxDedupeEntries {
				break
			}
		}
	}
	if _, exists := s.embyDedup[event.Fingerprint]; exists {
		s.embyMu.Unlock()
		log.Printf("[emby] duplicate event ignored kind=%s title=%s", event.Kind, event.Title)
		return false
	}
	s.embyDedup[event.Fingerprint] = now
	if event.Kind != "episode" {
		s.embyMu.Unlock()
		queued := s.enqueueEmby(event)
		if queued {
			log.Printf("[emby] movie queued title=%s", event.Title)
		}
		return queued
	}
	key := fmt.Sprintf("%s|%d", event.SeriesName, event.Season)
	batch := s.embyPending[key]
	if batch == nil {
		if len(s.embyPending) >= embyMaxPendingBatches {
			for oldKey, old := range s.embyPending {
				delete(s.embyPending, oldKey)
				oldEvent := old.Event
				oldEvent.Episodes = old.Episodes
				s.embyMu.Unlock()
				_ = s.enqueueEmby(oldEvent)
				s.embyMu.Lock()
				break
			}
		}
		batch = &embyBatch{Event: event, Deadline: now.Add(mergeWindow)}
		s.embyPending[key] = batch
	}
	batch.Deadline = now.Add(mergeWindow)
	if !embyContainsEpisode(batch.Episodes, event.Episode) {
		batch.Episodes = append(batch.Episodes, embyEpisode{Number: event.Episode, Name: event.EpisodeName})
	}
	s.embyMu.Unlock()
	log.Printf("[emby] episode queued series=%s season=%d episode=%d window=%s", event.SeriesName, event.Season, event.Episode, mergeWindow)
	return true
}

func embyContainsEpisode(episodes []embyEpisode, number int) bool {
	for _, episode := range episodes {
		if episode.Number == number {
			return true
		}
	}
	return false
}

func (s *Server) enqueueEmby(event embyEvent) bool {
	if s.embyQueue == nil {
		return false
	}
	select {
	case s.embyQueue <- event:
		return true
	default:
		log.Printf("[emby] notification queue full; dropped event=%s", event.Title)
		return false
	}
}

func (s *Server) startEmbyBatchLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			var ready []embyEvent
			s.embyMu.Lock()
			for key, batch := range s.embyPending {
				if !now.Before(batch.Deadline) {
					event := batch.Event
					event.Episodes = append([]embyEpisode(nil), batch.Episodes...)
					ready = append(ready, event)
					delete(s.embyPending, key)
				}
			}
			s.embyMu.Unlock()
			for _, event := range ready {
				log.Printf("[emby] batch flushed series=%s season=%d episodes=%d", event.SeriesName, event.Season, len(event.Episodes))
				s.enqueueEmby(event)
			}
		}
	}
}

func (s *Server) startEmbyWorker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-s.embyQueue:
			if err := s.processEmbyEvent(event); err != nil {
				log.Printf("[emby] process failed title=%s: %v", event.Title, err)
			}
		}
	}
}

func (s *Server) processEmbyEvent(event embyEvent) error {
	cfg := s.configSnapshot()
	if cfg == nil || !cfg.Emby.Enabled {
		return nil
	}
	s.enrichEmbyFromAPI(cfg, &event)
	s.enrichEmbyEvent(cfg, &event)
	log.Printf("[emby] event processing kind=%s title=%s tmdb=%s", event.Kind, event.Title, event.TMDBID)
	s.sendEmbyNotification(cfg, event)
	log.Printf("[emby] library event processed title=%s type=%s", event.Title, event.Kind)
	return nil
}

type embyAPIItem struct {
	ID                string            `json:"Id"`
	Name              string            `json:"Name"`
	Type              string            `json:"Type"`
	SeriesName        string            `json:"SeriesName"`
	SeriesID          string            `json:"SeriesId"`
	Overview          string            `json:"Overview"`
	PremiereDate      string            `json:"PremiereDate"`
	ProductionYear    int               `json:"ProductionYear"`
	ParentIndexNumber int               `json:"ParentIndexNumber"`
	IndexNumber       int               `json:"IndexNumber"`
	ProviderIds       map[string]string `json:"ProviderIds"`
	SeriesProviderIds map[string]string `json:"SeriesProviderIds"`
	Genres            []string          `json:"Genres"`
	Actors            []struct {
		Name string `json:"Name"`
	} `json:"Actors"`
	People []struct {
		Name string `json:"Name"`
		Type string `json:"Type"`
	} `json:"People"`
}

type embyTMDBDetail struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	Name         string  `json:"name"`
	Overview     string  `json:"overview"`
	VoteAverage  float64 `json:"vote_average"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date"`
	FirstAirDate string  `json:"first_air_date"`
	Genres       []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Credits struct {
		Cast []struct {
			Name string `json:"name"`
		} `json:"cast"`
	} `json:"credits"`
}

type embyTMDBEpisode struct {
	Name        string  `json:"name"`
	Overview    string  `json:"overview"`
	StillPath   string  `json:"still_path"`
	AirDate     string  `json:"air_date"`
	VoteAverage float64 `json:"vote_average"`
}

func (s *Server) embyAPIUserID(cfg *config.Config) (string, error) {
	cacheKey := strings.TrimSpace(cfg.Emby.ServerURL) + "\x00" + cfg.Emby.APIKey
	s.embyAPIMu.Lock()
	if s.embyAPICacheKey == cacheKey && s.embyAPIUserCache != "" {
		id := s.embyAPIUserCache
		s.embyAPIMu.Unlock()
		return id, nil
	}
	s.embyAPIMu.Unlock()
	base := strings.TrimRight(strings.TrimSpace(cfg.Emby.ServerURL), "/")
	req, err := http.NewRequest(http.MethodGet, base+"/Users", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("X-Emby-Token", cfg.Emby.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%q", cfg.Emby.APIKey))
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("Emby users HTTP %d", resp.StatusCode)
	}
	var users []struct {
		ID string `json:"Id"`
	}
	if err := json.Unmarshal(body, &users); err != nil {
		return "", err
	}
	if len(users) == 0 || strings.TrimSpace(users[0].ID) == "" {
		return "", fmt.Errorf("Emby API 未返回用户")
	}
	id := strings.TrimSpace(users[0].ID)
	s.embyAPIMu.Lock()
	s.embyAPICacheKey = cacheKey
	s.embyAPIUserCache = id
	s.embyAPIMu.Unlock()
	return id, nil
}

func (s *Server) embyAPIGetItem(cfg *config.Config, itemID string) (*embyAPIItem, error) {
	if cfg == nil || strings.TrimSpace(cfg.Emby.ServerURL) == "" || strings.TrimSpace(cfg.Emby.APIKey) == "" || strings.TrimSpace(itemID) == "" {
		return nil, fmt.Errorf("Emby API 连接未配置")
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.Emby.ServerURL), "/")
	userID, err := s.embyAPIUserID(cfg)
	if err != nil {
		return nil, err
	}
	values := url.Values{}
	values.Set("Fields", "ProviderIds,SeriesProviderIds,Overview,Genres,Actors,People,ProductionYear,PremiereDate,SeriesName,SeriesId,ParentIndexNumber,IndexNumber")
	target := base + "/Users/" + url.PathEscape(userID) + "/Items/" + url.PathEscape(strings.TrimSpace(itemID)) + "?" + values.Encode()
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Emby-Token", cfg.Emby.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%q", cfg.Emby.APIKey))
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Emby API HTTP %d", resp.StatusCode)
	}
	var item embyAPIItem
	if err := json.Unmarshal(body, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

func mergeEmbyProviderIDs(dst map[string]string, src map[string]string) {
	for key, value := range src {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := dst[key]; !exists || strings.TrimSpace(dst[key]) == "" {
			dst[key] = value
		}
	}
}

func embyAPIActors(item *embyAPIItem) []string {
	if item == nil {
		return nil
	}
	result := make([]string, 0, 5)
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] || len(result) >= 5 {
			return
		}
		seen[name] = true
		result = append(result, name)
	}
	for _, actor := range item.Actors {
		add(actor.Name)
	}
	for _, person := range item.People {
		if strings.EqualFold(strings.TrimSpace(person.Type), "Actor") {
			add(person.Name)
		}
	}
	return result
}

func (s *Server) enrichEmbyFromAPI(cfg *config.Config, event *embyEvent) {
	if cfg == nil || event == nil || cfg.Emby.APIKey == "" || cfg.Emby.ServerURL == "" || event.ItemID == "" {
		return
	}
	item, err := s.embyAPIGetItem(cfg, event.ItemID)
	if err != nil {
		log.Printf("[emby] API enrichment failed title=%s: %v", event.Title, err)
		return
	}
	if event.Kind == "movie" {
		if event.ProviderIDs == nil {
			event.ProviderIDs = map[string]string{}
		}
		mergeEmbyProviderIDs(event.ProviderIDs, item.ProviderIds)
	}
	if event.Kind == "episode" {
		if event.SeriesProviderIDs == nil {
			event.SeriesProviderIDs = map[string]string{}
		}
		mergeEmbyProviderIDs(event.SeriesProviderIDs, item.SeriesProviderIds)
		if event.EpisodeName == "" && strings.TrimSpace(item.Name) != "" {
			event.EpisodeName = strings.TrimSpace(item.Name)
		}
		if event.SeriesName == "" {
			event.SeriesName = strings.TrimSpace(item.SeriesName)
		}
		if event.Season == 0 && item.ParentIndexNumber > 0 {
			event.Season = item.ParentIndexNumber
		}
		if event.Episode == 0 && item.IndexNumber > 0 {
			event.Episode = item.IndexNumber
		}
		if event.Overview == "" {
			event.Overview = strings.TrimSpace(item.Overview)
		}
		s.enrichEmbySeriesFromAPI(cfg, event, item.SeriesID)
		if event.SeriesName == "" {
			event.SeriesName = strings.TrimSpace(item.SeriesName)
		}
	}
	if event.Overview == "" {
		event.Overview = strings.TrimSpace(item.Overview)
	}
	if event.Year == 0 {
		event.Year = item.ProductionYear
		if event.Year == 0 {
			event.Year = embyYearFromDate(item.PremiereDate)
		}
	}
	if event.Date == "" {
		event.Date = strings.TrimSpace(item.PremiereDate)
	}
	if len(event.Genres) == 0 && len(item.Genres) > 0 {
		for _, genre := range item.Genres {
			if value := strings.TrimSpace(genre); value != "" {
				event.Genres = append(event.Genres, value)
			}
		}
	}
	if len(event.Actors) == 0 {
		event.Actors = embyAPIActors(item)
	}
	log.Printf("[emby] API enrichment title=%s provider_tmdb=%s", event.Title, embyProviderIDFromPayload(event))
}

func (s *Server) enrichEmbySeriesFromAPI(cfg *config.Config, event *embyEvent, seriesID string) {
	if event == nil || strings.TrimSpace(seriesID) == "" || embySeriesIDFromEvent(event) != "" {
		return
	}
	series, err := s.embyAPIGetItem(cfg, seriesID)
	if err != nil {
		return
	}
	if event.SeriesProviderIDs == nil {
		event.SeriesProviderIDs = map[string]string{}
	}
	mergeEmbyProviderIDs(event.SeriesProviderIDs, series.ProviderIds)
	if event.SeriesName == "" {
		event.SeriesName = strings.TrimSpace(series.Name)
	}
	if event.Overview == "" {
		event.Overview = strings.TrimSpace(series.Overview)
	}
	if event.Year == 0 {
		event.Year = series.ProductionYear
		if event.Year == 0 {
			event.Year = embyYearFromDate(series.PremiereDate)
		}
	}
	if event.Date == "" {
		event.Date = strings.TrimSpace(series.PremiereDate)
	}
	if len(event.Genres) == 0 && len(series.Genres) > 0 {
		for _, genre := range series.Genres {
			if value := strings.TrimSpace(genre); value != "" {
				event.Genres = append(event.Genres, value)
			}
		}
	}
	if len(event.Actors) == 0 {
		event.Actors = embyAPIActors(series)
	}
}

func (s *Server) enrichEmbyEvent(cfg *config.Config, event *embyEvent) {
	if cfg == nil {
		return
	}
	if event.ServerURL == "" {
		event.ServerURL = strings.TrimSpace(cfg.Emby.ServerURL)
	}
	if event.Kind == "movie" {
		if event.Title == "" {
			return
		}
		event.TMDBURL = ""
		if cfg.TMDB.APIKey == "" {
			return
		}
		id := embyProviderIDFromPayload(event)
		if id == "" {
			if results, err := s.searchTMDB(cfg.TMDB, event.Title, "movie"); err == nil && len(results) > 0 {
				if best, score := bestTMDBMatch(event.Title, results); score > 0 {
					id = strconv.Itoa(best.ID)
				}
			}
		}
		if id == "" {
			return
		}
		event.TMDBID = id
		event.TMDBURL = "https://www.themoviedb.org/movie/" + id
		values := url.Values{}
		values.Set("api_key", cfg.TMDB.APIKey)
		values.Set("language", "zh-CN")
		values.Set("append_to_response", "credits")
		var detail embyTMDBDetail
		if err := s.fetchTMDB(cfg.TMDB, "/3/movie/"+url.PathEscape(id), values, &detail); err != nil {
			return
		}
		event.Title = firstNonEmpty(detail.Title, event.Title)
		event.Overview = firstNonEmpty(detail.Overview, event.Overview)
		if detail.ReleaseDate != "" {
			event.Date = detail.ReleaseDate
			if event.Year == 0 {
				event.Year = embyYearFromDate(detail.ReleaseDate)
			}
		}
		if detail.VoteAverage > 0 {
			event.Rating = detail.VoteAverage
		}
		if detail.PosterPath != "" {
			event.Poster = tmdbImageURL(cfg.TMDB.Image, detail.PosterPath, "w500")
		}
		if len(detail.Genres) > 0 {
			event.Genres = event.Genres[:0]
			for _, genre := range detail.Genres {
				if strings.TrimSpace(genre.Name) != "" {
					event.Genres = append(event.Genres, strings.TrimSpace(genre.Name))
				}
			}
		}
		if len(detail.Credits.Cast) > 0 {
			event.Actors = event.Actors[:0]
			for _, actor := range detail.Credits.Cast {
				if value := strings.TrimSpace(actor.Name); value != "" {
					event.Actors = append(event.Actors, value)
				}
				if len(event.Actors) >= 5 {
					break
				}
			}
		}
		return
	}
	// Episode: resolve series ID, series metadata, then each episode.
	seriesID := embySeriesIDFromEvent(event)
	if cfg.TMDB.APIKey != "" && seriesID == "" {
		query := firstNonEmpty(event.SeriesName, event.Title)
		if results, err := s.searchTMDB(cfg.TMDB, query, "tv"); err == nil && len(results) > 0 {
			if best, score := bestTMDBMatch(query, results); score > 0 {
				seriesID = strconv.Itoa(best.ID)
			}
		}
	}
	if seriesID != "" {
		event.TMDBID = seriesID
	}
	if cfg.TMDB.APIKey != "" && seriesID != "" {
		values := url.Values{}
		values.Set("api_key", cfg.TMDB.APIKey)
		values.Set("language", "zh-CN")
		values.Set("append_to_response", "credits")
		var detail embyTMDBDetail
		if err := s.fetchTMDB(cfg.TMDB, "/3/tv/"+url.PathEscape(seriesID), values, &detail); err == nil {
			event.Title = firstNonEmpty(detail.Name, event.SeriesName, event.Title)
			event.SeriesName = firstNonEmpty(event.SeriesName, detail.Name)
			event.Overview = firstNonEmpty(event.Overview, detail.Overview)
			if detail.FirstAirDate != "" {
				event.Date = detail.FirstAirDate
				if event.Year == 0 {
					event.Year = embyYearFromDate(detail.FirstAirDate)
				}
			}
			if detail.VoteAverage > 0 {
				event.Rating = detail.VoteAverage
			}
			if detail.PosterPath != "" {
				event.Poster = tmdbImageURL(cfg.TMDB.Image, detail.PosterPath, "w500")
			}
			if len(detail.Genres) > 0 {
				event.Genres = event.Genres[:0]
				for _, genre := range detail.Genres {
					if strings.TrimSpace(genre.Name) != "" {
						event.Genres = append(event.Genres, strings.TrimSpace(genre.Name))
					}
				}
			}
			if len(detail.Credits.Cast) > 0 {
				event.Actors = event.Actors[:0]
				for _, actor := range detail.Credits.Cast {
					if value := strings.TrimSpace(actor.Name); value != "" {
						event.Actors = append(event.Actors, value)
					}
					if len(event.Actors) >= 5 {
						break
					}
				}
			}
			event.TMDBURL = "https://www.themoviedb.org/tv/" + seriesID
			if len(event.Episodes) > 0 {
				for i := range event.Episodes {
					ep := &event.Episodes[i]
					ev := url.Values{}
					ev.Set("api_key", cfg.TMDB.APIKey)
					ev.Set("language", "zh-CN")
					var episode embyTMDBEpisode
					path := fmt.Sprintf("/3/tv/%s/season/%d/episode/%d", url.PathEscape(seriesID), event.Season, ep.Number)
					if err := s.fetchTMDB(cfg.TMDB, path, ev, &episode); err == nil {
						if strings.TrimSpace(episode.Name) != "" {
							ep.Name = strings.TrimSpace(episode.Name)
						}
						if strings.TrimSpace(episode.Overview) != "" && len(event.Episodes) == 1 {
							event.Overview = strings.TrimSpace(episode.Overview)
						}
						if event.Poster == "" && episode.StillPath != "" {
							event.Poster = tmdbImageURL(cfg.TMDB.Image, episode.StillPath, "w500")
						}
					}
				}
			}
		}
	}
}

func embyProviderIDFromPayload(event *embyEvent) string {
	return firstNonEmpty(event.TMDBID, embyProviderID(event.ProviderIDs, "Tmdb"))
}

func embySeriesIDFromEvent(event *embyEvent) string {
	return firstNonEmpty(embyProviderID(event.SeriesProviderIDs, "Tmdb"), embyProviderID(event.ProviderIDs, "Tmdb"), event.TMDBID)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func embyEpisodeLabel(event embyEvent) string {
	if len(event.Episodes) == 0 {
		if event.Episode > 0 {
			return fmt.Sprintf("S%02dE%02d", event.Season, event.Episode)
		}
		return ""
	}
	numbers := make([]int, 0, len(event.Episodes))
	for _, ep := range event.Episodes {
		numbers = append(numbers, ep.Number)
	}
	sort.Ints(numbers)
	if len(numbers) == 1 {
		return fmt.Sprintf("S%02dE%02d", event.Season, numbers[0])
	}
	contiguous := true
	for i := 1; i < len(numbers); i++ {
		if numbers[i] != numbers[i-1]+1 {
			contiguous = false
			break
		}
	}
	if contiguous {
		return fmt.Sprintf("S%02dE%02d-E%02d", event.Season, numbers[0], numbers[len(numbers)-1])
	}
	parts := make([]string, len(numbers))
	for i, number := range numbers {
		parts[i] = fmt.Sprintf("E%02d", number)
	}
	return fmt.Sprintf("S%02d %s", event.Season, strings.Join(parts, ", "))
}

func (s *Server) sendEmbyNotification(cfg *config.Config, event embyEvent) {
	poster := event.Poster
	for _, ch := range cfg.Notify.EffectiveChannels() {
		if !ch.Enabled || !channelEventEnabled(ch, "emby_added") || strings.EqualFold(ch.Type, "trigger") {
			continue
		}
		template := embyTemplateForChannel(ch, event)
		text := renderNotifyTemplate(template, embyTemplateFields(event))
		if strings.EqualFold(strings.TrimSpace(ch.Type), "wecom_ws") {
			text = cleanEmbyMarkdown(text)
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		s.sendChannelMessageWithPoster(cfg, ch, text, poster)
		log.Printf("[emby] notification sent channel=%s type=%s title=%s", ch.Name, ch.Type, event.Title)
	}
	if config.TriggerEventEnabled(cfg.Notify, "emby_added") {
		text := renderNotifyTemplate(embyPlainTemplate(event), embyTemplateFields(event))
		if err := s.sendTriggerWebhook(cfg.Notify, "emby_added", event.Title, "success", text, event); err != nil {
			log.Printf("[emby] trigger webhook failed: %v", err)
		} else {
			log.Printf("[notify] 触发 Webhook 已发送 event=emby_added")
		}
	}
}

func cleanEmbyMarkdown(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasSuffix(trimmed, "**") && strings.Contains(trimmed, "：**") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func embyTemplateForChannel(ch config.NotifyChannel, event embyEvent) string {
	if template := strings.TrimSpace(ch.Template); template != "" && !config.IsDefaultNotifyTemplate(template) {
		return template
	}
	if strings.EqualFold(strings.TrimSpace(ch.Type), "wecom_ws") {
		return embyMarkdownTemplate(event)
	}
	return embyPlainTemplate(event)
}

func embyPlainTemplate(event embyEvent) string {
	lines := []string{"🎬 Emby 入库通知", "🎞️ 类型: ${mediaType}", "📄 标题: ${title}"}
	if event.Kind == "episode" {
		lines = append(lines, "📺 剧集: ${episodeLine}", "📝 内容: ${text}")
	} else {
		lines = append(lines, "📝 内容: ${text}")
	}
	lines = append(lines, "⭐ 评分: ${score}", "🎭 风格: ${genres}", "📅 年份: ${year}", "👥 主演: ${actors}", "📖 简介: ${overview}")
	return strings.Join(lines, "\n")
}

func embyMarkdownTemplate(event embyEvent) string {
	lines := []string{"### 🎬 Emby 入库通知", "**类型：** ${mediaType}", "**标题：** ${title}"}
	if event.Kind == "episode" {
		lines = append(lines, "**剧集：** ${episodeLine}", "**内容：** ${text}")
	} else {
		lines = append(lines, "**内容：** ${text}")
	}
	lines = append(lines, "**评分：** ${score}", "**风格：** ${genres}", "**年份：** ${year}", "**主演：** ${actors}", "**简介：** ${overview}")
	return strings.Join(lines, "\n")
}

func embyTemplateFields(event embyEvent) map[string]string {
	score := ""
	if event.Rating > 0 {
		score = fmt.Sprintf("%.1f", event.Rating)
	}
	year := ""
	if event.Year > 0 {
		year = strconv.Itoa(event.Year)
	}
	genreText := strings.Join(event.Genres, " / ")
	actorText := strings.Join(event.Actors, " / ")
	mediaType := "电影"
	if event.Kind == "episode" {
		mediaType = "剧集"
	}
	content := "新电影入库"
	if event.Kind == "episode" {
		names := make([]string, 0, len(event.Episodes))
		for _, ep := range event.Episodes {
			name := strings.TrimSpace(ep.Name)
			if name == "" {
				name = fmt.Sprintf("第%d集", ep.Number)
			}
			names = append(names, name)
		}
		content = strings.Join(names, " / ")
		if content == "" {
			content = "新剧集入库"
		}
	}
	watchURL := ""
	if strings.TrimSpace(event.ServerURL) != "" && strings.TrimSpace(event.ItemID) != "" {
		base := strings.TrimRight(strings.TrimSpace(event.ServerURL), "/")
		if strings.EqualFold(event.ServerType, "jellyfin") {
			watchURL = base + "/web/#/details?id=" + url.QueryEscape(event.ItemID)
		} else {
			watchURL = base + "/web/index.html#!/item?id=" + url.QueryEscape(event.ItemID)
			if strings.TrimSpace(event.ServerID) != "" {
				watchURL += "&serverId=" + url.QueryEscape(event.ServerID)
			}
		}
	}
	return map[string]string{
		"eventEmoji": "🎬", "action": "Emby 入库", "title": event.Title,
		"score": score, "themoviedbName": mediaType,
		"bgmUrl": event.TMDBURL, "season": strconv.Itoa(event.Season),
		"episode": embyEpisodeLabel(event), "subgroup": genreText,
		"currentEpisodeNumber": strconv.Itoa(event.Episode), "totalEpisodeNumber": "",
		"year": year, "month": "", "date": "", "text": content,
		"bgmEpisodeTitle": content, "mediaType": mediaType, "episodeLine": embyEpisodeLabel(event),
		"genres": genreText, "actors": actorText, "overview": event.Overview,
		"watchUrl": watchURL,
	}
}
