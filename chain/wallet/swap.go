package wallet

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/tucibeyin/fikrimdir/chain"
)

// Atomik alışveriş (fikir ⇄ TELIF): tek işlemde hem fikir devri hem ödeme; ya ikisi olur ya hiçbiri.
// Akış: alıcı Bid verir → satıcı Accept ile kısmen imzalı işlemi kurar → alıcı Finish ile kendi girdilerini imzalar ve yayar.

type BidInput struct {
	Tx  string `json:"tx"`
	Idx uint16 `json:"idx"`
}

// Bid, alıcının teklifidir (özel anahtar içermez).
type Bid struct {
	Fikir  string     `json:"fikir"`
	Price  uint64     `json:"price"`
	Fee    uint64     `json:"fee"`
	Buyer  string     `json:"buyer"` // fkm1… adresi (fikir ve para değişimi buraya gelir)
	Inputs []BidInput `json:"inputs"`
}

// Offer, satıcının kısmen imzaladığı işlemdir.
type Offer struct {
	TxHex string `json:"tx"`
}

const swapFee = 2000 // tane; ≈ 2000 baytlık işlemin asgari ücreti (alıcı tarafından Bid'e konur)

// NewBid, key anahtarını alıcı adresi yapar ve fiyat+ücreti karşılayan paraları teklife koyar.
func (w *Wallet) NewBid(fikir chain.Hash, price uint64, key int) (*Bid, error) {
	if price == 0 {
		return nil, errors.New("fiyat 0 olamaz")
	}
	fee := w.Fee
	if fee < swapFee {
		fee = swapFee
	}
	if price > chain.MaxMoney || fee > chain.MaxMoney {
		return nil, errors.New("fiyat ya da ücret geçersiz (üst sınırı aşıyor)")
	}
	var coins []Coin
	all, err := w.spendableAsset(chain.AssetTelif)
	if err != nil {
		return nil, err
	}
	var sum uint64
	for _, c := range all {
		if c.Key != key {
			continue
		}
		coins = append(coins, c)
		sum += c.Value
		if sum >= price+fee || len(coins) >= 50 {
			break
		}
	}
	if sum < price+fee {
		return nil, fmt.Errorf("anahtar %d bakiyesi yetersiz: %s TELIF gerekli", key, FormatTelif(price+fee))
	}
	b := &Bid{Fikir: hex.EncodeToString(fikir[:]), Price: price, Fee: fee, Buyer: Address(w.Pub(key))}
	for _, c := range coins {
		b.Inputs = append(b.Inputs, BidInput{hex.EncodeToString(c.Out.Tx[:]), c.Out.Idx})
	}
	return b, nil
}

// Accept, satıcı tarafı: teklifi doğrular, işlemi kurar ve fikir girdisini imzalar.
func (w *Wallet) Accept(b *Bid) (*chain.Tx, error) {
	buyer, err := ParseAddress(b.Buyer)
	if err != nil {
		return nil, err
	}
	id := hexHash(b.Fikir)
	seller, err := w.FindFikir(id)
	if err != nil {
		return nil, err
	}
	bo, err := w.C.Owner(buyer)
	if err != nil {
		return nil, err
	}
	have := map[chain.Outpoint]uint64{}
	for _, o := range bo.Outputs {
		if o.Fikir == nil && o.Asset == chain.AssetTelif {
			have[chain.Outpoint{Tx: hexHash(o.Tx), Idx: o.Idx}] = o.Value
		}
	}
	tx := &chain.Tx{Kind: chain.KindNormal}
	tx.Inputs = append(tx.Inputs, chain.Input{Prev: seller.Out})
	var buyerIn uint64
	for _, in := range b.Inputs {
		op := chain.Outpoint{Tx: hexHash(in.Tx), Idx: in.Idx}
		v, ok := have[op]
		if !ok {
			return nil, errors.New("teklifteki girdi alıcıya ait değil veya harcanmış")
		}
		tx.Inputs = append(tx.Inputs, chain.Input{Prev: op})
		buyerIn += v
	}
	if err := checkBidAmounts(b); err != nil {
		return nil, err
	}
	if buyerIn < b.Price+b.Fee {
		return nil, errors.New("alıcının girdileri fiyat+ücreti karşılamıyor")
	}
	rec := chain.Record{Kind: chain.RecKeep, FikirID: id}
	if seller.Fikir.Mode == chain.ModePrivate {
		k, err := w.secretKey(seller)
		if err != nil {
			return nil, err
		}
		if rec.Wrapped, err = chain.WrapKey(k, buyer); err != nil {
			return nil, err
		}
	}
	tx.Outputs = []chain.Output{
		{Value: b.Price, Owner: w.Pub(seller.Key)},
		{Value: seller.Value, Asset: seller.Asset, Owner: buyer, Rec: rec},
	}
	if ch := buyerIn - b.Price - b.Fee; ch > 0 {
		tx.Outputs = append(tx.Outputs, chain.Output{Value: ch, Owner: buyer})
	}
	tx.Sigs = make([][64]byte, len(tx.Inputs))
	if b.Fee < chain.MinFee(tx.Size()) {
		return nil, fmt.Errorf("teklifin ücreti düşük: en az %d tane gerekli", chain.MinFee(tx.Size()))
	}
	tx.Invalidate()
	tx.SignInput(0, w.privs[seller.Key], w.Magic)
	return tx, nil
}

