package chain

import (
	"encoding/hex"
	"errors"
	"fmt"
)

// Kanıt paketinin zincir kısmı (spec §6.9). Bir fikir kaydını içeren işlemin, belirli bir blokta olduğunu ve
// o bloktan çıpa bloğuna kadar işlem gücüyle zincirlendiğini kanıtlar. Bitcoin zaman kaydı (OpenTimestamps) bu pakete
// backend tarafından eklenir; çıpa özeti = son başlığın ID'sidir (ProofResult.AnchorID).
const ProofFormat = "fkm-proof-1"

// MaxProofSpan, işlem bloğundan çıpa bloğuna en çok kaç blok ileri gidilebileceğini sınırlar (= çıpa aralığı).
const MaxProofSpan = AnchorInterval

type ChainProof struct {
	Format  string   `json:"format"`
	FikirID string   `json:"fikir_id"`
	Tx      string   `json:"tx"`      // işlemin ham baytları (hex)
	Height  uint32   `json:"height"`  // işlemin bloğu (Headers[0])
	Index   int      `json:"index"`   // işlemin bloktaki sırası
	Leaves  int      `json:"leaves"`  // bloktaki işlem sayısı
	Path    []string `json:"path"`    // Merkle denetim yolu (yapraktan köke)
	Headers []string `json:"headers"` // Height..Height+n başlıkları (92 bayt, hex); sonuncusu çıpa bloğudur
}

// ProofResult, doğrulanmış paketin söylediği şeydir.
type ProofResult struct {
	TxID      Hash
	FikirID   Hash
	Kind      uint8 // kayıt türü (RecNew, RecUpdate, RecKeep, RecReveal)
	Height    uint32
	BlockID   Hash   // işlemin bloğu
	AnchorH   uint32 // çıpa bloğunun yüksekliği
	AnchorID  Hash   // çıpa bloğunun kimliği: OpenTimestamps özeti
	BlockTime uint64 // işlemin bloğunun başlık zamanı (unix, madenci beyanı)
	Confirms  int    // işlemin bloğundan çıpaya kadar bağlı blok sayısı
}

// BuildProof, `fikirID` kaydını `height` bloğunda bulup `to` bloğuna kadar paketler (to ≥ height, to ≤ uç, to-height ≤ MaxProofSpan).
func (c *Chain) BuildProof(fikirID Hash, height, to uint32) (*ChainProof, error) {
	if to < height || to-height > MaxProofSpan {
		return nil, fmt.Errorf("çıpa aralığı 0..%d olmalı", MaxProofSpan)
	}
	if to > c.Height() {
		return nil, errors.New("çıpa bloğu henüz yok")
	}
	b, err := c.BlockAt(height)
	if err != nil || b == nil {
		return nil, errors.New("blok yok")
	}
	idx := -1
	for i, t := range b.Txs {
		if _, ok := recordFor(t, fikirID); ok {
			if idx < 0 || t.Kind != KindCoinbase { // ilk eşleşme; ödül işlemi yerine normal işlem tercih edilir
				idx = i
			}
		}
	}
	if idx < 0 {
		return nil, errors.New("bu blokta bu fikri içeren işlem yok")
	}
	leaves := b.Leaves()
	p := &ChainProof{Format: ProofFormat, FikirID: fikirID.String(), Tx: hex.EncodeToString(b.Txs[idx].Marshal()),
		Height: height, Index: idx, Leaves: len(leaves)}
	for _, h := range MerkleProof(leaves, idx) {
		p.Path = append(p.Path, h.String())
	}
	for h := height; h <= to; h++ {
		hb, err := c.BlockAt(h)
		if err != nil || hb == nil {
			return nil, errors.New("başlık okunamadı")
		}
		p.Headers = append(p.Headers, hex.EncodeToString(hb.Header.Marshal()))
	}
	return p, nil
}

