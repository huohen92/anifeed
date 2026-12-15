# 命令行

## 启动 Web UI

```bash
anifeed server
anifeed web
```

指定监听地址：

```bash
anifeed server --host 0.0.0.0 --port 8115
```

## 查看版本

```bash
anifeed version
```

## 直接运行订阅

CLI 支持直接抓取并提交 RSS，具体参数以 `anifeed --help` 为准。

Web UI 是推荐方式，能提供预览、历史、重试和通知。

## 数据路径

Docker 默认工作目录：

```text
/data
```

原生 FPK 工作目录为应用数据目录，通常是：

```text
/vol1/@appshare/anifeed
```

## 升级前备份

至少备份：

```text
config.toml
.cookies
.cookies.key
db.sqlite
```
