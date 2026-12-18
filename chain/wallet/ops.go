package wallet

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

const KeyCount = 20 // taranan türetilmiş anahtar sayısı

type Wallet struct {
	privs []ed25519.PrivateKey
	C     *Client
}

func Open(mnemonic string, c *Client) *Wallet {
	w := &Wallet{C: c}
	for i := uint32(0); i < KeyCount; i++ {
		w.privs = append(w.privs, DeriveKey(mnemonic, i))
	}
	return w
}

func (w *Wallet) Pub(i int) [32]byte { return Pub(w.privs[i]) }

func (w *Wallet) keyIndex(pub [32]byte) int {
	for i, p := range w.privs {
		if Pub(p) == pub {
			return i
		}
	}
	return -1
}

func unhex(s string) (h chain.Hash) { b, _ := hex.DecodeString(s); copy(h[:], b); return }

func (w *Wallet) finish(e *chain.Event, note, content []byte, signer ed25519.PrivateKey) (*chain.Event, error) {
	st, err := w.C.Status()
	if err != nil {
		return nil, err
	}
	e.Version = chain.EventVersion
	e.NoteLen, e.ContentLen = uint16(len(note)), uint32(len(content))
	e.Payload = append(append([]byte(nil), note...), content...)
	if len(e.Payload) > 0 {
		e.PayloadSHA256 = chain.SHA256(e.Payload)
	}
	e.T = uint64(time.Now().Unix())
	e.Mine(st.ExtraBits)
	e.Sign(signer)
	if err := e.CheckStateless(st.ExtraBits); err != nil {
		return nil, err
	}
	return e, nil
}

// sealNew, yeni içerik için mod'a göre içerik alanlarını hazırlar. Özel görsel blob'u (varsa) ayrıca döner.
func sealNew(e *chain.Event, owner [32]byte, private bool, text, image []byte) (content, blob []byte, err error) {
	if !private {
		e.Mode = chain.ModePublic
		e.ContentHash = chain.SHA256(text)
		if len(image) > 0 {
			e.ImageSHA256 = chain.SHA256(image)
			blob = image
		}
		return text, blob, nil
	}
	e.Mode = chain.ModePrivate
	k, salt := chain.NewKey(), chain.NewKey()
	content, h, err := chain.SealContent(k, salt, text)
	if err != nil {
		return nil, nil, err
	}
	e.ContentHash = h
	if e.WrappedKey, err = chain.WrapKey(k, owner); err != nil {
		return nil, nil, err
	}
	if len(image) > 0 {
		if blob, err = chain.SealImage(chain.ImageKey(k), image); err != nil {
			return nil, nil, err
		}
		e.ImageSHA256 = chain.SHA256(blob)
	}
	return content, blob, nil
}

// Mint, yeni fikir olayı kurar. Dönen blob (görsel) kullanıcının blob deposuna yüklenmelidir.
func (w *Wallet) Mint(key int, private bool, note string, text string, image []byte) (*chain.Event, []byte, error) {
	if key < 0 || key >= len(w.privs) {
		return nil, nil, errors.New("anahtar dizini sınır dışı")
	}
	e := &chain.Event{Type: chain.TypeMint, Seq: 1, OwnerPub: w.Pub(key)}
	content, blob, err := sealNew(e, e.OwnerPub, private, []byte(text), image)
	if err != nil {
		return nil, nil, err
	}
	ev, err := w.finish(e, []byte(note), content, w.privs[key])
	return ev, blob, err
}

// Idea, bir fikrin zincirdeki olay geçmişidir.
type Idea struct {
	ID     chain.Hash
	Events []*chain.Event
	Info   IdeaInfo
}

// Collect, cüzdan anahtarlarından en az birine ait olayı bulunan fikirleri toplar (yalnızca güncel sahibi cüzdanda olanlar).
func (w *Wallet) Collect() ([]*Idea, error) {
	all := map[chain.Hash][]*chain.Event{}
	var order []chain.Hash
	mine := map[chain.Hash]bool{}
	err := w.C.Scan(1, func(h uint32, e *chain.Event) {
		id := e.IdeaID
		if e.Type == chain.TypeMint {
			id = e.ID()
		}
		if _, ok := all[id]; !ok {
			order = append(order, id)
		}
		all[id] = append(all[id], e)
		if w.keyIndex(e.OwnerPub) >= 0 {
			mine[id] = true
		}
	})
	if err != nil {
		return nil, err
	}
	var out []*Idea
	for _, id := range order {
		if !mine[id] {
			continue
		}
		info, err := w.C.Idea(id)
		if err != nil {
			continue
		}
		var o [32]byte
		b, _ := hex.DecodeString(info.Owner)
		copy(o[:], b)
		if w.keyIndex(o) < 0 {
			continue
		}
		out = append(out, &Idea{ID: id, Events: all[id], Info: info})
	}
	return out, nil
}

