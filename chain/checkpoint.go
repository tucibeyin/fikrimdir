package chain

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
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

// FilterNewCheckpoints, DIŞARIDAN (ağ kaynağından) gelen tablodan uygulanabilir olanı süzer: mevcut tablo + kaynaktaki
// yeni noktalardan yalnız kendi en iyi zincirimizde bulunan ve uçtan en az minDepth geride olanlar. Henüz görmediğimiz
// (gelecek) ya da yeterince derin olmayan noktalar YOK SAYILIR (yeni katılan düğüm eşitlendikçe kademeli alır; sahte bir
// gelecek noktası ağı kilitleyemez). Bildiğimiz bir yükseklikte farklı kimlik ya da mevcut bir noktayı değiştiren giriş
// ise kaynağın çelişkisidir: ErrCheckpoint ile tümü reddedilir.
func (c *Chain) FilterNewCheckpoints(m map[uint32]Hash, minDepth uint32) (map[uint32]Hash, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.checkTableLocked(m); err != nil {
		return nil, err
	}
	out := make(map[uint32]Hash, len(c.ckpt)+len(m))
	for h, id := range c.ckpt {
		out[h] = id
	}
	for h, id := range m {
		if old, ok := c.ckpt[h]; ok {
			if old != id {
				return nil, fmt.Errorf("%w: mevcut nokta %d değiştirilemez", ErrCheckpoint, h)
			}
			continue
		}
		if int(h) < len(c.main) && c.main[h].id == id && c.tip.height >= h+minDepth {
			out[h] = id
		}
	}
	return out, nil
}

// FormatCheckpoints, tabloyu dosya biçiminde (artan yükseklikle) yazar.
func FormatCheckpoints(m map[uint32]Hash) string {
	hs := make([]uint32, 0, len(m))
	for h := range m {
		hs = append(hs, h)
	}
	sort.Slice(hs, func(i, j int) bool { return hs[i] < hs[j] })
	var sb strings.Builder
	sb.WriteString("# fikrimdir kontrol noktaları (düğüm tarafından kaynaktan süzülerek yazıldı)\n")
	for _, h := range hs {
		id := m[h]
		fmt.Fprintf(&sb, "%d %x\n", h, id[:])
	}
	return sb.String()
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
