package chain

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// BundleFormat, kanıt paketinin dış zarfıdır (spec §6.9): zincir kanıtı + Bitcoin zaman kaydı (OpenTimestamps).
const BundleFormat = "fkm-bundle-1"

type BundleAnchor struct {
	Height        uint32 `json:"height"`
	BlockID       string `json:"block_id"`
	Status        string `json:"status"` // pending | confirmed
	BitcoinHeight *int   `json:"bitcoin_height"`
	OTS           string `json:"ots"` // .ots dosyası (base64)
}

type Bundle struct {
	Format string        `json:"format"`
	Chain  ChainProof    `json:"chain"`
	Anchor *BundleAnchor `json:"anchor"` // henüz çıpa yoksa null
}

type BundleResult struct {
	*ProofResult
	Anchored      bool   // geçerli .ots paketin çıpa bloğunu damgalıyor
	AnchorStatus  string // pending | confirmed | "" (çıpa yok)
	BitcoinHeight int
}

// otsMagic, OpenTimestamps ayrıntılı zaman damgası dosyası başlığıdır.
var otsMagic = []byte("\x00OpenTimestamps\x00\x00Proof\x00\xbf\x89\xe2\xe8\x84\xe8\x92\x94")

// OTSDigest, .ots dosyasının damgaladığı SHA-256 özetini okur (sürüm 1, SHA-256 dosya özeti).
func OTSDigest(ots []byte) (Hash, error) {
	var h Hash
	if !bytes.HasPrefix(ots, otsMagic) || len(ots) < len(otsMagic)+2+32 {
		return h, errors.New("geçersiz .ots dosyası")
	}
	r := ots[len(otsMagic):]
	if r[0] != 0x01 || r[1] != 0x08 {
		return h, errors.New(".ots sürümü veya özet türü desteklenmiyor (SHA-256 bekleniyor)")
	}
	copy(h[:], r[2:34])
	return h, nil
}

// VerifyBundle, zincir kanıtını doğrular ve çıpayı bağlar: .ots'un özeti çıpa bloğunun kimliğine eşit olmalıdır.
// Bitcoin onayının kendisi bu paketin dışında `ots verify` ile (kendi Bitcoin düğümünüz veya gezginle) doğrulanır.
func VerifyBundle(b *Bundle, par *Params) (*BundleResult, error) {
	if b.Format != BundleFormat {
		return nil, errors.New("bilinmeyen paket biçimi")
	}
	pr, err := VerifyProof(&b.Chain, par)
	if err != nil {
		return nil, err
	}
	res := &BundleResult{ProofResult: pr}
	if b.Anchor == nil {
		return res, nil
	}
	a := b.Anchor
	id, err := parseHex32(a.BlockID)
	if err != nil {
		return nil, fmt.Errorf("çıpa blok kimliği: %w", err)
	}
	if a.Height != pr.AnchorH || id != pr.AnchorID {
		return nil, errors.New("çıpa, paketin son başlığıyla uyuşmuyor")
	}
	raw, err := base64.StdEncoding.DecodeString(a.OTS)
	if err != nil {
		return nil, errors.New(".ots base64 değil")
	}
	d, err := OTSDigest(raw)
	if err != nil {
		return nil, err
	}
	if d != id {
		return nil, errors.New(".ots başka bir özeti damgalıyor")
	}
	res.Anchored, res.AnchorStatus = true, a.Status
	if a.BitcoinHeight != nil {
		res.BitcoinHeight = *a.BitcoinHeight
	}
	return res, nil
}

// VerifyBundleJSON, ham JSON'u ayrıştırıp doğrular (CLI ve WASM ortak girişi).
func VerifyBundleJSON(raw []byte, par *Params) (*BundleResult, error) {
	var b Bundle
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil {
		return nil, fmt.Errorf("paket okunamadı: %w", err)
	}
	return VerifyBundle(&b, par)
}

// Summary, sonucu insan için tek metin yapar.
func (r *BundleResult) Summary() string {
	kinds := map[uint8]string{RecNew: "YENİ fikir", RecUpdate: "GÜNCELLEME", RecKeep: "KORUMA", RecReveal: "AÇIKLAMA"}
	s := fmt.Sprintf("GEÇERLİ zincir kanıtı\n  fikir:   %s\n  kayıt:   %s\n  işlem:   %s\n  blok:    #%d %s (başlık zamanı %d, madenci beyanı)\n  bağlı:   #%d çıpa bloğuna kadar %d blok, her başlıkta Argon2id PoW doğrulandı\n",
		r.FikirID, kinds[r.Kind], r.TxID, r.Height, r.BlockID, r.BlockTime, r.AnchorH, r.Confirms)
	switch {
	case !r.Anchored:
		s += "  çıpa:    YOK (bu paketin Bitcoin zaman kaydı henüz yok; çıpa her 144 blokta bir alınır, daha sonra yeniden indirin)\n"
	case r.AnchorStatus == "confirmed":
		s += fmt.Sprintf("  çıpa:    #%d (%s) damgası Bitcoin #%d içinde; doğrulamak için: ots verify\n", r.AnchorH, r.AnchorID, r.BitcoinHeight)
	default:
		s += fmt.Sprintf("  çıpa:    #%d (%s) damgası BEKLİYOR (Bitcoin onayı gelince indirilen paket güncellenir)\n", r.AnchorH, r.AnchorID)
	}
	return s
}
