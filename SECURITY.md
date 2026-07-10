# Security Policy

## Scope

`wuid` generates public identifiers, database IDs, request IDs, job IDs, event IDs, and correlation IDs.

It is not a bearer-token package.

## Secure defaults

The default `ID` generator is UUIDv7-compatible and uses:

- `crypto/rand` for fresh entropy
- 74 bits of entropy in the UUIDv7 tail
- monotonic tail increments inside the same millisecond
- no MAC address, hostname, PID, or machine fingerprint in the default ID
- fixed UUIDv7 version and RFC 9562 variant bits
- clock rollback protection

## Uniqueness model

Default `ID` values are globally unique in practical cryptographic terms without central coordination.

`ShortID` is collision-free only when worker IDs are globally coordinated. Do not auto-generate `ShortID` worker IDs from hostnames, MAC addresses, or random values if collision freedom matters. Use deployment-controlled values such as Kubernetes StatefulSet ordinals, allocated worker IDs, or a central allocator.

## Not for secrets

Sortable IDs expose creation time. Do not use them as:

- session tokens
- API keys
- password reset tokens
- invite secrets
- private download bearer URLs
- authentication or authorization credentials

For bearer secrets, generate a separate opaque random value with at least 128 bits of entropy, preferably 256 bits.

## Unsafe APIs

The default build does not return zero-copy strings backed by mutable pooled buffers.

The `unsafe_strings` build tag enables only callback-scoped unsafe strings through `WithStringZeroCopy`. The callback must not store the string, return it, use it after the callback returns, or send it to another goroutine.

## Recommended validation

For untrusted input, prefer:

```go
id, err := wuid.ParseStrict(input)
```

or:

```go
id, err := wuid.ParseStrictBytes(input)
```

This verifies non-zero UUIDv7 version and RFC 9562 variant bits.

## Reporting issues

Report security issues privately to the maintainers before public disclosure.
