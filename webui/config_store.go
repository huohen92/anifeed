package webui

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/huohen92/anifeed/config"
)

// EditableAuth is the [auth] section exposed to the UI.
type EditableAuth struct {
	CookiesFile string `json:"cookies_file"`
	Cookies     string `json:"cookies"`
}

// EditableServer is the [server] section exposed to the UI.
type EditableServer struct {
	Host             string   `json:"host"`
	Port             int      `json:"port"`
	AccessToken      string   `json:"access_token"`
	AuthEnabled      bool     `json:"auth_enabled"`
	AuthUsername     string   `json:"auth_username"`
	AuthPassword     string   `json:"auth_password"`
	LoginMaxAttempts int      `json:"login_max_attempts"`
	LoginWhitelist   []string `json:"login_whitelist"`
	passwordHash     string
	passwordSalt     string
}

// EditableDatabase is the [database] section exposed to the UI.
type EditableDatabase struct {
	Path string `json:"path"`
}

// EditableP115 is the [p115] section exposed to the UI.
type EditableP115 struct {
	DisableCache  bool `json:"disable_cache"`
	ChunkDelay    int  `json:"chunk_delay"`
	ChunkSize     int  `json:"chunk_size"`
	CooldownMinMs int  `json:"cooldown_min_ms"`
	CooldownMaxMs int  `json:"cooldown_max_ms"`
}

// EditableProxy is the [proxy] section exposed to the UI.
type EditableProxy struct {
	Enabled  bool   `json:"enabled"`
	Type     string `json:"type"`
	HTTP     string `json:"http"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// EditableSubscription holds source and network defaults.
type EditableSubscription struct {
	MikanHost         string `json:"mikan_host"`
	RSSTimeoutSeconds int    `json:"rss_timeout_seconds"`
}

// EditableOffline holds defaults applied to every offline task.
type EditableOffline struct {
	DefaultCid           string   `json:"default_cid"`
	BotSaveCid           string   `json:"bot_save_cid"`
	DefaultSavePath      string   `json:"default_savepath"`
	GlobalExclude        []string `json:"global_exclude"`
	SkipX5               bool     `json:"skip_x5"`
	Retry                int      `json:"retry"`
	AutoClearCompleted   bool     `json:"auto_clear_completed"`
	AutoDisableCompleted bool     `json:"auto_disable_completed"`
	OnePerEpisode        bool     `json:"one_per_episode"`
	PreferHigherVersion  bool     `json:"prefer_higher_version"`
	KeepOnlyVideo        bool     `json:"keep_only_video"`
	AutoLanguage         []string `json:"auto_language"`
	AutoSubtitle         []string `json:"auto_subtitle"`
	AutoContainer        []string `json:"auto_container"`
	AutoResolution       []string `json:"auto_resolution"`
	AutoCustom           []string `json:"auto_custom"`
	AutoRules            bool     `json:"auto_rules"`
	DualFolder           bool     `json:"dual_folder"`
	FinalCid             string   `json:"final_cid"`
	FinalMode            int      `json:"final_mode"`
	FinalCid2            string   `json:"final_cid2"`
	FinalPathTemplate    string   `json:"final_path_template"`
	HistoryRetentionDays int      `json:"history_retention_days"`
}

// EditableTMDB holds TMDB API settings.
type EditableBGM struct {
	API string `json:"api"`
}

type EditableTMDB struct {
	API    string `json:"api"`
	APIKey string `json:"api_key"`
	Image  string `json:"image"`
}

// EditableRename holds completed-download rename settings.
type EditableRename struct {
	Enabled  bool   `json:"enabled"`
	Template string `json:"template"`
	Season   int    `json:"season"`
	Offset   int    `json:"offset"`
}

// EditableAuto holds scheduled-run settings.
type EditableAuto struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"interval_minutes"`
	RunOnStart      bool `json:"run_on_start"`
}

// EditableNotify holds webhook notification settings.
type EditableTriggerWebhook struct {
	Enabled        bool     `json:"enabled"`
	URL            string   `json:"url"`
	Method         string   `json:"method"`
	Headers        string   `json:"headers"`
	ContentType    string   `json:"content_type"`
	Body           string   `json:"body"`
	Events         []string `json:"events"`
	TimeoutSeconds int      `json:"timeout_seconds"`
}

// EditableNotifyChannel is one independently configurable notification channel.
type EditableNotifyChannel struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	Enabled              bool     `json:"enabled"`
	Type                 string   `json:"type"`
	Webhook              string   `json:"webhook"`
	Content              []string `json:"content"`
	Events               []string `json:"events"`
	IdleEnabled          bool     `json:"idle_enabled"`
	IdleDays             int      `json:"idle_days"`
	Template             string   `json:"template"`
	TemplateWebhook      string   `json:"template_webhook"`
	TemplateWeCom        string   `json:"template_wecom"`
	TemplateTelegram     string   `json:"template_telegram"`
	TemplateWeComApp     string   `json:"template_wecom_app"`
	EmojiEnabled         bool     `json:"emoji_enabled"`
	SkipNoChange         bool     `json:"skip_no_change"`
	PosterEnabled        bool     `json:"poster_enabled"`
	AutoSaveEnabled      bool     `json:"autosave_enabled"`
	HourlyEnabled        bool     `json:"hourly_enabled"`
	HourlyHours          []int    `json:"hourly_hours"`
	TelegramAPI          string   `json:"telegram_api"`
	TelegramToken        string   `json:"telegram_token"`
	TelegramChatIDs      string   `json:"telegram_chat_ids"`
	TelegramUseAI        bool     `json:"telegram_use_ai"`
	TelegramBot          bool     `json:"telegram_bot"`
	WeComMode            string   `json:"wecom_mode"`
	WeComAppBaseURL      string   `json:"wecom_app_base_url"`
	WeComAppCorpID       string   `json:"wecom_app_corp_id"`
	WeComAppAgentID      string   `json:"wecom_app_agent_id"`
	WeComAppSecret       string   `json:"wecom_app_secret"`
	WeComAppToUser       string   `json:"wecom_app_to_user"`
	WeComCallbackEnabled bool     `json:"wecom_callback_enabled"`
	WeComCallbackToken   string   `json:"wecom_callback_token"`
	WeComCallbackAESKey  string   `json:"wecom_callback_aes_key"`
	WeComUseAI           bool     `json:"wecom_use_ai"`
	WeComAIThinking      bool     `json:"wecom_ai_thinking"`
	WeComMenu            string   `json:"wecom_menu"`
	WeComBotID           string   `json:"wecom_bot_id"`
	WeComBotSecret       string   `json:"wecom_bot_secret"`
	WeComBotChatIDs      string   `json:"wecom_bot_chat_ids"`
	WeComBotWSURL        string   `json:"wecom_bot_ws_url"`
	TriggerMethod        string   `json:"trigger_method"`
	TriggerHeaders       string   `json:"trigger_headers"`
	TriggerContentType   string   `json:"trigger_content_type"`
	TriggerBody          string   `json:"trigger_body"`
}

type EditableNotify struct {
	Type                   string                  `json:"type"`
	Webhook                string                  `json:"webhook"`
	Content                []string                `json:"content"`
	Events                 []string                `json:"events"`
	OnSuccess              bool                    `json:"on_success"`
	OnError                bool                    `json:"on_error"`
	IdleEnabled            bool                    `json:"idle_enabled"`
	IdleDays               int                     `json:"idle_days"`
	Template               string                  `json:"template"`
	EmojiEnabled           bool                    `json:"emoji_enabled"`
	DownloadTimeoutMinutes int                     `json:"download_timeout_minutes"`
	SkipNoChange           bool                    `json:"skip_no_change"`
	HourlyEnabled          bool                    `json:"hourly_enabled"`
	HourlyHours            []int                   `json:"hourly_hours"`
	Trigger                EditableTriggerWebhook  `json:"trigger"`
	Channels               []EditableNotifyChannel `json:"channels"`
}

