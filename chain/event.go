package chain

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Event, spec §6.2'deki olaydır.
type Event struct {
	Version       uint8
	Type          uint8
	Mode          uint8
	IdeaID        Hash
	PrevEventID   Hash
	Seq           uint32
	OwnerPub      [32]byte
	ContentHash   Hash
	PayloadSHA256 Hash
	ImageSHA256   Hash
	T             uint64
	NoteLen       uint16
	ContentLen    uint32
	WrappedKey    [WrappedKeySize]byte

	Payload []byte // not || içerik
	Nonce   uint64
	Sig     [64]byte
}

// Note, açık not baytları.
func (e *Event) Note() []byte { return e.Payload[:e.NoteLen] }

// Content, içerik baytları.
func (e *Event) Content() []byte { return e.Payload[e.NoteLen:] }

// MarshalBody, sabit 317 baytlık gövdeyi büyük-endian yazar.
func (e *Event) MarshalBody() []byte {
	b := make([]byte, 0, BodySize)
	b = append(b, e.Version, e.Type, e.Mode)
	b = append(b, e.IdeaID[:]...)
	b = append(b, e.PrevEventID[:]...)
	b = binary.BigEndian.AppendUint32(b, e.Seq)
	b = append(b, e.OwnerPub[:]...)
	b = append(b, e.ContentHash[:]...)
	b = append(b, e.PayloadSHA256[:]...)
	b = append(b, e.ImageSHA256[:]...)
	b = binary.BigEndian.AppendUint64(b, e.T)
	b = binary.BigEndian.AppendUint16(b, e.NoteLen)
	b = binary.BigEndian.AppendUint32(b, e.ContentLen)
	b = append(b, e.WrappedKey[:]...)
	if len(b) != BodySize {
		panic("chain: gövde boyutu bozuk")
	}
	return b
}

// Marshal = gövde || payload || nonce || sig.
func (e *Event) Marshal() []byte {
	b := e.MarshalBody()
	b = append(b, e.Payload...)
	b = binary.BigEndian.AppendUint64(b, e.Nonce)
	b = append(b, e.Sig[:]...)
	return b
}

// UnmarshalEvent, katı uzunluk denetimiyle çözer; fazla veya eksik bayt reddedilir.
func UnmarshalEvent(b []byte) (*Event, error) {
	if len(b) < BodySize+TrailerSize {
		return nil, errors.New("olay çok kısa")
	}
	if len(b) > MaxEventSize {
		return nil, errors.New("olay çok büyük")
	}
	e := &Event{}
	o := 0
	e.Version, e.Type, e.Mode = b[0], b[1], b[2]
	o = 3
	copy(e.IdeaID[:], b[o:])
	o += 32
	copy(e.PrevEventID[:], b[o:])
	o += 32
	e.Seq = binary.BigEndian.Uint32(b[o:])
	o += 4
	copy(e.OwnerPub[:], b[o:])
	o += 32
	copy(e.ContentHash[:], b[o:])
	o += 32
	copy(e.PayloadSHA256[:], b[o:])
	o += 32
	copy(e.ImageSHA256[:], b[o:])
	o += 32
	e.T = binary.BigEndian.Uint64(b[o:])
	o += 8
	e.NoteLen = binary.BigEndian.Uint16(b[o:])
	o += 2
	e.ContentLen = binary.BigEndian.Uint32(b[o:])
	o += 4
	copy(e.WrappedKey[:], b[o:])
	o += WrappedKeySize
	if o != BodySize {
		panic("chain: çözümleme kayması")
	}
	if e.NoteLen > MaxNoteBytes || e.ContentLen > MaxPrivateContent+64 { // +64: REVEAL (K+salt)
		return nil, errors.New("not/içerik uzunluğu sınır dışı")
	}
	pl := int(e.NoteLen) + int(e.ContentLen)
	if len(b) != BodySize+pl+TrailerSize {
		return nil, fmt.Errorf("olay uzunluğu uyuşmuyor: %d != %d", len(b), BodySize+pl+TrailerSize)
	}
	e.Payload = append([]byte(nil), b[o:o+pl]...)
	o += pl
	e.Nonce = binary.BigEndian.Uint64(b[o:])
	o += 8
	copy(e.Sig[:], b[o:])
	return e, nil
}

