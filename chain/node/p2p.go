package node

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

const (
	protoVersion   = 1
	maxPayload     = chain.MaxBlockBody + 1024
	maxInv         = 500
	maxHeaders     = 500 // tek 'headers' yanıtındaki başlık sayısı (500×92 B ≈ 46 KB)
	syncWindow     = 16  // aynı anda yolda tutulan gövde sayısı (headers-first eşitleme)
	maxAddrs       = 100
	maxInbound          = 64
	maxInboundPerIP     = 4 // tek bir genel IP (/32) için gelen üst sınır
	maxInboundPerPrefix = 8 // tek bir genel /16 alt ağı (CGNAT/VPS bloğu) için gelen üst sınır
	maxOutbound         = 8
	maxOrphans     = 100
	maxOrphanBytes = 48 << 20 // yetim tamponunun toplam üst sınırı (1 GB RAM'li düğümlerde güvenli)
	banThreshold   = 100
	handshakeWait  = 10 * time.Second
	idleTimeout    = 5 * time.Minute
	pingEvery      = 2 * time.Minute
	byteBudget     = 8 << 20 // peer başına saniyede ortalama bayt hakkı (üst sınır 32 MiB burst: 16 MiB blok sığar)
)

const (
	invTx    = 1
	invBlock = 2
)

type frame struct {
	cmd     string
	payload []byte
}

func writeFrame(w io.Writer, magic [5]byte, cmd string, payload []byte) error {
	hdr := make([]byte, 24)
	copy(hdr, magic[:])
	copy(hdr[5:16], cmd)
	binary.BigEndian.PutUint32(hdr[16:], uint32(len(payload)))
	sum := sha256.Sum256(payload)
	copy(hdr[20:], sum[:4])
	_, err := w.Write(append(hdr, payload...))
	return err
}

func readFrame(r io.Reader, magic [5]byte) (*frame, error) {
	hdr := make([]byte, 24)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	if !bytes.Equal(hdr[:5], magic[:]) {
		return nil, errors.New("yanlış ağ sihirli baytı")
	}
	n := binary.BigEndian.Uint32(hdr[16:])
	if n > maxPayload {
		return nil, errors.New("çerçeve çok büyük")
	}
	p := make([]byte, n)
	if _, err := io.ReadFull(r, p); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(p)
	if !bytes.Equal(sum[:4], hdr[20:24]) {
		return nil, errors.New("sağlama toplamı hatalı")
	}
	return &frame{cmd: strings.TrimRight(string(hdr[5:16]), "\x00"), payload: p}, nil
}

type peer struct {
	n           *Node
	conn        net.Conn
	addr        string // eşin dinleme adresi (biliniyorsa)
	inbound     bool
	connectedAt time.Time
	out         chan *frame
	done        chan struct{}
	once        sync.Once

	mu       sync.Mutex
	ban      int
	height   uint32
	nonce    uint64
	ready    bool
	budget   float64
	lastFill time.Time
	tail     chain.Hash // son istenen blok toplu işinin son kimliği (eski getblocks akışı)
	hdrs     bool       // eş headers-first (getheaders/headers) destekliyor
	lastGB   time.Time  // getblocks için hız sınırı
	lastGH   time.Time  // getheaders için ayrı hız sınırı (el sıkışma yarışında biri ötekini yutmasın)
}

func (p *peer) getAddr() string { p.mu.Lock(); defer p.mu.Unlock(); return p.addr }

func (p *peer) isReady() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.ready }

func (p *peer) close() { p.once.Do(func() { close(p.done); p.conn.Close() }) }

func (p *peer) send(cmd string, payload []byte) {
	select {
	case p.out <- &frame{cmd, payload}:
	default: // kuyruk dolu: yavaş eş, bağlantıyı kes
		p.close()
	}
}

