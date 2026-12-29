package node

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

// loadCheckpoints, kontrol noktası dosyasını okuyup zincire uygular. Dosya yoksa tablo değişmez (hata değildir:
// dağıtım henüz gelmemiş olabilir). Zincirle çelişen dosya reddedilir.
func (n *Node) loadCheckpoints() (changed bool, err error) {
	f, err := os.Open(n.cfg.CheckpointFile)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer f.Close()
	m, err := chain.ParseCheckpoints(f)
	if err != nil {
		return false, err
	}
	old := n.Chain.Checkpoints()
	if len(m) == len(old) {
		same := true
		for h, id := range m {
			if old[h] != id {
				same = false
				break
			}
		}
		if same {
			return false, nil
		}
	}
	if err := n.Chain.SetCheckpoints(m); err != nil {
		return false, err
	}
	return true, nil
}

const (
	checkpointMaxBytes   = 64 << 10
	checkpointFetchEvery = 10 * time.Minute
	checkpointMinDepth   = 6 // dışarıdan gelen yeni nokta, uçtan en az bu kadar derinde olmalı
)

// fetchCheckpoints, kontrol noktası kaynağından (https; virgülle ayrılmış birden fazla yedek adres verilebilir)
// tabloyu çeker ve yalnız GÜVENLİYSE dosyaya yazar: biçim geçerli olmalı ve tablo yalnız büyümeli (mevcut hiçbir nokta
// kalkamaz ya da değişemez). Kaynak ele geçse bile kimse mevcut kontrol noktasını silemez; zincirle çelişen yeni nokta
// ise SetCheckpoints'te reddedilir. İlk kaynak başarısız olursa sıradaki yedek denenir.
func (n *Node) fetchCheckpoints() error {
	var urls []string
	for _, s := range strings.Split(n.cfg.CheckpointURL, ",") {
		if s = strings.TrimSpace(s); s != "" {
			urls = append(urls, s)
		}
	}
	if len(urls) == 0 {
		return errors.New("kontrol noktası adresi boş")
	}
	var lastErr error
	for _, rawURL := range urls {
		if err := n.fetchCheckpointsFrom(rawURL); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return lastErr
}

func (n *Node) fetchCheckpointsFrom(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Hostname() != "127.0.0.1") {
		return errors.New("kontrol noktası adresi https olmalı")
	}
	cl := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(req *http.Request, _ []*http.Request) error {
		if req.URL.Scheme != "https" && req.URL.Hostname() != "127.0.0.1" {
			return errors.New("https dışı yönlendirme reddedildi")
		}
		return nil
	}}
	resp, err := cl.Get(rawURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, checkpointMaxBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > checkpointMaxBytes {
		return errors.New("yanıt çok büyük")
	}
	m, err := chain.ParseCheckpoints(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	for h, id := range n.Chain.Checkpoints() {
		if m[h] != id {
			return fmt.Errorf("kaynak mevcut kontrol noktasını (yükseklik %d) kaldırıyor ya da değiştiriyor: reddedildi", h)
		}
	}
	m, err = n.Chain.FilterNewCheckpoints(m, checkpointMinDepth) // yalnız bildiğimiz ve yeterince derin noktalar
	if err != nil {
		return err
	}
	raw = []byte(chain.FormatCheckpoints(m))
	if cur, err := os.ReadFile(n.cfg.CheckpointFile); err == nil && bytes.Equal(cur, raw) {
		return nil // değişiklik yok: gereksiz disk yazımı yok
	}
	dir := filepath.Dir(n.cfg.CheckpointFile)
	tmp, err := os.CreateTemp(dir, ".ckpt-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), n.cfg.CheckpointFile)
}

// checkpointLoop, dosyayı dakikada bir yeniden okur (nodeDE çıpa işi yeni onaylı çıpa yazdıkça tablo büyür);
// CheckpointURL varsa kaynak 10 dakikada bir çekilip dosyaya yazılır.
func (n *Node) checkpointLoop() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	var lastFetch time.Time
	if n.cfg.CheckpointURL != "" { // açılışta hemen: yeni düğüm dosyasız başlamasın
		lastFetch = time.Now()
		if err := n.fetchCheckpoints(); err != nil {
			n.logf("kontrol noktası kaynağı alınamadı: %v", err)
		} else if ch, err := n.loadCheckpoints(); err != nil {
			n.logf("kontrol noktası dosyası reddedildi: %v", err)
		} else if ch {
			n.logf("kontrol noktaları güncellendi: %s", checkpointSummary(n.Chain.Checkpoints()))
		}
	}
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-t.C:
			if n.cfg.CheckpointURL != "" && time.Since(lastFetch) >= checkpointFetchEvery {
				lastFetch = time.Now()
				if err := n.fetchCheckpoints(); err != nil {
					n.logf("kontrol noktası kaynağı alınamadı: %v", err)
				}
			}
			if ch, err := n.loadCheckpoints(); err != nil {
				n.logf("kontrol noktası dosyası reddedildi: %v", err)
			} else if ch {
				n.logf("kontrol noktaları güncellendi: %s", checkpointSummary(n.Chain.Checkpoints()))
			}
		}
	}
}

func checkpointSummary(m map[uint32]chain.Hash) string {
	var max uint32
	for h := range m {
		if h > max {
			max = h
		}
	}
	return fmt.Sprintf("%d nokta, en yüksek %d", len(m), max)
}
