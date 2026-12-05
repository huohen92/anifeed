package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyTestHandler(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer target.Close()
	s := &Server{}
	body := strings.NewReader(`{"url":"` + target.URL + `","proxy":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/proxy/test", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.handleProxyTest(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var result struct {
		OK        bool  `json:"ok"`
		LatencyMS int64 `json:"latency_ms"`
		Status    int   `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.OK || result.Status != http.StatusOK {
		t.Fatalf("result=%+v", result)
	}
}
