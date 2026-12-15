package webui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
)

func embyAITools() []map[string]any {
	return []map[string]any{
		aiTool("emby_list_libraries", "列出 Emby/Jellyfin 媒体库；只读", map[string]any{}),
		aiTool("emby_list_recent", "列出 Emby/Jellyfin 最近入库的电影和剧集；只读", map[string]any{"limit": map[string]any{"type": "integer"}}),
		aiTool("emby_search_items", "按关键词搜索 Emby/Jellyfin 中的电影、剧集或单集；只读", map[string]any{
			"query": map[string]any{"type": "string"},
			"type":  map[string]any{"type": "string", "description": "可选：Movie / Series / Episode"},
		}, "query"),
		aiTool("emby_get_item", "读取 Emby/Jellyfin 单个影片、剧集或单集的详细信息；只读", map[string]any{"id": map[string]any{"type": "string"}}, "id"),
		aiTool("emby_get_playback", "查看 Emby/Jellyfin 当前会话和播放状态；只读", map[string]any{}),
	}
}

func (s *Server) embyAIGetJSON(cfg *config.Config, path string, query url.Values, dst any) error {
	base := strings.TrimRight(strings.TrimSpace(cfg.Emby.ServerURL), "/")
	target := base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Emby-Token", cfg.Emby.APIKey)
	req.Header.Set("Authorization", fmt.Sprintf("MediaBrowser Token=%q", cfg.Emby.APIKey))
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Emby API 返回 HTTP %d", resp.StatusCode)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("Emby API 返回格式错误")
	}
	return nil
}

func (s *Server) embyAIUserID(cfg *config.Config) (string, error) {
	return s.embyAPIUserID(cfg)
}

func embyAIItemView(item embyAPIItem) map[string]any {
	genres := make([]string, 0, len(item.Genres))
	for _, genre := range item.Genres {
		if value := strings.TrimSpace(genre); value != "" {
			genres = append(genres, value)
		}
	}
	actors := embyAPIActors(&item)
	providerIDs := map[string]string{}
	for key, value := range item.ProviderIds {
		if strings.TrimSpace(value) != "" {
			providerIDs[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return map[string]any{
		"id": item.ID, "name": item.Name, "type": item.Type,
		"series_name": item.SeriesName, "series_id": item.SeriesID,
		"season": item.ParentIndexNumber, "episode": item.IndexNumber,
		"year": item.ProductionYear, "premiere_date": item.PremiereDate,
		"genres": genres, "actors": actors, "provider_ids": providerIDs,
		"overview": truncateUTF8(strings.TrimSpace(item.Overview), 800),
	}
}

func (s *Server) runEmbyAITool(name string, args map[string]any, cfg *config.Config) (any, error) {
	switch name {
	case "emby_list_libraries":
		var libraries []struct {
			Name           string `json:"Name"`
			ItemID         string `json:"ItemId"`
			CollectionType string `json:"CollectionType"`
		}
		if err := s.embyAIGetJSON(cfg, "/Library/VirtualFolders", nil, &libraries); err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(libraries))
		for _, library := range libraries {
			out = append(out, map[string]any{"name": library.Name, "item_id": library.ItemID, "type": library.CollectionType})
		}
		return map[string]any{"libraries": out}, nil
	case "emby_list_recent":
		limit, _ := aiArgInt(args, "limit")
		if limit <= 0 || limit > 20 {
			limit = 10
		}
		userID, err := s.embyAIUserID(cfg)
		if err != nil {
			return nil, err
		}
		query := url.Values{}
		query.Set("Limit", strconv.Itoa(limit))
		query.Set("IncludeItemTypes", "Movie,Episode")
		query.Set("Fields", "Overview,ProviderIds,SeriesName,ProductionYear,PremiereDate,Genres,Actors,People,SeriesId,ParentIndexNumber,IndexNumber")
		var items []embyAPIItem
		if err := s.embyAIGetJSON(cfg, "/Users/"+url.PathEscape(userID)+"/Items/Latest", query, &items); err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(items))
		for _, item := range items {
			out = append(out, embyAIItemView(item))
		}
		return map[string]any{"items": out}, nil
	case "emby_search_items":
		search, _ := aiArgString(args, "query")
		if strings.TrimSpace(search) == "" {
			return nil, fmt.Errorf("缺少搜索关键词")
		}
		itemType, _ := aiArgString(args, "type")
		itemType = strings.TrimSpace(itemType)
		if itemType == "" {
			itemType = "Movie,Series,Episode"
		} else {
			switch strings.ToLower(itemType) {
			case "movie":
				itemType = "Movie"
			case "series", "tv", "show":
				itemType = "Series"
			case "episode":
				itemType = "Episode"
			default:
				return nil, fmt.Errorf("type 仅支持 Movie、Series 或 Episode")
			}
		}
		userID, err := s.embyAIUserID(cfg)
		if err != nil {
			return nil, err
		}
		query := url.Values{}
		query.Set("SearchTerm", search)
		query.Set("Recursive", "true")
		query.Set("IncludeItemTypes", itemType)
		query.Set("Limit", "10")
		query.Set("Fields", "Overview,ProviderIds,SeriesName,ProductionYear,PremiereDate,Genres,Actors,People,SeriesId,ParentIndexNumber,IndexNumber")
		var result struct {
			Items []embyAPIItem `json:"Items"`
		}
		if err := s.embyAIGetJSON(cfg, "/Users/"+url.PathEscape(userID)+"/Items", query, &result); err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(result.Items))
		for _, item := range result.Items {
			out = append(out, embyAIItemView(item))
		}
		return map[string]any{"items": out}, nil
	case "emby_get_item":
		id, _ := aiArgString(args, "id")
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("缺少 Emby 条目 ID")
		}
		item, err := s.embyAPIGetItem(cfg, id)
		if err != nil {
			return nil, err
		}
		return embyAIItemView(*item), nil
	case "emby_get_playback":
		var sessions []struct {
			ID             string       `json:"Id"`
			UserName       string       `json:"UserName"`
			DeviceName     string       `json:"DeviceName"`
			Client         string       `json:"Client"`
			NowPlayingItem *embyAPIItem `json:"NowPlayingItem"`
			PlayState      struct {
				PositionTicks int64 `json:"PositionTicks"`
				IsPaused      bool  `json:"IsPaused"`
				IsMuted       bool  `json:"IsMuted"`
			} `json:"PlayState"`
		}
		if err := s.embyAIGetJSON(cfg, "/Sessions", nil, &sessions); err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(sessions))
		for _, session := range sessions {
			entry := map[string]any{
				"session_id": session.ID, "user": session.UserName, "device": session.DeviceName,
				"client": session.Client, "playing": session.NowPlayingItem != nil,
				"paused": session.PlayState.IsPaused, "muted": session.PlayState.IsMuted,
				"position_seconds": session.PlayState.PositionTicks / 10000000,
			}
			if session.NowPlayingItem != nil {
				entry["item"] = embyAIItemView(*session.NowPlayingItem)
			}
			out = append(out, entry)
		}
		return map[string]any{"sessions": out}, nil
	}
	return nil, fmt.Errorf("未知 Emby 查询工具")
}
