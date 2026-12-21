package chain

import "errors"

// Headers-first eşitleme: düğüm önce 92 baytlık başlıkları indirip doğrular (kurallar + Argon2id PoW + hedef), toplam
// işi en çok olan başlık zincirini bulur ve gövdeleri yalnız o zincir için, sırayla ister. Böylece düşük işli bir
// çatal için 16 MiB'lık gövdeler indirilmez ve sahte bir eş yalnızca gerçek iş kanıtı üretebildiği kadar yer kaplar.

// HasHeader, başlığın (gövdesiz de olsa) bilinip bilinmediğini söyler.
func (c *Chain) HasHeader(id Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.nodes[id]
	return ok
}

// noteHeaderLocked, yeni bir düğümün en çok işli başlık olup olmadığına bakar (mu tutulurken çağrılır).
func (c *Chain) noteHeaderLocked(n *cnode) {
	if !n.invalid && n.work.Cmp(c.bestHdr.work) > 0 {
		c.bestHdr = n
	}
}

// AddHeader, ebeveyni bilinen bir başlığı tam doğrular (PoW dahil) ve gövdesiz kaydeder. added=false: zaten biliniyordu.
// ErrOrphan: ebeveyn bilinmiyor. Başlık kuralları addBlock ile aynıdır; gövde sonradan AddBlock ile gelir.
func (c *Chain) AddHeader(h *Header) (added bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := h.ID()
	if n, ok := c.nodes[id]; ok {
		if n.invalid {
			return false, ErrInvalidBody
		}
		return false, nil
	}
	parent, ok := c.nodes[h.PrevID]
	if !ok {
		return false, ErrOrphan
	}
	if parent.invalid {
		return false, ErrInvalidBody
	}
	base, err := c.checkHeaderLocked(h, parent, false)
	if err != nil {
		return false, err
	}
	c.mu.Unlock()
	ok = meetsTargetLimited(h)
	c.mu.Lock()
	if !ok {
		return false, errors.New("PoW hedefi sağlamıyor")
	}
	if _, dup := c.nodes[id]; dup {
		return false, nil
	}
	if parent.invalid {
		return false, ErrInvalidBody
	}
	n := c.newNodeLocked(h, id, parent, base)
	if err := c.branchPolicyLocked(n); err != nil {
		return false, err
	}
	c.nodes[id] = n
	c.noteHeaderLocked(n)
	return true, nil
}

// branchInvalidLocked, düğümün ya da atalarından birinin geçersiz işaretli olup olmadığını söyler.
func branchInvalid(n *cnode) bool {
	for ; n != nil; n = n.parent {
		if n.invalid {
			return true
		}
	}
	return false
}

// bestValidHdrLocked, geçersiz dal içermeyen en çok işli başlığı verir; en iyi başlık geçersiz çıkmışsa yeniden bulur.
func (c *Chain) bestValidHdrLocked() *cnode {
	if !branchInvalid(c.bestHdr) {
		return c.bestHdr
	}
	best := c.tip
	for _, n := range c.nodes {
		if n.work.Cmp(best.work) > 0 && !branchInvalid(n) {
			best = n
		}
	}
	c.bestHdr = best
	return best
}

// MissingBodies, en iyi başlık zincirinde gövdesi henüz gelmemiş ilk (en alçak) en çok max bloğun kimliğini artan
// yükseklikle verir. Gövdesi tamamsa ya da en iyi başlık uçtan fazla iş taşımıyorsa boş döner.
func (c *Chain) MissingBodies(max int) []Hash {
	c.mu.Lock()
	defer c.mu.Unlock()
	best := c.bestValidHdrLocked()
	if best.work.Cmp(c.tip.work) <= 0 {
		return nil
	}
	var rev []Hash
	for n := best; n != nil && n.hdrOnly; n = n.parent {
		rev = append(rev, n.id)
	}
	out := make([]Hash, 0, max)
	for i := len(rev) - 1; i >= 0 && len(out) < max; i-- {
		out = append(out, rev[i])
	}
	return out
}

// BestHeaderHeight, en çok işli başlığın yüksekliğidir.
func (c *Chain) BestHeaderHeight() uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bestValidHdrLocked().height
}

// HeaderLocator, en iyi BAŞLIK zincirinden (gövdesi eksik olanlar dahil) azalan sıklıkta kimlikler verir; böylece
// eş, zaten aldığımız başlıkları yeniden göndermez.
func (c *Chain) HeaderLocator() []Hash {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Hash
	n, step := c.bestValidHdrLocked(), 1
	for n != nil {
		out = append(out, n.id)
		if len(out) >= 10 {
			step *= 2
		}
		for i := 0; i < step && n != nil; i++ {
			n = n.parent
		}
	}
	if g := c.main[0].id; out[len(out)-1] != g {
		out = append(out, g)
	}
	return out
}

// HeadersAfter, locator'ın bilinen ilk ana-zincir bloğundan sonraki en çok max ana-zincir başlığını verir.
func (c *Chain) HeadersAfter(loc []Hash, max int) []Header {
	c.mu.Lock()
	defer c.mu.Unlock()
	from := 0
	for _, id := range loc {
		if n, ok := c.nodes[id]; ok && !n.hdrOnly && int(n.height) < len(c.main) && c.main[n.height] == n {
			from = int(n.height)
			break
		}
	}
	var out []Header
	for h := from + 1; h < len(c.main) && len(out) < max; h++ {
		out = append(out, c.main[h].h)
	}
	return out
}
