package chain

import (
	"crypto/ed25519"
	"testing"
)

// Zincir sayacı: fikir her işlemde (KEEP/UPDATE) yer aldığında kendiliğinden +1 olur; NEW'de 0'dır.
func TestFikirCounterBumps(t *testing.T) {
	A, B := keyOf(1), keyOf(2)
	st, coins := fundedState(t, A)
	m := freeMint(A, recPublic("sayaç denemesi", ""))
	if _, _, err := st.ApplyTx(m); err != nil {
		t.Fatal(err)
	}
	iid := DeriveFikirID(m.ID(), 0)
	if o, _ := st.Fikir(iid); o.Fikir.Counter != 0 {
		t.Fatalf("yeni fikir sayacı %d, 0 beklenir", o.Fikir.Counter)
	}
	owner := A
	for want := uint64(1); want <= 3; want++ {
		fikir, _ := st.Fikir(iid)
		fee := st.OwnedBy(pubOf(A))
		var feeCoin Owned
		for _, o := range fee {
			if !o.HasFikir && o.Asset == AssetTelif && o.Value > 2*CoinUnit {
				feeCoin = o
				break
			}
		}
		next := B
		if pubOf(owner) == pubOf(B) {
			next = A
		}
		tr := spend(t, []Owned{fikir, feeCoin}, []ed25519.PrivateKey{owner, A},
			[]Output{{Owner: pubOf(next), Rec: Record{Kind: RecKeep, FikirID: iid}}}, pubOf(A))
		if _, _, err := st.ApplyTx(tr); err != nil {
			t.Fatal("devir", err)
		}
		owner = next
		if o, _ := st.Fikir(iid); o.Fikir.Counter != want {
			t.Fatalf("sayaç %d, beklenen %d", o.Fikir.Counter, want)
		}
	}
	_ = coins
}

func TestBumpSaturates(t *testing.T) {
	if bump(^uint64(0)) != ^uint64(0) || bump(41) != 42 {
		t.Fatal("bump")
	}
}

// Kurucu payı: genesis'te dört kilitli çıktı; kilit yüksekliğinden önce harcanamaz, sonra harcanır.
func TestFounderPremineLocked(t *testing.T) {
	F := keyOf(9)
	p := TestParams()
	p.Founder = pubOf(F)
	c := New(p)
	var total uint64
	for k := 0; k < VestTranches; k++ { // telif dilimleri
		e, ok := c.state.utxo[GenesisOutpoint(k)]
		if !ok || e.Lock != uint32(k+1)*VestInterval || e.Owner != p.Founder {
			t.Fatalf("dilim %d yanlış: %+v", k, e)
		}
		total += e.Value
	}
	if total != FounderPremine || c.Balance(p.Founder, AssetTelif) != FounderPremine || c.Balance(p.Founder, AssetPatent) != PatentFounderPremine {
		t.Fatalf("kurucu payı %d, beklenen %d", total, FounderPremine)
	}
	if FounderPremine != 1_050_000_000*CoinUnit {
		t.Fatalf("kurucu payı 1,05 milyar olmalı")
	}
	mk := func() *Tx {
		in := []Owned{{Out: GenesisOutpoint(0), Entry: c.state.utxo[GenesisOutpoint(0)]}}
		return spend(t, in, []ed25519.PrivateKey{F}, []Output{{Value: CoinUnit, Owner: pubOf(keyOf(3))}}, p.Founder)
	}
	c.state.Height = VestInterval - 1
	if _, _, err := c.state.ApplyTx(mk()); err == nil {
		t.Fatal("kilitli dilim harcandı")
	}
	c.state.Height = VestInterval
	if _, _, err := c.state.ApplyTx(mk()); err != nil {
		t.Fatal("açılmış dilim harcanamadı:", err)
	}
	// kurucu özeti genesis kimliğine girer
	q := TestParams()
	if New(q).tip.id == c.tip.id {
		t.Fatal("kurucu genesis kimliğini etkilemeli")
	}
}
