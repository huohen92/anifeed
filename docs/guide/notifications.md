# 通知与 Webhook

网络、端口和防火墙说明见 [网络、端口与通知渠道](/guide/network)。

## 通知渠道

进入：

```text
设置 → 下载与通知 → 通知
```

添加渠道时需要先选择通知方式，创建后类型不可修改；需要更换类型时删除后重新添加。

每个渠道独立配置：

- 企业微信机器人
- 企业微信应用
- 企业微信智能机器人（WebSocket，支持扫码添加、AI 对话）
- 通用 Webhook
- Telegram
- 触发 Webhook

每个渠道都可以单独设置推送事件、通知模板、Emoji、整点推送时间和测试通知。点击「保存渠道」会立即写入配置并热重载，不需要再点击页面底部的「保存配置」。企业微信机器人/应用可选择 News 图文或纯文本推送；触发 Webhook 也作为通知渠道配置，不再单独设置。

每个渠道还可以单独开启「附带海报」：有海报时发送海报；没有海报时使用与主页一致的项目 Logo 海报（白底居中布局）。Telegram 会发送图片；企业微信机器人和企业微信应用会发送 news 图文消息，图片显示在顶部，标题和通知内容在下方；通用 Webhook 会在消息中追加图片 URL。模板中可使用 `${poster}` 字段。

默认模板保留完整原始字段，并在每一行前加入 Emoji 标签（如「🏷️ 事件类型」「📄 标题」「⭐ 评分」）。各通知方式的模板字段相互独立，可在渠道编辑页单独修改；海报图片由渠道单独发送，不依赖模板中的链接。

企业微信应用支持填写 API 反向代理地址，用于解决可信 IP 限制；开启「企业微信回调」并填写 Token、EncodingAESKey 后，渠道编辑页会生成当前访问地址形式的回调地址，例如 `https://你的域名/api/v1/message/?token=访问令牌`。访问令牌需要在「服务与访问 → 访问令牌」中先生成并保存；如果没有生成访问令牌，渠道编辑页会提示且不会复制地址。回调支持回复 `/id`、`/status`、`/feeds`、`/feed 名称`、`/tasks`、`/history`、`/find 关键词`。

Telegram 渠道可额外开启「启用机器人功能」；关闭后只发送通知，不启动命令和 AI 对话。

企业微信应用可开启「普通文字交给 AI」，普通文字会交给 AI 回答，`/` 命令仍然优先。企业微信应用还支持保存自定义菜单 JSON，并在保存渠道后同步到企业微信。

通知正文固定包含以下内容，不再单独配置：

```text
运行摘要
订阅明细
错误信息
时间
```

## 事件

可以分别开启或关闭：

| 事件 | 含义 |
|---|---|
| `run` | 运行汇总 |
| `added` | 添加至云下载 |
| `completed` | 115 离线完成 |
| `renamed` | 重命名完成 |
| `moved` | 转移文件成功 |
| `failed` | 离线失败 |
| `backup` | 自动添加备用 RSS |
| `idle` | 摸鱼提醒 |
| `hourly` | 整点推送 |
| `wash` | 洗版完成 |

`completed` 表示离线下载完成，不代表重命名或转移已经完成。

## 通知模板

单条更新通知使用模板，常用变量：

```text
${eventEmoji}
${action}
${title}
${score}
${themoviedbName}
${bgmUrl}
${poster}
${season}
${episode}
${subgroup}
${currentEpisodeNumber}
${totalEpisodeNumber}
${year}
${month}
${date}
${text}
${bgmEpisodeTitle}
```

阶段通知的 `${action}` 分别为：

```text
离线完成
重命名完成
转移文件成功
```

`${eventEmoji}` 会根据事件自动替换：

| 事件 | 图案 |
|---|---|
| `added` | 📥 |
| `completed` | ✅ |
| `renamed` | ✏️ |
| `moved` | 📦 |
| `failed` | ⚠️ |
| 其他 | 📺 |

## 触发 Webhook

触发 Webhook 是独立通道，可以按事件请求外部 API。

配置：

```text
请求地址
请求方法
Content-Type
请求头
请求体模板
超时
触发事件
```

模板变量：

```text
${event}
${title}
${status}
${text}
${text_json}
${timestamp}
${payload}
```

`${text_json}` 已经过 JSON 转义，适合直接放进 JSON 请求体。

### 调用 tgto 整理示例

```http
POST http://172.20.0.1:12366/api/organize-history/run
Authorization: Bearer <token>
Content-Type: application/json

{
  "source": "115网盘",
  "confirmed": true
}
```

`source` 可用值：

```text
115网盘
115网盘音乐
115网盘分享
```

测试按钮会真实请求目标地址，可能触发实际整理，请先确认。

完整配置、来源值和触发事件选择见 [Tgto 整理联动](/guide/ttd-webhook)。

## 新增渠道的推送事件

新增通知渠道时默认不勾选任何推送事件。请手动选择需要的事件；未选择事件的渠道不会发送对应通知，测试通知不受影响。已有渠道保留原有的勾选状态。

## 手动触发 Webhook

配置「触发 Webhook」渠道后，各机器人通知端会显示手动触发按钮：

- Web UI 通知渠道列表中显示触发按钮，按钮名称使用该 Webhook 渠道的「通知名称」
- Telegram 在 `/start`、`/help` 中显示同名按钮，也可发送 `/triggerwebhook`
- 企业微信应用支持 `/triggerwebhook`；默认菜单会包含「手动触发 Webhook」项，已有自定义菜单需点击「填入默认菜单」后同步到企业微信
- 企业微信智能机器人进入会话时会发送带按钮的模板卡片，也可发送 `/triggerwebhook`

按钮触发的是 `触发 Webhook` 渠道配置的地址。未启用或未配置触发 Webhook 时不会显示按钮，命令会提示未配置。企业微信应用和智能机器人在 AI 思考阶段会先发送「思考中…」。

## 企业微信应用 AI 思考中提示

企业微信应用没有流式消息，因此「思考中…」需要单独发送一条消息。编辑器内新增「AI 思考中提示」开关：

- 默认关闭：AI 思考期间不发送占位消息，只发送最终回答
- 开启后：AI 开始前发送「思考中…」，随后发送最终回答
- 企业微信智能机器人仍使用流式回复，不需要额外消息
