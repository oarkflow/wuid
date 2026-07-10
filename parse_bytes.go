package wuid

import (
	"bytes"
	"fmt"
)

var (
	ErrInvalidVersion = fmt.Errorf("%w: UUID version is not 7", ErrInvalidID)
	ErrInvalidVariant = fmt.Errorf("%w: UUID variant is not RFC 9562", ErrInvalidID)
)

// FromBytes constructs an ID from its raw 16-byte binary representation.
// The input is copied, so the returned ID is independent of b.
func FromBytes(b []byte) (ID, error) {
	var id ID
	if len(b) != len(id) {
		return id, ErrInvalidLength
	}
	copy(id[:], b)
	return id, nil
}

// MustFromBytes is like FromBytes but panics on invalid input.
func MustFromBytes(b []byte) ID {
	id, err := FromBytes(b)
	if err != nil {
		panic(err)
	}
	return id
}

// ParseBytes decodes textual Base62, Crockford Base32, hex, or dashed UUID
// bytes. Leading and trailing ASCII/Unicode whitespace is ignored.
func ParseBytes(text []byte) (ID, error) {
	text = bytes.TrimSpace(text)
	switch len(text) {
	case EncodedLen:
		return ParseBase62Bytes(text)
	case Base32Len:
		return ParseBase32Bytes(text)
	case HexLen:
		return ParseHexBytes(text)
	case UUIDLen:
		return ParseUUIDBytes(text)
	default:
		if len(text) > 0 && len(text) < EncodedLen {
			return ParseBase62Bytes(text)
		}
		return ID{}, ErrInvalidLength
	}
}

// MustParseBytes is like ParseBytes but panics on invalid input.
func MustParseBytes(text []byte) ID {
	id, err := ParseBytes(text)
	if err != nil {
		panic(err)
	}
	return id
}

// ParseStrict decodes text and verifies that the result is a non-zero UUIDv7
// value with RFC 9562 variant bits.
func ParseStrict(s string) (ID, error) {
	id, err := Parse(s)
	if err != nil {
		return ID{}, err
	}
	if err := id.Validate(); err != nil {
		return ID{}, err
	}
	return id, nil
}

// ParseStrictBytes is the byte-slice equivalent of ParseStrict.
func ParseStrictBytes(text []byte) (ID, error) {
	id, err := ParseBytes(text)
	if err != nil {
		return ID{}, err
	}
	if err := id.Validate(); err != nil {
		return ID{}, err
	}
	return id, nil
}

// ParseBase62Bytes decodes fixed-width or shorter Base62 text bytes.
func ParseBase62Bytes(text []byte) (ID, error) {
	var out ID
	if len(text) == 0 || len(text) > EncodedLen {
		return out, ErrInvalidLength
	}
	if len(text) == EncodedLen {
		return parseBase62FixedBytes(text)
	}
	for i, c := range text {
		d := base62DecodeMap[c]
		if d == 0xff {
			return ID{}, fmt.Errorf("%w: invalid Base62 character %q at byte %d", ErrInvalidID, c, i)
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

// ParseBase32Bytes decodes fixed-width Crockford Base32 text bytes.
func ParseBase32Bytes(text []byte) (ID, error) {
	var out ID
	if len(text) != Base32Len {
		return out, ErrInvalidLength
	}
	for i, c := range text {
		v := base32DecodeMap[c]
		if v == 0xff {
			return ID{}, fmt.Errorf("%w: invalid Base32 character %q at byte %d", ErrInvalidID, c, i)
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

// ParseHexBytes decodes a 32-character hexadecimal ID from bytes.
func ParseHexBytes(text []byte) (ID, error) { return parseHexBytesToID(text) }

// ParseUUIDBytes decodes a dashed RFC 9562 UUID string from bytes.
func ParseUUIDBytes(text []byte) (ID, error) { return parseUUIDBytesToID(text) }

// IsUUIDv7 reports whether id has UUIDv7 version and RFC 9562 variant bits.
func (id ID) IsUUIDv7() bool { return id.Version() == 7 && id.Variant() == 2 }

// Validate verifies that id is non-zero and has UUIDv7 version/variant bits.
func (id ID) Validate() error {
	if id.IsZero() {
		return ErrInvalidID
	}
	if id.Version() != 7 {
		return ErrInvalidVersion
	}
	if id.Variant() != 2 {
		return ErrInvalidVariant
	}
	return nil
}
