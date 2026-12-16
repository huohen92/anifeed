package webui

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/request"
)

type telegramChat struct {
	ID int64 `json:"id"`
}

type telegramFrom struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type telegramMessage struct {
	MessageID int64             `json:"message_id"`
	Chat      telegramChat      `json:"chat"`
	From      telegramFrom      `json:"from"`
	Text      string            `json:"text"`
	Photo     []json.RawMessage `json:"photo"`
}

type telegramCallback struct {
	ID      string           `json:"id"`
	Data    string           `json:"data"`
	From    telegramFrom     `json:"from"`
	Message *telegramMessage `json:"message"`
}

type telegramUpdate struct {
	UpdateID      int64             `json:"update_id"`
	Message       *telegramMessage  `json:"message"`
	CallbackQuery *telegramCallback `json:"callback_query"`
}

type telegramUpdatesResponse struct {
	OK          bool             `json:"ok"`
	Result      []telegramUpdate `json:"result"`
	Description string           `json:"description"`
	ErrorCode   int              `json:"error_code"`
}

type telegramButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
}

type telegramReplyMarkup struct {
	InlineKeyboard [][]telegramButton `json:"inline_keyboard"`
}

type telegramAPIResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	ErrorCode   int             `json:"error_code"`
}

func (s *Server) telegramHTTPClient(cfg *config.Config, timeout time.Duration, api string) *http.Client {
	transport := request.NewIPv4Transport()
	apiHost := ""
	if parsed, err := url.Parse(api); err == nil {
		apiHost = parsed.Hostname()
	}
	if cfg != nil && cfg.Proxy.Enabled && !telegramIsLocalHost(apiHost) {
		if parsed, err := url.Parse(cfg.Proxy.URL()); err == nil && parsed.Scheme != "" {
			transport.Proxy = http.ProxyURL(parsed)
		}
	}
	return &http.Client{Timeout: timeout, Transport: transport}
}

func redactTelegramToken(text, token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return text
	}
	text = strings.ReplaceAll(text, token, "***")
	text = strings.ReplaceAll(text, url.PathEscape(token), "***")
	return text
}

func (s *Server) telegramCall(ctx context.Context, cfg *config.Config, api, token, method string, payload any, out any, timeout time.Duration) error {
	base := strings.TrimRight(strings.TrimSpace(api), "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("Telegram Bot Token 为空")
	}
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	endpoint := base + "/bot" + url.PathEscape(token) + "/" + method
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return fmt.Errorf("创建 Telegram 请求失败: %s", redactTelegramToken(err.Error(), token))
	}
	req.Header.Set("Content-Type", "application/json")
	client := s.telegramHTTPClient(cfg, timeout, base)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Telegram API 连接失败: %s", redactTelegramToken(err.Error(), token))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	var envelope telegramAPIResponse
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("Telegram API 返回格式错误（HTTP %d）", resp.StatusCode)
	}
	if !envelope.OK {
		if envelope.Description != "" {
			return fmt.Errorf("Telegram: %s", envelope.Description)
		}
		return fmt.Errorf("Telegram API 请求失败（HTTP %d）", resp.StatusCode)
	}
	if out != nil && len(envelope.Result) > 0 {
		if err := json.Unmarshal(envelope.Result, out); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) telegramGetMe(ctx context.Context, cfg *config.Config, api, token string) (string, error) {
	var result struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}
	if err := s.telegramCall(ctx, cfg, api, token, "getMe", nil, &result, 12*time.Second); err != nil {
		return "", err
	}
	if result.Username != "" {
		return "@" + result.Username, nil
	}
	return fmt.Sprintf("%d", result.ID), nil
}

func (s *Server) telegramGetUpdates(ctx context.Context, cfg *config.Config, t config.TelegramConfig, offset int64) ([]telegramUpdate, error) {
	payload := map[string]any{
		"offset": offset, "timeout": 25,
		"allowed_updates": []string{"message", "callback_query"},
	}
	var result []telegramUpdate
	if err := s.telegramCall(ctx, cfg, t.API, t.Token, "getUpdates", payload, &result, 40*time.Second); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Server) telegramSend(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, text string, keyboard [][]telegramButton) error {
	return s.telegramSendWithID(ctx, cfg, t, chatID, text, keyboard, nil)
}

