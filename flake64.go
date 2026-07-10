package wuid

import (
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
)

const (
	flakeEpochUnixMilli int64  = 1672531200000 // 2023-01-01T00:00:00Z
	flakeTimestampBits         = 40
	flakeWorkerBits            = 10
	flakeSequenceBits          = 14
	flakeMaxWorkerID    uint16 = 1<<flakeWorkerBits - 1
	flakeMaxSequence    uint16 = 1<<flakeSequenceBits - 1
	flakeTimeShift             = flakeWorkerBits + flakeSequenceBits
	flakeWorkerShift           = flakeSequenceBits
	ShortEncodedLen            = 11
	shortBase62Alphabet        = base62Alphabet
)

var (
	ErrInvalidWorkerID = errors.New("wuid: worker id must be between 0 and 1023")
	ErrFlakeTimeRange  = errors.New("wuid: flake timestamp is outside supported range")
)

// ShortID is a coordinated 64-bit Snowflake-style ID.
//
// It is much shorter than the default 128-bit ID but requires globally unique
// worker IDs. Use it only when worker ID coordination is guaranteed.
type ShortID uint64

// Flake is a concurrency-safe lock-free generator for coordinated 64-bit IDs.
type Flake struct {
	clock     Clock
	epochMS   int64
	workerID  uint16
	fastClock bool
	// state stores ((lastMillisecond + 1) << flakeSequenceBits) | sequence.
	// The +1 offset lets zero mean uninitialized while still supporting ms=0.
	state atomic.Uint64
}

// FlakeOption configures a Flake generator.
type FlakeOption func(*Flake)

// WithFlakeClock configures a custom clock for a Flake generator.
func WithFlakeClock(clock Clock) FlakeOption {
	return func(f *Flake) {
		if clock != nil {
			f.clock = clock
			f.fastClock = false
		}
	}
}

// WithFlakeEpoch configures a custom epoch. Do not change this after IDs have
// been issued unless all consumers know the epoch.
func WithFlakeEpoch(epoch time.Time) FlakeOption {
	return func(f *Flake) { f.epochMS = epoch.UnixMilli() }
}

// NewFlake creates a 64-bit sortable ID generator for a coordinated worker ID.
func NewFlake(workerID uint16, options ...FlakeOption) (*Flake, error) {
	if workerID > flakeMaxWorkerID {
		return nil, ErrInvalidWorkerID
	}
	f := &Flake{clock: realClock{}, epochMS: flakeEpochUnixMilli, workerID: workerID, fastClock: true}
	for _, opt := range options {
		if opt != nil {
			opt(f)
		}
	}
	return f, nil
}

// New creates a new coordinated 64-bit ID.
func (f *Flake) New() (ShortID, error) {
	if f == nil {
		return 0, errors.New("wuid: nil flake")
	}
	if f.clock == nil {
		f.clock = realClock{}
		f.fastClock = true
	}

	if f.fastClock {
		for {
			next := f.state.Add(1)
			useMS := int64(next >> flakeSequenceBits)
			seq := uint16(next & uint64(flakeMaxSequence))
			now := fastUnixMilli() - f.epochMS
			if now < 0 || now >= 1<<flakeTimestampBits {
				return 0, ErrFlakeTimeRange
			}
			if useMS < now {
				target := uint64(now) << flakeSequenceBits
				if f.state.CompareAndSwap(next, target) {
					return ShortID((uint64(now) << flakeTimeShift) | (uint64(f.workerID) << flakeWorkerShift)), nil
				}
				continue
			}
			if useMS >= 1<<flakeTimestampBits {
				return 0, ErrFlakeTimeRange
			}
			v := (uint64(useMS) << flakeTimeShift) | (uint64(f.workerID) << flakeWorkerShift) | uint64(seq)
			return ShortID(v), nil
		}
	}

	ms := f.clock.Now().UnixMilli() - f.epochMS
	if ms < 0 || ms >= 1<<flakeTimestampBits {
		return 0, ErrFlakeTimeRange
	}

	for {
		st := f.state.Load()
		last := int64(-1)
		seq := uint16(0)
		if st != 0 {
			last = int64(st >> flakeSequenceBits)
			seq = uint16(st & uint64(flakeMaxSequence))
		}

		useMS := ms
		if useMS < last {
			useMS = last
		}

		var nextSeq uint16
		if useMS == last {
			if seq == flakeMaxSequence {
				for {
					runtime.Gosched()
					useMS = f.clock.Now().UnixMilli() - f.epochMS
					if useMS < 0 || useMS >= 1<<flakeTimestampBits {
						return 0, ErrFlakeTimeRange
					}
					if useMS > last {
						break
					}
				}
				nextSeq = 0
			} else {
				nextSeq = seq + 1
			}
		} else {
			nextSeq = 0
		}

		nextState := (uint64(useMS) << flakeSequenceBits) | uint64(nextSeq)
		if f.state.CompareAndSwap(st, nextState) {
			v := (uint64(useMS) << flakeTimeShift) | (uint64(f.workerID) << flakeWorkerShift) | uint64(nextSeq)
			return ShortID(v), nil
		}
	}
}