// sendWait, toplu yanıtlarda kuyruk dolarsa bağlantıyı kesmek yerine bekler.
func (p *peer) sendWait(cmd string, payload []byte) {
	select {
	case p.out <- &frame{cmd, payload}:
	case <-p.done:
	case <-time.After(30 * time.Second):
		p.close()
	}
}

func (p *peer) misbehave(score int) {
	p.mu.Lock()
	p.ban += score
	b := p.ban
	p.mu.Unlock()
	if b >= banThreshold {
		p.n.banIP(p.conn.RemoteAddr().String())
		p.close()
	}
}

func (p *peer) spend(n int) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	p.budget += now.Sub(p.lastFill).Seconds() * byteBudget
	if p.budget > 4*byteBudget {
		p.budget = 4 * byteBudget
	}
	p.lastFill = now
	p.budget -= float64(n)
	return p.budget >= 0
}

func (p *peer) writeLoop() {
	t := time.NewTicker(pingEvery)
	defer t.Stop()
	for {
		select {
		case f := <-p.out:
			p.conn.SetWriteDeadline(time.Now().Add(30 * time.Second))
			if writeFrame(p.conn, p.n.P.Magic, f.cmd, f.payload) != nil {
				p.close()
				return
			}
		case <-t.C:
			p.send("ping", nil)
		case <-p.done:
			return
		}
	}
}

func (n *Node) versionPayload() []byte {
	id, h := n.Chain.Tip()
	b := binary.BigEndian.AppendUint32(nil, protoVersion)
	b = binary.BigEndian.AppendUint32(b, h)
	b = append(b, id[:]...)
	b = binary.BigEndian.AppendUint64(b, n.nonce)
	b = binary.BigEndian.AppendUint16(b, uint16(n.listenPort))
	return b
}

// run, el sıkışma + mesaj döngüsüdür.
func (p *peer) run() {
	defer p.n.removePeer(p)
	defer p.close()
	go p.writeLoop()
	p.send("version", p.n.versionPayload())
	p.conn.SetReadDeadline(time.Now().Add(handshakeWait))
	for {
		f, err := readFrame(p.conn, p.n.P.Magic)
		if err != nil {
			return
		}
		if !p.spend(len(f.payload) + 24) {
			p.misbehave(50)
		}
		if !p.isReady() && f.cmd != "version" && f.cmd != "verack" {
			p.misbehave(100)
			return
		}
		if err := p.handle(f); err != nil {
			p.n.logf("eş %s: %s: %v", p.conn.RemoteAddr(), f.cmd, err)
			if !benignReject(err) {
				p.misbehave(20)
			}
		}
		select {
		case <-p.done:
			return
		default:
		}
		if p.isReady() {
			p.conn.SetReadDeadline(time.Now().Add(idleTimeout))
		}
	}
}

