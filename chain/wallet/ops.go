package wallet

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/tucibeyin/fikrimdir/chain"
)

const KeyCount = 20 // taranan türetilmiş anahtar sayısı

type Wallet struct {
	privs []ed25519.PrivateKey
	C     *Client
	Magic [5]byte // imza alan ayrımındaki ağ kimliği (Open anındaki UseMainnet ayarı)
	Fee   uint64  // sonraki işlemlere konan madenci ücreti (TELIF tanesi); 0 = hashcash ile ücretsiz
	Class uint8   // Mint için fikir sınıfı: chain.ClassEser (varsayılan) | chain.ClassBulus (patent harcı yakılır)
}

func Open(mnemonic string, c *Client) *Wallet {
	w := &Wallet{C: c, Magic: net}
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

func hexHash(s string) (h chain.Hash) { b, _ := hex.DecodeString(s); copy(h[:], b); return }

// Coin, cüzdanın bir çıktısıdır (hangi anahtarın sahibi olduğuyla).
type Coin struct {
	Out      chain.Outpoint
	Value    uint64
	Asset    uint8 // varlık (chain.AssetTelif / chain.AssetPatent)
	Key      int
	Born     uint32
	Coinbase bool
	Lock     uint32 // bu yükseklikten önce harcanamaz (0: kilitsiz)
	Fikir    *FikirView
}

// SpendableAt, çıktının nextHeight yüksekliğindeki bir işlemde para girdisi olarak harcanabilir olup olmadığını söyler
// (fikirsiz, olgun COINBASE, kurucu payı kilidi açılmış). Kurallar zincirinkiyle aynıdır (state.go).
func (c Coin) SpendableAt(nextHeight uint32) bool {
	if c.Fikir != nil || c.Value == 0 || nextHeight < c.Lock {
		return false
	}
	return !(c.Coinbase && nextHeight < c.Born+chain.CoinbaseMaturity)
}

// Coins, cüzdan anahtarlarının tüm harcanmamış çıktılarıdır. Dönen toplam yalnız TELIF bakiyesidir; patent çıktıları
// listede `Asset` alanıyla ayrılır (toplamı çağıran varlığa göre hesaplar).
func (w *Wallet) Coins() ([]Coin, uint64, error) {
	var out []Coin
	var total uint64
	for i := range w.privs {
		o, err := w.C.Owner(w.Pub(i))
		if err != nil {
			return nil, 0, err
		}
		total += o.Balance
		for _, v := range o.Outputs {
			out = append(out, Coin{Out: chain.Outpoint{Tx: hexHash(v.Tx), Idx: v.Idx}, Value: v.Value, Asset: v.Asset, Key: i, Born: v.Born, Coinbase: v.Coinbase, Lock: v.Lock, Fikir: v.Fikir})
		}
	}
	return out, total, nil
}

// Fikirler, cüzdandaki fikirlerdir.
func (w *Wallet) Fikirler() ([]Coin, error) {
	cs, _, err := w.Coins()
	if err != nil {
		return nil, err
	}
	var out []Coin
	for _, c := range cs {
		if c.Fikir != nil {
			out = append(out, c)
		}
	}
	return out, nil
}

// FindFikir, cüzdandaki fikrin çıktısını bulur.
func (w *Wallet) FindFikir(id chain.Hash) (Coin, error) {
	fikirler, err := w.Fikirler()
	if err != nil {
		return Coin{}, err
	}
	for _, c := range fikirler {
		if hexHash(c.Fikir.ID) == id {
			return c, nil
		}
	}
	return Coin{}, errors.New("bu fikir cüzdanda yok (sahibi değilsiniz)")
}

// spendable, harcanabilir (olgun, kilidi açılmış, fikirsiz) para çıktılarını büyükten küçüğe verir.
func (w *Wallet) spendable() ([]Coin, error) { return w.spendableAsset(chain.AssetTelif) }

// spendableAsset, verilen varlığın harcanabilir çıktılarını büyükten küçüğe verir.
func (w *Wallet) spendableAsset(asset uint8) ([]Coin, error) {
	st, err := w.C.Status()
	if err != nil {
		return nil, err
	}
	cs, _, err := w.Coins()
	if err != nil {
		return nil, err
	}
	var out []Coin
	for _, c := range cs {
		if c.Asset == asset && c.SpendableAt(st.Height+1) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	return out, nil
}

func (w *Wallet) selectCoins(need uint64) ([]Coin, error) {
	return w.selectAsset(chain.AssetTelif, need)
}

// selectAsset, verilen varlıkta en az need değerinde çıktı seçer.
func (w *Wallet) selectAsset(asset uint8, need uint64) ([]Coin, error) {
	cs, err := w.spendableAsset(asset)
	if err != nil {
		return nil, err
	}
	var sel []Coin
	var sum uint64
	for _, c := range cs {
		if sum >= need || len(sel) >= 100 {
			break
		}
		sel = append(sel, c)
		sum += c.Value
	}
	if sum < need {
		return nil, fmt.Errorf("bakiye yetersiz: %s %s gerekli, harcanabilir %s", FormatTelif(need), AssetName(asset), FormatTelif(sum))
	}
	return sel, nil
}

// build, ins'i harcayan, outs'u üreten işlemi kurar: ücret/değişim hesaplar, gerekirse hashcash çözer ve imzalar.
// ins'teki fikir çıktılarının fikirleri outs'ta devam etmelidir (kurallar zincirde denetlenir).
// extraFee: ins para çıktılarını da kapsıyorsa ücret için yeterli para olmalı (çağıran seçer).
func (w *Wallet) build(ins []Coin, outs []chain.Output, changeKey int, burn uint64) (*chain.Tx, error) {
	if len(ins) > chain.MaxInputs {
		return nil, fmt.Errorf("işlem %d girdi gerektiriyor (en çok %d): tutarı parçalara bölerek gönderin", len(ins), chain.MaxInputs)
	}
	tx := &chain.Tx{Kind: chain.KindNormal, Outputs: append([]chain.Output(nil), outs...)}
	var inA, outA [chain.NumAssets]uint64
	for _, c := range ins {
		tx.Inputs = append(tx.Inputs, chain.Input{Prev: c.Out})
		inA[c.Asset] += c.Value
	}
	for _, o := range outs {
		outA[o.Asset] += o.Value
	}
	for a := range inA {
		need := outA[a]
		if a == int(chain.AssetPatent) {
			need += burn
		}
		if inA[a] < need {
			return nil, errors.New("çıktılar girdilerden büyük")
		}
	}
	// telif dışındaki varlıklarda ücret yoktur: fazlası para üstü olarak aynı varlıkta geri döner
	for a := chain.AssetTelif + 1; a < chain.NumAssets; a++ {
		b := uint64(0)
		if a == chain.AssetPatent {
			b = burn
		}
		if ch := inA[a] - outA[a] - b; ch > 0 {
			tx.Outputs = append(tx.Outputs, chain.Output{Value: ch, Asset: a, Owner: w.Pub(changeKey)})
		}
	}
	in, out := inA[chain.AssetTelif], outA[chain.AssetTelif]
	tx.Outputs = append(tx.Outputs, chain.Output{Value: 1, Owner: w.Pub(changeKey)}) // değişim yer tutucusu
	tx.Sigs = make([][64]byte, len(ins))
	fee := uint64(0)
	if w.Fee > 0 {
		fee = w.Fee
		if m := chain.MinFee(tx.Size()); fee < m {
			fee = m
		}
	}
	if in < out+fee {
		return nil, fmt.Errorf("ücret için bakiye yetersiz (gerekli: %s TELIF)", FormatTelif(out+fee))
	}
	change := in - out - fee
	if change == 0 {
		tx.Outputs = tx.Outputs[:len(tx.Outputs)-1]
		if w.Fee > 0 && fee < chain.MinFee(tx.Size()) {
			fee = chain.MinFee(tx.Size())
			if in < out+fee {
				return nil, errors.New("ücret için bakiye yetersiz")
			}
		}
	} else {
		tx.Outputs[len(tx.Outputs)-1].Value = change
	}
	tx.Invalidate()
	if sz := tx.Size(); fee < chain.MinFee(sz) { // ücret hashcash yerine geçmiyor: iş çöz
		if sz > chain.HashcashMaxSize { // hashcash bu boyutta kabul edilmez: boşuna madencilik yapma, ücret iste
			return nil, fmt.Errorf("işlem %d KiB: %d KiB üstü işlemde ücretsiz (hashcash) yazılamaz, -fee ile en az %s TELIF ücret verin",
				sz/1024, chain.HashcashMaxSize/1024, FormatTelif(chain.MinFee(sz)))
		}
		extra := 0
		if burn == 0 { // buluş kaydı (patent yakar) ek hashcash'ten muaf: taban iş yeter
			extra = w.freeExtra()
		}
		tx.MineExtra(extra)
	}
	for i, c := range ins {
		tx.SignInput(i, w.privs[c.Key], w.Magic)
	}
	return tx, nil
}

// newRecord, yeni içerik kaydını (NEW veya UPDATE) kurar; PRIVATE'ta içeriği ve görseli sahibin anahtarıyla şifreler.
func newRecord(kind uint8, fikirID chain.Hash, owner [32]byte, private bool, note, text string, image, audio []byte, refs []chain.Hash) (chain.Record, error) {
	if len(note) > chain.MaxNoteBytes {
		return chain.Record{}, errors.New("not 512 bayttan uzun")
	}
	if len(text) == 0 || len(text) > chain.MaxTextBytes {
		return chain.Record{}, fmt.Errorf("metin 1..%d bayt olmalı (≈ bir A4)", chain.MaxTextBytes)
	}
	r := chain.Record{Kind: kind, FikirID: fikirID, NoteLen: uint16(len(note)), Refs: refs}
	if err := CheckAudio(audio); err != nil {
		return chain.Record{}, err
	}
	if err := CheckVisual(image); err != nil {
		return chain.Record{}, err
	}
	var content, img, aud []byte
	if !private {
		r.Mode = chain.ModePublic
		content = []byte(text)
		r.ContentHash = chain.SHA256(content)
		img, aud = image, audio
	} else {
		r.Mode = chain.ModePrivate
		k, salt := chain.NewKey(), chain.NewKey()
		var err error
		if content, r.ContentHash, err = chain.SealContent(k, salt, []byte(text)); err != nil {
			return r, err
		}
		if r.Wrapped, err = chain.WrapKey(k, owner); err != nil {
			return r, err
		}
		if len(image) > 0 {
			if img, err = chain.SealImage(k, image); err != nil {
				return r, err
			}
		}
		if len(audio) > 0 {
			if aud, err = chain.SealAudio(k, audio); err != nil {
				return r, err
			}
		}
	}
	if len(img) > chain.MaxImageBytes {
		return r, fmt.Errorf("görsel (şifrelenmiş hali dahil) %d bayttan büyük olamaz", chain.MaxImageBytes)
	}
	if len(aud) > chain.MaxAudioBytes {
		return r, fmt.Errorf("ses (şifrelenmiş hali dahil) %d bayttan büyük olamaz", chain.MaxAudioBytes)
	}
	r.ContentLen, r.ImageLen, r.AudioLen = uint32(len(content)), uint32(len(img)), uint32(len(aud))
	r.Payload = append(append(append(append([]byte(nil), note...), content...), img...), aud...)
	return r, nil
}

// Mint, yeni fikir yazar. Ücret verilmediyse (Fee=0) girdisiz işlem + hashcash kullanılır (TELIF gerekmez).
func (w *Wallet) Mint(key int, private bool, note, text string, image, audio []byte, refs []chain.Hash) (*chain.Tx, error) {
	if key < 0 || key >= len(w.privs) {
		return nil, errors.New("anahtar dizini sınır dışı")
	}
	rec, err := newRecord(chain.RecNew, chain.Hash{}, w.Pub(key), private, note, text, image, audio, refs)
	if err != nil {
		return nil, err
	}
	rec.Class = w.Class
	out := chain.Output{Owner: w.Pub(key), Rec: rec}
	if w.Class == chain.ClassBulus { // buluş: başvuru harcı olarak patent yakılır (serbest mint yok; girdi gerekir)
		ins, err := w.selectAsset(chain.AssetPatent, chain.PatentFilingFee)
		if err != nil {
			return nil, fmt.Errorf("buluş için %s PATENT başvuru harcı gerekli: %w", FormatTelif(chain.PatentFilingFee), err)
		}
		if w.Fee > 0 {
			more, err := w.selectCoins(w.Fee + 1)
			if err != nil {
				return nil, err
			}
			ins = append(ins, more...)
		}
		return w.build(ins, []chain.Output{out}, key, chain.PatentFilingFee)
	}
	if w.Fee == 0 {
		if sz := (&chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{out}}).Size() + 8 + 64; sz > chain.HashcashMaxSize {
			return nil, fmt.Errorf("işlem %d KiB: %d KiB üstü işlemde ücretsiz (hashcash) yazılamaz, -fee ile TELIF ücreti verin (≥ %s TELIF)",
				sz/1024, chain.HashcashMaxSize/1024, FormatTelif(chain.MinFee(sz)))
		}
		tx := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{out}}
		tx.Sigs = make([][64]byte, 1)
		tx.MineExtra(w.freeExtra())
		tx.SignInput(0, w.privs[key], w.Magic)
		return tx, nil
	}
	ins, err := w.selectCoins(w.Fee + 1)
	if err != nil {
		return nil, err
	}
	return w.build(ins, []chain.Output{out}, key, 0)
}

