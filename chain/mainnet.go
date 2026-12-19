package chain

// Mainnet genesis sabitleri. Lansman gününde doldurulur ve bir daha DEĞİŞMEZ (değişirse ağ başka zincir olur).
// 2026-12-19: işlem biçimine ses alanı (sürüm 4) eklenirken, kimse zinciri kullanmadan (10 coinbase bloğu) genesis yenilendi.
// Boş/0 iken MainnetParams Ready=false döner ve fkmd mainnet'i başlatmaz.
const (
	// Ölçüm (nodeD, 3 vCPU Xeon Gold 6122): ≈ 38 hash/sn/çekirdek ≈ 115 hash/sn → 600 sn ≈ 69.000 hash.
	mainnetHashesPerBlock int64 = 63000

	// Unix saniye: 2026-12-19 12:24 UTC.
	mainnetGenesisTime uint64 = 1797683088
	// UTF-8, 169 bayt (sınır 256).
	mainnetGenesisMessage = "2gAI: \"Türkler neden kurttan geldiğine inanır?\" Bir daha elmadan kurt çıkarsa, dağdakinin asıl adını hatırla: Börü. Fikirler ölümsüzdür. IDEA, 2026-12-19"
	// Bitcoin blok yüksekliği ve hash'i (blockstream.info ve mempool.space aynı; görüntü sırası, bayt olarak olduğu gibi).
	mainnetBTCHeight uint32 = 980792
	mainnetBTCHash          = "000000000000000000011c4c1e23474d4f5304081bb5efa04206c7daa6201339"
	// Kurucu payının (1,05 milyar HAYAL, 4 dilimde kilitli) sahibi: Fully'nin cüzdan açık anahtarı (hex). Adres: fkm1dfz2ltcd95k8f7ee0qwhznt9cnqycrmaqkjp48dts8xu5x6973zq5sh6ua
	mainnetFounder = "6a44afaf0d2d2c74fb39781d714d65c4c04c0f7d05a41a9dab81cdca1b45f444"
)
