package wallet

import (
	"bytes"
	"errors"
)

// CheckAudio, sesin cüzdan düzeyinde biçim kuralını denetler (zincir biçime bakmaz, yalnız uzunluğu sınırlar).
// İzin verilenler: Ogg kabındaki Opus (önerilen, ≈ 16 kbps mono ile 256 KiB ≈ 2 dk) ve en ilkel biçim olarak RIFF/WAVE (PCM).
// Boş ses geçerlidir (ses isteğe bağlıdır).
func CheckAudio(a []byte) error {
	if len(a) == 0 {
		return nil
	}
	switch {
	case len(a) >= 36 && bytes.HasPrefix(a, []byte("OggS")) && bytes.Contains(a[:min(len(a), 96)], []byte("OpusHead")):
		return nil
	case len(a) >= 44 && bytes.HasPrefix(a, []byte("RIFF")) && bytes.Equal(a[8:12], []byte("WAVE")):
		return nil
	}
	return errors.New("ses biçimi tanınmıyor: Ogg/Opus veya WAV (PCM) olmalı")
}

// AudioMIME, geçerli bir sesin içerik türünü verir ("" = tanınmıyor).
func AudioMIME(a []byte) string {
	switch {
	case bytes.HasPrefix(a, []byte("OggS")):
		return "audio/ogg"
	case len(a) >= 12 && bytes.HasPrefix(a, []byte("RIFF")) && bytes.Equal(a[8:12], []byte("WAVE")):
		return "audio/wav"
	}
	return ""
}
