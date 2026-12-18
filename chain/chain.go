package chain

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"sync"
	"time"
)

var (
	ErrOrphan      = errors.New("ebeveyn blok bilinmiyor")
	ErrDeepReorg   = errors.New("reorg derinliği sınırı aşıyor (node politikası)")
	ErrInvalidBody = errors.New("blok gövdesi geçersiz")
)

type cnode struct {
	b        *Block
	id       Hash
	parent   *cnode
	height   uint32
	work     *big.Int // kümülatif iş
	bodySize int
	extra    int // bu bloğun uyarlanabilir hashcash ek biti
	invalid  bool

	// Yalnızca en iyi zincirin son MaxReorgDepth+1 bloğu için tutulur (sınırlı, hafif).
	undo  []Undo
	added []Hash // bu bloğun eklediği içerik kimlikleri
}

// Chain, bellek içi zincirdir. Durum tablosu yalnızca en iyi zincir içindir; reorg son 144 blokla sınırlıdır.
type Chain struct {
	P   *Params
	Now func() time.Time

	mu       sync.Mutex
	nodes    map[Hash]*cnode
	tip      *cnode
	state    *State
	contents map[Hash][]byte // içerik taşıyan olay kimliği -> içerik (REVEAL doğrulaması için)
}

func New(p *Params) *Chain {
	g := p.Genesis()
	gn := &cnode{b: g, id: g.Header.ID(), height: 0, work: big.NewInt(0)}
	return &Chain{P: p, Now: time.Now, nodes: map[Hash]*cnode{gn.id: gn}, tip: gn, state: NewState(), contents: map[Hash][]byte{}}
}

func (c *Chain) lookup(id Hash) ([]byte, bool) { b, ok := c.contents[id]; return b, ok }

func (c *Chain) Tip() (Hash, uint32) { c.mu.Lock(); defer c.mu.Unlock(); return c.tip.id, c.tip.height }
func (c *Chain) Idea(id Hash) (Idea, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Get(id)
}

// NextExtraBits, bir sonraki blokta (mempool kabulü için) geçerli ek hashcash bitidir.
func (c *Chain) NextExtraBits() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.extraFor(c.tip, c.tip.height+1)
}

func (c *Chain) extraFor(parent *cnode, height uint32) int {
	if height%RetargetInterval != 0 {
		return parent.extra
	}
	sum, n := 0, parent
	for i := 0; i < RetargetInterval && n != nil; i++ {
		sum += n.bodySize
		n = n.parent
	}
	return ExtraBitsForFill(float64(sum) / float64(RetargetInterval*MaxBlockBody))
}

func (c *Chain) mtp(n *cnode) uint64 {
	ts := make([]uint64, 0, MedianTimeSpan)
	for i := 0; i < MedianTimeSpan && n != nil; i++ {
		ts = append(ts, n.b.Header.Time)
		n = n.parent
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
	return ts[len(ts)/2]
}

func (c *Chain) requiredBits(parent *cnode, height uint32, t uint64) uint32 {
	exp := parent.b.Header.Bits
	if height%RetargetInterval == 0 {
		first := parent
		for i := 0; i < RetargetInterval-1 && first.parent != nil; i++ {
			first = first.parent
		}
		exp = c.P.RetargetBits(height, exp, first.b.Header.Time, parent.b.Header.Time)
	}
	return c.P.StallBits(exp, parent.b.Header.Time, t)
}

// AddBlock, bloğu doğrular, saklar ve gerekirse en iyi zinciri değiştirir.
func (c *Chain) AddBlock(b *Block) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := &b.Header
	id := h.ID()
	if n, ok := c.nodes[id]; ok {
		if n.invalid {
			return ErrInvalidBody
		}
		return nil
	}
	parent, ok := c.nodes[h.PrevID]
	if !ok {
		return ErrOrphan
	}
	if parent.invalid {
		return ErrInvalidBody
	}
	// 1) ucuz kontroller (PoW'dan ÖNCE: başlık seliyle DoS'u pahalılaştırır)
	if h.Version != 1 || h.Height != parent.height+1 {
		return errors.New("sürüm veya yükseklik geçersiz")
	}
	if h.Time <= c.mtp(parent) {
		return errors.New("zaman, son 11 blok medyanından büyük olmalı")
	}
	if h.Time > uint64(c.Now().Unix())+MaxFutureSeconds {
		return errors.New("zaman çok ileride")
	}
	if h.Height%RetargetInterval == 0 && h.Time+BlockTargetSeconds < parent.b.Header.Time {
		return errors.New("pencere sınırında zaman geri alınamaz (time-warp koruması)")
	}
	if want := c.requiredBits(parent, h.Height, h.Time); h.Bits != want {
		return fmt.Errorf("bits beklenen değil: %08x != %08x", h.Bits, want)
	}
	size := b.BodySize()
	if size > MaxBlockBody {
		return errors.New("blok gövdesi sınırı aşıyor")
	}
	if MerkleRoot(b.Leaves()) != h.MerkleRoot {
		return errors.New("merkle kökü uyuşmuyor")
	}
	// 2) pahalı: Argon2id PoW
	if !h.MeetsTarget() {
		return errors.New("PoW hedefi sağlamıyor")
	}
	tg, _ := CompactToBig(h.Bits)
	n := &cnode{b: b, id: id, parent: parent, height: h.Height, bodySize: size,
		work: new(big.Int).Add(parent.work, Work(tg)), extra: c.extraFor(parent, h.Height)}
	c.nodes[id] = n
	if n.work.Cmp(c.tip.work) > 0 {
		return c.switchTo(n)
	}
	return nil
}