// EditableLab holds experimental settings.
type EditableLab struct {
	MultiSubgroup        bool     `json:"multi_subgroup"`
	MultiRssCoexist      bool     `json:"multi_rss_coexist"`
	WashEnabled          bool     `json:"wash_enabled"`
	WashMode             string   `json:"wash_mode"`
	WashScheduleEnabled  bool     `json:"wash_schedule_enabled"`
	WashIntervalMinutes  int      `json:"wash_interval_minutes"`
	WashFolders          []string `json:"wash_folders"`
	PreferredSubgroups   []string `json:"preferred_subgroups"`
	InactiveSubgroups    []string `json:"inactive_subgroups"`
	AutoBackupSubgroup   bool     `json:"auto_backup_subgroup"`
	AutoBackupFailures   int      `json:"auto_backup_failures"`
	AutoBackupSkipOffset bool     `json:"auto_backup_skip_offset"`
	AutoBackupIdle       bool     `json:"auto_backup_idle"`
	AutoOffset           bool     `json:"auto_offset"`
	AutoOffsetSamples    int      `json:"auto_offset_samples"`
	AutoApplyRules       bool     `json:"auto_apply_rules"`
	HideHints            bool     `json:"hide_hints"`
}

// EditableSubgroup is one extra RSS source for a subscription.
type EditableSubgroup struct {
	Name         string `json:"name"`
	URL          string `json:"url"`
	Season       int    `json:"season"`
	Offset       int    `json:"offset"`
	Filter       string `json:"filter"`
	Exclude      string `json:"exclude"`
	StartEpisode int    `json:"start_episode"`
	Enabled      bool   `json:"enabled"`
}

// EditableAI is the AI assistant configuration.
type EditableTelegram struct {
	Enabled        bool     `json:"enabled"`
	Token          string   `json:"token"`
	API            string   `json:"api"`
	AllowedChatIDs []string `json:"allowed_chat_ids"`
	UseAI          bool     `json:"use_ai"`
}

type EditableEmby struct {
	Enabled             bool   `json:"enabled"`
	APIKey              string `json:"api_key"`
	AIEnabled           bool   `json:"ai_enabled"`
	ServerURL           string `json:"server_url"`
	MergeWindowSeconds  int    `json:"merge_window_seconds"`
	DedupeWindowSeconds int    `json:"dedupe_window_seconds"`
}

type EditableAI struct {
	Enabled    bool   `json:"enabled"`
	Provider   string `json:"provider"`
	BaseURL    string `json:"base_url"`
	APIKey     string `json:"api_key"`
	Model      string `json:"model"`
	Permission string `json:"permission"`
}

// EditableDownloader is one downloader configuration.
type EditableDownloader struct {
	Enabled                  bool   `json:"enabled"`
	OfflineCid               string `json:"offline_cid"`
	SavePath                 string `json:"save_path"`
	OfflineParentID          string `json:"offline_parent_id"`
	FallbackThreshold        int    `json:"fallback_threshold"`
	DailyLimit               int    `json:"daily_limit"`
	HighSpeedMB              int    `json:"high_speed_mb"`
	URL                      string `json:"url"`
	Username                 string `json:"username"`
	Password                 string `json:"password"`
	APIKey                   string `json:"api_key"`
	Category                 string `json:"category"`
	Tags                     string `json:"tags"`
	ContentLayout            string `json:"content_layout"`
	DownloadLimitKB          int    `json:"download_limit_kb"`
	UploadLimitKB            int    `json:"upload_limit_kb"`
	RatioLimit               int    `json:"ratio_limit"`
	SeedingTimeLimit         int    `json:"seeding_time_limit"`
	InactiveSeedingTimeLimit int    `json:"inactive_seeding_time_limit"`
	UseDownloadPath          bool   `json:"use_download_path"`
}

type EditableDownloaders struct {
	Primary115  EditableDownloader `json:"primary_115"`
	QBittorrent EditableDownloader `json:"qbittorrent"`
}

// EditableRSS is one [[rss]] entry.
type EditableRSS struct {
	Site               string             `json:"site"`
	Name               string             `json:"name"`
	SubgroupName       string             `json:"subgroup_name"`
	BgmURL             string             `json:"bgm_url"`
	URL                string             `json:"url"`
	Source             string             `json:"source"`
	Enabled            bool               `json:"enabled"`
	Cid                string             `json:"cid"`
	SavePath           string             `json:"savepath"`
	Filter             string             `json:"filter"`
	Exclude            string             `json:"exclude"`
	Expiration         uint               `json:"expiration"`
	RenameSeason       int                `json:"rename_season"`
	RenameOffset       int                `json:"rename_offset"`
	AutoOffset         bool               `json:"auto_offset"`
	AutoBackup         bool               `json:"auto_backup"`
	AutoBackupIdle     bool               `json:"auto_backup_idle"`
	AutoBackupFailures bool               `json:"auto_backup_failures"`
	UpdateWeekday      int                `json:"update_weekday"`
	TotalEpisodes      int                `json:"total_episodes"`
	Completed          bool               `json:"completed"`
	AutoDisable        bool               `json:"auto_disable"`
	FinalCid           string             `json:"final_cid"`
	FinalMode          int                `json:"final_mode"`
	FinalCustomMode    int                `json:"final_custom_mode"`
	Subgroups          []EditableSubgroup `json:"subgroups"`
	TmdbID             string             `json:"tmdb_id"`
	TmdbType           string             `json:"tmdb_type"`
}

// EditableSite is one [sites."host"] entry.
type EditableSite struct {
	HTTPSAgent bool              `json:"https_agent"`
	Headers    map[string]string `json:"headers"`
}

// EditableConfig is the full configuration shape used by the UI forms.
type EditableConfig struct {
	Auth         EditableAuth            `json:"auth"`
	Server       EditableServer          `json:"server"`
	Database     EditableDatabase        `json:"database"`
	P115         EditableP115            `json:"p115"`
	Proxy        EditableProxy           `json:"proxy"`
	Subscription EditableSubscription    `json:"subscription"`
	Offline      EditableOffline         `json:"offline"`
	Rename       EditableRename          `json:"rename"`
	TMDB         EditableTMDB            `json:"tmdb"`
	BGM          EditableBGM             `json:"bgm"`
	Auto         EditableAuto            `json:"auto"`
	Notify       EditableNotify          `json:"notify"`
	AI           EditableAI              `json:"ai"`
	Emby         EditableEmby            `json:"emby"`
	Telegram     EditableTelegram        `json:"telegram"`
	Lab          EditableLab             `json:"lab"`
	Downloader   EditableDownloaders     `json:"downloader"`
	RSS          []EditableRSS           `json:"rss"`
	Sites        map[string]EditableSite `json:"sites"`
}

// ConfigMeta describes where the configuration lives.
type ConfigMeta struct {
	Path           string `json:"path"`
	ConfigExists   bool   `json:"config_exists"`
	CookiesPath    string `json:"cookies_path"`
	DatabasePath   string `json:"database_path"`
	LegacyImported bool   `json:"legacy_imported"`
	TokenRequired  bool   `json:"token_required"`
}

// ConfigResponse is returned by GET/PUT /api/config.
type ConfigResponse struct {
	Config EditableConfig `json:"config"`
	Meta   ConfigMeta     `json:"meta"`
}

