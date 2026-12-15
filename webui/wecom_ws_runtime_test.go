package webui

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/huohen92/anifeed/config"
	"golang.org/x/net/websocket"
)

func TestWeComBotRuntimeCommandReply(t *testing.T) {
	replied := make(chan wecomWSFrame, 1)
	server := httptest.NewServer(websocket.Handler(func(ws *websocket.Conn) {
		var auth wecomWSFrame
		if err := websocket.JSON.Receive(ws, &auth); err != nil {
			return
		}
		_ = websocket.JSON.Send(ws, wecomWSFrame{Headers: map[string]string{"req_id": auth.Headers["req_id"]}})
		_ = websocket.JSON.Send(ws, wecomWSFrame{
			Cmd: "aibot_msg_callback", Headers: map[string]string{"req_id": "callback-1"},
			Body: map[string]any{"msgtype": "text", "from": map[string]any{"userid": "user-1"}, "text": map[string]any{"content": "/id"}},
		})
		var reply wecomWSFrame
		if err := websocket.JSON.Receive(ws, &reply); err == nil {
			replied <- reply
			_ = websocket.JSON.Send(ws, wecomWSFrame{Headers: map[string]string{"req_id": "callback-1"}})
		}
		<-time.After(50 * time.Millisecond)
	}))
	defer server.Close()
	cfg := &config.Config{}
	ch := config.NotifyChannel{Type: "wecom_ws", WeComBotID: "bot", WeComBotSecret: "secret", WeComBotWSURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	s := New(cfg, nil)
	rt := &wecomBotRuntime{id: ch.ID, channel: ch, pending: make(map[string]chan wecomWSFrame)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.runWeComBotSession(ctx, rt)
	select {
	case reply := <-replied:
		if reply.Cmd != "aibot_respond_msg" || reply.Headers["req_id"] != "callback-1" {
			t.Fatalf("unexpected reply frame: %+v", reply)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for command reply")
	}
}
