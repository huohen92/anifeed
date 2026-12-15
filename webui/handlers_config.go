package webui

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type configPayload struct {
	Config EditableConfig `json:"config"`
}

type rawConfigPayload struct {
	Content string `json:"content"`
}

func (s *Server) handleGetConfig(w http.ResponseWriter, _ *http.Request) {
	resp, err := s.loadEditable()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handlePutConfig(w http.ResponseWriter, r *http.Request) {
	var payload configPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		writeAPIError(w, http.StatusBadRequest, "配置格式错误: "+err.Error())
		return
	}
	resp, err := s.saveEditable(&payload.Config)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetRawConfig(w http.ResponseWriter, _ *http.Request) {
	content, err := s.rawConfig()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"path":    s.ConfigPath(),
		"content": content,
	})
}

func (s *Server) handlePutRawConfig(w http.ResponseWriter, r *http.Request) {
	var payload rawConfigPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	if strings.TrimSpace(payload.Content) == "" {
		writeAPIError(w, http.StatusBadRequest, "配置内容不能为空")
		return
	}
	if err := s.saveRawConfig(payload.Content); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := s.loadEditable()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetFeeds(w http.ResponseWriter, _ *http.Request) {
	resp, err := s.loadEditable()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"feeds": resp.Config.RSS,
		"meta":  resp.Meta,
	})
}

func (s *Server) handleSaveNotifyChannel(w http.ResponseWriter, r *http.Request) {
	var ch EditableNotifyChannel
	if err := decodeJSON(w, r, &ch); err != nil {
		writeAPIError(w, http.StatusBadRequest, "渠道配置格式错误: "+err.Error())
		return
	}
	ch.ID = strings.TrimSpace(ch.ID)
	ch.Name = strings.TrimSpace(ch.Name)
	if ch.ID == "" {
		ch.ID = fmt.Sprintf("ch_%d", time.Now().UnixNano())
	}
	if ch.Name == "" {
		ch.Name = "未命名渠道"
	}
	resp, err := s.loadEditable()
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	found := -1
	for i := range resp.Config.Notify.Channels {
		if resp.Config.Notify.Channels[i].ID == ch.ID {
			found = i
			if oldType := strings.TrimSpace(resp.Config.Notify.Channels[i].Type); oldType != "" && !strings.EqualFold(oldType, strings.TrimSpace(ch.Type)) {
				writeAPIError(w, http.StatusBadRequest, "通知渠道类型创建后不可修改")
				return
			}
			break
		}
	}
	if found >= 0 {
		ch.Type = resp.Config.Notify.Channels[found].Type
		resp.Config.Notify.Channels[found] = ch
	} else {
		resp.Config.Notify.Channels = append(resp.Config.Notify.Channels, ch)
	}
	saved, err := s.saveEditable(&resp.Config)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, item := range saved.Config.Notify.Channels {
		if item.ID == ch.ID {
			ch = item
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"channel": ch, "channels": saved.Config.Notify.Channels})
}