// ID = H("FKM-EVT-1", body)
func (e *Event) ID() Hash { return H(TagEvent, e.MarshalBody()) }

func nonceBytes(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }

// WorkHash = H("FKM-POW-1", event_id || nonce)
func (e *Event) WorkHash() Hash { id := e.ID(); return H(TagPow, id[:], nonceBytes(e.Nonce)) }

// HasWork, hashcash şartını denetler (extra: zincirin uyarlanabilir ek biti).
func (e *Event) HasWork(extra int) bool {
	return leadingZeroBits(e.WorkHash()) >= EventBits(len(e.Payload), extra)
}

// Mine, geçerli hashcash nonce'unu bulur (gövde ve payload önce kurulmuş olmalı).
func (e *Event) Mine(extra int) {
	id := e.ID()
	bits := EventBits(len(e.Payload), extra)
	for n := uint64(0); ; n++ {
		if leadingZeroBits(H(TagPow, id[:], nonceBytes(n))) >= bits {
			e.Nonce = n
			return
		}
	}
}

func (e *Event) sigMessage() []byte {
	id := e.ID()
	m := H(TagSig, Network[:], id[:], nonceBytes(e.Nonce)) // ağ kimliği: replay koruması
	return m[:]
}

// Sign, Ed25519 ile imzalar (Mine'dan SONRA çağrılır, imza nonce'u kapsar).
func (e *Event) Sign(priv ed25519.PrivateKey) { copy(e.Sig[:], ed25519.Sign(priv, e.sigMessage())) }

// VerifySig, verilen açık anahtarla imzayı doğrular.
func (e *Event) VerifySig(pub [32]byte) bool {
	return ed25519.Verify(ed25519.PublicKey(pub[:]), e.sigMessage(), e.Sig[:])
}

// Leaf = H(0x00 || event_id || nonce || sig)
func (e *Event) Leaf() Hash {
	id := e.ID()
	s := make([]byte, 0, 1+32+8+64)
	s = append(s, 0x00)
	s = append(s, id[:]...)
	s = binary.BigEndian.AppendUint64(s, e.Nonce)
	s = append(s, e.Sig[:]...)
	return SHA256(s)
}

func validText(b []byte) bool {
	return utf8.Valid(b) && !bytes.Contains(b, []byte{0})
}

// CheckStateless, durumdan bağımsız kuralları denetler (spec §6.2 kural 1, 6, 7'nin hashcash kısmı).
func (e *Event) CheckStateless(extra int) error {
	if e.Version != EventVersion {
		return errors.New("sürüm desteklenmiyor")
	}
	if e.Type < TypeMint || e.Type > TypeReveal {
		return errors.New("bilinmeyen tip")
	}
	if e.Mode != ModePublic && e.Mode != ModePrivate {
		return errors.New("bilinmeyen mod")
	}
	if e.NoteLen > MaxNoteBytes {
		return errors.New("not çok uzun")
	}
	if int(e.NoteLen)+int(e.ContentLen) != len(e.Payload) {
		return errors.New("payload uzunluğu uyuşmuyor")
	}
	// içerik üst sınırı
	max := uint32(MaxPublicContent)
	if e.Mode == ModePrivate {
		max = MaxPrivateContent
	}
	if e.Type == TypeReveal {
		max = MaxTextBytes + 64 // K(32)+salt(32)+metin
	}
	if e.ContentLen > max {
		return errors.New("içerik üst sınırı aşıldı")
	}
	if len(e.Payload) == 0 {
		if !e.PayloadSHA256.IsZero() {
			return errors.New("boş payload için payload_sha256 sıfır olmalı")
		}
	} else if SHA256(e.Payload) != e.PayloadSHA256 {
		return errors.New("payload_sha256 uyuşmuyor")
	}
	if !validText(e.Note()) {
		return errors.New("not geçerli UTF-8 değil veya NUL içeriyor")
	}
	if !e.HasWork(extra) {
		return errors.New("yetersiz hashcash")
	}
	return nil
}
