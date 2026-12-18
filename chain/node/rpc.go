package node

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/tucibeyin/fikrimdir/chain"
)

// RPC, yalnızca yerel (127.0.0.1) dinlenmesi gereken JSON arayüzüdür.
func (n *Node) RPCHandler() http.Handler {
	mux := http.NewServeMux()
	js := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, msg string) {
		http.Error(w, `{"error":`+strconv.Quote(msg)+`}`, code)
	}
	parseID := func(s string) (chain.Hash, bool) {
		var h chain.Hash
		b, err := hex.DecodeString(s)
		if err != nil || len(b) != 32 {
			return h, false
		}
		copy(h[:], b)
		return h, true
	}
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		id, h := n.Chain.Tip()
		js(w, map[string]any{"height": h, "tip": hex.EncodeToString(id[:]), "ideas": n.Chain.IdeaCount(),
			"mempool": n.Pool.Len(), "peers": n.PeerCount(), "mining": n.cfg.Mine,
			"extra_bits": n.Chain.NextExtraBits()})
	})
	mux.HandleFunc("/idea/", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseID(strings.TrimPrefix(r.URL.Path, "/idea/"))
		if !ok {
			fail(w, 400, "geçersiz kimlik")
			return
		}
		i, ok := n.Chain.Idea(id)
		if !ok {
			fail(w, 404, "fikir yok")
			return
		}
		js(w, map[string]any{"head": hex.EncodeToString(i.Head[:]), "owner": hex.EncodeToString(i.Owner[:]), "seq": i.Seq,
			"mode": i.Mode, "content_hash": hex.EncodeToString(i.ContentHash[:]), "image_sha256": hex.EncodeToString(i.ImageSHA256[:]),
			"revealed": i.Revealed})
	})
	// /blocks?from=H&n=K : cüzdan taraması için ham olaylar (hex)
	mux.HandleFunc("/blocks", func(w http.ResponseWriter, r *http.Request) {
		from, _ := strconv.Atoi(r.URL.Query().Get("from"))
		cnt, _ := strconv.Atoi(r.URL.Query().Get("n"))
		if cnt <= 0 || cnt > 50 {
			cnt = 50
		}
		type blk struct {
			Height uint32   `json:"height"`
			ID     string   `json:"id"`
			Time   uint64   `json:"time"`
			Events []string `json:"events"`
		}
		var out []blk
		for h := from; h < from+cnt && uint32(h) <= n.Chain.Height(); h++ {
			b, err := n.Chain.BlockAt(uint32(h))
			if err != nil {
				break
			}
			id := b.Header.ID()
			x := blk{Height: uint32(h), ID: hex.EncodeToString(id[:]), Time: b.Header.Time, Events: []string{}}
			for _, e := range b.Events {
				x.Events = append(x.Events, hex.EncodeToString(e.Marshal()))
			}
			out = append(out, x)
		}
		js(w, out)
	})
	mux.HandleFunc("/event", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			fail(w, 405, "POST gerekir")
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, chain.BodySize+chain.MaxNoteBytes+chain.MaxPrivateContent+chain.TrailerSize+1024))
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		if b, err := hex.DecodeString(strings.TrimSpace(string(raw))); err == nil {
			raw = b
		}
		e, err := chain.UnmarshalEvent(raw)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		if err := n.SubmitEvent(e); err != nil {
			fail(w, 422, err.Error())
			return
		}
		id := e.ID()
		js(w, map[string]any{"event_id": hex.EncodeToString(id[:])})
	})
	mux.HandleFunc("/mempool", func(w http.ResponseWriter, r *http.Request) {
		var ids []string
		for _, e := range n.Pool.Events() {
			id := e.ID()
			ids = append(ids, hex.EncodeToString(id[:]))
		}
		js(w, map[string]any{"count": len(ids), "events": ids})
	})
	return mux
}