// NewString creates a new fixed-width 11-character ShortID string.
func (f *Flake) NewString() (string, error) {
	id, err := f.New()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// MustNew creates a new ShortID or panics on clock/range failure.
func (f *Flake) MustNew() ShortID {
	id, err := f.New()
	if err != nil {
		panic(err)
	}
	return id
}

// AppendNewText appends a newly generated fixed-width ShortID string to dst.
func (f *Flake) AppendNewText(dst []byte) ([]byte, error) {
	id, err := f.New()
	if err != nil {
		return dst, err
	}
	return id.AppendText(dst), nil
}

// String returns the fixed-width 11-character Base62 representation.
func (id ShortID) String() string { return id.Base62() }

// Uint64 returns the raw 64-bit value.
func (id ShortID) Uint64() uint64 { return uint64(id) }

// Time returns the embedded timestamp using the default flake epoch.
func (id ShortID) Time() time.Time {
	ms := int64(uint64(id)>>flakeTimeShift) + flakeEpochUnixMilli
	return time.UnixMilli(ms).UTC()
}

// TimeWithEpoch returns the embedded timestamp using the supplied epoch.
func (id ShortID) TimeWithEpoch(epoch time.Time) time.Time {
	ms := int64(uint64(id)>>flakeTimeShift) + epoch.UnixMilli()
	return time.UnixMilli(ms).UTC()
}

// WorkerID extracts the coordinated worker ID.
func (id ShortID) WorkerID() uint16 {
	return uint16((uint64(id) >> flakeWorkerShift) & uint64(flakeMaxWorkerID))
}

// Sequence extracts the per-millisecond sequence.
func (id ShortID) Sequence() uint16 { return uint16(uint64(id) & uint64(flakeMaxSequence)) }

// Base62 returns a fixed-width 11-character Base62 representation.
func (id ShortID) Base62() string {
	var out [ShortEncodedLen]byte
	encodeShortBase62(uint64(id), out[:])
	return string(out[:])
}

// AppendText appends the fixed-width 11-character Base62 representation to dst.
func (id ShortID) AppendText(dst []byte) []byte { return id.AppendBase62(dst) }

// AppendBase62 appends the fixed-width 11-character Base62 representation to dst.
func (id ShortID) AppendBase62(dst []byte) []byte {
	var out [ShortEncodedLen]byte
	encodeShortBase62(uint64(id), out[:])
	return append(dst, out[:]...)
}

func encodeShortBase62(v uint64, dst []byte) {
	if len(dst) < ShortEncodedLen {
		panic("wuid: short base62 destination too short")
	}
	a := v / base62Pow9
	v -= a * base62Pow9
	b := v / base62Pow6
	v -= b * base62Pow6
	c := v / base62Pow3
	d := v - c*base62Pow3
	copy(dst[0:2], base62Table2[a][:])
	copy(dst[2:5], base62Table3[b][:])
	copy(dst[5:8], base62Table3[c][:])
	copy(dst[8:11], base62Table3[d][:])
}

// ParseShort decodes a fixed-width or shorter Base62 ShortID.
func ParseShort(s string) (ShortID, error) { return ParseShortBytes([]byte(s)) }

// ParseShortBytes decodes a fixed-width or shorter Base62 ShortID from bytes.
func ParseShortBytes(text []byte) (ShortID, error) {
	if len(text) == 0 || len(text) > ShortEncodedLen {
		return 0, ErrInvalidLength
	}
	var v uint64
	for i, c := range text {
		d := base62DecodeMap[c]
		if d == 0xff {
			return 0, fmt.Errorf("%w: invalid Base62 character %q at byte %d", ErrInvalidID, c, i)
		}
		if v > (^uint64(0)-uint64(d))/62 {
			return 0, fmt.Errorf("%w: ShortID overflows 64 bits", ErrInvalidID)
		}
		v = v*62 + uint64(d)
	}
	return ShortID(v), nil
}
