# 网络、端口与通知渠道

## AniFeed 的网络角色

AniFeed 通常不直接暴露公网端口，而是位于反向代理、API 网关或内网后面，作为主动访问外部接口的客户端。是否开放端口取决于使用方式：

- 如果由反向代理/API 网关提供公网入口：AniFeed 自身可以只监听内网，不需要公网入站；公网入口（代理 API 端）需要入站并转发到 AniFeed
- 如果 AniFeed 必须主动发送通知、抓取 RSS、调用 AI 或访问外部 Webhook：需要相应的出站能力；如果出站也统一走网络代理，则允许访问该代理即可
- 企业微信应用回调必须经过一个公网可访问的入口，再转发到 AniFeed 的 `/api/v1/message/`
- Emby/Jellyfin 入库通知需要媒体服务器能访问 AniFeed 的 `/api/v1/emby/webhook`；如果两者在同一局域网，通常无需公网

- 只在本机或内网通过 Web UI 使用：不需要开放公网出入站
- 通过域名、Nginx、Caddy 或 Cloudflare 访问：只需让反向代理接收公网请求，再转发到 AniFeed
- 使用企业微信应用回调：需要公网入口接收企业微信的验证和消息请求
- 使用 Telegram、企业微信机器人、企业微信应用发消息、企业微信智能机器人、通用 Webhook、触发 Webhook：只需要 AniFeed 的出站能力，不需要入站

## 端口说明

### 入站

按使用场景开放：

| 场景 | 是否需要入站 | 说明 |
|---|---|---|
| Web UI 和 API | 是 | 直接访问时需要开放 AniFeed 监听端口；通过反向代理时只需开放代理的 443/80 |
| 企业微信应用回调 | 是 | 企业微信需要访问 `/api/v1/message/?token=...` |
| Telegram 机器人 | 不需要 | AniFeed 使用长轮询主动访问 Telegram |
| 企业微信机器人 / 应用 / 智能机器人发消息 | 不需要 | AniFeed 主动访问企业微信 API 或 WebSocket |
| 企业微信智能机器人 | 不需要 | 主动连接 WebSocket 长连接 |
| Emby/Jellyfin 入库 Webhook | 是 | Emby/Jellyfin 主动请求 `/api/v1/emby/webhook` |
| 通用 Webhook / 触发 Webhook | 不需要 | 由 AniFeed 主动发起请求 |

建议使用反向代理时：

```text
公网 → HTTPS 443 → Nginx/Caddy → AniFeed 内部端口
```

这样 AniFeed 自身端口可以只监听内网，不必直接暴露。

### 出站

AniFeed 至少需要 DNS 和 HTTPS 出站。常见目标：

| 功能 | 目标 |
|---|---|
| Telegram | `api.telegram.org` 或自定义 Telegram API |
| 企业微信 | `qyapi.weixin.qq.com`、自定义 API 反代地址 |
| 企业微信智能机器人 | `openws.work.weixin.qq.com` |
| 通用/触发 Webhook | 配置的目标地址 |
| RSS、TMDB、BGM | 对应站点 API |
| AI 助手 | 配置的 AI API |
| 115 | `115.com` 及相关 API |
| qBittorrent | 本地或局域网 qBittorrent |
| 随机图片 API | 浏览器直连；使用代理兜底时由 AniFeed 服务端访问 |

默认需要允许：

```text
TCP 443
DNS 53
```

如果使用自定义端口、HTTP Webhook、局域网服务或图片 API，需要额外放行对应地址和端口。

## 代理 API 端

如果前面有反向代理、CDN 或端口映射：

- 公网入口需要允许入站
- 反向代理到 AniFeed 的上游连接需要允许
- 企业微信回调路径需要转发到 AniFeed
- 反向代理应保留原始 Host 和协议，或按实际访问地址生成回调 URL
- 登录 IP 日志会记录代理看到的连接 IP；经过代理时可能是代理 IP

如果外部是图片 API 或其他业务 API：

- 客户端直连图片 API：浏览器所在设备需要能访问 API
- 服务端代理兜底：AniFeed 服务器需要能访问 API
- 图片 API 使用 HTTP 而页面使用 HTTPS：浏览器可能拦截，需要 HTTPS API 或同源代理兜底

## 企业微信应用回调

配置位置：

```text
设置 → 下载与通知 → 通知 → 企业微信应用
```

需要填写：

- CorpID
- AgentID
- Secret
- API 反代地址（可选）
- 启用企业微信回调
- 回调 Token
- EncodingAESKey
- 访问令牌（用于生成回调 URL）

回调 URL 会使用当前访问页面地址：

```text
当前协议 + 当前域名/端口 + /api/v1/message/?token=访问令牌
```

企业微信后台需要配置：

- 接收消息服务器 URL：使用 AniFeed 渠道里的回调地址
- Token：填写与 AniFeed 渠道中「回调 Token」相同的值
- EncodingAESKey：填写与 AniFeed 渠道中相同的值

URL 中的 `token` 是 AniFeed 访问令牌，不是企业微信回调 Token。两者用途不同，不能混用。