// fikirTx, fikir çıktısını (ve ücret paraları gerekirse) girdi yapan işlemi kurar.
func (w *Wallet) fikirTx(c Coin, out chain.Output) (*chain.Tx, error) {
	ins := []Coin{c}
	out.Value, out.Asset = c.Value, c.Asset
	if w.Fee > 0 {
		more, err := w.selectCoins(w.Fee + 1)
		if err != nil {
			return nil, err
		}
		ins = append(ins, more...)
	}
	return w.build(ins, []chain.Output{out}, c.Key, 0)
}

// secretKey, güncel sahibin K anahtarını (PRIVATE) çıktıdaki sarılı anahtardan açar.
func (w *Wallet) secretKey(c Coin) ([32]byte, error) {
	var k [32]byte
	if c.Fikir.Mode != chain.ModePrivate {
		return k, errors.New("fikir PUBLIC")
	}
	wb, _ := hex.DecodeString(c.Fikir.Wrapped)
	var wk [chain.WrappedKeySize]byte
	copy(wk[:], wb)
	return chain.UnwrapKey(wk, w.privs[c.Key])
}

// Transfer, fikri (değeriyle birlikte) to adresine devreder; PRIVATE'ta anahtar alıcı için sarılır.
func (w *Wallet) Transfer(c Coin, to [32]byte) (*chain.Tx, error) {
	rec := chain.Record{Kind: chain.RecKeep, FikirID: hexHash(c.Fikir.ID)}
	if c.Fikir.Mode == chain.ModePrivate {
		k, err := w.secretKey(c)
		if err != nil {
			return nil, err
		}
		if rec.Wrapped, err = chain.WrapKey(k, to); err != nil {
			return nil, err
		}
	}
	return w.fikirTx(c, chain.Output{Owner: to, Rec: rec})
}

