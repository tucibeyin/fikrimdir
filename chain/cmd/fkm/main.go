// fkm, fikrimdir cüzdan komut satırıdır.
package main

import (
	"bufio"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"github.com/tucibeyin/fikrimdir/chain"
	"github.com/tucibeyin/fikrimdir/chain/wallet"
)

func die(f string, a ...any) { fmt.Fprintf(os.Stderr, "hata: "+f+"\n", a...); os.Exit(1) }

func passphrase(prompt string) string {
	if p := os.Getenv("FKM_PASSPHRASE"); p != "" {
		return p
	}
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		die("parola okunamadı (FKM_PASSPHRASE ortam değişkenini kullanabilirsiniz)")
	}
	return string(b)
}

func parseID(s string) chain.Hash {
	var h chain.Hash
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		die("geçersiz fikir kimliği (64 hex karakter)")
	}
	copy(h[:], b)
	return h
}

func main() {
	home, _ := os.UserHomeDir()
	fs := flag.NewFlagSet("fkm", flag.ExitOnError)
	rpc := fs.String("rpc", "http://127.0.0.1:7718", "düğüm RPC adresi")
	wpath := fs.String("wallet", filepath.Join(home, ".fkm", "wallet.json"), "cüzdan dosyası")
	public := fs.Bool("public", false, "PUBLIC mod (varsayılan PRIVATE)")
	note := fs.String("note", "", "açık not (≤512 bayt)")
	text := fs.String("text", "", "fikir metni (boşsa stdin)")
	image := fs.String("image", "", "WebP görsel dosyası")
	out := fs.String("out", "", "görsel blob çıktı dosyası")
	key := fs.Int("key", 0, "anahtar dizini")
	if len(os.Args) < 2 {
		fmt.Println("kullanım: fkm <new|restore|addr|status|mint|list|show|update|transfer|reveal> [bayraklar] [argümanlar]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs.Parse(os.Args[2:])
	args := fs.Args()
	client := wallet.NewClient(*rpc)

	open := func() *wallet.Wallet {
		m, err := wallet.Load(*wpath, passphrase("Cüzdan parolası: "))
		if err != nil {
			die("%v", err)
		}
		return wallet.Open(m, client)
	}
	body := func() string {
		if *text != "" {
			return *text
		}
		b, _ := io.ReadAll(os.Stdin)
		return strings.TrimRight(string(b), "\n")
	}
	imgData := func() []byte {
		if *image == "" {
			return nil
		}
		b, err := os.ReadFile(*image)
		if err != nil {
			die("%v", err)
		}
		return b
	}
	submit := func(e *chain.Event, blob []byte) {
		if err := client.Submit(e); err != nil {
			die("düğüm olayı reddetti: %v", err)
		}
		id := e.ID()
		fmt.Println("olay gönderildi:", hex.EncodeToString(id[:]))
		if blob != nil {
			p := *out
			if p == "" {
				p = hex.EncodeToString(id[:8]) + ".img"
			}
			if err := os.WriteFile(p, blob, 0o644); err != nil {
				die("%v", err)
			}
			fmt.Println("görsel blob yazıldı:", p, "(sha256 olayda kayıtlı; blob deposuna yükleyin)")
		}
		if e.Type == chain.TypeMint {
			fmt.Println("fikir kimliği:", hex.EncodeToString(id[:]), "(bloğa girince kesinleşir)")
		}
	}

	switch cmd {
	case "new", "restore":
		var m string
		if cmd == "new" {
			var err error
			if m, err = wallet.NewMnemonic(); err != nil {
				die("%v", err)
			}
		} else {
			fmt.Fprintln(os.Stderr, "24 kelimeyi girin:")
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			var err error
			if m, err = wallet.NormalizeMnemonic(line); err != nil {
				die("%v", err)
			}
		}
		p := passphrase("Yeni cüzdan parolası: ")
		if os.Getenv("FKM_PASSPHRASE") == "" && passphrase("Parolayı tekrarlayın: ") != p {
			die("parolalar uyuşmuyor")
		}
		if err := wallet.Save(*wpath, m, p); err != nil {
			die("%v", err)
		}
		if cmd == "new" {
			fmt.Println("KURTARMA İFADENİZ (24 kelime). Kâğıda yazın, kimseyle paylaşmayın; kaybederseniz fikirlerinize erişemezsiniz:")
			fmt.Println()
			fmt.Println(m)
			fmt.Println()
		}
		fmt.Println("adres:", wallet.Address(wallet.Pub(wallet.DeriveKey(m, 0))))
	case "addr":
		w := open()
		fmt.Println(wallet.Address(w.Pub(*key)))
	case "status":
		s, err := client.Status()
		if err != nil {
			die("%v", err)
		}
		fmt.Printf("yükseklik %d, fikir %d, mempool %d, eş %d\n", s.Height, s.Ideas, s.Mempool, s.Peers)
	case "mint":
		w := open()
		e, blob, err := w.Mint(*key, !*public, *note, body(), imgData())
		if err != nil {
			die("%v", err)
		}
		submit(e, blob)
	case "list":
		w := open()
		list, err := w.Collect()
		if err != nil {
			die("%v", err)
		}
		for _, i := range list {
			mode := "PRIVATE"
			if i.Info.Mode == chain.ModePublic {
				mode = "PUBLIC"
			} else if i.Info.Revealed {
				mode = "PRIVATE(açıklandı)"
			}
			fmt.Printf("%s  v%d  %s\n", hex.EncodeToString(i.ID[:]), i.Info.Seq, mode)
		}
	case "show":
		if len(args) != 1 {
			die("kullanım: fkm show <fikir-kimliği>")
		}
		w := open()
		i, err := w.Find(parseID(args[0]))
		if err != nil {
			die("%v", err)
		}
		n, t, err := w.Text(i)
		if err != nil {
			die("%v", err)
		}
		if n != "" {
			fmt.Println("not:", n)
		}
		fmt.Println(t)
	case "update":
		if len(args) != 1 {
			die("kullanım: fkm update [-public] [-note ..] [-text ..] <fikir-kimliği>")
		}
		w := open()
		i, err := w.Find(parseID(args[0]))
		if err != nil {
			die("%v", err)
		}
		e, blob, err := w.Update(i, !*public, *note, body(), imgData())
		if err != nil {
			die("%v", err)
		}
		submit(e, blob)
	case "transfer":
		if len(args) != 2 {
			die("kullanım: fkm transfer <fikir-kimliği> <fkm1… adres>")
		}
		to, err := wallet.ParseAddress(args[1])
		if err != nil {
			die("%v", err)
		}
		w := open()
		i, err := w.Find(parseID(args[0]))
		if err != nil {
			die("%v", err)
		}
		e, err := w.Transfer(i, to)
		if err != nil {
			die("%v", err)
		}
		submit(e, nil)
	case "reveal":
		if len(args) != 1 {
			die("kullanım: fkm reveal <fikir-kimliği>  (geri alınamaz)")
		}
		w := open()
		i, err := w.Find(parseID(args[0]))
		if err != nil {
			die("%v", err)
		}
		e, err := w.Reveal(i)
		if err != nil {
			die("%v", err)
		}
		submit(e, nil)
	default:
		die("bilinmeyen komut: %s", cmd)
	}
}
