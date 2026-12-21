package node

import (
	"errors"
	"math/bits"
	"sort"
	"sync"

	"github.com/tucibeyin/fikrimdir/chain"
)

const (
	poolMaxTxs   = 5000
	poolMaxBytes = 128 << 20
	// Ücretsiz (yalnız hashcash ile giren) işlemler havuzun en çok onda birini tutabilir: ücretli işlem hiçbir zaman
	// ücretsiz seliyle dışarıda kalmaz.
	poolMaxFreeTxs   = poolMaxTxs / 10
	poolMaxFreeBytes = poolMaxBytes / 10
)

// ErrPoolFull ve ErrPoolConflict, eşin kusuru olmayan (yerel durum) ret nedenleridir: eş cezalandırılmaz.
var (
	ErrPoolFull     = errors.New("mempool dolu")
	ErrPoolConflict = errors.New("mempool: aynı çıktıyı harcayan başka işlem var")
)

type poolEntry struct {
	tx   *chain.Tx
	fee  uint64
	size int
}

// free, işlemin ücretsiz (hashcash ile giren) sayılıp sayılmadığıdır.
func (e *poolEntry) free() bool { return e.fee < chain.MinFee(e.size) }

// rateLess, a'nın bayt başına ücretinin b'ninkinden küçük olup olmadığını tam sayıyla (128 bit çarpım) söyler:
// a.fee/a.size < b.fee/b.size  ⇔  a.fee*b.size < b.fee*a.size. Kayan noktanın uint64'te yuvarlama hatası yoktur.
func rateLess(a, b *poolEntry) bool {
	ah, al := bits.Mul64(a.fee, uint64(b.size))
	bh, bl := bits.Mul64(b.fee, uint64(a.size))
	return ah < bh || (ah == bh && al < bl)
}

// Mempool, onaylanmamış işlemlerin hafif havuzudur. İlk gelen kazanır: aynı çıktıyı harcayan ikinci işlem reddedilir.
// Sınırlama: onaylanmamış bir çıktıyı harcayan işlem, o çıktı bloğa girene kadar kabul edilmez.
type Mempool struct {
	ch    *chain.Chain
	mu    sync.Mutex
	order []chain.Hash
	txs   map[chain.Hash]*poolEntry
	spent map[chain.Outpoint]chain.Hash
	bytes int
	// ücretsiz işlemlerin sayısı ve bayt toplamı (kota için)
	freeTxs, freeBytes int
}

func NewMempool(ch *chain.Chain) *Mempool {
	return &Mempool{ch: ch, txs: map[chain.Hash]*poolEntry{}, spent: map[chain.Outpoint]chain.Hash{}}
}

func (m *Mempool) Len() int { m.mu.Lock(); defer m.mu.Unlock(); return len(m.txs) }

func (m *Mempool) Has(id chain.Hash) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.txs[id]
	return ok
}

func (m *Mempool) Get(id chain.Hash) (*chain.Tx, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.txs[id]
	if !ok {
		return nil, false
	}
	return e.tx, true
}

// Txs, geliş sırasıyla işlemleri verir.
func (m *Mempool) Txs() []*chain.Tx {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*chain.Tx, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.txs[id].tx)
	}
	return out
}

func (m *Mempool) freeQuotaFull() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.freeTxs >= poolMaxFreeTxs || m.freeBytes >= poolMaxFreeBytes
}