// Finish, alıcı tarafı: işlemi kendi teklifine göre denetler, kendi girdilerini imzalar. Yayımlamak çağıranındır.
func (w *Wallet) Finish(tx *chain.Tx, b *Bid) error {
	buyer, err := ParseAddress(b.Buyer)
	if err != nil {
		return err
	}
	bk := w.keyIndex(buyer)
	if bk < 0 {
		return errors.New("teklifteki alıcı adresi bu cüzdanın değil")
	}
	id := hexHash(b.Fikir)
	if len(tx.Inputs) != len(b.Inputs)+1 || len(tx.Sigs) != len(tx.Inputs) {
		return errors.New("işlemin girdileri teklife uymuyor")
	}
	for i, in := range b.Inputs {
		if tx.Inputs[i+1].Prev != (chain.Outpoint{Tx: hexHash(in.Tx), Idx: in.Idx}) {
			return errors.New("işlemde teklifte olmayan girdi var")
		}
	}
	iv, err := w.C.Fikir(id)
	if err != nil {
		return err
	}
	if tx.Inputs[0].Prev != (chain.Outpoint{Tx: hexHash(iv.Tx), Idx: iv.Idx}) {
		return errors.New("işlemin ilk girdisi fikrin güncel çıktısı değil")
	}
	if err := checkBidAmounts(b); err != nil {
		return err
	}
	if err := tx.CheckStateless(); err != nil {
		return fmt.Errorf("işlem biçimi geçersiz: %w", err)
	}
	owned, err := w.C.Owner(buyer)
	if err != nil {
		return err
	}
	vals := map[chain.Outpoint]uint64{}
	for _, o := range owned.Outputs {
		if o.Asset == chain.AssetTelif && o.Fikir == nil { // alıcı yalnız düz TELIF girdisi verebilir
			vals[chain.Outpoint{Tx: hexHash(o.Tx), Idx: o.Idx}] = o.Value
		}
	}
	var buyerIn uint64
	for _, in := range tx.Inputs[1:] {
		v, ok := vals[in.Prev]
		if !ok {
			return errors.New("alıcı girdisi cüzdanda yok ya da düz TELIF değil")
		}
		if buyerIn+v < buyerIn {
			return errors.New("alıcı girdi toplamı taşıyor")
		}
		buyerIn += v
	}
	keep, err := checkSwapAmounts(tx, id, buyer, b, iv.Asset, iv.Value, buyerIn)
	if err != nil {
		return err
	}
	if iv.Fikir != nil && iv.Fikir.Mode == chain.ModePrivate {
		if err := w.verifyHandoverKey(id, keep, bk); err != nil {
			return err
		}
	}
	for i := 1; i < len(tx.Inputs); i++ {
		tx.SignInput(i, w.privs[bk], w.Magic)
	}
	return nil
}

