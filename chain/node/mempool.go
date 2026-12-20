package node

import (
	"errors"
	"sort"
	"sync"

	"github.com/tucibeyin/fikrimdir/chain"
)

const (
	poolMaxTxs   = 5000
	poolMaxBytes = 128 << 20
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

// Mempool, onaylanmamış işlemlerin hafif havuzudur. İlk gelen kazanır: aynı çıktıyı harcayan ikinci işlem reddedilir.
// Sınırlama: onaylanmamış bir çıktıyı harcayan işlem, o çıktı bloğa girene kadar kabul edilmez.
type Mempool struct {
	ch    *chain.Chain
	mu    sync.Mutex
	order []chain.Hash
	txs   map[chain.Hash]*poolEntry
	spent map[chain.Outpoint]chain.Hash
	bytes int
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

func (m *Mempool) full(size int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.txs) >= poolMaxTxs || m.bytes+size > poolMaxBytes
}

// Add, işlemi doğrular ve ekler. (false, nil) zaten var demektir.
func (m *Mempool) Add(t *chain.Tx) (bool, error) {
	id := t.ID()
	if m.Has(id) {
		return false, nil
	}
	if m.full(t.Size()) { // pahalı doğrulamadan (imza, hashcash) önce ucuz ret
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
	sz := t.Size()
	if len(m.txs) >= poolMaxTxs || m.bytes+sz > poolMaxBytes {
		return false, ErrPoolFull
	}
	m.txs[id] = &poolEntry{t, fee, sz}
	m.order = append(m.order, id)
	for _, in := range t.Inputs {
		m.spent[in.Prev] = id
	}
	m.bytes += sz
	return true, nil
}

func (m *Mempool) drop(id chain.Hash) {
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
		return float64(es[i].fee)/float64(es[i].size) > float64(es[j].fee)/float64(es[j].size)
	})
	out := make([]*chain.Tx, len(es))
	for i, e := range es {
		out[i] = e.tx
	}
	return out
}
