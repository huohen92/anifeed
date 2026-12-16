package webui

import (
	"testing"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
)

func TestRecordAutoBackupFailuresCountsFailedTasks(t *testing.T) {
	s, _ := newTestServer(t)
	cfg := *s.cfg
	cfg.Lab.AutoBackupSubgroup = true
	cfg.Lab.AutoBackupFailures = 99
	feedURL := "https://example.com/main.rss"
	cfg.RSS = map[string][]config.RssConfig{"site": {{Name: "主 RSS", Url: feedURL}}}
	s.cfg = &cfg

	s.recordAutoBackupFailures(&cfg, []p115.FeedRunResult{{Name: "主 RSS", URL: feedURL, Failed: 1}})
	if got := s.backupFailures[feedURL]; got != 1 {
		t.Fatalf("失败任务未累积: %d", got)
	}
	s.recordAutoBackupFailures(&cfg, []p115.FeedRunResult{{Name: "主 RSS", URL: feedURL, Rejected: 2}})
	if got := s.backupFailures[feedURL]; got != 2 {
		t.Fatalf("拒绝任务未累积: %d", got)
	}
	s.recordAutoBackupFailures(&cfg, []p115.FeedRunResult{{Name: "主 RSS", URL: feedURL}})
	if got := s.backupFailures[feedURL]; got != 0 {
		t.Fatalf("成功后未清零: %d", got)
	}
}
