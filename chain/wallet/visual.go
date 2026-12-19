package wallet

import (
	"bytes"
	"errors"
)

// Görsel alanı (≤ 1 MiB, zincir biçime bakmaz) cüzdan düzeyinde şunları taşıyabilir:
//   - tek bir görüntü: WebP (önerilen), JPEG, PNG, GIF;
//   - ≈15 saniyelik kısa bir klip: WebM (VP9 veya AV1 + Opus; 1 MiB ≈ 550 kbps ile 15 sn).
//
// SVG ve diğer betik taşıyabilen biçimler kasıtlıca yoktur.

// VisualMIME, görsel alanındaki baytın içerik türünü verir ("" = tanınmıyor).
func VisualMIME(b []byte) string {
	switch {
	case len(b) >= 12 && bytes.HasPrefix(b, []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	case bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg"
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(b, []byte("GIF87a")) || bytes.HasPrefix(b, []byte("GIF89a")):
		return "image/gif"
	case len(b) >= 40 && bytes.HasPrefix(b, []byte{0x1a, 0x45, 0xdf, 0xa3}) && bytes.Contains(b[:min(len(b), 64)], []byte("webm")):
		return "video/webm"
	}
	return ""
}

// CheckVisual, görsel alanının biçimini denetler. Boş geçerlidir (görsel isteğe bağlıdır).
func CheckVisual(b []byte) error {
	if len(b) == 0 || VisualMIME(b) != "" {
		return nil
	}
	return errors.New("görsel biçimi tanınmıyor: WebP, JPEG, PNG, GIF veya kısa WebM klip olmalı")
}
