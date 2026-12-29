package node

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func idAt(t *testing.T, n *Node, h uint32) string {
	t.Helper()
	b, err := n.Chain.BlockAt(h)
	if err != nil {
		t.Fatal(err)
	}
	id := b.Header.ID()
	return fmt.Sprintf("%x", id[:])
}

func TestFetchCheckpointsOnlyGrowsAndMatchesChain(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "checkpoints.txt")
	body := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer srv.Close()
	n := mkCfg(t, Config{DataDir: dir, Mine: true, MinerPub: [32]byte{9}, CheckpointFile: file, CheckpointURL: srv.URL})
	defer n.Stop()
	waitFor(t, "10 blok", func() bool { return n.Chain.Height() >= 10 })
	id2, id3 := idAt(t, n, 2), idAt(t, n, 3)

	body = "2 " + id2 + "\n"
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatal(err)
	}
	if ch, err := n.loadCheckpoints(); err != nil || !ch {
		t.Fatalf("dosya yüklenmeli: %v %v", ch, err)
	}
	body = "2 " + id2 + "\n3 " + id3 + "\n" // büyüme kabul
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatalf("büyüyen tablo kabul edilmeli: %v", err)
	}
	body = "3 " + id3 + "\n" // nokta kaldırma reddedilir
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("nokta kaldıran kaynak reddedilmeli")
	}
	if _, err := n.loadCheckpoints(); err != nil {
		t.Fatal(err)
	}
	body = "2 " + id3 + "\n" // değiştirme reddedilir
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("noktayı değiştiren kaynak reddedilmeli")
	}
	body = "2 " + id2 + "\n3 " + id3 + "\n99999 " + strings.Repeat("ab", 32) + "\n" // gelecek yükseklik enjeksiyonu
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatalf("gelecek nokta yok sayılmalı, tablo reddedilmemeli: %v", err)
	}
	if _, err := n.loadCheckpoints(); err != nil {
		t.Fatal(err)
	}
	for h := range n.Chain.Checkpoints() {
		if h > 50 {
			t.Fatalf("gelecekteki nokta uygulandı: %d", h)
		}
	}
	body = "bozuk"
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("bozuk biçim reddedilmeli")
	}
}

func TestCheckpointURLNeedsHTTPSAndNoDowngradeRedirect(t *testing.T) {
	n := mkCfg(t, Config{CheckpointFile: filepath.Join(t.TempDir(), "c.txt"), CheckpointURL: "http://example.com/x"})
	defer n.Stop()
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("http (yerel olmayan) reddedilmeli")
	}
	// kaynak yerel (izinli) ama düz HTTP'ye yönlendiriyor: istemci takip etmez
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/plain", http.StatusFound)
	}))
	defer redir.Close()
	n2 := mkCfg(t, Config{CheckpointFile: filepath.Join(t.TempDir(), "c.txt"), CheckpointURL: redir.URL})
	defer n2.Stop()
	err := n2.fetchCheckpoints()
	if err == nil || !strings.Contains(err.Error(), "yönlendirme") {
		t.Fatalf("https dışı yönlendirme reddedilmeli: %v", err)
	}
}

func TestFetchCheckpointsFallbackURL(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "checkpoints.txt")
	failStatus := http.StatusInternalServerError
	badBody := "bozuk"
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(failStatus)
		fmt.Fprint(w, badBody)
	}))
	defer primary.Close()
	goodBody := ""
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, goodBody)
	}))
	defer mirror.Close()

	n := mkCfg(t, Config{
		DataDir:        dir,
		Mine:           true,
		MinerPub:       [32]byte{9},
		CheckpointFile: file,
		CheckpointURL:  primary.URL + " , " + mirror.URL,
	})
	defer n.Stop()
	waitFor(t, "10 blok", func() bool { return n.Chain.Height() >= 10 })
	id2, id3 := idAt(t, n, 2), idAt(t, n, 3)

	// 1. kaynak 500 dönünce 2. (yedek) kaynaktan yüklemeli
	goodBody = "2 " + id2 + "\n"
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatalf("yedek kaynaktan yüklenmeli: %v", err)
	}
	if ch, err := n.loadCheckpoints(); err != nil || !ch {
		t.Fatalf("dosya yüklenmeli: %v %v", ch, err)
	}

	// 1. kaynak 200 dönüp mevcut noktayı silmeye çalışsa bile 2. kaynağa geçmeli
	failStatus = http.StatusOK
	badBody = "3 " + id3 + "\n"
	goodBody = "2 " + id2 + "\n3 " + id3 + "\n"
	if err := n.fetchCheckpoints(); err != nil {
		t.Fatalf("geçersiz 1. kaynaktan 2. kaynağa düşmeli: %v", err)
	}
	if ch, err := n.loadCheckpoints(); err != nil || !ch {
		t.Fatalf("güncellenen dosya yüklenmeli: %v %v", ch, err)
	}
	if len(n.Chain.Checkpoints()) != 2 {
		t.Fatalf("2 kontrol noktası bekleniyor, %d var", len(n.Chain.Checkpoints()))
	}

	// İki kaynak da geçersizse hata dönmeli
	goodBody = "bozuk"
	if err := n.fetchCheckpoints(); err == nil {
		t.Fatal("tüm kaynaklar başarısızken hata bekleniyor")
	}
}
