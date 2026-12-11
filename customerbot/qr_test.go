package customerbot

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

func TestRenderQREncodesFixedSizePNG(t *testing.T) {
	for _, content := range []string{"https://panel.example.invalid/sub/opaque-token", strings.Repeat("x", maxQRInputBytes)} {
		data, err := RenderQR(content)
		if err != nil {
			t.Fatal(err)
		}
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width != 320 || config.Height != 320 {
			t.Fatalf("expected 320x320 PNG, got %+v: %v", config, err)
		}
	}
}

func TestRenderQRBoundsBytesBeforeEncoding(t *testing.T) {
	for _, test := range []struct {
		content string
		want    string
	}{
		{"", "empty qr content"},
		{strings.Repeat("x", maxQRInputBytes+1), "qr content too long"},
		{strings.Repeat("é", maxQRInputBytes/2+1), "qr content too long"},
	} {
		data, err := RenderQR(test.content)
		if data != nil || err == nil || err.Error() != test.want {
			t.Fatalf("invalid QR input (%d bytes) encoded or got %v, want %q", len(test.content), err, test.want)
		}
	}
}