func (p *peer) handle(f *frame) error {
	n := p.n
	switch f.cmd {
	case "version":
		if len(f.payload) != 4+4+32+8+2 || binary.BigEndian.Uint32(f.payload) != protoVersion {
			p.close()
			return nil
		}
		p.mu.Lock()
		p.height = binary.BigEndian.Uint32(f.payload[4:])
		p.nonce = binary.BigEndian.Uint64(f.payload[40:])
		port := binary.BigEndian.Uint16(f.payload[48:])
		p.mu.Unlock()
		if p.nonce == n.nonce {
			p.close() // kendimize bağlandık
			return nil
		}
		if p.inbound && port != 0 {
			host, _, _ := net.SplitHostPort(p.conn.RemoteAddr().String())
			p.mu.Lock()
			p.addr = net.JoinHostPort(host, itoa(int(port)))
			p.mu.Unlock()
		}
		p.send("verack", nil)
		if !n.cfg.LegacySync {
			p.send("sendhdrs", nil) // headers-first desteğimiz: verack'tan hemen sonra (akış sıralı; eş verack'ı önce işler)
		}
	case "verack":
		p.mu.Lock()
		first := !p.ready
		p.ready = true
		p.lastFill = time.Now()
		p.budget = 4 * byteBudget
		h := p.height
		p.mu.Unlock()
		if first {
			if a := p.getAddr(); a != "" && !p.inbound {
				n.addrs.markTried(a) // el sıkışması tamamlandı: adres güvenilir kümeye taşınır
			}
			p.send("getaddr", nil)
			if h > n.Chain.Height() {
				if n.cfg.LegacySync {
					p.syncMore()
				} else {
					// eşin sendhdrs'i verack'ın hemen ardından gelir ve başlık eşitlemesini kendisi başlatır; gelmezse
					// (eski/başlıksız eş) kısa bir bekleyişten sonra blok listesiyle eşitle (boşa getblocks yok)
					time.AfterFunc(handshakeGrace, func() {
						if h > n.Chain.Height() && n.ctx.Err() == nil {
							p.syncMore()
						}
					})
				}
			}
		}
	case "ping":
		p.send("pong", nil)
	case "pong":
	case "getaddr":
		p.send("addr", []byte(strings.Join(n.sampleAddrs(maxAddrs), "\n")))
	case "addr":
		for i, a := range strings.Split(string(f.payload), "\n") {
			if i >= maxAddrs {
				break
			}
			n.addAddr(a)
		}
	case "inv":
		return p.onInv(f.payload)
	case "getdata":
		return p.onGetData(f.payload)
	case "getblocks":
		return p.onGetBlocks(f.payload)
	case "sendhdrs":
		if n.cfg.LegacySync {
			return errors.New("bilinmeyen komut") // eski sürüm gibi davran
		}
		p.mu.Lock()
		p.hdrs = true
		p.mu.Unlock()
		if p.getHeight() > n.Chain.Height() {
			p.syncMore()
		}
	case "getheaders":
		return p.onGetHeaders(f.payload)
	case "headers":
		return p.onHeaders(f.payload)
	case "tx":
		t, err := chain.UnmarshalTx(f.payload)
		if err != nil {
			p.misbehave(50)
			return err
		}
		if ok, err := n.Pool.Add(t); err != nil {
			return err
		} else if ok {
			n.relay(invTx, t.ID(), p)
		}
	case "block":
		b, err := chain.UnmarshalBlock(f.payload)
		if err != nil {
			p.misbehave(50)
			return err
		}
		return p.onBlock(b)
	default:
		return errors.New("bilinmeyen komut")
	}
	return nil
}

func (p *peer) sendGetBlocks() {
	p.mu.Lock()
	if time.Since(p.lastGB) < time.Second {
		p.mu.Unlock()
		return
	}
	p.lastGB = time.Now()
	p.mu.Unlock()
	loc := p.n.Chain.Locator()
	b := make([]byte, 0, len(loc)*32)
	for _, h := range loc {
		b = append(b, h[:]...)
	}
	p.send("getblocks", b)
}

// handshakeGrace, eşin sendhdrs bildirmesi için verack sonrası tanınan süredir.
const handshakeGrace = 400 * time.Millisecond

// invDirectMax, tek bir inv ile doğrudan getdata'ya çevrilen en çok blok sayısıdır (yeni blok duyurusu 1-2 kimliktir).
const invDirectMax = 8

func (p *peer) usesHeaders() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.hdrs }

func (p *peer) getHeight() uint32 { p.mu.Lock(); defer p.mu.Unlock(); return p.height }

// syncMore, eşten eksik zinciri istemenin ilk adımıdır: headers-first eşte başlıkları, eski eşte bloklar listesini ister.
func (p *peer) syncMore() {
	p.mu.Lock()
	hd := p.hdrs
	p.mu.Unlock()
	if hd {
		p.sendGetHeaders()
		return
	}
	p.sendGetBlocks()
}

func (p *peer) sendGetHeaders() {
	p.mu.Lock()
	if time.Since(p.lastGH) < time.Second {
		p.mu.Unlock()
		return
	}
	p.lastGH = time.Now()
	p.mu.Unlock()
	loc := p.n.Chain.HeaderLocator()
	b := make([]byte, 0, len(loc)*32)
	for _, h := range loc {
		b = append(b, h[:]...)
	}
	p.send("getheaders", b)
}