func (s *Server) telegramSendWithID(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, text string, keyboard [][]telegramButton, messageID *int64) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if len([]rune(text)) > 3900 {
		text = string([]rune(text)[:3900]) + "\n…"
	}
	payload := map[string]any{"chat_id": chatID, "text": text, "disable_web_page_preview": true}
	if len(keyboard) > 0 {
		payload["reply_markup"] = telegramReplyMarkup{InlineKeyboard: keyboard}
	}
	var result struct {
		MessageID int64 `json:"message_id"`
	}
	var out any
	if messageID != nil {
		out = &result
	}
	err := s.telegramCall(ctx, cfg, t.API, t.Token, "sendMessage", payload, out, 20*time.Second)
	if err == nil && messageID != nil {
		*messageID = result.MessageID
	}
	return err
}

func (s *Server) telegramEditText(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID, messageID int64, text string, keyboard [][]telegramButton) error {
	if len([]rune(text)) > 3900 {
		text = string([]rune(text)[:3900]) + "\n…"
	}
	payload := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text, "disable_web_page_preview": true}
	if len(keyboard) > 0 {
		payload["reply_markup"] = telegramReplyMarkup{InlineKeyboard: keyboard}
	}
	return s.telegramCall(ctx, cfg, t.API, t.Token, "editMessageText", payload, nil, 20*time.Second)
}

func (s *Server) telegramAnswerCallback(ctx context.Context, cfg *config.Config, t config.TelegramConfig, id string) {
	_ = s.telegramCall(ctx, cfg, t.API, t.Token, "answerCallbackQuery", map[string]any{"callback_query_id": id}, nil, 8*time.Second)
}

func (s *Server) telegramSleep(ctx context.Context, duration time.Duration) bool {
	s.telegramMu.Lock()
	wake := s.telegramWake
	if wake == nil {
		wake = make(chan struct{})
		s.telegramWake = wake
	}
	s.telegramMu.Unlock()
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-wake:
		return true
	case <-timer.C:
		return false
	}
}

func (s *Server) telegramGenerationSnapshot() uint64 {
	s.telegramMu.Lock()
	defer s.telegramMu.Unlock()
	return s.telegramGeneration
}

// wakeTelegramBot resets the polling backoff after configuration is saved.
func (s *Server) wakeTelegramBot() {
	s.telegramMu.Lock()
	s.telegramGeneration++
	if s.telegramWake != nil {
		close(s.telegramWake)
	}
	s.telegramWake = make(chan struct{})
	s.telegramMu.Unlock()
}

