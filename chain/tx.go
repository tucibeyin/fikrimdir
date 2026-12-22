package chain

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Outpoint, bir işlem çıktısına referanstır.
type Outpoint struct {
	Tx  Hash
	Idx uint16
}

// Record, bir çıktının taşıdığı isteğe bağlı fikir kaydıdır (spec §6.2).
type Record struct {
	Kind        uint8
	FikirID     Hash // KEEP/UPDATE/REVEAL'da tel üzerinde; NEW'de türetilir (tel üzerinde yok)
	Mode        uint8
	Class       uint8 // yalnız NEW: ClassEser | ClassBulus
	ContentHash Hash
	Wrapped     [WrappedKeySize]byte
	NoteLen     uint16
	ContentLen  uint32
	ImageLen    uint32
	AudioLen    uint32
	Refs        []Hash // NEW/UPDATE: bu fikrin başvurduğu (parçası olduğu/andığı) mevcut fikirler
	Payload     []byte // not || içerik || görsel || ses
}

func (r *Record) Note() []byte    { return r.Payload[:r.NoteLen] }
func (r *Record) Content() []byte { return r.Payload[r.NoteLen : uint32(r.NoteLen)+r.ContentLen] }
func (r *Record) Image() []byte {
	o := uint32(r.NoteLen) + r.ContentLen
	return r.Payload[o : o+r.ImageLen]
}
func (r *Record) Audio() []byte { return r.Payload[uint32(r.NoteLen)+r.ContentLen+r.ImageLen:] }

// Output, değer + sahip + isteğe bağlı fikir kaydıdır.
type Output struct {
	Value  uint64
	Asset  uint8 // varlık kimliği (AssetTelif)
	Scheme uint8 // sahibin imza şeması (SchemeEd25519)
	Owner  [32]byte
	Rec    Record
}

type Input struct{ Prev Outpoint }

// Tx, bir işlemdir. Normal işlemde her girdi için bir imza vardır; girdisiz ("serbest mint") işlemde
// tek imza, 0. çıktının sahibine aittir. COINBASE'te imza ve nonce yoktur.
type Tx struct {
	Kind    uint8
	Height  uint32 // yalnızca COINBASE
	Msg     []byte // yalnızca COINBASE (≤256 bayt)
	Inputs  []Input
	Outputs []Output
	Nonce   uint64
	Sigs    [][64]byte

	idc  Hash
	idok bool
}

// Invalidate, gövde değiştirildiyse önbelleği temizler.
func (t *Tx) Invalidate() { t.idok = false }

func be16(b []byte, v uint16) []byte { return binary.BigEndian.AppendUint16(b, v) }
func be32(b []byte, v uint32) []byte { return binary.BigEndian.AppendUint32(b, v) }
func be64(b []byte, v uint64) []byte { return binary.BigEndian.AppendUint64(b, v) }

