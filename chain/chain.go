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

// keepBodies: bu kadar bloktan derindeki gövdeler bellekten atılır (Loader varsa). Hafiflik için.
const keepBodies = MaxReorgDepth + 16

// ContentStore, REVEAL doğrulaması için içerik taşıyan olayların içeriğini tutar (bellek veya disk).
type ContentStore interface {
	Put(id Hash, content []byte)
	Del(id Hash)
	Get(id Hash) ([]byte, bool)
}

type memContent map[Hash][]byte

func (m memContent) Put(id Hash, c []byte)      { m[id] = c }
func (m memContent) Del(id Hash)                { delete(m, id) }
func (m memContent) Get(id Hash) ([]byte, bool) { b, ok := m[id]; return b, ok }

type cnode struct {
	h        Header
	b        *Block // derin bloklarda nil olabilir (Loader ile yeniden yüklenir)
	id       Hash
	parent   *cnode
	height   uint32
	work     *big.Int // kümülatif iş
	bodySize int
	extra    int // bu bloğun uyarlanabilir hashcash ek biti
	invalid  bool

	undo  []Undo // yalnızca en iyi zincirin son MaxReorgDepth+1 bloğunda
	added []Hash
}

// Chain, zincirdir. Durum tablosu yalnızca en iyi zincir içindir; reorg son 144 blokla sınırlıdır.
type Chain struct {
	P   *Params
	Now func() time.Time

	// İsteğe bağlı bağlantılar (node katmanı doldurur):
	Content ContentStore                             // varsayılan: bellek
	Loader  func(id Hash) (*Block, error)            // derin blokların gövdesini yükler
	OnTip   func(forkHeight uint32, blocks []*Block) // uç değişince çağrılır (kalıcılık); blocks fork+1..uç artan sırada

	mu    sync.Mutex
	nodes map[Hash]*cnode
	main  []*cnode // yüksekliğe göre en iyi zincir
	tip   *cnode
	state *State
}

func New(p *Params) *Chain {
	g := p.Genesis()
	gn := &cnode{h: g.Header, b: g, id: g.Header.ID(), height: 0, work: big.NewInt(0)}
	return &Chain{P: p, Now: time.Now, nodes: map[Hash]*cnode{gn.id: gn}, main: []*cnode{gn}, tip: gn,
		state: NewState(), Content: memContent{}}
}

func (c *Chain) lookup(id Hash) ([]byte, bool) { return c.Content.Get(id) }

func (c *Chain) Tip() (Hash, uint32) { c.mu.Lock(); defer c.mu.Unlock(); return c.tip.id, c.tip.height }
func (c *Chain) Height() uint32      { _, h := c.Tip(); return h }
func (c *Chain) TipWork() *big.Int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return new(big.Int).Set(c.tip.work)
}
func (c *Chain) Idea(id Hash) (Idea, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Get(id)
}
func (c *Chain) IdeaCount() int { c.mu.Lock(); defer c.mu.Unlock(); return c.state.Len() }
func (c *Chain) Has(id Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.nodes[id]
	return ok
}

// BlockAt, en iyi zincirdeki blok.
func (c *Chain) BlockAt(h uint32) (*Block, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if int(h) >= len(c.main) {
		return nil, errors.New("yükseklik zincirde yok")
	}
	return c.bodyOf(c.main[h])
}

// BlockByID, bilinen herhangi bir blok.
func (c *Chain) BlockByID(id Hash) (*Block, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.nodes[id]
	if !ok {
		return nil, errors.New("blok bilinmiyor")
	}
	return c.bodyOf(n)
}

func (c *Chain) bodyOf(n *cnode) (*Block, error) {
	if n.b != nil {
		return n.b, nil
	}
	if c.Loader == nil {
		return nil, errors.New("blok gövdesi yok")
	}
	return c.Loader(n.id)
}

// Locator, uçtan geriye doğru azalan sıklıkta blok kimlikleridir (Bitcoin locator'ı; en çok ≈ 32).
func (c *Chain) Locator() []Hash {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Hash
	step, h := 1, len(c.main)-1
	for h >= 0 {
		out = append(out, c.main[h].id)
		if len(out) >= 10 {
			step *= 2
		}
		h -= step
	}
	if g := c.main[0].id; out[len(out)-1] != g {
		out = append(out, g)
	}
	return out
}

// FindFork, locator'daki ilk bilinen ana-zincir bloğunun yüksekliğini verir (yoksa 0 = genesis).
func (c *Chain) FindFork(loc []Hash) uint32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range loc {
		if n, ok := c.nodes[id]; ok && int(n.height) < len(c.main) && c.main[n.height] == n {
			return n.height
		}
	}
	return 0
}

// MainIDs, from'dan sonraki en çok max blok kimliğini verir.
func (c *Chain) MainIDs(from uint32, max int) []Hash {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Hash
	for h := int(from) + 1; h < len(c.main) && len(out) < max; h++ {
		out = append(out, c.main[h].id)
	}
	return out
}

