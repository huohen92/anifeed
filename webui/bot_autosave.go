package webui

import (
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
)

type botDetectedLink struct {
	Kind string
	Link string
}

var botLinkPattern = regexp.MustCompile(`(?i)(magnet:\?[^\s<>"']+|ed2k://[^\s<>"']+|https?://[^\s<>"']+)`)

func trimBotLink(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimRight(raw, ".,;!?，。；！？、）)]}】")
	return raw
}

func classifyBotLink(raw string) (botDetectedLink, bool) {
	raw = trimBotLink(raw)
	if raw == "" {
		return botDetectedLink{}, false
	}
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "magnet:"):
		return botDetectedLink{Kind: "bt", Link: raw}, true
	case strings.HasPrefix(lower, "ed2k://"):
		return botDetectedLink{Kind: "ed2k", Link: raw}, true
	}
	if _, _, ok := p115.Parse115ShareLink(raw); ok {
		return botDetectedLink{Kind: "115share", Link: raw}, true
	}
	if u, err := url.Parse(raw); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		if strings.HasSuffix(strings.ToLower(u.Path), ".torrent") {
			return botDetectedLink{Kind: "bt", Link: raw}, true
		}
	}
	return botDetectedLink{}, false
}

func extractBotLinks(text string) []botDetectedLink {
	matches := botLinkPattern.FindAllString(text, -1)
	seen := map[string]bool{}
	out := make([]botDetectedLink, 0, len(matches))
	for _, match := range matches {
		link, ok := classifyBotLink(match)
		if !ok || seen[link.Link] {
			continue
		}
		seen[link.Link] = true
		out = append(out, link)
	}
	return out
}

func telegramAutoSaveChannel(cfg *config.Config, t config.TelegramConfig) *config.NotifyChannel {
	if cfg == nil {
		return nil
	}
	token := strings.TrimSpace(t.Token)
	for i := range cfg.Notify.Channels {
		ch := &cfg.Notify.Channels[i]
		if !strings.EqualFold(strings.TrimSpace(ch.Type), "telegram") || !ch.Enabled || !ch.TelegramBot {
			continue
		}
		if token == "" || strings.TrimSpace(ch.TelegramToken) == token {
			return ch
		}
	}
	return nil
}

func (s *Server) handleBotAutoSave(cfg *config.Config, channel config.NotifyChannel, text string) (string, bool) {
	if cfg == nil || !channel.AutoSaveEnabled {
		return "", false
	}
	links := extractBotLinks(text)
	if len(links) == 0 {
		return "", false
	}
	folder := strings.TrimSpace(cfg.Offline.BotSaveCid)
	if folder == "" {
		return "请先在设置 → 默认离线设置 → 存储位置中设置「机器人转存文件夹」", true
	}
	ag, err := s.ensureAgent()
	if err != nil {
		return "115 未登录或 Cookies 已失效，无法自动转存：" + err.Error(), true
	}
	offline := make([]string, 0, len(links))
	shares := make([]string, 0, len(links))
	for _, link := range links {
		if link.Kind == "115share" {
			shares = append(shares, link.Link)
		} else {
			offline = append(offline, link.Link)
		}
	}
	lines := make([]string, 0, 3)
	if len(offline) > 0 {
		added, err := ag.AddMagnetTasks(offline, folder, "")
		if err != nil {
			lines = append(lines, "离线任务添加失败："+err.Error())
		} else {
			lines = append(lines, fmt.Sprintf("已添加 %d 个离线任务", added))
		}
	}
	shareOK := 0
	for _, share := range shares {
		count, err := ag.ReceiveShare(share, folder)
		if err != nil {
			lines = append(lines, "115 分享转存失败："+err.Error())
			continue
		}
		shareOK += count
	}
	if len(shares) > 0 && shareOK > 0 {
		lines = append(lines, fmt.Sprintf("已转存 %d 个 115 分享文件", shareOK))
	}
	if len(lines) == 0 {
		lines = append(lines, "没有可执行的转存操作")
	}
	logLine := fmt.Sprintf("[bot] auto-save channel=%s folder=%s offline=%d shares=%d", channel.Name, folder, len(offline), len(shares))
	if len(lines) > 0 {
		logLine += " result=" + strings.Join(lines, "；")
	}
	log.Printf("%s", logLine)
	return "自动转存结果：\n" + strings.Join(lines, "\n"), true
}
