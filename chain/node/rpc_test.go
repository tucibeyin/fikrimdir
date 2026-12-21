package node

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tucibeyin/fikrimdir/chain"
)

func TestRPCBlockSummary(t *testing.T) {
	m := mk(t, t.TempDir(), "", nil, true)
	defer m.Stop()
	waitFor(t, "ilk blok", func() bool { return m.Chain.Height() >= 1 })
	srv := httptest.NewServer(m.RPCHandler())
	defer srv.Close()

	get := func(path string) (int, map[string]any) {
		r, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var v map[string]any
		_ = json.NewDecoder(r.Body).Decode(&v)
		return r.StatusCode, v
	}
	code, b := get("/block/1")
	if code != 200 || b["height"].(float64) != 1 {
		t.Fatalf("blok 1: %d %v", code, b)
	}
	txs := b["txs"].([]any)
	if len(txs) == 0 || !txs[0].(map[string]any)["coinbase"].(bool) {
		t.Fatalf("ilk işlem coinbase olmalı: %v", txs)
	}
	if code, byID := get("/block/" + b["id"].(string)); code != 200 || byID["id"] != b["id"] {
		t.Fatalf("kimlikle sorgu: %d", code)
	}
	if code, _ := get("/block/99999"); code != 404 {
		t.Fatalf("olmayan blok 404 olmalı, %d", code)
	}
	if code, _ := get("/block/xyz"); code != 400 {
		t.Fatalf("geçersiz girdi 400 olmalı, %d", code)
	}
}

func TestRPCProofErrors(t *testing.T) {
	m := mk(t, t.TempDir(), "", nil, false)
	defer m.Stop()
	srv := httptest.NewServer(m.RPCHandler())
	defer srv.Close()
	for path, want := range map[string]int{
		"/proof/zz":                                    400,
		"/proof/" + strings.Repeat("ab", 32):           404,
		"/proof/" + strings.Repeat("ab", 32) + "?to=x": 404, // fikir yoksa önce 404
	} {
		r, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != want {
			t.Errorf("%s: %d, beklenen %d", path, r.StatusCode, want)
		}
	}
}

func TestRPCContentAndMedia(t *testing.T) {
	m := mk(t, t.TempDir(), "", nil, true)
	defer m.Stop()
	waitFor(t, "ilk blok", func() bool { return m.Chain.Height() >= 1 })
	srv := httptest.NewServer(m.RPCHandler())
	defer srv.Close()

	_, priv, _ := ed25519.GenerateKey(nil)
	var owner [32]byte
	copy(owner[:], priv.Public().(ed25519.PublicKey))
	img, aud := bytes.Repeat([]byte{7}, 3000), bytes.Repeat([]byte{8}, 500)
	text := []byte("medya testi")
	rec := chain.Record{Kind: chain.RecNew, Mode: chain.ModePublic, ContentHash: chain.SHA256(text), NoteLen: 2,
		ContentLen: uint32(len(text)), ImageLen: uint32(len(img)), AudioLen: uint32(len(aud)),
		Payload: append(append(append([]byte("no"), text...), img...), aud...)}
	tx := &chain.Tx{Kind: chain.KindNormal, Outputs: []chain.Output{{Owner: owner, Rec: rec}}}
	tx.Sigs = make([][64]byte, 1)
	tx.Mine()
	tx.SignInput(0, priv, chain.TestnetMagic)
	if err := m.SubmitTx(tx); err != nil {
		t.Fatal(err)
	}
	id := chain.DeriveFikirID(tx.ID(), 0).String()
	waitFor(t, "fikir zincirde", func() bool {
		r, err := http.Get(srv.URL + "/content/" + id)
		if err != nil {
			return false
		}
		r.Body.Close()
		return r.StatusCode == 200
	})
	get := func(path string) (int, []byte, string) {
		r, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, b, r.Header.Get("Content-Type")
	}
	code, body, _ := get("/content/" + id)
	var meta map[string]any
	if code != 200 || json.Unmarshal(body, &meta) != nil || meta["image_bytes"].(float64) != 3000 || meta["audio_bytes"].(float64) != 500 {
		t.Fatalf("içerik özeti: %d %s", code, body)
	}
	if _, ok := meta["image"]; ok {
		t.Fatal("içerik özeti ortam baytı taşımamalı")
	}
	if code, b, ct := get("/media/" + id + "/image"); code != 200 || !bytes.Equal(b, img) || ct != "application/octet-stream" {
		t.Fatalf("görsel: %d %d bayt %s", code, len(b), ct)
	}
	if code, b, _ := get("/media/" + id + "/audio"); code != 200 || !bytes.Equal(b, aud) {
		t.Fatalf("ses: %d", code)
	}
	if code, _, _ := get("/media/" + id + "/video"); code != 400 {
		t.Fatalf("geçersiz tür 400 olmalı: %d", code)
	}
	if code, _, _ := get("/media/zz/image"); code != 400 {
		t.Fatalf("geçersiz kimlik 400 olmalı: %d", code)
	}
}

// /snapshot: çalışan düğümden alınan kopya açılabilir ve zincir bloklarını içerir.
func TestRPCSnapshotOpens(t *testing.T) {
	m := mk(t, t.TempDir(), "", nil, true)
	defer m.Stop()
	waitFor(t, "ilk blok", func() bool { return m.Chain.Height() >= 1 })
	srv := httptest.NewServer(m.RPCHandler())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/snapshot")
	if err != nil || r.StatusCode != 200 {
		t.Fatal("snapshot alınamadı", err)
	}
	defer r.Body.Close()
	path := filepath.Join(t.TempDir(), "snap.db")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(f, r.Body); err != nil {
		t.Fatal(err)
	}
	f.Close()
	st, err := OpenStore(path)
	if err != nil {
		t.Fatal("kopya açılamadı:", err)
	}
	defer st.Close()
	n := 0
	if err := st.LoadMain(func(*chain.Block) error { n++; return nil }); err != nil || n < 1 {
		t.Fatalf("kopyada blok yok: %d %v", n, err)
	}
}
