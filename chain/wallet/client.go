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
	return &Client{Base: base, HTTP: &http.Client{Timeout: 30 * time.Second}}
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
	Height    uint32 `json:"height"`
	Ideas     int    `json:"ideas"`
	Mempool   int    `json:"mempool"`
	Peers     int    `json:"peers"`
	ExtraBits int    `json:"extra_bits"`
}

func (c *Client) Status() (s Status, err error) { err = c.get("/status", &s); return }

type IdeaInfo struct {
	Head     string `json:"head"`
	Owner    string `json:"owner"`
	Seq      uint32 `json:"seq"`
	Mode     uint8  `json:"mode"`
	Revealed bool   `json:"revealed"`
	Content  string `json:"content_hash"`
	Image    string `json:"image_sha256"`
}

func (c *Client) Idea(id chain.Hash) (i IdeaInfo, err error) {
	err = c.get("/idea/"+hex.EncodeToString(id[:]), &i)
	return
}

func (c *Client) Submit(e *chain.Event) error {
	r, err := c.HTTP.Post(c.Base+"/event", "text/plain", bytes.NewReader([]byte(hex.EncodeToString(e.Marshal()))))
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

// Scan, zincirdeki tüm olayları sırayla gezer.
func (c *Client) Scan(from uint32, fn func(height uint32, e *chain.Event)) error {
	for h := from; ; {
		var blocks []struct {
			Height uint32   `json:"height"`
			Events []string `json:"events"`
		}
		if err := c.get(fmt.Sprintf("/blocks?from=%d&n=50", h), &blocks); err != nil {
			return err
		}
		if len(blocks) == 0 {
			return nil
		}
		for _, b := range blocks {
			for _, x := range b.Events {
				raw, err := hex.DecodeString(x)
				if err != nil {
					return err
				}
				e, err := chain.UnmarshalEvent(raw)
				if err != nil {
					return err
				}
				fn(b.Height, e)
			}
			h = b.Height + 1
		}
	}
}
