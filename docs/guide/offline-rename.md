# 离线与重命名

## 离线流程

```text
RSS 抓取
→ 匹配剧集
→ 提交 115 离线
→ 115 下载完成
→ 可选重命名
→ 可选转移文件
```

## 默认离线设置

进入：

```text
设置 → 下载与通知 → 默认离线设置
```

可以配置：

- 默认离线目录
- 默认保存路径
- 失败重试次数
- 跳过 x.5 集
- 运行后自动清理
- 订阅完成后自动停用
- 离线后转移到保存文件夹
- 保存文件夹只保留视频和字幕
- 每集只选一个版本
- 优先选择更高 v 版本

单个订阅可以覆盖默认目录和保存路径。

## 重命名

进入：

```text
设置 → 整理与命名 → 重命名
```

模板变量示例：

```text
${title} S${seasonFormat}E${episodeFormat} [${subgroup}]
```

常用变量：

```text
${title}
${seasonFormat}
${episodeFormat}
${subgroup}
${tmdbid}
${year}
${month}
${date}
```

重命名成功后会继续执行转移（如果启用）。

## 转移文件

开启：

```text
离线后转移到保存文件夹
```

后，AniFeed 会把离线完成的文件移动到最终保存目录。

如果同时开启重命名：

```text
先重命名
→ 重命名成功
→ 再转移
```

重命名失败时不会继续转移。

## 完成通知语义

通知和 Webhook 中的三个阶段是分开的：

```text
completed：115 离线完成
renamed：重命名完成
moved：转移文件成功
```

`completed` 不再等待重命名和转移。

详见 [通知与 Webhook](/guide/notifications)。
