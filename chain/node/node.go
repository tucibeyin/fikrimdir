package node

import (
	"context"
	crand "crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

// Config, düğüm ayarlarıdır.
type Config struct {
	Params         *chain.Params
	DataDir        string
	Listen         string   // "" = dinleme yok (örn. madenci nodeD)
	Seeds          []string // host:port
	Mine           bool
	Logf           func(string, ...any)
	MaxOut         int      // 0 = varsayılan
	MaxIn          int      // 0 = varsayılan (maxInbound)
	Workers        int      // madencilik iş parçacığı; 0 = tüm çekirdekler
	MinerPub       [32]byte // ödülün gideceği adres (Mine açıksa zorunlu; özel anahtar düğümde bulunmaz)
	MinerMsg       string   // COINBASE notu (≤ chain.MaxCoinbaseMsg bayt)
	NoDiscover     bool
	MaxReorg       uint32 // 0 = varsayılan (chain.MaxReorgDepth); bölünmeden sonra birleşme için operatör artırabilir
	CheckpointURL  string // isteğe bağlı: kontrol noktası kaynağı (https; 10 dk'da bir çekilir, CheckpointFile'a yazılır)
	CheckpointFile string // isteğe bağlı: Bitcoin'de onaylı çıpalardan üretilen kontrol noktaları ("yükseklik kimlik" satırları)
	LegacySync     bool   // yalnız test: headers-first duyurulmaz/kabul edilmez (eski sürümle uyumluluğu denemek için)
}

type Node struct {
	pwg   sync.WaitGroup // eş döngüleri
	P     *chain.Params
	Chain *chain.Chain
	Pool  *Mempool
	Store *Store
	cfg   Config
	logf  func(string, ...any)

	nonce      uint64
	listenPort int
	ln         net.Listener

	mu          sync.Mutex
	peers       map[*peer]struct{}
	addrs       *addrBook // bilinen dinleyen adresler (tried/fresh, peers.json'a kalıcı)
	orphans     map[chain.Hash]*chain.Block
	orphanOrder []chain.Hash // geliş sırası (en eskiyi atmak için)
	orphanBytes int
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	tipCh       chan struct{}
	inflight    *inflightSet // getdata ile istenmiş, gelmemiş bloklar
	hdrBatches  atomic.Int64 // alınan 'headers' yanıtı sayısı (headers-first kullanıldığını izler/test eder)
}

func New(cfg Config) (*Node, error) {
	if cfg.Logf == nil {
		cfg.Logf = log.Printf
	}
	st, err := OpenStore(filepath.Join(cfg.DataDir, "chain.db"))
	if err != nil {
		return nil, err
	}
	if err := st.ResetContent(); err != nil { // türev kova: aşağıdaki oynatma yeniden kurar
		st.Close()
		return nil, err
	}
	ch := chain.New(cfg.Params)
	if cfg.MaxReorg > 0 {
		ch.MaxReorg = cfg.MaxReorg
	}
	ch.Content = st
	ch.Loader = st.LoaderByID
	// diskten tekrar oynat (PoW doğrulaması atlanır: kendi yazdığımız veri)
	count, loadStart := 0, time.Now()
	err = st.LoadMain(func(b *chain.Block) error {
		count++
		return ch.AddBlockTrusted(b)
	})
	if err != nil {
		st.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	n := &Node{P: cfg.Params, Chain: ch, Store: st, cfg: cfg, logf: cfg.Logf, nonce: randNonce(),
		peers: map[*peer]struct{}{}, addrs: newAddrBook(addrBookPath(cfg.DataDir)),
		orphans: map[chain.Hash]*chain.Block{}, ctx: ctx, cancel: cancel, tipCh: make(chan struct{}, 1), inflight: newInflightSet()}
	n.addrs.load()
	n.Pool = NewMempool(ch)
	ch.OnTip = func(fork uint32, blocks []*chain.Block) error {
		if ctx.Err() != nil {
			return errors.New("düğüm durduruluyor") // depo kapanırken gelen blok: sessizce reddedilir (kapanış yarışı)
		}
		if err := st.SaveMain(fork, blocks); err != nil {
			n.logf("depo yazma hatası: %v", err)
			return err // zincir geçişi geri alır; düğüm diskte olmayan bir uca ilerlemez
		}
		select {
		case n.tipCh <- struct{}{}:
		default:
		}
		return nil
	}
	n.logf("zincir yüklendi: %d blok diskten (%s), yükseklik %d, fikir %d", count, time.Since(loadStart).Round(time.Millisecond), ch.Height(), ch.FikirCount())
	return n, nil
}

// Start, dinleme/bağlantı/madencilik döngülerini başlatır.
func (n *Node) Start() error {
	if n.cfg.Mine && n.cfg.MinerPub == ([32]byte{}) {
		return errors.New("madencilik için ödül adresi (-miner) gerekli")
	}
	if n.cfg.Mine {
		if err := chain.ValidMinerMsg([]byte(n.cfg.MinerMsg)); err != nil {
			return err
		}
	}
	if n.cfg.Listen != "" {
		ln, err := net.Listen("tcp", n.cfg.Listen)
		if err != nil {
			return err
		}
		n.ln = ln
		n.listenPort = ln.Addr().(*net.TCPAddr).Port
		n.goLoop(n.acceptLoop)
	}
	if n.cfg.CheckpointURL != "" && n.cfg.CheckpointFile == "" {
		return errors.New("-checkpoints-url için -checkpoints dosyası da gerekli")
	}
	if n.cfg.CheckpointFile != "" {
		ch, err := n.loadCheckpoints()
		if err != nil {
			return fmt.Errorf("kontrol noktası dosyası: %w", err)
		}
		if ch {
			n.logf("kontrol noktaları yüklendi: %s", checkpointSummary(n.Chain.Checkpoints()))
		}
		n.goLoop(n.checkpointLoop)
	}
	n.goLoop(n.connectLoop)
	n.goLoop(n.addrLoop)
	n.goLoop(n.syncLoop)
	n.goLoop(n.tipLoop)
	if n.cfg.Mine {
		n.goLoop(n.mineLoop)
	}
	return nil
}

func (n *Node) ListenAddr() string {
	if n.ln == nil {
		return ""
	}
	return n.ln.Addr().String()
}

// startPeer, eşin döngüsünü başlatır; Stop bunların bitmesini bekler (depo kapanırken eş goroutine'i blok işlemesin).
func (n *Node) startPeer(p *peer) {
	n.mu.Lock()
	if n.ctx.Err() != nil {
		n.mu.Unlock()
		p.close()
		return
	}
	n.pwg.Add(1)
	n.mu.Unlock()
	go func() { defer n.pwg.Done(); p.run() }()
}

func (n *Node) goLoop(f func()) { n.wg.Add(1); go func() { defer n.wg.Done(); f() }() }

func (n *Node) Stop() {
	n.cancel()
	if n.ln != nil {
		n.ln.Close()
	}
	n.mu.Lock()
	for p := range n.peers {
		p.close()
	}
	n.mu.Unlock()
	n.wg.Wait()
	n.pwg.Wait()
	n.Store.Close()
}

// AcceptBlock, bloğu zincire ekler; dallanan yetim blokları dener.
func (n *Node) AcceptBlock(b *chain.Block) error {
	if err := n.Chain.AddBlock(b); err != nil {
		return err
	}
	n.tryOrphans(b.Header.ID())
	return nil
}

// addOrphan, ebeveyni bilinmeyen bloğu tamponlar; sayı ve toplam bayt sınırlıdır, dolunca en eski atılır.
func (n *Node) addOrphan(b *chain.Block) {
	n.mu.Lock()
	defer n.mu.Unlock()
	id := b.Header.ID()
	if _, ok := n.orphans[id]; ok {
		return
	}
	size := b.BodySize()
	for len(n.orphanOrder) > 0 && (len(n.orphans) >= maxOrphans || n.orphanBytes+size > maxOrphanBytes) {
		n.dropOrphanLocked(n.orphanOrder[0])
	}
	n.orphans[id] = b
	n.orphanOrder = append(n.orphanOrder, id)
	n.orphanBytes += size
}

func (n *Node) dropOrphanLocked(id chain.Hash) {
	if b, ok := n.orphans[id]; ok {
		n.orphanBytes -= b.BodySize()
		delete(n.orphans, id)
	}
	for i, x := range n.orphanOrder {
		if x == id {
			n.orphanOrder = append(n.orphanOrder[:i], n.orphanOrder[i+1:]...)
			break
		}
	}
}

func (n *Node) tryOrphans(parent chain.Hash) {
	for {
		n.mu.Lock()
		var next *chain.Block
		for id, b := range n.orphans {
			if b.Header.PrevID == parent {
				next = b
				n.dropOrphanLocked(id)
				break
			}
		}
		n.mu.Unlock()
		if next == nil {
			return
		}
		if err := n.Chain.AddBlock(next); err != nil {
			return
		}
		parent = next.Header.ID()
	}
}

// tipLoop, uç değişince mempool'u yeniden doğrular.
func (n *Node) tipLoop() {
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-n.tipCh:
			n.Pool.Revalidate()
		}
	}
}

