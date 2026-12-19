package wallet

import "github.com/tucibeyin/fikrimdir/chain"

// UseMainnet, imza alan ayrımını mainnet ağ kimliğine (FKMD) ayarlar. Cüzdan istemcileri (fkm, tarayıcı) mainnet'e
// imza atar; chain.Network varsayılanı testnet olduğundan ana programlar bunu başlangıçta çağırmalıdır.
func UseMainnet() {
	p, _ := chain.MainnetParams()
	chain.Network = p.Magic
}
