package webui

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
	"github.com/huohen92/anifeed/rsssite"
)

func aiArgString(args map[string]any, key string) (string, bool) {
	value, ok := args[key]
	if !ok {
		return "", false
	}
	text, ok := value.(string)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(text), true
}

func aiArgBool(args map[string]any, key string) (bool, bool) {
	value, ok := args[key]
	if !ok {
		return false, false
	}
	result, ok := value.(bool)
	return result, ok
}

func aiArgInt(args map[string]any, key string) (int, bool) {
	value, ok := args[key]
	if !ok {
		return 0, false
	}
	switch number := value.(type) {
	case float64:
		return int(number), true
	case int:
		return number, true
	case int64:
		return int(number), true
	}
	return 0, false
}

func aiArgStrings(args map[string]any, key string) ([]string, bool) {
	value, ok := args[key]
	if !ok {
		return nil, false
	}
	switch list := value.(type) {
	case []string:
		return append([]string(nil), list...), true
	case []any:
		out := make([]string, 0, len(list))
		for _, item := range list {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out, true
	}
	return nil, false
}

func aiArgInts(args map[string]any, key string) ([]int, bool) {
	value, ok := args[key]
	if !ok {
		return nil, false
	}
	list, ok := value.([]any)
	if !ok {
		if direct, ok := value.([]int); ok {
			return append([]int(nil), direct...), true
		}
		return nil, false
	}
	out := make([]int, 0, len(list))
	for _, item := range list {
		switch number := item.(type) {
		case float64:
			out = append(out, int(number))
		case int:
			out = append(out, number)
		}
	}
	return out, true
}

func aiFindEditableFeed(resp *ConfigResponse, name string) (int, error) {
	wanted := strings.TrimSpace(name)
	if wanted == "" {
		return -1, fmt.Errorf("缺少订阅名称")
	}
	exact, partial := -1, -1
	for i := range resp.Config.RSS {
		feedName := strings.TrimSpace(resp.Config.RSS[i].Name)
		if strings.EqualFold(feedName, wanted) || strings.EqualFold(strings.TrimSpace(resp.Config.RSS[i].URL), wanted) {
			exact = i
			break
		}
		if strings.Contains(feedName, wanted) {
			if partial >= 0 {
				return -1, fmt.Errorf("订阅「%s」匹配到多个，请提供完整名称", name)
			}
			partial = i
		}
	}
	if exact < 0 {
		exact = partial
	}
	if exact < 0 {
		return -1, fmt.Errorf("未找到订阅「%s」", name)
	}
	return exact, nil
}

func (s *Server) aiGetFeed(name string) (any, error) {
	resp, err := s.loadEditable()
	if err != nil {
		return nil, err
	}
	index, err := aiFindEditableFeed(resp, name)
	if err != nil {
		return nil, err
	}
	feed := resp.Config.RSS[index]
	return map[string]any{
		"name": feed.Name, "url": feed.URL, "site": feed.Site, "source": feed.Source,
		"enabled": feed.Enabled, "cid": feed.Cid, "savepath": feed.SavePath,
		"filter": feed.Filter, "exclude": feed.Exclude, "tmdb_id": feed.TmdbID,
		"tmdb_type": feed.TmdbType, "bgm_url": feed.BgmURL, "total_episodes": feed.TotalEpisodes,
		"rename_season": feed.RenameSeason, "rename_offset": feed.RenameOffset,
		"auto_offset": feed.AutoOffset, "auto_backup": feed.AutoBackup,
		"auto_backup_idle": feed.AutoBackupIdle, "auto_backup_failures": feed.AutoBackupFailures,
		"update_weekday": feed.UpdateWeekday, "completed": feed.Completed,
		"backup_rss": len(feed.Subgroups),
	}, nil
}

func (s *Server) aiGetLogs(limit int) (any, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if s == nil || s.logBuf == nil {
		return []string{}, nil
	}
	return s.logBuf.Tail(limit), nil
}

func (s *Server) aiGetSettings() (any, error) {
	resp, err := s.loadEditable()
	if err != nil {
		return nil, err
	}
	cfg := resp.Config
	return map[string]any{
		"version": versionText(),
		"auto":    map[string]any{"enabled": cfg.Auto.Enabled, "interval_minutes": cfg.Auto.IntervalMinutes, "run_on_start": cfg.Auto.RunOnStart},
		"notify": map[string]any{
			"type": cfg.Notify.Type, "webhook_configured": strings.TrimSpace(cfg.Notify.Webhook) != "",
			"events": cfg.Notify.Events, "idle_enabled": cfg.Notify.IdleEnabled, "idle_days": cfg.Notify.IdleDays,
			"hourly_enabled": cfg.Notify.HourlyEnabled, "hourly_hours": cfg.Notify.HourlyHours,
		},
		"proxy":    map[string]any{"enabled": cfg.Proxy.Enabled, "type": cfg.Proxy.Type, "url": redactProxyURL(cfg.Proxy.HTTP), "username": cfg.Proxy.Username, "has_password": cfg.Proxy.Password != ""},
		"telegram": map[string]any{"enabled": cfg.Telegram.Enabled, "api": cfg.Telegram.API, "allowed_chat_ids": cfg.Telegram.AllowedChatIDs, "use_ai": cfg.Telegram.UseAI},
		"bgm_api":  cfg.BGM.API,
		"rename":   map[string]any{"enabled": cfg.Rename.Enabled, "template": cfg.Rename.Template, "season": cfg.Rename.Season, "offset": cfg.Rename.Offset},
		"lab":      map[string]any{"auto_backup": cfg.Lab.AutoBackupSubgroup, "auto_backup_idle": cfg.Lab.AutoBackupIdle, "auto_offset": cfg.Lab.AutoOffset, "auto_offset_samples": cfg.Lab.AutoOffsetSamples},
	}, nil
}

func redactProxyURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return raw
	}
	if u.User != nil {
		u.User = url.User(u.User.Username())
	}
	return u.String()
}