// Body, imzasız/nonce'suz kanonik gövdedir (txid bunun özetidir).
func (t *Tx) Body() []byte {
	b := []byte{TxVersion, t.Kind}
	if t.Kind == KindCoinbase {
		b = be32(b, t.Height)
		b = be16(b, uint16(len(t.Msg)))
		b = append(b, t.Msg...)
	}
	b = be16(b, uint16(len(t.Inputs)))
	for _, in := range t.Inputs {
		b = append(b, in.Prev.Tx[:]...)
		b = be16(b, in.Prev.Idx)
	}
	b = be16(b, uint16(len(t.Outputs)))
	for i := range t.Outputs {
		o := &t.Outputs[i]
		b = be64(b, o.Value)
		b = append(b, o.Asset, o.Scheme)
		b = append(b, o.Owner[:]...)
		r := &o.Rec
		b = append(b, r.Kind)
		switch r.Kind {
		case RecNew:
			b = append(b, r.Mode, r.Class)
			b = append(b, r.ContentHash[:]...)
			b = append(b, r.Wrapped[:]...)
			b = be16(b, r.NoteLen)
			b = be32(b, r.ContentLen)
			b = be32(b, r.ImageLen)
			b = be32(b, r.AudioLen)
			b = append(b, byte(len(r.Refs)))
			for _, ref := range r.Refs {
				b = append(b, ref[:]...)
			}
			b = append(b, r.Payload...)
		case RecKeep:
			b = append(b, r.FikirID[:]...)
			b = append(b, r.Wrapped[:]...)
		case RecUpdate:
			b = append(b, r.FikirID[:]...)
			b = append(b, r.Mode)
			b = append(b, r.ContentHash[:]...)
			b = append(b, r.Wrapped[:]...)
			b = be16(b, r.NoteLen)
			b = be32(b, r.ContentLen)
			b = be32(b, r.ImageLen)
			b = be32(b, r.AudioLen)
			b = append(b, byte(len(r.Refs)))
			for _, ref := range r.Refs {
				b = append(b, ref[:]...)
			}
			b = append(b, r.Payload...)
		case RecReveal:
			b = append(b, r.FikirID[:]...)
			b = be16(b, r.NoteLen)
			b = be32(b, r.ContentLen)
			b = append(b, r.Payload...)
		}
	}
	return b
}

// ID = H("FKM-TX-1", gövde)
func (t *Tx) ID() Hash {
	if !t.idok {
		t.idc, t.idok = H(TagTx, t.Body()), true
	}
	return t.idc
}

// Marshal = gövde || nonce || imzalar.
func (t *Tx) Marshal() []byte {
	b := t.Body()
	b = be64(b, t.Nonce)
	for i := range t.Sigs {
		b = append(b, t.Sigs[i][:]...)
	}
	return b
}

// Size, kablo boyutudur.
func (t *Tx) Size() int {
	n := len(t.Body()) + 8
	return n + 64*len(t.Sigs)
}

func (t *Tx) wantSigs() int {
	if t.Kind == KindCoinbase {
		return 0
	}
	if len(t.Inputs) == 0 {
		return 1
	}
	return len(t.Inputs)
}

type rd struct {
	b   []byte
	err error
}

func (r *rd) take(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.b) {
		r.err = errors.New("işlem kesik")
		return nil
	}
	s := r.b[:n]
	r.b = r.b[n:]
	return s
}
func (r *rd) u8() uint8 {
	if s := r.take(1); s != nil {
		return s[0]
	}
	return 0
}
func (r *rd) u16() uint16 {
	if s := r.take(2); s != nil {
		return binary.BigEndian.Uint16(s)
	}
	return 0
}
func (r *rd) u32() uint32 {
	if s := r.take(4); s != nil {
		return binary.BigEndian.Uint32(s)
	}
	return 0
}
func (r *rd) u64() uint64 {
	if s := r.take(8); s != nil {
		return binary.BigEndian.Uint64(s)
	}
	return 0
}
func (r *rd) hash() (h Hash) { copy(h[:], r.take(32)); return }

func (r *rd) refs(rec *Record) {
	n := int(r.u8())
	if n > MaxRefs {
		r.err = errors.New("çok fazla fikir başvurusu")
		return
	}
	for i := 0; i < n && r.err == nil; i++ {
		rec.Refs = append(rec.Refs, r.hash())
	}
}

func (r *rd) payload(rec *Record) {
	if rec.NoteLen > MaxNoteBytes || rec.ContentLen > MaxPrivateContent+64 || rec.ImageLen > MaxImageBytes || rec.AudioLen > MaxAudioBytes {
		r.err = errors.New("kayıt uzunlukları sınır dışı")
		return
	}
	n := int(rec.NoteLen) + int(rec.ContentLen) + int(rec.ImageLen) + int(rec.AudioLen)
	rec.Payload = append([]byte(nil), r.take(n)...)
}

