package p115

import "testing"

func TestParse115ShareLink(t *testing.T) {
	tests := []struct {
		raw, code, password string
		ok                  bool
	}{
		{"https://115.com/s/swabc123?password=abcd", "swabc123", "abcd", true},
		{"https://115cdn.com/s/swxyz?pwd=1234", "swxyz", "1234", true},
		{"https://115.com/s/swabc123", "swabc123", "", true},
		{"https://example.com/s/swabc123?password=abcd", "", "", false},
		{"https://115.com/folder/123", "", "", false},
	}
	for _, tt := range tests {
		code, password, ok := Parse115ShareLink(tt.raw)
		if ok != tt.ok || code != tt.code || password != tt.password {
			t.Fatalf("%s => (%q,%q,%v), want (%q,%q,%v)", tt.raw, code, password, ok, tt.code, tt.password, tt.ok)
		}
	}
}

func TestParse115ShareSnapRaw(t *testing.T) {
	raw := []byte(`{"state":true,"error":"","errno":0,"data":{"userinfo":{"user_id":"90001371"},"shareinfo":{"snap_id":"1","share_title":"A-阿里郎","share_state":1,"receive_code":"s2e7","auto_renewal":0},"count":1,"list":[{"cid":"3584756725724481341","fid":"","n":"A-阿里郎","fc":0}]}}`)
	userID, fileIDs, title, err := parse115ShareSnap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if userID != "90001371" || title != "A-阿里郎" || len(fileIDs) != 1 || fileIDs[0] != "3584756725724481341" {
		t.Fatalf("parsed user=%q files=%v title=%q", userID, fileIDs, title)
	}
}
