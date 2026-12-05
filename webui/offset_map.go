package webui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
	"github.com/huohen92/anifeed/request"
	"github.com/huohen92/anifeed/rsssite"
)

type tmdbEpisode struct {
	Season  int
	Episode int
	AirDate time.Time
	Name    string
}

type offsetSuggestion struct {
	Season     int     `json:"season"`
	Offset     int     `json:"offset"`
	Samples    int     `json:"samples"`
	Total      int     `json:"total"`
	Confidence float64 `json:"confidence"`
}

// suggestOffset aligns RSS releases to TMDB episodes by air date. TMDB remains
// the source of truth; dates only select the episode to compare.
func (s *Server) suggestOffset(cfg *config.Config, feed *config.RssConfig, rssURL string) (*offsetSuggestion, error) {
	if cfg == nil || feed == nil || strings.TrimSpace(feed.TmdbID) == "" || cfg.TMDB.APIKey == "" {
		return nil, fmt.Errorf("缺少 TMDB ID 或 API Key")
	}
	episodes, err := s.tmdbEpisodes(cfg, feed.TmdbID)
	if err != nil {
		return nil, err
	}
	return s.suggestOffsetFromEpisodes(cfg, feed, rssURL, episodes)
}

// suggestOffsetBGM uses BGM air dates as an auxiliary timeline, then maps
// every matched episode back to TMDB. TMDB remains the source of truth for
// season, episode and the final offset.
func (s *Server) suggestOffsetBGM(cfg *config.Config, feed *config.RssConfig, rssURL string) (*offsetSuggestion, error) {
	if cfg == nil || feed == nil || strings.TrimSpace(feed.TmdbID) == "" || cfg.TMDB.APIKey == "" {
		return nil, fmt.Errorf("缺少 TMDB ID 或 API Key")
	}
	id := bangumiIDFromValue(feed.BgmURL)
	if id == "" {
		id = bgmIDFromURL(feed.Url)
	}
	if id == "" {
		return nil, fmt.Errorf("订阅没有 BGM ID")
	}
	bgmEpisodes, err := s.fetchBGMEpisodes(id)
	if err != nil {
		return nil, err
	}
	tmdb, err := s.tmdbEpisodes(cfg, feed.TmdbID)
	if err != nil {
		return nil, err
	}
	if len(tmdb) == 0 {
		return nil, fmt.Errorf("TMDB 没有分集数据")
	}
	flat := append([]tmdbEpisode(nil), tmdb...)
	sort.Slice(flat, func(i, j int) bool {
		if flat[i].Season == flat[j].Season {
			return flat[i].Episode < flat[j].Episode
		}
		return flat[i].Season < flat[j].Season
	})
	if suggestion, err := s.suggestOffsetByBGMEpisodes(cfg, feed, rssURL, bgmEpisodes, flat); err == nil {
		return suggestion, nil
	}
	reference := make([]tmdbEpisode, 0, len(bgmEpisodes))
	for _, bgm := range bgmEpisodes {
		var match *tmdbEpisode
		if bgm.Sort > 0 && bgm.Sort <= len(flat) {
			candidate := flat[bgm.Sort-1]
			if airDatesClose(candidate.AirDate, bgm.AirDate) {
				match = &candidate
			}
		}
		if match == nil {
			for i := range flat {
				if airDatesClose(flat[i].AirDate, bgm.AirDate) {
					match = &flat[i]
					break
				}
			}
		}
		if match == nil {
			continue
		}
		reference = append(reference, tmdbEpisode{
			Season: match.Season, Episode: match.Episode,
			AirDate: bgm.AirDate, Name: match.Name,
		})
	}
	if len(reference) == 0 {
		return nil, fmt.Errorf("BGM 无法映射到 TMDB 分集")
	}
	return s.suggestOffsetFromEpisodes(cfg, feed, rssURL, reference)
}

