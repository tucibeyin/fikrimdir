package chain

import (
	"errors"
	"math"
	"math/big"
	"testing"
	"time"
)

func bitsToFloat(t *testing.T, bits uint32) float64 {
	t.Helper()
	tg, err := CompactToBig(bits)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := new(big.Float).SetInt(tg).Float64()
	return f
}

func TestASERTOnScheduleAndHalfLife(t *testing.T) {
	p := TestParams()
	anchor := BigToCompact(new(big.Int).Rsh(p.MaxTarget(), 40)) // kolaylaşmaya yer bırakan zor bir hedef
	a := bitsToFloat(t, anchor)
	const ah, apt = 100, 1_000_000
	// tam programda: hedef değişmez (üstel 0)
	onSched := p.AsertBits(anchor, ah, apt, ah+10, apt+600*11)
	if r := bitsToFloat(t, onSched) / a; math.Abs(r-1) > 1e-6 {
		t.Fatalf("program tam iken hedef değişmemeli: oran %g", r)
	}
	// bir yarım ömür geride: hedef 2 kat kolaylaşır; bir yarım ömür önde: yarıya iner
	late := p.AsertBits(anchor, ah, apt, ah+10, apt+600*11+ASERTHalfLife)
	if r := bitsToFloat(t, late) / a; math.Abs(r-2) > 1e-4 {
		t.Fatalf("geride: oran %g, beklenen 2", r)
	}
	early := p.AsertBits(anchor, ah, apt, ah+10, apt+600*11-ASERTHalfLife)
	if r := bitsToFloat(t, early) / a; math.Abs(r-0.5) > 1e-4 {
		t.Fatalf("önde: oran %g, beklenen 0,5", r)
	}
}

func TestASERTMatchesFloatingPoint(t *testing.T) {
	p := TestParams()
	anchor := BigToCompact(new(big.Int).Rsh(p.MaxTarget(), 30))
	a := bitsToFloat(t, anchor)
	for dt := int64(-20000); dt <= 20000; dt += 777 {
		got := bitsToFloat(t, p.AsertBits(anchor, 50, 5_000_000, 60, uint64(5_000_000+600*11+dt)))
		want := a * math.Pow(2, float64(dt)/ASERTHalfLife)
		if want > bitsToFloat(t, p.GenesisBits) {
			want = bitsToFloat(t, p.GenesisBits)
		}
		if r := got / want; math.Abs(r-1) > 5e-4 { // sıkıştırılmış hedef (compact) + polinom yaklaşımı
			t.Fatalf("dt=%d: oran %g", dt, r)
		}
	}
}

func TestASERTClampsToLimits(t *testing.T) {
	p := TestParams()
	if got := p.AsertBits(p.GenesisBits, 10, 1000, 11, 1000+100_000_000); got != p.GenesisBits {
		t.Fatalf("çok geride: genesis hedefini aşmamalı: %08x", got)
	}
	tiny := BigToCompact(big.NewInt(1000))
	got := p.AsertBits(tiny, 10, 1_000_000_000, 5000, 1_000_000_000+1) // çok önde
	if tg, _ := CompactToBig(got); tg.Sign() <= 0 {
		t.Fatal("hedef sıfır olamaz")
	}
}

func TestChainHardenedUsesASERT(t *testing.T) {
	p := TestParams()
	p.HardenHeight = 5
	c := New(p)
	now := time.Unix(int64(p.GenesisTime)+100_000_000, 0)
	c.Now = func() time.Time { return now }
	// 1..4: eski kural (genesis hedefi), program tam
	b := mineN(t, c, 4, p.GenesisTime)
	// 5'ten sonra hızlı bloklar: zorluk her blokta artmalı (hedef küçülmeli)
	prev := bitsToFloat(t, b.Header.Bits)
	pt := b.Header.Time
	for i := 0; i < 12; i++ {
		nb := mineBlock(t, c, pt, nil, 30)
		if err := c.AddBlock(nb); err != nil {
			t.Fatalf("blok %d: %v", nb.Header.Height, err)
		}
		pt = nb.Header.Time
		cur := bitsToFloat(t, nb.Header.Bits)
		if nb.Header.Height >= 6 && !(cur < prev) {
			t.Fatalf("yükseklik %d: hızlı bloklarda hedef küçülmeli (%g !< %g)", nb.Header.Height, cur, prev)
		}
		prev = cur
	}
	// yanlış bits taşıyan blok reddedilir
	bad := mineBlock(t, c, pt, nil, 30)
	bad.Header.Bits = p.GenesisBits
	bad.Header.Nonce = 0
	MineHeader(&bad.Header, nil)
	if err := c.AddBlock(bad); err == nil {
		t.Fatal("ASERT dışı bits reddedilmeliydi")
	}
}