func (s *Server) startTelegramLoop(ctx context.Context) {
	s.telegramMu.Lock()
	if s.telegramStarted {
		s.telegramMu.Unlock()
		return
	}
	loopCtx, cancel := context.WithCancel(ctx)
	s.telegramStarted = true
	s.telegramCancel = cancel
	s.telegramMu.Unlock()
	defer func() {
		s.telegramMu.Lock()
		s.telegramStarted = false
		s.telegramCancel = nil
		s.telegramMu.Unlock()
	}()

	var offset int64
	fingerprint := ""
	failures := 0
	generation := s.telegramGenerationSnapshot()
	for {
		select {
		case <-loopCtx.Done():
			return
		default:
		}
		if s.telegramGenerationSnapshot() != generation {
			failures = 0
			generation = s.telegramGenerationSnapshot()
			log.Printf("[telegram] 配置已保存，重置失败次数并立即重试")
		}
		cfg := s.configSnapshot()
		if cfg == nil {
			if s.telegramSleep(loopCtx, 3*time.Second) {
				failures = 0
				generation = s.telegramGenerationSnapshot()
			}
			continue
		}
		t := cfg.Telegram
		if !t.Enabled || strings.TrimSpace(t.Token) == "" {
			if s.telegramSleep(loopCtx, 3*time.Second) {
				failures = 0
				generation = s.telegramGenerationSnapshot()
			}
			continue
		}
		nextFingerprint := strings.TrimSpace(t.API) + "|" + strings.TrimSpace(t.Token)
		if nextFingerprint != fingerprint {
			offset = 0
			fingerprint = nextFingerprint
			failures = 0
			log.Printf("[telegram] 机器人已启动")
			go s.telegramSetCommands(loopCtx, cfg, t)
		}
		updates, err := s.telegramGetUpdates(loopCtx, cfg, t, offset)
		if err != nil {
			if loopCtx.Err() != nil {
				return
			}
			if s.telegramGenerationSnapshot() != generation {
				failures = 0
				generation = s.telegramGenerationSnapshot()
				log.Printf("[telegram] 配置已保存，重置失败次数并立即重试")
				continue
			}
			failures++
			if failures >= 10 {
				log.Printf("[telegram] 连续失败 %d 次，改为 5 分钟后重试", failures)
				if s.telegramSleep(loopCtx, 5*time.Minute) {
					failures = 0
					generation = s.telegramGenerationSnapshot()
					log.Printf("[telegram] 配置已保存，重置失败次数并立即重试")
				}
			} else {
				log.Printf("[telegram] 获取更新失败: %v（API: %s，第 %d 次）", err, t.API, failures)
				if s.telegramSleep(loopCtx, 5*time.Second) {
					failures = 0
					generation = s.telegramGenerationSnapshot()
					log.Printf("[telegram] 配置已保存，重置失败次数并立即重试")
				}
			}
			continue
		}
		failures = 0
		generation = s.telegramGenerationSnapshot()
		for _, update := range updates {
			if update.UpdateID >= offset {
				offset = update.UpdateID + 1
			}
			s.handleTelegramUpdate(loopCtx, cfg, t, update)
		}
	}
}

func (s *Server) stopTelegramBot() {
	s.telegramMu.Lock()
	if s.telegramCancel != nil {
		s.telegramCancel()
		s.telegramCancel = nil
	}
	s.telegramMu.Unlock()
}

func telegramChatIDAllowed(t config.TelegramConfig, chatID int64) bool {
	if len(t.AllowedChatIDs) == 0 {
		return false
	}
	for _, value := range t.AllowedChatIDs {
		if strings.TrimSpace(value) == strconv.FormatInt(chatID, 10) {
			return true
		}
	}
	return false
}

func (s *Server) handleTelegramUpdate(ctx context.Context, cfg *config.Config, t config.TelegramConfig, update telegramUpdate) {
	if update.Message != nil {
		s.handleTelegramMessage(ctx, cfg, t, *update.Message)
		return
	}
	if update.CallbackQuery != nil {
		s.handleTelegramCallback(ctx, cfg, t, *update.CallbackQuery)
	}
}

