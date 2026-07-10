# wuid Production Tasks

## Done

- [x] UUIDv7-compatible default 128-bit ID
- [x] 22-character fixed-width Base62 canonical text
- [x] Lexically sortable text representation
- [x] Crypto-random per-millisecond entropy
- [x] Monotonic same-millisecond generation per generator
- [x] Clock rollback protection
- [x] Concurrency-safe default generator
- [x] High-concurrency sharded generator
- [x] 64-bit coordinated `ShortID`
- [x] Worker ID parsing and environment integration
- [x] Base62, Base32, hex, UUID formatting
- [x] String and byte-slice parsing APIs
- [x] Strict UUIDv7 validation APIs
- [x] JSON marshal/unmarshal
- [x] SQL `driver.Valuer` and `Scanner`
- [x] Text and binary marshal/unmarshal
- [x] Zero-allocation append APIs
- [x] Unsafe string support isolated behind build tag
- [x] Race/concurrency tests
- [x] Fuzz targets
- [x] Benchmarks
- [x] Runnable examples
- [x] README and security documentation

## Intentional non-goals

- [ ] Bearer-token generation. Sortable IDs are public identifiers, not secrets.
- [ ] Automatic uncoordinated worker IDs for `ShortID`. That would weaken collision guarantees.
- [ ] Returning pooled-buffer-backed strings. That is not production-safe in Go.