// ParseTx, baştan bir işlem çözer ve tükettiği bayt sayısını verir. Katı: fazla/eksik bayt hatadır.
func ParseTx(b []byte) (*Tx, int, error) {
	if len(b) > MaxTxSize+MaxInputs*64+1024 {
		b = b[:MaxTxSize+MaxInputs*64+1024] // üst sınırı aşan kuyruk sonraki işleme ait olabilir
	}
	r := &rd{b: b}
	if v := r.u8(); r.err == nil && v != TxVersion {
		return nil, 0, errors.New("işlem sürümü desteklenmiyor")
	}
	t := &Tx{Kind: r.u8()}
	if t.Kind != KindNormal && t.Kind != KindCoinbase {
		return nil, 0, errors.New("işlem türü bilinmiyor")
	}
	if t.Kind == KindCoinbase {
		t.Height = r.u32()
		ml := int(r.u16())
		if ml > MaxCoinbaseMsg {
			return nil, 0, errors.New("coinbase mesajı çok uzun")
		}
		t.Msg = append([]byte(nil), r.take(ml)...)
	}
	nin := int(r.u16())
	if nin > MaxInputs {
		return nil, 0, errors.New("çok fazla girdi")
	}
	for i := 0; i < nin && r.err == nil; i++ {
		var in Input
		in.Prev.Tx = r.hash()
		in.Prev.Idx = r.u16()
		t.Inputs = append(t.Inputs, in)
	}
	nout := int(r.u16())
	if nout > MaxOutputs {
		return nil, 0, errors.New("çok fazla çıktı")
	}
	for i := 0; i < nout && r.err == nil; i++ {
		var o Output
		o.Value = r.u64()
		o.Asset = r.u8()
		o.Scheme = r.u8()
		copy(o.Owner[:], r.take(32))
		rec := &o.Rec
		rec.Kind = r.u8()
		switch rec.Kind {
		case RecNone:
		case RecNew:
			rec.Mode = r.u8()
			rec.Class = r.u8()
			rec.ContentHash = r.hash()
			copy(rec.Wrapped[:], r.take(WrappedKeySize))
			rec.NoteLen, rec.ContentLen, rec.ImageLen, rec.AudioLen = r.u16(), r.u32(), r.u32(), r.u32()
			r.refs(rec)
			r.payload(rec)
		case RecKeep:
			rec.FikirID = r.hash()
			copy(rec.Wrapped[:], r.take(WrappedKeySize))
		case RecUpdate:
			rec.FikirID = r.hash()
			rec.Mode = r.u8()
			rec.ContentHash = r.hash()
			copy(rec.Wrapped[:], r.take(WrappedKeySize))
			rec.NoteLen, rec.ContentLen, rec.ImageLen, rec.AudioLen = r.u16(), r.u32(), r.u32(), r.u32()
			r.refs(rec)
			r.payload(rec)
		case RecReveal:
			rec.FikirID = r.hash()
			rec.NoteLen, rec.ContentLen = r.u16(), r.u32()
			r.payload(rec)
		default:
			return nil, 0, errors.New("kayıt türü bilinmiyor")
		}
		t.Outputs = append(t.Outputs, o)
	}
	t.Nonce = r.u64()
	for i := 0; i < t.wantSigs() && r.err == nil; i++ {
		var s [64]byte
		copy(s[:], r.take(64))
		t.Sigs = append(t.Sigs, s)
	}
	if r.err != nil {
		return nil, 0, r.err
	}
	n := len(b) - len(r.b)
	if n > MaxTxSize+MaxInputs*64+16 {
		return nil, 0, errors.New("işlem çok büyük")
	}
	return t, n, nil
}

// UnmarshalTx, tam bir işlem çözer (kuyruk bayt bırakmaz).
func UnmarshalTx(b []byte) (*Tx, error) {
	t, n, err := ParseTx(b)
	if err != nil {
		return nil, err
	}
	if n != len(b) {
		return nil, fmt.Errorf("işlem sonunda fazla bayt: %d", len(b)-n)
	}
	return t, nil
}

// ---- iş (hashcash) ve imza ----