func (s *Server) loadEditable() (*ConfigResponse, error) {
	cfg := s.configSnapshot()
	if cfg == nil {
		return nil, fmt.Errorf("配置尚未加载")
	}
	path, source, exists := s.metaSnapshot()
	if source == nil {
		source = &config.ConfigSource{}
	}
	dir := filepath.Dir(path)

	var tcfg *config.TOMLConfig
	if source.TOMLPath != "" {
		parsed, err := config.LoadTOML(source.TOMLPath)
		if err != nil {
			return nil, err
		}
		tcfg = parsed
	}

	ec := &EditableConfig{
		Auth: EditableAuth{Cookies: cfg.Auth.Cookies},
		Server: EditableServer{
			Host:             cfg.Server.Host,
			Port:             cfg.Server.Port,
			AccessToken:      cfg.Server.AccessToken,
			AuthEnabled:      cfg.Server.AuthEnabled,
			AuthUsername:     cfg.Server.AuthUsername,
			LoginMaxAttempts: cfg.Server.LoginMaxAttempts, LoginWhitelist: append([]string(nil), cfg.Server.LoginWhitelist...),
			passwordHash: cfg.Server.AuthPasswordHash,
			passwordSalt: cfg.Server.AuthPasswordSalt,
		},
		Database: EditableDatabase{Path: "db.sqlite"},
		P115: EditableP115{
			DisableCache:  cfg.P115.DisableCache,
			ChunkDelay:    cfg.P115.ChunkDelay,
			ChunkSize:     cfg.P115.ChunkSize,
			CooldownMinMs: cfg.P115.CooldownMinMs,
			CooldownMaxMs: cfg.P115.CooldownMaxMs,
		},
		Proxy: EditableProxy{Enabled: cfg.Proxy.Enabled, Type: cfg.Proxy.Type, HTTP: cfg.Proxy.HTTP, Username: cfg.Proxy.Username, Password: cfg.Proxy.Password},
		Subscription: EditableSubscription{
			MikanHost:         cfg.Subscription.MikanHost,
			RSSTimeoutSeconds: cfg.Subscription.RSSTimeoutSeconds,
		},
		Offline: EditableOffline{
			DefaultCid:           cfg.Offline.DefaultCid,
			BotSaveCid:           cfg.Offline.BotSaveCid,
			DefaultSavePath:      cfg.Offline.DefaultSavePath,
			GlobalExclude:        append([]string{}, cfg.Offline.GlobalExclude...),
			SkipX5:               cfg.Offline.SkipX5,
			Retry:                cfg.Offline.Retry,
			AutoClearCompleted:   cfg.Offline.AutoClearCompleted,
			AutoDisableCompleted: cfg.Offline.AutoDisableCompleted,
			OnePerEpisode:        cfg.Offline.OnePerEpisode,
			PreferHigherVersion:  cfg.Offline.PreferHigherVersion,
			KeepOnlyVideo:        cfg.Offline.KeepOnlyVideo,
			AutoLanguage:         append([]string(nil), cfg.Offline.AutoLanguage...),
			AutoSubtitle:         append([]string(nil), cfg.Offline.AutoSubtitle...),
			AutoContainer:        append([]string(nil), cfg.Offline.AutoContainer...),
			AutoResolution:       append([]string(nil), cfg.Offline.AutoResolution...),
			AutoCustom:           append([]string(nil), cfg.Offline.AutoCustom...),
			AutoRules:            cfg.Offline.AutoRules,
			DualFolder:           cfg.Offline.DualFolder,
			FinalCid:             cfg.Offline.FinalCid,
			FinalMode:            cfg.Offline.FinalMode,
			FinalCid2:            cfg.Offline.FinalCid2,
			FinalPathTemplate:    cfg.Offline.FinalPathTemplate,
			HistoryRetentionDays: cfg.Offline.HistoryRetentionDays,
		},
		Rename: EditableRename{
			Enabled:  cfg.Rename.Enabled,
			Template: cfg.Rename.Template,
			Season:   cfg.Rename.Season,
			Offset:   cfg.Rename.Offset,
		},
		TMDB: EditableTMDB{
			API:    cfg.TMDB.API,
			APIKey: cfg.TMDB.APIKey,
			Image:  cfg.TMDB.Image,
		},
		BGM: EditableBGM{API: cfg.BGM.API},
		Auto: EditableAuto{
			Enabled:         cfg.Auto.Enabled,
			IntervalMinutes: cfg.Auto.IntervalMinutes,
			RunOnStart:      cfg.Auto.RunOnStart,
		},
		Notify: EditableNotify{
			Type:    cfg.Notify.Type,
			Webhook: cfg.Notify.Webhook,
			Content: append([]string{}, cfg.Notify.Content...),
			Events: func() []string {
				if len(cfg.Notify.Events) == 0 {
					return config.DefaultNotifyEvents()
				}
				return append([]string{}, cfg.Notify.Events...)
			}(),
			OnSuccess:              cfg.Notify.OnSuccess,
			OnError:                cfg.Notify.OnError,
			IdleEnabled:            cfg.Notify.IdleEnabled,
			IdleDays:               cfg.Notify.IdleDays,
			Template:               cfg.Notify.Template,
			EmojiEnabled:           cfg.Notify.EmojiEnabled,
			DownloadTimeoutMinutes: cfg.Notify.DownloadTimeoutMinutes,
			SkipNoChange:           cfg.Notify.SkipNoChange,
			HourlyEnabled:          cfg.Notify.HourlyEnabled,
			HourlyHours:            append([]int(nil), cfg.Notify.HourlyHours...),
			Channels:               editableNotifyChannels(cfg.Notify.EffectiveChannels()),
			Trigger: EditableTriggerWebhook{
				Enabled: cfg.Notify.Trigger.Enabled, URL: cfg.Notify.Trigger.URL, Method: cfg.Notify.Trigger.Method,
				Headers: cfg.Notify.Trigger.Headers, ContentType: cfg.Notify.Trigger.ContentType, Body: cfg.Notify.Trigger.Body,
				Events: append([]string(nil), cfg.Notify.Trigger.Events...), TimeoutSeconds: cfg.Notify.Trigger.TimeoutSeconds,
			},
		},
		Lab: EditableLab{
			MultiSubgroup:        cfg.Lab.MultiSubgroup,
			MultiRssCoexist:      cfg.Lab.MultiRssCoexist,
			WashEnabled:          cfg.Lab.WashEnabled,
			WashMode:             cfg.Lab.WashMode,
			WashScheduleEnabled:  cfg.Lab.WashScheduleEnabled,
			WashIntervalMinutes:  cfg.Lab.WashIntervalMinutes,
			WashFolders:          append([]string(nil), cfg.Lab.WashFolders...),
			PreferredSubgroups:   append([]string(nil), cfg.Lab.PreferredSubgroups...),
			InactiveSubgroups:    append([]string(nil), cfg.Lab.InactiveSubgroups...),
			AutoBackupSubgroup:   cfg.Lab.AutoBackupSubgroup,
			AutoBackupFailures:   cfg.Lab.AutoBackupFailures,
			AutoBackupSkipOffset: cfg.Lab.AutoBackupSkipOffset,
			AutoBackupIdle:       cfg.Lab.AutoBackupIdle,
			AutoOffset:           cfg.Lab.AutoOffset,
			AutoOffsetSamples:    cfg.Lab.AutoOffsetSamples,
			AutoApplyRules:       cfg.Lab.AutoApplyRules,
			HideHints:            cfg.Lab.HideHints,
		},
		Emby: EditableEmby{
			Enabled: cfg.Emby.Enabled, APIKey: cfg.Emby.APIKey, AIEnabled: cfg.Emby.AIEnabled, ServerURL: cfg.Emby.ServerURL,
			MergeWindowSeconds: cfg.Emby.MergeWindowSeconds, DedupeWindowSeconds: cfg.Emby.DedupeWindowSeconds,
		},
		AI: EditableAI{
			Enabled: cfg.AI.Enabled, Provider: cfg.AI.Provider, BaseURL: cfg.AI.BaseURL,
			APIKey: cfg.AI.APIKey, Model: cfg.AI.Model, Permission: cfg.AI.Permission,
		},
		Telegram: EditableTelegram{
			Enabled: cfg.Telegram.Enabled, Token: cfg.Telegram.Token, API: cfg.Telegram.API,
			AllowedChatIDs: append([]string{}, cfg.Telegram.AllowedChatIDs...), UseAI: cfg.Telegram.UseAI,
		},
		Downloader: EditableDownloaders{
			Primary115: EditableDownloader{
				Enabled: true, OfflineCid: cfg.Downloaders.Primary115.OfflineCid,
				SavePath: cfg.Downloaders.Primary115.SavePath,
			},

			QBittorrent: EditableDownloader{
				Enabled:                  cfg.Downloaders.QBittorrent.Enabled,
				URL:                      cfg.Downloaders.QBittorrent.URL,
				Username:                 cfg.Downloaders.QBittorrent.Username,
				Password:                 cfg.Downloaders.QBittorrent.Password,
				APIKey:                   cfg.Downloaders.QBittorrent.APIKey,
				Tags:                     cfg.Downloaders.QBittorrent.Tags,
				ContentLayout:            cfg.Downloaders.QBittorrent.ContentLayout,
				DownloadLimitKB:          cfg.Downloaders.QBittorrent.DownloadLimitKB,
				UploadLimitKB:            cfg.Downloaders.QBittorrent.UploadLimitKB,
				RatioLimit:               cfg.Downloaders.QBittorrent.RatioLimit,
				SeedingTimeLimit:         cfg.Downloaders.QBittorrent.SeedingTimeLimit,
				InactiveSeedingTimeLimit: cfg.Downloaders.QBittorrent.InactiveSeedingTimeLimit,
				UseDownloadPath:          cfg.Downloaders.QBittorrent.UseDownloadPath,
				SavePath:                 cfg.Downloaders.QBittorrent.SavePath,
				Category:                 cfg.Downloaders.QBittorrent.Category,
				FallbackThreshold:        cfg.Downloaders.QBittorrent.FallbackThreshold,
			},
		},
		RSS:   make([]EditableRSS, 0),
		Sites: make(map[string]EditableSite),
	}

	// cookies_file: keep the configured value when possible.
	cookiesFile := ".cookies"
	if tcfg != nil && tcfg.Auth.CookiesFile != "" {
		cookiesFile = tcfg.Auth.CookiesFile
	} else if source.CookiesPath != "" {
		cookiesFile = relPathOrAbs(source.CookiesPath, dir)
	}
	ec.Auth.CookiesFile = cookiesFile

	// database.path: prefer the literal configured value.
	if tcfg != nil && tcfg.Database.Path != "" {
		ec.Database.Path = tcfg.Database.Path
	} else if cfg.Database.Path != "" {
		ec.Database.Path = relPathOrAbs(cfg.Database.Path, dir)
	}

	// Prefer the literal config.toml order so adding/editing a feed does not
	// reorder the UI. Legacy-only configurations fall back to site sorting.
	if tcfg != nil && len(tcfg.RSS) > 0 {
		for _, rss := range tcfg.RSS {
			enabled := true
			if rss.Enabled != nil {
				enabled = *rss.Enabled
			}
			ec.RSS = append(ec.RSS, EditableRSS{
				Site:         rss.Site,
				Name:         rss.Name,
				SubgroupName: rss.SubgroupName,
				BgmURL:       rss.BgmURL,
				URL:          rss.URL,
				Source:       config.NormalizeSource(rss.Source, rss.URL),
				Enabled:      enabled,
				Cid:          rss.Cid,
				SavePath:     rss.SavePath,
				Filter:       rss.Filter,
				Exclude:      rss.Exclude,
				Expiration:   rss.Expiration,
				RenameSeason: rss.RenameSeason,
				RenameOffset: rss.RenameOffset,
				AutoOffset:   rss.AutoOffset,
				AutoBackup:   rss.AutoBackup == nil || *rss.AutoBackup,
				AutoBackupIdle: func() bool {
					if rss.AutoBackupIdle != nil {
						return *rss.AutoBackupIdle
					}
					return cfg.Lab.AutoBackupIdle
				}(),
				AutoBackupFailures: func() bool {
					if rss.AutoBackupFailures != nil {
						return *rss.AutoBackupFailures
					}
					return cfg.Lab.AutoBackupSubgroup
				}(),
				UpdateWeekday:   rss.UpdateWeekday,
				TotalEpisodes:   rss.TotalEpisodes,
				Completed:       rss.Completed,
				AutoDisable:     rss.AutoDisable,
				FinalCid:        rss.FinalCid,
				FinalMode:       rss.FinalMode,
				FinalCustomMode: rss.FinalCustomMode,
				Subgroups:       editableSubgroupsFromTOML(rss.Subgroups),
				TmdbID:          rss.TmdbID,
				TmdbType:        rss.TmdbType,
			})
		}
	} else {
		sites := make([]string, 0, len(cfg.RSS))
		for site := range cfg.RSS {
			sites = append(sites, site)
		}
		sort.Strings(sites)
		for _, site := range sites {
			for _, rss := range cfg.RSS[site] {
				enabled := true
				if rss.Enabled != nil {
					enabled = *rss.Enabled
				}
				ec.RSS = append(ec.RSS, EditableRSS{
					Site:         site,
					Name:         rss.Name,
					SubgroupName: rss.SubgroupName,
					BgmURL:       rss.BgmURL,
					URL:          rss.Url,
					Source:       config.NormalizeSource(rss.Source, rss.Url),
					Enabled:      enabled,
					Cid:          rss.Cid,
					SavePath:     rss.SavePath,
					Filter:       rss.Filter,
					Exclude:      rss.Exclude,
					Expiration:   rss.Expiration,
					RenameSeason: rss.RenameSeason,
					RenameOffset: rss.RenameOffset,
					AutoOffset:   rss.AutoOffset,
					AutoBackup:   rss.AutoBackup == nil || *rss.AutoBackup,
					AutoBackupIdle: func() bool {
						if rss.AutoBackupIdle != nil {
							return *rss.AutoBackupIdle
						}
						return cfg.Lab.AutoBackupIdle
					}(),
					AutoBackupFailures: func() bool {
						if rss.AutoBackupFailures != nil {
							return *rss.AutoBackupFailures
						}
						return cfg.Lab.AutoBackupSubgroup
					}(),
					UpdateWeekday:   rss.UpdateWeekday,
					TotalEpisodes:   rss.TotalEpisodes,
					Completed:       rss.Completed,
					AutoDisable:     rss.AutoDisable,
					FinalCid:        rss.FinalCid,
					FinalMode:       rss.FinalMode,
					FinalCustomMode: rss.FinalCustomMode,
					Subgroups:       editableSubgroups(rss.Subgroups),
					TmdbID:          rss.TmdbID,
					TmdbType:        rss.TmdbType,
				})
			}
		}
	}

	for host, site := range cfg.Sites {
		headers := make(map[string]string, len(site.Headers))
		for k, v := range site.Headers {
			headers[k] = v
		}
		ec.Sites[host] = EditableSite{HTTPSAgent: site.HttpsAgent != "", Headers: headers}
	}

	legacy := false
	if source.TOMLPath == "" {
		legacy = len(ec.RSS) > 0 || ec.Auth.Cookies != "" || len(ec.Sites) > 0
	} else if tcfg != nil && len(tcfg.RSS) == 0 && len(cfg.RSS) > 0 {
		legacy = true
	}

	cookiesPath := config.ResolveCookiesFile(cookiesFile, path)
	if cookiesFile == "" {
		cookiesPath = filepath.Join(dir, ".cookies")
	}
	dbPath := ec.Database.Path
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(dir, dbPath)
	}

	meta := ConfigMeta{
		Path:           path,
		ConfigExists:   exists,
		CookiesPath:    cookiesPath,
		DatabasePath:   dbPath,
		LegacyImported: legacy,
		TokenRequired:  cfg.Server.AccessToken != "",
	}
	return &ConfigResponse{Config: *ec, Meta: meta}, nil
}

