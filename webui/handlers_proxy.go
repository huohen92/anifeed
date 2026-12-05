package webui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type proxyTestRequest struct {
	URL   string `json:"url"`
	Proxy string `json:"proxy"`
}

func (s *Server) handleProxyTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req proxyTestRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	target := strings.TrimSpace(req.URL)
	if target == "" {
		writeAPIError(w, http.StatusBadRequest, "请填写测试地址")
		return
	}
	if !strings.Contains(target, "://") {
		target = "https://" + target
	}
	if _, err := url.ParseRequestURI(target); err != nil {
		writeAPIError(w, http.StatusBadRequest, "测试地址无效")
		return
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if rawProxy := strings.TrimSpace(req.Proxy); rawProxy != "" {
		proxyURL, err := url.Parse(rawProxy)
		if err != nil || proxyURL.Host == "" {
			writeAPIError(w, http.StatusBadRequest, "代理地址无效")
			return
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	} else {
		transport.Proxy = nil
	}
	client := &http.Client{Transport: transport, Timeout: 15 * time.Second}
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "测试地址无效: "+err.Error())
		return
	}
	httpReq.Header.Set("User-Agent", "AniFeed/1.0 proxy-test")
	httpReq.Header.Set("Range", "bytes=0-1023")
	start := time.Now()
	resp, err := client.Do(httpReq)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "latency_ms": latency, "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, 2048)
	result := map[string]any{
		"ok":         resp.StatusCode >= 200 && resp.StatusCode < 400,
		"latency_ms": latency,
		"status":     resp.StatusCode,
	}
	if resp.StatusCode >= 400 {
		result["error"] = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	writeJSON(w, http.StatusOK, result)
}
