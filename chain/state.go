package chain

import (
	"bytes"
	"errors"
	"fmt"
	"math/bits"
	"sort"
)

// ErrUnknownInput: girdi yok ya da harcanmış. Yarış durumunda dürüst eşler de bu işlemi iletebilir.
var ErrUnknownInput = errors.New("girdi yok veya harcanmış")

// ErrAdaptiveWork: işlem taban hashcash'i sağlıyor ama yoğunluğa göre istenen ek bit yetmiyor. Basamak geçişinde
// bloğu birkaç saniye geç alan dürüst eş de bu işlemi iletebilir; eş cezalandırılmaz (benignReject).
var ErrAdaptiveWork = errors.New("ücretsiz işlem yoğunluğu yüksek: ek hashcash yetersiz")

// ErrStorage, yerel depo (disk) hatasıdır. Bloğun ya da işlemin GEÇERSİZ olduğu anlamına gelmez: blok geçersiz
// işaretlenmez ve gönderen eş cezalandırılmaz.
var ErrStorage = errors.New("yerel depo hatası")

// ContentStore, REVEAL doğrulaması için fikir içeriklerini (yalnızca not hariç metin/şifreli metin) tutar.
// Put hatayı döner (disk dolu vb.): sessizce yutulursa sonraki REVEAL doğrulaması düğümler arasında ayrışır.
type ContentStore interface {
	Put(id Hash, content []byte) error
	Del(id Hash)
	Get(id Hash) ([]byte, bool)
}

// BatchContentStore, isteğe bağlıdır: bir bloğun tüm içerik yazımlarını tek işlemde (tek fsync) uygular.
type BatchContentStore interface {
	ApplyBatch(puts map[Hash][]byte, dels []Hash) error
}

type memContent map[Hash][]byte

func (m memContent) Put(id Hash, c []byte) error { m[id] = c; return nil }
func (m memContent) Del(id Hash)                 { delete(m, id) }
func (m memContent) Get(id Hash) ([]byte, bool)  { b, ok := m[id]; return b, ok }

// overlayContent, kalıcı depoya dokunmadan yazımları bellekte biriktirir. Kuru çalıştırmalar (mempool kontrolü, aday
// blok) onu kullanır ve atar; blok uygulaması Commit ile tek seferde kalıcılaştırır. Commit sonrası şeffaf olur
// (geri alma günlüğündeki Del çağrıları doğrudan kalıcı depoya gider).
type overlayContent struct {
	base ContentStore
	puts map[Hash][]byte
	dels map[Hash]struct{}
	live bool
}

func newOverlay(base ContentStore) *overlayContent {
	return &overlayContent{base: base, puts: map[Hash][]byte{}, dels: map[Hash]struct{}{}}
}

func (o *overlayContent) Put(id Hash, c []byte) error {
	if o.live {
		return o.base.Put(id, c)
	}
	o.puts[id] = c
	delete(o.dels, id)
	return nil
}

func (o *overlayContent) Del(id Hash) {
	if o.live {
		o.base.Del(id)
		return
	}
	delete(o.puts, id)
	o.dels[id] = struct{}{}
}

func (o *overlayContent) Get(id Hash) ([]byte, bool) {
	if !o.live {
		if c, ok := o.puts[id]; ok {
			return c, true
		}
		if _, gone := o.dels[id]; gone {
			return nil, false
		}
	}
	return o.base.Get(id)
}

// Commit, biriken yazımları kalıcı depoya uygular (varsa tek işlemde) ve katmanı şeffaf yapar.
func (o *overlayContent) Commit() error {
	if o.live {
		return nil
	}
	if len(o.puts) == 0 && len(o.dels) == 0 { // içeriksiz blok: kalıcı depoya (fsync) hiç dokunma
		o.puts, o.dels, o.live = nil, nil, true
		return nil
	}
	if b, ok := o.base.(BatchContentStore); ok {
		dels := make([]Hash, 0, len(o.dels))
		for id := range o.dels {
			dels = append(dels, id)
		}
		if err := b.ApplyBatch(o.puts, dels); err != nil {
			return err
		}
	} else {
		for id, c := range o.puts {
			if err := o.base.Put(id, c); err != nil {
				return err
			}
		}
		for id := range o.dels {
			o.base.Del(id)
		}
	}
	o.puts, o.dels, o.live = nil, nil, true
	return nil
}

// ContentKey, içeriğin yazıldığı (işlem, çıktı) çiftinin depo anahtarıdır.
func ContentKey(tx Hash, idx uint16) Hash { return H(TagContent, tx[:], be16(nil, idx)) }