func (s *Server) saveEditable(ec *EditableConfig) (*ConfigResponse, error) {
	oldEnabled, oldUser, oldHash, oldSalt := s.authConfig()
	if ec == nil {
		return nil, fmt.Errorf("缺少配置内容")
	}
	if ec.Server.AuthEnabled && strings.TrimSpace(ec.Server.AuthPassword) == "" {
		s.mu.RLock()
		if s.cfg != nil {
			ec.Server.passwordHash = s.cfg.Server.AuthPasswordHash
			ec.Server.passwordSalt = s.cfg.Server.AuthPasswordSalt
		}
		s.mu.RUnlock()
	}
	path, _, _ := s.metaSnapshot()

	tc, cookiesAbs, err := buildTOMLConfig(ec, path)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(cookiesAbsDir(cookiesAbs), 0o755); err != nil {
		return nil, fmt.Errorf("创建 Cookies 目录失败: %w", err)
	}
	if err := config.WriteCookiesFile(cookiesAbs, ec.Auth.Cookies); err != nil {
		return nil, fmt.Errorf("写入 Cookies 文件失败: %w", err)
	}

	if err := config.SaveTOML(path, tc); err != nil {
		return nil, err
	}
	if err := s.reloadFromDisk(); err != nil {
		return nil, fmt.Errorf("配置已保存，但重新加载失败: %w", err)
	}
	newEnabled, newUser, newHash, newSalt := s.authConfig()
	if oldEnabled != newEnabled || oldUser != newUser || oldHash != newHash || oldSalt != newSalt {
		s.clearAllAuthSessions()
	}

	resp, err := s.loadEditable()
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func normalizeWindow(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	if value > 3600 {
		return 3600
	}
	return value
}

// buildTOMLConfig validates and converts the editable form into TOML config.
func buildTOMLConfig(ec *EditableConfig, configPath string) (*config.TOMLConfig, string, error) {
	dir := filepath.Dir(configPath)

	host := strings.TrimSpace(ec.Server.Host)
	if host == "" {
		host = "0.0.0.0"
	}
	if strings.Contains(host, "://") || strings.ContainsAny(host, " /\\") {
		return nil, "", fmt.Errorf("监听地址格式不正确: %q", ec.Server.Host)
	}
	port := ec.Server.Port
	if port == 0 {
		port = 8115
	}
	if port < 1 || port > 65535 {
		return nil, "", fmt.Errorf("端口必须在 1-65535 之间")
	}

	if ec.P115.ChunkDelay < 0 || ec.P115.ChunkSize < 1 || ec.P115.CooldownMinMs < 0 || ec.P115.CooldownMaxMs < 0 {
		return nil, "", fmt.Errorf("115 参数不合法：分块大小至少为 1，其余参数不能为负")
	}
	if ec.P115.CooldownMaxMs != 0 && ec.P115.CooldownMaxMs < ec.P115.CooldownMinMs {
		return nil, "", fmt.Errorf("冷却最大值不能小于最小值")
	}
	for _, section := range ec.Notify.Content {
		switch section {
		case "summary", "details", "errors", "time":
		default:
			return nil, "", fmt.Errorf("通知内容选项不合法: %s", section)
		}
	}
	if ec.Notify.Events == nil {
		ec.Notify.Events = config.DefaultNotifyEvents()
	}
	if len(ec.Notify.Events) == 0 {
		return nil, "", fmt.Errorf("请至少选择一个推送事件")
	}
	if ec.Notify.Trigger.Enabled {
		triggerURL, err := url.Parse(strings.TrimSpace(ec.Notify.Trigger.URL))
		if err != nil || triggerURL.Host == "" || (triggerURL.Scheme != "http" && triggerURL.Scheme != "https") {
			return nil, "", fmt.Errorf("触发 Webhook 地址无效")
		}
		switch strings.ToUpper(strings.TrimSpace(ec.Notify.Trigger.Method)) {
		case "", "POST", "GET", "PUT", "PATCH":
		default:
			return nil, "", fmt.Errorf("触发 Webhook 方法不支持: %s", ec.Notify.Trigger.Method)
		}
		if ec.Notify.Trigger.TimeoutSeconds < 1 || ec.Notify.Trigger.TimeoutSeconds > 120 {
			return nil, "", fmt.Errorf("触发 Webhook 超时必须在 1-120 秒之间")
		}
		if len(ec.Notify.Trigger.Events) == 0 {
			return nil, "", fmt.Errorf("请至少选择一个触发 Webhook 事件")
		}
	}
	if ec.Notify.IdleEnabled && (ec.Notify.IdleDays < 1 || ec.Notify.IdleDays > 3650) {
		return nil, "", fmt.Errorf("摸鱼提醒天数必须在 1-3650 之间")
	}
	ec.Notify.HourlyHours = normalizeEditableHours(ec.Notify.HourlyHours)
	if ec.Offline.FinalMode != 2 {
		ec.Offline.FinalMode = 1
	}
	if ec.Offline.FinalMode == 2 && strings.TrimSpace(ec.Offline.FinalCid2) == "" {
		return nil, "", fmt.Errorf("保存文件夹 2 已启用，请选择文件夹")
	}
	if strings.TrimSpace(ec.Offline.FinalPathTemplate) == "" {
		ec.Offline.FinalPathTemplate = "${month}/${titleYearTmdb}/${animeSeason}"
	}
	if ec.Lab.WashIntervalMinutes <= 0 {
		ec.Lab.WashIntervalMinutes = 1440
	}
	if ec.Lab.WashIntervalMinutes < 1 || ec.Lab.WashIntervalMinutes > 100000 {
		return nil, "", fmt.Errorf("定时洗板间隔必须在 1-100000 分钟之间")
	}
	if ec.Notify.DownloadTimeoutMinutes == 0 {
		ec.Notify.DownloadTimeoutMinutes = 180
	}
	if ec.Notify.DownloadTimeoutMinutes < 1 || ec.Notify.DownloadTimeoutMinutes > 10080 {
		return nil, "", fmt.Errorf("下载超时时间必须在 1-10080 分钟之间")
	}
	switch strings.ToLower(strings.TrimSpace(ec.Notify.Type)) {
	case "", "generic", "wecom", "wecom_app", "wecom_ws", "telegram", "trigger":
	default:
		return nil, "", fmt.Errorf("通知方式必须是 generic、wecom、wecom_app、wecom_ws、telegram 或 trigger")
	}
	if ec.Offline.DualFolder && strings.TrimSpace(ec.Offline.FinalCid) == "" {
		return nil, "", fmt.Errorf("启用「离线后转移到保存文件夹」时必须选择默认保存文件夹")
	}
	if ec.Rename.Enabled && strings.TrimSpace(ec.Rename.Template) == "" {
		return nil, "", fmt.Errorf("启用重命名时必须填写重命名模板")
	}
	authUsername := strings.TrimSpace(ec.Server.AuthUsername)
	authHash := strings.TrimSpace(ec.Server.passwordHash)
	authSalt := strings.TrimSpace(ec.Server.passwordSalt)
	if ec.Server.AuthEnabled {
		if authUsername == "" {
			return nil, "", fmt.Errorf("启用 Web UI 登录时必须填写账号")
		}
		if password := strings.TrimSpace(ec.Server.AuthPassword); password != "" {
			if len([]rune(password)) < 8 {
				return nil, "", fmt.Errorf("Web UI 登录密码至少需要 8 位")
			}
			authSalt = newPasswordSalt()
			authHash = hashPassword(password, authSalt)
		}
		if authHash == "" || authSalt == "" {
			return nil, "", fmt.Errorf("启用 Web UI 登录时必须设置密码")
		}
	} else {
		authUsername, authHash, authSalt = "", "", ""
	}
	if ec.Rename.Season < 0 || ec.Rename.Season > 1000 {
		return nil, "", fmt.Errorf("季数必须在 0-1000 之间")
	}
	if ec.Rename.Offset < -1000 || ec.Rename.Offset > 1000 {
		return nil, "", fmt.Errorf("集数偏移必须在 -1000 到 1000 之间")
	}
	for _, raw := range []struct {
		name  string
		value string
	}{{"TmdbApi", ec.TMDB.API}, {"TmdbImage", ec.TMDB.Image}} {
		value := strings.TrimSpace(raw.value)
		if value == "" {
			continue
		}
		u, err := url.Parse(value)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, "", fmt.Errorf("%s 格式不正确", raw.name)
		}
	}

	proxy := strings.TrimSpace(ec.Proxy.HTTP)
	if proxy != "" && !strings.Contains(proxy, "://") {
		proxy = stringOrDefault(ec.Proxy.Type, "http") + "://" + proxy
	}
	if proxy != "" {
		u, err := url.Parse(proxy)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return nil, "", fmt.Errorf("代理地址格式不正确，应形如 http://127.0.0.1:10809")
		}
		if u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5" {
			return nil, "", fmt.Errorf("代理地址仅支持 http / https / socks5")
		}
	}

	dbPath := strings.TrimSpace(ec.Database.Path)
	if dbPath == "" {
		dbPath = "db.sqlite"
	}

	cookiesFile := strings.TrimSpace(ec.Auth.CookiesFile)
	if cookiesFile == "" {
		cookiesFile = ".cookies"
	}
	cookiesAbs := config.ResolveCookiesFile(cookiesFile, configPath)
	if cookiesAbs == "" {
		cookiesAbs = filepath.Join(dir, ".cookies")
	}
	if info, err := os.Stat(cookiesAbs); err == nil && info.IsDir() {
		return nil, "", fmt.Errorf("Cookies 路径是目录: %s", cookiesAbs)
	}
	if samePath(cookiesAbs, configPath) {
		return nil, "", fmt.Errorf("Cookies 文件不能与 config.toml 相同")
	}
	if strings.TrimSpace(dbPath) != "" && samePath(config.ResolveDatabasePath(dbPath, configPath), configPath) {
		return nil, "", fmt.Errorf("数据库路径不能与 config.toml 相同")
	}

	tc := &config.TOMLConfig{
		Auth: config.TOMLAuthConfig{
			CookiesFile: relPathOrAbs(cookiesAbs, dir),
		},
		Server: config.TOMLServerConfig{
			Host:             host,
			Port:             port,
			AccessToken:      strings.TrimSpace(ec.Server.AccessToken),
			AuthEnabled:      ec.Server.AuthEnabled,
			AuthUsername:     authUsername,
			AuthPasswordHash: authHash,
			AuthPasswordSalt: authSalt,
			LoginMaxAttempts: ec.Server.LoginMaxAttempts, LoginWhitelist: normalizeEditableStrings(ec.Server.LoginWhitelist),
		},
		Database: config.TOMLDatabaseConfig{Path: dbPath},
		P115: config.TOMLP115Config{
			DisableCache:  ec.P115.DisableCache,
			ChunkDelay:    ec.P115.ChunkDelay,
			ChunkSize:     ec.P115.ChunkSize,
			CooldownMinMs: ec.P115.CooldownMinMs,
			CooldownMaxMs: ec.P115.CooldownMaxMs,
		},
		Proxy: config.TOMLProxyConfig{Enabled: &ec.Proxy.Enabled, Type: stringOrDefault(ec.Proxy.Type, "http"), HTTP: proxy, Username: strings.TrimSpace(ec.Proxy.Username), Password: ec.Proxy.Password},
		Subscription: config.TOMLSubscriptionConfig{
			MikanHost:         strings.TrimSpace(ec.Subscription.MikanHost),
			RSSTimeoutSeconds: ec.Subscription.RSSTimeoutSeconds,
		},
		Offline: config.TOMLOfflineConfig{
			DefaultCid:           strings.TrimSpace(ec.Offline.DefaultCid),
			BotSaveCid:           strings.TrimSpace(ec.Offline.BotSaveCid),
			DefaultSavePath:      strings.TrimSpace(ec.Offline.DefaultSavePath),
			GlobalExclude:        nonEmptyRules(ec.Offline.GlobalExclude),
			SkipX5:               ec.Offline.SkipX5,
			Retry:                ec.Offline.Retry,
			AutoClearCompleted:   ec.Offline.AutoClearCompleted,
			AutoDisableCompleted: ec.Offline.AutoDisableCompleted,
			OnePerEpisode:        &ec.Offline.OnePerEpisode,
			PreferHigherVersion:  ec.Offline.PreferHigherVersion,
			KeepOnlyVideo:        ec.Offline.KeepOnlyVideo,
			AutoLanguage:         ec.Offline.AutoLanguage,
			AutoSubtitle:         ec.Offline.AutoSubtitle,
			AutoContainer:        ec.Offline.AutoContainer,
			AutoResolution:       ec.Offline.AutoResolution,
			AutoCustom:           ec.Offline.AutoCustom,
			AutoRules:            ec.Offline.AutoRules,
			DualFolder:           ec.Offline.DualFolder,
			FinalCid:             strings.TrimSpace(ec.Offline.FinalCid),
			FinalMode: func() int {
				if ec.Offline.FinalMode == 2 {
					return 2
				}
				return 1
			}(),
			FinalCid2:         strings.TrimSpace(ec.Offline.FinalCid2),
			FinalPathTemplate: strings.TrimSpace(ec.Offline.FinalPathTemplate),
			HistoryRetentionDays: func() int {
				if ec.Offline.HistoryRetentionDays <= 0 {
					return 365
				}
				return ec.Offline.HistoryRetentionDays
			}(),
		},
		Rename: config.TOMLRenameConfig{
			Enabled:  ec.Rename.Enabled,
			Template: strings.TrimSpace(ec.Rename.Template),
			Season:   ec.Rename.Season,
			Offset:   ec.Rename.Offset,
		},
		TMDB: config.TOMLTMDBConfig{
			API:    strings.TrimSpace(ec.TMDB.API),
			APIKey: strings.TrimSpace(ec.TMDB.APIKey),
			Image:  strings.TrimSpace(ec.TMDB.Image),
		},
		BGM: config.TOMLBGMConfig{API: stringOrDefault(ec.BGM.API, "https://api.bgm.tv")},
		Auto: config.TOMLAutoConfig{
			Enabled:         ec.Auto.Enabled,
			IntervalMinutes: ec.Auto.IntervalMinutes,
			RunOnStart:      ec.Auto.RunOnStart,
		},
		Notify: config.TOMLNotifyConfig{
			Type:                   strings.TrimSpace(ec.Notify.Type),
			Webhook:                strings.TrimSpace(ec.Notify.Webhook),
			Content:                notifyContentOrDefault(ec.Notify.Content),
			Events:                 normalizeEditableEvents(ec.Notify.Events),
			OnSuccess:              &ec.Notify.OnSuccess,
			OnError:                &ec.Notify.OnError,
			IdleEnabled:            ec.Notify.IdleEnabled,
			IdleDays:               ec.Notify.IdleDays,
			Template:               ec.Notify.Template,
			EmojiEnabled:           &ec.Notify.EmojiEnabled,
			DownloadTimeoutMinutes: ec.Notify.DownloadTimeoutMinutes,
			SkipNoChange:           ec.Notify.SkipNoChange,
			HourlyEnabled:          ec.Notify.HourlyEnabled,
			HourlyHours:            append([]int(nil), ec.Notify.HourlyHours...),
			Channels:               editableToTOMLChannels(ec.Notify.Channels),
			Trigger: config.TOMLTriggerWebhookConfig{
				Enabled: ec.Notify.Trigger.Enabled, URL: strings.TrimSpace(ec.Notify.Trigger.URL), Method: stringOrDefault(ec.Notify.Trigger.Method, "POST"),
				Headers: ec.Notify.Trigger.Headers, ContentType: stringOrDefault(ec.Notify.Trigger.ContentType, "application/json"),
				Body: ec.Notify.Trigger.Body, Events: normalizeEditableEvents(ec.Notify.Trigger.Events), TimeoutSeconds: timeoutOrDefault(ec.Notify.Trigger.TimeoutSeconds, 10),
			},
		},
		Emby: config.TOMLEmbyConfig{
			Enabled: ec.Emby.Enabled, APIKey: strings.TrimSpace(ec.Emby.APIKey), AIEnabled: ec.Emby.AIEnabled, ServerURL: strings.TrimSpace(ec.Emby.ServerURL),
			MergeWindowSeconds: normalizeWindow(ec.Emby.MergeWindowSeconds, 30), DedupeWindowSeconds: normalizeWindow(ec.Emby.DedupeWindowSeconds, 60),
		},
		AI: config.TOMLAIConfig{
			Enabled: ec.AI.Enabled, Provider: strings.TrimSpace(ec.AI.Provider),
			BaseURL: strings.TrimSpace(ec.AI.BaseURL), APIKey: strings.TrimSpace(ec.AI.APIKey),
			Model: strings.TrimSpace(ec.AI.Model), Permission: strings.TrimSpace(ec.AI.Permission),
		},
		Telegram: config.TOMLTelegramConfig{
			Enabled: ec.Telegram.Enabled, Token: strings.TrimSpace(ec.Telegram.Token), API: strings.TrimSpace(ec.Telegram.API),
			AllowedChatIDs: normalizeEditableStrings(ec.Telegram.AllowedChatIDs), UseAI: &ec.Telegram.UseAI,
		},
		Downloader: config.TOMLDownloadersConfig{
			Primary115: config.TOMLDownloaderConfig{
				Enabled: true, OfflineCid: strings.TrimSpace(ec.Downloader.Primary115.OfflineCid),
				SavePath: strings.TrimSpace(ec.Downloader.Primary115.SavePath),
			},

			QBittorrent: config.TOMLDownloaderConfig{
				Enabled:                  ec.Downloader.QBittorrent.Enabled,
				URL:                      strings.TrimSpace(ec.Downloader.QBittorrent.URL),
				Username:                 strings.TrimSpace(ec.Downloader.QBittorrent.Username),
				Password:                 ec.Downloader.QBittorrent.Password,
				APIKey:                   strings.TrimSpace(ec.Downloader.QBittorrent.APIKey),
				Tags:                     strings.TrimSpace(ec.Downloader.QBittorrent.Tags),
				ContentLayout:            strings.TrimSpace(ec.Downloader.QBittorrent.ContentLayout),
				DownloadLimitKB:          ec.Downloader.QBittorrent.DownloadLimitKB,
				UploadLimitKB:            ec.Downloader.QBittorrent.UploadLimitKB,
				RatioLimit:               ec.Downloader.QBittorrent.RatioLimit,
				SeedingTimeLimit:         ec.Downloader.QBittorrent.SeedingTimeLimit,
				InactiveSeedingTimeLimit: ec.Downloader.QBittorrent.InactiveSeedingTimeLimit,
				UseDownloadPath:          ec.Downloader.QBittorrent.UseDownloadPath,
				SavePath:                 strings.TrimSpace(ec.Downloader.QBittorrent.SavePath),
				Category:                 strings.TrimSpace(ec.Downloader.QBittorrent.Category),
				FallbackThreshold:        ec.Downloader.QBittorrent.FallbackThreshold,
			},
		},
		Lab: config.TOMLLabConfig{
			MultiSubgroup:        ec.Lab.MultiSubgroup,
			MultiRssCoexist:      ec.Lab.MultiRssCoexist,
			WashEnabled:          ec.Lab.WashEnabled,
			WashMode:             ec.Lab.WashMode,
			WashScheduleEnabled:  ec.Lab.WashScheduleEnabled,
			WashIntervalMinutes:  ec.Lab.WashIntervalMinutes,
			WashFolders:          nonEmptyRules(ec.Lab.WashFolders),
			PreferredSubgroups:   nonEmptyRules(ec.Lab.PreferredSubgroups),
			InactiveSubgroups:    nonEmptyRules(ec.Lab.InactiveSubgroups),
			AutoBackupSubgroup:   ec.Lab.AutoBackupSubgroup,
			AutoBackupFailures:   ec.Lab.AutoBackupFailures,
			AutoBackupSkipOffset: ec.Lab.AutoBackupSkipOffset,
			AutoBackupIdle:       ec.Lab.AutoBackupIdle,
			AutoOffset:           ec.Lab.AutoOffset,
			AutoOffsetSamples:    ec.Lab.AutoOffsetSamples,
			AutoApplyRules:       ec.Lab.AutoApplyRules,
			HideHints:            ec.Lab.HideHints,
		},
		RSS:    make([]config.TOMLRSSConfig, 0, len(ec.RSS)),
		Sites:  make(map[string]config.TOMLSiteConfig, len(ec.Sites)),
		Compat: config.TOMLCompatConfig{DisableLegacy: true},
	}

	for i, rss := range ec.RSS {
		name := strings.TrimSpace(rss.Name)
		rawURL := strings.TrimSpace(rss.URL)
		if name == "" {
			return nil, "", fmt.Errorf("第 %d 个订阅缺少名称", i+1)
		}
		if rawURL == "" {
			return nil, "", fmt.Errorf("订阅「%s」缺少 RSS 地址", name)
		}
		u, err := url.Parse(rawURL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, "", fmt.Errorf("订阅「%s」的 RSS 地址无效: %s", name, rawURL)
		}
		if rss.TotalEpisodes < 0 || rss.TotalEpisodes > 10000 {
			return nil, "", fmt.Errorf("订阅 %q 的总集数必须在 0-10000 之间", rss.Name)
		}
		if rss.UpdateWeekday < 0 || rss.UpdateWeekday > 7 {
			return nil, "", fmt.Errorf("订阅 %q 的更新星期必须在 0-7 之间", rss.Name)
		}
		if rss.RenameOffset < -1000 || rss.RenameOffset > 1000 {
			return nil, "", fmt.Errorf("订阅 %q 的集数偏移超出范围 [-1000, 1000]", rss.Name)
		}
		if rss.RenameSeason < 0 || rss.RenameSeason > 1000 {
			return nil, "", fmt.Errorf("订阅「%s」的重命名季数必须在 0-1000 之间", name)
		}
		site := strings.TrimSpace(rss.Site)
		if site == "" {
			site = u.Host
		}
		enabled := rss.Enabled
		tc.RSS = append(tc.RSS, config.TOMLRSSConfig{
			Site:               site,
			Name:               name,
			SubgroupName:       strings.TrimSpace(rss.SubgroupName),
			BgmURL:             strings.TrimSpace(rss.BgmURL),
			URL:                rawURL,
			Source:             config.NormalizeSource(rss.Source, rawURL),
			Enabled:            &enabled,
			Cid:                strings.TrimSpace(rss.Cid),
			SavePath:           strings.TrimSpace(rss.SavePath),
			Filter:             strings.TrimSpace(rss.Filter),
			Exclude:            strings.TrimSpace(rss.Exclude),
			Expiration:         rss.Expiration,
			RenameSeason:       rss.RenameSeason,
			RenameOffset:       rss.RenameOffset,
			AutoOffset:         rss.AutoOffset,
			AutoBackup:         &rss.AutoBackup,
			AutoBackupIdle:     &rss.AutoBackupIdle,
			AutoBackupFailures: &rss.AutoBackupFailures,
			UpdateWeekday:      rss.UpdateWeekday,
			TotalEpisodes:      rss.TotalEpisodes,
			Completed:          rss.Completed,
			AutoDisable:        rss.AutoDisable,
			FinalCid:           strings.TrimSpace(rss.FinalCid),
			FinalMode: func() int {
				if rss.FinalMode == 2 {
					return 2
				}
				return 1
			}(),
			FinalCustomMode: func() int {
				if rss.FinalCustomMode == 2 {
					return 2
				}
				return 1
			}(),
			Subgroups: tomlSubgroups(rss.Subgroups),
			TmdbID:    strings.TrimSpace(rss.TmdbID),
			TmdbType:  strings.TrimSpace(rss.TmdbType),
		})
	}

	for host, site := range ec.Sites {
		host = strings.TrimSpace(host)
		if host == "" {
			return nil, "", fmt.Errorf("站点域名不能为空")
		}
		headers := make(map[string]string, len(site.Headers))
		for k, v := range site.Headers {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			headers[k] = v
		}
		tc.Sites[host] = config.TOMLSiteConfig{HTTPSAgent: site.HTTPSAgent, Headers: headers}
	}

	tc.Telegram.Enabled = false
	for _, ch := range tc.Notify.Channels {
		if !strings.EqualFold(strings.TrimSpace(ch.Type), "telegram") || !ch.TelegramBot || !ch.Enabled {
			continue
		}
		tc.Telegram = config.TOMLTelegramConfig{
			Enabled: true, Token: strings.TrimSpace(ch.TelegramToken),
			API: strings.TrimSpace(ch.TelegramAPI), AllowedChatIDs: append([]string(nil), ch.TelegramChatIDs...),
			UseAI: &ch.TelegramUseAI,
		}
		break
	}
	tc.Notify.Trigger = config.TOMLTriggerWebhookConfig{Enabled: false}
	for _, ch := range tc.Notify.Channels {
		if !strings.EqualFold(strings.TrimSpace(ch.Type), "trigger") {
			continue
		}
		method := strings.ToUpper(strings.TrimSpace(ch.TriggerMethod))
		if method == "" {
			method = "POST"
		}
		contentType := strings.TrimSpace(ch.TriggerContentType)
		if contentType == "" {
			contentType = "application/json"
		}
		body := ch.TriggerBody
		if strings.TrimSpace(body) == "" {
			body = config.DefaultTriggerWebhookConfig().Body
		}
		events := ch.Events
		tc.Notify.Trigger = config.TOMLTriggerWebhookConfig{
			Enabled: ch.Enabled, URL: strings.TrimSpace(ch.Webhook), Method: method,
			Headers: ch.TriggerHeaders, ContentType: contentType, Body: body,
			Events: events, TimeoutSeconds: 10,
		}
		break
	}
	return tc, cookiesAbs, nil
}

