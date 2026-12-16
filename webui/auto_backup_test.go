package webui

import (
	"path/filepath"
	"testing"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
	"github.com/huohen92/anifeed/store"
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

func TestRecordAutoBackupFailuresKeepsCountWhileRetryPending(t *testing.T) {
	s, _ := newTestServer(t)
	cfg := *s.cfg
	cfg.Lab.AutoBackupSubgroup = true
	cfg.Lab.AutoBackupFailures = 99
	cfg.Database.Path = filepath.Join(t.TempDir(), "auto.sqlite")
	feedURL := "https://example.com/main.rss"
	cfg.RSS = map[string][]config.RssConfig{"site": {{Name: "主 RSS", Url: feedURL}}}
	s.cfg = &cfg

	st, err := store.NewWithPath(cfg.Database.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.DBInstance.Exec("INSERT INTO rss_items (title, magnet, taskHash, configName, configUrl, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, datetime('now'), datetime('now'))", "t", "magnet:x", "hash-a", "主 RSS", feedURL); err != nil {
		st.Close()
		t.Fatal(err)
	}
	if _, err := st.DBInstance.Exec("INSERT INTO offline_postprocess (task_hash, title, config_name, offline_cid, source_url, state, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 'pending', datetime('now'), datetime('now'))", "hash-a", "t", "主 RSS", "cid", feedURL); err != nil {
		st.Close()
		t.Fatal(err)
	}
	st.Close()

	s.recordAutoBackupFailures(&cfg, []p115.FeedRunResult{{Name: "主 RSS", URL: feedURL, Failed: 1}})
	s.recordAutoBackupFailures(&cfg, []p115.FeedRunResult{{Name: "主 RSS", URL: feedURL}})
	if got := s.backupFailures[feedURL]; got != 1 {
		t.Fatalf("failure count reset while retry pending: %d", got)
	}

	st, err = store.NewWithPath(cfg.Database.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CompletePostTask("hash-a"); err != nil {
		st.Close()
		t.Fatal(err)
	}
	st.Close()
	s.recordAutoBackupFailures(&cfg, []p115.FeedRunResult{{Name: "主 RSS", URL: feedURL}})
	if got := s.backupFailures[feedURL]; got != 0 {
		t.Fatalf("failure count not reset after retry completion: %d", got)
	}
}
