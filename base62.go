package wuid

import (
	"fmt"
	"math/bits"
)

const base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

const (
	base62Pow2 = uint64(62 * 62)
	base62Pow3 = uint64(62 * 62 * 62)
	base62Pow6 = base62Pow3 * base62Pow3
	base62Pow8 = base62Pow2 * base62Pow6
	base62Pow9 = base62Pow3 * base62Pow6
)

var base62Table2 = func() [62 * 62][2]byte {
	var t [62 * 62][2]byte
	for i := 0; i < 62*62; i++ {
		v := i
		t[i][1] = base62Alphabet[v%62]
		v /= 62
		t[i][0] = base62Alphabet[v%62]
	}
	return t
}()

var base62Table3 = func() [62 * 62 * 62][3]byte {
	var t [62 * 62 * 62][3]byte
	for i := 0; i < 62*62*62; i++ {
		v := i
		t[i][2] = base62Alphabet[v%62]
		v /= 62
		t[i][1] = base62Alphabet[v%62]
		v /= 62
		t[i][0] = base62Alphabet[v%62]
	}
	return t
}()

var base62DecodeMap = func() [256]byte {
	var m [256]byte
	for i := range m {
		m[i] = 0xff
	}
	for i := 0; i < len(base62Alphabet); i++ {
		m[base62Alphabet[i]] = byte(i)
	}
	return m
}()

// Base62 returns the canonical fixed-width 22-character Base62 representation.
//
// A returned Go string is immutable and safe to retain. Because safe string
// creation requires owned storage, use AppendText/AppendBase62 for hot paths
// that require zero allocations.
func (id ID) Base62() string {
	var out [EncodedLen]byte
	encodeBase62Fixed(id, out[:])
	return string(out[:])
}

// AppendBase62 appends the canonical fixed-width 22-character Base62
// representation to dst. This is the preferred zero-allocation text API.
func (id ID) AppendBase62(dst []byte) []byte { return id.AppendText(dst) }

const (
	base62Pow10 uint64 = 839299365868340224 // 62^10
)

func encodeBase62Fixed(id ID, dst []byte) {
	if len(dst) < EncodedLen {
		panic("wuid: base62 destination too short")
	}

	// Encode the 128-bit value as three Base62 chunks:
	//   2 digits | 10 digits | 10 digits
	// Dividing by 62^10 twice is much faster than dividing by 62 for every
	// output digit while preserving fixed-width lexical ordering.
	hi := uint64(id[0])<<56 | uint64(id[1])<<48 | uint64(id[2])<<40 | uint64(id[3])<<32 |
		uint64(id[4])<<24 | uint64(id[5])<<16 | uint64(id[6])<<8 | uint64(id[7])
	lo := uint64(id[8])<<56 | uint64(id[9])<<48 | uint64(id[10])<<40 | uint64(id[11])<<32 |
		uint64(id[12])<<24 | uint64(id[13])<<16 | uint64(id[14])<<8 | uint64(id[15])

	var rem uint64
	hi, lo, rem = divmod128(hi, lo, base62Pow10)
	encodeBase62Uint(dst[12:22], rem)
	hi, lo, rem = divmod128(hi, lo, base62Pow10)
	encodeBase62Uint(dst[2:12], rem)
	// The remaining quotient is always less than 62^2 for a 128-bit input.
	encodeBase62Uint(dst[0:2], lo)
}

func encodeBase62Uint(dst []byte, v uint64) {
	switch len(dst) {
	case 2:
		copy(dst, base62Table2[v][:])
	case 10:
		a := v / base62Pow8
		v -= a * base62Pow8
		b := v / base62Pow6
		v -= b * base62Pow6
		c := v / base62Pow3
		d := v - c*base62Pow3
		copy(dst[0:2], base62Table2[a][:])
		copy(dst[2:4], base62Table2[b][:])
		copy(dst[4:7], base62Table3[c][:])
		copy(dst[7:10], base62Table3[d][:])
	default:
		for i := len(dst) - 1; i >= 0; i-- {
			dst[i] = base62Alphabet[v%62]
			v /= 62
		}
	}
}

func divmod128(hi, lo, div uint64) (qHi, qLo, rem uint64) {
	qHi, rem = bits.Div64(0, hi, div)
	qLo, rem = bits.Div64(rem, lo, div)
	return qHi, qLo, rem
}

