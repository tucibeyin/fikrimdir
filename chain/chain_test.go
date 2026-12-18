package chain

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"
)

func keyOf(b byte) ed25519.PrivateKey         { return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{b}, 32)) }
func pubOf(p ed25519.PrivateKey) (o [32]byte) { copy(o[:], p.Public().(ed25519.PublicKey)); return }

// build, payload'ı (not||içerik) kurar, hashcash çözer ve imzalar.
func build(e *Event, note, content []byte, signer ed25519.PrivateKey, extra int) *Event {
	e.Version = EventVersion
	e.NoteLen, e.ContentLen = uint16(len(note)), uint32(len(content))
	e.Payload = append(append([]byte(nil), note...), content...)
	if len(e.Payload) > 0 {
		e.PayloadSHA256 = SHA256(e.Payload)
	}
	e.Mine(extra)
	e.Sign(signer)
	return e
}

func mintPublic(t *testing.T, owner ed25519.PrivateKey, text string) *Event {
	t.Helper()
	c := []byte(text)
	e := &Event{Type: TypeMint, Mode: ModePublic, Seq: 1, OwnerPub: pubOf(owner), ContentHash: SHA256(c), T: 1}
	return build(e, nil, c, owner, 0)
}

type priv struct {
	ev   *Event
	k    [32]byte
	salt [32]byte
	text []byte
}

