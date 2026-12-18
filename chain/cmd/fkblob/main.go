// fkblob, görsel blob'larını sha256 adıyla saklayan küçük HTTP servisidir.
// PUT /blob/<sha256> (token gerekir, gövdenin sha256'sı adla eşleşmeli), GET /blob/<sha256> (açık).
package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxBlob = 1<<20 + 4096 // 1 MiB görsel + şifreleme payı

func main() {
	listen := flag.String("listen", "127.0.0.1:8300", "dinleme adresi (WG IP'si olmalı)")
	dir := flag.String("dir", "./blobs", "depo dizini")
	tokenFile := flag.String("token-file", "", "PUT için taşıyıcı token dosyası")
	flag.Parse()
	tok, err := os.ReadFile(*tokenFile)
	if err != nil || len(strings.TrimSpace(string(tok))) < 16 {
		log.Fatal("token dosyası okunamadı veya çok kısa")
	}
	token := strings.TrimSpace(string(tok))
	if err := os.MkdirAll(*dir, 0o750); err != nil {
		log.Fatal(err)
	}
	valid := func(s string) bool { b, err := hex.DecodeString(s); return err == nil && len(b) == 32 }
	http.HandleFunc("/blob/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/blob/")
		if !valid(name) {
			http.Error(w, "geçersiz ad", 400)
			return
		}
		path := filepath.Join(*dir, name)
		switch r.Method {
		case http.MethodGet:
			http.ServeFile(w, r, path)
		case http.MethodPut:
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
				http.Error(w, "yetkisiz", 401)
				return
			}
			b, err := io.ReadAll(io.LimitReader(r.Body, maxBlob+1))
			if err != nil || len(b) > maxBlob || len(b) == 0 {
				http.Error(w, "boyut", 413)
				return
			}
			if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != name {
				http.Error(w, "sha256 adla uyuşmuyor", 400)
				return
			}
			if _, err := os.Stat(path); err == nil { // eklemeli: var olan dosya değişmez
				w.WriteHeader(200)
				return
			}
			tmp := path + ".tmp"
			if err := os.WriteFile(tmp, b, 0o640); err != nil || os.Rename(tmp, path) != nil {
				http.Error(w, "yazma hatası", 500)
				return
			}
			w.WriteHeader(201)
		default:
			http.Error(w, "yöntem", 405)
		}
	})
	srv := &http.Server{Addr: *listen, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
