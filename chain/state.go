package chain

import (
	"bytes"
	"errors"
	"fmt"
)

// Idea, bir fikrin güncel durumudur (spec §6.2 "Durum").
type Idea struct {
	Head           Hash // head_event_id
	Owner          [32]byte
	Seq            uint32
	Mode           uint8
	ContentHash    Hash
	ContentEventID Hash
	ImageSHA256    Hash
	Revealed       bool
}

// ContentLookup, içerik taşıyan olayın içerik baytlarını verir (REVEAL doğrulaması için).
type ContentLookup func(eventID Hash) ([]byte, bool)

// State, idea_id -> Idea tablosudur.
type State struct {
	ideas map[Hash]Idea
	// ExtraBits, bu blok için geçerli uyarlanabilir hashcash ek bitidir (zincir her blokta ayarlar).
	ExtraBits int
}

func NewState() *State { return &State{ideas: make(map[Hash]Idea)} }

func (s *State) Get(id Hash) (Idea, bool) { i, ok := s.ideas[id]; return i, ok }
func (s *State) Len() int                 { return len(s.ideas) }

// Undo, bir olayın etkisini geri alır (reorg için).
type Undo func()

// Apply, olayı doğrular ve durumu günceller. Hata durumunda durum DEĞİŞMEZ.
func (s *State) Apply(e *Event, lookup ContentLookup) (Undo, error) {
	if err := e.CheckStateless(s.ExtraBits); err != nil {
		return nil, err
	}
	id := e.ID()
	switch e.Type {
	case TypeMint:
		return s.mint(e, id)
	case TypeUpdate, TypeTransfer, TypeReveal:
		return s.spend(e, id, lookup)
	}
	return nil, errors.New("bilinmeyen tip")
}

func contentOK(e *Event) error {
	c := e.Content()
	if e.Mode == ModePublic {
		if !zero(e.WrappedKey[:]) {
			return errors.New("PUBLIC olayda wrapped_key sıfır olmalı")
		}
		if SHA256(c) != e.ContentHash {
			return errors.New("content_hash uyuşmuyor")
		}
		if len(c) == 0 || !validText(c) {
			return errors.New("PUBLIC içerik boş veya geçersiz UTF-8")
		}
		return nil
	}
	if len(c) < MinPrivateContent {
		return errors.New("PRIVATE içerik çok kısa")
	}
	if zero(e.WrappedKey[:32]) {
		return errors.New("PRIVATE olayda wrapped_key zorunlu")
	}
	return nil
}

func (s *State) mint(e *Event, id Hash) (Undo, error) {
	if !e.IdeaID.IsZero() || !e.PrevEventID.IsZero() || e.Seq != 1 {
		return nil, errors.New("MINT: idea_id/prev sıfır ve seq=1 olmalı")
	}
	if e.ContentLen < 1 {
		return nil, errors.New("MINT: içerik zorunlu")
	}
	if !e.VerifySig(e.OwnerPub) {
		return nil, errors.New("MINT: imza geçersiz")
	}
	if err := contentOK(e); err != nil {
		return nil, fmt.Errorf("MINT: %w", err)
	}
	if _, exists := s.ideas[id]; exists {
		return nil, errors.New("MINT: idea zaten var")
	}
	s.ideas[id] = Idea{Head: id, Owner: e.OwnerPub, Seq: 1, Mode: e.Mode, ContentHash: e.ContentHash,
		ContentEventID: id, ImageSHA256: e.ImageSHA256}
	return func() { delete(s.ideas, id) }, nil
}

func (s *State) spend(e *Event, id Hash, lookup ContentLookup) (Undo, error) {
	cur, ok := s.ideas[e.IdeaID]
	if !ok {
		return nil, errors.New("fikir bulunamadı")
	}
	if e.PrevEventID != cur.Head { // çift harcama / eski baş
		return nil, errors.New("prev_event_id güncel baş değil (harcanmış çıktı)")
	}
	if e.Seq != cur.Seq+1 {
		return nil, errors.New("seq beklenen değil")
	}
	if !e.VerifySig(cur.Owner) {
		return nil, errors.New("imza güncel sahibe ait değil")
	}
	next := cur
	next.Head, next.Seq = id, e.Seq
	switch e.Type {
	case TypeUpdate:
		if e.OwnerPub != cur.Owner {
			return nil, errors.New("UPDATE: owner_pub değişemez")
		}
		next.ImageSHA256 = e.ImageSHA256
		if e.ContentLen > 0 {
			if err := contentOK(e); err != nil {
				return nil, fmt.Errorf("UPDATE: %w", err)
			}
			next.Mode, next.ContentHash, next.ContentEventID, next.Revealed = e.Mode, e.ContentHash, id, false
		} else {
			if e.ContentHash != cur.ContentHash || e.Mode != cur.Mode || !zero(e.WrappedKey[:]) {
				return nil, errors.New("UPDATE: içerik taşınmıyorsa content_hash, mod aynı ve wrapped_key sıfır olmalı")
			}
		}
	case TypeTransfer:
		if e.ContentLen != 0 || e.ContentHash != cur.ContentHash || e.Mode != cur.Mode || e.ImageSHA256 != cur.ImageSHA256 {
			return nil, errors.New("TRANSFER: içerik değişemez")
		}
		if zero(e.OwnerPub[:]) {
			return nil, errors.New("TRANSFER: alıcı yok")
		}
		if cur.Mode == ModePrivate && zero(e.WrappedKey[:32]) {
			return nil, errors.New("TRANSFER: PRIVATE'ta alıcı için wrapped_key zorunlu")
		}
		if cur.Mode == ModePublic && !zero(e.WrappedKey[:]) {
			return nil, errors.New("TRANSFER: PUBLIC'te wrapped_key sıfır olmalı")
		}
		next.Owner = e.OwnerPub
	case TypeReveal:
		if cur.Mode != ModePrivate || cur.Revealed {
			return nil, errors.New("REVEAL: yalnızca açıklanmamış PRIVATE fikir")
		}
		if e.Mode != cur.Mode || e.OwnerPub != cur.Owner || e.ContentHash != cur.ContentHash ||
			e.ImageSHA256 != cur.ImageSHA256 || !zero(e.WrappedKey[:]) {
			return nil, errors.New("REVEAL: alanlar değişemez")
		}
		c := e.Content()
		if len(c) < 65 {
			return nil, errors.New("REVEAL: içerik K||salt||metin olmalı")
		}
		var k, salt [32]byte
		copy(k[:], c[:32])
		copy(salt[:], c[32:64])
		text := c[64:]
		if !validText(text) {
			return nil, errors.New("REVEAL: metin geçersiz")
		}
		if Commitment(salt, text) != cur.ContentHash {
			return nil, errors.New("REVEAL: taahhüt uyuşmuyor")
		}
		if lookup == nil {
			return nil, errors.New("REVEAL: içerik araması yok")
		}
		ct, ok := lookup(cur.ContentEventID)
		if !ok {
			return nil, errors.New("REVEAL: şifreli içerik bulunamadı")
		}
		_, got, err := OpenContent(k, ct, cur.ContentHash)
		if err != nil || !bytes.Equal(got, text) {
			return nil, errors.New("REVEAL: anahtar şifreli içeriği açmıyor")
		}
		next.Revealed = true
	}
	s.ideas[e.IdeaID] = next
	ideaID := e.IdeaID
	return func() { s.ideas[ideaID] = cur }, nil
}