// Reveal, PRIVATE fikrin anahtarını ve metnini herkese açar (geri alınamaz).
func (w *Wallet) Reveal(c Coin) (*chain.Tx, error) {
	if c.Fikir.Mode != chain.ModePrivate || c.Fikir.Revealed {
		return nil, errors.New("yalnızca açıklanmamış PRIVATE fikir açıklanabilir")
	}
	k, err := w.secretKey(c)
	if err != nil {
		return nil, err
	}
	cv, err := w.C.Content(hexHash(c.Fikir.ID))
	if err != nil {
		return nil, err
	}
	ct, _ := hex.DecodeString(cv.Content)
	salt, text, err := chain.OpenContent(k, ct, hexHash(cv.ContentHash))
	if err != nil {
		return nil, err
	}
	content := append(append(append([]byte(nil), k[:]...), salt[:]...), text...)
	rec := chain.Record{Kind: chain.RecReveal, FikirID: hexHash(c.Fikir.ID), ContentLen: uint32(len(content)), Payload: content}
	return w.fikirTx(c, chain.Output{Owner: w.Pub(c.Key), Rec: rec})
}

// Pay, amount tane TELIF'i to adresine gönderir.
func (w *Wallet) Pay(to [32]byte, amount uint64) (*chain.Tx, error) {
	if amount == 0 {
		return nil, errors.New("tutar 0 olamaz")
	}
	ins, err := w.selectCoins(amount + w.Fee)
	if err != nil {
		return nil, err
	}
	return w.build(ins, []chain.Output{{Value: amount, Owner: to}}, ins[0].Key, 0)
}