func (s *Server) handleTelegramMessage(ctx context.Context, cfg *config.Config, t config.TelegramConfig, msg telegramMessage) {
	chatID := msg.Chat.ID
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		return
	}
	if strings.HasPrefix(text, "/id") {
		_ = s.telegramSend(ctx, cfg, t, chatID, fmt.Sprintf("Chat ID：`%d`\n把此 ID 填入 AniFeed 的 Telegram 允许 Chat ID。", chatID), nil)
		return
	}
	if !telegramChatIDAllowed(t, chatID) {
		_ = s.telegramSend(ctx, cfg, t, chatID, fmt.Sprintf("未授权的 Chat ID：%d\n请先在 AniFeed 设置中添加此 ID。", chatID), nil)
		return
	}
	if channel := telegramAutoSaveChannel(cfg, t); channel != nil {
		if reply, handled := s.handleBotAutoSave(cfg, *channel, text); handled {
			_ = s.telegramSend(ctx, cfg, t, chatID, reply, nil)
			return
		}
	}
	command, args := splitTelegramCommand(text)
	switch command {
	case "/start":
		rows := [][]telegramButton{
			{{Text: "运行状态", CallbackData: "status"}, {Text: "订阅列表", CallbackData: "feeds"}},
			{{Text: "帮助", CallbackData: "help"}},
		}
		if row := telegramTriggerKeyboardRow(cfg); row != nil {
			rows = append(rows, row)
		}
		_ = s.telegramSend(ctx, cfg, t, chatID, "欢迎使用 AniFeed Telegram 机器人。", rows)
	case "/help":
		s.telegramSendHelp(ctx, cfg, t, chatID, false)
	case "/triggerwebhook", "/trigger":
		if !triggerWebhookReady(cfg) {
			_ = s.telegramSend(ctx, cfg, t, chatID, "尚未启用或配置触发 Webhook", nil)
			return
		}
		if err := s.sendTriggerTest(); err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "手动触发 Webhook 失败："+err.Error(), nil)
			return
		}
		_ = s.telegramSend(ctx, cfg, t, chatID, "已手动触发 Webhook："+triggerWebhookName(cfg), nil)
	case "/status":
		s.telegramStatusWithButtons(ctx, cfg, t, chatID)
	case "/feeds":
		s.telegramSendFeedsPage(ctx, cfg, t, chatID, 0)
	case "/feed":
		if strings.TrimSpace(args) == "" {
			_ = s.telegramSend(ctx, cfg, t, chatID, "用法：/feed 订阅名称", nil)
			return
		}
		text, buttons, err := s.telegramFeedDetailText(cfg, args)
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "读取订阅失败："+err.Error(), nil)
			return
		}
		if len(buttons) > 0 {
			_ = s.telegramSend(ctx, cfg, t, chatID, text, [][]telegramButton{buttons})
		} else {
			_ = s.telegramSend(ctx, cfg, t, chatID, text, nil)
		}
	case "/tasks":
		_ = s.telegramSend(ctx, cfg, t, chatID, s.telegramTasksText(), [][]telegramButton{{{Text: "刷新", CallbackData: "tasks"}}})
	case "/history":
		_ = s.telegramSend(ctx, cfg, t, chatID, s.telegramHistoryText(), [][]telegramButton{{{Text: "刷新", CallbackData: "history"}}})
	case "/errors":
		_ = s.telegramSend(ctx, cfg, t, chatID, s.telegramErrorsText(), [][]telegramButton{{{Text: "最近日志", CallbackData: "logs:20"}}})
	case "/logs":
		limit, _ := strconv.Atoi(strings.TrimSpace(args))
		if limit <= 0 {
			limit = 20
		}
		_ = s.telegramSend(ctx, cfg, t, chatID, s.telegramLogsText(limit), [][]telegramButton{{{Text: "最近日志", CallbackData: "logs:20"}, {Text: "最近错误", CallbackData: "errors"}}})
	case "/find":
		if strings.TrimSpace(args) == "" {
			_ = s.telegramSend(ctx, cfg, t, chatID, "用法：/find 代理认证", nil)
			return
		}
		results := aiSearchSettings(args, 8)
		lines := []string{"设置搜索结果："}
		for _, item := range results {
			path, _ := item["path"].(string)
			lines = append(lines, "• "+path)
		}
		if len(results) == 0 {
			lines = append(lines, "没有找到匹配项")
		}
		_ = s.telegramSend(ctx, cfg, t, chatID, strings.Join(lines, "\n"), nil)
	case "/runall":
		_ = s.telegramSend(ctx, cfg, t, chatID, "确认运行全部启用订阅？", [][]telegramButton{{
			{Text: "确认运行全部", CallbackData: "runall_confirm"},
			{Text: "取消", CallbackData: "cancel"},
		}})
	case "/run":
		name := strings.TrimSpace(args)
		if name == "" {
			_ = s.telegramSend(ctx, cfg, t, chatID, "用法：/run 订阅名称", nil)
			return
		}
		s.telegramFindCandidates(ctx, cfg, t, chatID, name)
	case "/clear":
		s.telegramMu.Lock()
		delete(s.telegramHistory, chatID)
		s.telegramMu.Unlock()
		_ = s.telegramSend(ctx, cfg, t, chatID, "已清空当前聊天上下文。", nil)
	case "/settings":
		settings, err := s.aiGetSettings()
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "读取设置失败："+err.Error(), nil)
			return
		}
		data, _ := json.MarshalIndent(settings, "", "  ")
		_ = s.telegramSend(ctx, cfg, t, chatID, string(data), nil)
	default:
		if strings.HasPrefix(text, "/") {
			_ = s.telegramSend(ctx, cfg, t, chatID, "未知命令，使用 /help 查看帮助。", nil)
			return
		}
		if !t.UseAI {
			_ = s.telegramSend(ctx, cfg, t, chatID, "AI 对话已关闭。使用 /help 查看命令。", nil)
			return
		}
		s.telegramAI(ctx, cfg, t, chatID, text)
	}
}