func (s *Server) aiAddFeed(args map[string]any) (string, error) {
	name, _ := aiArgString(args, "name")
	rawURL, _ := aiArgString(args, "url")
	if rawURL == "" {
		return "", fmt.Errorf("RSS 地址不能为空")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("RSS 地址无效")
	}
	resp, err := s.loadEditable()
	if err != nil {
		return "", err
	}
	for _, existing := range resp.Config.RSS {
		if strings.EqualFold(strings.TrimSpace(existing.URL), rawURL) {
			return "", fmt.Errorf("订阅地址已存在：%s", rawURL)
		}
	}
	if name == "" {
		name = rawURL
	}
	source, _ := aiArgString(args, "source")
	cid, _ := aiArgString(args, "cid")
	savepath, _ := aiArgString(args, "savepath")
	filter, _ := aiArgString(args, "filter")
	exclude, _ := aiArgString(args, "exclude")
	tmdbID, _ := aiArgString(args, "tmdb_id")
	tmdbType, _ := aiArgString(args, "tmdb_type")
	bgmURL, _ := aiArgString(args, "bgm_url")
	total, _ := aiArgInt(args, "total_episodes")
	season, _ := aiArgInt(args, "rename_season")
	offset, _ := aiArgInt(args, "rename_offset")
	enabled := true
	if value, ok := aiArgBool(args, "enabled"); ok {
		enabled = value
	}
	if season == 0 {
		season = 1
	}
	if tmdbType == "" {
		tmdbType = "tv"
	}
	feed := EditableRSS{
		Site: parsed.Hostname(), Name: name, URL: rawURL, Source: config.NormalizeSource(source, rawURL),
		Enabled: enabled, Cid: cid, SavePath: savepath, Filter: filter, Exclude: exclude,
		TmdbID: tmdbID, TmdbType: tmdbType, BgmURL: bgmURL, TotalEpisodes: total,
		RenameSeason: season, RenameOffset: offset,
		AutoOffset: true, AutoBackup: true, AutoBackupIdle: true, AutoBackupFailures: true,
	}
	resp.Config.RSS = append(resp.Config.RSS, feed)
	if _, err := s.saveEditable(&resp.Config); err != nil {
		return "", err
	}
	return fmt.Sprintf("已添加订阅「%s」", name), nil
}

func (s *Server) aiUpdateFeed(args map[string]any) (string, error) {
	name, _ := aiArgString(args, "name")
	resp, err := s.loadEditable()
	if err != nil {
		return "", err
	}
	index, err := aiFindEditableFeed(resp, name)
	if err != nil {
		return "", err
	}
	feed := &resp.Config.RSS[index]
	changed := []string{}
	if value, ok := aiArgString(args, "new_name"); ok && value != "" {
		feed.Name = value
		changed = append(changed, "name")
	}
	if value, ok := aiArgString(args, "url"); ok && value != "" {
		parsed, parseErr := url.Parse(value)
		if parseErr != nil || parsed.Host == "" {
			return "", fmt.Errorf("RSS 地址无效")
		}
		feed.URL = value
		feed.Site = parsed.Hostname()
		changed = append(changed, "url")
	}
	if value, ok := aiArgString(args, "source"); ok {
		feed.Source = config.NormalizeSource(value, feed.URL)
		changed = append(changed, "source")
	}
	if value, ok := aiArgBool(args, "enabled"); ok {
		feed.Enabled = value
		changed = append(changed, "enabled")
	}
	for key, target := range map[string]*string{"cid": &feed.Cid, "savepath": &feed.SavePath, "filter": &feed.Filter, "exclude": &feed.Exclude, "tmdb_id": &feed.TmdbID, "tmdb_type": &feed.TmdbType, "bgm_url": &feed.BgmURL} {
		if value, ok := aiArgString(args, key); ok {
			*target = value
			changed = append(changed, key)
		}
	}
	for key, target := range map[string]*int{"total_episodes": &feed.TotalEpisodes, "rename_season": &feed.RenameSeason, "rename_offset": &feed.RenameOffset, "update_weekday": &feed.UpdateWeekday} {
		if value, ok := aiArgInt(args, key); ok {
			*target = value
			changed = append(changed, key)
		}
	}
	for key, target := range map[string]*bool{"auto_offset": &feed.AutoOffset, "auto_backup": &feed.AutoBackup, "auto_backup_idle": &feed.AutoBackupIdle, "auto_backup_failures": &feed.AutoBackupFailures} {
		if value, ok := aiArgBool(args, key); ok {
			*target = value
			changed = append(changed, key)
		}
	}
	if len(changed) == 0 {
		return "", fmt.Errorf("没有提供要修改的字段")
	}
	if _, err := s.saveEditable(&resp.Config); err != nil {
		return "", err
	}
	return fmt.Sprintf("已修改订阅「%s」：%s", name, strings.Join(changed, "、")), nil
}

