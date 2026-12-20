package chain

import (
	"encoding/hex"
	"strings"
	"testing"
)

func proofFixture(t *testing.T) (*Chain, Hash, *Block) {
	t.Helper()
	c, g := newTestChain()
	A := keyOf(31)
	m := freeMint(A, recPublic("kanıtlanacak fikir", "not"))
	id := DeriveFikirID(m.ID(), 0)
	b1 := mineBlock(t, c, g, []*Tx{m}, 600)
	if err := c.AddBlock(b1); err != nil {
		t.Fatal(err)
	}
	last := mineN(t, c, 3, b1.Header.Time)
	return c, id, last
}

func TestProofBuildVerify(t *testing.T) {
	c, id, last := proofFixture(t)
	p, err := c.BuildProof(id, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Headers) != 4 || p.Leaves != 2 {
		t.Fatalf("başlık/yaprak sayısı: %d %d", len(p.Headers), p.Leaves)
	}
	r, err := VerifyProof(p, TestParams())
	if err != nil {
		t.Fatal(err)
	}
	if r.Kind != RecNew || r.FikirID != id || r.AnchorH != 4 || r.AnchorID != last.Header.ID() || r.Confirms != 3 {
		t.Fatalf("sonuç: %+v", r)
	}
	// yalnız kendi bloğu (çıpa yok)
	p0, err := c.BuildProof(id, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if r0, err := VerifyProof(p0, TestParams()); err != nil || r0.Confirms != 0 {
		t.Fatal("tek başlıklı paket", err)
	}
}

func TestProofRejectsTampering(t *testing.T) {
	c, id, _ := proofFixture(t)
	good, _ := c.BuildProof(id, 1, 4)
	clone := func() *ChainProof {
		q := *good
		q.Headers = append([]string(nil), good.Headers...)
		q.Path = append([]string(nil), good.Path...)
		return &q
	}
	flip := func(s string) string { // son baytı çevir
		b, _ := hex.DecodeString(s)
		b[len(b)-1] ^= 1
		return hex.EncodeToString(b)
	}
	cases := map[string]func(*ChainProof){
		"biçim":           func(q *ChainProof) { q.Format = "x" },
		"başka fikir":     func(q *ChainProof) { q.FikirID = strings.Repeat("11", 32) },
		"işlem bozuk":     func(q *ChainProof) { q.Tx = flip(q.Tx) },
		"yol bozuk":       func(q *ChainProof) { q.Path[0] = flip(q.Path[0]) },
		"sıra yanlış":     func(q *ChainProof) { q.Index = 0 },
		"başlık nonce":    func(q *ChainProof) { q.Headers[2] = flip(q.Headers[2]) },
		"başlık eksik":    func(q *ChainProof) { q.Headers = append(q.Headers[:2], q.Headers[3:]...) },
		"yükseklik":       func(q *ChainProof) { q.Height++ },
		"başlık yok":      func(q *ChainProof) { q.Headers = nil },
		"çok uzun aralık": func(q *ChainProof) { q.Headers = append(q.Headers, make([]string, MaxProofSpan+1)...) },
	}
	for name, mut := range cases {
		q := clone()
		mut(q)
		if _, err := VerifyProof(q, TestParams()); err == nil {
			t.Errorf("%s: bozuk paket kabul edildi", name)
		}
	}
}

func TestProofBuildLimits(t *testing.T) {
	c, id, _ := proofFixture(t)
	if _, err := c.BuildProof(id, 1, 99); err == nil {
		t.Error("uçtan ileri çıpa kabul edildi")
	}
	if _, err := c.BuildProof(id, 2, 3); err == nil {
		t.Error("fikir olmayan blok kabul edildi")
	}
	if _, err := c.BuildProof(id, 4, 3); err == nil {
		t.Error("ters aralık kabul edildi")
	}
	if _, err := c.BuildProof(Hash{1}, 1, 1); err == nil {
		t.Error("bilinmeyen fikir kabul edildi")
	}
}

func TestProofRejectsEasierThanNetworkFloor(t *testing.T) {
	c, id, _ := proofFixture(t)
	p, err := c.BuildProof(id, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	harder := TestParams()
	harder.GenesisBits = 0x1f0fffff // ağın en kolay hedefi, paketteki başlık hedefinden zor
	if _, err := VerifyProof(p, harder); err == nil {
		t.Fatal("ağın en kolay hedefinden kolay başlık kabul edilmemeli (sahte paket)")
	}
}
