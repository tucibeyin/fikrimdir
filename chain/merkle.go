package chain

// RFC 6962/9162 Merkle ağacı: yaprak hash'leri hazırdır (Event.Leaf, 0x00 önekli), düğüm = SHA-256(0x01||sol||sağ).
// Tek düğüm çoğaltılmaz (CVE-2012-2459 tipi belirsizlik yok), yaprak/düğüm alan ayrımı ikinci-önimaj saldırısını engeller.

func node(l, r Hash) Hash {
	b := make([]byte, 0, 65)
	b = append(b, 0x01)
	b = append(b, l[:]...)
	b = append(b, r[:]...)
	return SHA256(b)
}

func pow2less(n int) int { // n'den küçük en büyük 2'nin kuvveti (n ≥ 2)
	k := 1
	for k<<1 < n {
		k <<= 1
	}
	return k
}

// MerkleRoot, yaprakların kökünü verir. Boşsa H("FKM-EMPTY-1").
func MerkleRoot(leaves []Hash) Hash {
	switch len(leaves) {
	case 0:
		return H(TagEmpty)
	case 1:
		return leaves[0]
	}
	k := pow2less(len(leaves))
	return node(MerkleRoot(leaves[:k]), MerkleRoot(leaves[k:]))
}

// MerkleProof, idx numaralı yaprağın denetim yolunu verir (yapraktan köke).
func MerkleProof(leaves []Hash, idx int) []Hash {
	if len(leaves) <= 1 {
		return nil
	}
	k := pow2less(len(leaves))
	if idx < k {
		return append(MerkleProof(leaves[:k], idx), MerkleRoot(leaves[k:]))
	}
	return append(MerkleProof(leaves[k:], idx-k), MerkleRoot(leaves[:k]))
}

// VerifyMerkle, yolun kökü verdiğini doğrular.
func VerifyMerkle(leaf Hash, idx, n int, path []Hash, root Hash) bool {
	if idx < 0 || idx >= n {
		return false
	}
	got, ok := rootFromPath(leaf, idx, n, path)
	return ok && got == root
}

func rootFromPath(leaf Hash, m, n int, path []Hash) (Hash, bool) {
	if n == 1 {
		return leaf, len(path) == 0
	}
	if len(path) == 0 {
		return Hash{}, false
	}
	sib, rest := path[len(path)-1], path[:len(path)-1]
	k := pow2less(n)
	if m < k {
		sub, ok := rootFromPath(leaf, m, k, rest)
		return node(sub, sib), ok
	}
	sub, ok := rootFromPath(leaf, m-k, n-k, rest)
	return node(sib, sub), ok
}
