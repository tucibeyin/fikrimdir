// Package chain, fikrimdir izinsiz PoW "fikrimdir" zincirinin çekirdeğidir (UTXO + fikir taşıyan çıktılar).
// Spesifikasyon: deploy/scale/V1.0/01_architecture.md §6 (tek kaynak). Bu paketteki sabitler spec ile aynıdır;
// birini değiştiren diğerini aynı değişiklikte günceller ve test vektörlerini yeniler.
package chain

import "math"

// İşlem sürümü ve türleri.
const (
	TxVersion = 4 // 4: fikir kaydında görselin yanında isteğe bağlı SES alanı

	KindNormal   = 1
	KindCoinbase = 2

	// Çıktı kayıt (fikir) türleri
	RecNone   = 0
	RecNew    = 1 // yeni fikir (fikir_id = H(tag, txid, idx))
	RecKeep   = 2 // fikir aynen devam eder (sahip değişebilir)
	RecUpdate = 3 // yeni içerik sürümü
	RecReveal = 4 // PRIVATE fikrin anahtarını ve metnini açıklar

	ModePublic  = 0
	ModePrivate = 1
)

// Boyutlar (bayt).
const (
	WrappedKeySize    = 104 // eph_pub(32) + nonce(24) + AEAD(K 32 + tag 16)
	MaxNoteBytes      = 512
	MaxTextBytes      = 10 * 1024 // ≈ tam dolu bir A4 (8 pt monospace, 0,5" kenar)
	PrivateOverhead   = 72        // nonce(24) + salt(32) + tag(16)
	MaxPublicContent  = MaxTextBytes
	MaxPrivateContent = MaxTextBytes + PrivateOverhead
	MinPrivateContent = 24 + 32 + 1 + 16
	MaxImageBytes     = 12 << 20 // görsel alanı: tek görüntü veya ≈1 dk 1080p AV1 klip (ham/şifreli blob); zincir içeriğine bakmaz
	MaxRefs           = 16       // bir fikrin başvurabileceği başka fikir sayısı (film/dizi/derleme/atıf)
	MaxCoinbaseMsg    = 256
	MaxInputs         = 128
	MaxOutputs        = 64
	MaxAudioBytes     = 1 << 20                                 // ≈1 dk kaliteli ses (Opus); zincir biçime bakmaz
	MaxTxSize         = MaxImageBytes + MaxAudioBytes + 96*1024 // tek işlem üst sınırı
	MaxBlockBody      = 16 << 20                                // 16 MiB (en büyük işlem + ödül işlemi sığar)
	HashcashMaxSize   = 64 * 1024                               // bundan büyük işlemde hashcash yetmez: ücret zorunlu
	HeaderSize        = 92
)

// TELIF coin birimi (spec §6.13). Tüm tutarlar en küçük birim ("tane") cinsindendir.
const (
	CoinUnit        = 100_000_000      // 1 TELIF
	InitialSubsidy  = 47500 * CoinUnit // ilk blok ödülü
	HalvingInterval = 210_000          // blok
	// TailSubsidy, kalıcı blok ödülüdür: yarılanan ödül bunun altına inecek olunca (9. yarılanma) sabit kalır ve
	// sonsuza kadar sürer. Arzın sabit bir üst sınırı yoktur; yıllık enflasyon sıfıra yaklaşır.
	TailSubsidy = 100 * CoinUnit
	// Kurucu payı: genesis'te 1,05 milyar, 4 eşit dilimde kilitli. Yarılanan ödüllerle çıkan toplam ≈ 19,95 milyar TELIF.
	FounderPremine = 1_050_000_000 * CoinUnit
	// Patent coini: telifin onda biri ölçeğinde (başlangıç ödülü, kuyruk ödülü ve kurucu payı); yarılanma aynı.
	PatentInitialSubsidy = InitialSubsidy / 10
	PatentTailSubsidy    = TailSubsidy / 10
	PatentFounderPremine = FounderPremine / 10
	// PatentFilingFee, buluş türü bir fikir yazmanın başvuru harcıdır: işlem başına her buluş fikri için yakılır (geri dönmez).
	PatentFilingFee = 1 * CoinUnit
	// PatentTermBlocks, buluş kaydının süre işaretidir: 20 yıl ≈ 20·52.560 blok. Yalnız işarettir, yasal koruma süresi değildir.
	PatentTermBlocks = 20 * 52_560
	VestTranches     = 4
	VestInterval     = 52_500        // blok; dilim k, k*VestInterval yüksekliğinde harcanabilir (≈ yılda bir)
	MaxMoney         = math.MaxInt64 // tek tutar ve işlem toplamı için gösterim sınırı (≈ 92 milyar TELIF); arz sınırı değildir
	CoinbaseMaturity = 100           // bloktan sonra harcanabilir
	MinFeeRate       = 1             // tane/bayt: bu ücret hashcash yerine geçer
)

// Subsidy, verilen yükseklikteki blok ödülüdür: her HalvingInterval blokta yarılanır, TailSubsidy'nin altına inmez
// (kuyruk emisyonu: madenci ödülü sonsuza kadar sürer).
func Subsidy(height uint32) uint64 {
	h := height / HalvingInterval
	if h >= 63 {
		return uint64(TailSubsidy)
	}
	return max(uint64(InitialSubsidy)>>h, uint64(TailSubsidy))
}

// PatentSubsidy, verilen yükseklikteki patent blok ödülüdür (telif gibi yarılanır, PatentTailSubsidy'nin altına inmez).
func PatentSubsidy(height uint32) uint64 {
	h := height / HalvingInterval
	if h >= 63 {
		return uint64(PatentTailSubsidy)
	}
	return max(uint64(PatentInitialSubsidy)>>h, uint64(PatentTailSubsidy))
}

