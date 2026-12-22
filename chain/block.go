package chain

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math/big"

	"golang.org/x/crypto/argon2"
)

// Header, 92 baytlık blok başlığıdır (spec §6.4).
type Header struct {
	Version    uint32
	Height     uint32
	PrevID     Hash
	MerkleRoot Hash
	Time       uint64
	Bits       uint32
	Nonce      uint64
}

func (h *Header) Marshal() []byte {
	b := make([]byte, 0, HeaderSize)
	b = binary.BigEndian.AppendUint32(b, h.Version)
	b = binary.BigEndian.AppendUint32(b, h.Height)
	b = append(b, h.PrevID[:]...)
	b = append(b, h.MerkleRoot[:]...)
	b = binary.BigEndian.AppendUint64(b, h.Time)
	b = binary.BigEndian.AppendUint32(b, h.Bits)
	b = binary.BigEndian.AppendUint64(b, h.Nonce)
	return b
}

func UnmarshalHeader(b []byte) (*Header, error) {
	if len(b) != HeaderSize {
		return nil, errors.New("başlık uzunluğu 92 olmalı")
	}
	h := &Header{}
	h.Version = binary.BigEndian.Uint32(b[0:])
	h.Height = binary.BigEndian.Uint32(b[4:])
	copy(h.PrevID[:], b[8:40])
	copy(h.MerkleRoot[:], b[40:72])
	h.Time = binary.BigEndian.Uint64(b[72:])
	h.Bits = binary.BigEndian.Uint32(b[80:])
	h.Nonce = binary.BigEndian.Uint64(b[84:])
	return h, nil
}

// ID = SHA-256(başlık). PoW'dan bağımsız ucuz kimliktir.
func (h *Header) ID() Hash { return SHA256(h.Marshal()) }

// PowHash = Argon2id(başlık, tuz, t=1, m=16 MiB, p=1)
func (h *Header) PowHash() Hash {
	out := argon2.IDKey(h.Marshal(), []byte(PowSalt), PowTime, PowMemKiB, PowThreads, 32)
	var r Hash
	copy(r[:], out)
	return r
}

// CompactToBig, Bitcoin nBits biçimini hedefe çevirir. Negatif, sıfır veya 256 bit taşan değerler reddedilir.
func CompactToBig(c uint32) (*big.Int, error) {
	exp := c >> 24
	mant := c & 0x007fffff
	if c&0x00800000 != 0 || mant == 0 {
		return nil, errors.New("geçersiz bits")
	}
	if exp > 32 {
		return nil, errors.New("bits 256 biti aşıyor")
	}
	n := new(big.Int)
	if exp <= 3 {
		n.SetUint64(uint64(mant >> (8 * (3 - exp))))
	} else {
		n.SetUint64(uint64(mant))
		n.Lsh(n, uint(8*(exp-3)))
	}
	if n.Sign() == 0 || n.BitLen() > 256 {
		return nil, errors.New("hedef aralık dışı")
	}
	return n, nil
}

// BigToCompact, hedefi nBits biçimine çevirir (düşük bitler atılır).
func BigToCompact(n *big.Int) uint32 {
	if n.Sign() <= 0 {
		return 0
	}
	size := uint32((n.BitLen() + 7) / 8)
	var c uint32
	if size <= 3 {
		c = uint32(n.Uint64()) << (8 * (3 - size))
	} else {
		c = uint32(new(big.Int).Rsh(n, uint(8*(size-3))).Uint64())
	}
	if c&0x00800000 != 0 {
		c >>= 8
		size++
	}
	return c | size<<24
}

var two256 = new(big.Int).Lsh(big.NewInt(1), 256)

// Work, hedefe karşılık gelen beklenen hash sayısıdır: 2^256/(hedef+1).
func Work(target *big.Int) *big.Int {
	return new(big.Int).Div(two256, new(big.Int).Add(target, big.NewInt(1)))
}

