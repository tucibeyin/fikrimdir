package node

import (
	"errors"
	"fmt"
	"testing"

	"github.com/tucibeyin/fikrimdir/chain"
)

// Dürüst eşler yerel saat, disk, yarış ve dolu havuz yüzünden cezalandırılmamalı; geçersiz veri cezalandırılmalı.
func TestBenignRejectClassification(t *testing.T) {
	for _, err := range []error{chain.ErrTimeTooNew, chain.ErrStorage, chain.ErrUnknownInput, ErrPoolFull, ErrPoolConflict,
		fmt.Errorf("sarılmış: %w", chain.ErrUnknownInput)} {
		if !benignReject(err) {
			t.Fatalf("iyi huylu sayılmalı: %v", err)
		}
	}
	for _, err := range []error{errors.New("PoW hedefi sağlamıyor"), errors.New("merkle kökü uyuşmuyor"), chain.ErrInvalidBody} {
		if benignReject(err) {
			t.Fatalf("nesnel olarak geçersiz veri cezalandırılmalı: %v", err)
		}
	}
}

func TestAddOrphanIsBoundedByCountAndBytes(t *testing.T) {
	n := &Node{orphans: map[chain.Hash]*chain.Block{}}
	for i := 0; i < maxOrphans*2; i++ {
		b := &chain.Block{Header: chain.Header{Version: 1, Height: uint32(i), PrevID: chain.Hash{byte(i), byte(i >> 8)}}}
		n.addOrphan(b)
	}
	if len(n.orphans) > maxOrphans || len(n.orphanOrder) != len(n.orphans) {
		t.Fatalf("yetim sayısı sınırlı olmalı: %d/%d", len(n.orphans), len(n.orphanOrder))
	}
	if n.orphanBytes < 0 {
		t.Fatal("bayt sayacı negatife düşmemeli")
	}
}
