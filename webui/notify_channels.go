package webui

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/request"
)

func channelTemplate(ch config.NotifyChannel) string {
	switch strings.ToLower(strings.TrimSpace(ch.Type)) {
	case "telegram":
		if strings.TrimSpace(ch.TemplateTelegram) != "" {
			return ch.TemplateTelegram
		}
	case "wecom":
		if strings.TrimSpace(ch.TemplateWeCom) != "" {
			return ch.TemplateWeCom
		}
	case "wecom_app":
		if strings.TrimSpace(ch.TemplateWeComApp) != "" {
			return ch.TemplateWeComApp
		}
	case "wecom_ws":
		if value := strings.TrimSpace(ch.TemplateWeCom); value != "" && !config.IsDefaultNotifyTemplate(value) {
			return value
		}
		return config.DefaultNotifyTemplateForType("wecom_ws")
	default:
		if strings.TrimSpace(ch.TemplateWebhook) != "" {
			return ch.TemplateWebhook
		}
	}
	if strings.TrimSpace(ch.Template) != "" {
		if config.IsDefaultNotifyTemplate(ch.Template) {
			return config.DefaultNotifyTemplateForType(ch.Type)
		}
		return ch.Template
	}
	return config.DefaultNotifyTemplateForType(ch.Type)
}

func channelNotifyConfig(ch config.NotifyChannel) config.NotifyConfig {
	return config.NotifyConfigForChannel(ch)
}

func channelEventEnabled(ch config.NotifyChannel, event string) bool {
	for _, value := range ch.Events {
		if value == event {
			return true
		}
	}
	return false
}

func channelSendable(ch config.NotifyChannel) bool {
	channelType := strings.ToLower(strings.TrimSpace(ch.Type))
	if channelType == "trigger" {
		// Trigger webhooks are sent once through Notify.Trigger. The channel
		// record only holds its configuration; it is not a second destination.
		return false
	}
	if (channelType == "generic" || channelType == "wecom") && strings.TrimSpace(ch.Webhook) == "" {
		return false
	}
	return true
}

func (s *Server) sendChannelText(cfg *config.Config, ch config.NotifyChannel, text string) error {
	if !channelSendable(ch) {
		return nil
	}
	err := s.sendChannelTextRaw(cfg, ch, text)
	if err != nil {
		log.Printf("[notify] 通知发送失败 channel=%s type=%s: %v", ch.Name, ch.Type, err)
	} else {
		log.Printf("[notify] 通知已发送 channel=%s type=%s", ch.Name, ch.Type)
	}
	return err
}

func (s *Server) sendChannelTextRaw(cfg *config.Config, ch config.NotifyChannel, text string) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	channelType := strings.ToLower(strings.TrimSpace(ch.Type))
	if channelType == "trigger" {
		return nil
	}
	if channelType == "wecom_app" {
		return s.sendWeComAppText(ch, text)
	}
	if channelType == "wecom_ws" {
		return s.sendWeComBotText(ch, text)
	}
	if channelType == "telegram" {
		token := strings.TrimSpace(ch.TelegramToken)
		if token == "" || len(ch.TelegramChatIDs) == 0 {
			return fmt.Errorf("Telegram 渠道未配置 Token 或 Chat ID")
		}
		api := strings.TrimSpace(ch.TelegramAPI)
		if api == "" {
			api = "https://api.telegram.org"
		}
		var firstErr error
		for _, chatID := range ch.TelegramChatIDs {
			chatID = strings.TrimSpace(chatID)
			if chatID == "" {
				continue
			}
			err := s.telegramCall(context.Background(), cfg, api, token, "sendMessage", map[string]any{
				"chat_id": chatID, "text": text, "disable_web_page_preview": true,
			}, nil, 15*time.Second)
			if err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}
	return postRawNotification(config.NotifyConfig{Type: ch.Type, Webhook: ch.Webhook}, text)
}

