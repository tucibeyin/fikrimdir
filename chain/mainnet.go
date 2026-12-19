package chain

// Mainnet genesis sabitleri. Lansman gününde doldurulur ve bir daha DEĞİŞMEZ (değişirse ağ başka zincir olur).
// Boş/0 iken MainnetParams Ready=false döner ve fkmd mainnet'i başlatmaz.
const (
	// Ölçüm (nodeL, 3 vCPU Xeon Gold 6122): ≈ 38 hash/sn/çekirdek ≈ 115 hash/sn → 600 sn ≈ 69.000 hash.
	mainnetHashesPerBlock int64 = 63000

	mainnetGenesisTime    uint64 = 0  // unix saniye
	mainnetGenesisMessage        = "" // UTF-8 ≤ 256 bayt
	mainnetBTCHeight      uint32 = 0  // Bitcoin blok yüksekliği
	mainnetBTCHash               = "" // 64 hex, yukarıdaki yükseklikteki blok hash'i (görüntü sırası)
)
