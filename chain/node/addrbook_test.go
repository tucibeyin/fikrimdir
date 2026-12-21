package node

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAddrBookPrefixQuotaAndExemption(t *testing.T) {
	a := newAddrBook("")
	for i := 1; i <= 20; i++ { // aynı /16'dan 20 adres: yalnız maxPerPrefix kadarı girer
		a.add("203.0.113." + itoa(i) + ":7717")
	}
	if _, fresh := a.size(); fresh != maxPerPrefix {
		t.Fatalf("/16 kotası: %d", fresh)
	}
	b := newAddrBook("")
	for i := 1; i <= 20; i++ { // özel ağ (WireGuard) kotaya tabi değildir
		b.add("10.10.0." + itoa(i) + ":7717")
	}
	if _, fresh := b.size(); fresh != 20 {
		t.Fatalf("özel ağ muaf olmalı: %d", fresh)
	}
}

func TestAddrBookTriedWinsAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "peers.json")
	a := newAddrBook(path)
	a.add("198.51.100.5:7717")
	a.add("192.0.2.9:7717")
	a.markTried("198.51.100.5:7717")
	if tr, fr := a.size(); tr != 1 || fr != 1 {
		t.Fatalf("tried/fresh: %d/%d", tr, fr)
	}
	if got := a.pick(1); len(got) != 1 || got[0] != "198.51.100.5:7717" {
		t.Fatalf("önce tried seçilmeli: %v", got)
	}
	if err := a.save(); err != nil {
		t.Fatal(err)
	}
	b := newAddrBook(path)
	b.load()
	if tr, fr := b.size(); tr != 1 || fr != 1 {
		t.Fatalf("yükleme sonrası tried/fresh: %d/%d", tr, fr)
	}
}

func TestAddrBookRejectsGarbage(t *testing.T) {
	a := newAddrBook("")
	a.add("adres-degil")
	if tr, fr := a.size(); tr+fr != 0 {
		t.Fatal("geçersiz adres girmemeli")
	}
	a.load() // yol boşken sessiz
}

func TestAddrBookTriedPrefixQuota(t *testing.T) {
	a := newAddrBook("")
	for i := 1; i <= 20; i++ {
		a.markTried("203.0.113." + itoa(i) + ":7717")
	}
	if tr, _ := a.size(); tr != maxPerPrefix {
		t.Fatalf("tried /16 kotası: %d", tr)
	}
	a.markTried("198.51.100.1:7717") // başka alt ağ etkilenmez
	if tr, _ := a.size(); tr != maxPerPrefix+1 {
		t.Fatalf("başka /16 kotadan etkilenmemeli: %d", tr)
	}
}

func TestAddrBookBanPersistsAndExpires(t *testing.T) {
	path := filepath.Join(t.TempDir(), "peers.json")
	a := newAddrBook(path)
	a.ban("203.0.113.9", time.Hour)
	a.ban("203.0.113.10", -time.Second) // süresi dolmuş: yazılmaz
	if !a.isBanned("203.0.113.9") || a.isBanned("203.0.113.10") {
		t.Fatal("yasak durumu yanlış")
	}
	if err := a.save(); err != nil {
		t.Fatal(err)
	}
	b := newAddrBook(path)
	b.load()
	if !b.isBanned("203.0.113.9") || b.isBanned("203.0.113.10") {
		t.Fatal("yasak yeniden başlatmada korunmalı, süresi dolan korunmamalı")
	}
}
