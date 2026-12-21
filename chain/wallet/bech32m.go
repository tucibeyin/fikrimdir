package wallet

import (
	"errors"
	"strings"
)

const b32 = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

func polymod(v []byte) uint32 {
	gen := [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	chk := uint32(1)
	for _, x := range v {
		top := chk >> 25
		chk = (chk&0x1ffffff)<<5 ^ uint32(x)
		for i := 0; i < 5; i++ {
			if top>>uint(i)&1 == 1 {
				chk ^= gen[i]
			}
		}
	}
	return chk
}

func hrpExpand(h string) []byte {
	var o []byte
	for _, c := range h {
		o = append(o, byte(c>>5))
	}
	o = append(o, 0)
	for _, c := range h {
		o = append(o, byte(c&31))
	}
	return o
}

func convert(data []byte, from, to uint, pad bool) ([]byte, error) {
	var acc, bits uint
	var out []byte
	max := uint(1)<<to - 1
	for _, v := range data {
		acc = acc<<from | uint(v)
		bits += from
		for bits >= to {
			bits -= to
			out = append(out, byte(acc>>bits&max))
		}
	}
	if pad {
		if bits > 0 {
			out = append(out, byte(acc<<(to-bits)&max))
		}
	} else if bits >= from || acc<<(to-bits)&max != 0 {
		return nil, errors.New("geçersiz dolgu")
	}
	return out, nil
}

const AddrHRP = "fkm"

// Address, 32 baytlık açık anahtarı bech32m (fkm1…) adrese çevirir.
func Address(pub [32]byte) string {
	d, _ := convert(pub[:], 8, 5, true)
	v := append(hrpExpand(AddrHRP), d...)
	v = append(v, 0, 0, 0, 0, 0, 0)
	m := polymod(v) ^ 0x2bc830a3
	for i := 0; i < 6; i++ {
		d = append(d, byte(m>>(5*uint(5-i))&31))
	}
	var sb strings.Builder
	sb.WriteString(AddrHRP + "1")
	for _, x := range d {
		sb.WriteByte(b32[x])
	}
	return sb.String()
}

// ParseAddress, adresi doğrular ve açık anahtarı verir.
func ParseAddress(s string) (pub [32]byte, err error) {
	if s != strings.ToLower(s) && s != strings.ToUpper(s) { // BIP-173/350: karışık büyük/küçük harf geçersizdir
		return pub, errors.New("adreste büyük ve küçük harf karışık olamaz")
	}
	s = strings.ToLower(s)
	if !strings.HasPrefix(s, AddrHRP+"1") {
		return pub, errors.New("adres fkm1 ile başlamalı")
	}
	var d []byte
	for _, c := range s[len(AddrHRP)+1:] {
		i := strings.IndexRune(b32, c)
		if i < 0 {
			return pub, errors.New("adreste geçersiz karakter")
		}
		d = append(d, byte(i))
	}
	if len(d) < 7 || polymod(append(hrpExpand(AddrHRP), d...)) != 0x2bc830a3 {
		return pub, errors.New("adres sağlama toplamı hatalı")
	}
	raw, err := convert(d[:len(d)-6], 5, 8, false)
	if err != nil || len(raw) != 32 {
		return pub, errors.New("adres uzunluğu geçersiz")
	}
	copy(pub[:], raw)
	return pub, nil
}
