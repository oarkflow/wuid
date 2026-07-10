//go:build !unsafe_strings

package wuid

// WithStringZeroCopy invokes fn with the canonical ID string.
//
// In normal builds this is intentionally safe and may allocate. Build with
// -tags unsafe_strings to enable the callback-scoped unsafe implementation.
func (id ID) WithStringZeroCopy(fn func(s string)) {
	if fn == nil {
		return
	}
	fn(id.String())
}

// StringZeroCopy is retained only for source compatibility. It returns a normal
// immutable string in safe builds and a no-op release function.
//
// Deprecated: use String, AppendText, or WithStringZeroCopy. A returned string
// cannot be made truly zero-copy and production-safe in Go.
func (id ID) StringZeroCopy() (string, func()) { return id.String(), func() {} }
