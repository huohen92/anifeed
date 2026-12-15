package webui

import "testing"

func TestAddWeComBotChannelFromQR(t *testing.T) {
	s, _ := newTestServerWith(t, nil)
	ch, channels, created, err := s.addWeComBotChannel("bot-qr", "secret-qr")
	if err != nil {
		t.Fatal(err)
	}
	if !created || ch.Type != "wecom_ws" || ch.WeComBotID != "bot-qr" || ch.WeComBotSecret != "secret-qr" {
		t.Fatalf("unexpected channel: %+v created=%v", ch, created)
	}
	if len(channels) == 0 {
		t.Fatal("channel not added")
	}
	again, _, createdAgain, err := s.addWeComBotChannel("bot-qr", "secret-qr")
	if err != nil {
		t.Fatal(err)
	}
	if createdAgain || again.ID != ch.ID {
		t.Fatalf("duplicate QR channel created: %+v", again)
	}
}
