package webui

import (
	"sort"
	"strings"
)

type aiSettingEntry struct {
	Name        string
	Page        string
	Section     string
	Card        string
	Description string
	Keywords    []string
}

func aiSettingCatalog() []aiSettingEntry {
	return []aiSettingEntry{
		{Name: "115 账号登录", Page: "账号与连接", Section: "connection", Card: "115 账号", Description: "登录、扫码或退出 115 账号", Keywords: []string{"115", "登录", "扫码", "退出", "cookie"}},
		{Name: "Web UI 监听地址", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置", Description: "设置 Web UI 监听地址，0.0.0.0 表示所有网卡", Keywords: []string{"监听", "地址", "host", "网卡", "web ui"}},
		{Name: "Web UI 端口", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置", Description: "设置 Web UI 端口", Keywords: []string{"端口", "port"}},
		{Name: "Web UI 访问令牌", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置", Description: "可选 X-Access-Token 访问保护", Keywords: []string{"访问令牌", "token", "api token"}},
		{Name: "Web UI 登录保护", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置", Description: "开启后打开 Web UI 需要账号密码", Keywords: []string{"登录保护", "认证", "密码", "auth"}},
		{Name: "Web UI 登录账号", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置", Description: "Web UI 登录用户名", Keywords: []string{"登录账号", "用户名", "admin"}},
		{Name: "Web UI 登录密码", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置", Description: "Web UI 登录密码", Keywords: []string{"登录密码", "密码", "admin"}},
		{Name: "允许 AI 调用 Emby 功能", Page: "账号与连接", Section: "connection", Card: "管理Emby", Description: "允许 AI 助手只读查询 Emby/Jellyfin 媒体库、最近入库、详情和播放状态", Keywords: []string{"emby ai", "emby 查询", "jellyfin ai"}},
		{Name: "管理Emby", Page: "账号与连接", Section: "connection", Card: "管理Emby", Description: "Emby/Jellyfin 连接、API 密钥与入库 Webhook", Keywords: []string{"emby", "jellyfin", "webhook", "api key"}},
		{Name: "Emby Webhook URL", Page: "账号与连接", Section: "connection", Card: "管理Emby", Description: "Emby/Jellyfin 新入库事件推送地址", Keywords: []string{"emby webhook", "jellyfin webhook"}},
		{Name: "启用网络代理", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置 → 网络代理", Description: "开启或关闭 HTTP/SOCKS5 代理", Keywords: []string{"代理", "proxy", "启用代理"}},
		{Name: "代理类型", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置 → 网络代理", Description: "选择 HTTP 或 SOCKS5", Keywords: []string{"代理类型", "http", "socks5", "proxy type"}},
		{Name: "代理地址", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置 → 网络代理", Description: "代理服务器地址和端口", Keywords: []string{"代理地址", "代理端口", "proxy url", "http://", "socks5://"}},
		{Name: "代理认证用户名", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置 → 网络代理", Description: "需要认证的代理用户名", Keywords: []string{"代理认证", "代理用户名", "proxy username"}},
		{Name: "代理认证密码", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置 → 网络代理", Description: "需要认证的代理密码", Keywords: []string{"代理认证", "代理密码", "proxy password"}},
		{Name: "代理测试 / 测速", Page: "账号与连接", Section: "connection", Card: "服务与访问 → 高级设置 → 网络代理", Description: "测试代理连通性和延迟，可选择直连或代理", Keywords: []string{"代理测试", "测速", "延迟", "proxy test"}},
		{Name: "Telegram 机器人", Page: "账号与连接", Section: "connection", Card: "Telegram 机器人", Description: "启用或关闭 Telegram 机器人", Keywords: []string{"telegram", "tg", "机器人", "bot"}},
		{Name: "Telegram Bot Token", Page: "账号与连接", Section: "connection", Card: "Telegram 机器人", Description: "BotFather 提供的机器人 Token", Keywords: []string{"telegram token", "bot token", "tg token"}},
		{Name: "Telegram API 地址", Page: "账号与连接", Section: "connection", Card: "Telegram 机器人", Description: "自定义 Telegram Bot API 地址", Keywords: []string{"telegram api", "tg api", "自建 bot api"}},
		{Name: "Telegram 允许的 Chat ID", Page: "账号与连接", Section: "connection", Card: "Telegram 机器人", Description: "允许与机器人交互的 Chat ID", Keywords: []string{"telegram chat", "chat id", "允许"}},
		{Name: "Telegram AI 对话", Page: "账号与连接", Section: "connection", Card: "Telegram 机器人", Description: "普通文字是否交给 AI 助手", Keywords: []string{"telegram ai", "tg ai"}},
		{Name: "启用 AI 助手", Page: "账号与连接", Section: "connection", Card: "AI 助手", Description: "开启后显示 AI 助手入口", Keywords: []string{"ai", "助手", "启用 ai"}},
		{Name: "AI 模板 / 提供商", Page: "账号与连接", Section: "connection", Card: "AI 助手", Description: "选择 DeepSeek、OpenAI 或自定义兼容接口", Keywords: []string{"ai 模板", "ai 提供商", "provider", "openai", "deepseek"}},
		{Name: "AI 权限", Page: "账号与连接", Section: "connection", Card: "AI 助手", Description: "只读或完整权限；完整权限操作仍需二次确认", Keywords: []string{"ai 权限", "只读", "完整权限", "permission"}},
		{Name: "AI API 地址", Page: "账号与连接", Section: "connection", Card: "AI 助手", Description: "Chat Completions API 地址", Keywords: []string{"ai api", "base url", "接口地址"}},
		{Name: "AI 模型", Page: "账号与连接", Section: "connection", Card: "AI 助手", Description: "填写模型或点击获取模型后选择", Keywords: []string{"ai 模型", "model", "获取模型"}},
		{Name: "AI API Key", Page: "账号与连接", Section: "connection", Card: "AI 助手", Description: "AI 接口密钥", Keywords: []string{"ai key", "api key", "密钥"}},
		{Name: "数据库路径", Page: "系统与关于", Section: "about", Card: "数据库与缓存", Description: "SQLite 历史数据库路径", Keywords: []string{"数据库", "sqlite", "db", "database"}},
		{Name: "历史保留天数", Page: "系统与关于", Section: "about", Card: "数据库与缓存", Description: "清理旧 RSS 历史的天数", Keywords: []string{"历史", "保留", "retention"}},
		{Name: "禁用历史去重", Page: "系统与关于", Section: "about", Card: "数据库与缓存", Description: "关闭后每次运行都会重新提交匹配条目", Keywords: []string{"去重", "disable cache", "历史去重"}},
		{Name: "115 请求分块延迟", Page: "系统与关于", Section: "about", Card: "数据库与缓存", Description: "分块提交间隔秒数", Keywords: []string{"分块延迟", "chunk delay"}},
		{Name: "115 请求分块大小", Page: "系统与关于", Section: "about", Card: "数据库与缓存", Description: "每块提交数量", Keywords: []string{"分块大小", "chunk size"}},
		{Name: "115 请求冷却时间", Page: "系统与关于", Section: "about", Card: "数据库与缓存", Description: "请求冷却最小/最大毫秒", Keywords: []string{"冷却", "cooldown", "毫秒"}},

		{Name: "默认离线目录 CID", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "未单独指定时使用的 115 离线目录", Keywords: []string{"默认目录", "离线目录", "cid", "保存目录"}},
		{Name: "最终保存目录", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "离线完成后转移的目标目录", Keywords: []string{"最终目录", "保存目录", "final cid"}},
		{Name: "最终路径模板", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "最终目录下的路径模板", Keywords: []string{"路径模板", "final path", "目录模板"}},
		{Name: "失败重试次数", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "115 提交失败后的重试次数", Keywords: []string{"重试", "retry", "失败"}},
		{Name: "跳过 x.5 集", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "跳过 12.5 这类集数", Keywords: []string{"x.5", "跳过集数", "半集"}},
		{Name: "运行后自动清理", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "运行结束后清理 115 已完成离线任务", Keywords: []string{"自动清理", "清理任务", "auto clear"}},
		{Name: "完成后自动停用订阅", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "达到总集数后自动完成并停用", Keywords: []string{"自动停用", "完成", "总集数"}},
		{Name: "离线后转移保存文件夹", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "开启双文件夹转移", Keywords: []string{"转移", "保存文件夹", "dual folder"}},
		{Name: "只保留视频和字幕", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "转移时只移动视频和字幕", Keywords: []string{"只保留视频", "字幕", "字体"}},
		{Name: "每集只选一个版本", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "同一 RSS 内每集只保留评分最高的版本", Keywords: []string{"每集一个版本", "one per episode", "多版本"}},
		{Name: "优先更高 v 版本", Page: "下载与通知", Section: "download", Card: "默认离线设置", Description: "01v2 优先于 01", Keywords: []string{"v2", "版本", "prefer higher"}},
		{Name: "启用 qBittorrent", Page: "下载与通知", Section: "download", Card: "qBittorrent", Description: "115 失败后使用本地 qBittorrent 兜底", Keywords: []string{"qb", "qbit", "qBittorrent", "下载器"}},
		{Name: "qBittorrent WebUI 地址", Page: "下载与通知", Section: "download", Card: "qBittorrent", Description: "qB WebUI 地址", Keywords: []string{"qb 地址", "qb url", "webui"}},
		{Name: "qBittorrent 用户名 / 密码 / API Key", Page: "下载与通知", Section: "download", Card: "qBittorrent", Description: "qB 登录认证信息", Keywords: []string{"qb 密码", "qb 用户名", "qb api key"}},
		{Name: "qBittorrent 保存路径 / 分类 / 标签", Page: "下载与通知", Section: "download", Card: "qBittorrent", Description: "qB 下载路径、分类和标签", Keywords: []string{"qb 保存路径", "qb 分类", "qb 标签"}},
		{Name: "qBittorrent 内容布局 / 限速 / 分享率", Page: "下载与通知", Section: "download", Card: "qBittorrent", Description: "qB 内容布局、上下传限速和分享率", Keywords: []string{"qb 限速", "qb 分享率", "qb 布局"}},
		{Name: "qBittorrent 115 失败阈值", Page: "下载与通知", Section: "download", Card: "qBittorrent", Description: "115 连续失败多少次后调用 qB", Keywords: []string{"qb 阈值", "fallback threshold"}},
		{Name: "启用自动运行", Page: "下载与通知", Section: "download", Card: "自动运行", Description: "按间隔运行所有启用订阅", Keywords: []string{"自动运行", "定时", "auto"}},
		{Name: "自动运行间隔", Page: "下载与通知", Section: "download", Card: "自动运行", Description: "自动检查间隔分钟数", Keywords: []string{"运行间隔", "interval", "分钟"}},
		{Name: "启动时立即运行", Page: "下载与通知", Section: "download", Card: "自动运行", Description: "服务启动后先运行一次", Keywords: []string{"启动运行", "run on start"}},
		{Name: "RSS 超时", Page: "下载与通知", Section: "download", Card: "自动运行", Description: "抓取 RSS 的网络超时秒数", Keywords: []string{"rss 超时", "timeout"}},
		{Name: "Mikan 站点地址", Page: "整理与命名", Section: "organize", Card: "Mikan 站点", Description: "生成 Mikan RSS 的站点地址或镜像", Keywords: []string{"mikan", "蜜柑", "镜像"}},
		{Name: "通知类型", Page: "下载与通知", Section: "download", Card: "通知", Description: "选择通知服务类型", Keywords: []string{"通知类型", "notify type", "webhook"}},
		{Name: "通知 Webhook 地址", Page: "下载与通知", Section: "download", Card: "通知", Description: "普通通知 Webhook 地址", Keywords: []string{"通知地址", "webhook", "企业微信"}},
		{Name: "通知事件", Page: "下载与通知", Section: "download", Card: "通知", Description: "选择哪些事件发送通知", Keywords: []string{"通知事件", "事件", "backup", "idle"}},
		{Name: "摸鱼检测", Page: "下载与通知", Section: "download", Card: "保存与任务行为", Description: "开启摸鱼检测并设置未更新天数", Keywords: []string{"摸鱼", "未更新", "idle"}},
		{Name: "通知模板", Page: "下载与通知", Section: "download", Card: "通知", Description: "单条更新通知模板", Keywords: []string{"通知模板", "template", "变量"}},
		{Name: "整点推送时间点", Page: "下载与通知", Section: "download", Card: "通知", Description: "设置整点推送的小时；留空不启用", Keywords: []string{"整点", "hourly", "推送", "时间点"}},
		{Name: "无更新时静默", Page: "下载与通知", Section: "download", Card: "通知", Description: "没有新增且没有错误时不发送", Keywords: []string{"静默", "无更新", "skip"}},
		{Name: "下载超时", Page: "下载与通知", Section: "download", Card: "保存与任务行为", Description: "离线超过指定分钟仍未完成时通知", Keywords: []string{"下载超时", "timeout"}},
		{Name: "触发 Webhook", Page: "下载与通知", Section: "download", Card: "触发 Webhook", Description: "独立事件 Webhook 地址、方法、请求头和请求体", Keywords: []string{"触发 webhook", "trigger", "外部 api"}},

		{Name: "启用重命名", Page: "整理与命名", Section: "organize", Card: "重命名", Description: "离线完成后按模板重命名", Keywords: []string{"重命名", "rename"}},
		{Name: "重命名模板", Page: "整理与命名", Section: "organize", Card: "重命名", Description: "文件名模板", Keywords: []string{"重命名模板", "template", "命名"}},
		{Name: "重命名季数", Page: "整理与命名", Section: "organize", Card: "重命名", Description: "全局季数", Keywords: []string{"季数", "season", "rename season"}},
		{Name: "重命名集数偏移", Page: "整理与命名", Section: "organize", Card: "重命名", Description: "全局集数偏移", Keywords: []string{"集数偏移", "offset", "rename offset"}},
		{Name: "TMDB API 地址", Page: "整理与命名", Section: "organize", Card: "TMDB", Description: "TMDB API 基础地址", Keywords: []string{"tmdb api", "tmdb"}},
		{Name: "TMDB API Key", Page: "整理与命名", Section: "organize", Card: "TMDB", Description: "TMDB 接口密钥", Keywords: []string{"tmdb key", "tmdb api key"}},
		{Name: "TMDB 图片地址", Page: "整理与命名", Section: "organize", Card: "TMDB", Description: "TMDB 图片基础地址", Keywords: []string{"tmdb image", "图片"}},
		{Name: "BGM API", Page: "整理与命名", Section: "organize", Card: "Bangumi", Description: "Bangumi 数据接口地址", Keywords: []string{"bgm", "bangumi", "bgm api"}},

		{Name: "多 RSS 字幕组共存", Page: "字幕组与规则", Section: "subgroups", Card: "多字幕组", Description: "主 RSS 和备用 RSS 都下载", Keywords: []string{"共存", "multi rss", "覆盖"}},
		{Name: "启用洗版", Page: "字幕组与规则", Section: "subgroups", Card: "洗版", Description: "清理重复剧集并保留最佳版本", Keywords: []string{"洗版", "wash"}},
		{Name: "定时洗版", Page: "字幕组与规则", Section: "subgroups", Card: "洗版", Description: "按间隔自动执行洗版", Keywords: []string{"定时洗版", "洗版间隔"}},
		{Name: "自动备用失败次数", Page: "字幕组与规则", Section: "subgroups", Card: "自动备用字幕组", Description: "主 RSS 连续失败多少次后触发", Keywords: []string{"失败次数", "自动备用阈值"}},
		{Name: "摸鱼后自动补充备用 RSS", Page: "字幕组与规则", Section: "subgroups", Card: "自动备用字幕组", Description: "超过摸鱼天数后自动检查备用 RSS", Keywords: []string{"摸鱼备用", "自动补充", "idle backup"}},
		{Name: "自动添加备用字幕组", Page: "字幕组与规则", Section: "subgroups", Card: "自动备用字幕组", Description: "连续失败或摸鱼后自动补充备用 RSS", Keywords: []string{"自动备用", "auto backup", "备用字幕组"}},
		{Name: "跳过使用集数偏移的番剧", Page: "字幕组与规则", Section: "subgroups", Card: "自动备用字幕组", Description: "主 RSS 有偏移时不自动添加备用 RSS", Keywords: []string{"跳过偏移", "skip offset"}},
		{Name: "自动校正备用 RSS 偏移", Page: "字幕组与规则", Section: "subgroups", Card: "自动备用字幕组", Description: "使用 BGM/TMDB 计算备用 RSS 偏移", Keywords: []string{"自动偏移", "auto offset", "集偏移"}},
		{Name: "偏移匹配样本数", Page: "字幕组与规则", Section: "subgroups", Card: "自动备用字幕组", Description: "自动偏移所需的最少样本数", Keywords: []string{"偏移样本", "samples"}},
		{Name: "自动应用最佳规则", Page: "字幕组与规则", Section: "subgroups", Card: "自动应用最佳规则", Description: "语言、字幕、容器和分辨率优先级", Keywords: []string{"自动规则", "auto rules", "最佳规则"}},
		{Name: "字幕组匹配模板", Page: "字幕组与规则", Section: "subgroups", Card: "字幕组匹配模板", Description: "添加订阅时快速选择匹配和排除规则", Keywords: []string{"匹配模板", "match template"}},
		{Name: "字幕组别名", Page: "字幕组与规则", Section: "subgroups", Card: "字幕组别名", Description: "英文名映射到中文字幕组名", Keywords: []string{"字幕组别名", "alias"}},
		{Name: "喜好字幕组", Page: "字幕组与规则", Section: "subgroups", Card: "喜好字幕组", Description: "洗版和备用字幕组的优先顺序", Keywords: []string{"喜好", "preferred", "字幕组顺序"}},

		{Name: "个性化 / 背景 / 玻璃效果", Page: "外观与数据", Section: "personal", Card: "个性化", Description: "背景、玻璃效果、强调色和导航配色", Keywords: []string{"个性化", "背景", "主题", "玻璃", "颜色"}},
		{Name: "图片模糊 / 面板模糊", Page: "外观与数据", Section: "personal", Card: "个性化", Description: "背景和面板的模糊程度", Keywords: []string{"模糊", "blur"}},
		{Name: "面板不透明度 / 圆角 / 阴影", Page: "外观与数据", Section: "personal", Card: "个性化", Description: "面板透明度、圆角和悬浮阴影", Keywords: []string{"透明度", "圆角", "阴影", "alpha", "radius"}},
		{Name: "config.toml 原始编辑", Page: "外观与数据", Section: "personal", Card: "config.toml", Description: "直接查看和编辑配置文件", Keywords: []string{"config.toml", "配置文件", "原始配置"}},
		{Name: "版本与关于", Page: "系统与关于", Section: "about", Card: "关于", Description: "AniFeed 版本和项目信息", Keywords: []string{"版本", "关于", "version"}},
	}
}

func aiSearchSettings(query string, limit int) []map[string]any {
	query = strings.ToLower(strings.TrimSpace(query))
	if limit <= 0 || limit > 30 {
		limit = 12
	}
	tokens := strings.Fields(query)
	type hit struct {
		entry aiSettingEntry
		score int
	}
	hits := []hit{}
	for _, entry := range aiSettingCatalog() {
		haystack := strings.ToLower(strings.Join(append([]string{entry.Name, entry.Page, entry.Card, entry.Description}, entry.Keywords...), " "))
		score := 0
		if query == "" {
			score = 1
		} else {
			for _, token := range tokens {
				if strings.Contains(haystack, token) {
					score++
				}
			}
			if strings.Contains(strings.ToLower(entry.Name), query) {
				score += 3
			}
		}
		if score > 0 {
			hits = append(hits, hit{entry: entry, score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score == hits[j].score {
			return hits[i].entry.Name < hits[j].entry.Name
		}
		return hits[i].score > hits[j].score
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]map[string]any, 0, len(hits))
	for _, item := range hits {
		out = append(out, map[string]any{
			"name": item.entry.Name, "page": item.entry.Page, "section": item.entry.Section,
			"card": item.entry.Card, "description": item.entry.Description,
			"path": "设置 → " + item.entry.Page + " → " + item.entry.Card,
		})
	}
	return out
}
