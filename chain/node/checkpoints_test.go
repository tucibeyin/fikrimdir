package node

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tucibeyin/fikrimdir/chain"
)

func TestFetchCheckpointsOnlyGrowsAndMatchesChain(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "checkpoints.txt")
	body := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer srv.Close()
	n := mkCfg(t, Config{Params: chain.TestParams(), DataDir: dir, Logf: t.Logf, NoDiscover: true,
		CheckpointFile: file, CheckpointURL: srv.URL})
	defer n.Stop()
	id1 := strings.Repeat("11", 32)
	id2 := strings.Repeat("22", 32)

	body = "5 " + id1 + "\n"
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatal(err)
	}
	if ch, err := n.loadCheckpoints(); err != nil || !ch {
		t.Fatalf("dosya yüklenmeli: %v %v", ch, err)
	}
	if got := n.Chain.Checkpoints(); len(got) != 1 {
		t.Fatalf("1 nokta bekleniyordu: %v", got)
	}
	body = "5 " + id1 + "\n10 " + id2 + "\n" // büyüme kabul
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatalf("büyüyen tablo kabul edilmeli: %v", err)
	}
	body = "10 " + id2 + "\n" // nokta kaldırma reddedilir
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("nokta kaldıran kaynak reddedilmeli")
	}
	body = "5 " + id2 + "\n10 " + id2 + "\n" // değiştirme reddedilir
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("noktayı değiştiren kaynak reddedilmeli")
	}
	body = "bozuk"
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("bozuk biçim reddedilmeli")
	}
}

func TestCheckpointURLNeedsHTTPS(t *testing.T) {
	n := mkCfg(t, Config{Params: chain.TestParams(), DataDir: t.TempDir(), Logf: t.Logf, NoDiscover: true,
		CheckpointFile: filepath.Join(t.TempDir(), "c.txt"), CheckpointURL: "http://example.com/x"})
	defer n.Stop()
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("http (yerel olmayan) reddedilmeli")
	}
}
