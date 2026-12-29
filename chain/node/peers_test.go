package node

import (
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

type fakeAddr string

func (a fakeAddr) Network() string { return "tcp" }
func (a fakeAddr) String() string  { return string(a) }

type fakeConn struct {
	remote fakeAddr
	closed atomic.Bool
}

func (f *fakeConn) Read(b []byte) (int, error)         { return 0, net.ErrClosed }
func (f *fakeConn) Write(b []byte) (int, error)        { return len(b), nil }
func (f *fakeConn) Close() error                       { f.closed.Store(true); return nil }
func (f *fakeConn) LocalAddr() net.Addr                { return fakeAddr("127.0.0.1:7717") }
func (f *fakeConn) RemoteAddr() net.Addr               { return f.remote }
func (f *fakeConn) SetDeadline(t time.Time) error      { return nil }
func (f *fakeConn) SetReadDeadline(t time.Time) error  { return nil }
func (f *fakeConn) SetWriteDeadline(t time.Time) error { return nil }

func TestInboundPerIPAndPrefixQuotasAndExempt(t *testing.T) {
	n := mkCfg(t, Config{DataDir: t.TempDir()})
	defer n.Stop()

	// Aynı tek genel IP (/32): en fazla maxInboundPerIP (4)
	for i := 0; i < maxInboundPerIP; i++ {
		c := &fakeConn{remote: fakeAddr(fmt.Sprintf("203.0.113.10:%d", 10000+i))}
		if p := n.addPeer(c, true, ""); p == nil {
			t.Fatalf("aynı IP'den %d. bağlantı kabul edilmeliydi", i+1)
		}
	}
	if p := n.addPeer(&fakeConn{remote: fakeAddr("203.0.113.10:19999")}, true, ""); p != nil {
		t.Fatal("aynı IP'den 5. bağlantı reddedilmeliydi")
	}

	// Aynı /16 içinde farklı IP'ler: toplam maxInboundPerPrefix (8) olana kadar kabul
	for i := 0; i < maxInboundPerPrefix-maxInboundPerIP; i++ {
		c := &fakeConn{remote: fakeAddr(fmt.Sprintf("203.0.114.%d:12000", 20+i))}
		if p := n.addPeer(c, true, ""); p == nil {
			t.Fatalf("aynı /16'dan %d. bağlantı kabul edilmeliydi", maxInboundPerIP+i+1)
		}
	}
	if p := n.addPeer(&fakeConn{remote: fakeAddr("203.0.115.99:12000")}, true, ""); p != nil {
		t.Fatal("aynı /16'dan 9. bağlantı reddedilmeliydi")
	}

	// Özel WireGuard ağı (10.10.0.0/24): hem /32 hem /16 kotasından muaf
	for i := 0; i < maxInboundPerPrefix+2; i++ {
		c := &fakeConn{remote: fakeAddr(fmt.Sprintf("10.10.0.102:%d", 20000+i))}
		if p := n.addPeer(c, true, ""); p == nil {
			t.Fatalf("WireGuard (muaf) %d. bağlantı kabul edilmeliydi", i+1)
		}
	}
}

func TestInboundEvictionFavorsDiversityAndOldPeers(t *testing.T) {
	n := mkCfg(t, Config{DataDir: t.TempDir(), MaxIn: 4})
	defer n.Stop()

	// 203.0.x.x grubundan 3 eş (farklı zaman damgalarıyla) + 198.51.x.x'ten 1 eş -> 4/4 dolu
	c1 := &fakeConn{remote: fakeAddr("203.0.1.1:10001")}
	p1 := n.addPeer(c1, true, "")
	p1.connectedAt = time.Unix(100, 0)

	c2 := &fakeConn{remote: fakeAddr("203.0.1.2:10002")}
	p2 := n.addPeer(c2, true, "")
	p2.connectedAt = time.Unix(200, 0)

	c3 := &fakeConn{remote: fakeAddr("203.0.1.3:10003")}
	p3 := n.addPeer(c3, true, "")
	p3.connectedAt = time.Unix(300, 0) // gruptaki en yeni -> ilk düşürülecek aday

	c4 := &fakeConn{remote: fakeAddr("198.51.100.1:10004")}
	p4 := n.addPeer(c4, true, "")
	p4.connectedAt = time.Unix(400, 0)

	// Yeni /16'dan (192.0.2.1) gelen eş: 203.0 grubundaki en yeni (p3) düşürülüp yer açılmalı
	c5 := &fakeConn{remote: fakeAddr("192.0.2.1:10005")}
	if p5 := n.addPeer(c5, true, ""); p5 == nil {
		t.Fatal("farklı /16'dan gelen eş kalabalık gruptan yer açmalıydı")
	}
	if !c3.closed.Load() {
		t.Fatal("kalabalık gruptaki en yeni eş (c3) kapatılmalıydı")
	}
	if c1.closed.Load() || c2.closed.Load() || c4.closed.Load() {
		t.Fatal("eski veya tekil gruptaki eşler kapatılmamalıydı")
	}

	// Başka bir yeni /16 (198.18.0.1): şimdi 203.0 grubu 2, diğerleri 1 -> c2 (en yeni) düşürülmeli
	c6 := &fakeConn{remote: fakeAddr("198.18.0.1:10006")}
	if p6 := n.addPeer(c6, true, ""); p6 == nil {
		t.Fatal("ikinci farklı /16 da 2'lik gruptan yer açmalıydı")
	}
	if !c2.closed.Load() {
		t.Fatal("203.0 grubundaki kalan en yeni eş (c2) kapatılmalıydı")
	}

	// Artık 4 eşin 4'ü de farklı /16'da (1,1,1,1): yeni bir genel eş çalkantı yaratmamalı -> reddedilir
	if p7 := n.addPeer(&fakeConn{remote: fakeAddr("93.184.216.34:10007")}, true, ""); p7 != nil {
		t.Fatal("tüm gruplar tekilken yeni genel eş mevcut eşleri düşürmemeliydi")
	}

	// Ama muaf WireGuard eşimiz (10.10.0.104) slot dolu olsa da genel bir eşin yerine girebilmeli
	cWG := &fakeConn{remote: fakeAddr("10.10.0.104:36578")}
	if pWG := n.addPeer(cWG, true, ""); pWG == nil {
		t.Fatal("muaf WireGuard eşimiz dolu slotta yer açabilmeliydi")
	}
}