// MeetsTarget, Argon2id PoW'un hedefi sağladığını söyler. (Pahalı: ≈ tens of ms)
func (h *Header) MeetsTarget() bool {
	t, err := CompactToBig(h.Bits)
	if err != nil {
		return false
	}
	p := h.PowHash()
	return new(big.Int).SetBytes(p[:]).Cmp(t) <= 0
}

// MineHeader, nonce arar (tek iş parçacığı). stop true dönerse vazgeçer.
func MineHeader(h *Header, stop func() bool) bool { return MineHeaderStride(h, 0, 1, stop) }

// MineHeaderStride, nonce'ları start, start+step, ... sırasıyla dener; çok çekirdekte her işçiye ayrı start verilir.
func MineHeaderStride(h *Header, start, step uint64, stop func() bool) bool {
	t, err := CompactToBig(h.Bits)
	if err != nil {
		return false
	}
	i := uint64(0)
	for n := start; ; n += step {
		i++
		if stop != nil && i%16 == 0 && stop() {
			return false
		}
		h.Nonce = n
		p := h.PowHash()
		if new(big.Int).SetBytes(p[:]).Cmp(t) <= 0 {
			return true
		}
	}
}

// Block = başlık + işlemler (ilki COINBASE; genesis hariç).
type Block struct {
	Header Header
	Txs    []*Tx
}

func (b *Block) BodySize() int {
	n := 0
	for _, t := range b.Txs {
		n += t.Size()
	}
	return n
}

func (b *Block) Leaves() []Hash {
	l := make([]Hash, len(b.Txs))
	for i, t := range b.Txs {
		l[i] = t.Leaf()
	}
	return l
}

func (b *Block) Marshal() []byte {
	out := b.Header.Marshal()
	out = binary.BigEndian.AppendUint32(out, uint32(len(b.Txs)))
	for _, t := range b.Txs {
		out = append(out, t.Marshal()...)
	}
	return out
}

func UnmarshalBlock(raw []byte) (*Block, error) {
	if len(raw) < HeaderSize+4 {
		return nil, errors.New("blok çok kısa")
	}
	h, err := UnmarshalHeader(raw[:HeaderSize])
	if err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(raw[HeaderSize:])
	rest := raw[HeaderSize+4:]
	if len(rest) > MaxBlockBody {
		return nil, errors.New("blok gövdesi sınırı aşıyor")
	}
	b := &Block{Header: *h}
	for i := uint32(0); i < n; i++ {
		t, used, err := ParseTx(rest)
		if err != nil {
			return nil, err
		}
		b.Txs = append(b.Txs, t)
		rest = rest[used:]
	}
	if len(rest) != 0 {
		return nil, errors.New("blok sonunda fazla bayt")
	}
	return b, nil
}

// ---- Parametreler, genesis ve zorluk ----

// Params, ağa özgü sabitlerdir.
type Params struct {
	Magic            [5]byte
	GenesisBits      uint32 // aynı zamanda en kolay hedef (MaxTarget)
	GenesisTime      uint64
	GenesisMessage   string // ≤ 256 bayt
	GenesisBTCHeight uint32
	GenesisBTCHash   Hash
	Founder          [32]byte // kurucu payının sahibi (sıfır: pay yok); genesis özetine girer
	StallFixHeight   uint32   // durma kuralı v2'nin başladığı yükseklik (genesis özetine girmez; 0: baştan v2)
	UpdateOffHeight  uint32   // UPDATE kaydının kapandığı ilk yükseklik (genesis özetine girmez; 0: UPDATE hiç kapanmaz)
	HardenHeight     uint32   // sertleştirme çatalının ilk yüksekliği (genesis özetine girmez; 0: hiç; ≥2 olmalı)
	AdaptiveHeight   uint32   // uyarlanabilir ücretsiz işlem hashcash'inin ilk yüksekliği (genesis özetine girmez; 0: hiç)
}