func (w *Wallet) Find(id chain.Hash) (*Idea, error) {
	ideas, err := w.Collect()
	if err != nil {
		return nil, err
	}
	for _, i := range ideas {
		if i.ID == id {
			return i, nil
		}
	}
	return nil, errors.New("bu fikir cüzdanda yok (sahibi değilsiniz)")
}

func (i *Idea) ownerIndex(w *Wallet) int {
	var o [32]byte
	b, _ := hex.DecodeString(i.Info.Owner)
	copy(o[:], b)
	return w.keyIndex(o)
}

// secret, güncel sahibin açabildiği K ve içeriğin kendisini verir.
func (i *Idea) secret(w *Wallet) (k [32]byte, contentEv *chain.Event, err error) {
	oi := i.ownerIndex(w)
	if oi < 0 {
		return k, nil, errors.New("sahibi değilsiniz")
	}
	for j := len(i.Events) - 1; j >= 0; j-- {
		if e := i.Events[j]; contentEv == nil && e.ContentLen > 0 && e.Type != chain.TypeReveal {
			contentEv = e
		}
		_ = j
	}
	for j := len(i.Events) - 1; j >= 0; j-- {
		e := i.Events[j]
		var z [32]byte
		if string(e.WrappedKey[:32]) != string(z[:]) {
			k, err = chain.UnwrapKey(e.WrappedKey, w.privs[oi])
			return k, contentEv, err
		}
	}
	return k, contentEv, errors.New("anahtar bulunamadı")
}

// Text, fikrin metnini verir (PUBLIC/açıklanmış ise anahtarsız, PRIVATE ise cüzdan anahtarıyla).
func (w *Wallet) Text(i *Idea) (note, text string, err error) {
	var ce *chain.Event
	for j := len(i.Events) - 1; j >= 0; j-- {
		if e := i.Events[j]; e.ContentLen > 0 && e.Type != chain.TypeReveal {
			ce = e
			break
		}
	}
	if ce == nil {
		return "", "", errors.New("içerik olayı yok")
	}
	note = string(ce.Note())
	if ce.Mode == chain.ModePublic {
		return note, string(ce.Content()), nil
	}
	k, _, err := i.secret(w)
	if err != nil {
		return note, "", err
	}
	_, t, err := chain.OpenContent(k, ce.Content(), ce.ContentHash)
	return note, string(t), err
}

func (w *Wallet) spendBase(i *Idea, typ uint8) (*chain.Event, ed25519.PrivateKey, error) {
	oi := i.ownerIndex(w)
	if oi < 0 {
		return nil, nil, errors.New("sahibi değilsiniz")
	}
	e := &chain.Event{Type: typ, IdeaID: i.ID, PrevEventID: unhex(i.Info.Head), Seq: i.Info.Seq + 1,
		OwnerPub: w.Pub(oi), Mode: i.Info.Mode, ContentHash: unhex(i.Info.Content), ImageSHA256: unhex(i.Info.Image)}
	return e, w.privs[oi], nil
}

// Update, yeni sürüm içeriği (mod seçilebilir) yazar.
func (w *Wallet) Update(i *Idea, private bool, note, text string, image []byte) (*chain.Event, []byte, error) {
	e, priv, err := w.spendBase(i, chain.TypeUpdate)
	if err != nil {
		return nil, nil, err
	}
	e.ImageSHA256 = chain.Hash{}
	content, blob, err := sealNew(e, e.OwnerPub, private, []byte(text), image)
	if err != nil {
		return nil, nil, err
	}
	ev, err := w.finish(e, []byte(note), content, priv)
	return ev, blob, err
}

// Transfer, kayıtlı sahipliği alıcı adrese devreder (PRIVATE'ta anahtarı alıcıya sarar).
func (w *Wallet) Transfer(i *Idea, to [32]byte) (*chain.Event, error) {
	e, priv, err := w.spendBase(i, chain.TypeTransfer)
	if err != nil {
		return nil, err
	}
	e.OwnerPub = to
	if i.Info.Mode == chain.ModePrivate {
		k, _, err := i.secret(w)
		if err != nil {
			return nil, err
		}
		if e.WrappedKey, err = chain.WrapKey(k, to); err != nil {
			return nil, err
		}
	}
	return w.finish(e, nil, nil, priv)
}

// Reveal, PRIVATE fikrin anahtarını ve metnini herkese açar (geri alınamaz).
func (w *Wallet) Reveal(i *Idea) (*chain.Event, error) {
	if i.Info.Mode != chain.ModePrivate || i.Info.Revealed {
		return nil, errors.New("yalnızca açıklanmamış PRIVATE fikir açıklanabilir")
	}
	e, priv, err := w.spendBase(i, chain.TypeReveal)
	if err != nil {
		return nil, err
	}
	k, ce, err := i.secret(w)
	if err != nil {
		return nil, err
	}
	salt, text, err := chain.OpenContent(k, ce.Content(), ce.ContentHash)
	if err != nil {
		return nil, err
	}
	content := append(append(k[:], salt[:]...), text...)
	return w.finish(e, nil, content, priv)
}
