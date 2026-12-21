package node

import (
	"testing"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

func TestInflightClaimsEachBlockOnce(t *testing.T) {
	s := newInflightSet()
	a, b := chain.Hash{1}, chain.Hash{2}
	now := time.Now()
	if got := s.claim([]chain.Hash{a, b}, now); len(got) != 2 {
		t.Fatalf("ilk eş iki bloğu da almalı: %d", len(got))
	}
	if got := s.claim([]chain.Hash{a, b}, now.Add(time.Second)); len(got) != 0 {
		t.Fatalf("ikinci eşten tekrar istenmemeli: %d", len(got))
	}
	s.release(a)
	if got := s.claim([]chain.Hash{a, b}, now.Add(2*time.Second)); len(got) != 1 || got[0] != a {
		t.Fatalf("yalnız serbest kalan blok yeniden istenmeli: %v", got)
	}
}

func TestInflightExpires(t *testing.T) {
	s := newInflightSet()
	a := chain.Hash{9}
	now := time.Now()
	s.claim([]chain.Hash{a}, now)
	if got := s.claim([]chain.Hash{a}, now.Add(inflightTTL+time.Second)); len(got) != 1 {
		t.Fatal("süresi dolan istek başka eşten yeniden istenebilmeli")
	}
	if s.len() != 1 {
		t.Fatalf("süresi dolan kayıt temizlenmeli: %d", s.len())
	}
}