func splitTelegramCommand(text string) (string, string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", ""
	}
	parts := strings.SplitN(text, " ", 2)
	command := parts[0]
	if at := strings.Index(command, "@"); at > 0 {
		command = command[:at]
	}
	args := ""
	if len(parts) == 2 {
		args = strings.TrimSpace(parts[1])
	}
	return command, args
}

func (s *Server) telegramStatusText(cfg *config.Config) string {
	feeds := allFeeds(cfg)
	enabled := 0
	for _, feed := range feeds {
		if feed.IsEnabled() {
			enabled++
		}
	}
	lines := []string{fmt.Sprintf("AniFeed v%s\n订阅：%d（启用 %d）\n自动运行：%v\nAI：%v\n代理：%v",
		versionText(), len(feeds), enabled, cfg.Auto.Enabled, cfg.AI.Enabled, cfg.Proxy.Enabled)}
	if stats := s.collectResourceStats(cfg, 0); stats != nil {
		lines = append(lines, "\n当前占用：")
		lines = append(lines, "• 内存："+formatResourceBytes(stats.RSSBytes))
		if stats.DiskTotalBytes > 0 {
			lines = append(lines, fmt.Sprintf("• 磁盘：已用 %.1f%% · 剩余 %s", stats.DiskUsedPercent, formatResourceBytes(stats.DiskFreeBytes)))
		}
		if load := systemLoadAverage(); load != "" {
			lines = append(lines, fmt.Sprintf("• CPU：%d 核 · 负载 %s", stats.NumCPU, load))
		} else {
			lines = append(lines, fmt.Sprintf("• CPU：%d 核", stats.NumCPU))
		}
		lines = append(lines, fmt.Sprintf("• 协程：%d", stats.Goroutines))
	}
	return strings.Join(lines, "\n")
}

func (s *Server) telegramFeedsText(cfg *config.Config) string {
	lines := []string{"订阅列表："}
	for _, feed := range allFeeds(cfg) {
		state := "停用"
		if feed.IsEnabled() {
			state = "启用"
		}
		lines = append(lines, fmt.Sprintf("• %s [%s] %d 集 · 偏移 %d · 备用 %d", feed.Name, state, feed.TotalEpisodes, feed.RenameOffset, len(feed.Subgroups)))
	}
	if len(lines) == 1 {
		lines = append(lines, "暂无订阅")
	}
	return strings.Join(lines, "\n")
}

func telegramHelpText(welcome bool) string {
	title := "AniFeed Telegram 机器人\n\n"
	if welcome {
		title = "欢迎使用 AniFeed Telegram 机器人。\n\n"
	}
	return title + `命令：
/status  运行状态
/feeds  订阅列表（分页 + 按钮）
/feed 名称  订阅详情
/run 名称  运行单个订阅（支持模糊匹配）
/runall  运行全部
/tasks  最近离线任务
/history  最近下载历史
/logs 20  最近日志
/errors  最近错误
/find 关键词  查找设置
/settings  设置摘要
/clear  清空 AI 上下文
/id  查看当前 Chat ID
/triggerwebhook  手动触发 Webhook
/help  帮助

直接发送文字会使用 AI 助手，修改和运行仍需确认。`
}

func telegramTriggerKeyboardRow(cfg *config.Config) []telegramButton {
	if !triggerWebhookReady(cfg) {
		return nil
	}
	label := triggerWebhookName(cfg)
	if len([]rune(label)) > 32 {
		label = string([]rune(label)[:32]) + "…"
	}
	return []telegramButton{{Text: label, CallbackData: "triggerwebhook"}}
}

