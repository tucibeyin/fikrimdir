package chain

import (
	"errors"
	"strings"
	"testing"
)

// Buluş kaydı başvuru harcı (patent) yakar: ücretsiz (spam) kotasına sayılmaz; sıradan hashcash'li fikir sayılır.
func TestBulusIsNotCountedAsFreeTx(t *testing.T) {
	A := keyOf(61)
	_, tel, pat := patentState(t, A)
	bulus := bulusTx(t, A, tel, pat, PatentFilingFee)
	if IsFreeTx(bulus, 0) {
		t.Fatal("harç yakan buluş işlemi ücretsiz kotaya sayılmamalı")
	}
	eser := freeMint(A, recPublic("sıradan fikir", ""))
	if !IsFreeTx(eser, 0) {
		t.Fatal("hashcash'li sıradan fikir ücretsiz sayılmalı")
	}
	if IsFreeTx(eser, MinFee(eser.Size())) {
		t.Fatal("asgari ücreti ödeyen işlem ücretsiz sayılmamalı")
	}
}

// Girdi toplamı uint64'ü taşıramaz (sessiz sarma, varlık korunumunu bozardı).
func TestInputSumOverflowRejected(t *testing.T) {
	A := keyOf(62)
	st := NewState()
	st.Height = 10
	tx := &Tx{Kind: KindNormal, Outputs: []Output{{Value: 1, Owner: pubOf(A)}}}
	for i := byte(0); i < 3; i++ {
		op := Outpoint{Tx: Hash{i + 1}}
		st.utxo[op] = Entry{Value: MaxMoney, Asset: AssetTelif, Owner: pubOf(A)}
		tx.Inputs = append(tx.Inputs, Input{Prev: op})
	}
	tx.Sigs = make([][64]byte, len(tx.Inputs))
	tx.Invalidate()
	for i := range tx.Inputs {
		tx.SignInput(i, A, TestnetMagic)
	}
	st.Magic = TestnetMagic
	if _, _, err := st.ApplyTx(tx); err == nil || !strings.Contains(err.Error(), "taşıyor") {
		t.Fatalf("taşan girdi toplamı reddedilmeli: %v", err)
	}
}

// Varlık başına çıktı toplamı: telif ve patent bağımsız sınırlanır (karışık toplam yanlış reddetmez).
func TestOutputSumBoundIsPerAsset(t *testing.T) {
	A := keyOf(63)
	tx := &Tx{Kind: KindNormal, Outputs: []Output{
		{Value: MaxMoney, Asset: AssetTelif, Owner: pubOf(A)},
		{Value: MaxMoney, Asset: AssetPatent, Owner: pubOf(A)},
	}}
	tx.Inputs = []Input{{Prev: Outpoint{Tx: Hash{9}}}}
	tx.Sigs = make([][64]byte, 1)
	if err := tx.CheckStateless(); err != nil && strings.Contains(err.Error(), "toplamı sınır") {
		t.Fatalf("varlıklar ayrı toplanmalı: %v", err)
	}
	tx.Outputs = append(tx.Outputs, Output{Value: 1, Asset: AssetTelif, Owner: pubOf(A)})
	if err := tx.CheckStateless(); err == nil || !strings.Contains(err.Error(), "toplamı sınır") {
		t.Fatalf("aynı varlıkta toplam sınırı aşılmamalı: %v", err)
	}
}

// Dışarıdan gelen kontrol noktası yalnız kendi zincirimizde yeterince derin, bildiğimiz bloklara konabilir
// (gelecekteki bir yüksekliğe sahte nokta enjekte etmek ağı kilitleyemez).
func TestNewCheckpointsMustBeKnownAndDeep(t *testing.T) {
	a, blocks := kaynakZincir(t, 8, 600)
	id := func(h int) Hash { return blocks[h-1].Header.ID() }
	if err := a.CheckNewCheckpoints(map[uint32]Hash{3: id(3)}, 2); err != nil {
		t.Fatalf("derin ve bilinen nokta kabul edilmeli: %v", err)
	}
	var fake Hash
	fake[0] = 0xAA
	for name, m := range map[string]map[uint32]Hash{
		"gelecek yükseklik": {9: fake},
		"uca fazla yakın":   {8: id(8)},
		"yanlış kimlik":     {3: fake},
	} {
		if err := a.CheckNewCheckpoints(m, 2); !errors.Is(err, ErrCheckpoint) {
			t.Fatalf("%s reddedilmeli: %v", name, err)
		}
	}
	// zaten uygulanmış nokta, tabloda yeniden gelince derinlik şartına takılmaz
	if err := a.SetCheckpoints(map[uint32]Hash{8: id(8)}); err != nil {
		t.Fatal(err)
	}
	if err := a.CheckNewCheckpoints(map[uint32]Hash{8: id(8)}, 2); err != nil {
		t.Fatalf("var olan nokta yeniden kabul edilmeli: %v", err)
	}
}

// Politika dışı (çok derin) dal başlık olarak bile alınmaz: eşitleme hedefi olmaz, bellek tutmaz.
func TestDeepBranchHeaderRejectedEarly(t *testing.T) {
	a, _ := kaynakZincir(t, 6, 600)
	_, fork := kaynakZincir(t, 9, 700)
	a.MaxReorg = 3
	if _, err := a.AddHeader(&fork[0].Header); !errors.Is(err, ErrDeepReorg) {
		t.Fatalf("derin dalın başlığı ErrDeepReorg ile reddedilmeli: %v", err)
	}
	if a.BestHeaderHeight() != 6 || a.Has(fork[0].Header.ID()) {
		t.Fatal("reddedilen dal kaydedilmemeli")
	}
}

// SetCheckpoints yeni nokta yüklenince çelişen yan dalı geçersiz sayar (eşitleme hedefi o dalda takılı kalmaz).
func TestSetCheckpointsInvalidatesConflictingSideBranch(t *testing.T) {
	a, blocks := kaynakZincir(t, 4, 600)
	_, fork := kaynakZincir(t, 2, 700) // daha az iş: yan dal olarak kalır
	for _, b := range fork {
		if err := a.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.SetCheckpoints(map[uint32]Hash{2: blocks[1].Header.ID()}); err != nil {
		t.Fatal(err)
	}
	if err := a.AddBlock(fork[1]); err == nil {
		t.Fatal("kontrol noktasıyla çelişen yan dal blok olarak yeniden kabul edilmemeli")
	}
}

// Eski yan dallar bellekten atılır (her 32 blokta bir).
func TestStaleSideBranchesArePruned(t *testing.T) {
	c, gt := newTestChain()
	c.MaxReorg = 4
	var main []*Block
	pt := gt
	for i := 0; i < 3; i++ {
		b := mineBlock(t, c, pt, nil, 600)
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
		main = append(main, b)
		pt = b.Header.Time
	}
	_, fork := kaynakZincir(t, 2, 700)
	for _, b := range fork {
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	if !c.Has(fork[0].Header.ID()) {
		t.Fatal("yan dal önce bilinmeli")
	}
	for i := 0; i < 40; i++ {
		b := mineBlock(t, c, pt, nil, 600)
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
		pt = b.Header.Time
	}
	if c.Has(fork[0].Header.ID()) {
		t.Fatal("eski yan dal bellekten atılmalıydı")
	}
	if c.Has(main[0].Header.ID()) == false {
		t.Fatal("ana zincir korunmalı")
	}
}
