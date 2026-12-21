package node

import (
	"errors"
	"fmt"
	"os"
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

// checkpointLoop, dosyayı dakikada bir yeniden okur (nodeDE çıpa işi yeni onaylı çıpa yazdıkça tablo büyür).
func (n *Node) checkpointLoop() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-t.C:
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