// recordFor, işlemin `fikirID` için taşıdığı kaydı bulur (NEW: kimlik türetilir; diğerleri: kayıttaki kimlik).
func recordFor(t *Tx, fikirID Hash) (*Record, bool) {
	txid := t.ID()
	for i := range t.Outputs {
		r := &t.Outputs[i].Rec
		switch r.Kind {
		case RecNew:
			if DeriveFikirID(txid, uint16(i)) == fikirID {
				return r, true
			}
		case RecKeep, RecUpdate, RecReveal:
			if r.FikirID == fikirID {
				return r, true
			}
		}
	}
	return nil, false
}

func parseHex32(s string) (h Hash, err error) {
	b, e := hex.DecodeString(s)
	if e != nil || len(b) != 32 {
		return h, errors.New("32 bayt hex bekleniyor")
	}
	copy(h[:], b)
	return
}

// VerifyProof, paketi bağımsız olarak doğrular: Merkle yolu, başlık zinciri (bağlantı + Argon2id PoW), işlemin fikri
// taşıması. Düğüme güvenmez. Her başlığın hedefi ağ parametrelerindeki en kolay hedeften (genesis) kolay olamaz; böylece
// sahte paket kurmanın maliyeti en az gerçek ağın başlık başına işidir. Zorluk ayarının tam doğruluğu ve zincirin kimliği
// çıpa tarafından (Bitcoin zaman kaydıyla bağlanan blok kimliği) güvenceye alınır: sonuçtaki AnchorID gerçek zincirle
// karşılaştırılmadıkça paket tek başına "bu zincirde" demek değildir.
func VerifyProof(p *ChainProof, par *Params) (*ProofResult, error) {
	if p.Format != ProofFormat {
		return nil, errors.New("bilinmeyen kanıt biçimi")
	}
	if len(p.Headers) == 0 || len(p.Headers)-1 > MaxProofSpan {
		return nil, errors.New("başlık sayısı geçersiz")
	}
	fikirID, err := parseHex32(p.FikirID)
	if err != nil {
		return nil, fmt.Errorf("fikir kimliği: %w", err)
	}
	raw, err := hex.DecodeString(p.Tx)
	if err != nil {
		return nil, errors.New("işlem hex değil")
	}
	tx, err := UnmarshalTx(raw)
	if err != nil {
		return nil, fmt.Errorf("işlem: %w", err)
	}
	rec, ok := recordFor(tx, fikirID)
	if !ok {
		return nil, errors.New("işlem bu fikri içermiyor")
	}
	hs := make([]*Header, len(p.Headers))
	for i, s := range p.Headers {
		b, err := hex.DecodeString(s)
		if err != nil {
			return nil, errors.New("başlık hex değil")
		}
		if hs[i], err = UnmarshalHeader(b); err != nil {
			return nil, err
		}
		if hs[i].Height != p.Height+uint32(i) {
			return nil, fmt.Errorf("başlık %d yüksekliği uymuyor", i)
		}
		if i > 0 && hs[i].PrevID != hs[i-1].ID() {
			return nil, fmt.Errorf("başlık %d önceki başlığa bağlı değil", i)
		}
		if tg, err := CompactToBig(hs[i].Bits); err != nil || tg.Sign() <= 0 || tg.Cmp(par.MaxTarget()) > 0 {
			return nil, fmt.Errorf("başlık %d hedefi ağın en kolay hedefinden kolay", i)
		}
		if !hs[i].MeetsTarget() {
			return nil, fmt.Errorf("başlık %d işlem gücü hedefini sağlamıyor", i)
		}
	}
	path := make([]Hash, len(p.Path))
	for i, s := range p.Path {
		if path[i], err = parseHex32(s); err != nil {
			return nil, fmt.Errorf("yol: %w", err)
		}
	}
	if !VerifyMerkle(tx.Leaf(), p.Index, p.Leaves, path, hs[0].MerkleRoot) {
		return nil, errors.New("Merkle yolu blok köküne varmıyor")
	}
	last := hs[len(hs)-1]
	return &ProofResult{TxID: tx.ID(), FikirID: fikirID, Kind: rec.Kind, Height: p.Height, BlockID: hs[0].ID(),
		AnchorH: last.Height, AnchorID: last.ID(), BlockTime: hs[0].Time, Confirms: len(hs) - 1}, nil
}
