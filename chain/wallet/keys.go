// Package wallet, 24 kelimelik kurtarma ifadesinden anahtar türetir, anahtar deposunu yönetir ve düğüm RPC'siyle konuşur.
package wallet

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/tyler-smith/go-bip39"
)

// NewMnemonic, 256 bit entropiyle 24 kelime üretir.
func NewMnemonic() (string, error) {
	e, err := bip39.NewEntropy(256)
	if err != nil {
		return "", err
	}
	return bip39.NewMnemonic(e)
}

func NormalizeMnemonic(m string) (string, error) {
	m = strings.Join(strings.Fields(strings.ToLower(m)), " ")
	if len(strings.Fields(m)) != 24 || !bip39.IsMnemonicValid(m) {
		return "", errors.New("geçersiz 24 kelimelik kurtarma ifadesi")
	}
	return m, nil
}

// DeriveKey, SLIP-0010 (ed25519) ile m/7717'/0'/index' yolundan anahtar türetir.
func DeriveKey(mnemonic string, index uint32) ed25519.PrivateKey {
	seed := bip39.NewSeed(mnemonic, "")
	mac := hmac.New(sha512.New, []byte("ed25519 seed"))
	mac.Write(seed)
	sum := mac.Sum(nil)
	key, chainCode := sum[:32], sum[32:]
	for _, i := range []uint32{7717, 0, index} {
		m := hmac.New(sha512.New, chainCode)
		m.Write([]byte{0})
		m.Write(key)
		m.Write(binary.BigEndian.AppendUint32(nil, i|0x80000000))
		s := m.Sum(nil)
		key, chainCode = s[:32], s[32:]
	}
	return ed25519.NewKeyFromSeed(key)
}

func Pub(priv ed25519.PrivateKey) (o [32]byte) { copy(o[:], priv.Public().(ed25519.PublicKey)); return }