func (s *Server) sendWeComAppText(ch config.NotifyChannel, text string) error {
	corpID := strings.TrimSpace(ch.WeComAppCorpID)
	secret := strings.TrimSpace(ch.WeComAppSecret)
	agentID, err := strconv.Atoi(strings.TrimSpace(ch.WeComAppAgentID))
	if corpID == "" || secret == "" || err != nil {
		return fmt.Errorf("企业微信应用未配置 CorpID、Secret 或 AgentID")
	}
	base := strings.TrimRight(strings.TrimSpace(ch.WeComAppBaseURL), "/")
	if base == "" {
		base = "https://qyapi.weixin.qq.com"
	}
	if !strings.HasSuffix(base, "/cgi-bin") {
		base += "/cgi-bin"
	}
	client := &http.Client{Timeout: 12 * time.Second}
	tokenURL := base + "/gettoken?corpid=" + url.QueryEscape(corpID) + "&corpsecret=" + url.QueryEscape(secret)
	resp, err := client.Get(tokenURL)
	if err != nil {
		return fmt.Errorf("企业微信获取 access_token 失败: %w", err)
	}
	defer resp.Body.Close()
	var tokenResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Token   string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&tokenResp); err != nil {
		return fmt.Errorf("企业微信 access_token 返回格式错误: %w", err)
	}
	if tokenResp.ErrCode != 0 || tokenResp.Token == "" {
		return fmt.Errorf("企业微信 access_token 失败 %d: %s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}
	toUser := strings.TrimSpace(ch.WeComAppToUser)
	if toUser == "" {
		toUser = "@all"
	}
	payload := map[string]any{
		"touser": toUser, "msgtype": "text", "agentid": agentID,
		"text": map[string]string{"content": text},
	}
	body, _ := json.Marshal(payload)
	sendURL := base + "/message/send?access_token=" + url.QueryEscape(tokenResp.Token)
	req, err := http.NewRequest(http.MethodPost, sendURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp2, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("企业微信应用发送失败: %w", err)
	}
	defer resp2.Body.Close()
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp2.Body, 1<<20)).Decode(&result); err != nil {
		return fmt.Errorf("企业微信应用返回格式错误: %w", err)
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("企业微信应用发送失败 %d: %s", result.ErrCode, result.ErrMsg)
	}
	return nil
}

func (s *Server) sendChannelMessage(cfg *config.Config, ch config.NotifyChannel, text string) {
	_ = s.sendChannelText(cfg, ch, text)
}

const projectLogoPosterURL = "https://anifeed.dpdns.org/logo-poster.png?v=400x566"

func stripPosterLine(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, "🖼️ 海报:") || strings.Contains(trimmed, "🖼️ 海报：") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func posterImageBytes(poster string) ([]byte, error) {
	poster = strings.TrimSpace(poster)
	if poster == "" {
		return assetsFS.ReadFile("assets/logo-poster.png")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(poster)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			data, readErr := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
			if readErr == nil && len(data) > 0 {
				return data, nil
			}
		}
	}
	return assetsFS.ReadFile("assets/logo-poster.png")
}

const projectHomeURL = "https://anifeed.dpdns.org/"

func splitNewsText(text string) (string, string) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	clean := make([]string, 0, len(lines))
	for _, line := range lines {
		if value := strings.TrimSpace(line); value != "" {
			clean = append(clean, value)
		}
	}
	if len(clean) == 0 {
		return "AniFeed 通知", ""
	}
	title := truncateUTF8(clean[0], 120)
	desc := truncateUTF8(strings.Join(clean[1:], "\n"), 500)
	if desc == "" {
		desc = title
	}
	return title, desc
}