// PayAsset, amount tane patent (ya da verilen telif dışı varlığı) to adresine gönderir; ücret (varsa) telif girdisinden ödenir.
func (w *Wallet) PayAsset(asset uint8, to [32]byte, amount uint64) (*chain.Tx, error) {
	if asset == chain.AssetTelif {
		return w.Pay(to, amount)
	}
	if amount == 0 {
		return nil, errors.New("tutar 0 olamaz")
	}
	ins, err := w.selectAsset(asset, amount)
	if err != nil {
		return nil, err
	}
	if w.Fee > 0 {
		more, err := w.selectCoins(w.Fee + 1)
		if err != nil {
			return nil, err
		}
		ins = append(ins, more...)
	}
	return w.build(ins, []chain.Output{{Value: amount, Asset: asset, Owner: to}}, ins[0].Key, 0)
}

// AssetName, varlığın borsa sembolüdür.
func AssetName(a uint8) string {
	if a == chain.AssetPatent {
		return "PATENT"
	}
	return "TELIF"
}

// Shown, bir fikrin okunabilir hali.
type Shown struct {
	Note, Text string
	Image      []byte
	Audio      []byte
	Refs       []string
	Mode       uint8
	Revealed   bool
}

// contentKey, PRIVATE içeriğin anahtarıdır: açıklanmışsa herkese açık REVEAL anahtarı, değilse yalnız sahibin sarılı anahtarı.
func (w *Wallet) contentKey(id chain.Hash, cv ContentView) (k [32]byte, err error) {
	if cv.Revealed && cv.RevealKey != "" {
		b, e := hex.DecodeString(cv.RevealKey)
		if e != nil || len(b) != 32 {
			return k, errors.New("açıklama anahtarı bozuk")
		}
		copy(k[:], b)
		return k, nil
	}
	c, e := w.FindFikir(id)
	if e != nil {
		return k, errors.New("PRIVATE fikir yalnızca sahibi tarafından okunabilir (açıklanmadıysa)")
	}
	return w.secretKey(c)
}