// hardened, bu yükseklikteki blokta sertleştirme kurallarının (ASERT, ücretsiz işlem kotası, sahip anahtarı denetimi)
// geçerli olup olmadığını söyler.
func (p *Params) hardened(height uint32) bool { return p.HardenHeight != 0 && height >= p.HardenHeight }

// adaptive, bu yükseklikteki blokta uyarlanabilir hashcash kuralının geçerli olup olmadığını söyler.
func (p *Params) adaptive(height uint32) bool {
	return p.AdaptiveHeight != 0 && height >= p.AdaptiveHeight
}

// stallFixed, bu yükseklikteki blokta durma kuralının düzeltilmiş (v2) halinin geçerli olup olmadığını söyler.
// v1: kolaylaştırılmış hedef sonraki bloklara taşınırdı ve aralık MaxFutureSeconds'a eşitti (madenci zaman damgasıyla
// zorluğu kademe kademe düşürebilirdi). v2: kolaylaşma yalnız o bloğa uygulanır, taban hedef korunur, aralık daha uzundur.
func (p *Params) stallFixed(height uint32) bool { return height >= p.StallFixHeight }

// TestParams, hızlı testler için en kolay hedefli ağdır.
func TestParams() *Params {
	return &Params{Magic: [5]byte{'f', 't', 'e', 's', 't'}, GenesisBits: 0x207fffff, GenesisTime: 1_700_000_000,
		GenesisMessage: "fikrimdir test", GenesisBTCHeight: 0}
}

func (p *Params) MaxTarget() *big.Int { t, _ := CompactToBig(p.GenesisBits); return t }

func (p *Params) Genesis() *Block {
	h := Header{Version: 1, Height: 0, Time: p.GenesisTime, Bits: p.GenesisBits}
	var hb [4]byte
	binary.BigEndian.PutUint32(hb[:], p.GenesisBTCHeight)
	h.MerkleRoot = H(TagGen, []byte(p.GenesisMessage), hb[:], p.GenesisBTCHash[:], p.Founder[:])
	return &Block{Header: h}
}

// RetargetBits, blok yüksekliği için beklenen bits'i verir (stall kuralı hariç).
// height%144==0 ise önceki 144 blok penceresinden hesaplanır: firstTime = (height-144) bloğunun zamanı, parentTime = (height-1) bloğunun zamanı.
func (p *Params) RetargetBits(height uint32, parentBits uint32, firstTime, parentTime uint64) uint32 {
	if height == 0 || height%RetargetInterval != 0 {
		return parentBits
	}
	expected := int64((RetargetInterval - 1) * BlockTargetSeconds) // 143 aralık
	actual := int64(parentTime) - int64(firstTime)
	if actual < expected/4 {
		actual = expected / 4
	}
	if actual > expected*4 {
		actual = expected * 4
	}
	old, err := CompactToBig(parentBits)
	if err != nil {
		return parentBits
	}
	nt := new(big.Int).Mul(old, big.NewInt(actual))
	nt.Div(nt, big.NewInt(expected))
	if max := p.MaxTarget(); nt.Cmp(max) > 0 {
		nt = max
	}
	if nt.Sign() == 0 {
		nt = big.NewInt(1)
	}
	return BigToCompact(nt)
}