// SubmitTx, yerel işlemi (RPC) mempool'a ekler ve yayar.
func (n *Node) SubmitTx(t *chain.Tx) error {
	ok, err := n.Pool.Add(t)
	if err != nil {
		return err
	}
	if ok {
		n.relay(invTx, t.ID(), nil)
	}
	return nil
}

// relay, yeni nesneyi kaynak eş dışındaki hazır eşlere duyurur.
func (n *Node) relay(kind byte, id chain.Hash, except *peer) {
	msg := append([]byte{kind}, id[:]...)
	n.mu.Lock()
	defer n.mu.Unlock()
	for p := range n.peers {
		if p != except && p.isReady() {
			p.send("inv", msg)
		}
	}
}

// ---- eş yönetimi ----

func ipOf(a string) string { h, _, _ := net.SplitHostPort(a); return h }

func prefix16(ip string) string {
	p := net.ParseIP(ip)
	if p4 := p.To4(); p4 != nil {
		return string(p4[:2])
	}
	if len(p) == net.IPv6len {
		return string(p[:4]) // IPv6: /32 bloğu
	}
	return ip
}

func (n *Node) banIP(a string) { n.addrs.ban(ipOf(a), 24*time.Hour) }

func (n *Node) isBanned(a string) bool { return n.addrs.isBanned(ipOf(a)) }

