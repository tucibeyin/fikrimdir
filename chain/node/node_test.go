package node

import (
	"bytes"
	"crypto/ed25519"
	"testing"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

func mint(text string) *chain.Tx {
	priv := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, 32))
	var pub [32]byte
	copy(pub[:], priv.Public().(ed25519.PublicKey))
	c := []byte(text)
	rec := chain.Record{Kind: chain.RecNew, Mode: chain.ModePublic, ContentHash: chain.SHA256(c), ContentLen: uint32(len(c)), Payload: c}
	t := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{{Owner: pub, Rec: rec}}}
	t.Mine()
	t.SignInput(0, priv, chain.TestnetMagic)
	return t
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
	n, err := New(Config{Params: chain.TestParams(), DataDir: dir, Listen: listen, Seeds: seeds, Mine: mine, MinerPub: [32]byte{9}, Logf: t.Logf, NoDiscover: true})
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
	if err := b.SubmitTx(ev); err != nil {
		t.Fatal(err)
	}
	id := ev.ID()
	waitFor(t, "olay madenci mempool'una ulaştı veya bloğa girdi", func() bool { return m.Pool.Has(id) || a.Chain.FikirCount() > 0 })
	waitFor(t, "olay bloğa girdi ve herkes senkron", func() bool {
		return a.Chain.FikirCount() == 1 && b.Chain.FikirCount() == 1 && a.Chain.Height() >= 1 && a.Chain.Height() == b.Chain.Height()
	})
	if _, ok := a.Chain.Fikir(chain.DeriveFikirID(id, 0)); !ok {
		t.Fatal("fikir A'nın durumunda yok")
	}

	m.Stop() // madenci durur: zincir artık sabit
	// geç katılan C, geçmişi eşitler
	c := mk(t, dC, "", seed, false)
	defer func() {
		t.Logf("C: h=%d fikirler=%d peers=%d | A: h=%d", c.Chain.Height(), c.Chain.FikirCount(), c.PeerCount(), a.Chain.Height())
	}()
	waitFor(t, "C eşitlendi", func() bool { return c.Chain.Height() >= a.Chain.Height() && c.Chain.FikirCount() == 1 })

	// yeniden başlatma: B kapanır, diskten yüklenir
	h := b.Chain.Height()
	tip, _ := b.Chain.Tip()
	b.Stop()
	b2 := mk(t, dB, "127.0.0.1:0", seed, false)
	tip2, h2 := b2.Chain.Tip()
	if h2 < h || (h2 == h && tip2 != tip) {
		t.Fatalf("yeniden başlatma sonrası uç farklı: %d vs %d", h2, h)
	}
	if b2.Chain.FikirCount() != 1 {
		t.Fatal("durum diskten yeniden kurulamadı")
	}
	if _, ok := b2.Store.Get(chain.ContentKey(id, 0)); !ok {
		t.Fatal("içerik kovası yeniden oynatmayla kurulmalıydı")
	}
	for _, n := range []*Node{a, b2, c} {
		n.Stop()
	}
}

func mkCfg(t *testing.T, cfg Config) *Node {
	t.Helper()
	cfg.Params, cfg.Logf, cfg.NoDiscover = chain.TestParams(), t.Logf, true
	if cfg.DataDir == "" {
		cfg.DataDir = t.TempDir()
	}
	n, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := n.Start(); err != nil {
		t.Fatal(err)
	}
	return n
}

// Headers-first: geç katılan düğüm geçmişi başlık + gövde akışıyla eşitler (hdrBatches > 0).
func TestHeadersFirstSyncBetweenNewNodes(t *testing.T) {
	a := mkCfg(t, Config{Listen: "127.0.0.1:0", Mine: true, MinerPub: [32]byte{9}})
	waitFor(t, "A 8 blok üretti", func() bool { return a.Chain.Height() >= 8 })
	c := mkCfg(t, Config{Seeds: []string{a.ListenAddr()}})
	waitFor(t, "C eşitlendi", func() bool { return c.Chain.Height() >= 8 })
	if c.hdrBatches.Load() == 0 {
		t.Fatal("yeni düğümler arasında headers-first kullanılmalıydı")
	}
	a.Stop()
	c.Stop()
}

// Uyumluluk: eski sürüm (headers-first yok) bir eşten de eşitlenebilir; yeni düğüm getblocks akışına döner.
func TestSyncFromLegacyPeer(t *testing.T) {
	a := mkCfg(t, Config{Listen: "127.0.0.1:0", Mine: true, MinerPub: [32]byte{9}, LegacySync: true})
	waitFor(t, "A 8 blok üretti", func() bool { return a.Chain.Height() >= 8 })
	c := mkCfg(t, Config{Seeds: []string{a.ListenAddr()}})
	waitFor(t, "C eski eşten eşitlendi", func() bool { return c.Chain.Height() >= 8 })
	if c.hdrBatches.Load() != 0 {
		t.Fatal("eski eşle headers-first kullanılmamalıydı")
	}
	a.Stop()
	c.Stop()
}

// İçerik kovası türevdir: açılışta sıfırlanır, sahipsiz (zincirde olmayan) kayıt kalmaz.
func TestStaleContentIsDroppedOnRestart(t *testing.T) {
	dir := t.TempDir()
	a := mkCfg(t, Config{DataDir: dir})
	stale := chain.Hash{0xde, 0xad}
	if err := a.Store.Put(stale, []byte("yetim içerik")); err != nil {
		t.Fatal(err)
	}
	a.Stop()
	b := mkCfg(t, Config{DataDir: dir})
	defer b.Stop()
	if _, ok := b.Store.Get(stale); ok {
		t.Fatal("zincirde olmayan içerik yeniden başlatmada temizlenmeliydi")
	}
}