// AsertBits, ASERT (aserti3-2d, Bitcoin Cash'in mutlak program tabanlı zorluk ayarı) ile bir sonraki bloğun hedefini verir:
//
//	hedef = çıpa_hedef · 2^((geçen_süre − 600·(blok_sayısı+1)) / yarım_ömür)
//
// Zorluk her blokta, ideal programa göre ne kadar önde ya da geride olunduğuna bakılarak değişir; hata birikmez
// (program mutlaktır) ve zaman damgası oyunları yalnız tek bloğu etkiler. Tamsayı/sabit nokta: 2^x kesri 3. derece
// polinomla (hata < %0,013), böylece tüm düğümlerde birebir aynı sonuç çıkar.
//
//	çıpaHedefBits  çıpa bloğun (HardenHeight−1) taban hedefi
//	çıpaYükseklik  çıpa bloğun yüksekliği; çıpaEbeveynZaman çıpanın ebeveyninin zamanı
//	ebeveynYükseklik, ebeveynZaman  yeni bloğun ebeveyni
func (p *Params) AsertBits(anchorBits uint32, anchorHeight uint32, anchorParentTime uint64, parentHeight uint32, parentTime uint64) uint32 {
	at, err := CompactToBig(anchorBits)
	if err != nil {
		return anchorBits
	}
	timeDelta := int64(parentTime) - int64(anchorParentTime)
	heightDelta := int64(parentHeight) - int64(anchorHeight)
	exponent := (timeDelta - BlockTargetSeconds*(heightDelta+1)) * 65536 / ASERTHalfLife
	shifts := exponent >> 16 // aşağı yuvarlayan aritmetik kaydırma
	frac := uint64(uint16(exponent))
	factor := 65536 + ((195766423245049*frac + 971821376*frac*frac + 5127*frac*frac*frac + (1 << 47)) >> 48)
	t := new(big.Int).Mul(at, new(big.Int).SetUint64(factor))
	shifts -= 16
	max := p.MaxTarget()
	switch {
	case shifts > 256:
		t = max
	case shifts >= 0:
		t.Lsh(t, uint(shifts))
	case shifts < -(256 + 64):
		t.SetInt64(1)
	default:
		t.Rsh(t, uint(-shifts))
	}
	if t.Cmp(max) > 0 {
		t = max
	}
	if t.Sign() == 0 {
		t.SetInt64(1)
	}
	return BigToCompact(t)
}

// StallBits, ebeveyn ile blok arası en az bir aralık (interval, sn) ise hedefi her tam aralık için 2 kat kolaylaştırır
// (genesis hedefini aşamaz).
func (p *Params) StallBits(expected uint32, interval, parentTime, t uint64) uint32 {
	if t <= parentTime {
		return expected
	}
	n := (t - parentTime) / interval
	if n == 0 {
		return expected
	}
	if n > 256 {
		n = 256
	}
	tg, err := CompactToBig(expected)
	if err != nil {
		return expected
	}
	tg.Lsh(tg, uint(n))
	if max := p.MaxTarget(); tg.Cmp(max) > 0 {
		tg = max
	}
	return BigToCompact(tg)
}

// MainnetParams, mainnet sabitleridir (değerler mainnet.go'dadır). GenesisTime == 0 iken Ready=false:
// düğüm mainnet'i başlatmayı reddeder. Lansmanda yalnızca mainnet.go değiştirilir (spec §6.5).
func MainnetParams() (*Params, bool) {
	t := new(big.Int).Div(two256, big.NewInt(mainnetHashesPerBlock))
	p := &Params{Magic: [5]byte{'f', 'i', 'k', 'i', 'r'}, GenesisBits: BigToCompact(t), GenesisTime: mainnetGenesisTime,
		GenesisMessage: mainnetGenesisMessage, GenesisBTCHeight: mainnetBTCHeight, StallFixHeight: MainnetStallFixHeight,
		UpdateOffHeight: MainnetUpdateOffHeight, HardenHeight: MainnetHardenHeight, AdaptiveHeight: MainnetAdaptiveHeight}
	if mainnetBTCHash != "" {
		b, err := hex.DecodeString(mainnetBTCHash)
		if err != nil || len(b) != 32 {
			return p, false
		}
		copy(p.GenesisBTCHash[:], b)
	}
	b, err := hex.DecodeString(mainnetFounder)
	if err != nil || len(b) != 32 {
		return p, false
	}
	copy(p.Founder[:], b)
	return p, mainnetGenesisTime != 0 && mainnetBTCHash != "" && mainnetGenesisMessage != ""
}
