package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/huohen92/anifeed/config"
)

func (s *Server) telegramSendPhoto(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64, caption string, keyboard [][]telegramButton) error {
	data, err := readEmbeddedAsset("logo-poster.png")
	if err != nil {
		return err
	}
	if len([]rune(caption)) > 1024 {
		caption = string([]rune(caption)[:1020]) + "\n…"
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("chat_id", strconv.FormatInt(chatID, 10))
	_ = writer.WriteField("caption", caption)
	_ = writer.WriteField("disable_web_page_preview", "true")
	if len(keyboard) > 0 {
		raw, _ := json.Marshal(telegramReplyMarkup{InlineKeyboard: keyboard})
		_ = writer.WriteField("reply_markup", string(raw))
	}
	part, err := writer.CreateFormFile("photo", "logo-poster.png")
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	api := strings.TrimRight(strings.TrimSpace(t.API), "/")
	if api == "" {
		api = "https://api.telegram.org"
	}
	endpoint := api + "/bot" + t.Token + "/sendPhoto"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	client := s.telegramHTTPClient(cfg, 20*time.Second, api)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var envelope telegramAPIResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("Telegram 图片接口返回格式错误")
	}
	if !envelope.OK {
		return fmt.Errorf("Telegram: %s", envelope.Description)
	}
	return nil
}

func (s *Server) telegramSendStatus(ctx context.Context, cfg *config.Config, t config.TelegramConfig, chatID int64) {
	text := s.telegramStatusText(cfg)
	keyboard := [][]telegramButton{
		{{Text: "运行全部", CallbackData: "runall"}, {Text: "订阅列表", CallbackData: "feeds"}},
		{{Text: "最近日志", CallbackData: "logs:20"}, {Text: "刷新", CallbackData: "status"}},
	}
	if err := s.telegramSendPhoto(ctx, cfg, t, chatID, text, keyboard); err != nil {
		_ = s.telegramSend(ctx, cfg, t, chatID, text, keyboard)
	}
}

func (s *Server) telegramReplyCallback(ctx context.Context, cfg *config.Config, t config.TelegramConfig, callback telegramCallback, text string, keyboard [][]telegramButton) {
	if callback.Message != nil {
		payload := map[string]any{
			"chat_id": callback.Message.Chat.ID, "message_id": callback.Message.MessageID,
			"disable_web_page_preview": true,
		}
		method := "editMessageText"
		if len(callback.Message.Photo) > 0 {
			method = "editMessageCaption"
			payload["caption"] = text
		} else {
			payload["text"] = text
		}
		if len(keyboard) > 0 {
			payload["reply_markup"] = telegramReplyMarkup{InlineKeyboard: keyboard}
		}
		if err := s.telegramCall(ctx, cfg, t.API, t.Token, method, payload, nil, 12*time.Second); err == nil {
			return
		}
	}
	chatID := callback.From.ID
	if callback.Message != nil {
		chatID = callback.Message.Chat.ID
	}
	_ = s.telegramSend(ctx, cfg, t, chatID, text, keyboard)
}

func readEmbeddedAsset(name string) ([]byte, error) {
	return assetsFS.ReadFile("assets/" + strings.TrimPrefix(name, "assets/"))
}
