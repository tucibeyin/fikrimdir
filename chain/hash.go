package chain

import (
	"crypto/sha256"
	"encoding/hex"
)

// Hash, 32 baytlık SHA-256 özetidir.
type Hash [32]byte

func (h Hash) String() string { return hex.EncodeToString(h[:]) }
func (h Hash) IsZero() bool   { return h == Hash{} }

// H(etiket, parçalar...) = SHA-256(etiket || parçalar...)
func H(tag string, parts ...[]byte) Hash {
	s := sha256.New()
	s.Write([]byte(tag))
	for _, p := range parts {
		s.Write(p)
	}
	var out Hash
	copy(out[:], s.Sum(nil))
	return out
}

// SHA256 etiketsiz özet.
func SHA256(b []byte) Hash { return Hash(sha256.Sum256(b)) }

// leadingZeroBits, h'nin baştaki sıfır bit sayısıdır.
func leadingZeroBits(h Hash) int {
	n := 0
	for _, b := range h {
		if b == 0 {
			n += 8
			continue
		}
		for m := byte(0x80); m != 0 && b&m == 0; m >>= 1 {
			n++
		}
		break
	}
	return n
}