func TestFreeTxQuotaPerBlock(t *testing.T) {
	p := TestParams()
	p.HardenHeight = 3
	c := New(p)
	now := time.Unix(int64(p.GenesisTime)+100_000_000, 0)
	c.Now = func() time.Time { return now }
	b := mineN(t, c, 2, p.GenesisTime) // 3. blok sertleştirilmiş
	var txs []*Tx
	for i := 0; i < MaxFreeTxsPerBlock+1; i++ {
		txs = append(txs, freeMint(keyOf(byte(0x80+i)), recPublic("fikir "+string(rune('a'+i%26))+string(rune('A'+i/26)), "")))
	}
	cand, err := c.NewCandidate(txs, time.Unix(int64(b.Header.Time+600), 0), testMiner, []byte("kota"))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(cand.Txs) - 1; got != MaxFreeTxsPerBlock {
		t.Fatalf("aday en çok %d ücretsiz işlem almalı: %d", MaxFreeTxsPerBlock, got)
	}
	// kotayı elle aşan blok geçersiz sayılır
	over := *cand
	over.Txs = append(append([]*Tx{}, cand.Txs...), txs[MaxFreeTxsPerBlock])
	over.Header.MerkleRoot = MerkleRoot(over.Leaves())
	if !MineHeader(&over.Header, nil) {
		t.Fatal("mine")
	}
	if err := c.AddBlock(&over); !errors.Is(err, ErrInvalidBody) {
		t.Fatalf("kotayı aşan blok ErrInvalidBody ile reddedilmeliydi: %v", err)
	}
	if !MineHeader(&cand.Header, nil) {
		t.Fatal("mine")
	}
	if err := c.AddBlock(cand); err != nil {
		t.Fatalf("kota içindeki blok kabul edilmeliydi: %v", err)
	}
}

func TestValidOwnerKey(t *testing.T) {
	var good [32]byte = pubOf(keyOf(7))
	if !ValidOwnerKey(good) {
		t.Fatal("normal anahtar kabul edilmeli")
	}
	cases := map[string][32]byte{}
	var identity, minusOne, zeroY, nonCanon, order8, notOnCurve [32]byte
	identity[0] = 1 // y=1: kimlik noktası (mertebe 1)
	minusOne[0], minusOne[31] = 0xec, 0x7f
	for i := 1; i < 31; i++ {
		minusOne[i] = 0xff // y = p-1: mertebe 2
	}
	zeroY[31] = 0x00                       // y=0: mertebe 4
	nonCanon[0], nonCanon[31] = 0xee, 0x7f // y = p+1: y=1'in kanonik olmayan kodu
	for i := 1; i < 31; i++ {
		nonCanon[i] = 0xff
	}
	order8 = [32]byte{0xc7, 0x17, 0x6a, 0x70, 0x3d, 0x4d, 0xd8, 0x4f, 0xba, 0x3c, 0x0b, 0x76, 0x0d, 0x10, 0x67, 0x0f,
		0x2a, 0x20, 0x53, 0xfa, 0x2c, 0x39, 0xcc, 0xc6, 0x4e, 0xc7, 0xfd, 0x77, 0x92, 0xac, 0x03, 0x7a}
	for i := range notOnCurve {
		notOnCurve[i] = 0x02 // büyük olasılıkla eğri üzerinde değil; değilse aşağıda atlanır
	}
	cases["kimlik"], cases["mertebe2"], cases["mertebe4"], cases["kanonik-degil"], cases["mertebe8"] =
		identity, minusOne, zeroY, nonCanon, order8
	for name, k := range cases {
		if ValidOwnerKey(k) {
			t.Errorf("%s reddedilmeliydi", name)
		}
	}
	if ValidOwnerKey([32]byte{}) { // y=0 (mertebe 4) ile aynı kod
		t.Error("sıfır anahtar reddedilmeli")
	}
}
