package chain

import (
	"errors"
	"fmt"
	"math/big"
	"math/bits"
	"runtime"
	"sort"
	"sync"
	"time"
)

var (
	ErrOrphan      = errors.New("ebeveyn blok bilinmiyor")
	ErrDeepReorg   = errors.New("reorg derinliği sınırı aşıyor (node politikası)")
	ErrInvalidBody = errors.New("blok gövdesi geçersiz")
	ErrTimeTooNew  = errors.New("zaman çok ileride") // yerel saate bağlı: gönderen kusurlu olmayabilir
)

type cnode struct {
	h        Header
	b        *Block // derin bloklarda nil olabilir (Loader ile yeniden yüklenir)
	id       Hash
	parent   *cnode
	height   uint32
	work     *big.Int // kümülatif iş
	bodySize int
	invalid  bool
	hdrOnly  bool   // yalnız başlık biliniyor (headers-first); gövde henüz gelmedi
	base     uint32 // durma kolaylaştırması UYGULANMAMIŞ taban hedef (v1 bloklarda = h.Bits)
	forkP    *cnode // en iyi zincirle ayrıldığı düğüm (yan dal derinliğini ucuza ölçer; reorg sonrası bayatsa yukarı yürünerek yenilenir)
	anchor   *cnode // ASERT çıpası (yükseklik HardenHeight−1); çıpadan önceki bloklarda nil
	freeTxs  int    // bloktaki ücretsiz işlem sayısı (applyBlock doldurur; uyarlanabilir hashcash penceresi)

	undo []Undo // yalnızca en iyi zincirin son MaxReorgDepth+1 bloğunda
}

// Chain, zincirdir. Durum tablosu yalnızca en iyi zincir içindir; reorg son 144 blokla sınırlıdır.
type Chain struct {
	P   *Params
	Now func() time.Time

	// İsteğe bağlı bağlantılar (node katmanı doldurur):
	Content ContentStore                                   // varsayılan: bellek
	Loader  func(id Hash) (*Block, error)                  // derin blokların gövdesini yükler
	OnTip   func(forkHeight uint32, blocks []*Block) error // uç değişmeden ÖNCE çağrılır (kalıcılık); hata verirse geçiş geri alınır; blocks fork+1..uç artan sırada

	mu    sync.Mutex
	nodes map[Hash]*cnode
	main  []*cnode // yüksekliğe göre en iyi zincir
	tip   *cnode
	state *State
	// MaxReorg, kabul edilen en derin reorg'dur (node politikası, varsayılan MaxReorgDepth). Uzun bir ağ bölünmesinden
	// sonra iki parçayı birleştirmek için operatör bunu kasıtlı olarak artırabilir (fkmd -maxreorg). Gövde ve geri alma
	// günlüğü bu derinlik kadar bellekte tutulduğundan büyük değerler bellek harcar.
	MaxReorg uint32
	// MaxSideBytes, en iyi zincir dışındaki dalların bellekteki gövdelerinin toplam üst sınırıdır (varsayılan 96 MiB). Aşınca
	// en az işli yan dal ucu (yaprak) bütünüyle atılır; ağdan yeniden alınabilir. Böylece 16 MiB'lık yan dal blokları
	// (her biri gerçek PoW ister) belleği şişiremez ve dallar arası bağımlılık (gövdesiz ebeveyn) bozulmaz.
	MaxSideBytes int
	ckpt         map[uint32]Hash // kontrol noktaları (SetCheckpoints); nil: yok
	ckMax        uint32
	bestHdr      *cnode // en çok işli başlık (gövdesi eksik olabilir); eşitleme hedefi
}

func New(p *Params) *Chain {
	g := p.Genesis()
	gn := &cnode{h: g.Header, b: g, id: g.Header.ID(), height: 0, work: big.NewInt(0), base: g.Header.Bits}
	st := NewState()
	st.NoUpdateFrom = p.UpdateOffHeight
	st.HardenFrom = p.HardenHeight
	st.Magic = p.Magic
	st.applyGenesis(p)
	return &Chain{P: p, Now: time.Now, nodes: map[Hash]*cnode{gn.id: gn}, main: []*cnode{gn}, tip: gn,
		state: st, Content: memContent{}, bestHdr: gn, MaxReorg: MaxReorgDepth, MaxSideBytes: 96 << 20}
}

