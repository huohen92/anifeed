package webui

import (
	"context"
	"encoding/base64"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/store"
)

const telegramFeedPageSize = 6

func (s *Server) telegramSetCommands(ctx context.Context, cfg *config.Config, t config.TelegramConfig) {
	commands := []map[string]string{
		{"command": "start", "description": "开始使用"},
		{"command": "status", "description": "运行状态"},
		{"command": "feeds", "description": "订阅列表"},
		{"command": "feed", "description": "订阅详情"},
		{"command": "run", "description": "运行单个订阅"},
		{"command": "runall", "description": "运行全部订阅"},
		{"command": "tasks", "description": "最近离线任务"},
		{"command": "history", "description": "最近下载历史"},
		{"command": "logs", "description": "最近日志"},
		{"command": "errors", "description": "最近错误"},
		{"command": "find", "description": "查找设置"},
		{"command": "settings", "description": "设置摘要"},
		{"command": "clear", "description": "清空 AI 上下文"},
		{"command": "id", "description": "查看 Chat ID"},
		{"command": "help", "description": "帮助"},
	}
	_ = s.telegramCall(ctx, cfg, t.API, t.Token, "setMyCommands", map[string]any{"commands": commands}, nil, 10*time.Second)
}

func (s *Server) telegramStatusWithButtons(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64) {
	_ = s.telegramSend(ctx, cfg, t, chatID, s.telegramStatusText(cfg), [][]telegramButton{{
		{Text: "运行全部", CallbackData: "runall"},
		{Text: "订阅列表", CallbackData: "feeds"},
	}, {
		{Text: "最近日志", CallbackData: "logs:20"},
		{Text: "刷新", CallbackData: "status"},
	}})
}

func telegramFeedToken(name string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(name))
}

func telegramDecodeFeedToken(token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	return string(raw), err
}

func telegramButtonText(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "…"
}

func (s *Server) telegramFeedsPageData(cfg *config.Config, page int) (string, [][]telegramButton) {
	feeds := allFeeds(cfg)
	sort.SliceStable(feeds, func(i, j int) bool { return feeds[i].Name < feeds[j].Name })
	totalPages := (len(feeds) + telegramFeedPageSize - 1) / telegramFeedPageSize
	if totalPages == 0 {
		return "暂无订阅", nil
	}
	if page < 0 {
		page = 0
	}
	if page >= totalPages {
		page = totalPages - 1
	}
	start := page * telegramFeedPageSize
	end := start + telegramFeedPageSize
	if end > len(feeds) {
		end = len(feeds)
	}
	lines := []string{fmt.Sprintf("订阅列表（%d/%d，共 %d 个）", page+1, totalPages, len(feeds))}
	var keyboard [][]telegramButton
	for i := start; i < end; i++ {
		feed := feeds[i]
		state := "停用"
		if feed.IsEnabled() {
			state = "启用"
		}
		lines = append(lines, fmt.Sprintf("%d. %s [%s]", i+1, feed.Name, state))
		token := telegramFeedToken(feed.Name)
		if len(token) > 55 {
			continue
		}
		keyboard = append(keyboard, []telegramButton{
			{Text: "▶ " + telegramButtonText(feed.Name, 18), CallbackData: "feedrun:" + token},
			{Text: "详情", CallbackData: "feedview:" + token},
		})
	}
	var pager []telegramButton
	if page > 0 {
		pager = append(pager, telegramButton{Text: "« 上一页", CallbackData: "feedpage:" + strconv.Itoa(page-1)})
	}
	if page+1 < totalPages {
		pager = append(pager, telegramButton{Text: "下一页 »", CallbackData: "feedpage:" + strconv.Itoa(page+1)})
	}
	if len(pager) > 0 {
		keyboard = append(keyboard, pager)
	}
	return strings.Join(lines, "\n"), keyboard
}

func (s *Server) telegramSendFeedsPage(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, page int) {
	text, keyboard := s.telegramFeedsPageData(cfg, page)
	_ = s.telegramSend(ctx, cfg, t, chatID, text, keyboard)
}

