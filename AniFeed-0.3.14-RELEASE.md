# AniFeed v0.3.14

## Telegram 机器人

- 支持 Bot Token 和自定义 Telegram Bot API 地址
- 长轮询，无需公网 Webhook
- Chat ID 白名单
- 命令：`/start`、`/status`、`/feeds`、`/run`、`/runall`、`/logs`、`/find`、`/settings`、`/id`
- 内联按钮确认运行和 AI 修改
- 普通文字交给 AI 助手

## AI

- 应用级通用执行工具：运行、添加、修改、删除订阅，修改设置
- 设置搜索：返回设置所在页面和卡片
- 工具调用上限提高到 8 轮，并支持最终总结
- AI 页面重新设计：聊天头部、快捷入口、Markdown 表格/代码块/列表渲染
- 发送按钮改为圆形向上箭头

## 通知与备用 RSS

- 「离线完成」通知在 115 离线任务完成时发送，不再等待重命名/转移。
- 新增「重命名完成」和「转移文件成功」通知/触发 Webhook 事件。
- 备用 RSS 按列表顺序优先，前一个已覆盖的集数不会再提交给后一个。
- 摸鱼提醒展示主 RSS 最后更新时间和备用 RSS 状态
- 没有备用 RSS 时保持原模板
- 自动添加备用 RSS 后发送通知

## UI 与修复

- FPK 图标改为白底圆角版本
- qBittorrent 兜底标记为「未验证」，归入下载与通知
- 修复设置页站点编辑器中的异常代码
- 优化 AI 页面移动端布局

## 安装

- x86：`AniFeed-0.3.14-x86-native.fpk`
  - SHA256：`852e0a908dd2ded7361eb0ccd72ca36c05cc67a525fd899f63cef0a087363bdd`
- ARM：`AniFeed-0.3.14-arm-native.fpk`
  - SHA256：`fea5114eacb118ed52d72b4831f5899f84182c56af640ded17cafac855f63572`
- 包名：`anifeed`
- 版本：0.3.14
