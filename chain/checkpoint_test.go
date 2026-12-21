package chain

import (
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestParseCheckpoints(t *testing.T) {
	id := strings.Repeat("ab", 32)
	m, err := ParseCheckpoints(strings.NewReader("# not\n\n36 " + id + "\n72 " + id + "\n"))
	if err != nil || len(m) != 2 || hex.EncodeToString(func() []byte { h := m[36]; return h[:] }()) != id {
		t.Fatalf("geçerli dosya okunamadı: %v %v", m, err)
	}
	for _, bad := range []string{"36", "x " + id, "0 " + id, "36 zz", "36 " + id[:62], "36 " + id + "\n36 " + strings.Repeat("cd", 32)} {
		if _, err := ParseCheckpoints(strings.NewReader(bad)); err == nil {
			t.Fatalf("geçersiz satır kabul edildi: %q", bad)
		}
	}
}

// Kontrol noktası: noktadaki blok başka bir blokla (başlık dahil) değiştirilemez; noktanın altından çatallanan,
// daha çok işli dal da reddedilir.
func TestCheckpointBlocksConflictingBranch(t *testing.T) {
	a, blocks := kaynakZincir(t, 6, 600)
	_, fork := kaynakZincir(t, 9, 700)
	if err := a.SetCheckpoints(map[uint32]Hash{3: blocks[2].Header.ID()}); err != nil {
		t.Fatal(err)
	}
	var err error
	for _, b := range fork {
		if err = a.AddBlock(b); err != nil {
			break
		}
	}
	if !errors.Is(err, ErrCheckpoint) {
		t.Fatalf("kontrol noktasıyla çelişen dal ErrCheckpoint ile reddedilmeli: %v", err)
	}
	if _, h := a.Tip(); h != 6 {
		t.Fatalf("zincir değişmemeli: yükseklik %d", h)
	}
	if _, e := a.AddHeader(&fork[2].Header); !errors.Is(e, ErrCheckpoint) {
		t.Fatalf("çelişen başlık ErrCheckpoint ile reddedilmeli: %v", e)
	}
}

// Kontrol noktası olmayan ağda aynı dal kabul edilir (test, kuralın yalnızca nokta varken devreye girdiğini gösterir).
func TestNoCheckpointAllowsReorg(t *testing.T) {
	a, _ := kaynakZincir(t, 6, 600)
	_, fork := kaynakZincir(t, 9, 700)
	a.MaxReorg = 20
	for _, b := range fork {
		if err := a.AddBlock(b); err != nil {
			t.Fatal(err)
		}
	}
	if _, h := a.Tip(); h != 9 {
		t.Fatalf("daha uzun dal kabul edilmeli: %d", h)
	}
}

// Mevcut zincirle çelişen tablo reddedilir ve eski tablo korunur.
func TestSetCheckpointsRejectsConflictingTable(t *testing.T) {
	a, blocks := kaynakZincir(t, 6, 600)
	good := map[uint32]Hash{2: blocks[1].Header.ID()}
	if err := a.SetCheckpoints(good); err != nil {
		t.Fatal(err)
	}
	var wrong Hash
	wrong[0] = 1
	if err := a.SetCheckpoints(map[uint32]Hash{4: wrong, 5: blocks[4].Header.ID()}); err == nil || !errors.Is(err, ErrCheckpoint) {
		t.Fatalf("çelişen tablo reddedilmeli: %v", err)
	}
	if got := a.Checkpoints(); len(got) != 1 || got[2] != good[2] {
		t.Fatalf("eski tablo korunmalı: %v", got)
	}
}
