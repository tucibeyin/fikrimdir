package node

import (
	"math"
	"testing"

	"github.com/tucibeyin/fikrimdir/chain"
)

func TestRateLessExactForLargeValues(t *testing.T) {
	// float64'te 2^53 üstünde ayırt edilemeyen iki oran tam sayı çarpımıyla ayrılır.
	a := &poolEntry{fee: math.MaxUint64 - 1, size: 3}
	b := &poolEntry{fee: math.MaxUint64, size: 3}
	if !rateLess(a, b) || rateLess(b, a) || rateLess(a, a) {
		t.Fatal("rateLess tam sıralama vermiyor")
	}
	cheap := &poolEntry{fee: 10, size: 100} // 0,1 / bayt
	dear := &poolEntry{fee: 10, size: 10}   // 1 / bayt
	if !rateLess(cheap, dear) || rateLess(dear, cheap) {
		t.Fatal("bayt başına oran yanlış")
	}
}

func poolWith(es ...*poolEntry) *Mempool {
	m := &Mempool{txs: map[chain.Hash]*poolEntry{}, spent: map[chain.Outpoint]chain.Hash{}}
	for i, e := range es {
		e.tx = &chain.Tx{Kind: chain.KindCoinbase, Height: uint32(i + 1)} // txid gövdeye bağlı: her işlem farklı
		id := e.tx.ID()
		m.txs[id] = e
		m.order = append(m.order, id)
		m.bytes += e.size
		if e.free() {
			m.freeTxs++
			m.freeBytes += e.size
		}
	}
	return m
}

func TestEvictionPlanFreesEnoughOrNothing(t *testing.T) {
	m := poolWith(&poolEntry{fee: 0, size: 100}, &poolEntry{fee: 5000, size: 100}, &poolEntry{fee: 0, size: 100})
	// yer var: boş plan
	if v, ok := m.evictionPlanLocked(&poolEntry{fee: 1, size: 10}); !ok || len(v) != 0 {
		t.Fatal("yer varken tahliye gerekmez")
	}
	// havuzu sayıca doldur
	for len(m.txs) < poolMaxTxs {
		e := &poolEntry{tx: &chain.Tx{Kind: chain.KindCoinbase, Height: uint32(len(m.txs) + 1000)}, fee: 100, size: 100}
		id := e.tx.ID()
		m.txs[id], m.bytes = e, m.bytes+e.size
		m.order = append(m.order, id)
	}
	// yeni işlem ücretsizlerden iyi: bir tanesini (en yeni ücretsiz) atmalı
	v, ok := m.evictionPlanLocked(&poolEntry{fee: 50, size: 100})
	if !ok || len(v) != 1 || v[0].fee != 0 {
		t.Fatalf("tek ücretsiz tahliye edilmeliydi: ok=%v n=%d", ok, len(v))
	}
	// yeni işlem herkesten zayıf: reddedilir, plan boş
	if v, ok := m.evictionPlanLocked(&poolEntry{fee: 0, size: 100}); ok || v != nil {
		t.Fatal("en zayıf işlem tahliye ettiremez")
	}
}

// Büyük ama düşük ücretli işlem, küçük işlemleri silip kendisi girememeli (reddedilen işlem havuzu boşaltamaz).
func TestRejectedBigTxEvictsNothing(t *testing.T) {
	m := &Mempool{txs: map[chain.Hash]*poolEntry{}, spent: map[chain.Outpoint]chain.Hash{}}
	for i := 0; i < 100; i++ { // 100 küçük, orta ücretli işlem; sayı sınırını doldurmak için fazlası
		e := &poolEntry{tx: &chain.Tx{Kind: chain.KindCoinbase, Height: uint32(i + 1)}, fee: 100, size: 1 << 20}
		id := e.tx.ID()
		m.txs[id], m.bytes = e, m.bytes+e.size
		m.order = append(m.order, id)
	}
	// 100 MiB dolu; yeni 60 MiB işlem 100 işlemin yarısından fazlasını silmeden sığmaz ve oranı hepsinden düşük
	big := &poolEntry{fee: 10, size: 60 << 20}
	if v, ok := m.evictionPlanLocked(big); ok || v != nil {
		t.Fatal("zayıf büyük işlem plan alamamalı")
	}
	if len(m.txs) != 100 {
		t.Fatal("plan havuzu değiştirmemeli")
	}
}

func TestDropKeepsFreeCounters(t *testing.T) {
	free := &poolEntry{fee: 0, size: 100}
	paid := &poolEntry{fee: chain.MinFee(100), size: 100}
	m := poolWith(free, paid)
	if m.freeTxs != 1 || m.freeBytes != 100 {
		t.Fatalf("başlangıç sayaçları: %d %d", m.freeTxs, m.freeBytes)
	}
	m.dropLocked(free.tx.ID())
	if m.freeTxs != 0 || m.freeBytes != 0 || m.bytes != 100 || len(m.order) != 1 {
		t.Fatalf("tahliye sonrası: %d %d %d %d", m.freeTxs, m.freeBytes, m.bytes, len(m.order))
	}
}
