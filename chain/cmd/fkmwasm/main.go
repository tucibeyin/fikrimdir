//go:build js && wasm

// fkmwasm, fkm cüzdanının tarayıcı sürümüdür (Go → WebAssembly). Anahtarlar tarayıcıdan çıkmaz; imza, şifreleme ve
// işlem kurma burada, aynı Go kodu ile yapılır (konsensüs serileştirmesi CLI ile birebir aynıdır).
// JS yüzü: tek `fkm` nesnesi, her işlev bir Promise döner ve JSON metni çözer: {"ok":...} veya {"error":"..."}.
package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"syscall/js"

	"github.com/tucibeyin/fikrimdir/chain"
	"github.com/tucibeyin/fikrimdir/chain/wallet"
)

var w *wallet.Wallet // oturum cüzdanı (yalnızca bellekte)

// call, Go işlevini Promise'e sarar (net/http çağrıları JS olay döngüsünü kilitlememek için goroutine'de çalışır).
func call(f func(args []js.Value) (any, error)) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, p []js.Value) any {
			resolve := p[0]
			go func() {
				defer func() {
					if r := recover(); r != nil {
						resolve.Invoke(out(nil, fmt.Errorf("beklenmeyen hata: %v", r)))
					}
				}()
				v, err := f(args)
				resolve.Invoke(out(v, err))
			}()
			return nil
		}))
	})
}

func out(v any, err error) string {
	if err != nil {
		b, _ := json.Marshal(map[string]string{"error": err.Error()})
		return string(b)
	}
	b, _ := json.Marshal(map[string]any{"ok": v})
	return string(b)
}

func need() (*wallet.Wallet, error) {
	if w == nil {
		return nil, errors.New("cüzdan açık değil")
	}
	return w, nil
}

func bytesArg(v js.Value) []byte {
	if v.IsUndefined() || v.IsNull() {
		return nil
	}
	b := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(b, v)
	return b
}

func fikirID(s string) (h chain.Hash, err error) {
	b, e := hex.DecodeString(strings.TrimSpace(s))
	if e != nil || len(b) != 32 {
		return h, errors.New("fikir kimliği 64 hex olmalı")
	}
	copy(h[:], b)
	return
}

type opts struct {
	Key     int      `json:"key"`
	Private bool     `json:"private"`
	Bulus   bool     `json:"bulus"` // buluş türü: 1 PATENT harcı yakılır
	Note    string   `json:"note"`
	Text    string   `json:"text"`
	Fee     string   `json:"fee"`
	Refs    []string `json:"refs"`
}

func (o opts) refs() []chain.Hash {
	var out []chain.Hash
	for _, s := range o.Refs {
		if h, err := fikirID(s); err == nil {
			out = append(out, h)
		}
	}
	return out
}

func parseOpts(s string) (o opts, err error) {
	if err = json.Unmarshal([]byte(s), &o); err != nil {
		return o, errors.New("geçersiz seçenekler")
	}
	return
}

func submit(t *chain.Tx, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	if err := w.C.Submit(t); err != nil {
		return nil, err
	}
	id := t.ID()
	return map[string]any{"txid": hex.EncodeToString(id[:])}, nil
}

func setFee(s string) error {
	if s == "" {
		w.Fee = 0
		return nil
	}
	f, err := wallet.ParseTelif(s)
	w.Fee = f
	return err
}

type coinJSON struct {
	Tx       string `json:"tx"`
	Idx      uint16 `json:"idx"`
	Value    string `json:"value"`
	Asset    string `json:"asset"`
	Key      int    `json:"key"`
	Address  string `json:"address"`
	Coinbase bool   `json:"coinbase"`
	FikirID  string `json:"fikir_id,omitempty"`
	Mode     string `json:"mode,omitempty"`
	Revealed bool   `json:"revealed,omitempty"`
	Counter  uint64 `json:"counter,omitempty"`
}

