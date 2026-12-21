package chain

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"io"

	"filippo.io/edwards25519"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

// NewKey, rastgele 32 baytlık içerik anahtarı K veya tuz üretir.
func NewKey() (k [32]byte) { mustRand(k[:]); return }

func mustRand(b []byte) {
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic("chain: rastgelelik kaynağı yok: " + err.Error())
	}
}

// Commitment = H("FKM-COMMIT-1", salt || metin)
func Commitment(salt [32]byte, text []byte) Hash { return H(TagCommit, salt[:], text) }

func ctAAD(contentHash Hash) []byte { return append([]byte(TagCT), contentHash[:]...) }

// SealContent, PRIVATE içeriği üretir: content = nonce(24) || XChaCha20-Poly1305(K, salt||metin) ve taahhüt.
func SealContent(k [32]byte, salt [32]byte, text []byte) (content []byte, contentHash Hash, err error) {
	if len(text) == 0 || len(text) > MaxTextBytes {
		return nil, Hash{}, errors.New("metin uzunluğu geçersiz")
	}
	contentHash = Commitment(salt, text)
	aead, err := chacha20poly1305.NewX(k[:])
	if err != nil {
		return nil, Hash{}, err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	mustRand(nonce)
	pt := append(append([]byte(nil), salt[:]...), text...)
	content = aead.Seal(nonce, nonce, pt, ctAAD(contentHash))
	return content, contentHash, nil
}

// OpenContent, PRIVATE içeriği açar ve taahhüdü doğrular.
func OpenContent(k [32]byte, content []byte, contentHash Hash) (salt [32]byte, text []byte, err error) {
	if len(content) < MinPrivateContent {
		return salt, nil, errors.New("şifreli içerik çok kısa")
	}
	aead, err := chacha20poly1305.NewX(k[:])
	if err != nil {
		return salt, nil, err
	}
	nonce, ct := content[:chacha20poly1305.NonceSizeX], content[chacha20poly1305.NonceSizeX:]
	pt, err := aead.Open(nil, nonce, ct, ctAAD(contentHash))
	if err != nil {
		return salt, nil, errors.New("içerik açılamadı (anahtar veya veri yanlış)")
	}
	if len(pt) < 33 {
		return salt, nil, errors.New("düz veri çok kısa")
	}
	copy(salt[:], pt[:32])
	text = pt[32:]
	if Commitment(salt, text) != contentHash {
		return salt, nil, errors.New("taahhüt uyuşmuyor")
	}
	return salt, text, nil
}

// edPubToX, Ed25519 açık anahtarını X25519'a çevirir (libsodium crypto_sign_ed25519_pk_to_curve25519).
func edPubToX(pub [32]byte) (*ecdh.PublicKey, error) {
	p, err := new(edwards25519.Point).SetBytes(pub[:])
	if err != nil {
		return nil, errors.New("geçersiz Ed25519 açık anahtarı")
	}
	return ecdh.X25519().NewPublicKey(p.BytesMontgomery())
}

// edPrivToX, Ed25519 özel anahtarından X25519 özel anahtarını türetir (sha512(seed)[:32], sıkıştırma ecdh'da yapılır).
func edPrivToX(priv ed25519.PrivateKey) (*ecdh.PrivateKey, error) {
	h := sha512.Sum512(priv.Seed())
	return ecdh.X25519().NewPrivateKey(h[:32])
}

func wrapKDF(shared, ephPub, recipX []byte) ([]byte, error) {
	salt := append(append([]byte(nil), ephPub...), recipX...)
	r := hkdf.New(sha256.New, shared, salt, []byte(TagWrap))
	out := make([]byte, 32)
	if _, err := io.ReadFull(r, out); err != nil {
		return nil, err
	}
	return out, nil
}

// WrapKey, K'yı alıcının Ed25519 açık anahtarına sarar (104 bayt).
func WrapKey(k [32]byte, recipient [32]byte) (out [WrappedKeySize]byte, err error) {
	rx, err := edPubToX(recipient)
	if err != nil {
		return out, err
	}
	eph, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return out, err
	}
	shared, err := eph.ECDH(rx)
	if err != nil {
		return out, err
	}
	wk, err := wrapKDF(shared, eph.PublicKey().Bytes(), rx.Bytes())
	if err != nil {
		return out, err
	}
	aead, err := chacha20poly1305.NewX(wk)
	if err != nil {
		return out, err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	mustRand(nonce)
	buf := append([]byte(nil), eph.PublicKey().Bytes()...)
	buf = append(buf, nonce...)
	buf = aead.Seal(buf, nonce, k[:], nil)
	if len(buf) != WrappedKeySize {
		return out, errors.New("sarılı anahtar boyutu bozuk")
	}
	copy(out[:], buf)
	return out, nil
}

// UnwrapKey, sahibin özel anahtarıyla K'yı açar.
func UnwrapKey(wk [WrappedKeySize]byte, priv ed25519.PrivateKey) (k [32]byte, err error) {
	sx, err := edPrivToX(priv)
	if err != nil {
		return k, err
	}
	eph, err := ecdh.X25519().NewPublicKey(wk[:32])
	if err != nil {
		return k, err
	}
	shared, err := sx.ECDH(eph)
	if err != nil {
		return k, err
	}
	key, err := wrapKDF(shared, wk[:32], sx.PublicKey().Bytes())
	if err != nil {
		return k, err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return k, err
	}
	pt, err := aead.Open(nil, wk[32:56], wk[56:], nil)
	if err != nil || len(pt) != 32 {
		return k, errors.New("anahtar açılamadı (bu cüzdana sarılı değil)")
	}
	copy(k[:], pt)
	return k, nil
}

// MediaKey = HKDF-SHA256(K, bilgi=etiket); etiket TagImage veya TagAudio (görsel ve ses ayrı anahtar alır).
func MediaKey(k [32]byte, tag string) [32]byte {
	r := hkdf.New(sha256.New, k[:], nil, []byte(tag))
	var out [32]byte
	if _, err := io.ReadFull(r, out[:]); err != nil {
		panic(err)
	}
	return out
}

// ImageKey = MediaKey(K, "FKM-IMG-1"); AudioKey = MediaKey(K, "FKM-AUD-1").
func ImageKey(k [32]byte) [32]byte { return MediaKey(k, TagImage) }
func AudioKey(k [32]byte) [32]byte { return MediaKey(k, TagAudio) }

// SealImage / OpenImage: blob = nonce(24) || AEAD(K_img, görsel).
func SealImage(k [32]byte, webp []byte) ([]byte, error) { return sealMedia(ImageKey(k), webp) }
func OpenImage(k [32]byte, blob []byte) ([]byte, error) {
	return openMedia(ImageKey(k), blob, "görsel")
}

// SealAudio / OpenAudio: blob = nonce(24) || AEAD(K_aud, ses).
func SealAudio(k [32]byte, audio []byte) ([]byte, error) { return sealMedia(AudioKey(k), audio) }
func OpenAudio(k [32]byte, blob []byte) ([]byte, error)  { return openMedia(AudioKey(k), blob, "ses") }

func sealMedia(ik [32]byte, data []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(ik[:])
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	mustRand(nonce)
	return aead.Seal(nonce, nonce, data, nil), nil
}

func openMedia(ik [32]byte, blob []byte, what string) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(ik[:])
	if err != nil {
		return nil, err
	}
	if len(blob) < chacha20poly1305.NonceSizeX+chacha20poly1305.Overhead {
		return nil, errors.New(what + " blob çok kısa")
	}
	return aead.Open(nil, blob[:chacha20poly1305.NonceSizeX], blob[chacha20poly1305.NonceSizeX:], nil)
}