func mintPrivate(t *testing.T, owner ed25519.PrivateKey, text string, note string) priv {
	t.Helper()
	k, salt := NewKey(), NewKey()
	ct, ch, err := SealContent(k, salt, []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	wk, err := WrapKey(k, pubOf(owner))
	if err != nil {
		t.Fatal(err)
	}
	e := &Event{Type: TypeMint, Mode: ModePrivate, Seq: 1, OwnerPub: pubOf(owner), ContentHash: ch, WrappedKey: wk}
	return priv{build(e, []byte(note), ct, owner, 0), k, salt, []byte(text)}
}

func lookupOf(m map[Hash][]byte) ContentLookup {
	return func(id Hash) ([]byte, bool) { b, ok := m[id]; return b, ok }
}

func TestEventRoundTrip(t *testing.T) {
	a := keyOf(1)
	e := mintPublic(t, a, "merhaba fikrimdir")
	if len(e.MarshalBody()) != BodySize || BodySize != 317 {
		t.Fatal("gövde 317 bayt olmalı")
	}
	raw := e.Marshal()
	e2, err := UnmarshalEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if e2.ID() != e.ID() || !bytes.Equal(e2.Marshal(), raw) {
		t.Fatal("round-trip bozuk")
	}
	if _, err := UnmarshalEvent(append(raw, 0)); err == nil {
		t.Fatal("fazla bayt reddedilmeli")
	}
	e2.Payload[0] ^= 1
	if e2.CheckStateless(0) == nil {
		t.Fatal("payload kurcalama yakalanmalı")
	}
}

func TestHashcashAndNetworkBinding(t *testing.T) {
	a := keyOf(2)
	e := mintPublic(t, a, "x")
	if !e.HasWork(0) || leadingZeroBits(e.WorkHash()) < 20 {
		t.Fatal("hashcash 20 bit olmalı")
	}
	if e.HasWork(8) && leadingZeroBits(e.WorkHash()) < 28 {
		t.Fatal("ek bit hesabı bozuk")
	}
	if !e.VerifySig(pubOf(a)) {
		t.Fatal("imza geçerli olmalı")
	}
	old := Network
	Network = [4]byte{'F', 'K', 'M', 'D'}
	ok := e.VerifySig(pubOf(a))
	Network = old
	if ok {
		t.Fatal("başka ağın imzası geçmemeli (replay koruması)")
	}
	if EventBits(100, 0) != 20 || EventBits(5000, 0) != 21 || EventBits(9000, 2) != 24 {
		t.Fatal("EventBits")
	}
}

func TestPrivateSealOpenAndWrap(t *testing.T) {
	k, salt := NewKey(), NewKey()
	ct, ch, err := SealContent(k, salt, []byte("gizli fikir"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ct) != 24+32+len("gizli fikir")+16 {
		t.Fatal("şifreli boyut")
	}
	if _, txt, err := OpenContent(k, ct, ch); err != nil || string(txt) != "gizli fikir" {
		t.Fatal("açılmalı", err)
	}
	if _, _, err := OpenContent(NewKey(), ct, ch); err == nil {
		t.Fatal("yanlış anahtar reddedilmeli")
	}
	if _, _, err := OpenContent(k, ct, SHA256([]byte("x"))); err == nil {
		t.Fatal("yanlış taahhüt (AAD) reddedilmeli")
	}
	a, b := keyOf(3), keyOf(4)
	wk, err := WrapKey(k, pubOf(a))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := UnwrapKey(wk, a); err != nil || got != k {
		t.Fatal("sahip K'yı açabilmeli", err)
	}
	if _, err := UnwrapKey(wk, b); err == nil {
		t.Fatal("başkası açamamalı")
	}
	img, _ := SealImage(k, []byte("webp-bytes"))
	if out, err := OpenImage(k, img); err != nil || string(out) != "webp-bytes" {
		t.Fatal("görsel", err)
	}
}

func TestStateFlowPrivateTransferRevealDoubleSpend(t *testing.T) {
	A, B, C := keyOf(10), keyOf(11), keyOf(12)
	st := NewState()
	store := map[Hash][]byte{}
	m := mintPrivate(t, A, "tek sayfalık fikir", "başlık: deneme")
	if _, err := st.Apply(m.ev, lookupOf(store)); err != nil {
		t.Fatal("MINT:", err)
	}
	id := m.ev.ID()
	store[id] = m.ev.Content()
	// A -> B devir (PRIVATE: B için sarılı anahtar)
	wkB, _ := WrapKey(m.k, pubOf(B))
	tr := func(to ed25519.PrivateKey, wk [WrappedKeySize]byte, prev Hash, seq uint32, signer ed25519.PrivateKey) *Event {
		e := &Event{Type: TypeTransfer, Mode: ModePrivate, IdeaID: id, PrevEventID: prev, Seq: seq, OwnerPub: pubOf(to),
			ContentHash: m.ev.ContentHash, WrappedKey: wk}
		return build(e, nil, nil, signer, 0)
	}
	t1 := tr(B, wkB, id, 2, A)
	wkC, _ := WrapKey(m.k, pubOf(C))
	t1dup := tr(C, wkC, id, 2, A) // aynı çıktıyı ikinci kez harcama
	if _, err := st.Apply(t1, nil); err != nil {
		t.Fatal("TRANSFER:", err)
	}
	if _, err := st.Apply(t1dup, nil); err == nil {
		t.Fatal("çift harcama reddedilmeli")
	}
	if idea, _ := st.Get(id); idea.Owner != pubOf(B) || idea.Seq != 2 {
		t.Fatal("sahip B olmalı")
	}
	// B, K'yı açıp içeriği okuyabilmeli
	kB, err := UnwrapKey(t1.WrappedKey, B)
	if err != nil {
		t.Fatal(err)
	}
	if _, txt, err := OpenContent(kB, store[id], m.ev.ContentHash); err != nil || string(txt) != "tek sayfalık fikir" {
		t.Fatal("B içeriği okuyabilmeli", err)
	}
	// eski sahip A artık imzalayamaz
	old := tr(C, wkC, t1.ID(), 3, A)
	if _, err := st.Apply(old, nil); err == nil {
		t.Fatal("eski sahibin imzası reddedilmeli")
	}
	// REVEAL: yanlış anahtar / yanlış imzalayan / doğru
	rev := func(k, salt [32]byte, text string, signer ed25519.PrivateKey) *Event {
		c := append(append(append([]byte(nil), k[:]...), salt[:]...), []byte(text)...)
		e := &Event{Type: TypeReveal, Mode: ModePrivate, IdeaID: id, PrevEventID: t1.ID(), Seq: 3, OwnerPub: pubOf(B), ContentHash: m.ev.ContentHash}
		return build(e, nil, c, signer, 0)
	}
	if _, err := st.Apply(rev(NewKey(), m.salt, string(m.text), B), lookupOf(store)); err == nil {
		t.Fatal("yanlış K reddedilmeli")
	}
	if _, err := st.Apply(rev(m.k, m.salt, "başka metin", B), lookupOf(store)); err == nil {
		t.Fatal("taahhütle uyuşmayan metin reddedilmeli")
	}
	if _, err := st.Apply(rev(m.k, m.salt, string(m.text), A), lookupOf(store)); err == nil {
		t.Fatal("sahip olmayan REVEAL yapamaz")
	}
	r := rev(m.k, m.salt, string(m.text), B)
	if _, err := st.Apply(r, lookupOf(store)); err != nil {
		t.Fatal("REVEAL:", err)
	}
	if idea, _ := st.Get(id); !idea.Revealed || idea.Seq != 3 {
		t.Fatal("revealed olmalı")
	}
	if _, err := st.Apply(rev(m.k, m.salt, string(m.text), B), lookupOf(store)); err == nil {
		t.Fatal("ikinci REVEAL reddedilmeli")
	}
}

func TestPublicRulesAndUndo(t *testing.T) {
	A := keyOf(20)
	st := NewState()
	e := mintPublic(t, A, "açık fikir")
	bad := *e
	bad.ContentHash = SHA256([]byte("başka"))
	badE := build(&bad, nil, []byte("açık fikir"), A, 0)
	if _, err := st.Apply(badE, nil); err == nil {
		t.Fatal("content_hash uyuşmazlığı reddedilmeli")
	}
	nonUTF := &Event{Type: TypeMint, Mode: ModePublic, Seq: 1, OwnerPub: pubOf(A), ContentHash: SHA256([]byte{0xff, 0xfe})}
	if _, err := st.Apply(build(nonUTF, nil, []byte{0xff, 0xfe}, A, 0), nil); err == nil {
		t.Fatal("geçersiz UTF-8 reddedilmeli")
	}
	u, err := st.Apply(e, nil)
	if err != nil {
		t.Fatal(err)
	}
	if st.Len() != 1 {
		t.Fatal("1 fikir olmalı")
	}
	u()
	if st.Len() != 0 {
		t.Fatal("undo geri almalı")
	}
	// UPDATE: içerik taşımadan mod değişemez
	if _, err := st.Apply(e, nil); err != nil {
		t.Fatal(err)
	}
	id := e.ID()
	up := &Event{Type: TypeUpdate, Mode: ModePrivate, IdeaID: id, PrevEventID: id, Seq: 2, OwnerPub: pubOf(A), ContentHash: e.ContentHash}
	if _, err := st.Apply(build(up, nil, nil, A, 0), nil); err == nil {
		t.Fatal("içeriksiz UPDATE'te mod değişemez")
	}
}

func TestMerkle(t *testing.T) {
	for n := 0; n <= 40; n++ {
		leaves := make([]Hash, n)
		for i := range leaves {
			leaves[i] = SHA256([]byte{byte(i), byte(n)})
		}
		root := MerkleRoot(leaves)
		for i := 0; i < n; i++ {
			p := MerkleProof(leaves, i)
			if !VerifyMerkle(leaves[i], i, n, p, root) {
				t.Fatalf("n=%d i=%d kanıt geçersiz", n, i)
			}
			if VerifyMerkle(SHA256([]byte("x")), i, n, p, root) {
				t.Fatal("yanlış yaprak geçmemeli")
			}
		}
	}
	a, b, c := SHA256([]byte("a")), SHA256([]byte("b")), SHA256([]byte("c"))
	if MerkleRoot([]Hash{a, b, c}) == MerkleRoot([]Hash{a, b, c, c}) {
		t.Fatal("yaprak çoğaltma belirsizliği olmamalı")
	}
	if MerkleRoot(nil) != H(TagEmpty) {
		t.Fatal("boş kök")
	}
}

func TestCompactAndDifficulty(t *testing.T) {
	p := TestParams()
	for _, bits := range []uint32{0x207fffff, 0x1d00ffff, 0x1f0fffff, 0x03123456} {
		tg, err := CompactToBig(bits)
		if err != nil {
			t.Fatal(err)
		}
		if BigToCompact(tg) != bits {
			t.Fatalf("compact tur atma %08x", bits)
		}
	}
	if _, err := CompactToBig(0x04800000 | 1); err == nil {
		t.Fatal("negatif reddedilmeli")
	}
	// çok hızlı bloklar: hedef küçülür (zorluk artar); çok yavaş: hedef max'ı aşamaz
	start := uint32(0x1f0fffff)
	exp := int64((RetargetInterval - 1) * BlockTargetSeconds)
	fast := p.RetargetBits(144, start, 0, uint64(exp/2))
	t0, _ := CompactToBig(start)
	t1, _ := CompactToBig(fast)
	if new(big.Int).Mul(t1, big.NewInt(2)).Cmp(new(big.Int).Add(t0, big.NewInt(1000000000000))) > 0 || t1.Cmp(t0) >= 0 {
		t.Fatal("hızlı bloklarda hedef yarıya inmeli")
	}
	slow := p.RetargetBits(144, p.GenesisBits, 0, uint64(exp*10))
	if slow != p.GenesisBits {
		t.Fatal("hedef genesis maksimumunu aşamaz")
	}
	if p.RetargetBits(143, start, 0, 1) != start {
		t.Fatal("pencere dışında bits aynı")
	}
	// durma kuralı: 3×12×600 sn → ×8 (max ile sınırlı)
	lower := uint32(0x1f0fffff)
	st := p.StallBits(lower, 1000, 1000+3*StallInterval)
	ts, _ := CompactToBig(st)
	tl, _ := CompactToBig(lower)
	if ts.Cmp(new(big.Int).Mul(tl, big.NewInt(7))) < 0 {
		t.Fatal("durma kuralı hedefi ~8 kat kolaylaştırmalı")
	}
	if p.StallBits(lower, 1000, 1000+StallInterval-1) != lower {
		t.Fatal("aralık dolmadan değişmemeli")
	}
	if ExtraBitsForFill(0) != 0 || ExtraBitsForFill(0.3) != 2 || ExtraBitsForFill(0.9) != 4 {
		t.Fatal("ek bit")
	}
}

// ---- zincir ----

func newTestChain() (*Chain, uint64) {
	p := TestParams()
	c := New(p)
	now := time.Unix(int64(p.GenesisTime)+10_000_000, 0)
	c.Now = func() time.Time { return now }
	return c, p.GenesisTime
}

func mineBlock(t *testing.T, c *Chain, parentTime uint64, events []*Event, dt uint64) *Block {
	t.Helper()
	cand, err := c.NewCandidate(events, time.Unix(int64(parentTime+dt), 0))
	if err != nil {
		t.Fatal(err)
	}
	if !MineHeader(&cand.Header, nil) {
		t.Fatal("mine")
	}
	return cand
}

func TestChainMineReorgAndInvalidBody(t *testing.T) {
	c, g := newTestChain()
	A := keyOf(30)
	m := mintPublic(t, A, "zincirdeki fikir")
	id := m.ID()

	a1 := mineBlock(t, c, g, []*Event{m}, 600)
	if err := c.AddBlock(a1); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Idea(id); !ok {
		t.Fatal("fikir zincirde olmalı")
	}
	if len(a1.Events) != 1 {
		t.Fatal("olay bloğa girmeli")
	}
	// A dalı için hazır bloklar (a2,a3) AYRI zincirde üretilir
	ca, _ := newTestChain()
	_ = ca.AddBlock(a1)
	a2 := mineBlock(t, ca, a1.Header.Time, nil, 600)
	_ = ca.AddBlock(a2)
	a3 := mineBlock(t, ca, a2.Header.Time, nil, 600)

	// B dalı: genesis üstünde fikirsiz 2 blok (daha çok iş)
	cb, _ := newTestChain()
	b1 := mineBlock(t, cb, g, nil, 700)
	_ = cb.AddBlock(b1)
	b2 := mineBlock(t, cb, b1.Header.Time, nil, 600)

	if err := c.AddBlock(b1); err != nil { // eşit iş: geçiş yok
		t.Fatal(err)
	}
	if tip, h := c.Tip(); tip != a1.Header.ID() || h != 1 {
		t.Fatal("eşit işte uç değişmemeli")
	}
	if err := c.AddBlock(b2); err != nil {
		t.Fatal(err)
	}
	if tip, h := c.Tip(); tip != b2.Header.ID() || h != 2 {
		t.Fatal("daha ağır dal uç olmalı")
	}
	if _, ok := c.Idea(id); ok {
		t.Fatal("reorg olayı geri almalı")
	}
	if err := c.AddBlock(a2); err != nil {
		t.Fatal(err)
	}
	if err := c.AddBlock(a3); err != nil {
		t.Fatal(err)
	}
	if tip, h := c.Tip(); tip != a3.Header.ID() || h != 3 {
		t.Fatal("A dalı tekrar uç olmalı")
	}
	if _, ok := c.Idea(id); !ok {
		t.Fatal("fikir geri gelmeli")
	}

	// geçersiz gövde: aynı çıktıyı iki kez harcayan iki olay
	B := keyOf(31)
	mk := func(to ed25519.PrivateKey) *Event {
		e := &Event{Type: TypeTransfer, Mode: ModePublic, IdeaID: id, PrevEventID: id, Seq: 2, OwnerPub: pubOf(to), ContentHash: m.ContentHash}
		return build(e, nil, nil, A, 0)
	}
	e1, e2 := mk(B), mk(keyOf(32))
	cand, _ := c.NewCandidate([]*Event{e1}, time.Unix(int64(a3.Header.Time+600), 0))
	cand.Events = []*Event{e1, e2}
	cand.Header.MerkleRoot = MerkleRoot(cand.Leaves())
	MineHeader(&cand.Header, nil)
	if err := c.AddBlock(cand); err == nil {
		t.Fatal("çift harcamalı blok reddedilmeli")
	}
	if tip, _ := c.Tip(); tip != a3.Header.ID() {
		t.Fatal("başarısız geçişte uç korunmalı")
	}
	if idea, _ := c.Idea(id); idea.Owner != pubOf(A) || idea.Seq != 1 {
		t.Fatal("durum bozulmamalı")
	}
	// geçerli devir bloğa girer
	good := mineBlock(t, c, a3.Header.Time, []*Event{e1, e2}, 600)
	if len(good.Events) != 1 {
		t.Fatal("aday yalnızca ilk geçerli olayı seçmeli")
	}
	if err := c.AddBlock(good); err != nil {
		t.Fatal(err)
	}
	if idea, _ := c.Idea(id); idea.Owner != pubOf(B) {
		t.Fatal("sahip B olmalı")
	}
}

func TestBlockRulesCheapChecks(t *testing.T) {
	c, g := newTestChain()
	b1 := mineBlock(t, c, g, nil, 600)
	bad := *b1
	bad.Header.Time = g // MTP ihlali
	if c.AddBlock(&bad) == nil {
		t.Fatal("zaman ≤ MTP reddedilmeli")
	}
	bad = *b1
	bad.Header.Bits = 0x1f0fffff
	if c.AddBlock(&bad) == nil {
		t.Fatal("yanlış bits reddedilmeli")
	}
	bad = *b1
	bad.Header.MerkleRoot = SHA256([]byte("x"))
	if c.AddBlock(&bad) == nil {
		t.Fatal("yanlış merkle reddedilmeli")
	}
	bad = *b1
	bad.Header.Time = uint64(c.Now().Unix()) + MaxFutureSeconds + 100
	if c.AddBlock(&bad) == nil {
		t.Fatal("gelecek zaman reddedilmeli")
	}
	orph := *b1
	orph.Header.PrevID = SHA256([]byte("yok"))
	if c.AddBlock(&orph) != ErrOrphan {
		t.Fatal("öksüz blok")
	}
	raw := b1.Marshal()
	bb, err := UnmarshalBlock(raw)
	if err != nil || bb.Header.ID() != b1.Header.ID() {
		t.Fatal("blok round-trip", err)
	}
	if err := c.AddBlock(b1); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkArgon2idPoW(b *testing.B) {
	h := &Header{Version: 1, Height: 1, Time: 1, Bits: 0x207fffff}
	for i := 0; i < b.N; i++ {
		h.Nonce = uint64(i)
		h.PowHash()
	}
}

func BenchmarkEventHashcash20(b *testing.B) {
	A := keyOf(40)
	for i := 0; i < b.N; i++ {
		e := &Event{Type: TypeMint, Mode: ModePublic, Seq: 1, OwnerPub: pubOf(A), T: uint64(i)}
		e.Payload = []byte("x")
		e.NoteLen, e.ContentLen = 0, 1
		e.PayloadSHA256 = SHA256(e.Payload)
		e.ContentHash = e.PayloadSHA256
		e.Mine(0)
	}
}

// Test vektörleri: konsensüs koduna dokunulunca değişirse bilinçli olarak yenilenmelidir.
func TestVectors(t *testing.T) {
	A := keyOf(7)
	e := mintPublic(t, A, "merhaba fikrimdir")
	p := TestParams()
	g := p.Genesis()
	got := map[string]string{
		"event_id":       e.ID().String(),
		"event_nonce":    hex.EncodeToString(nonceBytes(e.Nonce)),
		"event_leaf":     e.Leaf().String(),
		"event_sig":      hex.EncodeToString(e.Sig[:]),
		"event_raw_len":  big.NewInt(int64(len(e.Marshal()))).String(),
		"genesis_id":     g.Header.ID().String(),
		"genesis_merkle": g.Header.MerkleRoot.String(),
		"merkle_3":       MerkleRoot([]Hash{SHA256([]byte("a")), SHA256([]byte("b")), SHA256([]byte("c"))}).String(),
		"empty_merkle":   MerkleRoot(nil).String(),
		"owner_pub":      hex.EncodeToString(func() []byte { o := pubOf(A); return o[:] }()),
	}
	path := "testdata/vectors.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		b, _ := json.MarshalIndent(got, "", "  ")
		if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("yeni test vektörleri yazıldı (%s); gözden geçirip commit edin", path)
	}
	var want map[string]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for k, v := range got {
		if want[k] != v {
			t.Errorf("vektör %s: beklenen %s, çıkan %s", k, want[k], v)
		}
	}
}
