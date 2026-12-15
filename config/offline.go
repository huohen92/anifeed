package config

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Subscription sources supported by the Web UI.
const (
	SourceMikan       = "mikan"
	SourceAniBT       = "anibt"
	SourceAnimeGarden = "animegarden"
	SourceOther       = "other"
)

// OfflineConfig holds defaults applied to every RSS subscription.
type OfflineConfig struct {
	DefaultCid           string
	BotSaveCid           string
	DefaultSavePath      string
	GlobalExclude        []string
	SkipX5               bool
	Retry                int
	AutoClearCompleted   bool
	AutoDisableCompleted bool
	// DualFolder enables moving a completed task from the offline folder to
	// FinalCid after renaming.
	DualFolder          bool
	FinalCid            string
	FinalMode           int
	FinalCid2           string
	FinalPathTemplate   string
	OnePerEpisode       bool
	PreferHigherVersion bool
	KeepOnlyVideo       bool
	AutoRules           bool

	// AutoPriority orders the options used by "apply best rules".
	AutoLanguage         []string
	AutoSubtitle         []string
	AutoContainer        []string
	AutoResolution       []string
	AutoCustom           []string
	HistoryRetentionDays int
}

// RenameConfig controls renaming completed offline entries.
type RenameConfig struct {
	Enabled  bool
	Template string
	Season   int
	Offset   int
}

// AutoConfig controls scheduled RSS runs.
type AutoConfig struct {
	Enabled         bool
	IntervalMinutes int
	RunOnStart      bool
}

// NotifyConfig controls the optional webhook notification.
type TriggerWebhookConfig struct {
	Enabled        bool
	URL            string
	Method         string
	Headers        string
	ContentType    string
	Body           string
	Events         []string
	TimeoutSeconds int
}

type NotifyConfig struct {
	Channels []NotifyChannel

	Type                   string // generic | wecom
	Webhook                string
	Content                []string // summary | details | errors | time
	Events                 []string // run | added | completed | failed | idle | hourly | wash
	OnSuccess              bool
	OnError                bool
	IdleEnabled            bool
	IdleDays               int
	Template               string
	EmojiEnabled           bool
	DownloadTimeoutMinutes int
	SkipNoChange           bool
	HourlyEnabled          bool
	HourlyHours            []int
	Trigger                TriggerWebhookConfig
}

// NotifyChannel is one independently configurable notification recipient.
type NotifyChannel struct {
	ID                   string
	Name                 string
	Enabled              bool
	Type                 string // generic | wecom | wecom_app | wecom_ws | telegram | trigger
	Webhook              string
	Content              []string
	Events               []string
	IdleEnabled          bool
	IdleDays             int
	Template             string
	TemplateWebhook      string
	TemplateWeCom        string
	TemplateTelegram     string
	TemplateWeComApp     string
	EmojiEnabled         bool
	SkipNoChange         bool
	PosterEnabled        bool
	AutoSaveEnabled      bool
	HourlyEnabled        bool
	HourlyHours          []int
	TelegramAPI          string
	TelegramToken        string
	TelegramChatIDs      []string
	TelegramUseAI        bool
	TelegramBot          bool
	WeComMode            string
	WeComAppBaseURL      string
	WeComAppCorpID       string
	WeComAppAgentID      string
	WeComAppSecret       string
	WeComAppToUser       string
	WeComCallbackEnabled bool
	WeComCallbackToken   string
	WeComCallbackAESKey  string
	WeComUseAI           bool
	WeComAIThinking      bool
	WeComMenu            string
	WeComBotID           string
	WeComBotSecret       string
	WeComBotChatIDs      []string
	WeComBotWSURL        string
	TriggerMethod        string
	TriggerHeaders       string
	TriggerContentType   string
	TriggerBody          string
}

// EffectiveChannels returns configured channels, or a single legacy channel.
func (n NotifyConfig) EffectiveChannels() []NotifyChannel {
	if len(n.Channels) > 0 {
		return n.Channels
	}
	if strings.TrimSpace(n.Webhook) == "" && !n.Trigger.Enabled {
		return nil
	}
	return []NotifyChannel{{
		ID:            "default",
		Name:          "默认通知",
		Enabled:       true,
		Type:          n.Type,
		Webhook:       n.Webhook,
		Content:       append([]string(nil), n.Content...),
		Events:        append([]string(nil), n.Events...),
		IdleEnabled:   n.IdleEnabled,
		IdleDays:      n.IdleDays,
		Template:      n.Template,
		EmojiEnabled:  n.EmojiEnabled,
		SkipNoChange:  n.SkipNoChange,
		HourlyEnabled: n.HourlyEnabled,
		HourlyHours:   append([]int(nil), n.HourlyHours...),
	}}
}