// applyBlock, bloğun olaylarını sırayla uygular. Hata olursa bu bloğun etkisini geri alır.
func (c *Chain) applyBlock(n *cnode) error {
	c.state.ExtraBits = n.extra
	n.undo, n.added = nil, nil
	for i, e := range n.b.Events {
		u, err := c.state.Apply(e, c.lookup)
		if err != nil {
			c.revertBlock(n)
			return fmt.Errorf("%w: olay %d: %v", ErrInvalidBody, i, err)
		}
		n.undo = append(n.undo, u)
		if e.ContentLen > 0 && e.Type != TypeReveal {
			id := e.ID()
			c.contents[id] = e.Content()
			n.added = append(n.added, id)
		}
	}
	return nil
}

func (c *Chain) revertBlock(n *cnode) {
	for i := len(n.undo) - 1; i >= 0; i-- {
		n.undo[i]()
	}
	for _, id := range n.added {
		delete(c.contents, id)
	}
	n.undo, n.added = nil, nil
}

// switchTo, en iyi zinciri n'ye çevirir (en çok iş). Başarısızsa eski duruma döner.
func (c *Chain) switchTo(n *cnode) error {
	// ortak atayı bul
	var path []*cnode // n'den ortak ataya doğru (ata hariç)
	a, t := n, c.tip
	for a.height > t.height {
		path = append(path, a)
		a = a.parent
	}
	var old []*cnode
	for t.height > a.height {
		old = append(old, t)
		t = t.parent
	}
	for a != t {
		path = append(path, a)
		old = append(old, t)
		a, t = a.parent, t.parent
	}
	fork := a
	if depth := c.tip.height - fork.height; depth > MaxReorgDepth {
		return ErrDeepReorg
	}
	// eski dalı geri al (uç noktadan ata'ya)
	for _, o := range old {
		c.revertBlock(o)
	}
	// yeni dalı uygula (ata'dan uca)
	applied := 0
	var failErr error
	for i := len(path) - 1; i >= 0; i-- {
		if err := c.applyBlock(path[i]); err != nil {
			path[i].invalid = true
			failErr = err
			break
		}
		applied++
	}
	if failErr != nil {
		// kısmen uygulananları geri al, eski dalı yeniden uygula (daha önce geçerliydi, hata beklenmez)
		for i := len(path) - applied; i < len(path); i++ {
			c.revertBlock(path[i])
		}
		for i := len(old) - 1; i >= 0; i-- {
			if err := c.applyBlock(old[i]); err != nil {
				panic("chain: eski dal yeniden uygulanamadı: " + err.Error())
			}
		}
		return failErr
	}
	c.tip = n
	// bellek sınırı: MaxReorgDepth+1 üzerindeki blokların geri alma günlüğünü bırak
	d := n
	for i := 0; i <= MaxReorgDepth && d != nil; i++ {
		d = d.parent
	}
	for ; d != nil && d.undo != nil; d = d.parent {
		d.undo, d.added = nil, nil
	}
	return nil
}

// NewCandidate, uç bloğun üzerine aday blok kurar: geçerli olayları sırayla seçer (boyut sınırı dahil),
// ortak zamanı ve bits'i belirler. Nonce aranmamıştır (MineHeader).
func (c *Chain) NewCandidate(events []*Event, now time.Time) (*Block, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.tip
	height := p.height + 1
	extra := c.extraFor(p, height)
	c.state.ExtraBits = extra
	var picked []*Event
	var undos []Undo
	var added []Hash
	size := 0
	for _, e := range events {
		sz := BodySize + len(e.Payload) + TrailerSize
		if size+sz > MaxBlockBody {
			continue
		}
		u, err := c.state.Apply(e, c.lookup)
		if err != nil {
			continue
		}
		undos = append(undos, u)
		if e.ContentLen > 0 && e.Type != TypeReveal {
			id := e.ID()
			c.contents[id] = e.Content()
			added = append(added, id)
		}
		picked = append(picked, e)
		size += sz
	}
	for i := len(undos) - 1; i >= 0; i-- {
		undos[i]()
	}
	for _, id := range added {
		delete(c.contents, id)
	}
	c.state.ExtraBits = p.extra
	t := uint64(now.Unix())
	if m := c.mtp(p); t <= m {
		t = m + 1
	}
	b := &Block{Header: Header{Version: 1, Height: height, PrevID: p.id, Time: t}, Events: picked}
	b.Header.MerkleRoot = MerkleRoot(b.Leaves())
	b.Header.Bits = c.requiredBits(p, height, t)
	return b, nil
}
