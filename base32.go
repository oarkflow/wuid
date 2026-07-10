package wuid

import "fmt"

const base32Alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

var base32DecodeMap = func() [256]byte {
	var m [256]byte
	for i := range m {
		m[i] = 0xff
	}
	for i := 0; i < len(base32Alphabet); i++ {
		c := base32Alphabet[i]
		m[c] = byte(i)
		if c >= 'A' && c <= 'Z' {
			m[c+('a'-'A')] = byte(i)
		}
	}
	// Crockford aliases.
	m['o'], m['O'] = 0, 0
	m['i'], m['I'], m['l'], m['L'] = 1, 1, 1, 1
	return m
}()

// Base32 returns a fixed-width Crockford Base32 representation.
func (id ID) Base32() string {
	var out [Base32Len]byte
	encodeBase32Fixed(id, out[:])
	return string(out[:])
}

func encodeBase32Fixed(id ID, dst []byte) {
	if len(dst) < Base32Len {
		panic("wuid: base32 destination too short")
	}
	for i := 0; i < Base32Len; i++ {
		var v byte
		for bit := 0; bit < 5; bit++ {
			v = (v << 1) | bitAt130(id, i*5+bit)
		}
		dst[i] = base32Alphabet[v]
	}
}

func bitAt130(id ID, pos int) byte {
	if pos < 2 {
		return 0
	}
	p := pos - 2
	return (id[p/8] >> uint(7-(p%8))) & 1
}

// ParseBase32 decodes a fixed-width Crockford Base32 ID.
func ParseBase32(s string) (ID, error) {
	var out ID
	if len(s) != Base32Len {
		return out, ErrInvalidLength
	}
	for i := 0; i < Base32Len; i++ {
		v := base32DecodeMap[s[i]]
		if v == 0xff {
			return ID{}, fmt.Errorf("%w: invalid Base32 character %q", ErrInvalidID, s[i])
		}
		for bit := 0; bit < 5; bit++ {
			pos := i*5 + bit
			b := (v >> uint(4-bit)) & 1
			if pos < 2 {
				if b != 0 {
					return ID{}, fmt.Errorf("%w: Base32 value overflows 128 bits", ErrInvalidID)
				}
				continue
			}
			p := pos - 2
			out[p/8] |= b << uint(7-(p%8))
		}
	}
	return out, nil
}