// suggestOffsetByBGMEpisodes maps a BGM season-local episode to the matching
// TMDB episode using BGM sort as the absolute series episode. This is useful
// for groups that publish local season numbering with delayed duplicate
// releases, where date matching alone produces inconsistent offsets.
func (s *Server) suggestOffsetByBGMEpisodes(cfg *config.Config, feed *config.RssConfig, rssURL string, bgm []bgmEpisodeRef, tmdb []tmdbEpisode) (*offsetSuggestion, error) {
	byEp := make(map[int]bgmEpisodeRef, len(bgm))
	for _, item := range bgm {
		if item.Ep > 0 {
			byEp[item.Ep] = item
		}
	}
	items := rsssite.GetMagnetItemList(&rsssite.RssConfig{
		Url: rssURL, Source: config.NormalizeSource(feed.Source, rssURL),
	})
	counts := map[string]int{}
	total := 0
	for i := range items {
		episode, err := p115.ExtractEpisode(items[i].Title)
		if err != nil || episode <= 0 {
			continue
		}
		ref, ok := byEp[int(episode)]
		if !ok || ref.Sort <= 0 || ref.Sort > len(tmdb) {
			continue
		}
		match := tmdb[ref.Sort-1]
		key := fmt.Sprintf("%d|%d", match.Season, match.Episode-int(episode))
		counts[key]++
		total++
	}
	if total == 0 {
		return nil, fmt.Errorf("BGM 集数无法映射")
	}
	type candidate struct {
		key   string
		count int
	}
	list := make([]candidate, 0, len(counts))
	for key, count := range counts {
		list = append(list, candidate{key: key, count: count})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].count > list[j].count })
	var season, offset int
	if _, err := fmt.Sscanf(list[0].key, "%d|%d", &season, &offset); err != nil {
		return nil, fmt.Errorf("偏移结果无效")
	}
	minSamples := cfg.Lab.AutoOffsetSamples
	if minSamples <= 0 {
		minSamples = 3
	}
	conf := float64(list[0].count) / float64(total)
	if list[0].count < minSamples {
		return nil, fmt.Errorf("有效匹配不足：%d/%d", list[0].count, minSamples)
	}
	if conf < 0.6 {
		return nil, fmt.Errorf("匹配一致性不足：%.0f%%", conf*100)
	}
	return &offsetSuggestion{Season: season, Offset: offset, Samples: list[0].count, Total: total, Confidence: conf}, nil
}

func airDatesClose(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	diff := a.Sub(b)
	if diff < 0 {
		diff = -diff
	}
	return diff <= 7*24*time.Hour
}

func (s *Server) suggestOffsetPreferred(cfg *config.Config, feed *config.RssConfig, rssURL string) (*offsetSuggestion, error) {
	if suggestion, err := s.suggestOffsetBGM(cfg, feed, rssURL); err == nil {
		return suggestion, nil
	}
	return s.suggestOffset(cfg, feed, rssURL)
}

func (s *Server) suggestOffsetFromEpisodes(cfg *config.Config, feed *config.RssConfig, rssURL string, episodes []tmdbEpisode) (*offsetSuggestion, error) {
	if len(episodes) == 0 {
		return nil, fmt.Errorf("参考数据没有分集信息")
	}
	items := rsssite.GetMagnetItemList(&rsssite.RssConfig{
		Url: rssURL, Source: config.NormalizeSource(feed.Source, rssURL),
	})
	if len(items) == 0 {
		return nil, fmt.Errorf("RSS 没有条目")
	}
	// ANi is a reposting group with reliable timestamps. When its items are
	// present, prefer them for date matching instead of mixing groups.
	if ani := preferAniItems(items); len(ani) >= 2 {
		items = ani
	}
	hasSeasonHint := func(season int) bool {
		for _, ep := range episodes {
			if ep.Season == season {
				return true
			}
		}
		return false
	}
	counts := map[string]int{}
	total := 0
	for i := range items {
		item := &items[i]
		episode, epErr := p115.ExtractEpisode(item.Title)
		if epErr != nil || episode <= 0 || item.Published.IsZero() {
			continue
		}
		seasonHint := detectSeason(item.Title)
		restrictSeason := seasonHint > 0 && hasSeasonHint(seasonHint)
		best := tmdbEpisode{}
		bestDiff := 1000 * time.Hour
		for _, candidate := range episodes {
			if restrictSeason && candidate.Season != seasonHint {
				continue
			}
			diff := item.Published.Sub(candidate.AirDate)
			if diff < 0 {
				diff = -diff
			}
			if diff < bestDiff && diff <= 7*24*time.Hour {
				best = candidate
				bestDiff = diff
			}
		}
		if best.Episode == 0 {
			continue
		}
		key := fmt.Sprintf("%d|%d", best.Season, best.Episode-int(episode))
		counts[key]++
		total++
	}
	if total == 0 {
		return nil, fmt.Errorf("无法按播出日期匹配 TMDB 分集")
	}
	type candidate struct {
		key   string
		count int
	}
	var list []candidate
	for key, count := range counts {
		list = append(list, candidate{key: key, count: count})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].count > list[j].count })
	var season, offset int
	if _, err := fmt.Sscanf(list[0].key, "%d|%d", &season, &offset); err != nil {
		return nil, fmt.Errorf("偏移结果无效")
	}
	minSamples := cfg.Lab.AutoOffsetSamples
	if minSamples <= 0 {
		minSamples = 3
	}
	conf := float64(list[0].count) / float64(total)
	if list[0].count < minSamples {
		return nil, fmt.Errorf("有效匹配不足：%d/%d", list[0].count, minSamples)
	}
	if conf < 0.6 {
		return nil, fmt.Errorf("匹配一致性不足：%.0f%%", conf*100)
	}
	return &offsetSuggestion{Season: season, Offset: offset, Samples: list[0].count, Total: total, Confidence: conf}, nil
}

type tmdbEpisodesCacheEntry struct {
	episodes []tmdbEpisode
	at       time.Time
}

