package node

import (
	"errors"
	"sync"

	"github.com/tucibeyin/fikrimdir/chain"
)

const (
	poolMaxEvents = 5000
	poolMaxBytes  = 16 << 20
)

// Mempool, onaylanmamış olayların hafif havuzudur. İlk gelen kazanır (aynı çıktıyı harcayan ikinci olay reddedilir).
// Sınırlama: aynı fikre ait zincirleme (henüz onaylanmamış olaya bağlanan) olay, öncekinin bloğa girmesine kadar kabul edilmez.
type Mempool struct {
	ch    *chain.Chain
	mu    sync.Mutex
	order []chain.Hash
	evs   map[chain.Hash]*chain.Event
	spent map[chain.Hash]chain.Hash // harcanan çıktı (prev_event_id) -> olay kimliği
	bytes int
}

func NewMempool(ch *chain.Chain) *Mempool {
	return &Mempool{ch: ch, evs: map[chain.Hash]*chain.Event{}, spent: map[chain.Hash]chain.Hash{}}
}

func (m *Mempool) Len() int { m.mu.Lock(); defer m.mu.Unlock(); return len(m.evs) }

func (m *Mempool) Has(id chain.Hash) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.evs[id]
	return ok
}

func (m *Mempool) Get(id chain.Hash) (*chain.Event, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.evs[id]
	return e, ok
}

// Events, geliş sırasıyla olayları verir.
func (m *Mempool) Events() []*chain.Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*chain.Event, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.evs[id])
	}
	return out
}

// Add, olayı doğrular ve ekler. (accepted=false, err=nil) zaten var demektir.
func (m *Mempool) Add(e *chain.Event) (bool, error) {
	id := e.ID()
	m.mu.Lock()
	if _, ok := m.evs[id]; ok {
		m.mu.Unlock()
		return false, nil
	}
	m.mu.Unlock()
	if err := m.ch.CheckEvent(e); err != nil { // ağır kısım kilitsiz
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.evs[id]; ok {
		return false, nil
	}
	if e.Type != chain.TypeMint {
		if other, ok := m.spent[e.PrevEventID]; ok && other != id {
			return false, errors.New("mempool: aynı çıktıyı harcayan başka olay var")
		}
	}
	sz := chain.BodySize + len(e.Payload) + chain.TrailerSize
	if len(m.evs) >= poolMaxEvents || m.bytes+sz > poolMaxBytes {
		return false, errors.New("mempool dolu")
	}
	m.evs[id] = e
	m.order = append(m.order, id)
	if e.Type != chain.TypeMint {
		m.spent[e.PrevEventID] = id
	}
	m.bytes += sz
	return true, nil
}

func (m *Mempool) drop(id chain.Hash) {
	e, ok := m.evs[id]
	if !ok {
		return
	}
	delete(m.evs, id)
	if e.Type != chain.TypeMint && m.spent[e.PrevEventID] == id {
		delete(m.spent, e.PrevEventID)
	}
	m.bytes -= chain.BodySize + len(e.Payload) + chain.TrailerSize
	for i, x := range m.order {
		if x == id {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}

// Revalidate, uç değişince uygulanamaz hale gelen olayları atar (bloğa girenler, çakışanlar).
func (m *Mempool) Revalidate() {
	for _, e := range m.Events() {
		if err := m.ch.CheckEvent(e); err != nil {
			m.mu.Lock()
			m.drop(e.ID())
			m.mu.Unlock()
		}
	}
}
