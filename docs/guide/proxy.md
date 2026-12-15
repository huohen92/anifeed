# 网络代理

进入：

```text
设置 → 账号与连接 → 服务与访问 → 高级设置 → 网络代理
```

## 类型

支持：

```text
HTTP
SOCKS5
```

地址示例：

```text
http://127.0.0.1:10809
socks5://127.0.0.1:1080
```

需要认证时填写用户名和密码。

## 测试

代理设置提供「测试连接」：

- 通过代理测试
- 直连测试
- 自定义测试地址
- 延迟显示
- 错误原因

常见错误：

| 错误 | 含义 |
|---|---|
| `connection refused` | 端口没有监听或地址错误 |
| `connection reset by peer` | 代理或目标主动断开 |
| `i/o timeout` | 连接超时 |
| `proxyconnect tcp` | HTTP 代理 CONNECT 阶段失败 |

## 自定义 Telegram API

如果 Telegram Bot API 部署在本机或局域网，AniFeed 会跳过代理直连本地地址。

如果使用公网 Telegram API，则按代理设置转发。

## 注意

`bgm.tv` 网页被代理重置不代表 BGM 数据不可用。AniFeed 实际使用：

```text
https://api.bgm.tv
```

或自定义 BGM API。