func (t *Tx) WorkHash() Hash { id := t.ID(); return H(TagPow, id[:], be64(nil, t.Nonce)) }

// HasWork, boyuta göre gereken hashcash'i sağlar mı.
func (t *Tx) HasWork() bool { return t.HasWorkExtra(0) }

// HasWorkExtra, HasWork'ün uyarlanabilir (AdaptiveHeight sonrası) halidir: gereken bit TxBits + extra.
func (t *Tx) HasWorkExtra(extra int) bool {
	return t.Size() <= HashcashMaxSize && leadingZeroBits(t.WorkHash()) >= TxBits(t.Size())+extra
}

// Mine, geçerli hashcash nonce'unu bulur (gövde tamamlandıktan sonra, imzadan ÖNCE).
func (t *Tx) Mine() { t.MineExtra(0) }

// MineExtra, TxBits + extra bitlik hashcash nonce'unu bulur.
func (t *Tx) MineExtra(extra int) {
	id := t.ID()
	bits := TxBits(len(t.Body())+8+64*t.wantSigs()) + extra
	for n := uint64(0); ; n++ {
		if leadingZeroBits(H(TagPow, id[:], be64(nil, n))) >= bits {
			t.Nonce = n
			return
		}
	}
}

func (t *Tx) sigMessage(i int, magic [5]byte) []byte {
	id := t.ID()
	m := H(TagSig, magic[:], id[:], be64(nil, t.Nonce), be16(nil, uint16(i)))
	return m[:]
}

// SignInput, i. imzayı (girdi veya serbest mint için 0) verilen anahtarla atar.
func (t *Tx) SignInput(i int, priv ed25519.PrivateKey, magic [5]byte) {
	for len(t.Sigs) < t.wantSigs() {
		t.Sigs = append(t.Sigs, [64]byte{})
	}
	copy(t.Sigs[i][:], ed25519.Sign(priv, t.sigMessage(i, magic)))
}

// verifyScheme, i. imzayı sahibin şemasına göre doğrular; bilinmeyen şema geçersizdir.
func (t *Tx) verifyScheme(scheme uint8, i int, pub [32]byte, magic [5]byte) bool {
	if scheme != SchemeEd25519 {
		return false
	}
	return t.VerifyInput(i, pub, magic)
}

// VerifyInput, i. imzayı verilen açık anahtarla doğrular.
func (t *Tx) VerifyInput(i int, pub [32]byte, magic [5]byte) bool {
	if i >= len(t.Sigs) {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pub[:]), t.sigMessage(i, magic), t.Sigs[i][:])
}

// Leaf = H(0x00 || txid || nonce || imzalar)
func (t *Tx) Leaf() Hash {
	id := t.ID()
	s := []byte{0x00}
	s = append(s, id[:]...)
	s = be64(s, t.Nonce)
	for i := range t.Sigs {
		s = append(s, t.Sigs[i][:]...)
	}
	return SHA256(s)
}

// DeriveFikirID, RecNew çıktısının kalıcı kimliğidir.
func DeriveFikirID(txid Hash, idx uint16) Hash { return H(TagFikir, txid[:], be16(nil, idx)) }

func validText(b []byte) bool { return utf8.Valid(b) && !bytes.Contains(b, []byte{0}) }