func (n *Node) removePeer(p *peer) { n.mu.Lock(); delete(n.peers, p); n.mu.Unlock() }

// pickEvictionCandidate, gelen slotlar dolduğunda en kalabalık genel /16 grubundaki en yeni (en kısa ömürlü)
// eşi seçer. Uzun ömürlü dürüst eşler korunur; çeşitliliği artırmıyorsa nil döner. n.mu tutulu çağrılır.
func (n *Node) pickEvictionCandidate(incomingExempt bool, incomingPrefixCnt int) *peer {
	groups := map[string][]*peer{}
	for q := range n.peers {
		if !q.inbound || exempt(q.conn.RemoteAddr().String()) {
			continue
		}
		pf := prefix16(ipOf(q.conn.RemoteAddr().String()))
		groups[pf] = append(groups[pf], q)
	}
	var bestGroup []*peer
	var bestNewest time.Time
	for _, grp := range groups {
		newest := grp[0].connectedAt
		for _, q := range grp[1:] {
			if q.connectedAt.After(newest) {
				newest = q.connectedAt
			}
		}
		if len(grp) > len(bestGroup) || (len(grp) == len(bestGroup) && newest.After(bestNewest)) {
			bestGroup = grp
			bestNewest = newest
		}
	}
	if len(bestGroup) == 0 {
		return nil
	}
	// Muaf (WireGuard/yerel) eş her zaman genel bir eşin yerine girebilir; genel eş yalnız
	// daha kalabalık bir /16 grubunu küçültüp çeşitliliği kesin artırıyorsa yer açabilir.
	if !incomingExempt && len(bestGroup) <= incomingPrefixCnt+1 {
		return nil
	}
	// Gruptaki en yeni (en düşük çalışma süreli) eşi düşür: eski dürüst bağlantılar korunur.
	victim := bestGroup[0]
	for _, q := range bestGroup[1:] {
		if q.connectedAt.After(victim.connectedAt) {
			victim = q
		}
	}
	return victim
}

