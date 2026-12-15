package webui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/huohen92/anifeed/config"
)

func (s *Server) handleTestNotify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel string `json:"channel"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	if err := s.sendTestNotificationForChannel(req.Channel); err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTestTriggerWebhook(w http.ResponseWriter, r *http.Request) {
	var ignored struct{}
	if err := decodeJSON(w, r, &ignored); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	if err := s.sendTriggerTest(); err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeComMenu(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel string `json:"channel"`
		Menu    string `json:"menu"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	cfg := s.configSnapshot()
	if cfg == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "配置未加载")
		return
	}
	var ch *config.NotifyChannel
	for i := range cfg.Notify.Channels {
		if cfg.Notify.Channels[i].ID == strings.TrimSpace(req.Channel) {
			ch = &cfg.Notify.Channels[i]
			break
		}
	}
	if ch == nil || !strings.EqualFold(strings.TrimSpace(ch.Type), "wecom_app") {
		writeAPIError(w, http.StatusBadRequest, "未找到对应企业微信应用渠道")
		return
	}
	menu := strings.TrimSpace(req.Menu)
	if menu == "" {
		menu = strings.TrimSpace(ch.WeComMenu)
	}
	if menu == "" {
		writeAPIError(w, http.StatusBadRequest, "自定义菜单不能为空")
		return
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(menu), &parsed); err != nil {
		writeAPIError(w, http.StatusBadRequest, "菜单不是合法 JSON: "+err.Error())
		return
	}
	buttons, ok := parsed["button"].([]any)
	if !ok || len(buttons) == 0 {
		writeAPIError(w, http.StatusBadRequest, "菜单 JSON 需要包含 button 数组")
		return
	}
	if len(buttons) > 3 {
		writeAPIError(w, http.StatusBadRequest, "企业微信自定义菜单最多支持 3 个一级菜单")
		return
	}
	for _, item := range buttons {
		if button, ok := item.(map[string]any); ok {
			if sub, ok := button["sub_button"].([]any); ok && len(sub) > 5 {
				writeAPIError(w, http.StatusBadRequest, "企业微信自定义菜单每个一级菜单最多支持 5 个子菜单")
				return
			}
		}
	}
	agentID, err := strconv.Atoi(strings.TrimSpace(ch.WeComAppAgentID))
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "企业微信应用 AgentID 无效")
		return
	}
	base, token, client, err := wecomAppToken(*ch)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	menuURL := base + "/menu/create?access_token=" + url.QueryEscape(token) + "&agentid=" + strconv.Itoa(agentID)
	httpReq, err := http.NewRequest(http.MethodPost, menuURL, strings.NewReader(menu))
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(httpReq)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, "同步企业微信菜单失败: "+err.Error())
		return
	}
	defer resp.Body.Close()
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		writeAPIError(w, http.StatusBadGateway, "企业微信菜单返回格式错误: "+err.Error())
		return
	}
	if result.ErrCode != 0 {
		writeAPIError(w, http.StatusBadGateway, "同步企业微信菜单失败 "+strconv.Itoa(result.ErrCode)+": "+result.ErrMsg)
		return
	}
	editable, err := s.loadEditable()
	if err == nil {
		for i := range editable.Config.Notify.Channels {
			if editable.Config.Notify.Channels[i].ID == ch.ID {
				editable.Config.Notify.Channels[i].WeComMenu = menu
				_, _ = s.saveEditable(&editable.Config)
				break
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "企业微信自定义菜单已同步"})
}