// CheckStateless, durumdan bağımsız biçim kurallarını denetler.
func (t *Tx) CheckStateless() error {
	if len(t.Sigs) != t.wantSigs() {
		return errors.New("imza sayısı geçersiz")
	}
	if t.Size() > MaxTxSize+MaxInputs*64+16 {
		return errors.New("işlem çok büyük")
	}
	if len(t.Outputs) == 0 {
		return errors.New("çıktı yok")
	}
	var sum [NumAssets]uint64 // varlık başına: telif ve patent bağımsız korunur
	for i := range t.Outputs {
		o := &t.Outputs[i]
		if o.Asset >= NumAssets {
			return fmt.Errorf("çıktı %d: bilinmeyen varlık %d", i, o.Asset)
		}
		if o.Scheme != SchemeEd25519 {
			return fmt.Errorf("çıktı %d: bilinmeyen imza şeması %d", i, o.Scheme)
		}
		if o.Value > MaxMoney {
			return errors.New("çıktı değeri sınır dışı")
		}
		sum[o.Asset] += o.Value
		if sum[o.Asset] > MaxMoney {
			return errors.New("çıktı toplamı sınır dışı")
		}
		if err := o.Rec.check(o.Value); err != nil {
			return fmt.Errorf("çıktı %d: %w", i, err)
		}
	}
	if t.Kind == KindCoinbase {
		if len(t.Inputs) != 0 || len(t.Outputs) != NumAssets || t.Nonce != 0 || !validText(t.Msg) || zero(t.Outputs[0].Owner[:]) {
			return errors.New("COINBASE biçimi geçersiz")
		}
		for a, o := range t.Outputs { // her varlık için bir ödül çıktısı, aynı sahibe
			if o.Asset != uint8(a) || o.Rec.Kind != RecNone || o.Owner != t.Outputs[0].Owner || o.Scheme != t.Outputs[0].Scheme {
				return errors.New("COINBASE biçimi geçersiz")
			}
		}
		return nil
	}
	if len(t.Msg) != 0 || t.Height != 0 {
		return errors.New("normal işlemde coinbase alanları olamaz")
	}
	if len(t.Inputs) == 0 { // serbest mint
		if len(t.Outputs) != 1 || t.Outputs[0].Rec.Kind != RecNew || t.Outputs[0].Value != 0 || t.Outputs[0].Asset != AssetTelif {
			return errors.New("girdisiz işlem yalnızca değeri 0 olan tek RecNew çıktısı olabilir")
		}
	}
	seen := map[Outpoint]bool{}
	for _, in := range t.Inputs {
		if seen[in.Prev] {
			return errors.New("aynı girdi iki kez")
		}
		seen[in.Prev] = true
	}
	return nil
}

func (r *Record) check(value uint64) error {
	if r.Kind == RecNone {
		if value == 0 {
			return errors.New("fikirsiz çıktının değeri 0 olamaz")
		}
		return nil
	}
	if r.NoteLen > MaxNoteBytes || !validText(r.Note()) {
		return errors.New("not geçersiz")
	}
	switch r.Kind {
	case RecKeep:
		return nil
	case RecReveal:
		if r.ContentLen < 65 || r.ContentLen > MaxTextBytes+64 {
			return errors.New("REVEAL içeriği K||salt||metin olmalı")
		}
		return nil
	case RecNew, RecUpdate:
	default:
		return errors.New("kayıt türü")
	}
	if r.Mode != ModePublic && r.Mode != ModePrivate {
		return errors.New("mod bilinmiyor")
	}
	if r.Class > ClassBulus || (r.Kind != RecNew && r.Class != ClassEser) {
		return errors.New("fikir sınıfı bilinmiyor")
	}
	if r.ContentLen == 0 {
		return errors.New("içerik zorunlu")
	}
	if len(r.Refs) > MaxRefs {
		return errors.New("çok fazla fikir başvurusu")
	}
	seen := make(map[Hash]struct{}, len(r.Refs))
	for _, ref := range r.Refs {
		if _, dup := seen[ref]; dup || ref.IsZero() {
			return errors.New("başvuru yinelenmiş veya boş")
		}
		seen[ref] = struct{}{}
	}
	if r.Mode == ModePublic {
		c := r.Content()
		if r.ContentLen > MaxPublicContent || !zero(r.Wrapped[:]) || SHA256(c) != r.ContentHash || !validText(c) {
			return errors.New("PUBLIC içerik geçersiz")
		}
		return nil
	}
	if r.ContentLen < MinPrivateContent || r.ContentLen > MaxPrivateContent || zero(r.Wrapped[:32]) {
		return errors.New("PRIVATE içerik veya wrapped_key geçersiz")
	}
	return nil
}
