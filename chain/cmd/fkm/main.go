// fkm, fikrimdir cüzdan komut satırıdır.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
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
	if os.Getenv("FKM_NET") != "testnet" {
		wallet.UseMainnet()
	}
	home, _ := os.UserHomeDir()
	fs := flag.NewFlagSet("fkm", flag.ExitOnError)
	rpc := fs.String("rpc", "http://127.0.0.1:7718", "düğüm RPC adresi")
	wpath := fs.String("wallet", filepath.Join(home, ".fkm", "wallet.json"), "cüzdan dosyası")
	public := fs.Bool("public", false, "PUBLIC mod (varsayılan PRIVATE)")
	bulus := fs.Bool("bulus", false, "buluş türü fikir: 1 PATENT başvuru harcı yakılır; 20 yıllık süre işareti (yalnız işaret, yasal koruma değil). Gerçek patent başvurusu düşünüyorsanız PUBLIC yazmayın: açıklama yeniliği bozabilir")
	note := fs.String("note", "", "açık not (≤512 bayt)")
	text := fs.String("text", "", "fikir metni (boşsa stdin)")
	image := fs.String("image", "", "görsel dosyası (≤12 MiB; WebP/JPEG/PNG/GIF ya da ≈1 dk WebM/AV1 klip; 64 KiB üstü işlem -fee ister)")
	refsFlag := fs.String("ref", "", "başvurulan fikir kimlikleri, virgülle (film/dizi/derleme/atıf; en çok 16)")
	audio := fs.String("audio", "", "ses dosyası (≤1 MiB, ≈1 dk; Ogg/Opus önerilir, WAV de olur)")
	out := fs.String("out", "", "görsel blob çıktı dosyası")
	key := fs.Int("key", 0, "anahtar dizini")
	fee := fs.String("fee", "0", "madenci ücreti (TELIF, örn. 0.001)")
	asset := fs.String("asset", "telif", "pay için varlık: telif | patent (ücret her zaman TELIF)")
	if len(os.Args) < 2 {
		fmt.Println("kullanım: fkm <new|restore|addr|status|balance|pay|mint|list|show|transfer|reveal|swap-bid|swap-accept|swap-finish|verify-proof> [bayraklar] [argümanlar]")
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
		w := wallet.Open(m, client)
		f, err := wallet.ParseTelif(*fee)
		if err != nil {
			die("%v", err)
		}
		w.Fee = f
		return w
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
	refs := func() []chain.Hash {
		var out []chain.Hash
		for _, s := range strings.Split(*refsFlag, ",") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, parseID(s))
			}
		}
		return out
	}
	audData := func() []byte {
		if *audio == "" {
			return nil
		}
		b, err := os.ReadFile(*audio)
		if err != nil {
			die("%v", err)
		}
		return b
	}
	submit := func(t *chain.Tx) {
		if err := client.Submit(t); err != nil {
			die("düğüm işlemi reddetti: %v", err)
		}
		id := t.ID()
		fmt.Println("işlem gönderildi:", hex.EncodeToString(id[:]))
		for i, o := range t.Outputs {
			if o.Rec.Kind == chain.RecNew {
				iid := chain.DeriveFikirID(id, uint16(i))
				fmt.Println("fikir kimliği:", hex.EncodeToString(iid[:]), "(bloğa girince kesinleşir)")
			}
		}
	}

	switch cmd {
	case "verify-proof": // bağımsız doğrulama: düğüme, cüzdana ve ağa gerek yok
		if len(args) != 1 {
			die("kullanım: fkm verify-proof <paket.json>")
		}
		raw, err := os.ReadFile(args[0])
		if err != nil {
			die("%v", err)
		}
		mp, ok := chain.MainnetParams()
		if os.Getenv("FKM_NET") == "testnet" {
			mp, ok = chain.TestParams(), true
		}
		if !ok {
			die("mainnet parametreleri hazır değil")
		}
		res, err := chain.VerifyBundleJSON(raw, mp)
		if err != nil {
			die("GEÇERSİZ kanıt: %v", err)
		}
		fmt.Print(res.Summary())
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
		fmt.Printf("yükseklik %d, fikir %d, mempool %d, eş %d\n", s.Height, s.Fikirler, s.Mempool, s.Peers)
	case "balance":
		w := open()
		coins, total, err := w.Coins()
		if err != nil {
			die("%v", err)
		}
		st, err := w.C.Status()
		if err != nil {
			die("%v", err)
		}
		var spendable uint64
		var totalPatent, spendablePatent uint64
		for _, c := range coins {
			if c.Fikir != nil {
				if c.Asset == chain.AssetPatent {
					totalPatent += c.Value // fikir taşıyan çıktının değeri de toplama girer (TELIF toplamı w.Coins'ten gelir)
				}
				continue
			}
			note := ""
			switch {
			case c.SpendableAt(st.Height+1) && c.Asset == chain.AssetPatent:
				spendablePatent += c.Value
			case c.SpendableAt(st.Height + 1):
				spendable += c.Value
			case st.Height+1 < c.Lock:
				note = fmt.Sprintf("  [kilitli: blok %d'e kadar]", c.Lock)
			case c.Coinbase:
				note = "  [olgunlaşmadı]"
			}
			if c.Asset == chain.AssetPatent {
				totalPatent += c.Value
			}
			fmt.Printf("anahtar %d  %s %s  (%x:%d)%s\n", c.Key, wallet.FormatTelif(c.Value), wallet.AssetName(c.Asset), c.Out.Tx[:4], c.Out.Idx, note)
		}
		fmt.Println("toplam:", wallet.FormatTelif(total), "TELIF  (harcanabilir:", wallet.FormatTelif(spendable)+")")
		fmt.Println("toplam:", wallet.FormatTelif(totalPatent), "PATENT  (harcanabilir:", wallet.FormatTelif(spendablePatent)+")")
	case "pay":
		if len(args) != 2 {
			die("kullanım: fkm pay [-fee X] [-asset telif|patent] <fkm1… adres> <tutar>")
		}
		to, err := wallet.ParseAddress(args[0])
		if err != nil {
			die("%v", err)
		}
		amt, err := wallet.ParseTelif(args[1])
		if err != nil {
			die("%v", err)
		}
		ast := chain.AssetTelif
		switch *asset {
		case "telif":
		case "patent":
			ast = chain.AssetPatent
		default:
			die("bilinmeyen varlık %q (telif | patent)", *asset)
		}
		t, err := open().PayAsset(ast, to, amt)
		if err != nil {
			die("%v", err)
		}
		submit(t)
	case "mint":
		mw := open()
		if *bulus {
			mw.Class = chain.ClassBulus
		}
		t, err := mw.Mint(*key, !*public, *note, body(), imgData(), audData(), refs())
		if err != nil {
			die("%v", err)
		}
		submit(t)
	case "list":
		fikirler, err := open().Fikirler()
		if err != nil {
			die("%v", err)
		}
		for _, c := range fikirler {
			mode := "PRIVATE"
			if c.Fikir.Mode == chain.ModePublic {
				mode = "PUBLIC"
			} else if c.Fikir.Revealed {
				mode = "PRIVATE(açıklandı)"
			}
			class := "eser"
			if c.Fikir.Class == chain.ClassBulus {
				class = "buluş"
			}
			fmt.Printf("%s  %s  %s  sayaç %d  değer %s %s\n", c.Fikir.ID, mode, class, c.Fikir.Counter, wallet.FormatTelif(c.Value), wallet.AssetName(c.Asset))
		}
	case "show":
		if len(args) != 1 {
			die("kullanım: fkm show [-out görsel.dosyası] <fikir-kimliği>   (bayraklar kimlikten ÖNCE)")
		}
		s, err := open().Show(parseID(args[0]))
		if err != nil {
			die("%v", err)
		}
		if s.Note != "" {
			fmt.Println("not:", s.Note)
		}
		for _, r := range s.Refs {
			fmt.Println("başvuru:", r)
		}
		fmt.Println(s.Text)
		if len(s.Image) > 0 {
			p := *out
			if p == "" {
				p = args[0][:16] + map[string]string{"image/webp": ".webp", "image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "video/webm": ".webm"}[wallet.VisualMIME(s.Image)]
			}
			if err := os.WriteFile(p, s.Image, 0o644); err != nil {
				die("%v", err)
			}
			fmt.Println("görsel/klip yazıldı:", p)
		}
		if len(s.Audio) > 0 {
			ext := ".ses"
			switch wallet.AudioMIME(s.Audio) {
			case "audio/ogg":
				ext = ".ogg"
			case "audio/wav":
				ext = ".wav"
			}
			p := args[0][:16] + ext
			if err := os.WriteFile(p, s.Audio, 0o644); err != nil {
				die("%v", err)
			}
			fmt.Println("ses yazıldı:", p)
		}
	case "transfer", "reveal":
		w := open()
		if len(args) < 1 {
			die("kullanım: fkm %s <fikir-kimliği> ...", cmd)
		}
		c, err := w.FindFikir(parseID(args[0]))
		if err != nil {
			die("%v", err)
		}
		var t *chain.Tx
		switch cmd {
		case "transfer":
			if len(args) != 2 {
				die("kullanım: fkm transfer <fikir-kimliği> <fkm1… adres>")
			}
			to, perr := wallet.ParseAddress(args[1])
			if perr != nil {
				die("%v", perr)
			}
			t, err = w.Transfer(c, to)
		case "reveal":
			t, err = w.Reveal(c)
		}
		if err != nil {
			die("%v", err)
		}
		submit(t)
	case "swap-bid": // alıcı: teklif üretir (stdout JSON)
		if len(args) != 2 {
			die("kullanım: fkm swap-bid [-key N] <fikir-kimliği> <fiyat TELIF>")
		}
		price, err := wallet.ParseTelif(args[1])
		if err != nil {
			die("%v", err)
		}
		b, err := open().NewBid(parseID(args[0]), price, *key)
		if err != nil {
			die("%v", err)
		}
		j, _ := json.MarshalIndent(b, "", "  ")
		fmt.Println(string(j))
	case "swap-accept": // satıcı: teklif dosyasından kısmen imzalı işlem (hex) üretir
		if len(args) != 1 {
			die("kullanım: fkm swap-accept <teklif.json>")
		}
		var b wallet.Bid
		raw, err := os.ReadFile(args[0])
		if err != nil || json.Unmarshal(raw, &b) != nil {
			die("teklif dosyası okunamadı")
		}
		t, err := open().Accept(&b)
		if err != nil {
			die("%v", err)
		}
		fmt.Println(hex.EncodeToString(t.Marshal()))
	case "swap-finish": // alıcı: kendi teklifi + satıcının işlemi → imzalar ve yayar
		if len(args) != 2 {
			die("kullanım: fkm swap-finish <teklif.json> <satıcı-işlemi.hex>")
		}
		var b wallet.Bid
		raw, err := os.ReadFile(args[0])
		if err != nil || json.Unmarshal(raw, &b) != nil {
			die("teklif dosyası okunamadı")
		}
		hx, err := os.ReadFile(args[1])
		if err != nil {
			die("%v", err)
		}
		rb, err := hex.DecodeString(strings.TrimSpace(string(hx)))
		if err != nil {
			die("işlem hex değil")
		}
		t, err := chain.UnmarshalTx(rb)
		if err != nil {
			die("%v", err)
		}
		if err := open().Finish(t, &b); err != nil {
			die("işlem teklife uymuyor: %v", err)
		}
		submit(t)
	default:
		die("bilinmeyen komut: %s", cmd)
	}
}