// FikirInfo, bir fikrin güncel durumudur (çıktıya iliştirilmiş).
type FikirInfo struct {
	ID            Hash
	Mode          uint8
	Class         uint8 // ClassEser | ClassBulus
	ContentHash   Hash
	ContentTx     Hash // içeriği yazan işlem
	ContentOut    uint16
	ContentHeight uint32 // o işlemin bloğu (içeriği bulmak için)
	Wrapped       [WrappedKeySize]byte
	Revealed      bool
	RevealTx      Hash // REVEAL kaydını yazan işlem (Revealed ise): herkes açık metni ve anahtarı bundan okur
	RevealOut     uint16
	RevealHeight  uint32
	Counter       uint64 // zincir sayacı: fikir bir işlemde (KEEP/UPDATE/REVEAL) her yer aldığında +1
}

// Entry, harcanmamış bir çıktıdır (UTXO).
type Entry struct {
	Value    uint64
	Asset    uint8
	Scheme   uint8
	Owner    [32]byte
	Born     uint32
	Lock     uint32 // bu yükseklikten önce harcanamaz (kurucu payı dilimleri)
	Coinbase bool
	HasFikir bool
	Fikir    FikirInfo
}

// Owned, bir adresin çıktılarını listelemek için kullanılır.
type Owned struct {
	Out Outpoint
	Entry
}

// State, UTXO kümesidir (+ fikir ve sahip dizinleri; ikisi de çıktıdan türetilen hafif haritalardır).
type State struct {
	utxo     map[Outpoint]Entry
	fikirler map[Hash]Outpoint
	owners   map[[32]byte]map[Outpoint]struct{}

	Height  uint32 // zincir, blok uygulanırken doldurur
	Content ContentStore
	// NoUpdateFrom, UPDATE kaydının geçersiz olduğu ilk yüksekliktir (0: UPDATE açık). Zincir parametrelerinden gelir.
	NoUpdateFrom uint32
	// HardenFrom, sertleştirme kurallarının (sahip anahtarı denetimi) başladığı ilk yüksekliktir (0: hiç).
	HardenFrom uint32
	// WorkExtra, bu blokta hashcash ile giren işlemlerden istenen ek bittir (uyarlanabilir kural; çağıran her blok/işlem
	// öncesi ayarlar, 0: ek yok).
	WorkExtra int
	// Magic, imza alan ayrımına giren ağ kimliğidir (zincir parametrelerinden gelir; NewState varsayılanı testnet).
	Magic [5]byte
}

func NewState() *State {
	return &State{utxo: map[Outpoint]Entry{}, fikirler: map[Hash]Outpoint{}, owners: map[[32]byte]map[Outpoint]struct{}{},
		Content: memContent{}, Magic: TestnetMagic}
}

func (s *State) put(op Outpoint, e Entry) {
	s.utxo[op] = e
	if e.HasFikir {
		s.fikirler[e.Fikir.ID] = op
	}
	m := s.owners[e.Owner]
	if m == nil {
		m = map[Outpoint]struct{}{}
		s.owners[e.Owner] = m
	}
	m[op] = struct{}{}
}

func (s *State) del(op Outpoint) {
	e, ok := s.utxo[op]
	if !ok {
		return
	}
	delete(s.utxo, op)
	if e.HasFikir && s.fikirler[e.Fikir.ID] == op {
		delete(s.fikirler, e.Fikir.ID)
	}
	if m := s.owners[e.Owner]; m != nil {
		delete(m, op)
		if len(m) == 0 {
			delete(s.owners, e.Owner)
		}
	}
}

func (s *State) UTXOCount() int  { return len(s.utxo) }
func (s *State) FikirCount() int { return len(s.fikirler) }

// Fikir, fikrin güncel çıktısını verir.
func (s *State) Fikir(id Hash) (Owned, bool) {
	op, ok := s.fikirler[id]
	if !ok {
		return Owned{}, false
	}
	return Owned{op, s.utxo[op]}, true
}

