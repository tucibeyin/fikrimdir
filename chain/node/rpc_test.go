package node

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
