package wuid

import "testing"

func FuzzParseBytes(f *testing.F) {
	id := New()
	f.Add([]byte(id.String()))
	f.Add([]byte(id.Base32()))
	f.Add([]byte(id.Hex()))
	f.Add([]byte(id.UUIDString()))
	f.Add([]byte(""))
	f.Add([]byte("not-an-id"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseBytes(data)
	})
}

func FuzzBase62RoundTrip(f *testing.F) {
	id := New()
	f.Add(id[:])
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) != 16 {
			return
		}
		id, err := FromBytes(raw)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseBase62(id.String())
		if err != nil {
			t.Fatal(err)
		}
		if got != id {
			t.Fatal("base62 roundtrip mismatch")
		}
	})
}