func (n *Node) addPeer(c net.Conn, inbound bool, addr string) *peer {
	remote := c.RemoteAddr().String()
	ip := ipOf(remote)
	pf := prefix16(ip)
	isExempt := exempt(remote)

	var victim *peer
	n.mu.Lock()
	cnt, sameIP, samePrefix, outPrefix := 0, 0, 0, 0
	for q := range n.peers {
		if q.inbound == inbound {
			cnt++
		}
		qRemote := q.conn.RemoteAddr().String()
		qIP := ipOf(qRemote)
		qPF := prefix16(qIP)
		if inbound && q.inbound {
			if qIP == ip {
				sameIP++
			}
			if qPF == pf {
				samePrefix++
			}
		}
		if qa := q.getAddr(); qa != "" && qa == addr && !inbound {
			n.mu.Unlock()
			return nil
		}
		if !inbound && !q.inbound && qPF == pf {
			outPrefix++
		}
	}
	max := maxOutbound
	if n.cfg.MaxOut > 0 {
		max = n.cfg.MaxOut
	}
	if inbound {
		max = maxInbound
		if n.cfg.MaxIn > 0 {
			max = n.cfg.MaxIn
		}
	}
	// Özel/loopback adresler (kendi WireGuard ağımız) /32 ve /16 kotalarından muaftır.
	if inbound && !isExempt && (sameIP >= maxInboundPerIP || samePrefix >= maxInboundPerPrefix) {
		n.mu.Unlock()
		return nil
	}
	if !inbound && (cnt >= max || (!isExempt && outPrefix >= 1)) {
		n.mu.Unlock()
		return nil
	}
	if inbound && cnt >= max {
		victim = n.pickEvictionCandidate(isExempt, samePrefix)
		if victim == nil {
			n.mu.Unlock()
			return nil
		}
		delete(n.peers, victim)
	}
	p := &peer{n: n, conn: c, addr: addr, inbound: inbound, connectedAt: time.Now(), out: make(chan *frame, 256), done: make(chan struct{})}
	n.peers[p] = struct{}{}
	n.mu.Unlock()

	if victim != nil {
		victim.close()
	}
	return p
}

func (n *Node) acceptLoop() {
	for {
		c, err := n.ln.Accept()
		if err != nil {
			return
		}
		if n.isBanned(c.RemoteAddr().String()) {
			c.Close()
			continue
		}
		p := n.addPeer(c, true, "")
		if p == nil {
			c.Close()
			continue
		}
		n.startPeer(p)
	}
}

func (n *Node) addAddr(a string) { n.addrs.add(a) }

func (n *Node) sampleAddrs(max int) []string { return n.addrs.pick(max) }

// syncLoop, headers-first eşlerde takılmış eşitlemeyi (kaybolan getdata, ölen eş) 15 sn'de bir yeniden canlandırır:
// süresi dolan yolda-blok kayıtları başka eşten yeniden istenir.
func (n *Node) syncLoop() {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-t.C:
		}
		n.mu.Lock()
		ps := make([]*peer, 0, len(n.peers))
		for p := range n.peers {
			ps = append(ps, p)
		}
		n.mu.Unlock()
		for _, p := range ps {
			p.mu.Lock()
			ok := p.ready && p.hdrs
			p.mu.Unlock()
			if ok && (p.getHeight() > n.Chain.Height() || len(n.Chain.MissingBodies(1)) > 0) {
				p.continueSync(false)
			}
		}
	}
}

// addrLoop, adres defterini periyodik olarak diske yazar ve kapanırken son kez yazar.
func (n *Node) addrLoop() {
	t := time.NewTicker(2 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-n.ctx.Done():
			if err := n.addrs.save(); err != nil {
				n.logf("peers.json yazılamadı: %v", err)
			}
			return
		case <-t.C:
			if err := n.addrs.save(); err != nil {
				n.logf("peers.json yazılamadı: %v", err)
			}
		}
	}
}

