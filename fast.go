package wuid

import (
	crand "crypto/rand"
	"encoding/binary"
	"runtime"
	"sync/atomic"
	"time"
)

const fastSeqBits = 16
const fastSeqMask = uint64(1<<fastSeqBits - 1)
const fastMaxUnixMilli = uint64(1<<48 - 1)

var cachedUnixMilli atomic.Int64

func init() {
	cachedUnixMilli.Store(time.Now().UnixMilli())
	go func() {
		t := time.NewTicker(time.Millisecond)
		defer t.Stop()
		for now := range t.C {
			cachedUnixMilli.Store(now.UnixMilli())
		}
	}()
}

func fastUnixMilli() int64 {
	if v := cachedUnixMilli.Load(); v > 0 {
		return v
	}
	return time.Now().UnixMilli()
}

// FastGenerator is a lock-free high-throughput UUIDv7-compatible generator.
// It is seeded once with crypto/rand and then uses a 16-bit per-millisecond
// sequence. Use Generator when you need custom clocks/readers or per-ms crypto
// random tails. IDs are public identifiers, not bearer secrets.
type FastGenerator struct {
	prefix uint64        // 58 cryptographically random bits.
	state  atomic.Uint64 // (logical_unix_ms << 16) | sequence
}

// NewFastGenerator creates a high-performance generator seeded by crypto/rand.
func NewFastGenerator() (*FastGenerator, error) {
	var b [8]byte
	if _, err := crand.Read(b[:]); err != nil {
		return nil, err
	}
	prefix := binary.BigEndian.Uint64(b[:]) & ((uint64(1) << 58) - 1)
	g := &FastGenerator{prefix: prefix}
	g.state.Store(uint64(fastUnixMilli()) << fastSeqBits)
	return g, nil
}

func mustNewFastGenerator() *FastGenerator {
	g, err := NewFastGenerator()
	if err != nil {
		panic(err)
	}
	return g
}

// New creates an ID. It is lock-free and safe for concurrent use.
func (g *FastGenerator) New() ID {
	if g == nil {
		return ID{}
	}
	for {
		next := g.state.Add(1)
		use := next >> fastSeqBits
		seq := uint16(next & fastSeqMask)
		now := uint64(fastUnixMilli())
		if now > fastMaxUnixMilli {
			now = fastMaxUnixMilli
		}
		if use < now {
			target := now << fastSeqBits
			if g.state.CompareAndSwap(next, target) {
				return composeFastUUIDv7(now, g.prefix, 0)
			}
			continue
		}
		return composeFastUUIDv7(use, g.prefix, seq)
	}
}

func composeFastUUIDv7(ms uint64, prefix58 uint64, seq uint16) ID {
	var id ID
	id[0] = byte(ms >> 40)
	id[1] = byte(ms >> 32)
	id[2] = byte(ms >> 24)
	id[3] = byte(ms >> 16)
	id[4] = byte(ms >> 8)
	id[5] = byte(ms)
	p := prefix58 & ((uint64(1) << 58) - 1)
	id[6] = 0x70 | byte(p>>54)
	id[7] = byte(p >> 46)
	id[8] = 0x80 | byte((p>>40)&0x3f)
	id[9] = byte(p >> 32)
	id[10] = byte(p >> 24)
	id[11] = byte(p >> 16)
	id[12] = byte(p >> 8)
	id[13] = byte(p)
	id[14] = byte(seq >> 8)
	id[15] = byte(seq)
	return id
}

// FastShardedGenerator spreads FastGenerator state across shards. For parallel
// benchmarks, NewFromShard is the fastest path because it avoids shard-selection
// atomics on every ID.
type FastShardedGenerator struct {
	shards []*FastGenerator
	mask   uint64
	next   atomic.Uint64
}

// NewFastShardedGenerator creates a sharded high-throughput generator.
func NewFastShardedGenerator(shardCount int) (*FastShardedGenerator, error) {
	if shardCount <= 0 {
		shardCount = max(runtime.GOMAXPROCS(0) * 8, 8)
	}
	pow2 := 1
	for pow2 < shardCount {
		pow2 <<= 1
	}
	g := &FastShardedGenerator{shards: make([]*FastGenerator, pow2), mask: uint64(pow2 - 1)}
	for i := range g.shards {
		shard, err := NewFastGenerator()
		if err != nil {
			return nil, err
		}
		g.shards[i] = shard
	}
	return g, nil
}

// New creates an ID using round-robin shard selection.
func (g *FastShardedGenerator) New() ID {
	if g == nil || len(g.shards) == 0 {
		return ID{}
	}
	i := g.next.Add(1) - 1
	return g.shards[i&g.mask].New()
}

// NewFromShard creates an ID from a caller-selected shard. Use this in worker,
// partition, or goroutine-local hot paths.
func (g *FastShardedGenerator) NewFromShard(shard uint64) ID {
	if g == nil || len(g.shards) == 0 {
		return ID{}
	}
	return g.shards[shard&g.mask].New()
}
