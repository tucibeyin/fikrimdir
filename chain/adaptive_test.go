package chain

import (
	"errors"
	"testing"
	"time"
)

func TestWorkExtraTable(t *testing.T) {
	full := MaxFreeTxsPerBlock * AdaptiveWindow
	cases := []struct{ sum, want int }{
		{0, 0}, {AdaptiveFloor, 0}, {AdaptiveFloor + 1, 1}, {AdaptiveFloor + AdaptiveStep, 1},
		{AdaptiveFloor + AdaptiveStep + 1, 2}, {full, AdaptiveMaxExtra}, {full * 10, AdaptiveMaxExtra},
	}
	for _, c := range cases {
		if got := WorkExtra(c.sum); got != c.want {
			t.Fatalf("WorkExtra(%d) = %d, beklenen %d", c.sum, got, c.want)
		}
	}
	// kota dolu pencere tam tavana varmalı (parametreler tutarlı)
	if WorkExtra(full) != AdaptiveMaxExtra {
		t.Fatal("kota dolu pencere tavana varmalı")
	}
}

func TestHasWorkExtra(t *testing.T) {
	tx := freeMint(keyOf(1), recPublic("a", ""))
	if !tx.HasWork() || !tx.HasWorkExtra(0) {
		t.Fatal("temel hashcash geçerli olmalı")
	}
	lz := leadingZeroBits(tx.WorkHash())
	if tx.HasWorkExtra(lz-TxBits(tx.Size())+1) || !tx.HasWorkExtra(lz-TxBits(tx.Size())) {
		t.Fatal("ek bit sınırı tam bit sayısında olmalı")
	}
}

// adaptiveChain, AdaptiveHeight'ı verilen yüksekliğe kuran zincir ve tip bloğu döndürür.
func adaptiveChain(t *testing.T, ah uint32, blocks int) (*Chain, *Block) {
	p := TestParams()
	p.HardenHeight = 2
	p.AdaptiveHeight = ah
	c := New(p)
	now := time.Unix(int64(p.GenesisTime)+100_000_000, 0)
	c.Now = func() time.Time { return now }
	return c, mineN(t, c, blocks, p.GenesisTime)
}

func TestAdaptiveBeforeActivationIgnored(t *testing.T) {
	c, _ := adaptiveChain(t, 100, 5) // aktivasyon çok uzakta
	c.tip.freeTxs = MaxFreeTxsPerBlock * AdaptiveWindow
	if got := c.NextWorkExtra(); got != 0 {
		t.Fatalf("aktivasyondan önce ek bit 0 olmalı: %d", got)
	}
	if _, err := c.CheckTx(freeMint(keyOf(2), recPublic("eski kural", ""))); err != nil {
		t.Fatalf("eski kuralda temel hashcash kabul edilmeli: %v", err)
	}
}

func TestAdaptiveRaisesFreeTxBits(t *testing.T) {
	c, _ := adaptiveChain(t, 3, 5) // 6. blok uyarlanabilir
	if got := c.NextWorkExtra(); got != 0 {
		t.Fatalf("boş pencerede ek bit 0 olmalı: %d", got)
	}
	// yoğunluk: pencere toplamı 2 ek bit gerektirir
	c.tip.freeTxs = AdaptiveFloor + 2*AdaptiveStep
	if got := c.NextWorkExtra(); got != 2 {
		t.Fatalf("ek bit 2 olmalı: %d", got)
	}
	// temel hashcash (20 bit) artık yetmez: yeterince şanslı olmayan nonce'lar reddedilir
	base := freeMint(keyOf(3), recPublic("temel", ""))
	if leadingZeroBits(base.WorkHash()) < TxBits(base.Size())+2 {
		if _, err := c.CheckTx(base); err == nil {
			t.Fatal("yetersiz hashcash'li ücretsiz işlem reddedilmeliydi")
		}
	}
	hard := &Tx{Kind: KindNormal, Outputs: []Output{{Owner: pubOf(keyOf(4)), Rec: recPublic("ek bitli", "")}}}
	hard.MineExtra(2)
	hard.SignInput(0, keyOf(4), TestnetMagic)
	if _, err := c.CheckTx(hard); err != nil {
		t.Fatalf("ek bitli hashcash kabul edilmeli: %v", err)
	}
	// pencere dışına çıkınca (bloklar ilerleyince) ek bit düşer
	c.tip.freeTxs = 0
	if got := c.NextWorkExtra(); got != 0 {
		t.Fatalf("yük kalkınca ek bit 0 olmalı: %d", got)
	}
}

