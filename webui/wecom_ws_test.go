package webui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/huohen92/anifeed/config"
	"golang.org/x/net/websocket"
)

func TestWeComBotWebSocketPush(t *testing.T) {
	var gotAuth, gotMsg wecomWSFrame
	server := httptest.NewServer(websocket.Handler(func(ws *websocket.Conn) {
		_ = websocket.JSON.Receive(ws, &gotAuth)
		_ = websocket.JSON.Send(ws, wecomWSFrame{Headers: map[string]string{"req_id": gotAuth.Headers["req_id"]}})
		_ = websocket.JSON.Receive(ws, &gotMsg)
		_ = websocket.JSON.Send(ws, wecomWSFrame{Headers: map[string]string{"req_id": gotMsg.Headers["req_id"]}})
	}))
	defer server.Close()
	ch := config.NotifyChannel{
		Type: "wecom_ws", WeComBotID: "bot-id", WeComBotSecret: "bot-secret",
		WeComBotChatIDs: []string{"user-1"}, WeComBotWSURL: "ws" + strings.TrimPrefix(server.URL, "http"),
	}
	s := New(&config.Config{}, nil)
	if err := s.sendWeComBotText(ch, "hello"); err != nil {
		t.Fatal(err)
	}
	if gotAuth.Cmd != "aibot_subscribe" || gotAuth.Body == nil {
		t.Fatalf("unexpected auth frame: %+v", gotAuth)
	}
	if gotMsg.Cmd != "aibot_send_msg" {
		t.Fatalf("unexpected message frame: %+v", gotMsg)
	}
}
