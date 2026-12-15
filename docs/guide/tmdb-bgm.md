# TMDB 与 BGM

AniFeed 可以同时使用 TMDB 和 Bangumi 数据。

## TMDB

进入：

```text
设置 → 整理与命名 → TMDB
```

配置：

```text
TMDB API 地址
TMDB API Key
TMDB 图片地址
```

TMDB 用于：

- 订阅关联
- 季度和集数信息
- 自动集偏移
- `${tmdbid}` 重命名
- 备用 RSS 的最终季数和偏移

## BGM

进入：

```text
设置 → 整理与命名 → Bangumi
```

可填写自定义 BGM API，默认通常为：

```text
https://api.bgm.tv
```

BGM 用于：

- 海报
- 评分
- BGM 剧集标题
- 自动集偏移辅助时间线

## BGM 与 TMDB 的关系

AniFeed 不会自动把 BGM ID 转换成 TMDB ID。

两者需要分别维护：

```text
订阅 → TMDB ID
订阅 → BGM 链接
```

自动集偏移的最终结果以 TMDB 为基准；BGM 用于辅助日期和集数映射。

## 剧集标题

BGM 有剧集标题时优先用于通知模板的 `${bgmEpisodeTitle}`。  
BGM 不可用时回退 TMDB 或默认的「第 N 集」。
