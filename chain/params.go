// Package chain, fikrimdir izinsiz PoW fikir varlık defterinin çekirdeğidir.
// Spesifikasyon: deploy/scale/V1.0/01_architecture.md §6 (tek kaynak). Bu paketteki sabitler spec §6.1 ile aynıdır;
// birini değiştiren diğerini aynı değişiklikte günceller ve test vektörlerini yeniler.
package chain

// Olay sürümü ve tipleri.
const (
	EventVersion = 1

	TypeMint     = 1
	TypeUpdate   = 2
	TypeTransfer = 3
	TypeReveal   = 4

	ModePublic  = 0
	ModePrivate = 1
)

// Boyutlar (bayt).
const (
	BodySize          = 317 // sabit olay gövdesi
	TrailerSize       = 72  // nonce(8) + sig(64)
	WrappedKeySize    = 104 // eph_pub(32) + nonce(24) + AEAD(K 32 + tag 16)
	MaxNoteBytes      = 512
	MaxTextBytes      = 16384
	PrivateOverhead   = 72 // nonce(24) + salt(32) + tag(16)
	MaxPublicContent  = MaxTextBytes
	MaxPrivateContent = MaxTextBytes + PrivateOverhead
	MinPrivateContent = 24 + 32 + 1 + 16
	MaxEventSize      = BodySize + MaxNoteBytes + MaxPrivateContent + TrailerSize
	MaxBlockBody      = 256 << 10 // 256 KiB (BTC'nin 1 MB'ından küçük; hafif node ve spam kısıtı)
	HeaderSize        = 92
)

// Ağ parametreleri (spec §6.1).
const (
	BlockTargetSeconds = 600
	RetargetInterval   = 144
	StallInterval      = 12 * BlockTargetSeconds
	MaxFutureSeconds   = 2 * 60 * 60
	MedianTimeSpan     = 11
	ConfirmFinal       = 6
	MaxReorgDepth      = 144 // node politikası: bundan derin reorg reddedilir (çıpa aralığı)
	AnchorInterval     = 144

	// Argon2id blok PoW parametreleri.
	PowTime    = 1
	PowMemKiB  = 16 * 1024
	PowThreads = 1
	PowSalt    = "fikrimdir-pow-v1" // 16 bayt
)

// Alan ayrımı etiketleri.
const (
	TagEvent  = "FKM-EVT-1"
	TagPow    = "FKM-POW-1"
	TagSig    = "FKM-SIG-1"
	TagCommit = "FKM-COMMIT-1"
	TagCT     = "FKM-CT-1"
	TagWrap   = "FKM-WRAP-1"
	TagImage  = "FKM-IMG-1"
	TagEmpty  = "FKM-EMPTY-1"
	TagGen    = "FKM-GEN-1"
)

// Network, imza alan ayrımına katılan ağ kimliğidir (replay koruması: testnet imzası mainnet'te geçmez).
// Düğüm başlangıçta ayarlar; varsayılan testnet.
var Network = [4]byte{'F', 'K', 'M', 'T'}

// EventBits, taşınan bayt sayısına ve zincirin uyarlanabilir ek bitine göre hashcash bit sayısını verir (spec §6.1, §6.12).
func EventBits(payloadLen, extra int) int {
	base := 22
	switch {
	case payloadLen <= 4096:
		base = 20
	case payloadLen <= 8192:
		base = 21
	}
	return base + extra
}

// ExtraBitsForFill, önceki 144 blok penceresinin ortalama doluluk oranından (0..1) ek hashcash bitini belirler.
func ExtraBitsForFill(fill float64) int {
	switch {
	case fill < 0.10:
		return 0
	case fill < 0.25:
		return 1
	case fill < 0.50:
		return 2
	case fill < 0.75:
		return 3
	default:
		return 4
	}
}
