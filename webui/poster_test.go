package webui

import (
	"bytes"
	"image/png"
	"testing"
)

func TestProjectLogoPosterSize(t *testing.T) {
	data, err := assetsFS.ReadFile("assets/logo-poster.png")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 400 || cfg.Height != 566 {
		t.Fatalf("poster is %dx%d, want 400x566", cfg.Width, cfg.Height)
	}
}
