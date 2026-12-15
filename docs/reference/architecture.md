# 架构说明

AniFeed 是一个 Go 单体应用：

```text
RSS 抓取 → 规则匹配 → 115 离线 API
                    ↓
               SQLite 历史库
                    ↓
          后处理：重命名 / 转移
                    ↓
           通知 / Webhook / Telegram
```

## 主要模块

| 模块 | 作用 |
|---|---|
| `rsssite` | RSS 抓取、来源识别、磁力解析 |
| `p115` | 115 离线提交、任务查询、后处理队列 |
| `webui` | Web UI、API、通知、AI、Telegram |
| `store` | SQLite 历史、后处理、通知状态 |
| `config` | TOML 配置加载与保存 |
| `cloudfs` | 115 文件系统操作抽象 |

## 数据流

1. 定时器或手动运行触发订阅。
2. `rsssite` 抓取 RSS 并按规则过滤。
3. 已提交磁力会通过 SQLite 去重。
4. 新条目提交到 115 离线。
5. 115 完成后进入后处理队列。
6. 可选重命名、转移文件。
7. 各阶段发送通知或触发 Webhook。

## 通知阶段

```text
completed = 115 离线完成
renamed   = 重命名完成
moved     = 转移文件成功
```

## 扩展点

- 自定义 BGM API
- OpenAI 兼容 AI 接口
- 自定义 Telegram Bot API
- 通用通知 Webhook
- 触发 Webhook
- 企业微信智能机器人 WebSocket 长连接

## 构建

```bash
go build -o anifeed .
```

FPK 构建需要 `fnpack` 和签名证书。
