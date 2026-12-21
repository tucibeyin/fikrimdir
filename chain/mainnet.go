package chain

// Mainnet genesis sabitleri. Lansman gününde doldurulur ve bir daha DEĞİŞMEZ (değişirse ağ başka zincir olur).
// 2026-12-21: coin adı telif (sembol TELIF) olurken, kimse zinciri kullanmadan genesis yenilendi; v2 durma kuralı, UPDATE kapanışı ve sertleştirme kuralları baştan geçerli.
// Boş/0 iken MainnetParams Ready=false döner ve fkmd mainnet'i başlatmaz.
const (
	// Ölçüm (nodeD, 3 vCPU Xeon Gold 6122): ≈ 38 hash/sn/çekirdek ≈ 115 hash/sn → 600 sn ≈ 69.000 hash.
	mainnetHashesPerBlock int64 = 63000

	// Unix saniye: 2026-12-21 13:00 UTC.
	mainnetGenesisTime uint64 = 1797858000
	// UTF-8, ≤256 bayt (sınır 256).
	mainnetGenesisMessage = "2gAI: \"Türkler neden kurttan geldiğine inanır?\" Bir daha elmadan kurt çıkarsa, dağdakinin asıl adını hatırla: Börü. Fikirler ölümsüzdür. telif, 2026-12-21"
	// Bitcoin blok yüksekliği ve hash'i (blockstream.info ve mempool.space aynı; görüntü sırası, bayt olarak olduğu gibi).
	mainnetBTCHeight uint32 = 981060
	mainnetBTCHash          = "000000000000000000019564838255ae372a00476ebf2b1872f7915a8f8e10ff"
	// Kurucu payının (1,05 milyar telif, 4 dilimde kilitli) sahibi: Fuli'nin cüzdan açık anahtarı (hex). Adres: fkm1dfz2ltcd95k8f7ee0qwhznt9cnqycrmaqkjp48dts8xu5x6973zq5sh6ua
	mainnetFounder = "6a44afaf0d2d2c74fb39781d714d65c4c04c0f7d05a41a9dab81cdca1b45f444"
)
