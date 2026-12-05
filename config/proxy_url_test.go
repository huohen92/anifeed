package config

import "testing"

func TestProxyConfigURL(t *testing.T) {
	proxy := ProxyConfig{Enabled: true, Type: "socks5", HTTP: "127.0.0.1:1080", Username: "user", Password: "p@ss"}
	if got, want := proxy.URL(), "socks5://user:p%40ss@127.0.0.1:1080"; got != want {
		t.Fatalf("URL() = %q, want %q", got, want)
	}
	proxy.Enabled = false
	if got := proxy.URL(); got != "" {
		t.Fatalf("disabled URL() = %q", got)
	}
	proxy = ProxyConfig{Enabled: true, HTTP: "http://127.0.0.1:10809"}
	if got, want := proxy.URL(), "http://127.0.0.1:10809"; got != want {
		t.Fatalf("URL() = %q, want %q", got, want)
	}
}
