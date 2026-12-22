package wallet

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tucibeyin/fikrimdir/chain"
)

type Client struct {
	Base string
	HTTP *http.Client
}

func NewClient(base string) *Client {
	return &Client{Base: base, HTTP: &http.Client{Timeout: 120 * time.Second}}
}

func (c *Client) get(path string, v any) error {
	r, err := c.HTTP.Get(c.Base + path)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	if r.StatusCode != 200 {
		return fmt.Errorf("rpc %s: %s", path, bytes.TrimSpace(b))
	}
	return json.Unmarshal(b, v)
}

type Status struct {
	Height   uint32 `json:"height"`
	Fikirler int    `json:"fikirler"`
	UTXOs    int    `json:"utxos"`
	Mempool  int    `json:"mempool"`
	Peers    int    `json:"peers"`
	Subsidy  uint64 `json:"subsidy"`
	// FreeBitsExtra, ücretsiz (hashcash) işlemlerden bir sonraki blokta istenen ek bit (uyarlanabilir kural).
	FreeBitsExtra int `json:"free_bits_extra"`
}

func (c *Client) Status() (s Status, err error) { err = c.get("/status", &s); return }

// FikirView, bir çıktıdaki fikir bilgisidir.
type FikirView struct {
	ID            string `json:"id"`
	Mode          uint8  `json:"mode"`
	Revealed      bool   `json:"revealed"`
	Counter       uint64 `json:"counter"`
	Class         uint8  `json:"class"`   // 0 eser, 1 buluş
	Expires       uint32 `json:"expires"` // buluşta süre işareti yüksekliği (0: yok)
	ContentHash   string `json:"content_hash"`
	ContentTx     string `json:"content_tx"`
	ContentOut    uint16 `json:"content_out"`
	ContentHeight uint32 `json:"content_height"`
	Wrapped       string `json:"wrapped"`
}

// OutView, RPC'den gelen harcanmamış çıktıdır.
type OutView struct {
	Tx       string     `json:"tx"`
	Idx      uint16     `json:"idx"`
	Value    uint64     `json:"value"`
	Asset    uint8      `json:"asset"`
	Born     uint32     `json:"born"`
	Coinbase bool       `json:"coinbase"`
	Lock     uint32     `json:"lock"` // bu yükseklikten önce harcanamaz (kurucu payı dilimleri); 0: kilitsiz
	Owner    string     `json:"owner"`
	Fikir    *FikirView `json:"fikir"`
}

type OwnerInfo struct {
	Balance       uint64    `json:"balance"`
	BalancePatent uint64    `json:"balance_patent"`
	Outputs       []OutView `json:"outputs"`
}

func (c *Client) Owner(pub [32]byte) (o OwnerInfo, err error) {
	err = c.get("/owner/"+hex.EncodeToString(pub[:]), &o)
	return
}

// Fikir, fikrin güncel çıktısıdır (owner: açık anahtar hex).
func (c *Client) Fikir(id chain.Hash) (o OutView, err error) {
	err = c.get("/fikir/"+hex.EncodeToString(id[:]), &o)
	return
}

type ContentView struct {
	Mode        uint8    `json:"mode"`
	Revealed    bool     `json:"revealed"`
	Wrapped     string   `json:"wrapped"`
	ContentHash string   `json:"content_hash"`
	Note        string   `json:"note"`
	Content     string   `json:"content"`
	ImageBytes  int      `json:"image_bytes"`
	AudioBytes  int      `json:"audio_bytes"`
	Refs        []string `json:"refs"`
	RevealKey   string   `json:"reveal_key"` // açıklanmış PRIVATE fikirde herkese açık içerik anahtarı (hex)
}

// Image / Audio, büyük ortamı ikili olarak indirir (hex/JSON şişmesi yok).
func (c *Client) Image(id chain.Hash) ([]byte, error) {
	return c.getBytes("/media/" + hex.EncodeToString(id[:]) + "/image")
}
func (c *Client) Audio(id chain.Hash) ([]byte, error) {
	return c.getBytes("/media/" + hex.EncodeToString(id[:]) + "/audio")
}

func (c *Client) getBytes(path string) ([]byte, error) {
	r, err := c.HTTP.Get(c.Base + path)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, chain.MaxImageBytes+1024))
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("rpc %s: %s", path, bytes.TrimSpace(b))
	}
	return b, nil
}

func (c *Client) Content(id chain.Hash) (v ContentView, err error) {
	err = c.get("/content/"+hex.EncodeToString(id[:]), &v)
	return
}

func (c *Client) Submit(t *chain.Tx) error {
	r, err := c.HTTP.Post(c.Base+"/tx", "application/octet-stream", bytes.NewReader(t.Marshal()))
	if err != nil {
		return err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 {
		return errors.New(string(bytes.TrimSpace(b)))
	}
	return nil
}