// NotifyConfigForChannel adapts one channel to the legacy notification shape.
func NotifyConfigForChannel(ch NotifyChannel) NotifyConfig {
	return NotifyConfig{
		Type:          ch.Type,
		Webhook:       ch.Webhook,
		Content:       append([]string(nil), ch.Content...),
		Events:        append([]string(nil), ch.Events...),
		IdleEnabled:   ch.IdleEnabled,
		IdleDays:      ch.IdleDays,
		Template:      ch.Template,
		EmojiEnabled:  ch.EmojiEnabled,
		SkipNoChange:  ch.SkipNoChange,
		HourlyEnabled: ch.HourlyEnabled,
		HourlyHours:   append([]int(nil), ch.HourlyHours...),
	}
}

// TMDBConfig holds TMDB API settings.
type TMDBConfig struct {
	API    string
	APIKey string
	Image  string
}

// SubscriptionConfig holds source and network defaults.
type SubscriptionConfig struct {
	MikanHost         string
	RSSTimeoutSeconds int
}

// DetectSource infers a subscription source from its RSS URL.
func DetectSource(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return SourceOther
	}
	switch strings.ToLower(u.Hostname()) {
	case "mikanani.me", "mikanime.tv":
		return SourceMikan
	case "anibt.net":
		return SourceAniBT
	case "animes.garden", "api.animes.garden":
		return SourceAnimeGarden
	default:
		return SourceOther
	}
}

// NormalizeSource validates a source name and falls back to URL detection.
func NormalizeSource(source, rawURL string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case SourceMikan, "mikanani", "mikanime":
		return SourceMikan
	case SourceAniBT, "ani-bt", "anibt.net":
		return SourceAniBT
	case SourceAnimeGarden, "anime-garden", "animes.garden":
		return SourceAnimeGarden
	case SourceOther, "generic", "rss":
		return SourceOther
	default:
		return DetectSource(rawURL)
	}
}

// SourceLabel returns a human-readable source name.
func SourceLabel(source string) string {
	switch source {
	case SourceMikan:
		return "Mikan"
	case SourceAniBT:
		return "AniBT"
	case SourceAnimeGarden:
		return "AnimeGarden"
	default:
		return "其他"
	}
}

// ExpandSavePath expands a save path template such as "番剧/${title}".
// Supported variables: ${title}, ${name}, ${site}, ${year}, ${month},
// ${day}, ${season}. Substituted values are sanitised so they remain valid
// 115 folder names.
func ExpandSavePath(template, name, site string, now time.Time) string {
	template = strings.TrimSpace(template)
	if template == "" {
		return ""
	}
	season := fmt.Sprintf("%d%s", now.Year(), seasonName(now.Month()))
	replacements := map[string]string{
		"${title}":  sanitizePathSegment(name),
		"${name}":   sanitizePathSegment(name),
		"${site}":   sanitizePathSegment(site),
		"${year}":   fmt.Sprintf("%d", now.Year()),
		"${month}":  fmt.Sprintf("%02d", int(now.Month())),
		"${day}":    fmt.Sprintf("%02d", now.Day()),
		"${season}": sanitizePathSegment(season),
	}
	for key, value := range replacements {
		template = strings.ReplaceAll(template, key, value)
	}
	template = strings.Trim(strings.TrimSpace(template), "/")
	return template
}

// ExpandFinalPath expands the final-folder template and additionally supports
// the anime season number, e.g. ${animeSeason} -> "Season 2".
func ExpandFinalPath(template, name, site string, seasonNumber int, now time.Time) string {
	return ExpandFinalPathWithMeta(template, name, site, seasonNumber, now.Year(), "", now)
}