func (s *Server) aiUpdateSettings(args map[string]any) (string, error) {
	raw, ok := args["settings"]
	if !ok {
		return "", fmt.Errorf("缺少 settings")
	}
	settings, ok := raw.(map[string]any)
	if !ok {
		return "", fmt.Errorf("settings 格式错误")
	}
	resp, err := s.loadEditable()
	if err != nil {
		return "", err
	}
	cfg := &resp.Config
	changed := []string{}
	for key, value := range settings {
		switch key {
		case "auto_enabled":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Auto.Enabled = v
		case "auto_interval_minutes":
			v, ok := aiNumber(value)
			if !ok {
				return "", fmt.Errorf("%s 必须是数字", key)
			}
			cfg.Auto.IntervalMinutes = v
		case "notify_webhook":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.Notify.Webhook = strings.TrimSpace(v)
		case "notify_events":
			v, ok := aiStringList(value)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串数组", key)
			}
			cfg.Notify.Events = v
		case "notify_idle_enabled":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Lab.AutoBackupIdle = v
			cfg.Notify.IdleEnabled = v
		case "notify_idle_days":
			v, ok := aiNumber(value)
			if !ok {
				return "", fmt.Errorf("%s 必须是数字", key)
			}
			cfg.Notify.IdleDays = v
		case "notify_hourly_enabled":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Notify.HourlyEnabled = v
		case "notify_hourly_hours":
			v, ok := aiIntList(value)
			if !ok {
				return "", fmt.Errorf("%s 必须是数字数组", key)
			}
			cfg.Notify.HourlyHours = v
		case "proxy_enabled":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Proxy.Enabled = v
		case "proxy_type":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.Proxy.Type = strings.ToLower(strings.TrimSpace(v))
		case "proxy_url":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.Proxy.HTTP = strings.TrimSpace(v)
		case "proxy_username":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.Proxy.Username = strings.TrimSpace(v)
		case "proxy_password":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.Proxy.Password = v
		case "bgm_api":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.BGM.API = strings.TrimSpace(v)
		case "rename_enabled":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Rename.Enabled = v
		case "rename_template":
			v, ok := value.(string)
			if !ok {
				return "", fmt.Errorf("%s 必须是字符串", key)
			}
			cfg.Rename.Template = v
		case "rename_season":
			v, ok := aiNumber(value)
			if !ok {
				return "", fmt.Errorf("%s 必须是数字", key)
			}
			cfg.Rename.Season = v
		case "rename_offset":
			v, ok := aiNumber(value)
			if !ok {
				return "", fmt.Errorf("%s 必须是数字", key)
			}
			cfg.Rename.Offset = v
		case "lab_auto_backup":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Lab.AutoBackupSubgroup = v
		case "lab_auto_backup_idle":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Lab.AutoBackupIdle = v
		case "lab_auto_offset":
			v, ok := value.(bool)
			if !ok {
				return "", fmt.Errorf("%s 必须是布尔值", key)
			}
			cfg.Lab.AutoOffset = v
		default:
			return "", fmt.Errorf("不支持修改设置项：%s", key)
		}
		changed = append(changed, key)
	}
	if len(changed) == 0 {
		return "", fmt.Errorf("没有提供要修改的设置")
	}
	if _, err := s.saveEditable(cfg); err != nil {
		return "", err
	}
	sort.Strings(changed)
	return "已修改设置：" + strings.Join(changed, "、"), nil
}

func aiNumber(value any) (int, bool) {
	switch number := value.(type) {
	case float64:
		return int(number), true
	case int:
		return number, true
	}
	return 0, false
}