// NextExtraBits, bir sonraki blokta (mempool kabulü için) geçerli ek hashcash bitidir.
func (c *Chain) NextExtraBits() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.extraFor(c.tip, c.tip.height+1)
}

// CheckEvent, olayın uç durumuna uygulanabilirliğini denetler (uygular ve geri alır).
func (c *Chain) CheckEvent(e *Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.ExtraBits = c.extraFor(c.tip, c.tip.height+1)
	u, err := c.state.Apply(e, c.lookup)
	if err == nil {
		u()
	}
	c.state.ExtraBits = c.tip.extra
	return err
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
		ts = append(ts, n.h.Time)
		n = n.parent
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
	return ts[len(ts)/2]
}

func (c *Chain) requiredBits(parent *cnode, height uint32, t uint64) uint32 {
	exp := parent.h.Bits
	if height%RetargetInterval == 0 {
		first := parent
		for i := 0; i < RetargetInterval-1 && first.parent != nil; i++ {
			first = first.parent
		}
		exp = c.P.RetargetBits(height, exp, first.h.Time, parent.h.Time)
	}
	return c.P.StallBits(exp, parent.h.Time, t)
}

// AddBlock, bloğu tam doğrular (PoW dahil), saklar ve gerekirse en iyi zinciri değiştirir.
func (c *Chain) AddBlock(b *Block) error { return c.addBlock(b, false) }

// AddBlockTrusted, yerel diskten yeniden yükleme içindir: Argon2id PoW ve gelecek-zaman denetimi atlanır,
// diğer tüm kurallar uygulanır.
func (c *Chain) AddBlockTrusted(b *Block) error { return c.addBlock(b, true) }

func (c *Chain) addBlock(b *Block, trusted bool) error {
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
	if !trusted && h.Time > uint64(c.Now().Unix())+MaxFutureSeconds {
		return errors.New("zaman çok ileride")
	}
	if h.Height%RetargetInterval == 0 && h.Time+BlockTargetSeconds < parent.h.Time {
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
	if !trusted && !h.MeetsTarget() {
		return errors.New("PoW hedefi sağlamıyor")
	}
	tg, _ := CompactToBig(h.Bits)
	n := &cnode{h: *h, b: b, id: id, parent: parent, height: h.Height, bodySize: size,
		work: new(big.Int).Add(parent.work, Work(tg)), extra: c.extraFor(parent, h.Height)}
	c.nodes[id] = n
	if n.work.Cmp(c.tip.work) > 0 {
		return c.switchTo(n)
	}
	return nil
}

// applyBlock, bloğun olaylarını sırayla uygular. Hata olursa bu bloğun etkisini geri alır.
func (c *Chain) applyBlock(n *cnode) error {
	if n.b == nil {
		return errors.New("blok gövdesi bellekte yok")
	}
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
			c.Content.Put(id, e.Content())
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
		c.Content.Del(id)
	}
	n.undo, n.added = nil, nil
}

// switchTo, en iyi zinciri n'ye çevirir (en çok iş). Başarısızsa eski duruma döner.
func (c *Chain) switchTo(n *cnode) error {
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
	for _, o := range old { // eski dalı geri al (uçtan ata'ya)
		c.revertBlock(o)
	}
	applied := 0
	var failErr error
	for i := len(path) - 1; i >= 0; i-- { // yeni dalı uygula (ata'dan uca)
		if err := c.applyBlock(path[i]); err != nil {
			path[i].invalid = true
			failErr = err
			break
		}
		applied++
	}
	if failErr != nil {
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
	c.main = c.main[:fork.height+1]
	blocks := make([]*Block, 0, len(path))
	for i := len(path) - 1; i >= 0; i-- {
		c.main = append(c.main, path[i])
		blocks = append(blocks, path[i].b)
	}
	if c.OnTip != nil {
		c.OnTip(fork.height, blocks)
	}
	// bellek sınırı: derin blokların geri alma günlüğünü ve (Loader varsa) gövdesini bırak
	for i := len(c.main) - 1 - (MaxReorgDepth + 1); i >= 0 && i >= len(c.main)-1-(MaxReorgDepth+1)-len(path)-1; i-- {
		d := c.main[i]
		d.undo, d.added = nil, nil
	}
	if c.Loader != nil {
		for i := len(c.main) - 1 - keepBodies; i >= 0 && i >= len(c.main)-1-keepBodies-len(path)-1; i-- {
			c.main[i].b = nil
		}
	}
	return nil
}

// NewCandidate, uç bloğun üzerine aday blok kurar: geçerli olayları sırayla seçer (boyut sınırı dahil),
// zamanı ve bits'i belirler. Nonce aranmamıştır (MineHeader).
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
			c.Content.Put(id, e.Content())
			added = append(added, id)
		}
		picked = append(picked, e)
		size += sz
	}
	for i := len(undos) - 1; i >= 0; i-- {
		undos[i]()
	}
	for _, id := range added {
		c.Content.Del(id)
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
