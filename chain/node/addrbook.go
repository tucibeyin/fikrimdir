package node

import (
	"encoding/json"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	maxFreshAddrs = 1000
	maxTriedAddrs = 256
	maxPerPrefix  = 8 // tek bir /16 alt ağdan en çok bu kadar yeni adres (adres havuzunu tek kaynağın doldurması engellenir)
)

// addrBook, bilinen eş adreslerini ikiye ayırır (Bitcoin'deki new/tried ayrımının sade hâli):
//
//	tried: el sıkışmayı gerçekten tamamladığımız adresler (güvenilir)
//	fresh: yalnızca söylenti (addr mesajı) ile duyduklarımız
//
// Bağlanırken önce tried denenir; fresh yalnızca tamamlayıcıdır. Kötü niyetli bir eşin addr ile doldurduğu IP'ler
// tried'a ancak gerçekten bağlanıp el sıkışırsa girer. Her iki küme de diske yazılır (peers.json), yeniden
// başlayınca düğüm yalnız tohum adreslerine bağımlı kalmaz.
type addrBook struct {
	mu     sync.Mutex
	path   string
	tried  map[string]time.Time
	fresh  map[string]time.Time
	banned map[string]time.Time // IP -> yasak bitişi (yeniden başlatmada korunur)
}

func newAddrBook(path string) *addrBook {
	return &addrBook{path: path, tried: map[string]time.Time{}, fresh: map[string]time.Time{}, banned: map[string]time.Time{}}
}

// exempt, özel/loopback adreslerdir (WireGuard ağı gibi kendi altyapımız): /16 kotasına tabi değildir.
func exempt(addr string) bool {
	ip := net.ParseIP(ipOf(addr))
	return ip == nil || ip.IsPrivate() || ip.IsLoopback()
}

func (a *addrBook) countPrefix(m map[string]time.Time, addr string) int {
	n, pf := 0, prefix16(ipOf(addr))
	for x := range m {
		if prefix16(ipOf(x)) == pf {
			n++
		}
	}
	return n
}

// add, söylentiyle duyulan adresi ekler (geçersiz, kendi, kotayı aşan ya da zaten bilinen adres sessizce atılır).
func (a *addrBook) add(addr string) {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.tried[addr]; ok {
		return
	}
	if _, ok := a.fresh[addr]; ok {
		a.fresh[addr] = time.Now()
		return
	}
	if len(a.fresh) >= maxFreshAddrs || (!exempt(addr) && a.countPrefix(a.fresh, addr) >= maxPerPrefix) {
		return
	}
	a.fresh[addr] = time.Now()
}

// markTried, el sıkışması tamamlanan adresi güvenilir kümeye taşır.
func (a *addrBook) markTried(addr string) {
	if addr == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.fresh, addr)
	if _, ok := a.tried[addr]; !ok {
		// tek bir /16 alt ağı tried kümesini dolduramasın: kota doluysa aynı /16'nın en eskisi yerini bırakır
		if !exempt(addr) && a.countPrefix(a.tried, addr) >= maxPerPrefix {
			a.evictOldest(func(x string) bool { return prefix16(ipOf(x)) == prefix16(ipOf(addr)) })
		}
		if len(a.tried) >= maxTriedAddrs {
			a.evictOldest(func(string) bool { return true })
		}
	}
	a.tried[addr] = time.Now()
}

// evictOldest, koşula uyan en eski tried adresini siler (mu tutulurken çağrılır).
func (a *addrBook) evictOldest(match func(string) bool) {
	var oldest string
	for x, t := range a.tried {
		if match(x) && (oldest == "" || t.Before(a.tried[oldest])) {
			oldest = x
		}
	}
	if oldest != "" {
		delete(a.tried, oldest)
	}
}

// pick, en çok max adres verir: önce tried (rastgele sırada), kalanı fresh ile doldurulur.
func (a *addrBook) pick(max int) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	shuffled := func(m map[string]time.Time) []string {
		out := make([]string, 0, len(m))
		for x := range m {
			out = append(out, x)
		}
		rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
		return out
	}
	out := shuffled(a.tried)
	if len(out) > max {
		return out[:max]
	}
	for _, x := range shuffled(a.fresh) {
		if len(out) >= max {
			break
		}
		out = append(out, x)
	}
	return out
}

func (a *addrBook) size() (tried, fresh int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.tried), len(a.fresh)
}

type addrFile struct {
	Tried  []string         `json:"tried"`
	Fresh  []string         `json:"fresh"`
	Banned map[string]int64 `json:"banned,omitempty"` // IP -> yasak bitişi (unix)
}

// ban, IP'yi d süreyle yasaklar.
func (a *addrBook) ban(ip string, d time.Duration) {
	a.mu.Lock()
	a.banned[ip] = time.Now().Add(d)
	a.mu.Unlock()
}

// isBanned, IP'nin yasaklı olup olmadığını söyler (süresi dolan yasak kaldırılır).
func (a *addrBook) isBanned(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	t, ok := a.banned[ip]
	if ok && time.Now().After(t) {
		delete(a.banned, ip)
		return false
	}
	return ok
}

// save, adresleri atomik yazar (geçici dosya + rename).
func (a *addrBook) save() error {
	if a.path == "" {
		return nil
	}
	a.mu.Lock()
	f := addrFile{}
	for x := range a.tried {
		f.Tried = append(f.Tried, x)
	}
	for x := range a.fresh {
		f.Fresh = append(f.Fresh, x)
	}
	now := time.Now()
	f.Banned = map[string]int64{}
	for ip, until := range a.banned {
		if until.After(now) {
			f.Banned[ip] = until.Unix()
		}
	}
	a.mu.Unlock()
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	tmp := a.path + ".new"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.path)
}

// load, kayıtlı adresleri okur (dosya yoksa ya da bozuksa sessizce boş başlar; adresler doğrulama gerektirmez,
// bağlanırken zaten sınanır).
func (a *addrBook) load() {
	if a.path == "" {
		return
	}
	raw, err := os.ReadFile(a.path)
	if err != nil {
		return
	}
	var f addrFile
	if json.Unmarshal(raw, &f) != nil {
		return
	}
	now := time.Now()
	a.mu.Lock()
	for ip, until := range f.Banned {
		if t := time.Unix(until, 0); t.After(now) {
			a.banned[ip] = t
		}
	}
	a.mu.Unlock()
	for _, x := range f.Tried {
		if _, _, err := net.SplitHostPort(x); err == nil && len(a.tried) < maxTriedAddrs {
			a.tried[x] = now
		}
	}
	for _, x := range f.Fresh {
		a.add(x)
	}
}

func addrBookPath(dataDir string) string { return filepath.Join(dataDir, "peers.json") }