// ParseBase62 decodes fixed-width or shorter Base62 text. String and Base62
// always emit fixed-width values because fixed width preserves lexical order.
func ParseBase62(s string) (ID, error) {
	var out ID
	if len(s) == 0 || len(s) > EncodedLen {
		return out, ErrInvalidLength
	}
	if len(s) == EncodedLen {
		return parseBase62FixedString(s)
	}
	for i := 0; i < len(s); i++ {
		d := base62DecodeMap[s[i]]
		if d == 0xff {
			return ID{}, fmt.Errorf("%w: invalid Base62 character %q", ErrInvalidID, s[i])
		}
		carry := uint16(d)
		for j := len(out) - 1; j >= 0; j-- {
			v := uint16(out[j])*62 + carry
			out[j] = byte(v)
			carry = v >> 8
		}
		if carry != 0 {
			return ID{}, fmt.Errorf("%w: Base62 value overflows 128 bits", ErrInvalidID)
		}
	}
	return out, nil
}

func parseBase62FixedString(s string) (ID, error) {
	a, err := parseBase62ChunkString(s[:2])
	if err != nil {
		return ID{}, err
	}
	b, err := parseBase62ChunkString(s[2:12])
	if err != nil {
		return ID{}, err
	}
	c, err := parseBase62ChunkString(s[12:22])
	if err != nil {
		return ID{}, err
	}
	return composeBase62Chunks(a, b, c)
}

func parseBase62FixedBytes(s []byte) (ID, error) {
	a, err := parseBase62ChunkBytes(s[:2])
	if err != nil {
		return ID{}, err
	}
	b, err := parseBase62ChunkBytes(s[2:12])
	if err != nil {
		return ID{}, err
	}
	c, err := parseBase62ChunkBytes(s[12:22])
	if err != nil {
		return ID{}, err
	}
	return composeBase62Chunks(a, b, c)
}

func parseBase62ChunkString(s string) (uint64, error) {
	var v uint64
	for i := 0; i < len(s); i++ {
		d := base62DecodeMap[s[i]]
		if d == 0xff {
			return 0, fmt.Errorf("%w: invalid Base62 character %q", ErrInvalidID, s[i])
		}
		v = v*62 + uint64(d)
	}
	return v, nil
}

func parseBase62ChunkBytes(s []byte) (uint64, error) {
	var v uint64
	for i, c := range s {
		d := base62DecodeMap[c]
		if d == 0xff {
			return 0, fmt.Errorf("%w: invalid Base62 character %q at byte %d", ErrInvalidID, c, i)
		}
		v = v*62 + uint64(d)
	}
	return v, nil
}

func composeBase62Chunks(a, b, c uint64) (ID, error) {
	var hi, lo uint64
	lo = a
	var overflow bool
	hi, lo, overflow = mulAdd128(hi, lo, base62Pow10, b)
	if overflow {
		return ID{}, fmt.Errorf("%w: Base62 value overflows 128 bits", ErrInvalidID)
	}
	hi, lo, overflow = mulAdd128(hi, lo, base62Pow10, c)
	if overflow {
		return ID{}, fmt.Errorf("%w: Base62 value overflows 128 bits", ErrInvalidID)
	}
	var out ID
	out[0] = byte(hi >> 56)
	out[1] = byte(hi >> 48)
	out[2] = byte(hi >> 40)
	out[3] = byte(hi >> 32)
	out[4] = byte(hi >> 24)
	out[5] = byte(hi >> 16)
	out[6] = byte(hi >> 8)
	out[7] = byte(hi)
	out[8] = byte(lo >> 56)
	out[9] = byte(lo >> 48)
	out[10] = byte(lo >> 40)
	out[11] = byte(lo >> 32)
	out[12] = byte(lo >> 24)
	out[13] = byte(lo >> 16)
	out[14] = byte(lo >> 8)
	out[15] = byte(lo)
	return out, nil
}

func mulAdd128(hi, lo, mul, add uint64) (uint64, uint64, bool) {
	loHi, loLo := bits.Mul64(lo, mul)
	hiHi, hiLo := bits.Mul64(hi, mul)
	if hiHi != 0 {
		return 0, 0, true
	}
	nHi, carry := bits.Add64(loHi, hiLo, 0)
	if carry != 0 {
		return 0, 0, true
	}
	nLo, carry := bits.Add64(loLo, add, 0)
	if carry != 0 {
		nHi++
		if nHi == 0 {
			return 0, 0, true
		}
	}
	return nHi, nLo, false
}
