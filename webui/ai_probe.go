package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

type aiProbeRequest struct {
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
	Model   string `json:"model"`
}

func normalizeAIBase(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	base = strings.TrimSuffix(base, "/chat/completions")
	base = strings.TrimSuffix(base, "/models")
	return base
}

func (s *Server) handleAIModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req aiProbeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	base := normalizeAIBase(req.BaseURL)
	if base == "" {
		writeAPIError(w, http.StatusBadRequest, "请填写 API 地址")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "API 地址无效: "+err.Error())
		return
	}
	if strings.TrimSpace(req.APIKey) != "" {
		httpReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(req.APIKey))
	}
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(httpReq)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, "获取模型失败: "+err.Error())
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		writeAPIError(w, http.StatusBadGateway, fmt.Sprintf("获取模型失败: HTTP %d %s", resp.StatusCode, truncateUTF8(string(raw), 260)))
		return
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		writeAPIError(w, http.StatusBadGateway, "模型列表格式无效")
		return
	}
	models := make([]string, 0, len(payload.Data))
	for _, item := range payload.Data {
		if id := strings.TrimSpace(item.ID); id != "" {
			models = append(models, id)
		}
	}
	sort.Strings(models)
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
}

func (s *Server) testAIConnection(ctx context.Context, req aiProbeRequest) (int64, string, error) {
	base := normalizeAIBase(req.BaseURL)
	if base == "" {
		return 0, "", fmt.Errorf("请填写 API 地址")
	}
	if strings.TrimSpace(req.APIKey) == "" {
		return 0, "", fmt.Errorf("请填写 API Key")
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		return 0, "", fmt.Errorf("请填写模型名称")
	}
	body := map[string]any{
		"model":       model,
		"messages":    []map[string]string{{"role": "user", "content": "只回复 OK"}},
		"max_tokens":  8,
		"temperature": 0,
	}
	data, _ := json.Marshal(body)
	start := time.Now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return 0, "", fmt.Errorf("API 地址无效: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(req.APIKey))
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(httpReq)
	if err != nil {
		return time.Since(start).Milliseconds(), "", fmt.Errorf("连接失败: %w", err)
	}
	defer resp.Body.Close()
	latency := time.Since(start).Milliseconds()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return latency, "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncateUTF8(string(raw), 260))
	}
	var parsed aiAPIResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return latency, "", fmt.Errorf("返回格式无效")
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return latency, "", fmt.Errorf("接口错误: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return latency, "", fmt.Errorf("接口没有返回内容")
	}
	return latency, parsed.Choices[0].Message.Content, nil
}

func (s *Server) handleAITest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req aiProbeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	latency, reply, err := s.testAIConnection(ctx, req)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "latency_ms": latency, "reply": strings.TrimSpace(reply), "model": strings.TrimSpace(req.Model)})
}