// OwnedBy, adresin tüm harcanmamış çıktılarıdır (deterministik sırayla).
func (s *State) OwnedBy(pub [32]byte) []Owned {
	var out []Owned
	for op := range s.owners[pub] {
		out = append(out, Owned{op, s.utxo[op]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Born != out[j].Born {
			return out[i].Born < out[j].Born
		}
		a, b := out[i].Out, out[j].Out
		if c := bytes.Compare(a.Tx[:], b.Tx[:]); c != 0 {
			return c < 0
		}
		return a.Idx < b.Idx
	})
	return out
}

// Balance, adresin verilen varlıktaki toplam değeridir.
func (s *State) Balance(pub [32]byte, asset uint8) (v uint64) {
	for op := range s.owners[pub] {
		if e := s.utxo[op]; e.Asset == asset {
			v += e.Value
		}
	}
	return
}

// Undo, bir işlemin etkisini geri alır (reorg için).
type Undo func()

func undoAll(ops []func()) Undo {
	return func() {
		for i := len(ops) - 1; i >= 0; i-- {
			ops[i]()
		}
	}
}

// ApplyTx, normal işlemi doğrular ve uygular. Hata durumunda durum DEĞİŞMEZ. Ücreti döner.
func (s *State) ApplyTx(tx *Tx) (uint64, Undo, error) {
	if tx.Kind != KindNormal {
		return 0, nil, errors.New("COINBASE yalnızca blokta, ilk işlem olarak")
	}
	if err := tx.CheckStateless(); err != nil {
		return 0, nil, err
	}
	id := tx.ID()
	type inEnt struct {
		op Outpoint
		e  Entry
	}
	ins := make([]inEnt, 0, len(tx.Inputs))
	fikirIn := map[Hash]int{}
	var inSum, outSum [NumAssets]uint64
	for i, in := range tx.Inputs {
		e, ok := s.utxo[in.Prev]
		if !ok {
			return 0, nil, ErrUnknownInput
		}
		if s.Height < e.Lock {
			return 0, nil, errors.New("çıktı kilitli (kurucu payı henüz açılmadı)")
		}
		if e.Coinbase && s.Height < e.Born+CoinbaseMaturity {
			return 0, nil, errors.New("coinbase çıktısı henüz olgunlaşmadı")
		}
		if !tx.verifyScheme(e.Scheme, i, e.Owner, s.Magic) {
			return 0, nil, fmt.Errorf("girdi %d imzası geçersiz", i)
		}
		var carry uint64
		if inSum[e.Asset], carry = bits.Add64(inSum[e.Asset], e.Value, 0); carry != 0 {
			return 0, nil, errors.New("girdi toplamı taşıyor")
		}
		if e.HasFikir {
			fikirIn[e.Fikir.ID] = i
		}
		ins = append(ins, inEnt{in.Prev, e})
	}
	if len(tx.Inputs) == 0 && !tx.verifyScheme(tx.Outputs[0].Scheme, 0, tx.Outputs[0].Owner, s.Magic) {
		return 0, nil, errors.New("serbest mint imzası geçersiz")
	}
	var burn uint64 // buluş türü her yeni fikir için başvuru harcı (patent), yakılır
	for _, o := range tx.Outputs {
		var carry uint64
		if outSum[o.Asset], carry = bits.Add64(outSum[o.Asset], o.Value, 0); carry != 0 {
			return 0, nil, errors.New("çıktı toplamı taşıyor")
		}
		if o.Rec.Kind == RecNew && o.Rec.Class == ClassBulus {
			burn += PatentFilingFee
		}
	}
	if outSum[AssetTelif] > inSum[AssetTelif] {
		return 0, nil, errors.New("çıktılar girdilerden büyük")
	}
	for a := AssetTelif + 1; a < NumAssets; a++ { // ücret yalnız telif ile; diğer varlıklarda girdi = çıktı
		need := outSum[a]
		if a == AssetPatent {
			need += burn
		}
		if need != inSum[a] {
			return 0, nil, fmt.Errorf("varlık %d korunmuyor: girdi %d, çıktı %d (+ yakılan harç %d)", a, inSum[a], outSum[a], burn)
		}
	}
	fee := inSum[AssetTelif] - outSum[AssetTelif]
	if fee < MinFee(tx.Size()) {
		extra := s.WorkExtra
		if FilesInvention(tx) { // başvuru harcı (patent yakımı) zaten maliyettir: taban hashcash yeter
			extra = 0
		}
		if !tx.HasWorkExtra(extra) {
			if extra > 0 && tx.HasWork() {
				return 0, nil, ErrAdaptiveWork
			}
			return 0, nil, errors.New("yetersiz hashcash ve ücret")
		}
	}

	type put struct {
		key Hash
		c   []byte
	}
	var puts []put
	claimed := map[Hash]bool{}
	news := make([]Entry, len(tx.Outputs))
	for idx := range tx.Outputs {
		o := &tx.Outputs[idx]
		r := &o.Rec
		if s.HardenFrom != 0 && s.Height >= s.HardenFrom && !ValidOwnerKey(o.Owner) {
			return 0, nil, errors.New("çıktı sahibi geçerli bir Ed25519 anahtarı değil (küçük mertebe ya da kanonik olmayan)")
		}
		ent := Entry{Value: o.Value, Asset: o.Asset, Scheme: o.Scheme, Owner: o.Owner, Born: s.Height}
		switch r.Kind {
		case RecNone:
		case RecNew:
			if _, exists := s.fikirler[DeriveFikirID(id, uint16(idx))]; exists { // girdisiz işlemin tekrar oynatılmasını engeller
				return 0, nil, errors.New("fikir zaten var (işlem tekrar oynatılamaz)")
			}
			if err := s.checkRefs(r, Hash{}); err != nil {
				return 0, nil, err
			}
			ent.HasFikir = true
			ent.Fikir = FikirInfo{ID: DeriveFikirID(id, uint16(idx)), Mode: r.Mode, Class: r.Class, ContentHash: r.ContentHash, ContentTx: id,
				ContentOut: uint16(idx), ContentHeight: s.Height, Wrapped: r.Wrapped}
			puts = append(puts, put{ContentKey(id, uint16(idx)), r.Content()})
		default:
			i, ok := fikirIn[r.FikirID]
			if !ok {
				return 0, nil, errors.New("fikir girdilerde yok")
			}
			if claimed[r.FikirID] {
				return 0, nil, errors.New("fikir iki çıktıda")
			}
			claimed[r.FikirID] = true
			old := ins[i].e
			ent.HasFikir, ent.Fikir = true, old.Fikir
			ent.Fikir.Counter = bump(old.Fikir.Counter)
			switch r.Kind {
			case RecKeep:
				switch {
				case o.Owner == old.Owner && o.Scheme == old.Scheme:
					if !zero(r.Wrapped[:]) {
						return 0, nil, errors.New("KEEP: sahip aynıyken wrapped_key sıfır olmalı")
					}
				case old.Fikir.Mode == ModePrivate:
					if zero(r.Wrapped[:32]) {
						return 0, nil, errors.New("KEEP: PRIVATE devirde alıcı için wrapped_key zorunlu")
					}
					ent.Fikir.Wrapped = r.Wrapped
				default:
					if !zero(r.Wrapped[:]) {
						return 0, nil, errors.New("KEEP: PUBLIC devirde wrapped_key sıfır olmalı")
					}
				}
			case RecUpdate:
				if s.NoUpdateFrom != 0 && s.Height >= s.NoUpdateFrom {
					return 0, nil, errors.New("UPDATE kapalı: bir fikir bir kez yazılır; yeni sürüm için yeni fikir yazıp başvurun")
				}
				if o.Owner != old.Owner || o.Scheme != old.Scheme {
					return 0, nil, errors.New("UPDATE: sahip değişemez")
				}
				if err := s.checkRefs(r, old.Fikir.ID); err != nil {
					return 0, nil, err
				}
				ent.Fikir = FikirInfo{ID: old.Fikir.ID, Mode: r.Mode, Class: old.Fikir.Class, ContentHash: r.ContentHash, ContentTx: id, ContentOut: uint16(idx),
					ContentHeight: s.Height, Wrapped: r.Wrapped, Counter: bump(old.Fikir.Counter)}
				puts = append(puts, put{ContentKey(id, uint16(idx)), r.Content()})
			case RecReveal:
				if o.Owner != old.Owner || o.Scheme != old.Scheme || old.Fikir.Mode != ModePrivate || old.Fikir.Revealed {
					return 0, nil, errors.New("REVEAL: yalnızca sahibin açıklanmamış PRIVATE fikri")
				}
				if err := s.checkReveal(r, &old.Fikir); err != nil {
					return 0, nil, err
				}
				ent.Fikir.Revealed = true
				ent.Fikir.RevealTx, ent.Fikir.RevealOut, ent.Fikir.RevealHeight = id, uint16(idx), s.Height
			}
		}
		news[idx] = ent
	}
	for iid := range fikirIn {
		if !claimed[iid] {
			return 0, nil, errors.New("fikir yok edilemez: bir çıktıda devam etmeli")
		}
	}

	var ops []func()
	for _, ie := range ins {
		op, e := ie.op, ie.e
		s.del(op)
		ops = append(ops, func() { s.put(op, e) })
	}
	for idx := range news {
		op := Outpoint{id, uint16(idx)}
		s.put(op, news[idx])
		ops = append(ops, func() { s.del(op) })
	}
	store := s.Content // geri alma günlüğü, uygulandığı andaki depoya bağlanır
	for _, p := range puts {
		key := p.key
		if err := store.Put(key, p.c); err != nil {
			undoAll(ops)()
			return 0, nil, fmt.Errorf("%w: %v", ErrStorage, err)
		}
		ops = append(ops, func() { store.Del(key) })
	}
	return fee, undoAll(ops), nil
}

// checkRefs, bir kaydın başvurduğu fikirlerin zincirde var olduğunu (ve kendine başvurmadığını) denetler.
// Başvuru bir film/dizi/derleme/atıf bağıdır; başvurulan fikrin sahibi olmak gerekmez.
func (s *State) checkRefs(r *Record, self Hash) error {
	for _, ref := range r.Refs {
		if ref == self {
			return errors.New("fikir kendine başvuramaz")
		}
		if _, ok := s.fikirler[ref]; !ok {
			return errors.New("başvurulan fikir zincirde yok")
		}
	}
	return nil
}

func (s *State) checkReveal(r *Record, cur *FikirInfo) error {
	c := r.Content()
	var k, salt [32]byte
	copy(k[:], c[:32])
	copy(salt[:], c[32:64])
	text := c[64:]
	if !validText(text) || len(text) == 0 {
		return errors.New("REVEAL: metin geçersiz")
	}
	if Commitment(salt, text) != cur.ContentHash {
		return errors.New("REVEAL: taahhüt uyuşmuyor")
	}
	ct, ok := s.Content.Get(ContentKey(cur.ContentTx, cur.ContentOut))
	if !ok {
		return errors.New("REVEAL: şifreli içerik bulunamadı")
	}
	_, got, err := OpenContent(k, ct, cur.ContentHash)
	if err != nil || !bytes.Equal(got, text) {
		return errors.New("REVEAL: anahtar şifreli içeriği açmıyor")
	}
	return nil
}

// ApplyCoinbase, blok ödülü işlemini uygular. Telif çıktısının değeri expect (= Subsidy + blok ücretleri), patent
// çıktısının değeri Subsidy(height) olmalıdır.
func (s *State) ApplyCoinbase(tx *Tx, expect uint64) (Undo, error) {
	if tx.Kind != KindCoinbase {
		return nil, errors.New("COINBASE bekleniyordu")
	}
	if err := tx.CheckStateless(); err != nil {
		return nil, err
	}
	if tx.Height != s.Height {
		return nil, errors.New("COINBASE yüksekliği blok yüksekliği olmalı")
	}
	want := [NumAssets]uint64{expect, PatentSubsidy(s.Height)}
	for a := range tx.Outputs {
		if tx.Outputs[a].Value != want[a] {
			return nil, fmt.Errorf("COINBASE varlık %d değeri %d, beklenen %d", a, tx.Outputs[a].Value, want[a])
		}
	}
	o := &tx.Outputs[0]
	if s.HardenFrom != 0 && s.Height >= s.HardenFrom && !ValidOwnerKey(o.Owner) {
		return nil, errors.New("COINBASE sahibi geçerli bir Ed25519 anahtarı değil")
	}
	id := tx.ID()
	var ops []func()
	for a := range tx.Outputs {
		o := &tx.Outputs[a]
		op := Outpoint{id, uint16(a)}
		s.put(op, Entry{Value: o.Value, Asset: o.Asset, Scheme: o.Scheme, Owner: o.Owner, Born: s.Height, Coinbase: true})
		ops = append(ops, func() { s.del(op) })
	}
	return undoAll(ops), nil
}

// bump, sayacı +1 yapar; uint64 tavanında doyar (taşma yok).
func bump(c uint64) uint64 {
	if c == ^uint64(0) {
		return c
	}
	return c + 1
}

// GenesisOutpoint, kurucu payı k. çıktısının konumudur: k = varlık·VestTranches + dilim (0 tabanlı).
func GenesisOutpoint(k int) Outpoint {
	return Outpoint{H(TagGen, []byte("premine"), be32(nil, uint32(k))), 0}
}

// applyGenesis, ağın kurucu payını her varlık için dört kilitli çıktı olarak yazar (Params.Founder sıfırsa pay yoktur).
func (s *State) applyGenesis(p *Params) {
	if p.Founder == ([32]byte{}) {
		return
	}
	for a := 0; a < NumAssets; a++ {
		total := uint64(FounderPremine)
		if a == int(AssetPatent) {
			total = PatentFounderPremine
		}
		part := total / VestTranches
		for k := 0; k < VestTranches; k++ {
			v := part
			if k == VestTranches-1 {
				v = total - part*(VestTranches-1)
			}
			s.put(GenesisOutpoint(a*VestTranches+k), Entry{Value: v, Asset: uint8(a), Owner: p.Founder, Lock: uint32(k+1) * VestInterval})
		}
	}
}

func zero(b []byte) bool { return bytes.Equal(b, make([]byte, len(b))) }
