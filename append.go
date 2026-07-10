package wuid

import "encoding/hex"

// AppendString appends the canonical Base62 representation to dst.
// It is an alias for AppendText and exists for discoverability.
func (id ID) AppendString(dst []byte) []byte { return id.AppendText(dst) }

// AppendBase32 appends the fixed-width Crockford Base32 representation to dst.
func (id ID) AppendBase32(dst []byte) []byte {
	var out [Base32Len]byte
	encodeBase32Fixed(id, out[:])
	return append(dst, out[:]...)
}

// AppendUUID appends the dashed RFC 9562 UUID representation to dst.
func (id ID) AppendUUID(dst []byte) []byte {
	old := len(dst)
	dst = append(dst, make([]byte, UUIDLen)...)
	b := dst[old:]
	hex.Encode(b[0:8], id[0:4])
	b[8] = '-'
	hex.Encode(b[9:13], id[4:6])
	b[13] = '-'
	hex.Encode(b[14:18], id[6:8])
	b[18] = '-'
	hex.Encode(b[19:23], id[8:10])
	b[23] = '-'
	hex.Encode(b[24:36], id[10:16])
	return dst
}

// AppendNewString appends a newly generated canonical Base62 ID to dst.
// It is an alias for AppendNewText.
func AppendNewString(dst []byte) []byte { return AppendNewText(dst) }
