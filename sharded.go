package wuid

import (
	"errors"
	"runtime"
	"sync/atomic"
)

// ShardedGenerator spreads ID generation across multiple monotonic generators.
// It is useful for very high-concurrency services where one Generator mutex
// becomes a bottleneck. Each shard is monotonic, but the aggregate output is
// timestamp-sortable rather than globally sequence-monotonic across shards.
type ShardedGenerator struct {
	shards []*Generator
	mask   uint64
	next   atomic.Uint64
}

// NewShardedGenerator creates a concurrency-safe generator made from multiple
// secure UUIDv7 generators. shardCount <= 0 uses GOMAXPROCS*4, with a minimum
// of 4 shards.
func NewShardedGenerator(shardCount int, options ...Option) (*ShardedGenerator, error) {
	if shardCount <= 0 {
		shardCount = runtime.GOMAXPROCS(0) * 4
		if shardCount < 4 {
			shardCount = 4
		}
	}
	// Round to a power of two so selecting a shard is a cheap bit mask rather
	// than an integer division.
	pow2 := 1
	for pow2 < shardCount {
		pow2 <<= 1
	}
	shards := make([]*Generator, pow2)
	for i := range shards {
		shards[i] = NewGenerator(options...)
	}
	return &ShardedGenerator{shards: shards, mask: uint64(pow2 - 1)}, nil
}

// ShardCount returns the number of internal generators.
func (g *ShardedGenerator) ShardCount() int {
	if g == nil {
		return 0
	}
	return len(g.shards)
}

// NewFromShard creates an ID from a caller-selected shard. This avoids the
// round-robin atomic counter and is the fastest high-concurrency path when the
// caller already has a stable worker/goroutine/partition index.
func (g *ShardedGenerator) NewFromShard(shard uint64) (ID, error) {
	if g == nil || len(g.shards) == 0 {
		return ID{}, errors.New("wuid: nil or empty sharded generator")
	}
	return g.shards[shard&g.mask].New()
}

// New creates a UUIDv7-compatible ID using one shard.
func (g *ShardedGenerator) New() (ID, error) {
	if g == nil || len(g.shards) == 0 {
		return ID{}, errors.New("wuid: nil or empty sharded generator")
	}
	i := g.next.Add(1) - 1
	return g.shards[i&g.mask].New()
}

// MustNew creates an ID or panics on random-source/clock failure.
func (g *ShardedGenerator) MustNew() ID {
	id, err := g.New()
	if err != nil {
		panic(err)
	}
	return id
}

// NewString creates a canonical fixed-width Base62 string.
func (g *ShardedGenerator) NewString() (string, error) {
	id, err := g.New()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// AppendText appends a newly generated canonical Base62 ID to dst.
func (g *ShardedGenerator) AppendText(dst []byte) ([]byte, error) {
	id, err := g.New()
	if err != nil {
		return dst, err
	}
	return id.AppendText(dst), nil
}
