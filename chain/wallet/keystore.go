package wallet

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

type keystoreFile struct {
	V    int    `json:"v"`
	Salt []byte `json:"salt"`
	Non  []byte `json:"nonce"`
	CT   []byte `json:"ct"`
}

func ksKey(pass string, salt []byte) []byte {
	return argon2.IDKey([]byte(pass), salt, 3, 64<<10, 1, 32)
}

// Save, kurtarma ifadesini parolayla (Argon2id + XChaCha20-Poly1305) şifreleyip yazar.
func Save(path, mnemonic, pass string) error {
	if pass == "" {
		return errors.New("parola boş olamaz")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	aead, err := chacha20poly1305.NewX(ksKey(pass, salt))
	if err != nil {
		return err
	}
	non := make([]byte, aead.NonceSize())
	rand.Read(non)
	f := keystoreFile{V: 1, Salt: salt, Non: non, CT: aead.Seal(nil, non, []byte(mnemonic), []byte("FKM-KS-1"))}
	b, _ := json.Marshal(f)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return errors.New("cüzdan dosyası zaten var: " + path)
	}
	return os.WriteFile(path, b, 0o600)
}

func Load(path, pass string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var f keystoreFile
	if err := json.Unmarshal(b, &f); err != nil || f.V != 1 {
		return "", errors.New("cüzdan dosyası bozuk")
	}
	aead, err := chacha20poly1305.NewX(ksKey(pass, f.Salt))
	if err != nil {
		return "", err
	}
	m, err := aead.Open(nil, f.Non, f.CT, []byte("FKM-KS-1"))
	if err != nil {
		return "", errors.New("parola yanlış")
	}
	return string(m), nil
}
