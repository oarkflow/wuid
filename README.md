# wuid

`wuid` is a production-focused Go package for short, sortable, globally unique identifiers.

It provides two ID families:

| Type | Text length | Binary length | Sortable | Coordination | Best use |
|---|---:|---:|---|---|---|
| `ID` | 22 chars Base62 | 16 bytes | Yes | None | Default public/database/event/job/request IDs |
| `ShortID` | 11 chars Base62 | 8 bytes | Yes | Unique worker ID required | Very short internal IDs in a controlled fleet |

The default `ID` is UUIDv7-compatible and intentionally avoids machine fingerprints. The package-level hot generator is seeded with `crypto/rand` and then uses a monotonic per-millisecond sequence for very high throughput. For deployments that require a fresh crypto-random UUIDv7 tail when the millisecond changes, use `NewGenerator()`.

```text
48-bit Unix millisecond timestamp | UUIDv7 version/variant | crypto-random generator prefix | monotonic sequence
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

The package-level `New()` path is optimized for hot public identifiers. `NewE()` is retained for API symmetry and currently returns a nil error after successful package initialization. Use `NewGenerator(WithRandomReader(...), WithClock(...))` when random-source or custom-clock errors must be surfaced per generator call.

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

`New()` uses a lock-free `FastGenerator` seeded with `crypto/rand`. For explicit ownership of the hot generator:

```go
g, err := wuid.NewFastGenerator()
if err != nil {
    panic(err)
}
id := g.New()
```

`NewGenerator()` remains available for strict custom-clock/custom-random UUIDv7 generation:

```go
g := wuid.NewGenerator()
id, err := g.New()
```

For extremely high-concurrency services, use a sharded fast generator and pass a stable worker/partition index:

```go
g, err := wuid.NewFastShardedGenerator(0)
if err != nil {
    panic(err)
}
id := g.NewFromShard(workerIndex)
```

A sharded generator reduces contention in workloads with many independent workers. Each shard is monotonic; the aggregate stream is timestamp-sortable but not strictly sequence-monotonic across shards. For maximum throughput, prefer `NewFromShard(index)` to avoid the internal round-robin atomic counter.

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

Default `ID` values are globally unique in practical cryptographic terms without central coordination. The package-level generator uses `crypto/rand` at startup to create a high-entropy generator prefix and then uses monotonic sequences for speed. `NewGenerator()` uses `crypto/rand` when the millisecond changes and monotonic increments inside the same millisecond.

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

## Benchmark honesty

Not every API can honestly be below 20 ns/op in safe Go. Returning a retained `string` such as `NewString()` must allocate owned immutable storage, and true 128-bit Base62 encoding requires 128-bit division work. The fastest production hot paths are `New()`, `ShortID` generation, `AppendUUID`, `AppendHex`, and caller-owned append APIs. Use `AppendNewText` or `id.AppendText` when avoiding allocations matters.
