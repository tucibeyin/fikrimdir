package chain

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ErrCheckpoint, bir bloğun ya da dalın kontrol noktalarıyla (Bitcoin'de onaylanmış çıpalar) çeliştiğini bildirir.
var ErrCheckpoint = errors.New("kontrol noktasıyla çelişiyor (Bitcoin'de çıpalanmış geçmiş değiştirilemez)")

// ParseCheckpoints, "yükseklik blokKimliği(hex)" satırlarından kontrol noktası tablosunu okur.
// Boş satırlar ve '#' ile başlayan satırlar yok sayılır. Aynı yükseklik farklı kimlikle iki kez geçemez.
func ParseCheckpoints(r io.Reader) (map[uint32]Hash, error) {
	out := map[uint32]Hash{}
	sc := bufio.NewScanner(r)
	for ln := 1; sc.Scan(); ln++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 {
			return nil, fmt.Errorf("satır %d: 'yükseklik kimlik' bekleniyordu", ln)
		}
		h, err := strconv.ParseUint(f[0], 10, 32)
		if err != nil || h == 0 {
			return nil, fmt.Errorf("satır %d: yükseklik geçersiz", ln)
		}
		raw, err := hex.DecodeString(f[1])
		if err != nil || len(raw) != len(Hash{}) {
			return nil, fmt.Errorf("satır %d: kimlik 64 onaltılık karakter olmalı", ln)
		}
		var id Hash
		copy(id[:], raw)
		if old, dup := out[uint32(h)]; dup && old != id {
			return nil, fmt.Errorf("satır %d: yükseklik %d için iki farklı kimlik", ln, h)
		}
		out[uint32(h)] = id
	}
	return out, sc.Err()
}

// SetCheckpoints, kontrol noktası tablosunu değiştirir (node politikası; konsensüs kuralı değildir, ama yalnızca
// Bitcoin'de onaylanmış çıpalardan üretilmelidir). Mevcut en iyi zincir tabloyla çelişiyorsa hata verir ve tabloyu
// DEĞİŞTİRMEZ: operatör yanlış dosyayla ya da yanlış ağda başlamış demektir.
func (c *Chain) SetCheckpoints(m map[uint32]Hash) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.checkTableLocked(m); err != nil {
		return err
	}
	cp := make(map[uint32]Hash, len(m))
	var max uint32
	for h, id := range m {
		cp[h] = id
		if h > max {
			max = h
		}
	}
	c.ckpt, c.ckMax = cp, max
	// tablo yenilendi: noktayla çelişen (yan dal) düğümler geçersiz sayılır, eşitleme hedefi bunlardan seçilmez
	for _, n := range c.nodes {
		if c.ckptConflictLocked(n.height, n.id) {
			n.invalid, n.b = true, nil
		}
	}
	return nil
}

// CheckCheckpoints, tabloyu UYGULAMADAN mevcut zincirle tutarlılığını denetler.
func (c *Chain) CheckCheckpoints(m map[uint32]Hash) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.checkTableLocked(m)
}

func (c *Chain) checkTableLocked(m map[uint32]Hash) error {
	for h, id := range m {
		if int(h) < len(c.main) && c.main[h].id != id {
			return fmt.Errorf("%w: yükseklik %d (zincirde %x…, tabloda %x…)", ErrCheckpoint, h, c.main[h].id[:4], id[:4])
		}
		if n, ok := c.nodes[id]; ok && n.height != h {
			return fmt.Errorf("%w: %x… yükseklik %d değil", ErrCheckpoint, id[:4], h)
		}
	}
	return nil
}

// CheckNewCheckpoints, DIŞARIDAN (ağ kaynağından) gelen tablonun uygulanabilirliğini denetler: yeni her nokta zaten
// en iyi zincirimizdeki bir bloğa, uçtan en az minDepth geride olmalıdır. Gelecekteki (henüz görmediğimiz) bir
// yüksekliğe nokta eklenemez: aksi hâlde kaynağı ele geçiren biri sahte bir kimlikle ağı kalıcı kilitlerdi.
func (c *Chain) CheckNewCheckpoints(m map[uint32]Hash, minDepth uint32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.checkTableLocked(m); err != nil {
		return err
	}
	for h, id := range m {
		if old, ok := c.ckpt[h]; ok && old == id {
			continue
		}
		if int(h) >= len(c.main) || c.main[h].id != id || c.tip.height < h+minDepth {
			return fmt.Errorf("%w: yeni nokta %d en iyi zincirimizde yeterince derin değil", ErrCheckpoint, h)
		}
	}
	return nil
}

// Checkpoints, tablonun bir kopyasını verir.
func (c *Chain) Checkpoints() map[uint32]Hash {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := make(map[uint32]Hash, len(c.ckpt))
	for h, id := range c.ckpt {
		cp[h] = id
	}
	return cp
}

// ckptConflictLocked: bu yükseklikte kontrol noktası varsa ve kimlik farklıysa true.
func (c *Chain) ckptConflictLocked(h uint32, id Hash) bool {
	want, ok := c.ckpt[h]
	return ok && want != id
}

// ckptBlocksForkLocked: fork yüksekliğinin altındaki bir kontrol noktasını (uç yüksekliğine kadar) geri almak mı gerekir?
func (c *Chain) ckptBlocksForkLocked(fork, tip uint32) bool {
	for h := range c.ckpt {
		if h > fork && h <= tip {
			return true
		}
	}
	return false
}