func (c *Chain) Tip() (Hash, uint32) { c.mu.Lock(); defer c.mu.Unlock(); return c.tip.id, c.tip.height }
func (c *Chain) Height() uint32      { _, h := c.Tip(); return h }
func (c *Chain) TipWork() *big.Int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return new(big.Int).Set(c.tip.work)
}

// Balance, adresin uçtaki verilen varlıktaki bakiyesidir.
func (c *Chain) Balance(pub [32]byte, asset uint8) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Balance(pub, asset)
}

// OwnedBy, adresin harcanmamış çıktılarıdır.
func (c *Chain) OwnedBy(pub [32]byte) []Owned {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.OwnedBy(pub)
}

// Fikir, fikrin güncel çıktısını verir.
func (c *Chain) Fikir(id Hash) (Owned, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Fikir(id)
}

func (c *Chain) FikirCount() int { c.mu.Lock(); defer c.mu.Unlock(); return c.state.FikirCount() }
func (c *Chain) UTXOCount() int  { c.mu.Lock(); defer c.mu.Unlock(); return c.state.UTXOCount() }

// Has, bloğun GÖVDESİYLE birlikte bilinip bilinmediğini söyler (yalnız başlığı bilinen blok için false).
func (c *Chain) Has(id Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.nodes[id]
	return ok && !n.hdrOnly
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

// IsFreeTx, işlemin ücretsiz (spam) kotasına sayılıp sayılmadığını söyler: ücret yerine hashcash ile girer (ücret asgari
// altı) VE ekonomik maliyet taşımaz (buluş başvuru harcı ödeyen işlem sayılmaz).
func IsFreeTx(t *Tx, fee uint64) bool {
	if fee >= MinFee(t.Size()) {
		return false
	}
	return !FilesInvention(t)
}

// FilesInvention, işlemin bir buluş kaydı (NEW, class=buluş) açıp açmadığını söyler. Buluş kaydı başvuru harcı olarak
// patent yakar: gerçek bir maliyet öder, ücretsiz (spam) kotasına ve uyarlanabilir ek hashcash'e sayılmaz.
func FilesInvention(t *Tx) bool {
	for i := range t.Outputs {
		if t.Outputs[i].Rec.Kind == RecNew && t.Outputs[i].Rec.Class == ClassBulus {
			return true
		}
	}
	return false
}

// workExtraLocked, height yüksekliğindeki bloğun (ebeveyni p) ücretsiz işlemlerinden istenen ek hashcash bitidir:
// ebeveynden geriye AdaptiveWindow bloktaki ücretsiz işlem toplamına bağlıdır. mu tutulurken çağrılır.
func (c *Chain) workExtraLocked(p *cnode, height uint32) int {
	if !c.P.adaptive(height) {
		return 0
	}
	sum := 0
	for i, n := 0, p; i < AdaptiveWindow && n != nil; i, n = i+1, n.parent {
		sum += n.freeTxs
	}
	return WorkExtra(sum)
}

// NextWorkExtra, bir sonraki bloğun ücretsiz işlemlerinden istenen ek hashcash bitidir (cüzdan ve mempool için).
func (c *Chain) NextWorkExtra() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.workExtraLocked(c.tip, c.tip.height+1)
}