// Show, fikri herkes için (PUBLIC/açıklanmış) veya sahibi için (PRIVATE) okur. Sahip değilseniz PRIVATE açılamaz.
func (w *Wallet) Show(id chain.Hash) (*Shown, error) {
	cv, err := w.C.Content(id)
	if err != nil {
		return nil, err
	}
	note, _ := hex.DecodeString(cv.Note)
	content, _ := hex.DecodeString(cv.Content)
	var img, aud []byte
	if cv.ImageBytes > 0 {
		if img, err = w.C.Image(id); err != nil {
			return nil, err
		}
	}
	if cv.AudioBytes > 0 {
		if aud, err = w.C.Audio(id); err != nil {
			return nil, err
		}
	}
	s := &Shown{Note: string(note), Mode: cv.Mode, Revealed: cv.Revealed, Refs: cv.Refs}
	if cv.Mode == chain.ModePublic {
		s.Text, s.Image, s.Audio = string(content), img, aud
		return s, nil
	}
	k, err := w.contentKey(id, cv)
	if err != nil {
		return nil, err
	}
	_, text, err := chain.OpenContent(k, content, hexHash(cv.ContentHash))
	if err != nil {
		return nil, err
	}
	s.Text = string(text)
	if len(img) > 0 {
		if s.Image, err = chain.OpenImage(k, img); err != nil {
			return nil, err
		}
	}
	if len(aud) > 0 {
		if s.Audio, err = chain.OpenAudio(k, aud); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// FormatTelif, tane cinsinden tutarı "12.50000000" biçiminde yazar.
func FormatTelif(n uint64) string {
	return fmt.Sprintf("%d.%08d", n/chain.CoinUnit, n%chain.CoinUnit)
}

// ParseTelif, "12.5" gibi ondalık yazımı tane'ye çevirir (en çok 8 ondalık).
func ParseTelif(s string) (uint64, error) {
	whole, frac, _ := strings.Cut(strings.TrimSpace(s), ".")
	if whole == "" && frac == "" || len(frac) > 8 {
		return 0, errors.New("geçersiz tutar")
	}
	frac += strings.Repeat("0", 8-len(frac))
	if whole == "" {
		whole = "0"
	}
	wv, err1 := strconv.ParseUint(whole, 10, 64)
	f, err2 := strconv.ParseUint(frac, 10, 64)
	if err1 != nil || err2 != nil || wv > chain.MaxMoney/chain.CoinUnit {
		return 0, errors.New("geçersiz tutar")
	}
	return wv*chain.CoinUnit + f, nil
}

// freeExtra, düğümden ücretsiz işlem için istenen ek hashcash bitini okur (okunamazsa 0: eski kural).
func (w *Wallet) freeExtra() int {
	if w.C == nil {
		return 0
	}
	st, err := w.C.Status()
	if err != nil {
		return 0
	}
	if st.FreeBitsExtra < 0 { // güvenilmeyen RPC: sınırla (sonsuz döngü ya da geçersiz işlem üretmesin)
		return 0
	}
	if st.FreeBitsExtra > chain.AdaptiveMaxExtra {
		return chain.AdaptiveMaxExtra
	}
	return st.FreeBitsExtra
}
