package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAIModelsAndConnection(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "gpt-4o-mini"}, {"id": "gpt-4o"}}})
		case "/v1/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "OK"}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	s := &Server{}
	body := strings.NewReader(`{"base_url":"` + server.URL + `/v1/chat/completions","api_key":"test-key"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/ai/models", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.handleAIModels(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("models status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("auth=%q", gotAuth)
	}
	var models struct {
		Models []string `json:"models"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &models); err != nil {
		t.Fatal(err)
	}
	if len(models.Models) != 2 || models.Models[0] != "gpt-4o" {
		t.Fatalf("models=%v", models.Models)
	}

	latency, reply, err := s.testAIConnection(context.Background(), aiProbeRequest{BaseURL: server.URL + "/v1", APIKey: "test-key", Model: "gpt-4o-mini"})
	if err != nil {
		t.Fatal(err)
	}
	if latency < 0 || reply != "OK" {
		t.Fatalf("latency=%d reply=%q", latency, reply)
	}
}
