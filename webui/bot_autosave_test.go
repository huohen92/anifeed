package webui

import (
	"strings"
	"testing"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
)

func TestExtractBotLinks(t *testing.T) {
	text := "magnet:?xt=urn:btih:ABC123&dn=test ed2k://|file|x.mkv|123|ABC|/ " +
		"https://115.com/s/swabc123?password=abcd https://example.com/file.torrent https://example.com/page"
	links := extractBotLinks(text)
	if len(links) != 4 {
		t.Fatalf("links = %#v", links)
	}
	kinds := map[string]int{}
	for _, link := range links {
		kinds[link.Kind]++
	}
	if kinds["bt"] != 2 || kinds["ed2k"] != 1 || kinds["115share"] != 1 {
		t.Fatalf("link kinds = %#v links=%#v", kinds, links)
	}
}

func TestClassifyBotLinkTrimsPunctuation(t *testing.T) {
	link, ok := classifyBotLink("https://115cdn.com/s/swxyz?pwd=1234).")
	if !ok || link.Kind != "115share" || link.Link != "https://115cdn.com/s/swxyz?pwd=1234" {
		t.Fatalf("classified = %#v ok=%v", link, ok)
	}
}

func TestBotAutoSaveRequiresFolder(t *testing.T) {
	s, _ := newTestServer(t)
	channel := config.NotifyChannel{Name: "test", AutoSaveEnabled: true}
	channel.AutoSaveEnabled = true
	reply, handled := s.handleBotAutoSave(s.cfg, channel, "magnet:?xt=urn:btih:ABC123")
	if !handled || !strings.Contains(reply, "机器人转存文件夹") {
		t.Fatalf("reply=%q handled=%v", reply, handled)
	}
	channel.AutoSaveEnabled = false
	if _, handled := s.handleBotAutoSave(s.cfg, channel, "magnet:?xt=urn:btih:ABC123"); handled {
		t.Fatal("auto-save should be disabled")
	}
}

func TestExtract115ShareWithTrailingFragmentAndChinese(t *testing.T) {
	text := "https://115cdn.com/s/swlqgcy3zh8?password=s2e7&#\nA-阿里郎\n访问码：s2e7\n\n分享阿里郎的一首经典歌"
	links := extractBotLinks(text)
	if len(links) != 1 || links[0].Kind != "115share" {
		t.Fatalf("links = %#v", links)
	}
	code, password, ok := p115.Parse115ShareLink(links[0].Link)
	if !ok || code != "swlqgcy3zh8" || password != "s2e7" {
		t.Fatalf("parsed code=%q password=%q ok=%v", code, password, ok)
	}
}

func TestFormatBotAutoSaveOutcome(t *testing.T) {
	success := formatBotAutoSaveOutcome(botAutoSaveOutcome{
		OfflineAdded: 2,
		Details:      []string{"• 离线任务：已提交 2 个"},
	})
	if !strings.Contains(success, "✅ 自动转存成功") || !strings.Contains(success, "保存位置") {
		t.Fatalf("success prompt = %q", success)
	}
	partial := formatBotAutoSaveOutcome(botAutoSaveOutcome{
		ShareFiles: 1,
		Details:    []string{"• 115 分享：已转存 1 个文件"},
		Errors:     []string{"• 离线任务添加失败：timeout"},
	})
	if !strings.Contains(partial, "⚠️ 自动转存部分成功") || !strings.Contains(partial, "失败") {
		t.Fatalf("partial prompt = %q", partial)
	}
	failed := formatBotAutoSaveOutcome(botAutoSaveOutcome{
		Errors: []string{"• 115 分享转存失败：expired"},
	})
	if !strings.Contains(failed, "❌ 自动转存失败") {
		t.Fatalf("failure prompt = %q", failed)
	}
}
