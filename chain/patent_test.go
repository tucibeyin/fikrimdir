package chain

import (
	"crypto/ed25519"
	"testing"
)

// patentState, A'ya hem telif hem patent ödülü olan, olgunlaşmış bir durum kurar.
func patentState(t *testing.T, a ed25519.PrivateKey) (*State, Owned, Owned) {
	t.Helper()
	st := NewState()
	for h := uint32(1); h <= 2; h++ {
		st.Height = h
		if _, err := st.ApplyCoinbase(testCoinbase(h, pubOf(a), nil), Subsidy(h)); err != nil {
			t.Fatal(err)
		}
	}
	st.Height = 2 + CoinbaseMaturity
	var tel, pat Owned
	for _, o := range st.OwnedBy(pubOf(a)) {
		if o.Asset == AssetTelif && tel.Value == 0 {
			tel = o
		}
		if o.Asset == AssetPatent && pat.Value == 0 {
			pat = o
		}
	}
	if tel.Value == 0 || pat.Value == 0 {
		t.Fatal("telif ve patent ödülü bekleniyordu")
	}
	return st, tel, pat
}

// bulusTx, buluş türü bir fikir yazar; patent paranın burn kadarını yakar (burn=PatentFilingFee doğru harçtır).
func bulusTx(t *testing.T, a ed25519.PrivateKey, tel, pat Owned, burn uint64) *Tx {
	t.Helper()
	rec := recPublic("bir buluşun teknik tarifi", "")
	rec.Class = ClassBulus
	tx := &Tx{Kind: KindNormal, Inputs: []Input{{pat.Out}, {tel.Out}}, Outputs: []Output{
		{Owner: pubOf(a), Rec: rec},
		{Value: pat.Value - burn, Asset: AssetPatent, Owner: pubOf(a)},
		{Value: 1, Owner: pubOf(a)},
	}}
	tx.Sigs = make([][64]byte, 2)
	fee := MinFee(tx.Size())
	tx.Outputs[2].Value = tel.Value - fee
	tx.Invalidate()
	tx.SignInput(0, a, TestnetMagic)
	tx.SignInput(1, a, TestnetMagic)
	return tx
}

func TestBulusFikirBurnsPatentFiling(t *testing.T) {
	A := keyOf(51)
	st, tel, pat := patentState(t, A)
	tx := bulusTx(t, A, tel, pat, PatentFilingFee)
	if _, _, err := st.ApplyTx(tx); err != nil {
		t.Fatal("doğru harçla buluş yazılamadı:", err)
	}
	f, ok := st.Fikir(DeriveFikirID(tx.ID(), 0))
	if !ok || f.Fikir.Class != ClassBulus {
		t.Fatalf("fikir sınıfı buluş olmalı: %+v", f.Fikir)
	}
	if got := st.Balance(pubOf(A), AssetPatent); got != 2*PatentSubsidy(1)-PatentFilingFee {
		t.Fatalf("patent bakiyesi %d: harç yakılmadı", got)
	}
}

func TestBulusWithoutOrWrongFilingRejected(t *testing.T) {
	A := keyOf(52)
	st, tel, pat := patentState(t, A)
	for _, burn := range []uint64{0, PatentFilingFee - 1, PatentFilingFee + 1} {
		if _, _, err := st.ApplyTx(bulusTx(t, A, tel, pat, burn)); err == nil {
			t.Fatalf("harç %d kabul edildi", burn)
		}
	}
	// serbest mint (girdisiz) ile buluş yazılamaz: patent girdisi yok
	rec := recPublic("harçsız buluş", "")
	rec.Class = ClassBulus
	if _, _, err := st.ApplyTx(freeMint(A, rec)); err == nil {
		t.Fatal("girdisiz buluş kabul edildi")
	}
}

func TestPatentCannotBeCreatedFromTelifOrNothing(t *testing.T) {
	A := keyOf(53)
	st, tel, _ := patentState(t, A)
	// telif girdisinden patent çıktısı üretmek (varlık dönüşümü) yasak
	tx := &Tx{Kind: KindNormal, Inputs: []Input{{tel.Out}}, Outputs: []Output{{Value: CoinUnit, Asset: AssetPatent, Owner: pubOf(A)}, {Value: 1, Owner: pubOf(A)}}}
	tx.Sigs = make([][64]byte, 1)
	tx.Outputs[1].Value = tel.Value - CoinUnit - MinFee(tx.Size())
	tx.Invalidate()
	tx.SignInput(0, A, TestnetMagic)
	if _, _, err := st.ApplyTx(tx); err == nil {
		t.Fatal("telifden patent üretildi")
	}
}

func TestPatentSubsidySchedule(t *testing.T) {
	if PatentSubsidy(0) != InitialSubsidy/10 || PatentSubsidy(HalvingInterval) != InitialSubsidy/20 {
		t.Fatal("patent ödülü telifin onda biri olmalı ve aynı yarılanmaya uymalı")
	}
	if PatentSubsidy(8*HalvingInterval) <= PatentTailSubsidy || PatentSubsidy(9*HalvingInterval) != PatentTailSubsidy ||
		PatentSubsidy(1<<31) != PatentTailSubsidy {
		t.Fatal("patent kuyruk ödülü 9. yarılanmadan itibaren sabit olmalı")
	}
	if PatentFounderPremine*10 != FounderPremine {
		t.Fatal("patent kurucu payı telifin onda biri olmalı")
	}
}

func TestCoinbaseNeedsBothAssets(t *testing.T) {
	A := keyOf(54)
	st := NewState()
	st.Height = 1
	one := &Tx{Kind: KindCoinbase, Height: 1, Outputs: []Output{{Value: Subsidy(1), Owner: pubOf(A)}}}
	if _, err := st.ApplyCoinbase(one, Subsidy(1)); err == nil {
		t.Fatal("tek çıktılı coinbase kabul edildi")
	}
	bad := testCoinbase(1, pubOf(A), nil)
	bad.Outputs[1].Value++ // patent ödülü fazla
	bad.Invalidate()
	if _, err := st.ApplyCoinbase(bad, Subsidy(1)); err == nil {
		t.Fatal("fazla patent ödülü kabul edildi")
	}
}
