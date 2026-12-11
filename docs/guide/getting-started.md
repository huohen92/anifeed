# 快速开始

AniFeed 将 RSS 订阅中的动漫资源提交到 115 网盘离线下载，并在下载完成后按需重命名、转移文件。

## 准备

- 一台可运行 Docker 的 Linux 设备，或支持 FPK 的飞牛 fnOS
- 一个 115 账号
- 可选：TMDB API Key、BGM API、Telegram Bot、OpenAI 兼容 AI 接口

## Docker 启动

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

首次访问会要求创建 Web UI 登录账号。登录后进入：

```text
设置 → 账号与连接 → 115 账号
```

选择扫码或填写 Cookies 登录 115。

## 飞牛 fnOS

原生包安装后由应用中心管理，默认端口为 `8115`。详见 [飞牛 fnOS 部署](/guide/fnos)。

## 下一步

1. [首次配置](/guide/first-setup)
2. [添加订阅](/guide/subscriptions)
3. [配置通知](/guide/notifications)
4. [启用自动运行](/guide/automation)
