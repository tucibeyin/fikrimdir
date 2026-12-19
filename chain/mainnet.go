package chain

// Mainnet genesis sabitleri. Lansman gününde doldurulur ve bir daha DEĞİŞMEZ (değişirse ağ başka zincir olur).
// 2026-12-19: v2 (16 MiB blok, refs, zincir sayacı, 21 milyar HAYAL, kilitli kurucu payı) için, kimse zinciri kullanmadan genesis yenilendi.
// Boş/0 iken MainnetParams Ready=false döner ve fkmd mainnet'i başlatmaz.
const (
	// Ölçüm (nodeD, 3 vCPU Xeon Gold 6122): ≈ 38 hash/sn/çekirdek ≈ 115 hash/sn → 600 sn ≈ 69.000 hash.
	mainnetHashesPerBlock int64 = 63000

	// Unix saniye: 2026-12-19 13:25 UTC.
	mainnetGenesisTime uint64 = 1797686716
	// UTF-8, 170 bayt (sınır 256).
	mainnetGenesisMessage = "2gAI: \"Türkler neden kurttan geldiğine inanır?\" Bir daha elmadan kurt çıkarsa, dağdakinin asıl adını hatırla: Börü. Fikirler ölümsüzdür. HAYAL, 2026-12-19"
	// Bitcoin blok yüksekliği ve hash'i (blockstream.info ve mempool.space aynı; görüntü sırası, bayt olarak olduğu gibi).
	mainnetBTCHeight uint32 = 980800
	mainnetBTCHash          = "0000000000000000000081946f9e07170e4be595c861e9ebcff4dd60c4690fde"
	// Kurucu payının (1,05 milyar HAYAL, 4 dilimde kilitli) sahibi: Fully'nin cüzdan açık anahtarı (hex). Adres: fkm1dfz2ltcd95k8f7ee0qwhznt9cnqycrmaqkjp48dts8xu5x6973zq5sh6ua
	mainnetFounder = "6a44afaf0d2d2c74fb39781d714d65c4c04c0f7d05a41a9dab81cdca1b45f444"
)
