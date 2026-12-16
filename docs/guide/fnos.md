# 飞牛 fnOS 部署

AniFeed 提供原生 FPK，应用包名为 `anifeed`，不需要 Docker。

## 安装

在飞牛应用中心手动安装签名 FPK，或通过开发者中心安装。发布 FPK 使用 fnOS 开发者证书签名，包内包含 `META-INF/signature.json` 和 `META-INF/developer.crt`。默认 Web UI 账号和密码均为 `admin`，首次打开后请尽快修改密码。安装后：

```text
应用端口：8115
应用目录：/var/apps/anifeed
数据目录：/vol1/@appshare/anifeed
```

实际卷号以设备为准，可能是 `/vol2/@appshare/anifeed`。

## 数据目录

```text
/vol1/@appshare/anifeed/
├── config.toml
├── .cookies
├── .cookies.key
├── db.sqlite
├── posters/
└── anifeed.log
```

`TRIM_DATA_SHARE_PATHS` 存在时应用优先使用共享目录；没有时回退到：

```text
/vol1/@appdata/anifeed
```

## 升级

保持以下条件，配置和历史会自动继承：

```text
appname 不变
开发者证书不变
版本号递增
data-share 名称不变
```

示例：

```text
0.3.16 → 0.3.17
```

升级不需要手动复制数据。

## 从旧包名迁移

旧测试包如果使用过：

```text
anifeed-native
```

新包 `anifeed` 会被当作另一个应用，不会自动读取旧目录。

停止旧应用后，将旧数据目录中的以下文件复制到新目录：

```text
config.toml
.cookies
.cookies.key
db.sqlite
posters/
```

`.cookies.key` 必须和 `.cookies` 一起复制，否则 115 登录状态会失效。

## 常见路径

```bash
ls -d /vol*/@appshare/anifeed* 2>/dev/null
ls -d /vol*/@appdata/anifeed* 2>/dev/null
readlink -f /var/apps/anifeed/var 2>/dev/null
```
