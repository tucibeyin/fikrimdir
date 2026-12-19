package wallet

import (
	"bytes"
	"testing"
)

func webmDemo(n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0x1a, 0x45, 0xdf, 0xa3})
	copy(b[24:], "webm")
	return b
}

func TestVisualMIME(t *testing.T) {
	webp := append([]byte("RIFF\x00\x00\x00\x00WEBP"), make([]byte, 20)...)
	cases := map[string][]byte{
		"image/webp": webp,
		"image/jpeg": {0xff, 0xd8, 0xff, 0xe0, 0},
		"image/png":  []byte("\x89PNG\r\n\x1a\n0000"),
		"image/gif":  []byte("GIF89a0000"),
		"video/webm": webmDemo(80),
	}
	for want, b := range cases {
		if got := VisualMIME(b); got != want {
			t.Errorf("%s için %q", want, got)
		}
		if CheckVisual(b) != nil {
			t.Errorf("%s reddedildi", want)
		}
	}
	for name, b := range map[string][]byte{
		"svg":      []byte(`<svg onload="x()"></svg>`),
		"html":     []byte("<html>"),
		"mp4":      append([]byte{0, 0, 0, 0x18}, []byte("ftypmp42")...),
		"mkv":      append([]byte{0x1a, 0x45, 0xdf, 0xa3}, bytes.Repeat([]byte{1}, 60)...), // webm değil, Matroska
		"wav-ses":  wavDemo(60),
		"rastgele": bytes.Repeat([]byte{9}, 100),
	} {
		if CheckVisual(b) == nil {
			t.Errorf("%s kabul edildi", name)
		}
	}
	if CheckVisual(nil) != nil {
		t.Error("boş görsel reddedildi")
	}
}
