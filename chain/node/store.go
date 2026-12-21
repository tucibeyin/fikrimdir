// Package node, zincir çekirdeğinin üstündeki kalıcılık, mempool, P2P, madencilik ve RPC katmanıdır.
package node

import (
	"encoding/binary"
	"errors"
	"io"
	"time"

	bolt "go.etcd.io/bbolt"

	"github.com/tucibeyin/fikrimdir/chain"
)

var (
	bMain    = []byte("main")    // yükseklik -> ham blok (yalnızca en iyi zincir)
	bIDs     = []byte("ids")     // blok kimliği -> yükseklik
	bContent = []byte("content") // içerik taşıyan olay kimliği -> içerik (REVEAL doğrulaması)
)

// Store, tek dosyalı gömülü depodur (bbolt). Yalnızca en iyi zinciri saklar; yan dallar bellekte kalır.
type Store struct{ db *bolt.DB }

func OpenStore(path string) (*Store, error) {
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 3 * time.Second})
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		for _, b := range [][]byte{bMain, bIDs, bContent} {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// ResetContent, içerik kovasını boşaltır. İçerik kovası TÜREVDİR: her blok uygulanırken kayıtlardaki içerikten yeniden
// yazılır (chain.applyBlock). Bu yüzden açılışta sıfırlanıp zincirin tekrar oynatılmasıyla birebir yeniden kurulur;
// çökme anında main ile content arasındaki sapma ve yetim dallardan kalan artıklar kendiliğinden temizlenir.
func (s *Store) ResetContent() error {
	return s.db.Update(func(tx *bolt.Tx) error {
		if err := tx.DeleteBucket(bContent); err != nil {
			return err
		}
		_, err := tx.CreateBucket(bContent)
		return err
	})
}

// Snapshot, veritabanının tutarlı bir kopyasını w'ya yazar (bbolt okuma işlemi; yazmayı engellemez, düğümü durdurmaz).
func (s *Store) Snapshot(w io.Writer) error {
	return s.db.View(func(tx *bolt.Tx) error { _, err := tx.WriteTo(w); return err })
}

func hkey(h uint32) []byte { k := make([]byte, 4); binary.BigEndian.PutUint32(k, h); return k }

// SaveMain, fork yüksekliğinin üstünü siler ve yeni blokları yazar (chain.OnTip kancası).
func (s *Store) SaveMain(fork uint32, blocks []*chain.Block) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		main, ids := tx.Bucket(bMain), tx.Bucket(bIDs)
		var dropK, dropID [][]byte
		c := main.Cursor()
		for k, v := c.Seek(hkey(fork + 1)); k != nil; k, v = c.Next() {
			id := chain.SHA256(v[:chain.HeaderSize])
			dropK = append(dropK, append([]byte(nil), k...))
			dropID = append(dropID, id[:])
		}
		for i := range dropK {
			if err := main.Delete(dropK[i]); err != nil {
				return err
			}
			if err := ids.Delete(dropID[i]); err != nil {
				return err
			}
		}
		for _, b := range blocks {
			id := b.Header.ID()
			if err := main.Put(hkey(b.Header.Height), b.Marshal()); err != nil {
				return err
			}
			if err := ids.Put(id[:], hkey(b.Header.Height)); err != nil {
				return err
			}
		}
		return nil
	})
}

// LoadMain, kayıtlı en iyi zinciri artan yükseklikle verir. Her blok kendi kısa okuma işleminde okunur:
// geri çağrı yazma yapabilir (içerik deposu), açık bir okuma işlemi içinde yazmak bbolt'ta kilitlenme yapar.
func (s *Store) LoadMain(fn func(*chain.Block) error) error {
	for h := uint32(1); ; h++ {
		raw, err := s.RawAt(h)
		if err != nil {
			return nil // yükseklik bitti
		}
		b, err := chain.UnmarshalBlock(raw)
		if err != nil {
			return err
		}
		if err := fn(b); err != nil {
			return err
		}
	}
}

// RawAt, yükseklikteki ham bloğu verir.
func (s *Store) RawAt(h uint32) ([]byte, error) {
	var out []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		v := tx.Bucket(bMain).Get(hkey(h))
		if v == nil {
			return errors.New("blok yok")
		}
		out = append([]byte(nil), v...)
		return nil
	})
	return out, err
}

// LoaderByID, chain.Loader için: kimlikten blok gövdesini yükler.
func (s *Store) LoaderByID(id chain.Hash) (*chain.Block, error) {
	var raw []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		hk := tx.Bucket(bIDs).Get(id[:])
		if hk == nil {
			return errors.New("blok diskte yok")
		}
		raw = append([]byte(nil), tx.Bucket(bMain).Get(hk)...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return chain.UnmarshalBlock(raw)
}

// chain.ContentStore uygulaması.
func (s *Store) Put(id chain.Hash, content []byte) error {
	return s.db.Update(func(tx *bolt.Tx) error { return tx.Bucket(bContent).Put(id[:], content) })
}

// ApplyBatch, chain.BatchContentStore: bir bloğun içerik yazımlarını tek işlemde (tek fsync) uygular.
func (s *Store) ApplyBatch(puts map[chain.Hash][]byte, dels []chain.Hash) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bContent)
		for id, c := range puts {
			if err := b.Put(id[:], c); err != nil {
				return err
			}
		}
		for _, id := range dels {
			if err := b.Delete(id[:]); err != nil {
				return err
			}
		}
		return nil
	})
}
func (s *Store) Del(id chain.Hash) {
	_ = s.db.Update(func(tx *bolt.Tx) error { return tx.Bucket(bContent).Delete(id[:]) })
}
func (s *Store) Get(id chain.Hash) ([]byte, bool) {
	var out []byte
	_ = s.db.View(func(tx *bolt.Tx) error {
		if v := tx.Bucket(bContent).Get(id[:]); v != nil {
			out = append([]byte(nil), v...)
		}
		return nil
	})
	return out, out != nil
}