// CheckTx, işlemin uç durumuna uygulanabilirliğini denetler (uygular ve geri alır; mempool kabulü).
func (c *Chain) CheckTx(t *Tx) (uint64, error) {
	if t.Kind == KindCoinbase {
		return 0, errors.New("COINBASE yalnızca blok içinde bulunabilir")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state.Content = newOverlay(c.Content) // kuru çalıştırma: kalıcı depoya yazılmaz
	c.state.Height = c.tip.height + 1
	c.state.WorkExtra = c.workExtraLocked(c.tip, c.state.Height)
	fee, u, err := c.state.ApplyTx(t)
	if err == nil {
		u()
	}
	return fee, err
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

// requiredBits, bloğun başlığında bulunması gereken hedefi (bits) ve durma kolaylaştırması uygulanmamış taban hedefi (base)
// döndürür. Çocuk blok tabanı ebeveynin base'inden alır: v2'de kolaylaşma sonraki bloklara taşınmaz.
func (c *Chain) requiredBits(parent *cnode, height uint32, t uint64) (bits, base uint32) {
	if c.P.hardened(height) && parent.anchor != nil {
		// sertleştirme sonrası: her blokta ASERT; durma kuralı ve 144'lük pencere kalkar
		a := parent.anchor
		bits = c.P.AsertBits(a.base, a.height, a.parent.h.Time, parent.height, parent.h.Time)
		return bits, bits
	}
	exp := parent.base
	if height%RetargetInterval == 0 {
		first := parent
		for i := 0; i < RetargetInterval-1 && first.parent != nil; i++ {
			first = first.parent
		}
		exp = c.P.RetargetBits(height, exp, first.h.Time, parent.h.Time)
	}
	if !c.P.stallFixed(height) { // v1 (geçmiş bloklar): kolaylaştırılmış hedef kalıcıdır
		bits = c.P.StallBits(exp, StallInterval, parent.h.Time, t)
		return bits, bits
	}
	return c.P.StallBits(exp, StallIntervalV2, parent.h.Time, t), exp
}

// powSem, eşzamanlı Argon2id doğrulamalarını sınırlar: her biri 16 MiB RAM tutar, kilitsiz çalıştıkları için sınırsız
// olsaydı 64 eşin aynı anda gönderdiği bloklar 1 GB'lık düğümde bellek tükenmesine yol açabilirdi.
var powSem = make(chan struct{}, max(2, runtime.NumCPU()))

func meetsTargetLimited(h *Header) bool {
	powSem <- struct{}{}
	defer func() { <-powSem }()
	return h.MeetsTarget()
}

// CheckOrphan, ebeveyni bilinmeyen bir bloğun tamponlanmaya değer olup olmadığını ucuzca denetler: sürüm, hedefin
// geçerli ve genesis hedefinden zor olması, zaman sınırı ve KENDİ bildirdiği hedefe PoW. Böylece bedava veri
// (rastgele PrevID'li dev bloklar) bellekte tutulmaz.
func (c *Chain) CheckOrphan(h *Header) error {
	if h.Version != 1 {
		return errors.New("sürüm geçersiz")
	}
	tg, err := CompactToBig(h.Bits)
	if err != nil || tg.Sign() <= 0 || tg.Cmp(c.P.MaxTarget()) > 0 {
		return errors.New("hedef geçersiz")
	}
	if h.Time > uint64(c.Now().Unix())+MaxFutureSeconds {
		return ErrTimeTooNew
	}
	if !meetsTargetLimited(h) {
		return errors.New("PoW hedefi sağlamıyor")
	}
	return nil
}

// AddBlock, bloğu tam doğrular (PoW dahil), saklar ve gerekirse en iyi zinciri değiştirir.
func (c *Chain) AddBlock(b *Block) error { return c.addBlock(b, false) }

// AddBlockTrusted, yerel diskten yeniden yükleme içindir: Argon2id PoW ve gelecek-zaman denetimi atlanır,
// diğer tüm kurallar uygulanır.
func (c *Chain) AddBlockTrusted(b *Block) error { return c.addBlock(b, true) }

// checkHeaderLocked, başlığın ebeveyne göre ucuz kurallarını (sürüm, yükseklik, MTP, zaman, time-warp, hedef) denetler
// ve taban hedefi (base) verir. PoW burada DEĞİLDİR (pahalı; çağıran kilit dışında yapar). mu tutulurken çağrılır.
func (c *Chain) checkHeaderLocked(h *Header, parent *cnode, trusted bool) (base uint32, err error) {
	if h.Version != 1 || h.Height != parent.height+1 {
		return 0, errors.New("sürüm veya yükseklik geçersiz")
	}
	if h.Time <= c.mtp(parent) {
		return 0, errors.New("zaman, son 11 blok medyanından büyük olmalı")
	}
	if !trusted && h.Time > uint64(c.Now().Unix())+MaxFutureSeconds {
		return 0, ErrTimeTooNew
	}
	if !c.P.hardened(h.Height) && h.Height%RetargetInterval == 0 && h.Time+BlockTargetSeconds < parent.h.Time {
		return 0, errors.New("pencere sınırında zaman geri alınamaz (time-warp koruması)")
	}
	if len(c.ckpt) != 0 && c.ckptConflictLocked(h.Height, h.ID()) {
		return 0, ErrCheckpoint
	}
	want, base := c.requiredBits(parent, h.Height, h.Time)
	if h.Bits != want {
		return 0, fmt.Errorf("bits beklenen değil: %08x != %08x", h.Bits, want)
	}
	return base, nil
}

// onMainLocked, düğümün en iyi zincirde olup olmadığını söyler.
func (c *Chain) onMainLocked(n *cnode) bool {
	return int(n.height) < len(c.main) && c.main[n.height] == n
}

// forkPointLocked, düğümün en iyi zincirle ayrıldığı en yüksek ataysa döner (düğümün kendisi ana zincirdeyse kendisi).
// Gerçek (yan dal) durumunda ebeveyne doğru yürünür: kısa bir yürüyüştür (yan dallar MaxReorg ile sınırlı). Çok uzun
// yürüyüşte (ucun ilerisindeki başlık zinciri, ilk eşitleme) önbellek (forkP) kullanılır: orada çatal noktası uçtur.
func (c *Chain) forkPointLocked(n *cnode) *cnode {
	if c.onMainLocked(n) {
		return n
	}
	limit := int(c.MaxReorg) + 64
	f := n
	for i := 0; f != nil && !c.onMainLocked(f); i++ {
		if i >= limit && n.forkP != nil {
			f = n.forkP
			for f != nil && !c.onMainLocked(f) { // önbellek de bayatsa kısa süreli düzelt
				f = f.parent
			}
			break
		}
		f = f.parent
	}
	if f == nil {
		f = c.main[0]
	}
	n.forkP = f
	return f
}

// branchPolicyLocked, yeni düğümün dalı node politikalarına uyuyor mu diye bakar: MaxReorg'dan derin ya da kontrol
// noktasını geri alacak dal baştan reddedilir (iş kanıtı taşısa da): başlık/gövde sığdırılmaz, eşitleme hedefi olmaz.
func (c *Chain) branchPolicyLocked(n *cnode) error {
	fh := c.forkPointLocked(n.parent).height
	if c.tip.height > fh && c.tip.height-fh > c.MaxReorg {
		return ErrDeepReorg
	}
	if len(c.ckpt) != 0 && c.ckptBlocksForkLocked(fh, c.tip.height) {
		return ErrCheckpoint
	}
	return nil
}

// pruneStaleLocked, en iyi zincirin MaxReorg'dan çok gerisinde kalan yan dalları bellekten atar (her 32 blokta bir):
// bu dallara artık geçilemez (politika), gövdeleri ise (blok başına ≤16 MiB) sonsuza dek bellekte kalırdı.
func (c *Chain) pruneStaleLocked() {
	if c.tip.height%32 != 0 {
		return
	}
	limit := int64(c.tip.height) - int64(c.MaxReorg) - 16
	if limit <= 0 {
		return
	}
	for id, n := range c.nodes {
		if int64(n.height) < limit && !c.onMainLocked(n) {
			delete(c.nodes, id)
			n.b, n.undo = nil, nil
		}
	}
	if !c.onMainLocked(c.bestHdr) && c.nodes[c.bestHdr.id] == nil {
		c.bestHdr = c.tip
	}
}

// enforceSideCapLocked, yan dal gövdelerinin bayt tavanını uygular: tavan aşılınca en az işli yan dal yaprağı (çocuğu
// olmayan, ana zincir dışı düğüm) başlığıyla birlikte atılır; ebeveynler yaprak olunca sıradaki turda atılabilir.
// Yaprak atmak güvenlidir: hiçbir düğüm ona bağlı değildir (gövdesiz ebeveyn kalmaz), ağdan yeniden alınabilir.
func (c *Chain) enforceSideCapLocked() {
	if c.MaxSideBytes <= 0 {
		return
	}
	for {
		var total int
		hasChild := make(map[*cnode]bool, 8)
		for _, n := range c.nodes {
			if n.b != nil { // yalnız GÖVDELİ çocuk ebeveyni korur (gövdesiz başlık çocuğu tavanı atlatamaz)
				hasChild[n.parent] = true
			}
			if !c.onMainLocked(n) && n.b != nil {
				total += n.bodySize
			}
		}
		if total <= c.MaxSideBytes {
			return
		}
		var victim *cnode
		for _, n := range c.nodes {
			if c.onMainLocked(n) || hasChild[n] || n.b == nil {
				continue
			}
			if victim == nil || n.work.Cmp(victim.work) < 0 || (n.work.Cmp(victim.work) == 0 && n.height < victim.height) {
				victim = n
			}
		}
		if victim == nil {
			return
		}
		victim.b, victim.undo, victim.bodySize = nil, nil, 0
		if hasHdrChild(c.nodes, victim) {
			victim.hdrOnly = true // gövdesiz başlık çocukları var: düğüm kalır (başlık), gövde ağdan yeniden istenir
			continue
		}
		delete(c.nodes, victim.id)
		if c.bestHdr == victim {
			c.bestHdr = c.tip
			for _, n := range c.nodes {
				if !branchInvalid(n) && n.work.Cmp(c.bestHdr.work) > 0 {
					c.bestHdr = n
				}
			}
		}
	}
}

func hasHdrChild(nodes map[Hash]*cnode, p *cnode) bool {
	for _, n := range nodes {
		if n.parent == p {
			return true
		}
	}
	return false
}

// newNodeLocked, doğrulanmış bir başlıktan zincir düğümü kurar (gövde olmadan).
func (c *Chain) newNodeLocked(h *Header, id Hash, parent *cnode, base uint32) *cnode {
	tg, _ := CompactToBig(h.Bits)
	n := &cnode{h: *h, id: id, parent: parent, height: h.Height, base: base,
		work: new(big.Int).Add(parent.work, Work(tg)), anchor: parent.anchor, hdrOnly: true}
	n.forkP = c.forkPointLocked(parent)
	if c.P.HardenHeight != 0 && h.Height == c.P.HardenHeight-1 {
		n.anchor = n // ASERT çıpası: çatalın hemen önündeki blok
	}
	return n
}

func (c *Chain) addBlock(b *Block, trusted bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := &b.Header
	id := h.ID()
	n, exists := c.nodes[id]
	if exists {
		if n.invalid {
			return ErrInvalidBody
		}
		if !n.hdrOnly {
			return nil
		}
	}
	parent, ok := c.nodes[h.PrevID]
	if !ok {
		return ErrOrphan
	}
	if parent.invalid {
		return ErrInvalidBody
	}
	if parent.hdrOnly {
		return ErrOrphan // gövde, ebeveynin gövdesinden önce işlenemez (yetim tamponu ebeveyn gelince yeniden dener)
	}
	// 1) ucuz kontroller (PoW'dan ÖNCE: başlık seliyle DoS'u pahalılaştırır). Başlığı zaten tanıyorsak (headers-first)
	// başlık kuralları ve PoW daha önce denetlendi; yalnız gövde kontrol edilir.
	var base uint32
	if exists {
		base = n.base
	} else {
		var err error
		if base, err = c.checkHeaderLocked(h, parent, trusted); err != nil {
			return err
		}
	}
	if len(b.Txs) == 0 || b.Txs[0].Kind != KindCoinbase {
		return errors.New("blokun ilk işlemi COINBASE olmalı")
	}
	for _, t := range b.Txs[1:] {
		if t.Kind == KindCoinbase {
			return errors.New("blokta tek COINBASE olabilir")
		}
	}
	size := b.BodySize()
	if size > MaxBlockBody {
		return errors.New("blok gövdesi sınırı aşıyor")
	}
	if MerkleRoot(b.Leaves()) != h.MerkleRoot {
		return errors.New("merkle kökü uyuşmuyor")
	}
	// 2) pahalı: Argon2id PoW (≈50 ms, 16 MiB). Kilit bırakılarak yapılır: başlık seli RPC'yi ve diğer eşleri
	// kilitlemesin, ilk açılış senkronu paralel yürüsün. Dönüşte aynı blok başka yoldan eklenmiş mi diye yeniden bakılır.
	if !exists && !trusted {
		c.mu.Unlock()
		ok := meetsTargetLimited(h)
		c.mu.Lock()
		if !ok {
			return errors.New("PoW hedefi sağlamıyor")
		}
		if n2, dup := c.nodes[id]; dup {
			if n2.invalid {
				return ErrInvalidBody
			}
			if !n2.hdrOnly {
				return nil
			}
			n, exists = n2, true // bu arada başlık olarak eklenmiş: gövdeyi ona bağla
		}
		if parent.invalid {
			return ErrInvalidBody
		}
	}
	if !exists {
		n = c.newNodeLocked(h, id, parent, base)
		if err := c.branchPolicyLocked(n); err != nil {
			return err
		}
		c.nodes[id] = n
		c.noteHeaderLocked(n)
	}
	n.b, n.bodySize, n.hdrOnly = b, size, false
	if n.work.Cmp(c.tip.work) > 0 {
		if err := c.switchTo(n); err != nil {
			switch {
			case errors.Is(err, ErrStorage): // yerel disk hatası: blok kusursuz olabilir, sonra yeniden denenebilsin
				n.b, n.bodySize, n.hdrOnly = nil, 0, true
			case errors.Is(err, ErrDeepReorg) || errors.Is(err, ErrCheckpoint):
				// politika dışı dal: eşitleme hedefi olmasın, gövdesi bellekte kalmasın (bellek sızıntısı/sonsuz istek)
				n.invalid, n.b = true, nil
			}
			return err
		}
	}
	c.pruneStaleLocked()
	if !c.onMainLocked(n) {
		c.enforceSideCapLocked()
	}
	return nil
}

// applyBlock, bloğun işlemlerini sırayla uygular, ücretleri toplar ve COINBASE'i doğrular. Hata olursa etkiyi geri alır.
func (c *Chain) applyBlock(n *cnode) error {
	if n.b == nil {
		return errors.New("blok gövdesi bellekte yok")
	}
	ov := newOverlay(c.Content) // blok içeriği tek işlemde kalıcılaşır (işlem başına fsync yok)
	c.state.Content = ov
	c.state.Height = n.height
	c.state.WorkExtra = c.workExtraLocked(n.parent, n.height)
	n.undo = nil
	var fees uint64
	free := 0
	for i := 1; i < len(n.b.Txs); i++ {
		fee, u, err := c.state.ApplyTx(n.b.Txs[i])
		if err != nil {
			c.revertBlock(n)
			return fmt.Errorf("%w: işlem %d: %v", ErrInvalidBody, i, err)
		}
		n.undo = append(n.undo, u)
		var carry uint64
		if fees, carry = bits.Add64(fees, fee, 0); carry != 0 {
			c.revertBlock(n)
			return fmt.Errorf("%w: ücret toplamı taşıyor", ErrInvalidBody)
		}
		if IsFreeTx(n.b.Txs[i], fee) {
			free++
		}
	}
	n.freeTxs = free
	if c.P.hardened(n.height) && free > MaxFreeTxsPerBlock {
		c.revertBlock(n)
		return fmt.Errorf("%w: blokta %d ücretsiz işlem var, en çok %d olabilir", ErrInvalidBody, free, MaxFreeTxsPerBlock)
	}
	reward, carry := bits.Add64(Subsidy(n.height), fees, 0)
	if carry != 0 || reward > MaxMoney {
		c.revertBlock(n)
		return fmt.Errorf("%w: ödül sınırı aşıyor", ErrInvalidBody)
	}
	u, err := c.state.ApplyCoinbase(n.b.Txs[0], reward)
	if err != nil {
		c.revertBlock(n)
		return fmt.Errorf("%w: %v", ErrInvalidBody, err)
	}
	n.undo = append(n.undo, u)
	if err := ov.Commit(); err != nil {
		c.revertBlock(n)
		return fmt.Errorf("%w: %v", ErrStorage, err)
	}
	return nil
}

func (c *Chain) revertBlock(n *cnode) {
	for i := len(n.undo) - 1; i >= 0; i-- {
		n.undo[i]()
	}
	n.undo = nil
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
	if depth := c.tip.height - fork.height; depth > c.MaxReorg {
		return ErrDeepReorg
	}
	if len(c.ckpt) != 0 && c.ckptBlocksForkLocked(fork.height, c.tip.height) {
		return ErrCheckpoint
	}
	for _, o := range old { // eski dalı geri al (uçtan ata'ya)
		c.revertBlock(o)
	}
	applied := 0
	var failErr error
	for i := len(path) - 1; i >= 0; i-- { // yeni dalı uygula (ata'dan uca)
		if err := c.applyBlock(path[i]); err != nil {
			if !errors.Is(err, ErrStorage) { // yerel disk hatası bloğu geçersiz yapmaz
				path[i].invalid = true
			}
			failErr = err
			break
		}
		applied++
	}
	blocks := make([]*Block, 0, len(path))
	for i := len(path) - 1; i >= 0; i-- {
		blocks = append(blocks, path[i].b)
	}
	if failErr == nil && c.OnTip != nil {
		// Kalıcılık, bellekteki ucu değiştirmeden ÖNCE: disk yazılamazsa düğüm diskte olmayan bir uca geçmez.
		if err := c.OnTip(fork.height, blocks); err != nil {
			failErr = fmt.Errorf("%w: %v", ErrStorage, err)
		}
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
	for i := len(path) - 1; i >= 0; i-- {
		c.main = append(c.main, path[i])
	}
	// bellek sınırı: derin blokların geri alma günlüğünü ve (Loader varsa) gövdesini bırak
	undoKeep := int(c.MaxReorg) + 1
	for i := len(c.main) - 1 - undoKeep; i >= 0 && i >= len(c.main)-1-undoKeep-len(path)-1; i-- {
		d := c.main[i]
		d.undo = nil
	}
	if c.Loader != nil {
		bodyKeep := int(c.MaxReorg) + 16 // bu kadar bloktan derindeki gövdeler bellekten atılır (hafiflik)
		for i := len(c.main) - 1 - bodyKeep; i >= 0 && i >= len(c.main)-1-bodyKeep-len(path)-1; i-- {
			c.main[i].b = nil
		}
	}
	return nil
}

// ValidMinerMsg, COINBASE notunun kurallara uyduğunu denetler (düğüm başlangıcında erken ret için de kullanılır).
func ValidMinerMsg(msg []byte) error {
	if len(msg) > MaxCoinbaseMsg {
		return fmt.Errorf("madenci mesajı en çok %d bayt olabilir (%d)", MaxCoinbaseMsg, len(msg))
	}
	if !validText(msg) {
		return errors.New("madenci mesajı geçerli UTF-8 metin olmalı")
	}
	return nil
}

// NewCandidate, uç bloğun üzerine aday blok kurar: txs'den (madencinin tercih sırası, örn. ücrete göre) geçerli olanları
// boyut sınırına kadar seçer ve başa madencinin COINBASE işlemini koyar (ödül + ücretler). Nonce aranmamıştır.
func (c *Chain) NewCandidate(txs []*Tx, now time.Time, miner [32]byte, msg []byte) (*Block, error) {
	if err := ValidMinerMsg(msg); err != nil {
		return nil, err
	}
	if zero(miner[:]) {
		return nil, errors.New("madenci adresi sıfır olamaz")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.tip
	height := p.height + 1
	c.state.Content = newOverlay(c.Content) // aday kurulumu kuru çalıştırmadır
	c.state.Height = height
	c.state.WorkExtra = c.workExtraLocked(p, height)
	cb := &Tx{Kind: KindCoinbase, Height: height, Msg: append([]byte(nil), msg...),
		Outputs: []Output{{Value: 1, Asset: AssetTelif, Owner: miner}, {Value: PatentSubsidy(height), Asset: AssetPatent, Owner: miner}}}
	size := cb.Size() + 8
	var picked []*Tx
	var undos []Undo
	var fees uint64
	free := 0
	for _, t := range txs {
		sz := t.Size()
		if t.Kind != KindNormal || size+sz > MaxBlockBody {
			continue
		}
		fee, u, err := c.state.ApplyTx(t)
		if err != nil {
			continue
		}
		if fees+fee < fees || Subsidy(height)+fees+fee > MaxMoney { // taşma: bu işlemi alma
			u()
			continue
		}
		if IsFreeTx(t, fee) {
			if c.P.hardened(height) && free >= MaxFreeTxsPerBlock {
				u() // kota doldu: ücretsiz işlemi bu bloğa alma
				continue
			}
			free++
		}
		undos = append(undos, u)
		picked = append(picked, t)
		fees += fee
		size += sz
	}
	for i := len(undos) - 1; i >= 0; i-- {
		undos[i]()
	}
	cb.Outputs[0].Value = Subsidy(height) + fees
	cb.Invalidate()
	t := uint64(now.Unix())
	if m := c.mtp(p); t <= m {
		t = m + 1
	}
	b := &Block{Header: Header{Version: 1, Height: height, PrevID: p.id, Time: t}, Txs: append([]*Tx{cb}, picked...)}
	b.Header.MerkleRoot = MerkleRoot(b.Leaves())
	b.Header.Bits, _ = c.requiredBits(p, height, t)
	return b, nil
}
