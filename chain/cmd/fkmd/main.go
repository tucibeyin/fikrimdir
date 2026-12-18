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
)

func main() {
	netw := flag.String("net", "testnet", "testnet|mainnet")
	data := flag.String("data", "./data", "veri dizini")
	listen := flag.String("listen", "", "P2P dinleme adresi (örn. :7717); boşsa dinlemez")
	seeds := flag.String("seeds", "", "virgülle ayrılmış host:port başlangıç eşleri")
	mine := flag.Bool("mine", false, "madencilik")
	rpc := flag.String("rpc", "127.0.0.1:7718", "RPC adresi (yalnızca yerel)")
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
	n, err := node.New(node.Config{Params: p, DataDir: *data, Listen: *listen, Seeds: sd, Mine: *mine})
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
