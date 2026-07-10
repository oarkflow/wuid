//go:build unsafe_strings
// +build unsafe_strings

package wuid

import (
	"runtime"
	"unsafe"
)

// WithStringZeroCopy invokes fn with a callback-scoped string backed by a stack
// buffer. The string is valid only during fn. The callback must not retain it,
// store it, use it as a long-lived map key, or pass it to another goroutine.
//
// This API is behind the unsafe_strings build tag and exists for narrow logging
// or serialization hot paths that have been benchmarked and reviewed.
func (id ID) WithStringZeroCopy(fn func(s string)) {
	if fn == nil {
		return
	}
	var b [EncodedLen]byte
	encodeBase62Fixed(id, b[:])
	s := unsafe.String(&b[0], len(b))
	fn(s)
	runtime.KeepAlive(&b)
}

// StringZeroCopy is retained only for source compatibility. Even in unsafe
// builds it returns a normal immutable string because returning a zero-copy
// string with a release function is not production-safe in Go.
//
// Deprecated: use String, AppendText, or WithStringZeroCopy.
func (id ID) StringZeroCopy() (string, func()) { return id.String(), func() {} }
