package wallet

import (
	"bytes"
	"crypto/ed25519"
	"strings"
	"testing"

	"github.com/tucibeyin/fikrimdir/chain"
)

func TestAddressAndDerivation(t *testing.T) {
	m := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon art"
	if _, err := NormalizeMnemonic(m); err != nil {
		t.Fatal(err)
	}
	k0, k0b, k1 := DeriveKey(m, 0), DeriveKey(m, 0), DeriveKey(m, 1)
	if !bytes.Equal(k0, k0b) || bytes.Equal(k0, k1) {
		t.Fatal("türetim deterministik ve indekse bağlı olmalı")
	}
	a := Address(Pub(k0))
	got, err := ParseAddress(a)
	if err != nil || got != Pub(k0) {
		t.Fatalf("adres gidiş-dönüş: %v", err)
	}
	bad := []byte(a)
	bad[len(bad)-1] ^= 1
	if _, err := ParseAddress(string(bad)); err == nil {
		t.Fatal("bozuk adres kabul edildi")
	}
}

func TestKeystore(t *testing.T) {
	p := t.TempDir() + "/w.json"
	if err := Save(p, "kelimeler", "parola"); err != nil {
		t.Fatal(err)
	}
	if m, err := Load(p, "parola"); err != nil || m != "kelimeler" {
		t.Fatal("yükleme", err)
	}
	if _, err := Load(p, "yanlış"); err == nil {
		t.Fatal("yanlış parola kabul edildi")
	}
}

func TestSealUnseal(t *testing.T) {
	b, err := Seal("kelimeler", "parola")
	if err != nil {
		t.Fatal(err)
	}
	if m, err := Unseal(b, "parola"); err != nil || m != "kelimeler" {
		t.Fatal("açma", err)
	}
	if _, err := Unseal(b, "yanlış"); err == nil {
		t.Fatal("yanlış parola kabul edildi")
	}
	if _, err := Unseal([]byte("{"), "p"); err == nil {
		t.Fatal("bozuk veri kabul edildi")
	}
	if _, err := Seal("x", ""); err == nil {
		t.Fatal("boş parola kabul edildi")
	}
}

func TestUseMainnetSetsNetwork(t *testing.T) {
	old := net
	defer func() { net = old }()
	UseMainnet()
	if Network() != [5]byte{'f', 'i', 'k', 'i', 'r'} {
		t.Fatalf("ağ kimliği %q", Network())
	}
}

// Kurucu payı kilidi: kilitli çıktı para girdisi olarak seçilmemeli (yoksa kurucu cüzdan hiç ödeme yapamaz).
func TestSpendableAtRespectsVestingLockAndMaturity(t *testing.T) {
	locked := Coin{Value: 100, Lock: 52_500}
	if locked.SpendableAt(52_499) || !locked.SpendableAt(52_500) {
		t.Fatal("kilit yüksekliği: tam kilit yüksekliğinde açılmalı")
	}
	cb := Coin{Value: 100, Coinbase: true, Born: 10}
	if cb.SpendableAt(10+chain.CoinbaseMaturity-1) || !cb.SpendableAt(10+chain.CoinbaseMaturity) {
		t.Fatal("COINBASE olgunluğu")
	}
	if (Coin{Value: 100, Fikir: &FikirView{}}).SpendableAt(1_000_000) || (Coin{}).SpendableAt(1_000_000) {
		t.Fatal("fikirli ve sıfır değerli çıktı para girdisi olamaz")
	}
}

func TestParseAddressRejectsMixedCase(t *testing.T) {
	var pub [32]byte
	pub[0], pub[31] = 7, 9
	a := Address(pub)
	if got, err := ParseAddress(a); err != nil || got != pub {
		t.Fatalf("küçük harf: %v", err)
	}
	if got, err := ParseAddress(strings.ToUpper(a)); err != nil || got != pub {
		t.Fatalf("büyük harf kabul edilmeli: %v", err)
	}
	mixed := strings.ToUpper(a[:6]) + a[6:]
	if _, err := ParseAddress(mixed); err == nil {
		t.Fatal("karışık harf reddedilmeliydi")
	}
}

func TestCheckBidAmountsRejectsOverflow(t *testing.T) {
	if err := checkBidAmounts(&Bid{Price: 10, Fee: 2000}); err != nil {
		t.Fatal(err)
	}
	if err := checkBidAmounts(&Bid{Price: ^uint64(0), Fee: 2}); err == nil {
		t.Fatal("taşan fiyat reddedilmeli")
	}
	if err := checkBidAmounts(&Bid{Price: 1, Fee: chain.MaxMoney + 1}); err == nil {
		t.Fatal("aşırı ücret reddedilmeli")
	}
}

func swapTx(buyer, seller [32]byte, id chain.Hash, outs ...chain.Output) *chain.Tx {
	keep := chain.Output{Value: 5, Asset: chain.AssetTelif, Owner: buyer, Rec: chain.Record{Kind: chain.RecKeep, FikirID: id}}
	return &chain.Tx{Kind: chain.KindNormal, Outputs: append([]chain.Output{keep, {Value: 100, Owner: seller}}, outs...)}
}

