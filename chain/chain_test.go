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

// ---- yardımcılar ----

func recPublic(text, note string) Record {
	c := []byte(text)
	return Record{Kind: RecNew, Mode: ModePublic, ContentHash: SHA256(c), NoteLen: uint16(len(note)), ContentLen: uint32(len(c)),
		Payload: append([]byte(note), c...)}
}

type priv struct {
	rec  Record
	k    [32]byte
	salt [32]byte
	text string
}

func recPrivate(t *testing.T, owner [32]byte, text string) priv {
	t.Helper()
	k, salt := NewKey(), NewKey()
	content, h, err := SealContent(k, salt, []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	wk, err := WrapKey(k, owner)
	if err != nil {
		t.Fatal(err)
	}
	return priv{Record{Kind: RecNew, Mode: ModePrivate, ContentHash: h, Wrapped: wk, ContentLen: uint32(len(content)), Payload: content}, k, salt, text}
}

// freeMint, girdisiz (hashcash'li) tek fikir işlemi kurar.
func freeMint(owner ed25519.PrivateKey, rec Record) *Tx {
	t := &Tx{Kind: KindNormal, Outputs: []Output{{Owner: pubOf(owner), Rec: rec}}}
	t.Mine()
	t.SignInput(0, owner, TestnetMagic)
	return t
}

// spend, verilen çıktıları harcar; outs'a son olarak (kalan - ücret) kadar değiştirilebilir para çıktısı ekler.
// Ücret = MinFee(boyut) olduğundan hashcash gerekmez.
func spend(t *testing.T, ins []Owned, keys []ed25519.PrivateKey, outs []Output, change [32]byte) *Tx {
	t.Helper()
	tx := &Tx{Kind: KindNormal, Outputs: outs}
	var in, out uint64
	for _, o := range ins {
		tx.Inputs = append(tx.Inputs, Input{o.Out})
		in += o.Value
	}
	for _, o := range outs {
		out += o.Value
	}
	tx.Outputs = append(tx.Outputs, Output{Value: 1, Owner: change})
	tx.Sigs = make([][64]byte, len(ins))
	fee := MinFee(tx.Size())
	if in < out+fee+1 {
		t.Fatalf("yetersiz bakiye: %d < %d", in, out+fee+1)
	}
	tx.Outputs[len(tx.Outputs)-1].Value = in - out - fee
	tx.Invalidate()
	for i := range ins {
		tx.SignInput(i, keys[i], TestnetMagic)
	}
	return tx
}

// fundedState, A'ya 5 coinbase çıktısı olan, olgunlaşmış bir durum kurar.
func fundedState(t *testing.T, a ed25519.PrivateKey) (*State, []Owned) {
	t.Helper()
	st := NewState()
	for h := uint32(1); h <= 3; h++ {
		st.Height = h
		cb := testCoinbase(h, pubOf(a), nil)
		if _, err := st.ApplyCoinbase(cb, Subsidy(h)); err != nil {
			t.Fatal(err)
		}
	}
	st.Height = 3 + CoinbaseMaturity
	var tel []Owned
	for _, o := range st.OwnedBy(pubOf(a)) {
		if o.Asset == AssetTelif {
			tel = append(tel, o)
		}
	}
	return st, tel
}

// testCoinbase, testlerde kullanılan iki varlıklı (telif + patent) ödül işlemidir; telif değeri yalnız ödüldür (ücretsiz).
func testCoinbase(h uint32, owner [32]byte, msg []byte) *Tx {
	return &Tx{Kind: KindCoinbase, Height: h, Msg: msg, Outputs: []Output{
		{Value: Subsidy(h), Asset: AssetTelif, Owner: owner}, {Value: PatentSubsidy(h), Asset: AssetPatent, Owner: owner}}}
}

func TestTxRoundTripAndWork(t *testing.T) {
	A := keyOf(7)
	tx := freeMint(A, recPublic("merhaba fikrimdir", "not"))
	if !tx.HasWork() {
		t.Fatal("hashcash sağlanmalı")
	}
	raw := tx.Marshal()
	back, err := UnmarshalTx(raw)
	if err != nil || back.ID() != tx.ID() || back.Leaf() != tx.Leaf() || back.Size() != len(raw) {
		t.Fatal("round-trip", err)
	}
	if _, err := UnmarshalTx(append(raw, 0)); err == nil {
		t.Fatal("fazla bayt reddedilmeli")
	}
	if _, err := UnmarshalTx(raw[:len(raw)-1]); err == nil {
		t.Fatal("eksik bayt reddedilmeli")
	}
	st := NewState()
	st.Height = 1
	if _, _, err := st.ApplyTx(tx); err != nil {
		t.Fatal(err)
	}
	// ağ kimliği imzaya bağlı: testnet imzası başka ağda geçmez
	if tx.VerifyInput(0, pubOf(A), [5]byte{'f', 'i', 'k', 'i', 'r'}) {
		t.Fatal("başka ağda imza geçmemeli")
	}
	// içeriği bozulmuş işlem: ID değişir, imza geçmez
	bad, _ := UnmarshalTx(raw)
	bad.Outputs[0].Rec.Payload[len(bad.Outputs[0].Rec.Payload)-1] ^= 1
	bad.Invalidate()
	if bad.VerifyInput(0, pubOf(A), TestnetMagic) {
		t.Fatal("bozuk gövde imzası geçmemeli")
	}
	// hashcash'siz girdisiz işlem reddedilir
	nw := &Tx{Kind: KindNormal, Outputs: []Output{{Owner: pubOf(A), Rec: recPublic("x", "")}}}
	nw.Nonce = 1 // çok düşük olasılıkla geçerli
	nw.SignInput(0, A, TestnetMagic)
	if !nw.HasWork() {
		if _, _, err := NewState().ApplyTx(nw); err == nil {
			t.Fatal("hashcash'siz serbest mint kabul edildi")
		}
	}
}

func TestPrivateSealOpenAndWrap(t *testing.T) {
	A, B := keyOf(1), keyOf(2)
	p := recPrivate(t, pubOf(A), "gizli fikir metni")
	salt, text, err := OpenContent(p.k, p.rec.Content(), p.rec.ContentHash)
	if err != nil || string(text) != "gizli fikir metni" || salt != p.salt {
		t.Fatal("açma", err)
	}
	if _, _, err := OpenContent(NewKey(), p.rec.Content(), p.rec.ContentHash); err == nil {
		t.Fatal("yanlış anahtar açmamalı")
	}
	k, err := UnwrapKey(p.rec.Wrapped, A)
	if err != nil || k != p.k {
		t.Fatal("sahip anahtarı açabilmeli", err)
	}
	if _, err := UnwrapKey(p.rec.Wrapped, B); err == nil {
		t.Fatal("başkası açmamalı")
	}
	img := bytes.Repeat([]byte{0x42}, 1000)
	blob, _ := SealImage(p.k, img)
	if got, err := OpenImage(p.k, blob); err != nil || !bytes.Equal(got, img) {
		t.Fatal("görsel şifreleme", err)
	}
}

func TestUTXOFlowMintUpdateTransferReveal(t *testing.T) {
	A, B := keyOf(10), keyOf(11)
	st, coins := fundedState(t, A)
	before := st.UTXOCount()

	// 1) PRIVATE fikir mint (A'nın coinbase çıktısıyla, ücretli)
	p := recPrivate(t, pubOf(A), "ilk gizli fikir")
	tx1 := spend(t, coins[:1], []ed25519.PrivateKey{A}, []Output{{Owner: pubOf(A), Rec: p.rec}}, pubOf(A))
	fee1, undo1, err := st.ApplyTx(tx1)
	if err != nil || fee1 != MinFee(tx1.Size()) {
		t.Fatal("mint", err)
	}
	iid := DeriveFikirID(tx1.ID(), 0)
	fikir, ok := st.Fikir(iid)
	if !ok || fikir.Fikir.Mode != ModePrivate || fikir.Owner != pubOf(A) || fikir.Value != 0 {
		t.Fatal("fikir kaydı yanlış")
	}
	// geri alma: durum başa döner
	undo1()
	if st.UTXOCount() != before || st.FikirCount() != 0 {
		t.Fatal("geri alma durumu bozdu")
	}
	if _, _, err := st.ApplyTx(tx1); err != nil {
		t.Fatal(err)
	}
	// aynı çıktıyı tekrar harcamak (çifte harcama) reddedilir
	if _, _, err := st.ApplyTx(tx1); err == nil {
		t.Fatal("çifte harcama kabul edildi")
	}

	// 2) fikri B'ye devret (KEEP + B için sarılmış anahtar), ücreti A'nın diğer çıktısından
	fikir, _ = st.Fikir(iid)
	wk, _ := WrapKey(p.k, pubOf(B))
	coin2 := st.OwnedBy(pubOf(A))
	var feeCoin Owned
	for _, o := range coin2 {
		if !o.HasFikir && o.Asset == AssetTelif {
			feeCoin = o
			break
		}
	}
	tr := spend(t, []Owned{fikir, feeCoin}, []ed25519.PrivateKey{A, A},
		[]Output{{Owner: pubOf(B), Rec: Record{Kind: RecKeep, FikirID: iid, Wrapped: wk}}}, pubOf(A))
	if _, _, err := st.ApplyTx(tr); err != nil {
		t.Fatal("devir", err)
	}
	fikir, _ = st.Fikir(iid)
	if fikir.Owner != pubOf(B) {
		t.Fatal("sahip B olmalı")
	}
	k, err := UnwrapKey(fikir.Fikir.Wrapped, B)
	if err != nil || k != p.k {
		t.Fatal("B anahtarı açabilmeli", err)
	}

	// 3) B güncelleme yapar (public yeni içerik), ücret için A'nın parası kullanılamaz: B'nin parası yok
	//    → ücretsiz yol: hashcash gerekir; burada A parayı B'ye gönderir
	pay := spend(t, telifOnly(st.OwnedBy(pubOf(A)))[:1], []ed25519.PrivateKey{A}, []Output{{Value: 5 * CoinUnit, Owner: pubOf(B)}}, pubOf(A))
	if _, _, err := st.ApplyTx(pay); err != nil {
		t.Fatal("ödeme", err)
	}
	var bCoin Owned
	for _, o := range st.OwnedBy(pubOf(B)) {
		if !o.HasFikir && o.Asset == AssetTelif {
			bCoin = o
		}
	}
	fikir, _ = st.Fikir(iid)
	up := spend(t, []Owned{fikir, bCoin}, []ed25519.PrivateKey{B, B},
		[]Output{{Owner: pubOf(B), Rec: func() Record {
			r := recPublic("açık yeni sürüm", "v2")
			r.Kind = RecUpdate
			r.FikirID = iid
			return r
		}()}}, pubOf(B))
	if _, _, err := st.ApplyTx(up); err != nil {
		t.Fatal("update", err)
	}
	fikir, _ = st.Fikir(iid)
	if fikir.Fikir.Mode != ModePublic || fikir.Fikir.ContentTx != up.ID() || fikir.Fikir.ContentHash != SHA256([]byte("açık yeni sürüm")) {
		t.Fatal("update durumu")
	}
}

func TestFreeMintCannotBeReplayed(t *testing.T) {
	A, B := keyOf(60), keyOf(61)
	st := NewState()
	st.Height = 1
	m := freeMint(A, recPublic("tekrar oynatma testi", ""))
	if _, _, err := st.ApplyTx(m); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.ApplyTx(m); err == nil {
		t.Fatal("onaylanmış serbest mint tekrar oynatıldı")
	}
	// devirden sonra da tekrar oynatılamaz (sahiplik geri alınamaz)
	iid := DeriveFikirID(m.ID(), 0)
	fikir, _ := st.Fikir(iid)
	tr := &Tx{Kind: KindNormal, Inputs: []Input{{fikir.Out}}, Outputs: []Output{{Owner: pubOf(B), Rec: Record{Kind: RecKeep, FikirID: iid}}}}
	tr.Sigs = make([][64]byte, 1)
	tr.Mine()
	tr.SignInput(0, A, TestnetMagic)
	if _, _, err := st.ApplyTx(tr); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.ApplyTx(m); err == nil {
		t.Fatal("devirden sonra serbest mint tekrar oynatılıp sahiplik geri alındı")
	}
	if got, _ := st.Fikir(iid); got.Owner != pubOf(B) {
		t.Fatal("sahip B kalmalı")
	}
}

func TestRevealAndConservationRules(t *testing.T) {
	A, B := keyOf(20), keyOf(21)
	st, coins := fundedState(t, A)
	p := recPrivate(t, pubOf(A), "açıklanacak fikir")
	mint := spend(t, coins[:1], []ed25519.PrivateKey{A}, []Output{{Owner: pubOf(A), Rec: p.rec}}, pubOf(A))
	if _, _, err := st.ApplyTx(mint); err != nil {
		t.Fatal(err)
	}
	iid := DeriveFikirID(mint.ID(), 0)
	fikir, _ := st.Fikir(iid)
	coin := func() Owned {
		for _, o := range st.OwnedBy(pubOf(A)) {
			if !o.HasFikir && o.Asset == AssetTelif {
				return o
			}
		}
		t.Fatal("para yok")
		return Owned{}
	}

	// fikri yok eden işlem reddedilir
	burn := spend(t, []Owned{fikir, coin()}, []ed25519.PrivateKey{A, A}, nil, pubOf(A))
	if _, _, err := st.ApplyTx(burn); err == nil {
		t.Fatal("fikir yok edilebildi")
	}
	// yanlış sahip imzası reddedilir
	wrong := spend(t, []Owned{fikir, coin()}, []ed25519.PrivateKey{B, A},
		[]Output{{Owner: pubOf(B), Rec: Record{Kind: RecKeep, FikirID: iid}}}, pubOf(A))
	if _, _, err := st.ApplyTx(wrong); err == nil {
		t.Fatal("yanlış imza kabul edildi")
	}
	// PRIVATE devirde wrapped_key zorunlu
	nowrap := spend(t, []Owned{fikir, coin()}, []ed25519.PrivateKey{A, A},
		[]Output{{Owner: pubOf(B), Rec: Record{Kind: RecKeep, FikirID: iid}}}, pubOf(A))
	if _, _, err := st.ApplyTx(nowrap); err == nil {
		t.Fatal("anahtarsız PRIVATE devri kabul edildi")
	}
	// yanlış anahtarla REVEAL reddedilir
	bad := append(append(make([]byte, 32), p.salt[:]...), []byte(p.text)...)
	rv := func(content []byte) *Tx {
		return spend(t, []Owned{fikir, coin()}, []ed25519.PrivateKey{A, A},
			[]Output{{Owner: pubOf(A), Rec: Record{Kind: RecReveal, FikirID: iid, ContentLen: uint32(len(content)), Payload: content}}}, pubOf(A))
	}
	if _, _, err := st.ApplyTx(rv(bad)); err == nil {
		t.Fatal("yanlış anahtarlı REVEAL kabul edildi")
	}
	good := append(append(append([]byte(nil), p.k[:]...), p.salt[:]...), []byte(p.text)...)
	if _, _, err := st.ApplyTx(rv(good)); err != nil {
		t.Fatal("REVEAL", err)
	}
	fikir, _ = st.Fikir(iid)
	if !fikir.Fikir.Revealed {
		t.Fatal("açıklandı işaretlenmeli")
	}
	if fikir.Fikir.RevealTx == (Hash{}) || fikir.Fikir.RevealHeight != st.Height {
		t.Fatal("REVEAL kaydının konumu (herkesin okuyabilmesi için) saklanmalı")
	}
	// ikinci REVEAL reddedilir
	if _, _, err := st.ApplyTx(rv(good)); err == nil {
		t.Fatal("ikinci REVEAL kabul edildi")
	}
	// ücretsiz + hashcash'siz işlem reddedilir (çıktılar = girdiler)
	fikir, _ = st.Fikir(iid)
	free := &Tx{Kind: KindNormal, Inputs: []Input{{fikir.Out}}, Outputs: []Output{{Owner: pubOf(A), Rec: Record{Kind: RecKeep, FikirID: iid}}}}
	free.Sigs = make([][64]byte, 1)
	free.SignInput(0, A, TestnetMagic)
	if !free.HasWork() {
		if _, _, err := st.ApplyTx(free); err == nil {
			t.Fatal("ücretsiz hashcash'siz işlem kabul edildi")
		}
	}
	// olgunlaşmamış coinbase harcanamaz
	st2 := NewState()
	st2.Height = 5
	cb := testCoinbase(5, pubOf(A), nil)
	if _, err := st2.ApplyCoinbase(cb, Subsidy(5)); err != nil {
		t.Fatal(err)
	}
	early := spend(t, telifOnly(st2.OwnedBy(pubOf(A))), []ed25519.PrivateKey{A}, []Output{{Value: 1, Owner: pubOf(B)}}, pubOf(A))
	if _, _, err := st2.ApplyTx(early); err == nil {
		t.Fatal("olgunlaşmamış coinbase harcandı")
	}
}

func TestSubsidySchedule(t *testing.T) {
	if Subsidy(0) != InitialSubsidy || Subsidy(HalvingInterval-1) != InitialSubsidy || Subsidy(HalvingInterval) != InitialSubsidy/2 {
		t.Fatal("yarılanma yanlış")
	}
	// kuyruk emisyonu: ödül TailSubsidy'nin altına inmez ve sonsuza kadar sürer
	if Subsidy(8*HalvingInterval) <= TailSubsidy || Subsidy(9*HalvingInterval) != TailSubsidy {
		t.Fatalf("kuyruk ödülü 9. yarılanmada başlamalı: %d %d", Subsidy(8*HalvingInterval), Subsidy(9*HalvingInterval))
	}
	if Subsidy(63*HalvingInterval) != TailSubsidy || Subsidy(1<<31) != TailSubsidy {
		t.Fatal("kuyruk ödülü sonsuza kadar TailSubsidy olmalı")
	}
	prev := Subsidy(0)
	for h := uint32(1); h < 64; h++ {
		if s := Subsidy(h * HalvingInterval); s > prev || s < TailSubsidy {
			t.Fatalf("ödül tek yönlü azalmalı ve tabana dayanmalı: h=%d %d", h, s)
		} else {
			prev = s
		}
	}
	// arz doğrusal büyür; 64 bit gösterim sınırına binlerce yılda ulaşır (blok başına 600 sn)
	var total uint64
	for h := uint32(0); h < 9; h++ {
		total += uint64(HalvingInterval) * Subsidy(h*HalvingInterval)
	}
	years := (uint64(MaxMoney) - FounderPremine - total) / (TailSubsidy * 52_560)
	if years < 5000 {
		t.Fatalf("gösterim sınırına yalnızca %d yılda ulaşılıyor", years)
	}
}

func TestUnknownAssetRejected(t *testing.T) {
	A := keyOf(42)
	tx := &Tx{Kind: KindNormal, Outputs: []Output{{Asset: 1, Owner: pubOf(A), Rec: Record{Kind: RecNone}}}}
	if err := tx.CheckStateless(); err == nil {
		t.Fatal("bilinmeyen varlık reddedilmeli")
	}
}

func TestUnknownSignatureSchemeRejected(t *testing.T) {
	A := keyOf(41)
	tx := &Tx{Kind: KindNormal, Outputs: []Output{{Scheme: 1, Owner: pubOf(A), Rec: Record{Kind: RecNone}}}}
	if err := tx.CheckStateless(); err == nil {
		t.Fatal("bilinmeyen imza şeması reddedilmeli")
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
	st := p.StallBits(lower, StallInterval, 1000, 1000+3*StallInterval)
	ts, _ := CompactToBig(st)
	tl, _ := CompactToBig(lower)
	if ts.Cmp(new(big.Int).Mul(tl, big.NewInt(7))) < 0 {
		t.Fatal("durma kuralı hedefi ~8 kat kolaylaştırmalı")
	}
	if p.StallBits(lower, StallInterval, 1000, 1000+StallInterval-1) != lower {
		t.Fatal("aralık dolmadan değişmemeli")
	}
}

// v2 durma kuralı: aralık MaxFutureSeconds'tan büyük olmalı, kolaylaşma sonraki bloğa taşınmamalı.
func TestStallV2NoRatchet(t *testing.T) {
	if StallIntervalV2 <= MaxFutureSeconds {
		t.Fatal("v2 durma aralığı MaxFutureSeconds'tan büyük olmalı (zaman damgasıyla kolaylaştırma)")
	}
	p := TestParams()
	p.GenesisBits = 0x1f0fffff // kolaylaşmaya yer olsun
	c := New(p)
	lower := uint32(0x1e0fffff)
	parent := &cnode{h: Header{Time: 1000, Bits: lower}, base: lower, height: 10}
	// madencinin ulaşabileceği en ileri zaman damgası (şimdi+MaxFuture) kolaylaştırma sağlamaz
	if bits, base := c.requiredBits(parent, 11, 1000+MaxFutureSeconds+600); bits != lower || base != lower {
		t.Fatalf("v2: ileri damga hedefi kolaylaştırmamalı: %08x/%08x", bits, base)
	}
	// gerçek durma: hedef bu bloğa kolaylaşır, taban korunur
	eased, base := c.requiredBits(parent, 11, 1000+StallIntervalV2)
	if eased == lower || base != lower {
		t.Fatalf("v2: gerçek durmada kolaylaşma ve sabit taban beklenir: %08x/%08x", eased, base)
	}
	// kolaylaşmış bloğun çocuğu tabana döner (kademeli düşürme yok)
	child := &cnode{h: Header{Time: 1000 + StallIntervalV2, Bits: eased}, base: base, height: 11}
	if bits, _ := c.requiredBits(child, 12, child.h.Time+600); bits != lower {
		t.Fatalf("v2: sonraki blok taban hedefe dönmeli: %08x", bits)
	}
}

// v1 (yükseklik kapısı öncesi): kolaylaşma kalıcıdır; mevcut zincirin geçerliliği korunur.
func TestStallV1PersistsBeforeFixHeight(t *testing.T) {
	p := TestParams()
	p.GenesisBits = 0x1f0fffff
	p.StallFixHeight = 100
	c := New(p)
	lower := uint32(0x1e0fffff)
	parent := &cnode{h: Header{Time: 1000, Bits: lower}, base: lower, height: 10}
	eased, base := c.requiredBits(parent, 11, 1000+StallInterval)
	if eased == lower || base != eased {
		t.Fatalf("v1: kolaylaşma kalıcı olmalı: %08x/%08x", eased, base)
	}
	child := &cnode{h: Header{Time: 1000 + StallInterval, Bits: eased}, base: base, height: 11}
	if bits, _ := c.requiredBits(child, 12, child.h.Time+600); bits != eased {
		t.Fatalf("v1: çocuk kolaylaşmış hedefi sürdürmeli: %08x", bits)
	}
	// kapı yüksekliğinde v2 başlar ve taban kolaylaşmış değerden devralınır
	if bits, base := c.requiredBits(child, 100, child.h.Time+600); bits != eased || base != eased {
		t.Fatalf("kapı yüksekliği: %08x/%08x", bits, base)
	}
}

// ---- zincir ----

var testMinerKey = keyOf(0x4d)
var testMiner = pubOf(testMinerKey)

func newTestChain() (*Chain, uint64) {
	p := TestParams()
	c := New(p)
	now := time.Unix(int64(p.GenesisTime)+100_000_000, 0)
	c.Now = func() time.Time { return now }
	return c, p.GenesisTime
}

func mineBlock(t *testing.T, c *Chain, parentTime uint64, txs []*Tx, dt uint64) *Block {
	t.Helper()
	cand, err := c.NewCandidate(txs, time.Unix(int64(parentTime+dt), 0), testMiner, []byte("test bloğu"))
	if err != nil {
		t.Fatal(err)
	}
	if !MineHeader(&cand.Header, nil) {
		t.Fatal("mine")
	}
	return cand
}

// mineN, uca n boş blok ekler ve son bloğu verir.
func mineN(t *testing.T, c *Chain, n int, parentTime uint64) *Block {
	t.Helper()
	var b *Block
	for i := 0; i < n; i++ {
		b = mineBlock(t, c, parentTime, nil, 600)
		if err := c.AddBlock(b); err != nil {
			t.Fatal(err)
		}
		parentTime = b.Header.Time
	}
	return b
}

func TestCoinbaseRulesAndFees(t *testing.T) {
	c, gt := newTestChain()
	b1 := mineBlock(t, c, gt, nil, 600)
	if err := c.AddBlock(b1); err != nil {
		t.Fatal(err)
	}
	if got := c.Balance(testMiner, AssetTelif); got != Subsidy(1) {
		t.Fatalf("ödül: %d", got)
	}
	// kural ihlalleri
	bad := mineBlock(t, c, b1.Header.Time, nil, 600)
	bad.Txs[0].Outputs[0].Value++
	bad.Txs[0].Invalidate()
	bad.Header.MerkleRoot = MerkleRoot(bad.Leaves())
	MineHeader(&bad.Header, nil)
	if err := c.AddBlock(bad); err == nil {
		t.Fatal("fazla ödüllü blok kabul edildi")
	}
	nocb := mineBlock(t, c, b1.Header.Time, nil, 600)
	nocb.Txs = nil
	nocb.Header.MerkleRoot = MerkleRoot(nocb.Leaves())
	MineHeader(&nocb.Header, nil)
	if err := c.AddBlock(nocb); err == nil {
		t.Fatal("COINBASE'siz blok kabul edildi")
	}
	two := mineBlock(t, c, b1.Header.Time, nil, 600)
	two.Txs = append(two.Txs, two.Txs[0])
	two.Header.MerkleRoot = MerkleRoot(two.Leaves())
	MineHeader(&two.Header, nil)
	if err := c.AddBlock(two); err == nil {
		t.Fatal("çift COINBASE'li blok kabul edildi")
	}
	if _, err := c.CheckTx(b1.Txs[0]); err == nil {
		t.Fatal("COINBASE mempool yoluyla kabul edildi")
	}

	// olgunlaşma: 100 blok sonra harcanır; ücret madenci ödülüne eklenir
	last := mineN(t, c, CoinbaseMaturity, b1.Header.Time)
	coins := telifOnly(c.OwnedBy(testMiner))
	pay := spend(t, coins[:1], []ed25519.PrivateKey{testMinerKey}, []Output{{Value: 7 * CoinUnit, Owner: pubOf(keyOf(0x0b))}}, testMiner)
	blk := mineBlock(t, c, last.Header.Time, []*Tx{pay}, 600)
	fee := MinFee(pay.Size())
	if blk.Txs[0].Outputs[0].Value != Subsidy(blk.Header.Height)+fee {
		t.Fatalf("coinbase ödül+ücret olmalı: %d", blk.Txs[0].Outputs[0].Value)
	}
	if err := c.AddBlock(blk); err != nil {
		t.Fatal(err)
	}
	if got := c.Balance(pubOf(keyOf(0x0b)), AssetTelif); got != 7*CoinUnit {
		t.Fatalf("alıcı bakiyesi %d", got)
	}
	// arz korunumu: toplam = blok ödülleri toplamı (ücret yalnızca el değiştirir)
	var supply uint64
	for h := uint32(1); h <= blk.Header.Height; h++ {
		supply += Subsidy(h)
	}
	if got := c.Balance(testMiner, AssetTelif) + c.Balance(pubOf(keyOf(0x0b)), AssetTelif); got != supply {
		t.Fatalf("arz korunmadı: %d != %d", got, supply)
	}
}

func TestChainMineReorgAndInvalidBody(t *testing.T) {
	c, g := newTestChain()
	A := keyOf(30)
	m := freeMint(A, recPublic("zincirdeki fikir", ""))
	id := DeriveFikirID(m.ID(), 0)

	a1 := mineBlock(t, c, g, []*Tx{m}, 600)
	if err := c.AddBlock(a1); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Fikir(id); !ok {
		t.Fatal("fikir zincirde olmalı")
	}
	if len(a1.Txs) != 2 {
		t.Fatal("işlem bloğa girmeli (COINBASE + mint)")
	}
	ca, _ := newTestChain()
	_ = ca.AddBlock(a1)
	a2 := mineBlock(t, ca, a1.Header.Time, nil, 600)
	_ = ca.AddBlock(a2)
	a3 := mineBlock(t, ca, a2.Header.Time, nil, 600)

	cb, _ := newTestChain()
	b1 := mineBlock(t, cb, g, nil, 700)
	_ = cb.AddBlock(b1)
	b2 := mineBlock(t, cb, b1.Header.Time, nil, 600)

	if err := c.AddBlock(b1); err != nil {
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
	if _, ok := c.Fikir(id); ok {
		t.Fatal("reorg fikri geri almalı")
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
	if _, ok := c.Fikir(id); !ok {
		t.Fatal("fikir geri gelmeli")
	}
	// geçersiz gövde: aynı fikri iki kez harcayan iki işlem aynı blokta
	fikir, _ := c.Fikir(id)
	pay := func(to ed25519.PrivateKey) *Tx {
		tx := &Tx{Kind: KindNormal, Inputs: []Input{{fikir.Out}},
			Outputs: []Output{{Owner: pubOf(to), Rec: Record{Kind: RecKeep, FikirID: id}}}}
		tx.Sigs = make([][64]byte, 1)
		tx.Mine()
		tx.SignInput(0, A, TestnetMagic)
		return tx
	}
	e1, e2 := pay(keyOf(31)), pay(keyOf(32))
	cand, _ := c.NewCandidate([]*Tx{e1}, time.Unix(int64(a3.Header.Time+600), 0), testMiner, nil)
	cand.Txs = []*Tx{cand.Txs[0], e1, e2}
	cand.Header.MerkleRoot = MerkleRoot(cand.Leaves())
	MineHeader(&cand.Header, nil)
	if err := c.AddBlock(cand); err == nil {
		t.Fatal("çift harcamalı blok reddedilmeli")
	}
	if tip, _ := c.Tip(); tip != a3.Header.ID() {
		t.Fatal("başarısız geçişte uç korunmalı")
	}
	if i, _ := c.Fikir(id); i.Owner != pubOf(A) {
		t.Fatal("durum bozulmamalı")
	}
	good := mineBlock(t, c, a3.Header.Time, []*Tx{e1, e2}, 600)
	if len(good.Txs) != 2 {
		t.Fatal("aday yalnızca ilk geçerli işlemi seçmeli")
	}
	if err := c.AddBlock(good); err != nil {
		t.Fatal(err)
	}
	if i, _ := c.Fikir(id); i.Owner != pubOf(keyOf(31)) {
		t.Fatal("sahip değişmeli")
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

func BenchmarkTxHashcash(b *testing.B) {
	A := keyOf(40)
	for i := 0; i < b.N; i++ {
		t := &Tx{Kind: KindNormal, Outputs: []Output{{Owner: pubOf(A), Rec: recPublic("x"+string(rune(i)), "")}}}
		t.Mine()
	}
}

// Test vektörleri: konsensüs koduna dokunulunca değişirse bilinçli olarak yenilenmelidir.
func TestVectors(t *testing.T) {
	A := keyOf(7)
	e := freeMint(A, recPublic("merhaba fikrimdir", "not"))
	p := TestParams()
	g := p.Genesis()
	cb := testCoinbase(1, pubOf(A), []byte("merhaba"))
	ea := freeMint(A, recMedia("ses ve görsel", []byte("IMG"), []byte("OggS-demo")))
	got := map[string]string{
		"tx_audio_id":    ea.ID().String(),
		"tx_audio_leaf":  ea.Leaf().String(),
		"tx_id":          e.ID().String(),
		"tx_nonce":       hex.EncodeToString(be64(nil, e.Nonce)),
		"tx_leaf":        e.Leaf().String(),
		"tx_sig":         hex.EncodeToString(e.Sigs[0][:]),
		"tx_raw_len":     big.NewInt(int64(len(e.Marshal()))).String(),
		"fikir_id":       DeriveFikirID(e.ID(), 0).String(),
		"coinbase_id":    cb.ID().String(),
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

func TestMainnetParamsReady(t *testing.T) {
	p, ok := MainnetParams()
	if !ok {
		t.Fatal("mainnet hazır olmalı")
	}
	if len(p.GenesisMessage) == 0 || len(p.GenesisMessage) > 256 {
		t.Fatalf("genesis mesajı boyutu %d", len(p.GenesisMessage))
	}
	if p.Genesis().Header.ID() != p.Genesis().Header.ID() {
		t.Fatal("genesis kimliği kararsız")
	}
}

// telifOnly, çıktı listesinden yalnız telif varlığındakileri bırakır (testler para harcarken patent çıktısına takılmasın).
func telifOnly(os []Owned) []Owned {
	var out []Owned
	for _, o := range os {
		if o.Asset == AssetTelif {
			out = append(out, o)
		}
	}
	return out
}