func aiStringList(value any) ([]string, bool) {
	switch list := value.(type) {
	case []string:
		return append([]string(nil), list...), true
	case []any:
		out := make([]string, 0, len(list))
		for _, item := range list {
			text, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, text)
		}
		return out, true
	}
	return nil, false
}

func aiIntList(value any) ([]int, bool) {
	switch list := value.(type) {
	case []int:
		return append([]int(nil), list...), true
	case []any:
		out := make([]int, 0, len(list))
		for _, item := range list {
			number, ok := aiNumber(item)
			if !ok {
				return nil, false
			}
			out = append(out, number)
		}
		return out, true
	}
	return nil, false
}

func (s *Server) aiRunFeed(name string) (string, error) {
	cfg := s.configSnapshot()
	if cfg == nil {
		return "", fmt.Errorf("配置未加载")
	}
	feed, ok := findFeedConfig(cfg, name, "")
	if !ok {
		return "", fmt.Errorf("未找到订阅「%s」", name)
	}
	ag, err := s.ensureAgent()
	if err != nil {
		return "", err
	}
	rssCfg := &rsssite.RssConfig{
		Name: feed.Name, SubgroupName: feed.SubgroupName, BgmURL: feed.BgmURL, Url: feed.Url,
		Source: config.NormalizeSource(feed.Source, feed.Url), Enabled: feed.IsEnabled(),
		Completed: feed.Completed, Cid: feed.Cid, SavePath: feed.SavePath, Filter: feed.Filter,
		Exclude: feed.Exclude, StartEpisode: feed.StartEpisode, Expiration: feed.Expiration,
		RenameSeason: feed.RenameSeason, RenameOffset: feed.RenameOffset,
		TmdbID: feed.TmdbID, TmdbType: feed.TmdbType,
	}
	for _, group := range feed.Subgroups {
		rssCfg.Subgroups = append(rssCfg.Subgroups, rsssite.RssSubgroup{
			Name: group.Name, URL: group.URL, Season: group.Season, Offset: group.Offset,
			Filter: group.Filter, Exclude: group.Exclude, StartEpisode: group.StartEpisode, Enabled: group.IsEnabled(),
		})
	}
	rsssite.ApplyDefaults(cfg, rssCfg)
	job, err := s.startRunFeedJob(ag, feed.Name, func() []p115.FeedRunResult {
		return ag.RunRssConfigGroup(rssCfg)
	})
	if err != nil {
		return "", err
	}
	return "已启动运行：" + job.Title, nil
}

func (s *Server) aiRunAll() (string, error) {
	ag, err := s.ensureAgent()
	if err != nil {
		return "", err
	}
	job, err := s.startRunAllJob(ag, "all", "AI 运行全部订阅")
	if err != nil {
		return "", err
	}
	return "已启动运行：" + job.Title, nil
}

func aiActionSummary(action string, args map[string]any) (string, error) {
	name, _ := aiArgString(args, "name")
	switch action {
	case "set_feed_enabled":
		if name == "" {
			return "", fmt.Errorf("缺少订阅名称")
		}
		enabled, _ := aiArgBool(args, "enabled")
		return fmt.Sprintf("将订阅「%s」设置为%s", name, map[bool]string{true: "启用", false: "停用"}[enabled]), nil
	case "delete_feed":
		if name == "" {
			return "", fmt.Errorf("缺少订阅名称")
		}
		return fmt.Sprintf("删除订阅「%s」", name), nil
	case "run_feed":
		if name == "" {
			return "", fmt.Errorf("缺少订阅名称")
		}
		return fmt.Sprintf("立即运行订阅「%s」", name), nil
	case "run_all":
		return "立即运行全部启用订阅", nil
	case "add_feed":
		rawURL, _ := aiArgString(args, "url")
		if name == "" || rawURL == "" {
			return "", fmt.Errorf("添加订阅需要 name 和 url")
		}
		return fmt.Sprintf("添加订阅「%s」：%s", name, rawURL), nil
	case "update_feed":
		if name == "" {
			return "", fmt.Errorf("缺少订阅名称")
		}
		keys := make([]string, 0, len(args))
		for key := range args {
			if key != "name" {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			return "", fmt.Errorf("没有提供要修改的字段")
		}
		return fmt.Sprintf("修改订阅「%s」：%s", name, strings.Join(keys, "、")), nil
	case "update_settings":
		raw, ok := args["settings"].(map[string]any)
		if !ok || len(raw) == 0 {
			return "", fmt.Errorf("缺少 settings")
		}
		keys := make([]string, 0, len(raw))
		for key := range raw {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		return "修改应用设置：" + strings.Join(keys, "、"), nil
	}
	return "", fmt.Errorf("不支持的操作")
}