func TestAdaptiveBlockRejectsLowWork(t *testing.T) {
	c, b := adaptiveChain(t, 3, 5)
	c.tip.freeTxs = AdaptiveFloor + 3*AdaptiveStep // +3 bit
	var weak *Tx
	for i := 0; i < 64; i++ { // ek 3 biti tutturamayan (12 yarıdan çoğu) bir nonce bul
		tx := freeMint(keyOf(byte(0x20+i)), recPublic("zayıf "+string(rune('a'+i)), ""))
		if leadingZeroBits(tx.WorkHash()) < TxBits(tx.Size())+3 {
			weak = tx
			break
		}
	}
	if weak == nil {
		t.Skip("zayıf nonce bulunamadı")
	}
	cand, err := c.NewCandidate([]*Tx{weak}, time.Unix(int64(b.Header.Time+600), 0), testMiner, []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cand.Txs) != 1 {
		t.Fatalf("aday yetersiz hashcash'li işlemi almamalı: %d işlem", len(cand.Txs)-1)
	}
	bad := *cand
	bad.Txs = append(append([]*Tx{}, cand.Txs...), weak)
	bad.Header.MerkleRoot = MerkleRoot(bad.Leaves())
	if !MineHeader(&bad.Header, nil) {
		t.Fatal("mine")
	}
	if err := c.AddBlock(&bad); !errors.Is(err, ErrInvalidBody) {
		t.Fatalf("yetersiz hashcash'li blok ErrInvalidBody ile reddedilmeliydi: %v", err)
	}
}

func TestAdaptiveWorkErrorIsBenignAndInventionExempt(t *testing.T) {
	c, _ := adaptiveChain(t, 3, 5)
	c.tip.freeTxs = AdaptiveFloor + 12*AdaptiveStep // +12 bit: taban hashcash'li işlem yetmez
	base := freeMint(keyOf(5), recPublic("temel", ""))
	if _, err := c.CheckTx(base); !errors.Is(err, ErrAdaptiveWork) {
		t.Fatalf("taban hashcash'li işlem ErrAdaptiveWork vermeli: %v", err)
	}
	// hiç hashcash'i olmayan işlem ErrAdaptiveWork DEĞİL (eşe ceza verilir)
	junk := &Tx{Kind: KindNormal, Outputs: []Output{{Owner: pubOf(keyOf(6)), Rec: recPublic("çöp", "")}}}
	for junk.HasWork() {
		junk.Nonce++
	}
	junk.SignInput(0, keyOf(6), TestnetMagic)
	if _, err := c.CheckTx(junk); err == nil || errors.Is(err, ErrAdaptiveWork) {
		t.Fatalf("hashcash'siz işlem genel hata vermeli: %v", err)
	}
}

func TestFilesInvention(t *testing.T) {
	inv := &Tx{Kind: KindNormal, Outputs: []Output{{Rec: Record{Kind: RecNew, Class: ClassBulus}}}}
	work := &Tx{Kind: KindNormal, Outputs: []Output{{Rec: Record{Kind: RecNew, Class: 0}}}}
	if !FilesInvention(inv) || FilesInvention(work) {
		t.Fatal("buluş kaydı ayırt edilemedi")
	}
}