// MainnetStallFixHeight, durma kuralı düzeltmesinin (v2) mainnet'te başladığı yüksekliktir. Mainnet genesis'i yenilendiğinden 0:
// v2 kuralı baştan geçerlidir (v1 yalnız testlerde kalır).
const MainnetStallFixHeight = 0

// MainnetUpdateOffHeight, UPDATE kaydının kapandığı ilk yüksekliktir ("bir kez yazılır, kalır"). Yeni genesis'ten beri 1:
// genesis'ten sonraki hiçbir blokta UPDATE içeren işlem geçerli değildir.
const MainnetUpdateOffHeight = 1

// MainnetHardenHeight, sertleştirme kurallarının mainnet'te başladığı ilk yüksekliktir (yeni genesis'ten beri en erken olan 2). Bu yükseklikten
// itibaren: (1) blok başına en çok MaxFreeTxsPerBlock ücretsiz (yalnız hashcash'li) işlem, (2) zorluk her blokta ASERT
// ile ayarlanır (144'lük pencere ve durma kuralı kalkar), (3) çıktı sahibi geçerli, küçük mertebesiz bir Ed25519
// anahtarı olmalıdır.
const MainnetHardenHeight = 2

// MainnetAdaptiveHeight, uyarlanabilir ücretsiz işlem hashcash'inin mainnet'te başladığı ilk yüksekliktir (dördüncü sert çatal).
// Bu yükseklikten itibaren hashcash ile (ücretsiz) giren işlemler, son AdaptiveWindow bloktaki ücretsiz işlem yoğunluğuna göre
// 0..AdaptiveMaxExtra bit ek iş ister (bkz. WorkExtra). Ücret ödeyen işlemler etkilenmez.
const MainnetAdaptiveHeight = 300

// Ağ parametreleri (spec §6.1).
const (
	BlockTargetSeconds = 600
	RetargetInterval   = 144
	StallInterval      = 12 * BlockTargetSeconds // v1 durma aralığı (yalnız StallFixHeight öncesi bloklar)
	StallIntervalV2    = 24 * BlockTargetSeconds // v2: MaxFutureSeconds'tan KESİN büyük (madenci zaman damgasıyla kolaylaştıramaz)
	MaxFutureSeconds   = 2 * 60 * 60
	MedianTimeSpan     = 11
	ConfirmFinal       = 6
	ASERTHalfLife      = 4 * 60 * 60 // sn: program gerisindeki her yarım ömür hedefi 2 kat kolaylaştırır (HardenHeight sonrası)
	MaxFreeTxsPerBlock = 32          // HardenHeight sonrası: blokta ücret ödemeyen (yalnız hashcash'li) en çok bu kadar işlem
	MaxReorgDepth      = 144         // node politikası: bundan derin reorg reddedilir (çıpa aralığı)
	AnchorInterval     = 144

	// Uyarlanabilir hashcash (AdaptiveHeight sonrası): pencere içindeki toplam ücretsiz işlem sayısı S için ek bit
	// = 0 (S ≤ AdaptiveFloor·pencere), aksi halde ceil((S − taban) / AdaptiveStep), en çok AdaptiveMaxExtra.
	AdaptiveWindow   = 144                // son bu kadar blok
	AdaptiveFloor    = 8 * AdaptiveWindow // blok başına ortalama 8 ücretsiz işleme kadar ek iş yok
	AdaptiveStep     = 288                // toplam bu kadar artış başına +1 bit (kota dolu: 32·144 = 4608 → +12)
	AdaptiveMaxExtra = 12

	// Argon2id blok PoW parametreleri.
	PowTime    = 1
	PowMemKiB  = 16 * 1024
	PowThreads = 1
	PowSalt    = "fikrimdir-pow-v1" // 16 bayt
)

// Alan ayrımı etiketleri.
const (
	TagTx      = "FKM-TX-1"
	TagPow     = "FKM-POW-1"
	TagSig     = "FKM-SIG-2"
	TagFikir   = "FKM-FIKIR-1"
	TagContent = "FKM-CKEY-1"
	TagCommit  = "FKM-COMMIT-1"
	TagCT      = "FKM-CT-1"
	TagWrap    = "FKM-WRAP-1"
	TagImage   = "FKM-IMG-1"
	TagAudio   = "FKM-AUD-1"
	TagEmpty   = "FKM-EMPTY-1"
	TagGen     = "FKM-GEN-1"
)

// TestnetMagic, test ağının kimliğidir (varsayılan). İmza alan ayrımına katılan ağ kimliği (replay koruması:
// testnet imzası mainnet'te geçmez) artık küresel değil, State.Magic ve cüzdanın ağ kimliği olarak açıkça taşınır.
var TestnetMagic = [5]byte{'f', 't', 'e', 's', 't'}

// TxBits, işlem boyutuna göre gereken hashcash bitidir (ücret ≥ MinFee ise hashcash gerekmez).
func TxBits(size int) int {
	switch {
	case size <= 16*1024:
		return 20
	case size <= 128*1024:
		return 22
	case size <= 512*1024:
		return 23
	}
	return 24
}

// MinFee, bir işlemin hashcash'siz kabulü için gereken asgari ücrettir.
func MinFee(size int) uint64 { return uint64(size) * MinFeeRate }

// WorkExtra, ücretsiz işlem yoğunluğuna (pencere toplamı) göre ek hashcash bitidir.
func WorkExtra(freeInWindow int) int {
	if freeInWindow <= AdaptiveFloor {
		return 0
	}
	e := (freeInWindow - AdaptiveFloor + AdaptiveStep - 1) / AdaptiveStep
	if e > AdaptiveMaxExtra {
		e = AdaptiveMaxExtra
	}
	return e
}