func telegramHelpKeyboard(cfg *config.Config) [][]telegramButton {
	rows := [][]telegramButton{
		{{Text: "订阅列表", CallbackData: "feeds"}, {Text: "运行状态", CallbackData: "status"}},
		{{Text: "运行全部", CallbackData: "runall"}, {Text: "最近日志", CallbackData: "logs:20"}},
		{{Text: "最近任务", CallbackData: "tasks"}, {Text: "最近历史", CallbackData: "history"}},
	}
	if row := telegramTriggerKeyboardRow(cfg); row != nil {
		rows = append(rows, row)
	}
	return rows
}

func (s *Server) telegramSendHelp(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, welcome bool) {
	_ = s.telegramSend(ctx, cfg, t, chatID, telegramHelpText(welcome), telegramHelpKeyboard(cfg))
}

func (s *Server) telegramAI(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, text string) {
	aiCfg, err := s.aiClientConfig()
	if err != nil {
		_ = s.telegramSend(ctx, cfg, t, chatID, "AI 不可用："+err.Error(), nil)
		return
	}
	var thinkingID int64
	_ = s.telegramSendWithID(ctx, cfg, t, chatID, "思考中…", nil, &thinkingID)
	s.telegramMu.Lock()
	history := append([]aiMessage(nil), s.telegramHistory[chatID]...)
	s.telegramMu.Unlock()
	messages := []aiAPIMessage{{Role: "system", Content: s.aiSystemPrompt(aiCfg)}}
	for _, item := range history {
		if item.Role == "user" || item.Role == "assistant" {
			messages = append(messages, aiAPIMessage{Role: item.Role, Content: item.Content})
		}
	}
	messages = append(messages, aiAPIMessage{Role: "user", Content: text})
	resp, err := s.runAIChat(ctx, aiCfg, messages)
	if err != nil {
		if thinkingID != 0 {
			_ = s.telegramEditText(ctx, cfg, t, chatID, thinkingID, "AI 请求失败："+err.Error(), nil)
		} else {
			_ = s.telegramSend(ctx, cfg, t, chatID, "AI 请求失败："+err.Error(), nil)
		}
		return
	}
	s.telegramMu.Lock()
	history = append(history, aiMessage{Role: "user", Content: text}, aiMessage{Role: "assistant", Content: resp.Reply})
	if len(history) > 20 {
		history = history[len(history)-20:]
	}
	s.telegramHistory[chatID] = history
	s.telegramMu.Unlock()
	if resp.Pending != nil {
		keyboard := [][]telegramButton{{
			{Text: "确认执行", CallbackData: "ai_confirm:" + resp.Pending.Token},
			{Text: "取消", CallbackData: "ai_cancel"},
		}}
		if thinkingID != 0 {
			_ = s.telegramEditText(ctx, cfg, t, chatID, thinkingID, "操作需要确认：\n"+resp.Pending.Summary, keyboard)
		} else {
			_ = s.telegramSend(ctx, cfg, t, chatID, "操作需要确认：\n"+resp.Pending.Summary, keyboard)
		}
		return
	}
	if thinkingID != 0 {
		if editErr := s.telegramEditText(ctx, cfg, t, chatID, thinkingID, resp.Reply, nil); editErr != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, resp.Reply, nil)
		}
	} else {
		_ = s.telegramSend(ctx, cfg, t, chatID, resp.Reply, nil)
	}
}