func notifyContentOrDefault(content []string) []string {
	if len(content) == 0 {
		return config.DefaultNotifyContent()
	}
	return content
}

func cookiesAbsDir(path string) string {
	dir := filepath.Dir(path)
	if dir == "" {
		return "."
	}
	return dir
}

func relPathOrAbs(path, dir string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(base, abs)
	if err != nil {
		return path
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return abs
	}
	return rel
}

func (s *Server) rawConfig() (string, error) {
	path, _, _ := s.metaSnapshot()
	if data, err := os.ReadFile(path); err == nil {
		return string(data), nil
	}
	resp, err := s.loadEditable()
	if err != nil {
		return "", err
	}
	tc, _, err := buildTOMLConfig(&resp.Config, path)
	if err != nil {
		return "", err
	}
	// A brand-new config gets self-contained inline cookies so that saving the
	// raw text works even without the separate .cookies file.
	if resp.Config.Auth.Cookies != "" {
		tc.Auth.Cookies = resp.Config.Auth.Cookies
		tc.Auth.CookiesFile = ""
	}
	data, err := config.MarshalTOML(tc)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *Server) saveRawConfig(content string) error {
	oldEnabled, oldUser, oldHash, oldSalt := s.authConfig()
	path, _, _ := s.metaSnapshot()
	previous, previousErr := os.ReadFile(path)
	if err := config.SaveTOMLBytes(path, []byte(content)); err != nil {
		return err
	}
	if err := s.reloadFromDisk(); err != nil {
		// Roll back so a bad cookies_file / path cannot leave the service with
		// a config that no longer loads.
		if previousErr == nil {
			_ = os.WriteFile(path, previous, 0o600)
		} else {
			_ = os.Remove(path)
		}
		_ = s.reloadFromDisk()
		return fmt.Errorf("配置已回滚：%w", err)
	}
	newEnabled, newUser, newHash, newSalt := s.authConfig()
	if oldEnabled != newEnabled || oldUser != newUser || oldHash != newHash || oldSalt != newSalt {
		s.clearAllAuthSessions()
	}
	return nil
}

