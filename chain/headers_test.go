package chain

import (
	"errors"
	"testing"
)

// kaynakZincir, n bloklu bir zincir üretir ve bloklarını (1..n) verir.
func kaynakZincir(t *testing.T, n int, dt uint64) (*Chain, []*Block) {
	t.Helper()
	c, gt := newTestChain()
	var bs []*Block
	pt := gt
	for i := 0; i < n; i++ {
		b := mineBlock(t, c, pt, nil, dt)
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
		bs = append(bs, b)
		pt = b.Header.Time
	}
	return c, bs
}

func TestHeadersFirstSyncOutOfOrderBodies(t *testing.T) {
	src, blocks := kaynakZincir(t, 20, 600)
	dst, _ := newTestChain()
	for _, b := range blocks {
		added, err := dst.AddHeader(&b.Header)
		if err != nil || !added {
			t.Fatalf("başlık %d: added=%v err=%v", b.Header.Height, added, err)
		}
	}
	if again, err := dst.AddHeader(&blocks[0].Header); err != nil || again {
		t.Fatal("aynı başlık ikinci kez eklenmemeli")
	}
	if dst.BestHeaderHeight() != 20 || dst.Height() != 0 {
		t.Fatalf("başlık/uç yüksekliği: %d / %d", dst.BestHeaderHeight(), dst.Height())
	}
	if dst.Has(blocks[0].Header.ID()) || !dst.HasHeader(blocks[0].Header.ID()) {
		t.Fatal("yalnız başlığı bilinen blok Has=false, HasHeader=true olmalı")
	}
	miss := dst.MissingBodies(5)
	if len(miss) != 5 || miss[0] != blocks[0].Header.ID() || miss[4] != blocks[4].Header.ID() {
		t.Fatalf("eksik gövdeler artan sırada ilk 5 olmalı: %d", len(miss))
	}
	// gövde ebeveyninden önce gelemez
	if err := dst.AddBlock(blocks[2]); !errors.Is(err, ErrOrphan) {
		t.Fatalf("ebeveyn gövdesi yokken ErrOrphan bekleniyordu: %v", err)
	}
	for _, b := range blocks {
		if err := dst.AddBlock(b); err != nil {
			t.Fatalf("gövde %d: %v", b.Header.Height, err)
		}
	}
	a, ah := src.Tip()
	d, dh := dst.Tip()
	if a != d || ah != dh {
		t.Fatal("hedef zincir kaynakla aynı uca gelmeli")
	}
	if len(dst.MissingBodies(5)) != 0 {
		t.Fatal("her şey inince eksik gövde kalmamalı")
	}
}

func TestHeadersRejectBadAndOrphan(t *testing.T) {
	_, blocks := kaynakZincir(t, 3, 600)
	dst, _ := newTestChain()
	if _, err := dst.AddHeader(&blocks[1].Header); !errors.Is(err, ErrOrphan) {
		t.Fatalf("ebeveyni bilinmeyen başlık ErrOrphan olmalı: %v", err)
	}
	bad := blocks[0].Header
	bad.Bits ^= 0x1
	MineHeader(&bad, nil)
	if _, err := dst.AddHeader(&bad); err == nil {
		t.Fatal("yanlış hedefli başlık reddedilmeli")
	}
	noPow := blocks[0].Header
	noPow.Nonce++
	if _, err := dst.AddHeader(&noPow); err == nil && noPow.MeetsTarget() == false {
		t.Fatal("PoW'u sağlamayan başlık reddedilmeli")
	}
}

func TestHeaderOnlyBodyWithWrongMerkleStaysHeaderOnly(t *testing.T) {
	_, blocks := kaynakZincir(t, 2, 600)
	dst, _ := newTestChain()
	if _, err := dst.AddHeader(&blocks[0].Header); err != nil {
		t.Fatal(err)
	}
	evil := *blocks[0]
	evil.Txs = append([]*Tx{}, blocks[0].Txs...)
	evil.Txs[0] = &Tx{Kind: KindCoinbase, Height: 1, Msg: []byte("sahte"), Outputs: []Output{{Value: 1, Asset: AssetTelif, Owner: testMiner}, {Value: 1, Asset: AssetPatent, Owner: testMiner}}}
	if err := dst.AddBlock(&evil); err == nil {
		t.Fatal("başlıkla uyuşmayan gövde reddedilmeli")
	}
	if dst.Has(blocks[0].Header.ID()) || len(dst.MissingBodies(1)) != 1 {
		t.Fatal("kötü gövde düğümü bozmamalı: gövde hâlâ beklenmeli")
	}
	if err := dst.AddBlock(blocks[0]); err != nil {
		t.Fatalf("doğru gövde kabul edilmeli: %v", err)
	}
}

func TestLowWorkForkHeadersAreNotRequested(t *testing.T) {
	_, main := kaynakZincir(t, 12, 600)
	_, fork := kaynakZincir(t, 4, 700) // farklı zaman damgaları: genesis'ten ayrışan daha kısa, daha az işli dal
	dst, _ := newTestChain()
	for _, b := range main {
		if _, err := dst.AddHeader(&b.Header); err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range main {
		if err := dst.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range fork {
		if _, err := dst.AddHeader(&b.Header); err != nil {
			t.Fatalf("çatal başlığı geçerli, kaydedilir: %v", err)
		}
	}
	if len(dst.MissingBodies(16)) != 0 {
		t.Fatal("daha az işli çatal için gövde istenmemeli")
	}
	if _, h := dst.Tip(); h != 12 {
		t.Fatalf("uç değişmemeli: %d", h)
	}
}

func TestHeaderLocatorAndHeadersAfter(t *testing.T) {
	src, blocks := kaynakZincir(t, 30, 600)
	dst, _ := newTestChain()
	for _, b := range blocks[:25] {
		if _, err := dst.AddHeader(&b.Header); err != nil {
			t.Fatal(err)
		}
	}
	loc := dst.HeaderLocator()
	if loc[0] != blocks[24].Header.ID() {
		t.Fatal("locator en iyi başlıkla başlamalı")
	}
	hs := src.HeadersAfter(loc, 500)
	if len(hs) != 5 || hs[0].ID() != blocks[25].Header.ID() {
		t.Fatalf("kaynak yalnız eksik 5 başlığı vermeli: %d", len(hs))
	}
}

// Reorg derinliği operatör ayarıdır: varsayılan sınır aşılırsa reddedilir, artırılınca birleşme olur.
func TestMaxReorgIsConfigurable(t *testing.T) {
	feed := func(maxReorg uint32) error {
		a, _ := kaynakZincir(t, 6, 600)
		_, fork := kaynakZincir(t, 9, 700) // daha uzun, genesis'ten ayrışan dal
		a.MaxReorg = maxReorg
		var err error
		for _, b := range fork {
			if err = a.AddBlock(b); err != nil {
				return err
			}
		}
		return nil
	}
	if err := feed(3); !errors.Is(err, ErrDeepReorg) {
		t.Fatalf("derin reorg ErrDeepReorg ile reddedilmeli: %v", err)
	}
	if err := feed(20); err != nil {
		t.Fatalf("sınır artırılınca dal kabul edilmeli: %v", err)
	}
}
