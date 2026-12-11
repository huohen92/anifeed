# 通过 Webhook 联动 Tgto 整理

AniFeed 的「触发 Webhook」可以调用 Tgto / ttd 的 OpenAPI，在下载阶段完成后自动触发 115 网盘整理。

Tgto 本身不是 webhook 事件源，这里是把 AniFeed 作为调用方，主动请求 Tgto 的 HTTP API。

## 前置条件

- Tgto 已配置好 115 网盘整理任务
- 知道 Tgto 地址和端口，例如：

```text
http://172.20.0.1:12366
```

- 在 Tgto 中生成 OpenAPI Token，例如：

```text
tgto_xxxxxxxxxxxxxxxxx
```

- AniFeed 和 Tgto 网络互通

## 触发接口

```text
POST /api/organize-history/run
```

可用来源：

```text
115网盘
115网盘音乐
115网盘分享
```

## AniFeed 配置

进入：

```text
设置 → 下载与通知 → 触发 Webhook
```

填写：

```text
请求地址：
http://172.20.0.1:12366/api/organize-history/run

请求方法：
POST

Content-Type：
application/json

超时：
10 秒

请求头：
Authorization: Bearer tgto_xxxxxxxxxxxxxxxxx

请求体模板：
{
  "source": "115网盘",
  "confirmed": true
}
```

注意：

- Token 放在请求头里，不要拼进 URL
- `source` 使用中文名称
- `confirmed` 是布尔值，不要加引号
- 请求体不要加注释或尾随逗号

## 触发事件怎么选

AniFeed 现在把下载过程拆成几个阶段：

| 事件 | 含义 | 适合触发 Tgto 整理吗 |
|---|---|---|
| `completed` | 115 离线完成 | 适合，文件已经离线完成 |
| `renamed` | 重命名完成 | 可选，文件可能还没转移 |
| `moved` | 转移文件成功 | 适合，文件已经在最终保存目录 |

建议：

### 不启用 AniFeed 转移文件

只选：

```text
completed
```

### 启用「离线后转移到保存文件夹」

选：

```text
moved
```

不要同时选择 `completed` 和 `moved`，否则可能触发两次整理。

## 测试

点击：

```text
发送触发测试
```

测试会真实请求 Tgto，并可能立即启动整理任务。

确认 Tgto 页面中的整理记录出现新任务后再启用自动触发。

## 常见问题

### 返回 401

Token 无效或没有放在请求头：

```text
Authorization: Bearer tgto_xxx
```

### 返回 403

Tgto 中的来源或整理配置不允许当前操作，检查：

- `source` 是否在 Tgto 可用来源中
- 对应来源是否已配置整理任务

### 返回 404

检查地址是否包含：

```text
/api/organize-history/run
```

并确认 Tgto 端口和反向代理子路径正确。

### 触发后没有整理记录

打开 Tgto 的整理历史，确认任务是否成功启动。AniFeed 只负责发起请求，不负责等待 Tgto 完成整理。

### 每次下载都会触发

检查触发事件是否只选择了一个：

```text
completed
```

或：

```text
moved
```

如果两个都选，会触发两次。