func nonEmptyRules(rules []string) []string {
	out := make([]string, 0, len(rules))
	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		if rule != "" {
			out = append(out, rule)
		}
	}
	return out
}

func samePath(left, right string) bool {
	leftAbs, err := filepath.Abs(left)
	if err != nil {
		return false
	}
	rightAbs, err := filepath.Abs(right)
	if err != nil {
		return false
	}
	return leftAbs == rightAbs
}

func normalizeEditableHours(values []int) []int {
	seen := make(map[int]bool, len(values))
	result := make([]int, 0, len(values))
	for _, value := range values {
		if value < 0 || value > 23 || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func normalizeEditableEvents(values []string) []string {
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

func editableSubgroups(values []config.RssSubgroup) []EditableSubgroup {
	result := make([]EditableSubgroup, 0, len(values))
	for _, value := range values {
		result = append(result, EditableSubgroup{Name: value.Name, URL: value.URL, Season: value.Season, Offset: value.Offset, Filter: value.Filter, Exclude: value.Exclude, StartEpisode: value.StartEpisode, Enabled: value.IsEnabled()})
	}
	return result
}

func tomlSubgroups(values []EditableSubgroup) []config.TOMLRSSSubgroup {
	result := make([]config.TOMLRSSSubgroup, 0, len(values))
	for _, value := range values {
		enabled := value.Enabled
		result = append(result, config.TOMLRSSSubgroup{Name: strings.TrimSpace(value.Name), URL: strings.TrimSpace(value.URL), Season: value.Season, Offset: value.Offset, Filter: strings.TrimSpace(value.Filter), Exclude: strings.TrimSpace(value.Exclude), StartEpisode: value.StartEpisode, Enabled: &enabled})
	}
	return result
}

func editableSubgroupsFromTOML(values []config.TOMLRSSSubgroup) []EditableSubgroup {
	result := make([]EditableSubgroup, 0, len(values))
	for _, value := range values {
		enabled := true
		if value.Enabled != nil {
			enabled = *value.Enabled
		}
		result = append(result, EditableSubgroup{Name: value.Name, URL: value.URL, Season: value.Season, Offset: value.Offset, Filter: value.Filter, Exclude: value.Exclude, StartEpisode: value.StartEpisode, Enabled: enabled})
	}
	return result
}

func stringOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func timeoutOrDefault(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func normalizeEditableStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func editableNotifyChannels(channels []config.NotifyChannel) []EditableNotifyChannel {
	out := make([]EditableNotifyChannel, 0, len(channels))
	for _, ch := range channels {
		out = append(out, EditableNotifyChannel{
			ID: ch.ID, Name: ch.Name, Enabled: ch.Enabled, Type: ch.Type, Webhook: ch.Webhook,
			Content: append([]string(nil), ch.Content...), Events: append([]string(nil), ch.Events...),
			IdleEnabled: ch.IdleEnabled, IdleDays: ch.IdleDays, Template: ch.Template,
			TemplateWebhook: ch.TemplateWebhook, TemplateWeCom: ch.TemplateWeCom,
			TemplateTelegram: ch.TemplateTelegram, TemplateWeComApp: ch.TemplateWeComApp,
			EmojiEnabled: ch.EmojiEnabled, SkipNoChange: ch.SkipNoChange, PosterEnabled: ch.PosterEnabled, AutoSaveEnabled: ch.AutoSaveEnabled,
			HourlyEnabled: ch.HourlyEnabled, HourlyHours: append([]int(nil), ch.HourlyHours...),
			TelegramAPI: ch.TelegramAPI, TelegramToken: ch.TelegramToken,
			TelegramChatIDs: strings.Join(ch.TelegramChatIDs, ", "), TelegramUseAI: ch.TelegramUseAI,
			TelegramBot: ch.TelegramBot, WeComMode: ch.WeComMode, WeComAppBaseURL: ch.WeComAppBaseURL, WeComAppCorpID: ch.WeComAppCorpID,
			WeComAppAgentID: ch.WeComAppAgentID, WeComAppSecret: ch.WeComAppSecret, WeComAppToUser: ch.WeComAppToUser, WeComCallbackEnabled: ch.WeComCallbackEnabled, WeComCallbackToken: ch.WeComCallbackToken, WeComCallbackAESKey: ch.WeComCallbackAESKey, WeComUseAI: ch.WeComUseAI, WeComAIThinking: ch.WeComAIThinking, WeComMenu: ch.WeComMenu, WeComBotID: ch.WeComBotID, WeComBotSecret: ch.WeComBotSecret, WeComBotChatIDs: strings.Join(ch.WeComBotChatIDs, ", "), WeComBotWSURL: ch.WeComBotWSURL, TriggerMethod: ch.TriggerMethod, TriggerHeaders: ch.TriggerHeaders, TriggerContentType: ch.TriggerContentType, TriggerBody: ch.TriggerBody,
		})
	}
	return out
}

func splitChatIDs(value string) []string {
	out := make([]string, 0)
	for _, id := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '，' || r == ' ' || r == '\n' || r == '\r' || r == '\t' }) {
		if value := strings.TrimSpace(id); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func editableToTOMLChannels(channels []EditableNotifyChannel) []config.TOMLNotifyChannel {
	out := make([]config.TOMLNotifyChannel, 0, len(channels))
	for _, ch := range channels {
		chatIDs := make([]string, 0)
		for _, id := range strings.FieldsFunc(ch.TelegramChatIDs, func(r rune) bool { return r == ',' || r == '，' || r == ' ' || r == '\n' || r == '\r' || r == '\t' }) {
			if value := strings.TrimSpace(id); value != "" {
				chatIDs = append(chatIDs, value)
			}
		}
		out = append(out, config.TOMLNotifyChannel{
			ID: ch.ID, Name: ch.Name, Enabled: ch.Enabled, Type: ch.Type, Webhook: ch.Webhook,
			Content: nonEmptyRules(ch.Content), Events: normalizeEditableEvents(ch.Events),
			IdleEnabled: ch.IdleEnabled, IdleDays: ch.IdleDays, Template: ch.Template,
			TemplateWebhook: ch.TemplateWebhook, TemplateWeCom: ch.TemplateWeCom,
			TemplateTelegram: ch.TemplateTelegram, TemplateWeComApp: ch.TemplateWeComApp,
			EmojiEnabled: ch.EmojiEnabled, SkipNoChange: ch.SkipNoChange, PosterEnabled: ch.PosterEnabled, AutoSaveEnabled: ch.AutoSaveEnabled,
			HourlyEnabled: ch.HourlyEnabled, HourlyHours: normalizeEditableHours(ch.HourlyHours),
			TelegramAPI: strings.TrimSpace(ch.TelegramAPI), TelegramToken: strings.TrimSpace(ch.TelegramToken),
			TelegramChatIDs: chatIDs, TelegramUseAI: ch.TelegramUseAI, TelegramBot: ch.TelegramBot, WeComMode: ch.WeComMode,
			WeComAppBaseURL: ch.WeComAppBaseURL, WeComAppCorpID: ch.WeComAppCorpID,
			WeComAppAgentID: ch.WeComAppAgentID, WeComAppSecret: ch.WeComAppSecret, WeComAppToUser: ch.WeComAppToUser,
			WeComCallbackEnabled: ch.WeComCallbackEnabled, WeComCallbackToken: ch.WeComCallbackToken, WeComCallbackAESKey: ch.WeComCallbackAESKey,
			WeComUseAI: ch.WeComUseAI, WeComAIThinking: ch.WeComAIThinking, WeComMenu: ch.WeComMenu, WeComBotID: ch.WeComBotID, WeComBotSecret: ch.WeComBotSecret, WeComBotChatIDs: splitChatIDs(ch.WeComBotChatIDs), WeComBotWSURL: ch.WeComBotWSURL,
			TriggerMethod: ch.TriggerMethod, TriggerHeaders: ch.TriggerHeaders, TriggerContentType: ch.TriggerContentType, TriggerBody: ch.TriggerBody,
		})
	}
	return out
}