func (p *peer) onGetHeaders(b []byte) error {
	loc, err := parseHashes(b)
	if err != nil || len(loc) > 64 {
		p.misbehave(50)
		return errors.New("locator bozuk")
	}
	var out []byte
	for _, h := range p.n.Chain.HeadersAfter(loc, maxHeaders) {
		out = append(out, h.Marshal()...)
	}
	p.send("headers", out)
	return nil
}

// onHeaders, gelen başlıkları doğrulayıp kaydeder; ardından gövde penceresini doldurur ve gerekirse daha fazla başlık ister.
func (p *peer) onHeaders(b []byte) error {
	if len(b)%chain.HeaderSize != 0 || len(b)/chain.HeaderSize > maxHeaders {
		p.misbehave(50)
		return errors.New("headers bozuk")
	}
	count := len(b) / chain.HeaderSize
	p.n.hdrBatches.Add(1)
	for i := 0; i < count; i++ {
		h, err := chain.UnmarshalHeader(b[i*chain.HeaderSize : (i+1)*chain.HeaderSize])
		if err != nil {
			p.misbehave(50)
			return err
		}
		if _, err := p.n.Chain.AddHeader(h); err != nil {
			switch {
			case benignReject(err):
				return err
			case errors.Is(err, chain.ErrOrphan):
				p.misbehave(20) // locator'a göre bağlanması gereken başlık bağlanmıyor
			default:
				p.misbehave(100) // kurallara ya da PoW'a uymayan başlık
			}
			return err
		}
	}
	p.continueSync(count == maxHeaders)
	return nil
}

// continueSync, en iyi başlık zincirinin eksik gövdelerini (pencere kadar, başka eşten istenmemiş olanları) ister.
// moreHeaders: gelen başlık yanıtı doluydu, eşte daha fazlası olabilir. Eksik gövde yoksa ve eş ilerideyse başlık sorulur.
func (p *peer) continueSync(moreHeaders bool) {
	n := p.n
	want := n.inflight.claim(n.Chain.MissingBodies(syncWindow), time.Now())
	if len(want) > 0 {
		out := []byte{invBlock}
		for _, id := range want {
			out = append(out, id[:]...)
		}
		p.send("getdata", out)
	}
	if moreHeaders || (len(want) == 0 && len(n.Chain.MissingBodies(1)) == 0 && p.getHeight() > n.Chain.Height()) {
		p.sendGetHeaders()
	}
}

func parseHashes(b []byte) ([]chain.Hash, error) {
	if len(b)%32 != 0 {
		return nil, errors.New("hash listesi bozuk")
	}
	out := make([]chain.Hash, len(b)/32)
	for i := range out {
		copy(out[i][:], b[i*32:])
	}
	return out, nil
}

func (p *peer) onGetBlocks(b []byte) error {
	loc, err := parseHashes(b)
	if err != nil || len(loc) > 64 {
		p.misbehave(50)
		return errors.New("locator bozuk")
	}
	fork := p.n.Chain.FindFork(loc)
	ids := p.n.Chain.MainIDs(fork, maxInv)
	if len(ids) == 0 {
		return nil
	}
	out := []byte{invBlock}
	for _, id := range ids {
		out = append(out, id[:]...)
	}
	p.send("inv", out)
	return nil
}