// ExpandFinalPathWithMeta also supports ${titleYearTmdb} and ${tmdbid}.
func ExpandFinalPathWithMeta(template, name, site string, seasonNumber, year int, tmdbID string, now time.Time) string {
	expanded := ExpandSavePath(template, name, site, now)
	if seasonNumber <= 0 {
		seasonNumber = 1
	}
	if year <= 0 {
		year = now.Year()
	}
	expanded = strings.ReplaceAll(expanded, "${animeSeason}", sanitizePathSegment(fmt.Sprintf("Season %d", seasonNumber)))
	expanded = strings.ReplaceAll(expanded, "${animeSeasonCN}", sanitizePathSegment(fmt.Sprintf("第%d季", seasonNumber)))
	expanded = strings.ReplaceAll(expanded, "${quarter}", sanitizePathSegment(seasonName(now.Month())))
	expanded = strings.ReplaceAll(expanded, "${seasonNumber}", strconv.Itoa(seasonNumber))
	tmdbID = strings.TrimSpace(tmdbID)
	titleWithYear := fmt.Sprintf("%s (%d)", strings.TrimSpace(name), year)
	if tmdbID != "" {
		titleWithYear += fmt.Sprintf(" {tmdb-%s}", tmdbID)
	}
	expanded = strings.ReplaceAll(expanded, "${titleYearTmdb}", sanitizePathSegment(titleWithYear))
	expanded = strings.ReplaceAll(expanded, "${tmdbid}", sanitizePathSegment(tmdbID))
	return strings.Trim(strings.TrimSpace(expanded), "/")
}

func seasonName(month time.Month) string {
	switch {
	case month >= 1 && month <= 3:
		return "冬"
	case month >= 4 && month <= 6:
		return "春"
	case month >= 7 && month <= 9:
		return "夏"
	default:
		return "秋"
	}
}

func sanitizePathSegment(value string) string {
	value = strings.TrimSpace(value)
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_", "?", "_",
		"\"", "_", "<", "_", ">", "_", "|", "_",
	)
	value = replacer.Replace(value)
	value = strings.Trim(value, ". ")
	runes := []rune(value)
	if len(runes) > 80 {
		value = string(runes[:80])
	}
	if value == "" {
		value = "未命名"
	}
	return value
}

// DefaultOfflineConfig returns the defaults used when config.toml does not
// contain an [offline] section.
func DefaultGlobalExclude() []string {
	return []string{`720[Pp]`, `\d-\d`, `合集`, `特别篇`}
}

func DefaultOfflineConfig() OfflineConfig {
	language, subtitle, container, resolution := DefaultAutoPriority()
	return OfflineConfig{
		GlobalExclude:        DefaultGlobalExclude(),
		Retry:                0,
		OnePerEpisode:        false,
		PreferHigherVersion:  false,
		AutoLanguage:         language,
		AutoSubtitle:         subtitle,
		AutoContainer:        container,
		AutoResolution:       resolution,
		HistoryRetentionDays: 365,
	}
}

// DefaultRenameConfig returns the default rename template.
func DefaultRenameConfig() RenameConfig {
	return RenameConfig{
		Template: "[${subgroup}] ${title} S${seasonFormat}E${episodeFormat}",
		Season:   1,
	}
}

// DefaultAutoConfig returns the default scheduled-run configuration.
func DefaultAutoConfig() AutoConfig {
	return AutoConfig{IntervalMinutes: 30}
}

// DefaultNotifyConfig returns the default notification configuration.
func DefaultNotifyConfig() NotifyConfig {
	return NotifyConfig{
		Type:         "generic",
		Content:      DefaultNotifyContent(),
		EmojiEnabled: true,
		Events:       DefaultNotifyEvents(),
		OnSuccess:    true,
		OnError:      true,
		Trigger:      DefaultTriggerWebhookConfig(),
	}
}

// DefaultNotifyContent returns the sections included in text notifications.
func DefaultTriggerWebhookConfig() TriggerWebhookConfig {
	return TriggerWebhookConfig{
		Method:         "POST",
		ContentType:    "application/json",
		Body:           "{\"event\":\"${event}\",\"title\":\"${title}\",\"status\":\"${status}\",\"text\":${text_json},\"timestamp\":\"${timestamp}\"}",
		Events:         DefaultNotifyEvents(),
		TimeoutSeconds: 10,
	}
}

func DefaultNotifyContent() []string {
	return []string{"summary", "details", "errors", "time"}
}

// DefaultBGMConfig returns the default Bangumi API endpoint.
func DefaultBGMConfig() BGMConfig {
	return BGMConfig{API: "https://api.bgm.tv"}
}

// DefaultTMDBConfig returns the default TMDB endpoints.
// DefaultSubscriptionConfig returns source and network defaults.
func DefaultTMDBConfig() TMDBConfig {
	return TMDBConfig{API: "https://api.themoviedb.org", Image: "https://image.tmdb.org"}
}