保存渠道后即可热重载生效，不需要再点击页面底部的保存配置。

### 企业微信应用 AI

打开「普通文字交给 AI」后：

- 以 `/` 开头的命令仍然优先执行
- 普通文字交给 AI
- AI 回答会通过企业微信应用回复
- AI 思考时发送「思考中…」提示由「AI 思考中提示」开关控制；默认关闭，避免额外占用一条消息
- 开启后，企业微信应用会先发送「思考中…」，随后再发送最终回答（企业微信不支持修改已发送消息）
- 需要 AI 助手已经启用并配置完成
- AI 的写操作仍然需要确认；企业微信内会提示到 Web UI 的 AI 助手确认

### 企业微信应用自定义菜单

渠道编辑页提供自定义菜单 JSON 和「同步到企业微信」按钮。

默认菜单示例：

```json
{
  "button": [
    { "type": "click", "name": "运行状态", "key": "/status" },
    { "type": "click", "name": "订阅列表", "key": "/feeds" },
    { "type": "click", "name": "最近任务", "key": "/tasks" }
  ]
}
```

菜单按钮使用 `click` 类型，`key` 可以直接使用 AniFeed 命令：

```text
/status
/feeds
/tasks
```

配置「触发 Webhook」后，默认菜单还会追加一个以该 Webhook 通知名称命名的触发项，key 为 `/triggerwebhook`；已有自定义菜单需要点击「填入默认菜单」后重新同步。

同步前先保存渠道；点击「同步到企业微信」会调用企业微信菜单接口。菜单是应用级配置，修改后对所有可见用户生效。

## 各通知渠道配置

### 通用 Webhook

配置：

- 启用通知
- Webhook 地址
- 请求内容
- 推送事件
- 通知模板
- 是否附带海报

网络要求：

- AniFeed 需要出站访问 Webhook 地址
- 不需要入站
- 地址支持 HTTP/HTTPS；使用代理设置时由代理发起请求

### 企业微信机器人

配置：

- 群机器人 Webhook URL
- 推送方式：News 图文 / 纯文本
- 推送事件
- 通知模板
- 是否附带海报

网络要求：

- 出站访问企业微信 Webhook 地址，通常为 HTTPS 443
- 不需要入站

### 企业微信智能机器人（WebSocket）

配置：

- Bot ID
- Secret
- WebSocket 地址（可选）
- 推送目标 Chat ID（用户 userid 或群聊 chatid）
- 扫码添加：在「添加通知渠道 → 企业微信智能机器人」编辑页点击「扫码添加智能机器人」，使用企业微信扫码确认后自动填入 Bot ID 和 Secret；推送目标 Chat ID 仍需填写

网络要求：

- AniFeed 主动连接 `wss://openws.work.weixin.qq.com`
- 不需要入站回调
- 系统 DNS 解析 `openws.work.weixin.qq.com` 失败时，AniFeed 会尝试公共 DNS 回退；若仍失败，请检查容器/服务器 DNS 或放行 53 端口
- 当前用于主动推送文字/Markdown
- 智能机器人默认使用 Markdown 通知模板（`###` 标题、加粗字段），与普通 Webhook/企业微信群机器人模板分开
- 支持命令和普通文字 AI 对话（需勾选「普通文字交给 AI」）
- AI 思考时通过流式消息显示「思考中…」，不额外占用消息
- 配置触发 Webhook 后，进入会话会发送带手动触发按钮的模板卡片，也可发送 `/triggerwebhook`
- 不支持 News 图文、海报图片

### 企业微信应用

配置：

- CorpID、AgentID、Secret
- 默认接收人
- API 反代地址
- News 图文 / 纯文本
- 企业微信回调
- 普通文字交给 AI
- AI 思考中提示（默认关闭，开启会多发送一条消息）
- 自定义菜单

网络要求：

- 出站访问 `qyapi.weixin.qq.com` 或自定义 API 反代地址
- 开启回调时，需要公网入口接收企业微信请求
- 回调路径需要能到达 AniFeed 的 `/api/v1/message/`

### Telegram

配置：

- Telegram API 地址
- Bot Token
- Chat ID
- 启用机器人功能
- 允许 AI 对话
- 推送事件
- 通知模板
- 是否附带海报

网络要求：

- 出站访问 `api.telegram.org` 或自定义 API 地址
- 长轮询不需要入站
- 如使用代理，在「网络代理」中配置

### 触发 Webhook

配置：

- 请求地址
- 请求方法
- Content-Type
- 请求头
- 请求体模板
- 触发事件
- 超时时间

网络要求：

- 只需要 AniFeed 出站访问目标地址
- 不需要入站
- 测试按钮会真实发送请求，可能触发实际操作

## 随机图片 API

- 浏览器直接加载时，不经过 AniFeed 服务端
- 浏览器所在设备需要能访问图片 API
- 如果 HTTPS 页面加载 HTTP 图片被拦截，会自动使用同源代理兜底
- 使用代理兜底时，AniFeed 服务端需要能访问图片 API
- 随机图片只在进入页面或强制刷新时重新请求
