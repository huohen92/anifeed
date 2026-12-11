# Docker 部署

## 镜像

```text
huohen92/anifeed:latest
huohen92/anifeed:0.3.13
```

镜像只包含静态二进制，运行时不依赖 Node.js。容器内部端口为 `8115`。

## docker run

```bash
docker run -d \
  --name anifeed \
  --restart unless-stopped \
  -p 8115:8115 \
  -v "$PWD/data:/data" \
  -e TZ=Asia/Shanghai \
  huohen92/anifeed:latest
```

访问：

```text
http://服务器IP:8115
```

## Docker Compose

```yaml
services:
  anifeed:
    image: huohen92/anifeed:latest
    container_name: anifeed
    restart: unless-stopped
    ports:
      - "8115:8115"
    volumes:
      - ./data:/data
    environment:
      - TZ=Asia/Shanghai
```

```bash
mkdir -p data
docker compose pull
docker compose up -d
```

## 数据目录

宿主机的 `./data` 会挂载到容器 `/data`，其中包含：

```text
config.toml
.cookies
.cookies.key
db.sqlite
posters/
anifeed.log
```

升级前建议备份整个 `data` 目录。

## 升级

```bash
docker pull huohen92/anifeed:latest
docker compose up -d
```

数据目录不会随容器升级丢失。

## 查看日志

```bash
docker logs -f anifeed
```

如果在 Docker 中使用代理，建议在 AniFeed 设置页配置代理，而不是只给容器设置环境变量。
