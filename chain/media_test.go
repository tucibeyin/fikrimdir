package chain

import (
	"bytes"
	"crypto/ed25519"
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

// ---- v2: başvurular (film/dizi/derleme) ve büyük işlem ücret kuralı ----

func recRefs(text string, refs ...Hash) Record {
	r := recPublic(text, "")
	r.Refs = refs
	return r
}

func TestRefsBuildASeries(t *testing.T) {
	A := keyOf(50)
	st, coins := fundedState(t, A)
	// iki "sahne" fikri yaz
	var scenes []Hash
	for i, c := range coins[:2] {
		tx := spend(t, []Owned{c}, []ed25519.PrivateKey{A}, []Output{{Owner: pubOf(A), Rec: recPublic("sahne "+string(rune('1'+i)), "")}}, pubOf(A))
		if _, _, err := st.ApplyTx(tx); err != nil {
			t.Fatal(err)
		}
		scenes = append(scenes, DeriveFikirID(tx.ID(), 0))
	}
	// bunlara başvuran "film" fikri (sahne sırası başvuru sırasıdır)
	film := spend(t, coins[2:3], []ed25519.PrivateKey{A}, []Output{{Owner: pubOf(A), Rec: recRefs("film", scenes[0], scenes[1])}}, pubOf(A))
	if _, _, err := st.ApplyTx(film); err != nil {
		t.Fatal("başvurulu fikir reddedildi:", err)
	}
	back, err := UnmarshalTx(film.Marshal())
	if err != nil || len(back.Outputs[0].Rec.Refs) != 2 || back.Outputs[0].Rec.Refs[1] != scenes[1] || back.ID() != film.ID() {
		t.Fatal("başvurular gidiş-dönüşte bozuldu", err)
	}
}

func TestRefsRejected(t *testing.T) {
	A := keyOf(51)
	st, coins := fundedState(t, A)
	mk := func(c Owned, refs ...Hash) *Tx {
		return spend(t, []Owned{c}, []ed25519.PrivateKey{A}, []Output{{Owner: pubOf(A), Rec: recRefs("x", refs...)}}, pubOf(A))
	}
	if _, _, err := st.ApplyTx(mk(coins[0], Hash{9})); err == nil {
		t.Error("zincirde olmayan fikre başvuru kabul edildi")
	}
	if err := mk(coins[0], Hash{1}, Hash{1}).CheckStateless(); err == nil {
		t.Error("yinelenen başvuru kabul edildi")
	}
	if err := mk(coins[0], Hash{}).CheckStateless(); err == nil {
		t.Error("boş başvuru kabul edildi")
	}
	many := make([]Hash, MaxRefs+1)
	for i := range many {
		many[i] = Hash{byte(i + 1)}
	}
	if _, err := UnmarshalTx(mk(coins[0], many...).Marshal()); err == nil {
		t.Error("sınırı aşan başvuru sayısı çözüldü")
	}
}

func TestLargeTxNeedsFeeNotHashcash(t *testing.T) {
	A := keyOf(52)
	big := recMedia("büyük", bytes.Repeat([]byte{1}, 100*1024), nil)
	tx := freeMint(A, big) // hashcash'li, ücretsiz
	if tx.Size() <= HashcashMaxSize {
		t.Fatal("test işlemi yeterince büyük değil")
	}
	if tx.HasWork() {
		t.Fatal("büyük işlemde hashcash yeterli sayıldı")
	}
	st, _ := fundedState(t, A)
	if _, _, err := st.ApplyTx(tx); err == nil {
		t.Fatal("büyük ve ücretsiz işlem kabul edildi")
	}
	small := freeMint(A, recPublic("küçük", ""))
	if !small.HasWork() {
		t.Fatal("küçük işlemde hashcash çalışmıyor")
	}
}

func TestInitialSubsidyAndSupply(t *testing.T) {
	if InitialSubsidy != 47500*CoinUnit || MaxMoney != 21_000_000_000*CoinUnit {
		t.Fatalf("arz parametreleri: %d %d", InitialSubsidy, MaxMoney)
	}
}