func (s *Server) handleTelegramCallback(ctx context.Context, cfg *config.Config, t config.TelegramConfig, callback telegramCallback) {
	chatID := callback.From.ID
	if callback.Message != nil {
		chatID = callback.Message.Chat.ID
	}
	if !telegramChatIDAllowed(t, chatID) {
		s.telegramAnswerCallback(ctx, cfg, t, callback.ID)
		return
	}
	s.telegramAnswerCallback(ctx, cfg, t, callback.ID)
	data := strings.TrimSpace(callback.Data)
	if s.handleTelegramExtendedCallback(ctx, cfg, t, callback) {
		return
	}
	switch {
	case data == "feeds":
		text, keyboard := s.telegramFeedsPageData(cfg, 0)
		s.telegramReplyCallback(ctx, cfg, t, callback, text, keyboard)
	case data == "status":
		s.telegramReplyCallback(ctx, cfg, t, callback, s.telegramStatusText(cfg), [][]telegramButton{
			{{Text: "运行全部", CallbackData: "runall"}, {Text: "订阅列表", CallbackData: "feeds"}},
			{{Text: "最近日志", CallbackData: "logs:20"}, {Text: "刷新", CallbackData: "status"}},
		})
	case data == "help":
		s.telegramReplyCallback(ctx, cfg, t, callback, telegramHelpText(false), telegramHelpKeyboard(cfg))
	case data == "triggerwebhook":
		if !triggerWebhookReady(cfg) {
			s.telegramReplyCallback(ctx, cfg, t, callback, "尚未启用或配置触发 Webhook", nil)
			return
		}
		if err := s.sendTriggerTest(); err != nil {
			s.telegramReplyCallback(ctx, cfg, t, callback, "手动触发 Webhook 失败："+err.Error(), nil)
			return
		}
		s.telegramReplyCallback(ctx, cfg, t, callback, "已手动触发 Webhook："+triggerWebhookName(cfg), nil)
	case data == "runall":
		s.telegramReplyCallback(ctx, cfg, t, callback, "确认运行全部启用订阅？", [][]telegramButton{{
			{Text: "确认运行全部", CallbackData: "runall_confirm"},
			{Text: "取消", CallbackData: "cancel"},
		}})
	case data == "runall_confirm":
		message, err := s.aiRunAll()
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "启动失败："+err.Error(), nil)
			return
		}
		s.telegramReplyCallback(ctx, cfg, t, callback, message, nil)
	case data == "cancel", data == "ai_cancel":
		s.telegramReplyCallback(ctx, cfg, t, callback, "已取消。", nil)
	case strings.HasPrefix(data, "runfeed:"):
		raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(data, "runfeed:"))
		if err != nil {
			_ = s.telegramSend(ctx, cfg, t, chatID, "运行参数无效。", nil)
			return
		}
		message, err := s.aiRunFeed(string(raw))
		if err != nil {
			s.telegramReplyCallback(ctx, cfg, t, callback, "启动失败："+err.Error(), nil)
			return
		}
		s.telegramReplyCallback(ctx, cfg, t, callback, message, nil)
	case strings.HasPrefix(data, "ai_confirm:"):
		if cfg == nil || cfg.AI.Permission != "full" {
			s.telegramReplyCallback(ctx, cfg, t, callback, "当前 AI 权限不足以执行该操作。", nil)
			return
		}
		token := strings.TrimPrefix(data, "ai_confirm:")
		s.aiMu.Lock()
		pending, ok := s.aiPending[token]
		if ok {
			delete(s.aiPending, token)
		}
		s.aiMu.Unlock()
		if !ok || time.Now().After(pending.Expires) {
			s.telegramReplyCallback(ctx, cfg, t, callback, "确认已过期，请重新发起。", nil)
			return
		}
		message, err := s.executeAIAction(cfg, pending)
		if err != nil {
			s.telegramReplyCallback(ctx, cfg, t, callback, "执行失败："+err.Error(), nil)
			return
		}
		s.telegramReplyCallback(ctx, cfg, t, callback, message, nil)
	default:
		s.telegramReplyCallback(ctx, cfg, t, callback, "未知操作。", nil)
	}
}

func (s *Server) handleTelegramTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		API   string `json:"api"`
		Token string `json:"token"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	cfg := s.configSnapshot()
	api := strings.TrimSpace(req.API)
	if api == "" && cfg != nil {
		api = cfg.Telegram.API
	}
	token := strings.TrimSpace(req.Token)
	if token == "" && cfg != nil {
		token = cfg.Telegram.Token
	}
	name, err := s.telegramGetMe(r.Context(), cfg, api, token)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "username": name})
}

func telegramIsLocalHost(host string) bool {
	host = strings.ToLower(strings.Trim(host, "[]"))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate())
}
