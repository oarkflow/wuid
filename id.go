// Package wuid provides short, sortable, production-grade unique identifiers.
//
// The default ID is a UUIDv7-compatible 128-bit value encoded as a fixed-width
// 22-character Base62 string. Its binary/text sort order follows creation time,
// and its random component is generated with crypto/rand by default.
package wuid

import (
	"bytes"
	"crypto/rand"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	// EncodedLen is the fixed Base62 string length for a 128-bit ID.
	EncodedLen = 22
	// HexLen is the hexadecimal string length for a 128-bit ID.
	HexLen = 32
	// Base32Len is the fixed Crockford Base32 string length for a 128-bit ID.
	Base32Len = 26
	// UUIDLen is the RFC 9562 dashed UUID string length.
	UUIDLen = 36

	maxUnixMilli48 = int64(1<<48 - 1)
)

var (
	ErrInvalidID       = errors.New("wuid: invalid id")
	ErrInvalidLength   = errors.New("wuid: invalid id length")
	ErrInvalidTime     = errors.New("wuid: unix millisecond timestamp is outside 48-bit range")
	ErrRandomSourceNil = errors.New("wuid: random source is nil")
)

// ID is a UUIDv7-compatible, time-sortable 128-bit identifier.
//
// Layout follows RFC 9562 UUIDv7:
//
//   - 48 bits: Unix timestamp in milliseconds, big-endian
//   - 4 bits:  UUID version, always 7
//   - 12 bits: random/monotonic rand_a
//   - 2 bits:  UUID variant, always RFC 4122/9562 variant 10
//   - 62 bits: random/monotonic rand_b
//
// The effective entropy is 74 bits per millisecond. Within one process and one
// generator, IDs generated in the same millisecond are monotonic.
type ID [16]byte

// Generator creates monotonic UUIDv7-compatible IDs. It is safe for concurrent use.
type Generator struct {
	mu      sync.Mutex
	clock   Clock
	random  io.Reader
	lastMS  int64
	lastRnd [10]byte // bytes 6..15 with version/variant bits already applied
}

// Clock allows deterministic tests and custom time sources.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// Option configures a Generator.
type Option func(*Generator)

// WithClock configures a custom clock. A nil clock is ignored.
func WithClock(clock Clock) Option {
	return func(g *Generator) {
		if clock != nil {
			g.clock = clock
		}
	}
}

// WithRandomReader configures the entropy source. The reader must be safe for
// concurrent use if shared across generators. crypto/rand.Reader is used by default.
func WithRandomReader(r io.Reader) Option {
	return func(g *Generator) {
		if r != nil {
			g.random = r
		}
	}
}

// NewGenerator creates a concurrency-safe ID generator.
func NewGenerator(options ...Option) *Generator {
	g := &Generator{clock: realClock{}, random: rand.Reader, lastMS: -1}
	for _, opt := range options {
		if opt != nil {
			opt(g)
		}
	}
	return g
}

var defaultFastGenerator = mustNewFastGenerator()

// New returns a new UUIDv7-compatible ID from the package-level high-performance generator.
//
// The default generator is lock-free, seeded with crypto/rand at startup, and
// uses a monotonic sequence for same-millisecond IDs. Use NewGenerator when you
// need per-millisecond crypto/rand tails or custom clocks/readers.
func New() ID { return defaultFastGenerator.New() }

// NewE returns a new ID from the package-level generator. The package-level
// generator is seeded at init time, so this function currently cannot fail.
func NewE() (ID, error) { return defaultFastGenerator.New(), nil }

// MustNew returns a new ID. It is retained for compatibility with earlier APIs.
func MustNew() ID { return defaultFastGenerator.New() }

// NewString returns a fixed-width 22-character Base62 ID string.
func NewString() string {
	id := MustNew()
	var out [EncodedLen]byte
	encodeBase62Fixed(id, out[:])
	return string(out[:])
}

