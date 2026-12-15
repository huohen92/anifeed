package webui

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	qrcode "github.com/skip2/go-qrcode"
)

const wecomBotQRGenerateURL = "https://work.weixin.qq.com/ai/qc/generate"
const wecomBotQRPollURL = "https://work.weixin.qq.com/ai/qc/query_result"

type wecomBotQRInfo struct {
	SCode     string
	AuthURL   string
	ExpiresAt time.Time
}

func wecomBotQRPlatform() int {
	switch runtime.GOOS {
	case "darwin":
		return 1
	case "windows":
		return 2
	default:
		return 3
	}
}

func wecomBotQRClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func wecomBotQRJSON(client *http.Client, rawURL string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("企业微信二维码服务返回 HTTP %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return nil, err
	}
	return body, nil
}

func wecomBotQRString(value any) string {
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}
	return ""
}

func (s *Server) handleWeComBotQRStart(w http.ResponseWriter, r *http.Request) {
	var ignored struct{}
	if err := decodeJSON(w, r, &ignored); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	target, err := url.Parse(wecomBotQRGenerateURL)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	query := target.Query()
	query.Set("source", "anifeed")
	query.Set("plat", fmt.Sprintf("%d", wecomBotQRPlatform()))
	target.RawQuery = query.Encode()
	body, err := wecomBotQRJSON(wecomBotQRClient(), target.String())
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, "获取企业微信机器人二维码失败: "+err.Error())
		return
	}
	data, _ := body["data"].(map[string]any)
	scode := wecomBotQRString(data["scode"])
	authURL := wecomBotQRString(data["auth_url"])
	parsed, parseErr := url.Parse(authURL)
	if scode == "" || parseErr != nil || parsed.Scheme != "https" || parsed.Hostname() != "work.weixin.qq.com" {
		writeAPIError(w, http.StatusBadGateway, "企业微信二维码服务返回数据无效")
		return
	}
	png, err := qrcode.Encode(authURL, qrcode.Medium, 320)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "生成二维码图片失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"scode":         scode,
		"url":           authURL,
		"image":         "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
		"expires_in":    300,
		"poll_interval": 3,
	})
}

func (s *Server) handleWeComBotQRPoll(w http.ResponseWriter, r *http.Request) {
	scode := strings.TrimSpace(r.URL.Query().Get("scode"))
	if scode == "" {
		writeAPIError(w, http.StatusBadRequest, "缺少二维码会话参数")
		return
	}
	target, err := url.Parse(wecomBotQRPollURL)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	query := target.Query()
	query.Set("scode", scode)
	target.RawQuery = query.Encode()
	body, err := wecomBotQRJSON(wecomBotQRClient(), target.String())
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, "查询企业微信机器人二维码失败: "+err.Error())
		return
	}
	data, _ := body["data"].(map[string]any)
	state := strings.ToLower(wecomBotQRString(data["status"]))
	switch state {
	case "success":
		info, _ := data["bot_info"].(map[string]any)
		botID := wecomBotQRString(info["botid"])
		secret := wecomBotQRString(info["secret"])
		if botID == "" || secret == "" {
			writeAPIError(w, http.StatusBadGateway, "企业微信扫码结果缺少机器人凭据")
			return
		}
		if strings.EqualFold(r.URL.Query().Get("mode"), "fill") {
			writeJSON(w, http.StatusOK, map[string]any{"status": "success", "bot_id": botID, "secret": secret})
			return
		}
		channel, channels, created, err := s.addWeComBotChannel(botID, secret)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "success", "channel": channel, "channels": channels, "created": created})
	case "expired", "timeout":
		writeJSON(w, http.StatusOK, map[string]any{"status": "expired"})
	case "fail", "failed", "error":
		writeJSON(w, http.StatusOK, map[string]any{"status": "failed"})
	default:
		writeJSON(w, http.StatusOK, map[string]any{"status": "waiting"})
	}
}

func (s *Server) addWeComBotChannel(botID, secret string) (EditableNotifyChannel, []EditableNotifyChannel, bool, error) {
	resp, err := s.loadEditable()
	if err != nil {
		return EditableNotifyChannel{}, nil, false, err
	}
	for _, ch := range resp.Config.Notify.Channels {
		if strings.EqualFold(strings.TrimSpace(ch.Type), "wecom_ws") && strings.TrimSpace(ch.WeComBotID) == strings.TrimSpace(botID) {
			return ch, resp.Config.Notify.Channels, false, nil
		}
	}
	channel := EditableNotifyChannel{
		ID:               fmt.Sprintf("ch_%d", time.Now().UnixNano()),
		Name:             "企业微信智能机器人",
		Enabled:          true,
		Type:             "wecom_ws",
		Content:          config.DefaultNotifyContent(),
		Events:           config.DefaultNotifyEvents(),
		IdleDays:         7,
		Template:         config.DefaultNotifyTemplateForType("wecom_ws"),
		TemplateWebhook:  config.DefaultNotifyTemplateForType("webhook"),
		TemplateWeCom:    config.DefaultNotifyTemplateForType("wecom"),
		TemplateTelegram: config.DefaultNotifyTemplateForType("telegram"),
		TemplateWeComApp: config.DefaultNotifyTemplateForType("wecom_app"),
		EmojiEnabled:     true,
		WeComUseAI:       true,
		WeComBotID:       strings.TrimSpace(botID),
		WeComBotSecret:   strings.TrimSpace(secret),
		WeComBotWSURL:    defaultWeComBotWSURL,
	}
	resp.Config.Notify.Channels = append(resp.Config.Notify.Channels, channel)
	saved, err := s.saveEditable(&resp.Config)
	if err != nil {
		return EditableNotifyChannel{}, nil, false, err
	}
	for _, ch := range saved.Config.Notify.Channels {
		if ch.ID == channel.ID {
			return ch, saved.Config.Notify.Channels, true, nil
		}
	}
	return channel, saved.Config.Notify.Channels, true, nil
}