func (p *peer) onInv(b []byte) error {
	if len(b) < 1 || (len(b)-1)/32 > maxInv {
		p.misbehave(50)
		return errors.New("inv bozuk")
	}
	kind := b[0]
	ids, err := parseHashes(b[1:])
	if err != nil {
		p.misbehave(50)
		return err
	}
	if kind == invBlock && len(ids) > invDirectMax && p.usesHeaders() {
		// headers-first eşten toplu blok duyurusu: başlıkların PoW'u denetlenmeden tam blok çekilmez; başlık iste
		p.sendGetHeaders()
		return nil
	}
	var want []chain.Hash
	for _, id := range ids {
		switch kind {
		case invBlock:
			if p.n.Chain.Has(id) {
				continue
			}
		case invTx:
			if p.n.Pool.Has(id) {
				continue
			}
		default:
			return errors.New("inv türü")
		}
		want = append(want, id)
	}
	if kind == invBlock {
		want = p.n.inflight.claim(want, time.Now()) // aynı bloğu başka eşten zaten istedik mi?
	}
	if len(want) == 0 {
		return nil
	}
	out := []byte{kind}
	for _, id := range want {
		out = append(out, id[:]...)
	}
	if kind == invBlock {
		p.mu.Lock()
		p.tail = want[len(want)-1]
		p.mu.Unlock()
	}
	p.send("getdata", out)
	return nil
}

func (p *peer) onGetData(b []byte) error {
	if len(b) < 1 || (len(b)-1)/32 > maxInv {
		p.misbehave(50)
		return errors.New("getdata bozuk")
	}
	ids, err := parseHashes(b[1:])
	if err != nil {
		return err
	}
	for _, id := range ids {
		switch b[0] {
		case invBlock:
			if blk, err := p.n.Chain.BlockByID(id); err == nil {
				p.sendWait("block", blk.Marshal())
			}
		case invTx:
			if t, ok := p.n.Pool.Get(id); ok {
				p.send("tx", t.Marshal())
			}
		}
	}
	return nil
}

func (p *peer) onBlock(b *chain.Block) error {
	n := p.n
	id := b.Header.ID()
	n.inflight.release(id)
	err := n.AcceptBlock(b)
	switch {
	case err == nil:
		n.relay(invBlock, id, p)
		// eşitleme: headers-first eşte pencereyi doldur; eski eşte toplu işin sonunda devam et
		p.mu.Lock()
		h, last, hd := p.height, p.tail == id, p.hdrs
		p.mu.Unlock()
		if hd {
			p.continueSync(false)
		} else if last && h > n.Chain.Height() {
			p.sendGetBlocks()
		}
	case errors.Is(err, chain.ErrOrphan):
		if err := n.Chain.CheckOrphan(&b.Header); err != nil {
			if !benignReject(err) {
				n.logf("eş %s: yetim blok reddedildi: %v", p.conn.RemoteAddr(), err)
				p.misbehave(50)
			}
			return nil
		}
		n.addOrphan(b)
		p.syncMore()
	case errors.Is(err, chain.ErrDeepReorg):
		p.close()
	case benignReject(err):
		n.logf("eş %s: blok %d kabul edilmedi (eş cezalandırılmadı): %v", p.conn.RemoteAddr(), b.Header.Height, err)
	default:
		n.logf("eş %s: geçersiz blok %d: %v", p.conn.RemoteAddr(), b.Header.Height, err)
		p.misbehave(100)
	}
	return nil
}

// benignReject, ret nedeninin gönderenin kusuru olmadığını (yerel saat, yerel disk, yarış, dolu havuz) söyler;
// yalnızca nesnel olarak geçersiz veri (PoW, imza, merkle...) eşi cezalandırır.
func benignReject(err error) bool {
	return errors.Is(err, chain.ErrTimeTooNew) || errors.Is(err, chain.ErrStorage) ||
		errors.Is(err, chain.ErrDeepReorg) || errors.Is(err, chain.ErrCheckpoint) ||
		errors.Is(err, chain.ErrUnknownInput) || errors.Is(err, chain.ErrAdaptiveWork) || errors.Is(err, ErrPoolFull) || errors.Is(err, ErrPoolConflict)
}

func randNonce() uint64 {
	var b [8]byte
	rand.Read(b[:])
	return binary.BigEndian.Uint64(b[:])
}

func itoa(i int) string { return strconv.Itoa(i) }
