package wallet

import (
	"crypto/rand"
	"encoding/json"
	"errors"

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

// Seal, kurtarma ifadesini parolayla (Argon2id + XChaCha20-Poly1305) şifreleyip keystore JSON'u döner.
func Seal(mnemonic, pass string) ([]byte, error) {
	if pass == "" {
		return nil, errors.New("parola boş olamaz")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(ksKey(pass, salt))
	if err != nil {
		return nil, err
	}
	non := make([]byte, aead.NonceSize())
	if _, err := rand.Read(non); err != nil {
		return nil, err
	}
	f := keystoreFile{V: 1, Salt: salt, Non: non, CT: aead.Seal(nil, non, []byte(mnemonic), []byte("FKM-KS-1"))}
	return json.Marshal(f)
}

// Unseal, Seal çıktısından kurtarma ifadesini açar.
func Unseal(data []byte, pass string) (string, error) {
	var f keystoreFile
	if err := json.Unmarshal(data, &f); err != nil || f.V != 1 {
		return "", errors.New("cüzdan verisi bozuk")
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
