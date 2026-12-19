package wallet

import (
	"bytes"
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
