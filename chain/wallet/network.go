package wallet

import "github.com/tucibeyin/fikrimdir/chain"

// net, bu süreçte açılan cüzdanların imza alan ayrımına giren ağ kimliğidir (varsayılan testnet).
var net = chain.TestnetMagic

// UseMainnet, sonradan açılan cüzdanların mainnet ağ kimliğiyle (fikir) imza atmasını sağlar. Cüzdan istemcileri (fkm,
// tarayıcı) mainnet'e imza atar; varsayılan testnet olduğundan ana programlar bunu başlangıçta çağırmalıdır.
func UseMainnet() {
	p, _ := chain.MainnetParams()
	net = p.Magic
}

// Network, cüzdanların şu an kullandığı ağ kimliğidir.
func Network() [5]byte { return net }
