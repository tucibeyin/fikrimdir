package wallet

import (
	"bytes"
	"crypto/ed25519"
	"testing"

	"github.com/tucibeyin/fikrimdir/chain"
)

func opusDemo(n int) []byte {
	b := make([]byte, n)
	copy(b, "OggS")
	copy(b[28:], "OpusHead")
	return b
}

func wavDemo(n int) []byte {
	b := make([]byte, n)
	copy(b, "RIFF")
	copy(b[8:], "WAVE")
	return b
}

func TestCheckAudio(t *testing.T) {
	for name, a := range map[string][]byte{"boş": nil, "opus": opusDemo(100), "wav": wavDemo(100)} {
		if err := CheckAudio(a); err != nil {
			t.Errorf("%s reddedildi: %v", name, err)
		}
	}
	for name, a := range map[string][]byte{"mp3": append([]byte("ID3"), make([]byte, 100)...), "vorbis": append([]byte("OggS"), make([]byte, 100)...),
		"kısa": []byte("OggSOpusHead"), "rastgele": bytes.Repeat([]byte{7}, 200)} {
		if CheckAudio(a) == nil {
			t.Errorf("%s kabul edildi", name)
		}
	}
	if AudioMIME(opusDemo(60)) != "audio/ogg" || AudioMIME(wavDemo(60)) != "audio/wav" || AudioMIME([]byte("x")) != "" {
		t.Error("MIME")
	}
}

var jpegDemo = []byte{0xff, 0xd8, 0xff, 0xe0, 1, 2, 3}

func TestNewRecordAudio(t *testing.T) {
	kp, _, _ := ed25519.GenerateKey(nil)
	var owner [32]byte
	copy(owner[:], kp)
	aud := opusDemo(5000)
	pub, err := newRecord(chain.RecNew, chain.Hash{}, owner, false, "n", "söz", jpegDemo, aud, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pub.Audio(), aud) || !bytes.Equal(pub.Image(), jpegDemo) || string(pub.Content()) != "söz" {
		t.Fatal("PUBLIC dilimleri")
	}
	prv, err := newRecord(chain.RecNew, chain.Hash{}, owner, true, "", "gizli söz", nil, aud, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(prv.Payload, aud[:20]) || bytes.Contains(prv.Payload, []byte("gizli")) {
		t.Fatal("PRIVATE ses/metin düz yazıldı")
	}
	if prv.AudioLen != uint32(len(aud)+40) {
		t.Fatalf("şifreli ses uzunluğu %d", prv.AudioLen)
	}
	tx := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{{Owner: owner, Rec: prv}}}
	if _, err := chain.UnmarshalTx(append(tx.Body(), make([]byte, 8+64)...)); err != nil {
		t.Fatal("PRIVATE ses kaydı çözülemedi:", err)
	}
	// sınırlar
	if _, err := newRecord(chain.RecNew, chain.Hash{}, owner, false, "", "x", nil, opusDemo(chain.MaxAudioBytes+1), nil); err == nil {
		t.Fatal("büyük ses kabul edildi")
	}
	if _, err := newRecord(chain.RecNew, chain.Hash{}, owner, true, "", "x", nil, opusDemo(chain.MaxAudioBytes-10), nil); err == nil {
		t.Fatal("şifreli hali sınırı aşan ses kabul edildi")
	}
	if _, err := newRecord(chain.RecNew, chain.Hash{}, owner, false, "", "x", nil, []byte("mp3 gibi bir şey ........................................"), nil); err == nil {
		t.Fatal("tanınmayan ses biçimi kabul edildi")
	}
}
