# wuid

`wuid` is a production-focused Go package for short, sortable, globally unique identifiers.

It provides two ID families:

| Type | Text length | Binary length | Sortable | Coordination | Best use |
|---|---:|---:|---|---|---|
| `ID` | 22 chars Base62 | 16 bytes | Yes | None | Default public/database/event/job/request IDs |
| `ShortID` | 11 chars Base62 | 8 bytes | Yes | Unique worker ID required | Very short internal IDs in a controlled fleet |

The default `ID` is UUIDv7-compatible and intentionally avoids machine fingerprints. It uses a 48-bit Unix millisecond timestamp plus 74 bits of crypto-random monotonic entropy.

```text
48-bit Unix millisecond timestamp | UUIDv7 version/variant | 74-bit crypto-random monotonic entropy
```

The canonical representation is fixed-width Base62:

```text
031QO4Ni3mG7lQBGNQsDV7
```

Fixed width matters: normal lexical string sorting preserves ID order.

## Install

```bash
go get github.com/oarkflow/wuid
```

## Quick start

```go
package main

import (
    "fmt"

    "github.com/oarkflow/wuid"
)

func main() {
    id := wuid.New()

    fmt.Println(id.String())     // 22-char sortable Base62
    fmt.Println(id.UUIDString()) // dashed UUIDv7-compatible text
    fmt.Println(id.Hex())        // 32-char hex
    fmt.Println(id.Time())       // embedded UTC timestamp
}
```

Use explicit error handling when random-source or clock errors must be surfaced:

```go
id, err := wuid.NewE()
if err != nil {
    panic(err)
}
```

## Zero-allocation hot path

Safe Go strings allocate when the caller can retain the value. For hot paths, use append APIs with caller-owned buffers:

```go
buf := make([]byte, 0, wuid.EncodedLen)

id := wuid.New()
buf = id.AppendText(buf[:0])

buf = wuid.AppendNewText(buf[:0])
```

Useful append APIs:

```go
id.AppendText(dst)    // canonical 22-char Base62
id.AppendString(dst)  // alias
id.AppendBase62(dst)
id.AppendBase32(dst)
id.AppendHex(dst)
id.AppendUUID(dst)
id.AppendBytes(dst)
```

## Parse and validate

```go
id, err := wuid.Parse("031QO4Ni3mG7lQBGNQsDV7")
```

`Parse` accepts:

- canonical or shorter Base62
- fixed Crockford Base32
- 32-character hex
- dashed UUID text

For byte slices without a string allocation:

```go
id, err := wuid.ParseBytes(data)
```

For raw 16-byte binary IDs:

```go
id, err := wuid.FromBytes(raw16)
```

For strict UUIDv7 validation:

```go
id, err := wuid.ParseStrict(text)
if err != nil {
    panic(err)
}
```

Generated IDs satisfy:

```go
id.IsUUIDv7()
id.Validate()
```

## JSON, SQL, binary, text

`ID` implements:

- `encoding.TextMarshaler`
- `encoding.TextUnmarshaler`
- `encoding.BinaryMarshaler`
- `encoding.BinaryUnmarshaler`
- `json.Marshaler`
- `json.Unmarshaler`
- `database/sql/driver.Valuer`
- `sql.Scanner`

JSON and SQL use canonical 22-character Base62 text.

## High-concurrency generation

The default `Generator` gives strict per-generator monotonic order and is safe for concurrent use:

```go
g := wuid.NewGenerator()
id, err := g.New()
```

For extremely high-concurrency services, use a sharded generator:

```go
g, err := wuid.NewShardedGenerator(0) // GOMAXPROCS*4 shards
if err != nil {
    panic(err)
}
id, err := g.New()
```

A `ShardedGenerator` reduces single-generator mutex contention in workloads with many independent workers. Each shard is monotonic; the aggregate stream is timestamp-sortable but not strictly sequence-monotonic across shards. For maximum throughput when you already have a worker/partition index, use `NewFromShard(index)` to avoid the internal round-robin atomic counter.

## 64-bit shortest mode

`ShortID` is an 11-character coordinated Snowflake-style ID:

```text
40-bit ms timestamp since 2023-01-01 | 10-bit worker ID | 14-bit sequence
```

Capacity:

- 1,024 coordinated workers
- 16,384 IDs/ms/worker
- about 34.8 years from the default epoch

Use it only when every process has a globally unique worker ID.

```go
flake, err := wuid.NewFlake(17)
if err != nil {
    panic(err)
}

sid, err := flake.New()
if err != nil {
    panic(err)
}

fmt.Println(sid.String()) // 11 chars
```

Environment-based worker ID:

```bash
export WUID_WORKER_ID=17
```

```go
flake, err := wuid.NewFlakeFromEnv("")
```

## Examples

Runnable examples are included under `examples/`:

- `examples/basic`
- `examples/json`
- `examples/zero_alloc`
- `examples/http_request_id`
- `examples/shortid`
- `examples/sharded`

Run one:

```bash
go run ./examples/basic
```

Run all builds/tests:

```bash
go test ./...
go test -race ./...
go test -bench=. -benchmem
```

## Security and uniqueness

Default `ID` values are globally unique in practical cryptographic terms without central coordination. The generator uses `crypto/rand` for per-millisecond entropy and monotonic increments inside the same millisecond.

Do not use sortable IDs as bearer secrets. Sortable IDs intentionally expose creation time. For sessions, API keys, password reset links, or private download tokens, generate a separate fully random secret with at least 128 bits of entropy.

## Unsafe string support

The normal build is fully safe. The old pooled-buffer string API is not used because returning a mutable pooled-buffer-backed string is not production-safe.

With `-tags unsafe_strings`, `WithStringZeroCopy` provides a callback-scoped unsafe string for narrow, reviewed hot paths. The callback must not retain the string.

## Design guarantees

- UUIDv7-compatible version and variant bits
- 22-character fixed-width Base62 canonical text
- lexical sort order matches binary/time order
- secure randomness by default
- no machine fingerprint collision dependency
- concurrency-safe generation
- monotonic same-millisecond generation per generator
- clock rollback protection
- zero-allocation append APIs
- JSON, SQL, text, binary integration
- optional coordinated 64-bit shortest IDs
- tests, race tests, fuzz targets, benchmarks, runnable examples