func main() {
	wallet.UseMainnet()
	api := map[string]any{
		"newMnemonic": js.FuncOf(func(this js.Value, a []js.Value) any {
			m, err := wallet.NewMnemonic()
			return out(m, err)
		}),
		"normalizeMnemonic": js.FuncOf(func(this js.Value, a []js.Value) any {
			m, err := wallet.NormalizeMnemonic(a[0].String())
			return out(m, err)
		}),
		"seal": call(func(a []js.Value) (any, error) {
			b, err := wallet.Seal(a[0].String(), a[1].String())
			return string(b), err
		}),
		"unseal": call(func(a []js.Value) (any, error) { return wallet.Unseal([]byte(a[0].String()), a[1].String()) }),
		// open(mnemonic, rpcBase): oturum cüzdanını açar, anahtar adreslerini döner
		"open": call(func(a []js.Value) (any, error) {
			m, err := wallet.NormalizeMnemonic(a[0].String())
			if err != nil {
				return nil, err
			}
			w = wallet.Open(m, wallet.NewClient(a[1].String()))
			addrs := make([]string, wallet.KeyCount)
			for i := range addrs {
				addrs[i] = wallet.Address(w.Pub(i))
			}
			return addrs, nil
		}),
		// verifyBundle(json): kanıt paketini bağımsız doğrular (cüzdan açık olmak zorunda değil, ağ kullanmaz)
		"verifyBundle": call(func(a []js.Value) (any, error) {
			mp, ok := chain.MainnetParams()
			if !ok {
				return nil, errors.New("mainnet parametreleri hazır değil")
			}
			r, err := chain.VerifyBundleJSON([]byte(a[0].String()), mp)
			if err != nil {
				return nil, err
			}
			return map[string]any{"summary": r.Summary(), "fikir_id": r.FikirID.String(), "txid": r.TxID.String(), "height": r.Height,
				"anchored": r.Anchored, "anchor_status": r.AnchorStatus, "anchor_height": r.AnchorH, "anchor_id": r.AnchorID.String()}, nil
		}),
		"close": js.FuncOf(func(this js.Value, a []js.Value) any { w = nil; return out(true, nil) }),
		"balance": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			coins, total, err := w.Coins()
			if err != nil {
				return nil, err
			}
			list := []coinJSON{}
			var totalPatent uint64
			for _, c := range coins {
				if c.Asset == chain.AssetPatent {
					totalPatent += c.Value
				}
				j := coinJSON{Tx: hex.EncodeToString(c.Out.Tx[:]), Idx: c.Out.Idx, Value: wallet.FormatTelif(c.Value), Asset: wallet.AssetName(c.Asset), Key: c.Key,
					Address: wallet.Address(w.Pub(c.Key)), Coinbase: c.Coinbase}
				if c.Fikir != nil {
					j.FikirID, j.Revealed, j.Counter = c.Fikir.ID, c.Fikir.Revealed, c.Fikir.Counter
					j.Mode = map[uint8]string{chain.ModePublic: "public", chain.ModePrivate: "private"}[c.Fikir.Mode]
				}
				list = append(list, j)
			}
			return map[string]any{"balance": wallet.FormatTelif(total), "balance_patent": wallet.FormatTelif(totalPatent), "coins": list}, nil
		}),
		// mint(optsJSON, image?): yeni fikir
		"mint": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			o, err := parseOpts(a[0].String())
			if err != nil {
				return nil, err
			}
			if err := setFee(o.Fee); err != nil {
				return nil, err
			}
			w.Class = chain.ClassEser
			if o.Bulus {
				w.Class = chain.ClassBulus
			}
			t, err := w.Mint(o.Key, o.Private, o.Note, o.Text, bytesArg(a[1]), bytesArg(a[2]), o.refs())
			if err == nil {
				id := t.ID()
				r, serr := submit(t, nil)
				if serr != nil {
					return nil, serr
				}
				r.(map[string]any)["fikir_id"] = chain.DeriveFikirID(id, 0).String()
				return r, nil
			}
			return nil, err
		}),
		// transfer(fikirId, address, fee)
		"transfer": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			id, err := fikirID(a[0].String())
			if err != nil {
				return nil, err
			}
			to, err := wallet.ParseAddress(a[1].String())
			if err != nil {
				return nil, err
			}
			if err := setFee(a[2].String()); err != nil {
				return nil, err
			}
			c, err := w.FindFikir(id)
			if err != nil {
				return nil, err
			}
			return submit(w.Transfer(c, to))
		}),
		"reveal": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			id, err := fikirID(a[0].String())
			if err != nil {
				return nil, err
			}
			if err := setFee(a[1].String()); err != nil {
				return nil, err
			}
			c, err := w.FindFikir(id)
			if err != nil {
				return nil, err
			}
			return submit(w.Reveal(c))
		}),
		// pay(address, amount, fee, asset?): asset "patent" ise patent gönderir (varsayılan telif)
		"pay": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			to, err := wallet.ParseAddress(a[0].String())
			if err != nil {
				return nil, err
			}
			amt, err := wallet.ParseTelif(a[1].String())
			if err != nil {
				return nil, err
			}
			if err := setFee(a[2].String()); err != nil {
				return nil, err
			}
			ast := chain.AssetTelif
			if len(a) > 3 && a[3].String() == "patent" {
				ast = chain.AssetPatent
			}
			return submit(w.PayAsset(ast, to, amt))
		}),
		"show": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			id, err := fikirID(a[0].String())
			if err != nil {
				return nil, err
			}
			s, err := w.Show(id)
			if err != nil {
				return nil, err
			}
			return map[string]any{"note": s.Note, "text": s.Text, "image_b64": base64.StdEncoding.EncodeToString(s.Image), "audio_b64": base64.StdEncoding.EncodeToString(s.Audio),
				"audio_mime": wallet.AudioMIME(s.Audio), "refs": s.Refs, "image_mime": wallet.VisualMIME(s.Image),
				"mode": map[uint8]string{chain.ModePublic: "public", chain.ModePrivate: "private"}[s.Mode], "revealed": s.Revealed}, nil
		}),
		// takas: swapBid(fikirId, price, key) -> teklif JSON; swapAccept(bidJSON) -> işlem hex; swapFinish(txHex, bidJSON)
		"swapBid": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			id, err := fikirID(a[0].String())
			if err != nil {
				return nil, err
			}
			price, err := wallet.ParseTelif(a[1].String())
			if err != nil {
				return nil, err
			}
			return w.NewBid(id, price, a[2].Int())
		}),
		"swapAccept": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			var b wallet.Bid
			if err := json.Unmarshal([]byte(a[0].String()), &b); err != nil {
				return nil, errors.New("teklif okunamadı")
			}
			t, err := w.Accept(&b)
			if err != nil {
				return nil, err
			}
			return hex.EncodeToString(t.Marshal()), nil
		}),
		"swapFinish": call(func(a []js.Value) (any, error) {
			w, err := need()
			if err != nil {
				return nil, err
			}
			raw, err := hex.DecodeString(strings.TrimSpace(a[0].String()))
			if err != nil {
				return nil, errors.New("işlem hex değil")
			}
			t, err := chain.UnmarshalTx(raw)
			if err != nil {
				return nil, err
			}
			var b wallet.Bid
			if err := json.Unmarshal([]byte(a[1].String()), &b); err != nil {
				return nil, errors.New("teklif okunamadı")
			}
			if err := w.Finish(t, &b); err != nil {
				return nil, fmt.Errorf("işlem teklife uymuyor: %w", err)
			}
			return submit(t, nil)
		}),
	}
	obj := js.Global().Get("Object").New()
	for k, v := range api {
		obj.Set(k, v)
	}
	js.Global().Set("fkm", obj)
	select {} // Go çalışma zamanı canlı kalsın
}
