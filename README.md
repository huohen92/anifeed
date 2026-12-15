<p align="center">
  <img src="webui/assets/logo.webp" alt="AniFeed" width="120">
</p>

<h1 align="center">AniFeed</h1>

<p align="center">自托管动漫 RSS 自动离线到 115 网盘</p>

<p align="center">
  <a href="https://anifeed.dpdns.org/">官网与文档</a> ·
  <a href="https://github.com/huohen92/anifeed/releases">下载</a> ·
  <a href="https://github.com/huohen92/anifeed">GitHub</a>
</p>

AniFeed 将 Mikan、AniBT、AnimeGarden 或其他 RSS 中的动漫资源自动提交到 115 离线，并支持备用 RSS、重命名、转移文件、通知、Telegram 机器人和 AI 助手。

## 主要功能

- RSS 自动抓取与规则过滤
- 115 离线下载、历史去重
- 备用 RSS 与按顺序优先补源
- BGM / TMDB 辅助集数偏移
- 离线完成后重命名、转移保存目录
- 企业微信机器人、企业微信应用、企业微信智能机器人（WebSocket）与触发 Webhook
- Emby/Jellyfin 入库 Webhook 通知（纯 Go、按渠道开关）
- Telegram 机器人，可查询、运行和使用 AI
- 机器人自动识别 BT、ed2k、115 分享链接并转存
- 手动触发 Webhook 按钮与 AI 思考中提示
- AI 设置搜索与受控应用操作
- Docker、Linux systemd、飞牛 fnOS 原生包

## 快速开始

```bash
mkdir -p data

docker run -d \
  --name anifeed \
  --restart unless-stopped \
  -p 8115:8115 \
  -v "$PWD/data:/data" \
  -e TZ=Asia/Shanghai \
  huohen92/anifeed:latest
```

打开：

```text
http://服务器IP:8115
```

默认 Web UI 账号和密码均为 `admin`，首次登录后请尽快修改。随后登录 115，添加订阅并运行。

## 文档

完整安装、配置、通知、Telegram、AI 和常见问题：

https://anifeed.dpdns.org/

## 飞牛 fnOS

fnOS 使用签名 FPK 安装，应用包名为 `anifeed`，默认端口 `8115`。

安装说明：

https://anifeed.dpdns.org/guide/fnos

## Docker

镜像：

```text
huohen92/anifeed:latest
```

数据目录挂载到容器 `/data`，包含 `config.toml`、`.cookies`、`db.sqlite` 等文件。

## 开发

```bash
go build -o anifeed .
./anifeed server --host 0.0.0.0 --port 8115
```

需要 Go 1.22+。

## 许可

MIT License

## 致谢

基于 [Nahuimi/elevengo](https://github.com/Nahuimi/elevengo)，参考 [ani-rss](https://github.com/wushuo894/ani-rss) 的订阅管理体验。