// SchemeEd25519, çıktı sahibinin imza şemasıdır (şimdilik tek geçerli değer). Çıktıdaki Scheme alanı, ileride
// kuantum dirençli bir şemanın (örn. hash tabanlı imza) çatalsız eklenmesi için ayrılmıştır; bilinmeyen şema reddedilir.
const SchemeEd25519 uint8 = 0

// Varlıklar: çıktının taşıdığı birim. Aynı ağda iki coin vardır: telif (eser fikirlerin birimi) ve patent (buluş
// fikirlerin birimi). İkisinin de arz kuralı aynıdır (madenciye her blokta ikisi birden; yarılanma ve kuyruk ödülü).
// Değer korunumu varlık başına ayrı denetlenir; işlem ücreti her zaman telif ile ödenir. Bilinmeyen varlık reddedilir.
const (
	AssetTelif  uint8 = 0
	AssetPatent uint8 = 1
	NumAssets         = 2
)

// Fikir sınıfı: eser (varsayılan, ücretsiz/hashcash) ya da buluş (patent harcı yakılır; 20 yıllık süre işareti).
const (
	ClassEser  uint8 = 0
	ClassBulus uint8 = 1
)

// ValidOwnerKey, bir çıktı sahibi anahtarının sertleştirme kuralına uyup uymadığını söyler: kanonik kodlanmış, eğri
// üzerinde bir nokta olmalı ve küçük mertebeli (kimlik, mertebe 2/4/8) olmamalıdır. Küçük mertebeli bir anahtar
// "herkes harcayabilir" imzalar kabul eder ve Ed25519 gerçeklemeleri arasında ayrışmaya yol açar; bu yüzden
// HardenHeight'tan itibaren böyle bir anahtara çıktı yazılamaz.
func ValidOwnerKey(pub [32]byte) bool {
	pt, err := new(edwards25519.Point).SetBytes(pub[:])
	if err != nil {
		return false
	}
	if !bytes.Equal(pt.Bytes(), pub[:]) { // kanonik olmayan kodlama (y ≥ p ya da x=0 iken işaret biti)
		return false
	}
	return new(edwards25519.Point).MultByCofactor(pt).Equal(edwards25519.NewIdentityPoint()) != 1
}
