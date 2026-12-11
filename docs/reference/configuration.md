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
type = "auto"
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
Webhook Token
代理密码
```
