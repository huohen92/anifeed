# Telegram 机器人

Telegram 机器人使用长轮询，不要求公网 Webhook。

## 配置

进入：

```text
设置 → 下载与通知 → 通知 → 添加通知渠道 → Telegram
```

填写：

```text
Bot Token
Telegram API 地址
允许的 Chat ID
启用机器人功能
是否允许 AI 对话
```

「启用机器人功能」开启后才会启动长轮询、命令和 AI 对话；关闭时该渠道只用于发送通知。

`Telegram API 地址` 默认：

```text
https://api.telegram.org
```

可以改成自建 Bot API 或反向代理。如果存在多个 Telegram 渠道，机器人长轮询使用第一个已启用且开启「启用机器人功能」的渠道所填写的 API 地址；各渠道的通知发送仍按各自 API 地址执行。

## 获取 Chat ID

先给机器人发送：

```text
/id
```

把返回的 Chat ID 填入允许列表。未配置 Chat ID 时，机器人不会执行命令。

多个 Chat ID 用逗号分隔，群组 ID 通常是负数。

## 命令

```text
/start      开始
/help       帮助
/status     运行状态（Logo 卡片）
/feeds      订阅列表（分页，可直接运行或查看详情）
/feed 名称  订阅详情
/run 名称   运行单个订阅（支持模糊匹配）
/runall     运行全部
/tasks      最近离线任务
/history    最近下载历史
/logs 20    最近日志
/errors     最近错误
/find 关键词 搜索设置
/settings   设置摘要
/clear      清空 AI 上下文
/id         查看 Chat ID
/triggerwebhook 手动触发 Webhook
```

运行和 AI 修改操作会显示确认按钮。配置触发 Webhook 后，`/start` 和 `/help` 还会显示以该 Webhook 通知名称命名的「手动触发 Webhook」内联按钮。

`/status` 会显示与主页一致的高清项目 Logo 卡片；大部分按钮操作会直接编辑原卡片，不再重复发送新消息。

机器人启动后会自动注册命令菜单；订阅列表、日志、任务和历史提供刷新按钮。

## AI 对话

开启「允许使用 AI 对话」后，普通文字会交给 AI 助手。AI 思考时会先发送「思考中…」占位消息，完成后更新为 AI 回答。

AI 权限仍需在 Web UI 中设置为「完整权限」，并且修改操作需要 Telegram 按钮确认。

## 重试机制

```text
连续失败 1～9 次：每 5 秒重试
连续失败达到 10 次：每 5 分钟重试
成功一次：失败计数清零
```

保存配置后会重置失败计数并立即重试。长轮询失败日志会显示实际使用的 API 地址；如出现 DNS 解析失败，请检查服务器 / 容器 DNS。

## 安全

- 只允许白名单 Chat ID
- Bot Token 不要公开
- 修改和运行需要确认
- 不要让机器人执行系统 Shell