func DefaultSubscriptionConfig() SubscriptionConfig {
	return SubscriptionConfig{
		MikanHost:         "https://mikanani.me",
		RSSTimeoutSeconds: 20,
	}
}

// DefaultNotifyTemplate is used for per-item update notifications.
func DefaultNotifyTemplate() string {
	return `${eventEmoji} 通知
🏷️ 事件类型: ${action}
📄 标题: ${title}
⭐ 评分: ${score}
🎬 TMDB标题: ${themoviedbName}
🔗 BGM: ${bgmUrl}
📺 季: ${season}
🎞️ 集: ${episode}
👥 字幕组: ${subgroup}
📊 进度: ${currentEpisodeNumber}/${totalEpisodeNumber}
📅 首播:  ${year}年${month}月${date}日
📌 事件: ${text}
🎵 BGM集标题: ${bgmEpisodeTitle}`
}

func legacyDefaultNotifyTemplate() string {
	return `通知
事件类型: ${action}
标题: ${title}
评分: ${score}
TMDB标题: ${themoviedbName}
BGM: ${bgmUrl}
季: ${season}
集: ${episode}
字幕组: ${subgroup}
进度: ${currentEpisodeNumber}/${totalEpisodeNumber}
首播:  ${year}年${month}月${date}日
事件: ${text}
BGM集标题: ${bgmEpisodeTitle}`
}

