package chain

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func fakeOTS(d Hash) []byte {
	return append(append(append([]byte{}, otsMagic...), 0x01, 0x08), d[:]...)
}

func TestBundleVerify(t *testing.T) {
	c, id, last := proofFixture(t)
	cp, err := c.BuildProof(id, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	bid := last.Header.ID()
	mk := func(ots []byte, status string) *Bundle {
		return &Bundle{Format: BundleFormat, Chain: *cp, Anchor: &BundleAnchor{Height: 4, BlockID: bid.String(), Status: status,
			OTS: base64.StdEncoding.EncodeToString(ots)}}
	}
	// çıpasız
	r, err := VerifyBundle(&Bundle{Format: BundleFormat, Chain: *cp}, TestParams())
	if err != nil || r.Anchored || !strings.Contains(r.Summary(), "YOK") {
		t.Fatal("çıpasız paket", err)
	}
	// geçerli bekleyen çıpa; JSON turu
	raw, _ := json.Marshal(mk(fakeOTS(bid), "pending"))
	r, err = VerifyBundleJSON(raw, TestParams())
	if err != nil || !r.Anchored || !strings.Contains(r.Summary(), "BEKLİYOR") {
		t.Fatal("bekleyen çıpa", err)
	}
	if r, err = VerifyBundle(mk(fakeOTS(bid), "confirmed"), TestParams()); err != nil || !strings.Contains(r.Summary(), "ots verify") {
		t.Fatal("onaylı çıpa", err)
	}
	// hatalar
	if _, err := VerifyBundle(mk(fakeOTS(Hash{9}), "pending"), TestParams()); err == nil {
		t.Error("başka özet kabul edildi")
	}
	if _, err := VerifyBundle(mk(bytes.Repeat([]byte{1}, 80), "pending"), TestParams()); err == nil {
		t.Error("sahte .ots kabul edildi")
	}
	b := mk(fakeOTS(bid), "pending")
	b.Anchor.Height = 3
	if _, err := VerifyBundle(b, TestParams()); err == nil {
		t.Error("yanlış çıpa yüksekliği kabul edildi")
	}
	b = mk(fakeOTS(bid), "pending")
	b.Anchor.BlockID = Hash{7}.String()
	if _, err := VerifyBundle(b, TestParams()); err == nil {
		t.Error("yanlış çıpa kimliği kabul edildi")
	}
	if _, err := VerifyBundleJSON([]byte(`{"format":"fkm-bundle-1","ekstra":1}`), TestParams()); err == nil {
		t.Error("bilinmeyen alan kabul edildi")
	}
	if _, err := VerifyBundleJSON([]byte(`{`), TestParams()); err == nil {
		t.Error("bozuk JSON kabul edildi")
	}
}
