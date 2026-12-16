# 管理Emby

Emby 入库通知通过 Emby/Jellyfin 的 Webhook 接收新入库事件，不进行媒体库轮询。

## 配置

进入：

```text
设置 → 账号与连接 → 管理Emby
```

配置：

- 启用 Emby 入库通知
- Emby Webhook URL
- Emby/Jellyfin 服务器地址（可选，用于连接测试和 Emby API 增强）
- Emby API 密钥（可选，用于连接测试和 Emby API 增强）
- 剧集合并窗口，默认 30 秒
- 重复事件去重窗口，默认 60 秒

填写服务器地址和 API 密钥后可以点击「测试连接」。仅接收入库 Webhook 时，API 密钥可以留空；Webhook URL 使用全局访问令牌。配置 API 密钥后，入库通知会额外查询 Emby API 补全缺失的简介、演员、类型、年份和 ProviderIds；查询失败时仍使用 Webhook 和 TMDB 数据。

## AI 查询

在「管理Emby → 连接 Emby」中开启「允许 AI 调用 Emby 功能」后，AI 助手可以只读查询媒体库、最近入库、条目详情和播放状态。API 密钥不会返回给 AI。

## Emby 配置

在 Emby 的 Webhooks 插件中新增 Generic Destination：

```text
URL: 复制设置页中的 Emby Webhook URL
Content-Type: application/json
Events: library.new
Item Types: Movie、Episode
```

Jellyfin 在 Generic Destination 中选择：

```text
Notification Type: ItemAdded
Item Types: Movie、Episode
```

AniFeed 同时兼容 Emby 的 `library.new` 和 Jellyfin 的 `ItemAdded`，并同时支持 `application/json` 与 Emby 默认的 `multipart/form-data` 请求。

在 Emby 中点击「发送测试通知」时，Emby 可能发送 `system.notificationtest` 或 `system.webhooktest` 事件；AniFeed 收到后会把测试通知发送到所有已开启「推送Emby入库信息通知」开关的启用渠道。

## 模板

Emby 推送使用独立的内置模板，不受渠道普通消息模板影响，也不需要自定义修改。渠道里的「消息模板」仅用于项目原本的通知。

## 通知渠道开关

入库通知按通知渠道独立开关。编辑任意通知渠道，在编辑页最下方「整点推送时间点」下面打开：

```text
推送Emby入库信息通知
```

未打开该开关的渠道不会发送 Emby 通知。支持现有渠道：

- Telegram
- 企业微信应用
- 企业微信智能机器人
- 通用 Webhook
- 触发 Webhook

## 通知内容

- 电影/剧集标题
- 剧集季集与单集名称
- TMDB 海报
- 评分、风格、年份、主演、简介

剧集在合并窗口内会合并为一条通知；重复事件在去重窗口内只处理一次。TMDB 未配置或查询失败时仍会使用 Emby 载荷中的基础信息发送。

## 网络与内存

- Emby/Jellyfin 需要能访问 AniFeed 的 `/api/v1/emby/webhook`
- AniFeed 不主动轮询 Emby/Jellyfin
- 使用 Go 内置处理，不增加 Python 容器
- 使用有界队列和内存缓存，不保存图片二进制
