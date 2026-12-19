package chain

import (
	"bytes"
	"testing"
)

// recMedia: PUBLIC kayıt; not || metin || görsel || ses düzeniyle.
func recMedia(text string, img, aud []byte) Record {
	c := []byte(text)
	p := append(append(append([]byte("not"), c...), img...), aud...)
	return Record{Kind: RecNew, Mode: ModePublic, ContentHash: SHA256(c), NoteLen: 3, ContentLen: uint32(len(c)),
		ImageLen: uint32(len(img)), AudioLen: uint32(len(aud)), Payload: p}
}

func TestAudioRoundTripAndSlices(t *testing.T) {
	img, aud := bytes.Repeat([]byte{1}, 1000), bytes.Repeat([]byte{2}, 3000)
	tx := freeMint(keyOf(40), recMedia("söz ve ezgi", img, aud))
	if err := tx.CheckStateless(); err != nil {
		t.Fatal(err)
	}
	back, err := UnmarshalTx(tx.Marshal())
	if err != nil {
		t.Fatal(err)
	}
	r := &back.Outputs[0].Rec
	if string(r.Note()) != "not" || string(r.Content()) != "söz ve ezgi" || !bytes.Equal(r.Image(), img) || !bytes.Equal(r.Audio(), aud) {
		t.Fatal("not/içerik/görsel/ses dilimleri tutmuyor")
	}
	if back.ID() != tx.ID() || r.AudioLen != 3000 {
		t.Fatal("kimlik veya ses uzunluğu değişti")
	}
	// yalnız ses, yalnız görsel ve ikisi de yok: dilimler birbirine taşmaz
	for _, c := range []struct{ img, aud []byte }{{nil, aud}, {img, nil}, {nil, nil}} {
		rec := recMedia("x", c.img, c.aud)
		if !bytes.Equal(rec.Image(), c.img) && !(len(rec.Image()) == 0 && len(c.img) == 0) {
			t.Fatal("görsel dilimi")
		}
		if !bytes.Equal(rec.Audio(), c.aud) && !(len(rec.Audio()) == 0 && len(c.aud) == 0) {
			t.Fatal("ses dilimi")
		}
	}
}

func TestAudioLimitsAndTamper(t *testing.T) {
	ok := freeMint(keyOf(41), recMedia("a", nil, bytes.Repeat([]byte{3}, MaxAudioBytes)))
	if _, err := UnmarshalTx(ok.Marshal()); err != nil {
		t.Fatal("sınırdaki ses reddedildi:", err)
	}
	big := recMedia("a", nil, bytes.Repeat([]byte{3}, MaxAudioBytes+1))
	if _, err := UnmarshalTx(freeMint(keyOf(41), big).Marshal()); err == nil {
		t.Fatal("sınırı aşan ses kabul edildi")
	}
	// ses uzunluğunu değiştirmek txid'i değiştirir (kimlik sesi bağlar)
	a := freeMint(keyOf(42), recMedia("a", nil, []byte("1234")))
	b := freeMint(keyOf(42), recMedia("a", nil, []byte("1235")))
	if a.ID() == b.ID() {
		t.Fatal("txid sesi bağlamıyor")
	}
	// kesik işlem
	raw := ok.Marshal()
	if _, err := UnmarshalTx(raw[:len(raw)-100]); err == nil {
		t.Fatal("kesik işlem kabul edildi")
	}
}

func TestSealAudioAndImageUseSeparateKeys(t *testing.T) {
	k := NewKey()
	sa, err := SealAudio(k, []byte("ses"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := OpenAudio(k, sa); err != nil || string(got) != "ses" {
		t.Fatal("ses açılamadı", err)
	}
	if _, err := OpenImage(k, sa); err == nil {
		t.Fatal("ses blob'u görsel anahtarıyla açıldı")
	}
	if _, err := OpenAudio(k, sa[:10]); err == nil {
		t.Fatal("kısa blob kabul edildi")
	}
	if AudioKey(k) == ImageKey(k) {
		t.Fatal("anahtarlar aynı")
	}
}