// Add, işlemi doğrular ve ekler. (false, nil) zaten var demektir. Havuz doluysa bayt başına ücreti en düşük işlem,
// yenisi daha yüksek ücretliyse tahliye edilir; ücretsiz işlemler ayrı ve küçük bir kotayla sınırlıdır.
func (m *Mempool) Add(t *chain.Tx) (bool, error) {
	id := t.ID()
	if m.Has(id) {
		return false, nil
	}
	if len(t.Inputs) == 0 && m.freeQuotaFull() { // girdisiz işlem ücretsizdir: kota doluysa pahalı doğrulamaya girme
		return false, ErrPoolFull
	}
	fee, err := m.ch.CheckTx(t) // ağır kısım kilitsiz
	if err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.txs[id]; ok {
		return false, nil
	}
	for _, in := range t.Inputs {
		if other, ok := m.spent[in.Prev]; ok && other != id {
			return false, ErrPoolConflict
		}
	}
	e := &poolEntry{t, fee, t.Size()}
	if e.free() && (m.freeTxs >= poolMaxFreeTxs || m.freeBytes+e.size > poolMaxFreeBytes) {
		return false, ErrPoolFull // ücretsiz kota doldu; ücretli işlemler etkilenmez
	}
	// İki aşamalı tahliye: yer açmak için atılacak işlemler ÖNCE seçilir, hepsinin yeni işlemden zayıf olduğu ve
	// yerin yettiği doğrulanır; ancak o zaman silinir. Reddedilen bir işlem havuzdan hiçbir şey silemez.
	if victims, ok := m.evictionPlanLocked(e); !ok {
		return false, ErrPoolFull
	} else {
		for _, v := range victims {
			m.dropLocked(v.tx.ID())
		}
	}
	m.txs[id] = e
	m.order = append(m.order, id)
	for _, in := range t.Inputs {
		m.spent[in.Prev] = id
	}
	m.bytes += e.size
	if e.free() {
		m.freeTxs++
		m.freeBytes += e.size
	}
	return true, nil
}

// evictionPlanLocked, e'nin havuza sığması için atılması gereken işlemleri (en zayıftan başlayarak) verir. Yer
// zaten varsa boş liste ve true döner. Gereken yeri açabilmek için atılacakların hepsi e'den kesin zayıf olmalıdır;
// değilse (false) hiçbir şey silinmemelidir. Havuzu değiştirmez; mu tutulurken çağrılır.
func (m *Mempool) evictionPlanLocked(e *poolEntry) ([]*poolEntry, bool) {
	txs, bytes := len(m.txs), m.bytes
	if txs < poolMaxTxs && bytes+e.size <= poolMaxBytes {
		return nil, true
	}
	order := make([]*poolEntry, 0, len(m.order))
	for i := len(m.order) - 1; i >= 0; i-- { // yeniden eskiye: eşitlikte yeni olan önce atılır
		order = append(order, m.txs[m.order[i]])
	}
	sort.SliceStable(order, func(i, j int) bool { return rateLess(order[i], order[j]) })
	var victims []*poolEntry
	for _, v := range order {
		if txs < poolMaxTxs && bytes+e.size <= poolMaxBytes {
			break
		}
		if !rateLess(v, e) {
			return nil, false // kalanların hepsi en az e kadar iyi: yer açılamaz
		}
		victims = append(victims, v)
		txs--
		bytes -= v.size
	}
	if txs >= poolMaxTxs || bytes+e.size > poolMaxBytes {
		return nil, false
	}
	return victims, true
}

func (m *Mempool) drop(id chain.Hash) { m.dropLocked(id) }

func (m *Mempool) dropLocked(id chain.Hash) {
	e, ok := m.txs[id]
	if !ok {
		return
	}
	delete(m.txs, id)
	for _, in := range e.tx.Inputs {
		if m.spent[in.Prev] == id {
			delete(m.spent, in.Prev)
		}
	}
	m.bytes -= e.size
	if e.free() {
		m.freeTxs--
		m.freeBytes -= e.size
	}
	for i, x := range m.order {
		if x == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}

// Revalidate, uç değişince uygulanamaz hale gelen işlemleri atar (bloğa girenler, çakışanlar).
func (m *Mempool) Revalidate() {
	for _, t := range m.Txs() {
		if _, err := m.ch.CheckTx(t); err != nil {
			m.mu.Lock()
			m.drop(t.ID())
			m.mu.Unlock()
		}
	}
}

// ByFee, işlemleri bayt başına ücrete göre (azalan) sıralar; eşitlikte geliş sırası korunur.
func (m *Mempool) ByFee() []*chain.Tx {
	m.mu.Lock()
	es := make([]*poolEntry, 0, len(m.order))
	for _, id := range m.order {
		es = append(es, m.txs[id])
	}
	m.mu.Unlock()
	sort.SliceStable(es, func(i, j int) bool {
		return rateLess(es[j], es[i])
	})
	out := make([]*chain.Tx, len(es))
	for i, e := range es {
		out[i] = e.tx
	}
	return out
}