// verifyHandoverKey, PRIVATE devirde satıcının alıcı için sardığı anahtarın içeriği GERÇEKTEN açtığını imzadan önce
// doğrular (zincir yalnızca sarılı anahtarın sıfır olmadığına bakar; kötü niyetli satıcı çözülemez anahtar verebilir).
func (w *Wallet) verifyHandoverKey(id chain.Hash, keep *chain.Record, bk int) error {
	k, err := chain.UnwrapKey(keep.Wrapped, w.privs[bk])
	if err != nil {
		return fmt.Errorf("satıcının sardığı anahtar alıcıda açılmıyor: %w", err)
	}
	cv, err := w.C.Content(id)
	if err != nil {
		return err
	}
	ct, err := hex.DecodeString(cv.Content)
	if err != nil {
		return errors.New("içerik okunamadı")
	}
	if _, _, err := chain.OpenContent(k, ct, hexHash(cv.ContentHash)); err != nil {
		return fmt.Errorf("satıcının anahtarı fikrin içeriğini açmıyor: %w", err)
	}
	return nil
}

// checkBidAmounts, teklifteki fiyat ve ücretin toplamının uint64'te taşmamasını sağlar (taşma, "yeterli girdi" ve
// para üstü hesabını sessizce yanıltırdı). Zincir zaten MaxMoney üstünü reddeder; burada imzadan ÖNCE yakalanır.
func checkBidAmounts(b *Bid) error {
	if b.Price > chain.MaxMoney || b.Fee > chain.MaxMoney {
		return errors.New("teklifteki fiyat ya da ücret geçersiz (üst sınırı aşıyor)")
	}
	return nil
}

// checkSwapAmounts, satıcının kurduğu işlemin teklife uyup uymadığını VARLIK BAŞINA denetler (saf işlev, ağ yok):
// telif ve patent ayrı korunur, alıcı dışına yalnız fiyat kadar TELIF çıkar, fikir kaydı yalnız alıcıya giden KEEP çıktısındadır.
// Başarılıysa alıcıya giden KEEP kaydını verir.
func checkSwapAmounts(tx *chain.Tx, id chain.Hash, buyer [32]byte, b *Bid, fikirAsset uint8, fikirValue, buyerTelifIn uint64) (*chain.Record, error) {
	if fikirAsset >= chain.NumAssets {
		return nil, errors.New("fikir çıktısının varlığı bilinmiyor")
	}
	var inSum, outSum, others [chain.NumAssets]uint64
	inSum[fikirAsset] = fikirValue
	inSum[chain.AssetTelif] += buyerTelifIn
	var keep *chain.Record
	for _, o := range tx.Outputs {
		if o.Asset >= chain.NumAssets {
			return nil, errors.New("işlemde bilinmeyen varlık var")
		}
		outSum[o.Asset] += o.Value
		if o.Owner != buyer {
			others[o.Asset] += o.Value
		}
		isKeep := o.Rec.Kind == chain.RecKeep && o.Rec.FikirID == id && o.Owner == buyer
		if isKeep && keep == nil {
			rec := o.Rec
			keep = &rec
		} else if o.Rec.Kind != chain.RecNone {
			return nil, errors.New("işlem fikir kaydı taşıyan beklenmeyen bir çıktı içeriyor")
		}
	}
	switch {
	case keep == nil:
		return nil, errors.New("işlem fikri alıcıya vermiyor")
	case others[chain.AssetPatent] != 0:
		return nil, errors.New("işlem patent varlığını alıcı dışına yolluyor")
	case others[chain.AssetTelif] > b.Price:
		return nil, errors.New("işlem alıcı dışına fiyattan fazla ödeme yapıyor")
	case inSum[chain.AssetTelif] < outSum[chain.AssetTelif] || inSum[chain.AssetTelif]-outSum[chain.AssetTelif] > b.Fee:
		return nil, errors.New("işlemin ücreti teklifi aşıyor")
	case inSum[chain.AssetPatent] != outSum[chain.AssetPatent]:
		return nil, errors.New("patent varlığı korunmuyor")
	}
	return keep, nil
}
