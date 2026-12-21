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

// Dışarıdan gelen tablo süzülür: yalnız bildiğimiz ve yeterince derin noktalar uygulanır; gelecek/derin olmayanlar yok
// sayılır (sahte gelecek noktası ağı kilitleyemez, yeni düğüm kademeli alır); çelişki tümünü reddeder.
func TestFilterNewCheckpoints(t *testing.T) {
	a, blocks := kaynakZincir(t, 8, 600)
	id := func(h int) Hash { return blocks[h-1].Header.ID() }
	var fake Hash
	fake[0] = 0xAA
	got, err := a.FilterNewCheckpoints(map[uint32]Hash{3: id(3), 7: id(7), 9: fake}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[3] != id(3) { // 7 uca fazla yakın, 9 gelecek: yok sayıldı
		t.Fatalf("yalnız derin ve bilinen nokta alınmalı: %v", got)
	}
	if _, err := a.FilterNewCheckpoints(map[uint32]Hash{3: fake}, 2); !errors.Is(err, ErrCheckpoint) {
		t.Fatalf("bildiğimiz yükseklikte yanlış kimlik reddedilmeli: %v", err)
	}
	if err := a.SetCheckpoints(map[uint32]Hash{3: id(3)}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.FilterNewCheckpoints(map[uint32]Hash{3: id(4)}, 2); !errors.Is(err, ErrCheckpoint) {
		t.Fatalf("mevcut noktayı değiştirme reddedilmeli: %v", err)
	}
	// yeni düğüm (kısa zincir): sunucudaki yüksek noktalar yok sayılır, hata değildir
	b, _ := kaynakZincir(t, 2, 600)
	if got, err := b.FilterNewCheckpoints(map[uint32]Hash{3: id(3), 8: id(8)}, 2); err != nil || len(got) != 0 {
		t.Fatalf("henüz eşitlenmemiş düğüm hata vermemeli, nokta almamalı: %v %v", got, err)
	}
}

// Reorg sonrası bayatlayan çatal noktası yeniden hesaplanır (önbellek yanlış derinlik vermez).
func TestForkPointRecomputedAfterReorg(t *testing.T) {
	a, _ := kaynakZincir(t, 4, 600)
	a.MaxReorg = 20
	_, fork := kaynakZincir(t, 7, 700) // genesis'ten çatallanan, daha çok işli dal: reorg olur
	for _, b := range fork {
		if err := a.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	if _, h := a.Tip(); h != 7 {
		t.Fatalf("reorg sonrası uç 7 olmalı: %d", h)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// eski dalın bir düğümü artık ana zincirde değil: çatal noktası genesis'e (0) çözülmeli
	for _, n := range a.nodes {
		if !a.onMainLocked(n) && n.height >= 2 {
			if f := a.forkPointLocked(n); f.height != 0 {
				t.Fatalf("eski dalın çatal noktası 0 olmalı, %d", f.height)
			}
		}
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

// Yan dal gövdeleri bayt tavanını aşınca en az işli yaprak atılır; ana zincir ve bağımlılık bozulmaz, dal yeniden alınabilir.
func TestSideBranchBodyCapEvictsLeaf(t *testing.T) {
	a, _ := kaynakZincir(t, 6, 600)
	_, fork := kaynakZincir(t, 3, 700)      // yan dal (daha az iş)
	a.MaxSideBytes = fork[0].BodySize() + 1 // en çok bir yan gövde sığar
	for _, b := range fork[:2] {
		if err := a.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	if !a.Has(fork[0].Header.ID()) || a.Has(fork[1].Header.ID()) {
		t.Fatal("tavan aşılınca yaprak (fork[1]) atılmalı, ebeveyni (fork[0]) kalmalı")
	}
	if _, h := a.Tip(); h != 6 {
		t.Fatalf("ana zincir etkilenmemeli: %d", h)
	}
	// atılan dal ağdan yeniden alınabilir: tavan açılınca aynı blok yeniden kabul edilir
	a.MaxSideBytes = 96 << 20
	if err := a.AddBlock(fork[1]); err != nil {
		t.Fatalf("atılan yan dal yeniden kabul edilmeli: %v", err)
	}
	if !a.Has(fork[1].Header.ID()) {
		t.Fatal("yan dal yeniden bilinmeli")
	}
}

// Yan dalın ucundaki gövdesiz (başlık) çocuk, gövdeli ebeveynlerin tavandan kurtulmasını sağlamaz.
func TestSideCapNotBypassedByHeaderOnlyChild(t *testing.T) {
	a, _ := kaynakZincir(t, 6, 600)
	_, fork := kaynakZincir(t, 3, 700)
	a.MaxSideBytes = 1 << 40 // önce sığdır
	for _, b := range fork[:2] {
		if err := a.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.AddHeader(&fork[2].Header); err != nil { // ucu gövdesiz başlıkla uzat
		t.Fatal(err)
	}
	a.MaxSideBytes = 1 // şimdi tavanı düşür ve uygula
	a.mu.Lock()
	a.enforceSideCapLocked()
	for _, n := range a.nodes {
		if !a.onMainLocked(n) && n.b != nil {
			a.mu.Unlock()
			t.Fatalf("gövdeli yan dal düğümü kaldı (yükseklik %d)", n.height)
		}
	}
	a.mu.Unlock()
	// gövdesi atılan düğümler başlık olarak kalır ve gövde yeniden alınabilir
	if err := a.AddBlock(fork[0]); err != nil {
		t.Fatalf("gövde yeniden kabul edilmeli: %v", err)
	}
}

// extend, prefix bloklarını yeni bir zincire ekler ve dt aralıklı n blok daha üretir (eklenenleri verir).
func extend(t *testing.T, prefix []*Block, n int, dt uint64) []*Block {
	t.Helper()
	c, gt := newTestChain()
	pt := gt
	for _, b := range prefix {
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
		pt = b.Header.Time
	}
	var out []*Block
	for i := 0; i < n; i++ {
		b := mineBlock(t, c, pt, nil, dt)
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
		out = append(out, b)
		pt = b.Header.Time
	}
	return out
}

// Çift reorg: 4A yan dala düşerken ebeveyni 3A ana zincire girer; çatal noktası 3 olmalı (eski önbellek 2 derdi).
func TestForkPointExactAfterDoubleReorg(t *testing.T) {
	common := extend(t, nil, 2, 600)
	b3 := extend(t, common, 1, 650)                                         // 3B
	a34 := extend(t, common, 2, 600)                                        // 3A, 4A
	c45 := extend(t, append(append([]*Block{}, common...), a34[0]), 2, 700) // 4C, 5C (3A üstünde)
	a, _ := newTestChain()
	a.MaxReorg = 20
	add := func(bs ...*Block) {
		for _, b := range bs {
			if err := a.AddBlock(b); err != nil {
				t.Fatal(err)
			}
		}
	}
	add(common...)
	add(b3...)  // ana: 1,2,3B
	add(a34...) // 3A,4A daha çok iş: ana 1,2,3A,4A
	add(c45...) // 4C,5C: ana 1,2,3A,4C,5C ; 4A yan dalda
	if _, h := a.Tip(); h != 5 {
		t.Fatalf("uç 5 olmalı: %d", h)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	n4A := a.nodes[a34[1].Header.ID()]
	if n4A == nil || a.onMainLocked(n4A) {
		t.Fatal("4A yan dalda olmalı")
	}
	if f := a.forkPointLocked(n4A); f.height != 3 {
		t.Fatalf("4A'nın çatal noktası 3 olmalı, %d", f.height)
	}
}
