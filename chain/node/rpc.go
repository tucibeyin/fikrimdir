package node

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/tucibeyin/fikrimdir/chain"
	"github.com/tucibeyin/fikrimdir/chain/wallet"
)

// RPCHandler, yalnızca yerel (127.0.0.1) dinlenmesi gereken JSON arayüzüdür.
func (n *Node) RPCHandler() http.Handler {
	mux := http.NewServeMux()
	js := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, msg string) {
		http.Error(w, `{"error":`+strconv.Quote(msg)+`}`, code)
	}
	parseHash := func(s string) (h chain.Hash, ok bool) {
		b, err := hex.DecodeString(s)
		if err != nil || len(b) != 32 {
			return h, false
		}
		copy(h[:], b)
		return h, true
	}
	parseAddr := func(s string) (pub [32]byte, ok bool) {
		if strings.HasPrefix(s, wallet.AddrHRP+"1") {
			p, err := wallet.ParseAddress(s)
			return p, err == nil
		}
		h, ok := parseHash(s)
		return [32]byte(h), ok
	}
	hx := func(b []byte) string { return hex.EncodeToString(b) }
	expires := func(i chain.FikirInfo) uint32 { // buluş kaydının süre işareti (yalnız işaret, yasal süre değil)
		if i.Class != chain.ClassBulus {
			return 0
		}
		return i.ContentHeight + chain.PatentTermBlocks
	}
	ownedJSON := func(o chain.Owned) map[string]any {
		m := map[string]any{"tx": hx(o.Out.Tx[:]), "idx": o.Out.Idx, "value": o.Value, "asset": o.Asset, "born": o.Born, "coinbase": o.Coinbase, "lock": o.Lock}
		if o.HasFikir {
			i := o.Fikir
			m["fikir"] = map[string]any{"id": hx(i.ID[:]), "mode": i.Mode, "revealed": i.Revealed, "content_hash": hx(i.ContentHash[:]),
				"content_tx": hx(i.ContentTx[:]), "content_out": i.ContentOut, "content_height": i.ContentHeight, "class": i.Class, "expires": expires(i), "wrapped": hx(i.Wrapped[:]), "counter": i.Counter}
		}
		return m
	}
	// /snapshot: yedek için tutarlı veritabanı kopyası (yalnızca yerel RPC; düğüm çalışırken alınır)
	mux.HandleFunc("/snapshot", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		if err := n.Store.Snapshot(w); err != nil {
			n.logf("snapshot: %v", err)
		}
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		id, h := n.Chain.Tip()
		js(w, map[string]any{"height": h, "tip": hx(id[:]), "fikirler": n.Chain.FikirCount(), "utxos": n.Chain.UTXOCount(),
			"mempool": n.Pool.Len(), "peers": n.PeerCount(), "mining": n.cfg.Mine, "subsidy": chain.Subsidy(h + 1), "patent_subsidy": chain.PatentSubsidy(h + 1),
			"free_bits_extra": n.Chain.NextWorkExtra()})
	})
	// /owner/<adres>: bakiye ve harcanmamış çıktılar (para + fikir taşıyanlar)
	mux.HandleFunc("/owner/", func(w http.ResponseWriter, r *http.Request) {
		pub, ok := parseAddr(strings.TrimPrefix(r.URL.Path, "/owner/"))
		if !ok {
			fail(w, 400, "geçersiz adres")
			return
		}
		outs := []map[string]any{}
		for _, o := range n.Chain.OwnedBy(pub) {
			outs = append(outs, ownedJSON(o))
		}
		js(w, map[string]any{"balance": n.Chain.Balance(pub, chain.AssetTelif), "balance_patent": n.Chain.Balance(pub, chain.AssetPatent), "outputs": outs})
	})
	mux.HandleFunc("/fikir/", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseHash(strings.TrimPrefix(r.URL.Path, "/fikir/"))
		if !ok {
			fail(w, 400, "geçersiz kimlik")
			return
		}
		o, ok := n.Chain.Fikir(id)
		if !ok {
			fail(w, 404, "fikir yok")
			return
		}
		m := ownedJSON(o)
		m["owner"] = hx(o.Owner[:])
		js(w, m)
	})
	// contentRec, fikrin güncel içerik kaydını (işlemden) bulur.
	// recordAt, verilen yükseklikteki bloktan (işlem, çıktı) kaydını bulur.
	recordAt := func(height uint32, tx chain.Hash, out uint16) (*chain.Record, error) {
		b, err := n.Chain.BlockAt(height)
		if err != nil {
			return nil, err
		}
		for _, t := range b.Txs {
			if t.ID() == tx && int(out) < len(t.Outputs) {
				return &t.Outputs[out].Rec, nil
			}
		}
		return nil, errors.New("kayıt blokta bulunamadı")
	}
	contentRec := func(w http.ResponseWriter, id chain.Hash) (*chain.Record, chain.Owned, bool) {
		o, ok := n.Chain.Fikir(id)
		if !ok {
			fail(w, 404, "fikir yok")
			return nil, o, false
		}
		rec, err := recordAt(o.Fikir.ContentHeight, o.Fikir.ContentTx, o.Fikir.ContentOut)
		if err != nil {
			fail(w, 500, err.Error())
			return nil, o, false
		}
		return rec, o, true
	}
	// /content/<fikir>: not, içerik (küçük, hex) ve ortam boyutları/başvurular. Büyük ortam /media/ ile ikili iner.
	mux.HandleFunc("/content/", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseHash(strings.TrimPrefix(r.URL.Path, "/content/"))
		if !ok {
			fail(w, 400, "geçersiz kimlik")
			return
		}
		rec, o, ok := contentRec(w, id)
		if !ok {
			return
		}
		refs := []string{}
		for _, ref := range rec.Refs {
			refs = append(refs, hx(ref[:]))
		}
		m := map[string]any{"mode": o.Fikir.Mode, "revealed": o.Fikir.Revealed, "wrapped": hx(o.Fikir.Wrapped[:]),
			"content_hash": hx(o.Fikir.ContentHash[:]), "note": hx(rec.Note()), "content": hx(rec.Content()),
			"image_bytes": rec.ImageLen, "audio_bytes": rec.AudioLen, "refs": refs}
		if o.Fikir.Revealed { // açıklanmış PRIVATE: anahtar herkese açıktır (REVEAL kaydının ilk 32 baytı)
			if rr, err := recordAt(o.Fikir.RevealHeight, o.Fikir.RevealTx, o.Fikir.RevealOut); err == nil && len(rr.Content()) >= 32 {
				m["reveal_key"] = hx(rr.Content()[:32])
			}
		}
		js(w, m)
	})
	// /media/<fikir>/image|audio: görsel (veya klip) ve ses, ikili (octet-stream). PRIVATE'ta şifreli bayttır.
	mux.HandleFunc("/media/", func(w http.ResponseWriter, r *http.Request) {
		idHex, kind, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/media/"), "/")
		id, okID := parseHash(idHex)
		if !ok || !okID || (kind != "image" && kind != "audio") {
			fail(w, 400, "kullanım: /media/<fikir>/image|audio")
			return
		}
		rec, _, ok := contentRec(w, id)
		if !ok {
			return
		}
		data := rec.Image()
		if kind == "audio" {
			data = rec.Audio()
		}
		if len(data) == 0 {
			fail(w, 404, "bu fikirde "+kind+" yok")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", itoa(len(data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(data)
	})
	// /blocks?from=H&n=K: ham bloklar (hex) — bağımsız doğrulama ve arşiv için
	mux.HandleFunc("/blocks", func(w http.ResponseWriter, r *http.Request) {
		from, _ := strconv.Atoi(r.URL.Query().Get("from"))
		cnt, _ := strconv.Atoi(r.URL.Query().Get("n"))
		if cnt <= 0 || cnt > 5 {
			cnt = 5
		}
		type blk struct {
			Height uint32 `json:"height"`
			ID     string `json:"id"`
			Time   uint64 `json:"time"`
			Raw    string `json:"raw"`
		}
		out := []blk{}
		for h := from; h < from+cnt && uint32(h) <= n.Chain.Height(); h++ {
			b, err := n.Chain.BlockAt(uint32(h))
			if err != nil {
				break
			}
			id := b.Header.ID()
			out = append(out, blk{uint32(h), hx(id[:]), b.Header.Time, hx(b.Marshal())})
		}
		js(w, out)
	})
	// /block/<yükseklik veya kimlik>: blok özeti (başlık + işlem özetleri), gezgin için
	mux.HandleFunc("/block/", func(w http.ResponseWriter, r *http.Request) {
		arg := strings.TrimPrefix(r.URL.Path, "/block/")
		var b *chain.Block
		var err error
		if h, perr := strconv.ParseUint(arg, 10, 32); perr == nil {
			b, err = n.Chain.BlockAt(uint32(h))
		} else if id, ok := parseHash(arg); ok {
			b, err = n.Chain.BlockByID(id)
		} else {
			fail(w, 400, "geçersiz yükseklik veya kimlik")
			return
		}
		if err != nil || b == nil {
			fail(w, 404, "blok yok")
			return
		}
		id := b.Header.ID()
		txs := []map[string]any{}
		for _, t := range b.Txs {
			txid := t.ID()
			outs := []map[string]any{}
			for i, o := range t.Outputs {
				m := map[string]any{"value": o.Value, "asset": o.Asset, "owner": hx(o.Owner[:]), "record": o.Rec.Kind}
				switch o.Rec.Kind {
				case chain.RecNew:
					iid := chain.DeriveFikirID(txid, uint16(i))
					m["fikir_id"] = hx(iid[:])
					m["mode"] = o.Rec.Mode
				case chain.RecKeep, chain.RecUpdate, chain.RecReveal:
					m["fikir_id"] = hx(o.Rec.FikirID[:])
				}
				outs = append(outs, m)
			}
			txs = append(txs, map[string]any{"txid": hx(txid[:]), "coinbase": t.Kind == chain.KindCoinbase,
				"size": t.Size(), "inputs": len(t.Inputs), "outputs": outs})
		}
		js(w, map[string]any{"height": b.Header.Height, "id": hx(id[:]), "prev": hx(b.Header.PrevID[:]),
			"merkle": hx(b.Header.MerkleRoot[:]), "time": b.Header.Time, "bits": b.Header.Bits, "size": len(b.Marshal()), "txs": txs})
	})
	// /proof/<fikir>?height=B&to=H: fikri içeren işlemin B bloğundaki Merkle yolu ve B..H başlıkları (kanıt paketinin zincir kısmı).
	// Varsayılan B: fikrin güncel içerik bloğu; varsayılan H: B (çıpa yok). H-B ≤ MaxProofSpan.
	mux.HandleFunc("/proof/", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseHash(strings.TrimPrefix(r.URL.Path, "/proof/"))
		if !ok {
			fail(w, 400, "geçersiz kimlik")
			return
		}
		o, ok := n.Chain.Fikir(id)
		if !ok {
			fail(w, 404, "fikir yok")
			return
		}
		height := o.Fikir.ContentHeight
		q := r.URL.Query()
		if s := q.Get("height"); s != "" {
			v, err := strconv.ParseUint(s, 10, 32)
			if err != nil {
				fail(w, 400, "geçersiz height")
				return
			}
			height = uint32(v)
		}
		to := height
		if s := q.Get("to"); s != "" {
			v, err := strconv.ParseUint(s, 10, 32)
			if err != nil {
				fail(w, 400, "geçersiz to")
				return
			}
			to = uint32(v)
		}
		p, err := n.Chain.BuildProof(id, height, to)
		if err != nil {
			fail(w, 404, err.Error())
			return
		}
		js(w, p)
	})
	mux.HandleFunc("/tx", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			fail(w, 405, "POST gerekir (gövde: ham işlem, hex)")
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 2*(chain.MaxTxSize+chain.MaxInputs*64+4096)))
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		if b, err := hex.DecodeString(strings.TrimSpace(string(raw))); err == nil {
			raw = b
		}
		t, err := chain.UnmarshalTx(raw)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		if err := n.SubmitTx(t); err != nil {
			fail(w, 422, err.Error())
			return
		}
		id := t.ID()
		js(w, map[string]any{"txid": hx(id[:])})
	})
	mux.HandleFunc("/mempool", func(w http.ResponseWriter, r *http.Request) {
		ids := []string{}
		for _, t := range n.Pool.Txs() {
			id := t.ID()
			ids = append(ids, hx(id[:]))
		}
		js(w, map[string]any{"count": len(ids), "txs": ids})
	})
	return mux
}
