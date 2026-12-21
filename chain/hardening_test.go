package chain

import (
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"
	"time"
)

// spyStore, kalıcı içerik deposunu taklit eder: yazım sayısını sayar ve isteğe bağlı olarak disk hatası verir.
type spyStore struct {
	memContent
	puts, batches int
	fail          bool
}

func newSpy() *spyStore { return &spyStore{memContent: memContent{}} }

func (s *spyStore) Put(id Hash, c []byte) error {
	if s.fail {
		return errors.New("disk dolu")
	}
	s.puts++
	return s.memContent.Put(id, c)
}

func (s *spyStore) ApplyBatch(puts map[Hash][]byte, dels []Hash) error {
	if s.fail {
		return errors.New("disk dolu")
	}
	s.batches++
	for id, c := range puts {
		s.memContent[id] = c
	}
	for _, id := range dels {
		delete(s.memContent, id)
	}
	return nil
}

// Mempool kontrolü ve aday blok kuruluşu kalıcı depoya yazmaz (fsync fırtınası/DoS yok); blok tek toplu yazımla işlenir.
func TestDryRunsDoNotTouchPersistentStore(t *testing.T) {
	c, g := newTestChain()
	spy := newSpy()
	c.Content = spy
	m := freeMint(keyOf(31), recPublic("kuru çalıştırma", "not"))
	if _, err := c.CheckTx(m); err != nil {
		t.Fatal(err)
	}
	if _, err := c.NewCandidate([]*Tx{m}, time.Unix(int64(g)+600, 0), testMiner, nil); err != nil {
		t.Fatal(err)
	}
	if spy.puts != 0 || spy.batches != 0 || len(spy.memContent) != 0 {
		t.Fatalf("kuru çalıştırma kalıcı depoya yazdı: puts=%d batches=%d", spy.puts, spy.batches)
	}
	b1 := mineBlock(t, c, g, []*Tx{m}, 600)
	if err := c.AddBlock(b1); err != nil {
		t.Fatal(err)
	}
	if spy.puts != 0 || spy.batches != 1 || len(spy.memContent) != 1 {
		t.Fatalf("blok tek toplu yazımla işlenmeli: puts=%d batches=%d içerik=%d", spy.puts, spy.batches, len(spy.memContent))
	}
}

// Disk hatası bloğu geçersiz yapmaz ve yutulmaz; disk düzelince aynı blok kabul edilir.
func TestStorageFailureIsNotInvalidBlock(t *testing.T) {
	c, g := newTestChain()
	spy := newSpy()
	c.Content = spy
	m := freeMint(keyOf(31), recPublic("disk hatası", "not"))
	b1 := mineBlock(t, c, g, []*Tx{m}, 600)
	spy.fail = true
	err := c.AddBlock(b1)
	if !errors.Is(err, ErrStorage) {
		t.Fatalf("ErrStorage beklenir: %v", err)
	}
	if c.Height() != 0 || c.FikirCount() != 0 {
		t.Fatal("başarısız blok durumu değiştirmemeli")
	}
	spy.fail = false
	if err := c.AddBlock(b1); err != nil {
		t.Fatalf("disk düzelince blok kabul edilmeli: %v", err)
	}
	if c.Height() != 1 || c.FikirCount() != 1 || len(spy.memContent) != 1 {
		t.Fatal("blok uygulanmadı")
	}
}

func TestCheckOrphan(t *testing.T) {
	c, g := newTestChain()
	mk := func() Header {
		return Header{Version: 1, Height: 9, PrevID: Hash{9}, Time: g + 100, Bits: c.P.GenesisBits}
	}
	ok := mk()
	if !MineHeader(&ok, nil) {
		t.Fatal("mine")
	}
	if err := c.CheckOrphan(&ok); err != nil {
		t.Fatalf("PoW'lu başlık kabul edilmeli: %v", err)
	}
	// PoW'suz: hedefi sağlamayan bir nonce bul
	bad := mk()
	for bad.Nonce = 0; bad.MeetsTarget(); bad.Nonce++ {
	}
	if err := c.CheckOrphan(&bad); err == nil {
		t.Fatal("PoW'suz yetim kabul edilmemeli (bedava veri tamponlanır)")
	}
	easier := ok
	easier.Bits = 0x2100ffff // genesis hedefinden kolay
	if err := c.CheckOrphan(&easier); err == nil {
		t.Fatal("ağın en kolay hedefinden kolay başlık kabul edilmemeli")
	}
	future := ok
	future.Time = uint64(c.Now().Unix()) + MaxFutureSeconds + 1
	if err := c.CheckOrphan(&future); !errors.Is(err, ErrTimeTooNew) {
		t.Fatalf("gelecek zaman: %v", err)
	}
	v2 := ok
	v2.Version = 2
	if err := c.CheckOrphan(&v2); err == nil {
		t.Fatal("sürüm 2 kabul edilmemeli")
	}
}

