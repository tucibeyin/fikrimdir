package wallet

import (
	"bytes"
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
	old := chain.Network
	defer func() { chain.Network = old }()
	UseMainnet()
	if chain.Network != [4]byte{'F', 'K', 'M', 'D'} {
		t.Fatalf("ağ kimliği %q", chain.Network)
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