func normalizeNotifyTemplateForCompare(value string) string {
	lines := strings.Split(value, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	if len(lines) > 0 {
		lines[0] = strings.TrimSpace(strings.TrimPrefix(lines[0], "${eventEmoji} "))
	}
	return strings.Join(lines, "\n")
}

// DefaultNotifyEvents returns all supported notification event keys.
func DefaultNotifyEvents() []string {
	return []string{"run", "added", "completed", "renamed", "moved", "failed", "backup", "idle", "wash"}
}

func normalizeNotifyEvents(values []string) []string {
	allowed := map[string]bool{"run": true, "added": true, "completed": true, "renamed": true, "moved": true, "failed": true, "backup": true, "idle": true, "hourly": true, "wash": true, "emby_added": true}
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if allowed[value] && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

// NotifyEventEnabled reports whether a notification event is selected.
func NotifyEventEnabled(cfg NotifyConfig, event string) bool {
	events := cfg.Events
	if len(events) == 0 {
		events = DefaultNotifyEvents()
	}
	for _, value := range events {
		if value == event {
			return true
		}
	}
	return false
}

// TriggerEventEnabled reports whether a trigger-webhook event is selected.
func TriggerEventEnabled(cfg NotifyConfig, event string) bool {
	for _, value := range cfg.Trigger.Events {
		if value == event {
			return true
		}
	}
	return false
}

// PostProcessNotifyEnabled reports whether offline completion needs tracking
// even when no rename/move action is configured.
func PostProcessNotifyEnabled(cfg *Config) bool {
	return cfg != nil && (NotifyEventEnabled(cfg.Notify, "completed") || TriggerEventEnabled(cfg.Notify, "completed"))
}

// DefaultNotifyTemplateForType returns the starter template for one channel type.
func DefaultNotifyTemplateForType(channelType string) string {
	if strings.EqualFold(strings.TrimSpace(channelType), "wecom_ws") {
		return DefaultWeComWSTemplate()
	}
	return DefaultNotifyTemplate()
}

// DefaultWeComWSTemplate is the Markdown template used by WeCom AI bot active pushes.
func DefaultWeComWSTemplate() string {
	return `### ${eventEmoji} ${title}
**事件类型：** ${action}
**评分：** ${score}
**TMDB：** ${themoviedbName}
**BGM：** ${bgmUrl}
**季 / 集：** ${season} / ${episode}
**字幕组：** ${subgroup}
**进度：** ${currentEpisodeNumber}/${totalEpisodeNumber}
**首播：** ${year}年${month}月${date}日
**事件：** ${text}
**BGM 集标题：** ${bgmEpisodeTitle}`
}

// IsDefaultNotifyTemplate reports whether value is one of the built-in defaults.
func IsDefaultNotifyTemplate(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	firstLine := strings.SplitN(value, "\n", 2)[0]
	if firstLine != "通知" && firstLine != "${eventEmoji} 通知" {
		return false
	}
	return strings.Contains(value, "事件类型: ${action}") && strings.Contains(value, "BGM集标题: ${bgmEpisodeTitle}")
}

func setNotifyChannelTemplate(ch *NotifyChannel, channelType, value string) {
	switch strings.ToLower(strings.TrimSpace(channelType)) {
	case "wecom":
		ch.TemplateWeCom = value
	case "wecom_app":
		ch.TemplateWeComApp = value
	case "wecom_ws":
		ch.TemplateWeCom = value
	case "telegram":
		ch.TemplateTelegram = value
	default:
		ch.TemplateWebhook = value
	}
}

func fillNotifyChannelTemplates(ch *NotifyChannel) {
	all := []string{strings.TrimSpace(ch.TemplateWebhook), strings.TrimSpace(ch.TemplateWeCom), strings.TrimSpace(ch.TemplateWeComApp), strings.TrimSpace(ch.TemplateTelegram)}
	allSame := all[0] != ""
	for _, value := range all[1:] {
		if value != all[0] {
			allSame = false
			break
		}
	}
	if allSame {
		ch.TemplateWebhook = DefaultNotifyTemplateForType("webhook")
		ch.TemplateWeCom = DefaultNotifyTemplateForType("wecom")
		ch.TemplateWeComApp = DefaultNotifyTemplateForType("wecom_app")
		ch.TemplateTelegram = DefaultNotifyTemplateForType("telegram")
		switch activeChannelTemplateKey(ch.Type) {
		case "wecom":
			ch.Template = ch.TemplateWeCom
		case "wecom_app":
			ch.Template = ch.TemplateWeComApp
		case "telegram":
			ch.Template = ch.TemplateTelegram
		default:
			ch.Template = ch.TemplateWebhook
		}
		return
	}
	active := strings.TrimSpace(ch.Template)
	activeIsDefault := IsDefaultNotifyTemplate(active)
	for _, channelType := range []string{"webhook", "wecom", "wecom_app", "telegram"} {
		var current *string
		switch channelType {
		case "wecom":
			current = &ch.TemplateWeCom
		case "wecom_app":
			current = &ch.TemplateWeComApp
		case "telegram":
			current = &ch.TemplateTelegram
		default:
			current = &ch.TemplateWebhook
		}
		if strings.TrimSpace(*current) != "" {
			if IsDefaultNotifyTemplate(*current) {
				*current = DefaultNotifyTemplateForType(channelType)
			}
			continue
		}
		if channelType == activeChannelTemplateKey(ch.Type) && active != "" && !activeIsDefault {
			*current = active
			continue
		}
		*current = DefaultNotifyTemplateForType(channelType)
	}
	activeKey := activeChannelTemplateKey(ch.Type)
	if activeKey != "webhook" {
		var activePtr *string
		switch activeKey {
		case "wecom":
			activePtr = &ch.TemplateWeCom
		case "wecom_app":
			activePtr = &ch.TemplateWeComApp
		case "telegram":
			activePtr = &ch.TemplateTelegram
		}
		if activePtr != nil && strings.Contains(*activePtr, "BGM集标题") {
			*activePtr = DefaultNotifyTemplateForType(activeKey)
		}
	}
	if activeKey != "webhook" {
		var activePtr *string
		switch activeKey {
		case "wecom":
			activePtr = &ch.TemplateWeCom
		case "wecom_app":
			activePtr = &ch.TemplateWeComApp
		case "telegram":
			activePtr = &ch.TemplateTelegram
		}
		if activePtr != nil {
			lines := strings.Split(*activePtr, "\n")
			clean := make([]string, 0, len(lines))
			for _, line := range lines {
				if strings.Contains(line, "🖼️ 海报:") || strings.TrimSpace(line) == "${poster}" {
					continue
				}
				clean = append(clean, line)
			}
			*activePtr = strings.TrimSpace(strings.Join(clean, "\n"))
			if !strings.Contains(*activePtr, "事件类型: ${action}") && strings.Contains(*activePtr, "${action}") {
				*activePtr = DefaultNotifyTemplateForType(activeKey)
			}
		}
	}
	switch activeKey {
	case "wecom":
		ch.Template = ch.TemplateWeCom
	case "wecom_app":
		ch.Template = ch.TemplateWeComApp
	case "telegram":
		ch.Template = ch.TemplateTelegram
	default:
		ch.Template = ch.TemplateWebhook
	}
}

func activeChannelTemplateKey(channelType string) string {
	switch strings.ToLower(strings.TrimSpace(channelType)) {
	case "wecom":
		return "wecom"
	case "wecom_app":
		return "wecom_app"
	case "wecom_ws":
		return "wecom"
	case "telegram":
		return "telegram"
	default:
		return "webhook"
	}
}