func TestValidMinerMsg(t *testing.T) {
	if err := ValidMinerMsg([]byte("fikrimdir")); err != nil {
		t.Fatal(err)
	}
	if err := ValidMinerMsg([]byte(strings.Repeat("a", MaxCoinbaseMsg))); err != nil {
		t.Fatal("sınırdaki mesaj geçerli olmalı")
	}
	if err := ValidMinerMsg([]byte(strings.Repeat("a", MaxCoinbaseMsg+1))); err == nil {
		t.Fatal("sınırı aşan mesaj reddedilmeli (düğüm başlangıcında)")
	}
	if err := ValidMinerMsg([]byte{0xff, 0xfe}); err == nil {
		t.Fatal("geçersiz UTF-8 reddedilmeli")
	}
}

// UPDATE, NoUpdateFrom yüksekliğinden itibaren kapalıdır ("bir kez yazılır, kalır"); öncesinde geçerlidir ve
// geçmiş bloklar geçerli kalır.
func TestUpdateClosedFromHeight(t *testing.T) {
	A := keyOf(70)
	st, coins := fundedState(t, A)
	mint := spend(t, coins[:1], []ed25519.PrivateKey{A}, []Output{{Owner: pubOf(A), Rec: recPublic("v1", "")}}, pubOf(A))
	if _, _, err := st.ApplyTx(mint); err != nil {
		t.Fatal(err)
	}
	iid := DeriveFikirID(mint.ID(), 0)
	st.NoUpdateFrom = st.Height + 2
	update := func(text string) *Tx {
		f, _ := st.Fikir(iid)
		var c Owned
		for _, o := range st.OwnedBy(pubOf(A)) {
			if !o.HasFikir && o.Asset == AssetTelif && o.Value > 1000 {
				c = o
				break
			}
		}
		r := recPublic(text, "")
		r.Kind, r.FikirID = RecUpdate, iid
		return spend(t, []Owned{f, c}, []ed25519.PrivateKey{A, A}, []Output{{Owner: pubOf(A), Rec: r}}, pubOf(A))
	}
	st.Height = st.NoUpdateFrom - 1
	if _, _, err := st.ApplyTx(update("v2")); err != nil {
		t.Fatal("kapanıştan önce UPDATE geçerli olmalı:", err)
	}
	st.Height = st.NoUpdateFrom
	_, _, err := st.ApplyTx(update("v3"))
	if err == nil || !strings.Contains(err.Error(), "UPDATE kapalı") {
		t.Fatalf("kapanış yüksekliğinde UPDATE reddedilmeli, hata: %v", err)
	}
	if f, _ := st.Fikir(iid); f.Fikir.ContentHash != SHA256([]byte("v2")) {
		t.Fatal("reddedilen UPDATE içeriği değiştirdi")
	}
	// parametre zincire aktarılır; 0 = kapatma yok
	p := TestParams()
	p.UpdateOffHeight = 7
	if New(p).state.NoUpdateFrom != 7 || New(TestParams()).state.NoUpdateFrom != 0 {
		t.Fatal("UpdateOffHeight durumu aktarılmadı")
	}
	if mp, _ := MainnetParams(); mp.UpdateOffHeight != MainnetUpdateOffHeight {
		t.Fatal("mainnet UpdateOffHeight tanımlı değil")
	}
}

// Kalıcılık (OnTip) başarısız olursa düğüm diskte olmayan bir uca geçmez: blok ErrStorage ile reddedilir, uç ve
// durum aynı kalır; disk düzelince aynı blok kabul edilir (blok geçersiz sayılmaz).
func TestTipPersistFailureRollsBack(t *testing.T) {
	c, gt := newTestChain()
	b1 := mineN(t, c, 1, gt)
	failing := true
	c.OnTip = func(uint32, []*Block) error {
		if failing {
			return errors.New("disk dolu")
		}
		return nil
	}
	b2 := mineBlock(t, c, b1.Header.Time, nil, 600)
	tipBefore, hBefore := c.Tip()
	balBefore := c.Balance(testMiner, AssetTelif)
	if err := c.AddBlock(b2); !errors.Is(err, ErrStorage) {
		t.Fatalf("ErrStorage bekleniyordu: %v", err)
	}
	if id, h := c.Tip(); id != tipBefore || h != hBefore {
		t.Fatal("uç değişmemeliydi")
	}
	if c.Balance(testMiner, AssetTelif) != balBefore {
		t.Fatal("durum geri alınmalıydı")
	}
	failing = false
	if err := c.AddBlock(b2); err != nil {
		t.Fatalf("disk düzelince blok kabul edilmeliydi: %v", err)
	}
	if _, h := c.Tip(); h != hBefore+1 {
		t.Fatal("uç ilerlemeliydi")
	}
}
