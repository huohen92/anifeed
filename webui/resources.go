package webui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
)

type resourceStats struct {
	UptimeSeconds   int64   `json:"uptime_seconds"`
	Goroutines      int     `json:"goroutines"`
	NumCPU          int     `json:"num_cpu"`
	GoVersion       string  `json:"go_version"`
	OS              string  `json:"os"`
	Arch            string  `json:"arch"`
	RSSBytes        uint64  `json:"rss_bytes"`
	HeapAllocBytes  uint64  `json:"heap_alloc_bytes"`
	HeapSysBytes    uint64  `json:"heap_sys_bytes"`
	SysBytes        uint64  `json:"sys_bytes"`
	GCCount         uint32  `json:"gc_count"`
	DatabaseBytes   int64   `json:"database_bytes"`
	PosterBytes     int64   `json:"poster_bytes"`
	ConfigBytes     int64   `json:"config_bytes"`
	DiskTotalBytes  uint64  `json:"disk_total_bytes"`
	DiskFreeBytes   uint64  `json:"disk_free_bytes"`
	DiskUsedPercent float64 `json:"disk_used_percent"`
	HistoryCount    int     `json:"history_count"`
	FeedCount       int     `json:"feed_count"`
	NotificationCnt int     `json:"notification_channel_count"`
}

func (s *Server) collectResourceStats(cfg *config.Config, historyCount int) *resourceStats {
	stats := &resourceStats{
		UptimeSeconds: int64(time.Since(s.startedAt).Seconds()),
		Goroutines:    runtime.NumGoroutine(),
		NumCPU:        runtime.NumCPU(),
		GoVersion:     runtime.Version(),
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		HistoryCount:  historyCount,
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	stats.RSSBytes = processRSSBytes()
	stats.HeapAllocBytes = mem.HeapAlloc
	stats.HeapSysBytes = mem.HeapSys
	stats.SysBytes = mem.Sys
	stats.GCCount = mem.NumGC
	if cfg != nil {
		stats.FeedCount = feedCount(cfg)
		stats.NotificationCnt = len(cfg.Notify.EffectiveChannels())
	}
	if database, err := os.Stat(s.databasePath()); err == nil {
		stats.DatabaseBytes = database.Size()
	}
	if configInfo, err := os.Stat(s.ConfigPath()); err == nil {
		stats.ConfigBytes = configInfo.Size()
	}
	stats.PosterBytes = directorySize(s.posterDir())
	if total, free, err := diskUsage(s.ConfigPath()); err == nil && total > 0 {
		stats.DiskTotalBytes = total
		stats.DiskFreeBytes = free
		stats.DiskUsedPercent = float64(total-free) / float64(total) * 100
	}
	return stats
}

func processRSSBytes() uint64 {
	data, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) < 2 {
		return 0
	}
	var pages uint64
	for _, ch := range fields[1] {
		if ch < '0' || ch > '9' {
			pages = 0
			break
		}
		pages = pages*10 + uint64(ch-'0')
	}
	return pages * uint64(os.Getpagesize())
}

func directorySize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
		if err != nil || entry == nil || entry.IsDir() {
			return nil
		}
		if info, infoErr := entry.Info(); infoErr == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func formatResourceBytes(value uint64) string {
	switch {
	case value >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(value)/(1<<30))
	case value >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(value)/(1<<20))
	case value >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(value)/(1<<10))
	default:
		return fmt.Sprintf("%d B", value)
	}
}

func systemLoadAverage() string {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return ""
	}
	return strings.Join(fields[:3], " / ")
}