func (s *Server) telegramFeedDetailText(cfg *config.Config, name string) (string, []telegramButton, error) {
	value, err := s.aiGetFeed(name)
	if err != nil {
		return "", nil, err
	}
	feed, ok := value.(map[string]any)
	if !ok {
		return "", nil, fmt.Errorf("无法读取订阅详情")
	}
	enabled := "停用"
	if b, _ := feed["enabled"].(bool); b {
		enabled = "启用"
	}
	lines := []string{
		"订阅详情",
		fmt.Sprintf("名称：%v", feed["name"]),
		fmt.Sprintf("状态：%s", enabled),
		fmt.Sprintf("站点：%v", feed["site"]),
		fmt.Sprintf("总集数：%v", feed["total_episodes"]),
		fmt.Sprintf("偏移：%v", feed["rename_offset"]),
		fmt.Sprintf("备用 RSS：%v", feed["backup_rss"]),
		fmt.Sprintf("URL：%v", feed["url"]),
	}
	token := telegramFeedToken(name)
	var buttons []telegramButton
	if len(token) <= 55 {
		buttons = append(buttons, telegramButton{Text: "▶ 运行此订阅", CallbackData: "feedrun:" + token})
	}
	return strings.Join(lines, "\n"), buttons, nil
}

func telegramFindFeeds(cfg *config.Config, query string) []config.RssConfig {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	feeds := allFeeds(cfg)
	var exact []config.RssConfig
	var partial []config.RssConfig
	for _, feed := range feeds {
		name := strings.ToLower(strings.TrimSpace(feed.Name))
		if name == query {
			exact = append(exact, feed)
		} else if strings.Contains(name, query) {
			partial = append(partial, feed)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return partial
}

func (s *Server) telegramFindCandidates(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, query string) bool {
	feeds := telegramFindFeeds(cfg, query)
	if len(feeds) == 0 {
		_ = s.telegramSend(ctx, cfg, t, chatID, fmt.Sprintf("未找到订阅「%s」", query), nil)
		return true
	}
	if len(feeds) > 1 {
		var lines []string
		var keyboard [][]telegramButton
		for _, feed := range feeds {
			lines = append(lines, "• "+feed.Name)
			token := telegramFeedToken(feed.Name)
			if len(token) <= 55 {
				keyboard = append(keyboard, []telegramButton{{Text: "▶ " + telegramButtonText(feed.Name, 24), CallbackData: "feedrun:" + token}})
			}
		}
		_ = s.telegramSend(ctx, cfg, t, chatID, "找到多个订阅，请选择：\n"+strings.Join(lines, "\n"), keyboard)
		return true
	}
	feed := feeds[0]
	token := telegramFeedToken(feed.Name)
	_ = s.telegramSend(ctx, cfg, t, chatID, "确认运行订阅「"+feed.Name+"」？", [][]telegramButton{{
		{Text: "确认运行", CallbackData: "runfeed:" + token},
		{Text: "取消", CallbackData: "cancel"},
	}})
	return true
}

func (s *Server) telegramTasksText() string {
	ag, err := s.ensureAgent()
	if err != nil {
		return "读取离线任务失败：" + err.Error()
	}
	tasks, err := ag.ListOfflineTasks(8, nil)
	if err != nil {
		return "读取离线任务失败：" + err.Error()
	}
	if len(tasks) == 0 {
		return "暂无离线任务"
	}
	lines := []string{"最近离线任务："}
	for _, task := range tasks {
		state := map[string]string{"running": "下载中", "done": "已完成", "failed": "失败", "waiting": "等待中"}[taskState(&task)]
		lines = append(lines, fmt.Sprintf("• %s [%s] %.1f%%", telegramButtonText(task.Name, 36), state, task.Percent))
	}
	return strings.Join(lines, "\n")
}

func (s *Server) telegramHistoryText() string {
	st, err := store.NewWithPath(s.databasePath())
	if err != nil {
		return "读取历史记录失败：" + err.Error()
	}
	defer st.Close()
	items, err := st.ListHistory(8, "")
	if err != nil {
		return "读取历史记录失败：" + err.Error()
	}
	if len(items) == 0 {
		return "暂无下载历史"
	}
	lines := []string{"最近下载历史："}
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("• %s · %s", telegramButtonText(item.Title, 40), item.CreatedAt.Format("01-02 15:04")))
	}
	return strings.Join(lines, "\n")
}