func (s *Server) tmdbEpisodes(cfg *config.Config, tmdbID string) ([]tmdbEpisode, error) {
	cacheKey := tmdbCacheKey(cfg.TMDB.APIKey, tmdbID)
	s.tmdbCacheMu.Lock()
	if entry, ok := s.tmdbCache[cacheKey]; ok && time.Since(entry.at) < 6*time.Hour {
		out := append([]tmdbEpisode(nil), entry.episodes...)
		s.tmdbCacheMu.Unlock()
		return out, nil
	}
	s.tmdbCacheMu.Unlock()
	values := map[string]string{"api_key": cfg.TMDB.APIKey, "language": "zh-CN"}
	var detail struct {
		Seasons []struct {
			SeasonNumber int `json:"season_number"`
		} `json:"seasons"`
	}
	if err := s.fetchTMDBQuery(cfg, "/3/tv/"+tmdbID, values, &detail); err != nil {
		return nil, err
	}
	var out []tmdbEpisode
	for _, season := range detail.Seasons {
		if season.SeasonNumber <= 0 {
			continue
		}
		var payload struct {
			Episodes []struct {
				EpisodeNumber int    `json:"episode_number"`
				AirDate       string `json:"air_date"`
				Name          string `json:"name"`
			} `json:"episodes"`
		}
		if err := s.fetchTMDBQuery(cfg, fmt.Sprintf("/3/tv/%s/season/%d", tmdbID, season.SeasonNumber), values, &payload); err != nil {
			continue
		}
		for _, ep := range payload.Episodes {
			air, _ := time.Parse("2006-01-02", ep.AirDate)
			if ep.EpisodeNumber > 0 && !air.IsZero() {
				out = append(out, tmdbEpisode{Season: season.SeasonNumber, Episode: ep.EpisodeNumber, AirDate: air, Name: ep.Name})
			}
		}
	}
	s.tmdbCacheMu.Lock()
	if s.tmdbCache == nil {
		s.tmdbCache = make(map[string]tmdbEpisodesCacheEntry)
	}
	s.tmdbCache[cacheKey] = tmdbEpisodesCacheEntry{episodes: append([]tmdbEpisode(nil), out...), at: time.Now()}
	s.saveTMDBDiskCacheLocked()
	s.tmdbCacheMu.Unlock()
	return out, nil
}

func (s *Server) handleOffsetSuggest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	cfg := s.configSnapshot()
	if cfg == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "配置未加载")
		return
	}
	var feed *config.RssConfig
	for _, feeds := range cfg.RSS {
		for i := range feeds {
			if strings.EqualFold(strings.TrimSpace(feeds[i].Name), strings.TrimSpace(req.Name)) {
				feed = &feeds[i]
				break
			}
		}
	}
	if feed == nil {
		writeAPIError(w, http.StatusNotFound, "未找到订阅")
		return
	}
	targetURL := strings.TrimSpace(req.URL)
	if targetURL == "" {
		targetURL = feed.Url
	}
	suggestion, err := s.suggestOffsetBGM(cfg, feed, targetURL)
	if err != nil {
		suggestion, err = s.suggestByAniList(cfg, feed, targetURL)
	}
	if err != nil {
		suggestion, err = s.suggestOffset(cfg, feed, targetURL)
	}
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, suggestion)
}

func preferAniItems(items []rsssite.MagnetItem) []rsssite.MagnetItem {
	var out []rsssite.MagnetItem
	for _, item := range items {
		subgroup := strings.ToLower(strings.TrimSpace(p115.ExtractSubgroup(item.Title)))
		if subgroup == "ani" {
			out = append(out, item)
		}
	}
	return out
}

type bgmEpisodeRef struct {
	Sort    int
	Ep      int
	AirDate time.Time
}

// fetchBGMEpisodes reads the BGM timeline used to assist TMDB matching.
func (s *Server) fetchBGMEpisodes(subjectID string) ([]bgmEpisodeRef, error) {
	base := s.bgmAPIBase()
	if base == "" {
		return nil, fmt.Errorf("BGM API 地址为空")
	}
	client := request.NewIPv4Client(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+fmt.Sprintf("/v0/episodes?subject_id=%s&type=0&limit=100&offset=0", url.QueryEscape(subjectID)), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AniFeed/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("BGM 返回 HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Data []struct {
			Ep      int    `json:"ep"`
			Sort    int    `json:"sort"`
			AirDate string `json:"airdate"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	out := make([]bgmEpisodeRef, 0, len(payload.Data))
	for _, item := range payload.Data {
		if item.Ep <= 0 && item.Sort <= 0 {
			continue
		}
		air, err := time.Parse("2006-01-02", strings.TrimSpace(item.AirDate))
		if err != nil || air.IsZero() {
			continue
		}
		out = append(out, bgmEpisodeRef{Sort: item.Sort, Ep: item.Ep, AirDate: air})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("BGM 没有有效分集数据")
	}
	return out, nil
}
