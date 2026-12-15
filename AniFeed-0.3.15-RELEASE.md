# AniFeed v0.3.15

## 企业微信智能机器人

- 新增「企业微信智能机器人」WebSocket 长连接渠道
- 支持 Bot ID / Secret 配置，以及扫码自动填入凭据
- 支持主动推送文字 / Markdown，无需公网回调
- 支持 AI 对话、/help、/status、/feeds、/feed、/tasks、/history、/find 等命令
- 支持企业微信智能机器人 Markdown 通知模板
- 企业微信应用新增「AI 思考中提示」开关，默认关闭，避免额外占用消息

## 手动触发与通知

- 各机器人通知端增加手动触发 Webhook 按钮
- 按钮名称使用「触发 Webhook」渠道的通知名称
- Telegram 增加内联按钮并支持 /triggerwebhook
- 企业微信应用支持 /triggerwebhook，默认菜单包含手动触发项
- 企业微信智能机器人支持模板卡片按钮和 /triggerwebhook
- 新增通知按钮在 Web UI 渠道列表中同步显示
- 通知发送、失败、触发 Webhook 写入运行日志
- 新增渠道不再预先勾选推送事件，需要用户手动选择

## 界面与修复

- 优化概览、订阅、任务、历史、日志、AI 和设置页骨架屏
- 移动端骨架屏适配，日志页固定日志框
- 顶部横栏和侧边栏恢复模糊效果
- 未登录 115 仅在设置页显示
- 修复 Telegram 机器人使用错误 API 的问题
- WebSocket DNS 解析失败时增加公共 DNS 回退
- 静态 JS/CSS 改为可重新验证缓存，避免移动端长期使用旧版本

## 安装

- x86：`AniFeed-0.3.15-x86-native.fpk`
  - SHA256：`1bca3e443e73dedfbc5e911b9fe97df24bcd80a0f1cd51c56259d4607cf2995c`
- ARM：`AniFeed-0.3.15-arm-native.fpk`
  - SHA256：`a61549a3d8fe07c293973386f35889b2f6ec5439e97abe74ce3cfda493e5ea3c`
- 包名：`anifeed`
- 版本：`0.3.15`
- 包内路径：`META-INF/signature.json`、`META-INF/developer.crt`
- 公开签名证书：`AniFeed-0.3.15-fnos-developer.crt`
  - SHA256：`dcffc5c53598eb2a9e5f2b4ec90c54467508331474df1556ba1f1a006dcb4dc9`
  - 证书指纹：`F2:BA:D7:04:5F:98:B7:22:B8:2E:DE:A8:E8:01:55:D9:5B:82:08:D7:30:4B:C0:83:A4:55:60:34:DB:2B:BC:C3`