// PeerCount, hazır eş sayısıdır.
func (n *Node) PeerCount() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	c := 0
	for p := range n.peers {
		if p.isReady() {
			c++
		}
	}
	return c
}

// Connect, verilen adrese giden bağlantı kurar.
func (n *Node) Connect(addr string) error {
	if n.isBanned(addr) {
		return errors.New("yasaklı")
	}
	c, err := net.DialTimeout("tcp", addr, 8*time.Second)
	if err != nil {
		return err
	}
	p := n.addPeer(c, false, addr)
	if p == nil {
		c.Close()
		return errors.New("bağlantı sınırı veya yinelenen eş")
	}
	n.startPeer(p)
	return nil
}

func (n *Node) connectLoop() {
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-t.C:
		}
		n.mu.Lock()
		out := 0
		have := map[string]bool{}
		for p := range n.peers {
			if !p.inbound {
				out++
			}
			if pa := p.getAddr(); pa != "" {
				have[pa] = true
			}
		}
		n.mu.Unlock()
		max := maxOutbound
		if n.cfg.MaxOut > 0 {
			max = n.cfg.MaxOut
		}
		if out < max {
			cands := append([]string(nil), n.cfg.Seeds...)
			if !n.cfg.NoDiscover {
				cands = append(cands, n.sampleAddrs(20)...)
			}
			rand.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
			for _, a := range cands {
				if have[a] || (n.ListenAddr() != "" && a == n.ListenAddr()) {
					continue
				}
				if err := n.Connect(a); err == nil {
					out++
					have[a] = true
				}
				if out >= max {
					break
				}
			}
		}
		t.Reset(10 * time.Second)
	}
}

// ---- madencilik ----

func (n *Node) mineLoop() {
	n.logf("madencilik açık")
	for n.ctx.Err() == nil {
		tipID, _ := n.Chain.Tip()
		cand, err := n.Chain.NewCandidate(n.Pool.ByFee(), time.Now(), n.cfg.MinerPub, []byte(n.cfg.MinerMsg))
		if err != nil {
			n.logf("aday blok kurulamadı: %v", err)
			select {
			case <-n.ctx.Done():
			case <-time.After(5 * time.Second):
			}
			continue
		}
		deadline := time.Now().Add(30 * time.Second) // zaman ve olayları tazelemek için
		stop := func() bool {
			if n.ctx.Err() != nil || time.Now().After(deadline) {
				return true
			}
			id, _ := n.Chain.Tip()
			return id != tipID
		}
		if !n.mineParallel(cand, stop) {
			continue
		}
		if err := n.AcceptBlock(cand); err != nil {
			n.logf("kendi bloğumuz reddedildi: %v", err)
			continue
		}
		n.logf("blok bulundu: yükseklik %d, %d işlem", cand.Header.Height, len(cand.Txs))
		n.relay(invBlock, cand.Header.ID(), nil)
	}
}

// mineParallel, nonce uzayını çekirdekler arasında böler; biri bulunca diğerleri durur.
func (n *Node) mineParallel(cand *chain.Block, stop func() bool) bool {
	w := runtime.NumCPU()
	if n.cfg.Workers > 0 {
		w = n.cfg.Workers
	}
	// Her aday blok için rastgele başlangıç: zaman damgası MTP+1'e sıkışıp başlık aynı kalırsa, 30 sn'lik döngü
	// her seferinde aynı nonce'ları baştan denemesin.
	var rb [8]byte
	_, _ = crand.Read(rb[:])
	base := binary.BigEndian.Uint64(rb[:])
	var found atomic.Bool
	var wg sync.WaitGroup
	var win chain.Header
	var once sync.Once
	for i := 0; i < w; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			h := cand.Header
			if chain.MineHeaderStride(&h, base+uint64(i), uint64(w), func() bool { return found.Load() || stop() }) {
				once.Do(func() { win = h; found.Store(true) })
			}
		}(i)
	}
	wg.Wait()
	if !found.Load() {
		return false
	}
	cand.Header = win
	return true
}