func (s *Server) telegramLogsText(limit int) string {
	logs, err := s.aiGetLogs(limit)
	if err != nil {
		return "读取日志失败：" + err.Error()
	}
	lines, _ := logs.([]string)
	if len(lines) == 0 {
		return "暂无日志"
	}
	return strings.Join(lines, "\n")
}

func (s *Server) telegramErrorsText() string {
	logs, err := s.aiGetLogs(200)
	if err != nil {
		return "读取日志失败：" + err.Error()
	}
	lines, _ := logs.([]string)
	var filtered []string
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "失败") || strings.Contains(lower, "warning") {
			filtered = append(filtered, line)
		}
	}
	if len(filtered) == 0 {
		return "最近没有错误日志"
	}
	if len(filtered) > 20 {
		filtered = filtered[len(filtered)-20:]
	}
	return strings.Join(filtered, "\n")
}

func (s *Server) handleTelegramExtendedCallback(ctx context.Context, cfg *config.Config, t config.TelegramConfig, callback telegramCallback) bool {
	data := strings.TrimSpace(callback.Data)
	chatID := callback.From.ID
	if callback.Message != nil {
		chatID = callback.Message.Chat.ID
	}
	switch {
	case strings.HasPrefix(data, "feedpage:"):
		page, _ := strconv.Atoi(strings.TrimPrefix(data, "feedpage:"))
		text, keyboard := s.telegramFeedsPageData(cfg, page)
		s.telegramReplyCallback(ctx, cfg, t, callback, text, keyboard)
		return true
	case strings.HasPrefix(data, "feedrun:"):
		name, err := telegramDecodeFeedToken(strings.TrimPrefix(data, "feedrun:"))
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "运行参数无效。", nil)
			return true
		}
		s.telegramReplyCallback(ctx, cfg, t, callback, "确认运行订阅「"+name+"」？", [][]telegramButton{{
			{Text: "确认运行", CallbackData: "runfeed:" + telegramFeedToken(name)},
			{Text: "取消", CallbackData: "cancel"},
		}})
		return true
	case strings.HasPrefix(data, "feedview:"):
		name, err := telegramDecodeFeedToken(strings.TrimPrefix(data, "feedview:"))
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "订阅参数无效。", nil)
			return true
		}
		text, buttons, err := s.telegramFeedDetailText(cfg, name)
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "读取订阅失败："+err.Error(), nil)
			return true
		}
		if len(buttons) > 0 {
			s.telegramReplyCallback(ctx, cfg, t, callback, text, [][]telegramButton{buttons})
		} else {
			s.telegramReplyCallback(ctx, cfg, t, callback, text, nil)
		}
		return true
	case data == "tasks":
		s.telegramReplyCallback(ctx, cfg, t, callback, s.telegramTasksText(), [][]telegramButton{{{Text: "刷新", CallbackData: "tasks"}}})
		return true
	case data == "history":
		s.telegramReplyCallback(ctx, cfg, t, callback, s.telegramHistoryText(), [][]telegramButton{{{Text: "刷新", CallbackData: "history"}}})
		return true
	case strings.HasPrefix(data, "logs:"):
		limit, _ := strconv.Atoi(strings.TrimPrefix(data, "logs:"))
		s.telegramReplyCallback(ctx, cfg, t, callback, s.telegramLogsText(limit), [][]telegramButton{{{Text: "最近日志", CallbackData: "logs:20"}, {Text: "最近错误", CallbackData: "errors"}}})
		return true
	case data == "errors":
		s.telegramReplyCallback(ctx, cfg, t, callback, s.telegramErrorsText(), [][]telegramButton{{{Text: "最近日志", CallbackData: "logs:20"}}})
		return true
	}
	return false
}
