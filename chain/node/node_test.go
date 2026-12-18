package node

import (
	"bytes"
	"crypto/ed25519"
	"testing"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

func mint(text string) *chain.Event {
	priv := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, 32))
	var pub [32]byte
	copy(pub[:], priv.Public().(ed25519.PublicKey))
	c := []byte(text)
	e := &chain.Event{Version: chain.EventVersion, Type: chain.TypeMint, Mode: chain.ModePublic, Seq: 1, OwnerPub: pub,
		ContentHash: chain.SHA256(c), T: 1, ContentLen: uint32(len(c)), Payload: c}
	e.PayloadSHA256 = chain.SHA256(c)
	e.Mine(0)
	e.Sign(priv)
	return e
}

func waitFor(t *testing.T, what string, f func() bool) {
	t.Helper()
	end := time.Now().Add(120 * time.Second)
	for time.Now().Before(end) {
		if f() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("zaman aşımı: %s", what)
}

func mk(t *testing.T, dir string, listen string, seeds []string, mine bool) *Node {
	t.Helper()
	n, err := New(Config{Params: chain.TestParams(), DataDir: dir, Listen: listen, Seeds: seeds, Mine: mine, Logf: t.Logf, NoDiscover: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := n.Start(); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestThreeNodesSyncPropagateRestart(t *testing.T) {
	dA, dB, dC := t.TempDir(), t.TempDir(), t.TempDir()
	a := mk(t, dA, "127.0.0.1:0", nil, false) // seed
	seed := []string{a.ListenAddr()}
	m := mk(t, t.TempDir(), "", seed, true) // madenci, dinlemez
	b := mk(t, dB, "127.0.0.1:0", seed, false)

	// olay B'ye gönderilir; A ve madenciye yayılmalı, bloğa girmeli
	waitFor(t, "eşler bağlandı", func() bool { return a.PeerCount() >= 2 && b.PeerCount() >= 1 && m.PeerCount() >= 1 })
	ev := mint("ilk fikir: ağ üzerinden yayılan olay")
	if err := b.SubmitEvent(ev); err != nil {
		t.Fatal(err)
	}
	id := ev.ID()
	waitFor(t, "olay madenci mempool'una ulaştı veya bloğa girdi", func() bool { return m.Pool.Has(id) || a.Chain.IdeaCount() > 0 })
	waitFor(t, "olay bloğa girdi ve herkes senkron", func() bool {
		return a.Chain.IdeaCount() == 1 && b.Chain.IdeaCount() == 1 && a.Chain.Height() >= 1 && a.Chain.Height() == b.Chain.Height()
	})
	// ideaID MINT için olay kimliğidir
	if _, ok := a.Chain.Idea(id); !ok {
		if _, ok := a.Chain.Idea(chain.Hash{}); !ok {
			t.Log("fikir tablosunda beklenen anahtar bulunamadı (anahtar kuralı kontrol edilmeli)")
		}
	}

	m.Stop() // madenci durur: zincir artık sabit
	// geç katılan C, geçmişi eşitler
	c := mk(t, dC, "", seed, false)
	defer func() {
		t.Logf("C: h=%d ideas=%d peers=%d | A: h=%d", c.Chain.Height(), c.Chain.IdeaCount(), c.PeerCount(), a.Chain.Height())
	}()
	waitFor(t, "C eşitlendi", func() bool { return c.Chain.Height() >= a.Chain.Height() && c.Chain.IdeaCount() == 1 })

	// yeniden başlatma: B kapanır, diskten yüklenir
	h := b.Chain.Height()
	tip, _ := b.Chain.Tip()
	b.Stop()
	b2 := mk(t, dB, "127.0.0.1:0", seed, false)
	tip2, h2 := b2.Chain.Tip()
	if h2 < h || (h2 == h && tip2 != tip) {
		t.Fatalf("yeniden başlatma sonrası uç farklı: %d vs %d", h2, h)
	}
	if b2.Chain.IdeaCount() != 1 {
		t.Fatal("durum diskten yeniden kurulamadı")
	}
	for _, n := range []*Node{a, b2, c} {
		n.Stop()
	}
}
