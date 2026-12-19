package chain

// Mainnet genesis sabitleri. Lansman gününde doldurulur ve bir daha DEĞİŞMEZ (değişirse ağ başka zincir olur).
// Boş/0 iken MainnetParams Ready=false döner ve fkmd mainnet'i başlatmaz.
const (
	// Ölçüm (nodeD, 3 vCPU Xeon Gold 6122): ≈ 38 hash/sn/çekirdek ≈ 115 hash/sn → 600 sn ≈ 69.000 hash.
	mainnetHashesPerBlock int64 = 63000

	mainnetGenesisTime    uint64 = 1797675729 // 2026-12-19 ~13:22 UTC
	mainnetGenesisMessage        = "2gAI: \"Türkler neden kurttan geldiğine inanır?\" Bir daha elmadan kurt çıkarsa, dağdakinin asıl adını hatırla: Börü. Fikirler ölümsüzdür. IDEA, 2026-12-19" // 169 bayt
	mainnetBTCHeight      uint32 = 980782 // Bitcoin blok yüksekliği
	mainnetBTCHash               = "00000000000000000001720a9e7be1227885d9009ffd187f087b8989ea06fb0f" // blockstream.info ve mempool.space aynı (görüntü sırası, bayt olarak olduğu gibi)
)