// NewStringE returns a fixed-width 22-character Base62 ID string.
func NewStringE() (string, error) {
	id, err := NewE()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// AppendNewText appends a newly generated canonical Base62 ID to dst.
// It is the zero-allocation alternative to NewString for hot paths.
func AppendNewText(dst []byte) []byte {
	id := MustNew()
	return id.AppendText(dst)
}

// AppendNewTextE appends a newly generated canonical Base62 ID to dst and
// returns any random-source or clock error.
func AppendNewTextE(dst []byte) ([]byte, error) {
	id, err := NewE()
	if err != nil {
		return dst, err
	}
	return id.AppendText(dst), nil
}

// New creates a UUIDv7-compatible ID. It is safe for concurrent use.
func (g *Generator) New() (ID, error) {
	if g == nil {
		return ID{}, errors.New("wuid: nil generator")
	}
	if g.clock == nil {
		g.clock = realClock{}
	}
	if g.random == nil {
		return ID{}, ErrRandomSourceNil
	}

	nowMS := g.clock.Now().UnixMilli()
	if nowMS < 0 || nowMS > maxUnixMilli48 {
		return ID{}, ErrInvalidTime
	}

	g.mu.Lock()

	// Never move backwards if the wall clock jumps back.
	if nowMS < g.lastMS {
		nowMS = g.lastMS
	}

	if nowMS == g.lastMS {
		if !incrementUUIDv7Tail(&g.lastRnd) {
			// The 74-bit monotonic space for a single millisecond is exhausted.
			// This is practically unreachable. Preserve correctness by waiting for
			// the clock to move rather than manufacturing duplicate IDs.
			for nowMS <= g.lastMS {
				time.Sleep(time.Microsecond)
				nowMS = g.clock.Now().UnixMilli()
				if nowMS < 0 || nowMS > maxUnixMilli48 {
					g.mu.Unlock()
					return ID{}, ErrInvalidTime
				}
			}
			if err := fillUUIDv7Tail(g.random, &g.lastRnd); err != nil {
				g.mu.Unlock()
				return ID{}, err
			}
			g.lastMS = nowMS
		}
	} else {
		if err := fillUUIDv7Tail(g.random, &g.lastRnd); err != nil {
			g.mu.Unlock()
			return ID{}, err
		}
		g.lastMS = nowMS
	}

	id := composeUUIDv7(nowMS, g.lastRnd)
	g.mu.Unlock()
	return id, nil
}

// FromUnixMilliAndEntropy constructs an ID from a timestamp and 10 entropy
// bytes. Version and variant bits are applied automatically.
func FromUnixMilliAndEntropy(unixMilli int64, entropy [10]byte) (ID, error) {
	if unixMilli < 0 || unixMilli > maxUnixMilli48 {
		return ID{}, ErrInvalidTime
	}
	entropy[0] = 0x70 | (entropy[0] & 0x0f)
	entropy[2] = 0x80 | (entropy[2] & 0x3f)
	return composeUUIDv7(unixMilli, entropy), nil
}

func composeUUIDv7(unixMilli int64, tail [10]byte) ID {
	var id ID
	id[0] = byte(unixMilli >> 40)
	id[1] = byte(unixMilli >> 32)
	id[2] = byte(unixMilli >> 24)
	id[3] = byte(unixMilli >> 16)
	id[4] = byte(unixMilli >> 8)
	id[5] = byte(unixMilli)
	copy(id[6:], tail[:])
	return id
}

func fillUUIDv7Tail(r io.Reader, tail *[10]byte) error {
	if r == nil {
		return ErrRandomSourceNil
	}
	if _, err := io.ReadFull(r, tail[:]); err != nil {
		return err
	}
	// UUID version 7: 0111xxxx.
	tail[0] = 0x70 | (tail[0] & 0x0f)
	// RFC 9562/4122 variant: 10xxxxxx.
	tail[2] = 0x80 | (tail[2] & 0x3f)
	return nil
}

func incrementUUIDv7Tail(tail *[10]byte) bool {
	for i := len(tail) - 1; i >= 0; i-- {
		switch i {
		case 0: // version high nibble is fixed: 0x7
			low := tail[0] & 0x0f
			if low < 0x0f {
				tail[0]++
				return true
			}
			tail[0] = 0x70
		case 2: // variant high bits are fixed: 10xxxxxx
			low := tail[2] & 0x3f
			if low < 0x3f {
				tail[2]++
				return true
			}
			tail[2] = 0x80
		default:
			if tail[i] < 0xff {
				tail[i]++
				return true
			}
			tail[i] = 0
		}
	}
	return false
}

// Parse decodes Base62, Crockford Base32, hex, or dashed UUID text.
func Parse(s string) (ID, error) {
	s = strings.TrimSpace(s)
	switch len(s) {
	case EncodedLen:
		return ParseBase62(s)
	case Base32Len:
		return ParseBase32(s)
	case HexLen:
		return ParseHex(s)
	case UUIDLen:
		return ParseUUID(s)
	default:
		// Accept shorter non-canonical Base62 for interoperability, but String
		// always emits fixed-width sortable Base62.
		if len(s) > 0 && len(s) < EncodedLen {
			return ParseBase62(s)
		}
		return ID{}, ErrInvalidLength
	}
}

// MustParse decodes an ID or panics.
func MustParse(s string) ID {
	id, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return id
}

// ParseHex decodes a 32-character hexadecimal ID.
func ParseHex(s string) (ID, error) { return parseHexStringToID(s) }

// ParseUUID decodes an RFC 9562 dashed UUID string.
func ParseUUID(s string) (ID, error) { return parseUUIDStringToID(s) }

// String returns the canonical fixed-width 22-character Base62 representation.
// This is shorter than hex and preserves lexicographic sort order.
func (id ID) String() string { return id.Base62() }

// Hex returns the 32-character lowercase hexadecimal representation.
func (id ID) Hex() string {
	var b [HexLen]byte
	hex.Encode(b[:], id[:])
	return string(b[:])
}

// UUIDString returns the dashed RFC 9562 UUID representation.
func (id ID) UUIDString() string {
	var b [UUIDLen]byte
	hex.Encode(b[0:8], id[0:4])
	b[8] = '-'
	hex.Encode(b[9:13], id[4:6])
	b[13] = '-'
	hex.Encode(b[14:18], id[6:8])
	b[18] = '-'
	hex.Encode(b[19:23], id[8:10])
	b[23] = '-'
	hex.Encode(b[24:36], id[10:16])
	return string(b[:])
}

// Bytes returns a copy of the binary ID.
func (id ID) Bytes() []byte {
	out := make([]byte, len(id))
	copy(out, id[:])
	return out
}

// IsZero reports whether id is the zero value.
func (id ID) IsZero() bool { return id == ID{} }

// UnixMilli returns the embedded Unix timestamp in milliseconds.
func (id ID) UnixMilli() int64 {
	return int64(id[0])<<40 |
		int64(id[1])<<32 |
		int64(id[2])<<24 |
		int64(id[3])<<16 |
		int64(id[4])<<8 |
		int64(id[5])
}

// Time returns the embedded timestamp in UTC.
func (id ID) Time() time.Time {
	return time.UnixMilli(id.UnixMilli()).UTC()
}

// Version returns the UUID version nibble. For generated IDs this is 7.
func (id ID) Version() byte { return id[6] >> 4 }

// Variant returns the UUID variant top bits. For generated IDs this is 2
// (binary 10, RFC 4122/9562 variant).
func (id ID) Variant() byte { return id[8] >> 6 }

// Compare returns -1, 0, or +1 if id is less than, equal to, or greater than other.
func (id ID) Compare(other ID) int {
	aHi := uint64(id[0])<<56 | uint64(id[1])<<48 | uint64(id[2])<<40 | uint64(id[3])<<32 |
		uint64(id[4])<<24 | uint64(id[5])<<16 | uint64(id[6])<<8 | uint64(id[7])
	bHi := uint64(other[0])<<56 | uint64(other[1])<<48 | uint64(other[2])<<40 | uint64(other[3])<<32 |
		uint64(other[4])<<24 | uint64(other[5])<<16 | uint64(other[6])<<8 | uint64(other[7])
	if aHi < bHi {
		return -1
	}
	if aHi > bHi {
		return 1
	}
	aLo := uint64(id[8])<<56 | uint64(id[9])<<48 | uint64(id[10])<<40 | uint64(id[11])<<32 |
		uint64(id[12])<<24 | uint64(id[13])<<16 | uint64(id[14])<<8 | uint64(id[15])
	bLo := uint64(other[8])<<56 | uint64(other[9])<<48 | uint64(other[10])<<40 | uint64(other[11])<<32 |
		uint64(other[12])<<24 | uint64(other[13])<<16 | uint64(other[14])<<8 | uint64(other[15])
	if aLo < bLo {
		return -1
	}
	if aLo > bLo {
		return 1
	}
	return 0
}

// Less reports whether id sorts before other.
func (id ID) Less(other ID) bool { return id.Compare(other) < 0 }

// Before reports whether id sorts before other.
func (id ID) Before(other ID) bool { return id.Less(other) }

// After reports whether id sorts after other.
func (id ID) After(other ID) bool { return id.Compare(other) > 0 }

// Equal reports whether id and other are identical.
func (id ID) Equal(other ID) bool { return id == other }

// AppendBytes appends the binary ID to dst.
func (id ID) AppendBytes(dst []byte) []byte { return append(dst, id[:]...) }

// AppendHex appends the lowercase hexadecimal representation to dst.
func (id ID) AppendHex(dst []byte) []byte {
	old := len(dst)
	dst = append(dst, make([]byte, HexLen)...)
	hex.Encode(dst[old:], id[:])
	return dst
}

// AppendText appends the canonical Base62 text representation to dst.
func (id ID) AppendText(dst []byte) []byte {
	var b [EncodedLen]byte
	encodeBase62Fixed(id, b[:])
	return append(dst, b[:]...)
}

// MarshalText implements encoding.TextMarshaler using canonical Base62.
func (id ID) MarshalText() ([]byte, error) {
	var b [EncodedLen]byte
	encodeBase62Fixed(id, b[:])
	out := make([]byte, EncodedLen)
	copy(out, b[:])
	return out, nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (id *ID) UnmarshalText(text []byte) error {
	v, err := ParseBytes(text)
	if err != nil {
		return err
	}
	*id = v
	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler.
func (id ID) MarshalBinary() ([]byte, error) { return id.Bytes(), nil }

// UnmarshalBinary implements encoding.BinaryUnmarshaler.
func (id *ID) UnmarshalBinary(data []byte) error {
	if len(data) != len(id) {
		return ErrInvalidLength
	}
	copy(id[:], data)
	return nil
}

// MarshalJSON implements json.Marshaler using canonical Base62.
func (id ID) MarshalJSON() ([]byte, error) {
	var b [EncodedLen + 2]byte
	b[0] = '"'
	encodeBase62Fixed(id, b[1:EncodedLen+1])
	b[EncodedLen+1] = '"'
	out := make([]byte, len(b))
	copy(out, b[:])
	return out, nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (id *ID) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*id = ID{}
		return nil
	}
	if len(data) >= 2 && data[0] == '"' && data[len(data)-1] == '"' {
		text := data[1 : len(data)-1]
		for _, c := range text {
			if c == '\\' || c == '"' {
				var s string
				if err := json.Unmarshal(data, &s); err != nil {
					return err
				}
				v, err := Parse(s)
				if err != nil {
					return err
				}
				*id = v
				return nil
			}
		}
		v, err := ParseBytes(text)
		if err != nil {
			return err
		}
		*id = v
		return nil
	}
	return errors.New("wuid: expected JSON string or null")
}

// Value implements database/sql/driver.Valuer using canonical Base62.
func (id ID) Value() (driver.Value, error) {
	if id.IsZero() {
		return nil, nil
	}
	return id.String(), nil
}

// Scan implements sql.Scanner. It accepts Base62/Base32/hex/UUID text or 16-byte binary values.
func (id *ID) Scan(src any) error {
	if id == nil {
		return errors.New("wuid: Scan on nil *ID")
	}
	switch v := src.(type) {
	case nil:
		*id = ID{}
		return nil
	case string:
		parsed, err := Parse(v)
		if err != nil {
			return err
		}
		*id = parsed
		return nil
	case []byte:
		if len(v) == 16 {
			copy(id[:], v)
			return nil
		}
		parsed, err := Parse(string(v))
		if err != nil {
			return err
		}
		*id = parsed
		return nil
	default:
		return fmt.Errorf("wuid: cannot scan %T", src)
	}
}
