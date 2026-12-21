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

func TestWorstIsLowestRateNewestOnTie(t *testing.T) {
	old := &poolEntry{fee: 0, size: 100}
	mid := &poolEntry{fee: 5000, size: 100}
	young := &poolEntry{fee: 0, size: 100}
	m := poolWith(old, mid, young)
	if m.worstLocked() != young {
		t.Fatal("eşitlikte en yeni ücretsiz işlem seçilmeliydi")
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