func postWeComNews(webhook, title, description, picURL string) error {
	body, err := json.Marshal(map[string]any{
		"msgtype": "news",
		"news": map[string]any{"articles": []map[string]string{{
			"title": title, "description": description, "url": projectHomeURL, "picurl": picURL,
		}}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AniFeed-wecom/1.0")
	client := request.NewIPv4Client(15 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("企业微信图文 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("企业微信图文返回格式错误: %w", err)
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("企业微信图文返回错误 %d: %s", result.ErrCode, result.ErrMsg)
	}
	return nil
}

func sendWeComAppNews(ch config.NotifyChannel, title, description, picURL string) error {
	base, token, client, err := wecomAppToken(ch)
	if err != nil {
		return err
	}
	agentID, err := strconv.Atoi(strings.TrimSpace(ch.WeComAppAgentID))
	if err != nil {
		return fmt.Errorf("企业微信应用 AgentID 无效")
	}
	toUser := strings.TrimSpace(ch.WeComAppToUser)
	if toUser == "" {
		toUser = "@all"
	}
	payload := map[string]any{
		"touser": toUser, "msgtype": "news", "agentid": agentID,
		"news": map[string]any{"articles": []map[string]string{{
			"title": title, "description": description, "url": projectHomeURL, "picurl": picURL,
		}}},
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, base+"/message/send?access_token="+url.QueryEscape(token), bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return err
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("企业微信应用图文发送失败 %d: %s", result.ErrCode, result.ErrMsg)
	}
	return nil
}

func postWeComImage(webhook string, data []byte) error {
	sum := md5.Sum(data)
	payload := map[string]any{
		"msgtype": "image",
		"image": map[string]string{
			"base64": base64.StdEncoding.EncodeToString(data),
			"md5":    fmt.Sprintf("%x", sum),
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AniFeed-wecom/1.0")
	client := request.NewIPv4Client(15 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("企业微信图片 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return fmt.Errorf("企业微信图片返回格式错误: %w", err)
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("企业微信图片返回错误 %d: %s", result.ErrCode, result.ErrMsg)
	}
	return nil
}

func wecomAppToken(ch config.NotifyChannel) (string, string, *http.Client, error) {
	corpID := strings.TrimSpace(ch.WeComAppCorpID)
	secret := strings.TrimSpace(ch.WeComAppSecret)
	if corpID == "" || secret == "" {
		return "", "", nil, fmt.Errorf("企业微信应用未配置 CorpID 或 Secret")
	}
	base := strings.TrimRight(strings.TrimSpace(ch.WeComAppBaseURL), "/")
	if base == "" {
		base = "https://qyapi.weixin.qq.com"
	}
	if !strings.HasSuffix(base, "/cgi-bin") {
		base += "/cgi-bin"
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(base + "/gettoken?corpid=" + url.QueryEscape(corpID) + "&corpsecret=" + url.QueryEscape(secret))
	if err != nil {
		return "", "", nil, fmt.Errorf("企业微信获取 access_token 失败: %w", err)
	}
	defer resp.Body.Close()
	var tokenResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Token   string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&tokenResp); err != nil {
		return "", "", nil, fmt.Errorf("企业微信 access_token 返回格式错误: %w", err)
	}
	if tokenResp.ErrCode != 0 || tokenResp.Token == "" {
		return "", "", nil, fmt.Errorf("企业微信 access_token 失败 %d: %s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}
	return base, tokenResp.Token, client, nil
}

func sendWeComAppImage(ch config.NotifyChannel, data []byte) error {
	base, token, client, err := wecomAppToken(ch)
	if err != nil {
		return err
	}
	agentID, err := strconv.Atoi(strings.TrimSpace(ch.WeComAppAgentID))
	if err != nil {
		return fmt.Errorf("企业微信应用 AgentID 无效")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("media", "poster.png")
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	uploadURL := base + "/media/upload?access_token=" + url.QueryEscape(token) + "&type=image"
	req, err := http.NewRequest(http.MethodPost, uploadURL, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("企业微信应用中转图片失败: %w", err)
	}
	defer resp.Body.Close()
	var upload struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		MediaID string `json:"media_id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&upload); err != nil {
		return fmt.Errorf("企业微信应用图片上传返回格式错误: %w", err)
	}
	if upload.ErrCode != 0 || upload.MediaID == "" {
		return fmt.Errorf("企业微信应用图片上传失败 %d: %s", upload.ErrCode, upload.ErrMsg)
	}
	toUser := strings.TrimSpace(ch.WeComAppToUser)
	if toUser == "" {
		toUser = "@all"
	}
	payload := map[string]any{
		"touser": toUser, "msgtype": "image", "agentid": agentID,
		"image": map[string]string{"media_id": upload.MediaID},
	}
	raw, _ := json.Marshal(payload)
	sendReq, err := http.NewRequest(http.MethodPost, base+"/message/send?access_token="+url.QueryEscape(token), bytes.NewReader(raw))
	if err != nil {
		return err
	}
	sendReq.Header.Set("Content-Type", "application/json")
	sendResp, err := client.Do(sendReq)
	if err != nil {
		return fmt.Errorf("企业微信应用发送图片失败: %w", err)
	}
	defer sendResp.Body.Close()
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(sendResp.Body, 1<<20)).Decode(&result); err != nil {
		return fmt.Errorf("企业微信应用图片返回格式错误: %w", err)
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("企业微信应用图片发送失败 %d: %s", result.ErrCode, result.ErrMsg)
	}
	return nil
}

func (s *Server) sendChannelMessageWithPoster(cfg *config.Config, ch config.NotifyChannel, text, poster string) {
	poster = strings.TrimSpace(poster)
	channelType := strings.ToLower(strings.TrimSpace(ch.Type))
	if !channelSendable(ch) {
		return
	}
	hasPosterInText := strings.Contains(text, projectLogoPosterURL) || (poster != "" && strings.Contains(text, poster))
	if channelType == "wecom_ws" {
		s.sendChannelText(cfg, ch, stripPosterLine(text))
		return
	}
	if !ch.PosterEnabled && !hasPosterInText && channelType != "telegram" && channelType != "wecom" && channelType != "wecom_app" {
		s.sendChannelMessage(cfg, ch, text)
		return
	}
	if (channelType == "wecom" || channelType == "wecom_app") && strings.EqualFold(strings.TrimSpace(ch.WeComMode), "text") {
		s.sendChannelMessage(cfg, ch, text)
		return
	}
	caption := stripPosterLine(text)
	if caption == "" {
		caption = text
	}
	if channelType == "telegram" {
		if len([]rune(caption)) > 1020 {
			caption = string([]rune(caption)[:1020]) + "\n…"
		}
		ok := len(ch.TelegramChatIDs) > 0 && strings.TrimSpace(ch.TelegramToken) != ""
		if poster == "" {
			for _, chatID := range ch.TelegramChatIDs {
				id, parseErr := strconv.ParseInt(strings.TrimSpace(chatID), 10, 64)
				if parseErr != nil {
					continue
				}
				tg := config.TelegramConfig{API: ch.TelegramAPI, Token: ch.TelegramToken}
				if err := s.telegramSendPhoto(context.Background(), cfg, tg, id, caption, nil); err != nil {
					ok = false
				}
			}
		} else {
			for _, chatID := range ch.TelegramChatIDs {
				if err := s.telegramCall(context.Background(), cfg, ch.TelegramAPI, ch.TelegramToken, "sendPhoto", map[string]any{
					"chat_id": strings.TrimSpace(chatID), "photo": poster, "caption": caption, "disable_web_page_preview": true,
				}, nil, 20*time.Second); err != nil {
					ok = false
				}
			}
		}
		if ok {
			log.Printf("[notify] 通知已发送 channel=%s type=%s", ch.Name, ch.Type)
			return
		}
	}
	if channelType == "wecom" {
		picURL := poster
		if picURL == "" {
			picURL = projectLogoPosterURL
		}
		title, description := splitNewsText(caption)
		if postWeComNews(ch.Webhook, title, description, picURL) == nil {
			log.Printf("[notify] 通知已发送 channel=%s type=%s", ch.Name, ch.Type)
			return
		}
		data, err := posterImageBytes(poster)
		if err == nil && postWeComImage(ch.Webhook, data) == nil {
			s.sendChannelMessage(cfg, ch, caption)
			return
		}
	}
	if channelType == "wecom_app" {
		picURL := poster
		if picURL == "" {
			picURL = projectLogoPosterURL
		}
		title, description := splitNewsText(caption)
		if sendWeComAppNews(ch, title, description, picURL) == nil {
			log.Printf("[notify] 通知已发送 channel=%s type=%s", ch.Name, ch.Type)
			return
		}
		data, err := posterImageBytes(poster)
		if err == nil && sendWeComAppImage(ch, data) == nil {
			s.sendChannelMessage(cfg, ch, caption)
			return
		}
	}
	if poster == "" {
		poster = projectLogoPosterURL
	}
	if !strings.Contains(text, poster) {
		text += "\n🖼️ 海报: " + poster
	}
	s.sendChannelMessage(cfg, ch, text)
}