func TestCheckSwapAmountsPerAsset(t *testing.T) {
	buyer, seller := [32]byte{1}, [32]byte{2}
	id := chain.Hash{7}
	bid := &Bid{Price: 100, Fee: 10}
	// fikir çıktısı 5 TELIF taşıyor; alıcı 105 TELIF veriyor: fiyat 100, ücret 5 (≤10)
	if _, err := checkSwapAmounts(swapTx(buyer, seller, id), id, buyer, bid, chain.AssetTelif, 5, 105); err != nil {
		t.Fatalf("doğru takas reddedildi: %v", err)
	}
	cases := map[string]func() error{
		"alıcı dışına fazla telif": func() error {
			_, err := checkSwapAmounts(swapTx(buyer, seller, id, chain.Output{Value: 1, Owner: seller}), id, buyer, bid, chain.AssetTelif, 5, 106)
			return err
		},
		"patent satıcıya": func() error {
			tx := swapTx(buyer, seller, id, chain.Output{Value: 3, Asset: chain.AssetPatent, Owner: seller})
			_, err := checkSwapAmounts(tx, id, buyer, bid, chain.AssetPatent, 3, 105)
			return err
		},
		"ücret aşımı": func() error {
			_, err := checkSwapAmounts(swapTx(buyer, seller, id), id, buyer, bid, chain.AssetTelif, 5, 130)
			return err
		},
		"fazladan fikir kaydı": func() error {
			extra := chain.Output{Value: 1, Owner: seller, Rec: chain.Record{Kind: chain.RecNew}}
			_, err := checkSwapAmounts(swapTx(buyer, seller, id, extra), id, buyer, bid, chain.AssetTelif, 5, 106)
			return err
		},
		"patent korunmuyor (girdi çıktıdan fazla)": func() error {
			// fikir çıktısı 9 PATENT taşıyor ama işlem alıcıya yalnız 5 PATENT veriyor
			keep := chain.Output{Value: 5, Asset: chain.AssetPatent, Owner: buyer, Rec: chain.Record{Kind: chain.RecKeep, FikirID: id}}
			tx := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{keep, {Value: 100, Owner: seller}}}
			_, err := checkSwapAmounts(tx, id, buyer, bid, chain.AssetPatent, 9, 105)
			return err
		},
		"fikir alıcıya gitmiyor": func() error {
			tx := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{{Value: 100, Owner: seller}}}
			_, err := checkSwapAmounts(tx, id, buyer, bid, chain.AssetTelif, 5, 105)
			return err
		},
	}
	for name, f := range cases {
		if f() == nil {
			t.Errorf("%s: kabul edildi", name)
		}
	}
	// patent taşıyan fikir çıktısı alıcıya olduğu gibi geçebilir
	keep := chain.Output{Value: 9, Asset: chain.AssetPatent, Owner: buyer, Rec: chain.Record{Kind: chain.RecKeep, FikirID: id}}
	tx := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{keep, {Value: 100, Owner: seller}}}
	if _, err := checkSwapAmounts(tx, id, buyer, bid, chain.AssetPatent, 9, 105); err != nil {
		t.Fatalf("patent taşıyan fikir takası reddedildi: %v", err)
	}
}

func TestBuildRejectsTooManyInputsAndKeepsBurnPerCall(t *testing.T) {
	w := &Wallet{privs: []ed25519.PrivateKey{DeriveKey("test", 0)}}
	var coins []Coin
	for i := 0; i < chain.MaxInputs+1; i++ {
		coins = append(coins, Coin{Out: chain.Outpoint{Tx: chain.Hash{byte(i + 1)}}, Value: 10, Asset: chain.AssetTelif})
	}
	if _, err := w.build(coins, []chain.Output{{Value: 1, Owner: w.Pub(0)}}, 0, 0); err == nil {
		t.Fatal("MaxInputs'tan fazla girdi reddedilmeli")
	}
	pat := []Coin{{Out: chain.Outpoint{Tx: chain.Hash{200}}, Value: 5 * chain.PatentFilingFee, Asset: chain.AssetPatent}}
	tx, err := w.build(pat, []chain.Output{{Value: 1, Asset: chain.AssetPatent, Owner: w.Pub(0)}}, 0, chain.PatentFilingFee)
	if err != nil {
		t.Fatal(err)
	}
	var out uint64
	for _, o := range tx.Outputs {
		if o.Asset == chain.AssetPatent {
			out += o.Value
		}
	}
	if out != 5*chain.PatentFilingFee-chain.PatentFilingFee { // harç yakıldı, kalan para üstü
		t.Fatalf("patent çıktı toplamı %d: harç yakılmadı", out)
	}
	if w.Class != 0 { // alan paylaşımı yok: burn artık parametre
		t.Fatal("beklenmeyen durum")
	}
}
