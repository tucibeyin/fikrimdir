// fkmd, fikrimdir zincir düğümüdür (seed/doğrulayıcı veya madenci).
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
	"github.com/tucibeyin/fikrimdir/chain/node"
	"github.com/tucibeyin/fikrimdir/chain/wallet"
)

func main() {
	netw := flag.String("net", "testnet", "testnet|mainnet")
	data := flag.String("data", "./data", "veri dizini")
	listen := flag.String("listen", "", "P2P dinleme adresi (örn. :7717); boşsa dinlemez")
	seeds := flag.String("seeds", "", "virgülle ayrılmış host:port başlangıç eşleri")
	mine := flag.Bool("mine", false, "madencilik")
	minerAddr := flag.String("miner", "", "madencilik ödülü adresi (fkm1…); -mine için zorunlu")
	minerMsg := flag.String("miner-msg", "", "bloklara gömülecek madenci mesajı (≤256 bayt, UTF-8)")
	rpc := flag.String("rpc", "127.0.0.1:7718", "RPC adresi (yalnızca yerel)")
	maxReorg := flag.Uint("maxreorg", 0, "kabul edilen en derin reorg (0 = varsayılan 144); uzun ağ bölünmesinden sonra birleşme için artırılabilir, bellek harcar")
	ckpt := flag.String("checkpoints", "", "kontrol noktası dosyası (\"yükseklik blokKimliği\" satırları; yalnız Bitcoin'de onaylı çıpalardan üretilmelidir); bu noktalarla çelişen blok/dal reddedilir")
	ckptURL := flag.String("checkpoints-url", "", "kontrol noktası kaynağı (https; virgülle yedek adresler verilebilir; 10 dk'da bir çekilir ve -checkpoints dosyasına yazılır; tablo yalnız büyüyebilir)")
	flag.Parse()

	var p *chain.Params
	switch *netw {
	case "testnet":
		p = chain.TestParams()
	case "mainnet":
		mp, ready := chain.MainnetParams()
		if !ready {
			log.Fatal("mainnet henüz hazır değil (genesis parametreleri lansman gününde belirlenir)")
		}
		p = mp
	default:
		log.Fatal("bilinmeyen ağ")
	}
	if err := os.MkdirAll(*data, 0o750); err != nil {
		log.Fatal(err)
	}
	var sd []string
	for _, s := range strings.Split(*seeds, ",") {
		if s = strings.TrimSpace(s); s != "" {
			sd = append(sd, s)
		}
	}
	var mpub [32]byte
	if *minerAddr != "" {
		var err error
		if mpub, err = wallet.ParseAddress(*minerAddr); err != nil {
			log.Fatal(err)
		}
	}
	n, err := node.New(node.Config{Params: p, DataDir: *data, Listen: *listen, Seeds: sd, Mine: *mine, MinerPub: mpub, MinerMsg: *minerMsg, MaxReorg: uint32(*maxReorg), CheckpointFile: *ckpt, CheckpointURL: *ckptURL})
	if err != nil {
		log.Fatal(err)
	}
	if err := n.Start(); err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: *rpc, Handler: n.RPCHandler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Printf("rpc: %v", err)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	srv.Close()
	n.Stop()
}
