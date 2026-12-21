package node

import (
	"sync"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

// inflightTTL, istenmiş bir bloğun gelmesi için beklenen süredir; aşılırsa başka eşten yeniden istenebilir.
const inflightTTL = 90 * time.Second

// inflightSet, getdata ile istenip henüz gelmemiş blokları tutar. Aynı bloğu duyuran N eş için N kez (N×16 MiB)
// indirmeyi önler: her blok bir anda yalnız bir eşten istenir.
type inflightSet struct {
	mu  sync.Mutex
	req map[chain.Hash]time.Time
}

func newInflightSet() *inflightSet { return &inflightSet{req: map[chain.Hash]time.Time{}} }

// claim, ids içinden şu an yolda olmayanları (ya da süresi dolanları) işaretler ve döndürür.
func (s *inflightSet) claim(ids []chain.Hash, now time.Time) []chain.Hash {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, at := range s.req { // süresi dolanları temizle: harita sınırsız büyümesin
		if now.Sub(at) > inflightTTL {
			delete(s.req, id)
		}
	}
	out := make([]chain.Hash, 0, len(ids))
	for _, id := range ids {
		if _, busy := s.req[id]; busy {
			continue
		}
		s.req[id] = now
		out = append(out, id)
	}
	return out
}

// release, blok geldiğinde (kabul ya da ret fark etmez) kaydı siler.
func (s *inflightSet) release(id chain.Hash) {
	s.mu.Lock()
	delete(s.req, id)
	s.mu.Unlock()
}

func (s *inflightSet) len() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.req) }
