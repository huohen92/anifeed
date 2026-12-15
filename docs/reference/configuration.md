# 配置参考

配置文件默认位于数据目录：

```text
config.toml
```

Web UI 保存配置时会写入该文件。修改前建议备份。

## 基础结构

```toml
[server]
host = "0.0.0.0"
port = 8115
access_token = ""
auth_enabled = true
auth_username = "admin"
auth_password_hash = "..."
auth_password_salt = "..."

[database]
path = "db.sqlite"

[auth]
cookies = "..."

[p115]
disable_cache = false
chunk_delay = 2
chunk_size = 200
cooldown_min_ms = 1000
cooldown_max_ms = 3000

[offline]
default_cid = ""
default_savepath = ""
skip_x5 = false
retry = 0
auto_clear_completed = false
dual_folder = false
final_cid = ""
final_mode = 0
final_path_template = ""
keep_only_video = false
one_per_episode = false
prefer_higher_version = false

[rename]
enabled = false
template = "${title} S${seasonFormat}E${episodeFormat} [${subgroup}]"
season = 1
offset = 0

[auto]
enabled = true
interval_minutes = 30
run_on_start = false

[notify]
type = "generic"
webhook = ""
events = ["run", "added", "completed", "renamed", "moved", "failed", "backup", "idle", "hourly", "wash"]
on_success = true
on_error = true
idle_enabled = false
idle_days = 7
hourly_enabled = false
hourly_hours = []

[notify.trigger]
enabled = false
url = ""
method = "POST"
content_type = "application/json"
timeout_seconds = 10
events = ["completed"]
headers = ""
body = ""

[ai]
enabled = false
provider = "deepseek"
base_url = "https://api.deepseek.com"
api_key = ""
model = "deepseek-chat"
permission = "readonly"

[telegram]
enabled = false
token = ""
api = "https://api.telegram.org"
allowed_chat_ids = []
use_ai = true

[tmdb]
api = "https://api.tmdb.org"
api_key = ""
image = "https://image.tmdb.org"

[bgm]
api = "https://api.bgm.tv"

[proxy]
enabled = false
type = "http"
http = ""
username = ""
password = ""

[downloader.qbittorrent]
enabled = false
url = ""
username = ""
password = ""
fallback_threshold = 3
```

## 订阅

订阅通常通过 Web UI 管理。配置文件中的订阅包含：

```toml
[[rss]]
name = "番剧名称"
url = "https://..."
source = "anibt"
enabled = true
cid = ""
savepath = ""
filter = ""
exclude = ""
total_episodes = 12
rename_season = 1
rename_offset = 0
tmdb_id = ""
tmdb_type = "tv"
bgm_url = ""
```

备用 RSS 使用 `[[rss.subgroups]]` 保存。

## 环境变量

常用：

```text
TZ=Asia/Shanghai
```

容器数据目录固定为 `/data`。

## 安全

不要把包含以下内容的配置文件提交到公开仓库：

```text
115 Cookies
AI API Key
Telegram Bot Token
Emby API 密钥（可选）
代理密码
```

## 机器人转存

`[offline]` 中的 `bot_save_cid` 用于机器人自动识别链接后的转存/离线目标文件夹。

```toml
bot_save_cid = "bot-folder-cid"
```

通知渠道的 `autosave_enabled` 控制是否开启机器人链接识别自动转存，仅对 Telegram、企业微信应用和企业微信智能机器人有效。

## 通知渠道

通知渠道通过 `[[notify.channels]]` 保存。常用字段：

```toml
[[notify.channels]]
id = "ch_xxx"
name = "通知名称"
type = "wecom_ws"        # wecom / wecom_app / wecom_ws / telegram / generic / trigger
enabled = true
events = ["run", "added"]
template = "..."
template_wecom = "..."
emoji_enabled = true
poster_enabled = true
```

### 企业微信机器人

```toml
type = "wecom"
webhook = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
wecom_mode = "news"
```

### 企业微信应用

```toml
type = "wecom_app"
wecom_app_base_url = "https://qyapi.weixin.qq.com"
wecom_app_corp_id = "..."
wecom_app_agent_id = "..."
wecom_app_secret = "..."
wecom_app_to_user = "@all"
wecom_callback_enabled = false
wecom_callback_token = ""
wecom_callback_aes_key = ""
wecom_use_ai = true
wecom_ai_thinking = false   # 开启后 AI 思考时会额外发送一条「思考中…」
wecom_menu = "{...}"
```

### 企业微信智能机器人

```toml
type = "wecom_ws"
wecom_bot_id = "..."
wecom_bot_secret = "..."
wecom_bot_chat_ids = ["userid-or-chatid"]
wecom_bot_ws_url = "wss://openws.work.weixin.qq.com"
wecom_use_ai = true
```

智能机器人默认使用 `template_wecom` 对应的 Markdown 模板；旧的默认模板会自动按智能机器人模板渲染，自定义模板会保留。

### Telegram

```toml
type = "telegram"
telegram_api = "https://api.telegram.org"
telegram_token = "..."
telegram_chat_ids = ["123456"]
telegram_bot = true
telegram_use_ai = true
```

机器人长轮询使用第一个已启用且开启 `telegram_bot` 的渠道所填写的 `telegram_api`；通知发送按各渠道自己的 API 地址执行。

### 触发 Webhook

```toml
type = "trigger"
webhook = "https://example.com/hook"
trigger_method = "POST"
trigger_headers = "Authorization: Bearer ..."
trigger_content_type = "application/json"
trigger_body = "{...}"
```

触发 Webhook 也作为通知渠道之一保存；配置后 Web UI 和其他机器人渠道会显示手动触发按钮。

## 管理Emby

```toml
[emby]
enabled = true
api_key = ""
server_url = "http://192.168.1.10:8096"
merge_window_seconds = 30
dedupe_window_seconds = 60
```

Webhook 地址为 `/api/v1/emby/webhook?token=...`，使用全局 `server.access_token`。`api_key` 用于连接测试和 Emby API 增强（补全入库通知元数据）；不填写时，入库通知仍使用 Webhook 载荷和 TMDB 数据。
