package wuid

import "fmt"

func parseHexStringToID(s string) (ID, error) {
	var id ID
	if len(s) != HexLen {
		return id, ErrInvalidLength
	}
	for i := 0; i < len(id); i++ {
		hi, ok := fromHex(s[i*2])
		if !ok {
			return ID{}, fmt.Errorf("%w: invalid hex character %q at byte %d", ErrInvalidID, s[i*2], i*2)
		}
		lo, ok := fromHex(s[i*2+1])
		if !ok {
			return ID{}, fmt.Errorf("%w: invalid hex character %q at byte %d", ErrInvalidID, s[i*2+1], i*2+1)
		}
		id[i] = hi<<4 | lo
	}
	return id, nil
}

func parseHexBytesToID(s []byte) (ID, error) {
	var id ID
	if len(s) != HexLen {
		return id, ErrInvalidLength
	}
	for i := 0; i < len(id); i++ {
		hi, ok := fromHex(s[i*2])
		if !ok {
			return ID{}, fmt.Errorf("%w: invalid hex character %q at byte %d", ErrInvalidID, s[i*2], i*2)
		}
		lo, ok := fromHex(s[i*2+1])
		if !ok {
			return ID{}, fmt.Errorf("%w: invalid hex character %q at byte %d", ErrInvalidID, s[i*2+1], i*2+1)
		}
		id[i] = hi<<4 | lo
	}
	return id, nil
}

func parseUUIDStringToID(s string) (ID, error) {
	var id ID
	if len(s) != UUIDLen {
		return id, ErrInvalidLength
	}
	var nibble byte
	seenHigh := false
	out := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return ID{}, ErrInvalidID
			}
			continue
		}
		v, ok := fromHex(c)
		if !ok {
			return ID{}, fmt.Errorf("%w: invalid hex character %q at byte %d", ErrInvalidID, c, i)
		}
		if !seenHigh {
			nibble = v << 4
			seenHigh = true
			continue
		}
		if out >= len(id) {
			return ID{}, ErrInvalidID
		}
		id[out] = nibble | v
		out++
		seenHigh = false
	}
	if out != len(id) || seenHigh {
		return ID{}, ErrInvalidID
	}
	return id, nil
}

func parseUUIDBytesToID(s []byte) (ID, error) {
	var id ID
	if len(s) != UUIDLen {
		return id, ErrInvalidLength
	}
	var nibble byte
	seenHigh := false
	out := 0
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return ID{}, ErrInvalidID
			}
			continue
		}
		v, ok := fromHex(c)
		if !ok {
			return ID{}, fmt.Errorf("%w: invalid hex character %q at byte %d", ErrInvalidID, c, i)
		}
		if !seenHigh {
			nibble = v << 4
			seenHigh = true
			continue
		}
		if out >= len(id) {
			return ID{}, ErrInvalidID
		}
		id[out] = nibble | v
		out++
		seenHigh = false
	}
	if out != len(id) || seenHigh {
		return ID{}, ErrInvalidID
	}
	return id, nil
}

func fromHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}
