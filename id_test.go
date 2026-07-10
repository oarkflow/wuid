package wuid

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"sort"
	"sync"
	"testing"
	"time"
)

type fixedClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fixedClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fixedClock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type repeatReader byte

func (r repeatReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(r)
	}
	return len(p), nil
}

func TestNewUUIDv7BitsAndTimestamp(t *testing.T) {
	clk := &fixedClock{t: time.UnixMilli(1700000000123)}
	g := NewGenerator(WithClock(clk), WithRandomReader(repeatReader(0x42)))
	id, err := g.New()
	if err != nil {
		t.Fatal(err)
	}
	if got := id.UnixMilli(); got != 1700000000123 {
		t.Fatalf("UnixMilli=%d", got)
	}
	if id.Version() != 7 {
		t.Fatalf("version=%d", id.Version())
	}
	if id.Variant() != 2 {
		t.Fatalf("variant=%b", id.Variant())
	}
}

func TestMonotonicSameMillisecond(t *testing.T) {
	clk := &fixedClock{t: time.UnixMilli(1700000000000)}
	g := NewGenerator(WithClock(clk), WithRandomReader(repeatReader(0)))
	prev, err := g.New()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10000; i++ {
		id, err := g.New()
		if err != nil {
			t.Fatal(err)
		}
		if !prev.Before(id) {
			t.Fatalf("ids not monotonic at %d: %s >= %s", i, prev, id)
		}
		prev = id
	}
}

func TestClockRollbackDoesNotBreakOrder(t *testing.T) {
	clk := &fixedClock{t: time.UnixMilli(1700000000100)}
	g := NewGenerator(WithClock(clk), WithRandomReader(repeatReader(1)))
	first, err := g.New()
	if err != nil {
		t.Fatal(err)
	}
	clk.t = time.UnixMilli(1700000000000)
	second, err := g.New()
	if err != nil {
		t.Fatal(err)
	}
	if !first.Before(second) {
		t.Fatalf("rollback broke monotonic order: %s >= %s", first, second)
	}
}

func TestConcurrentUnique(t *testing.T) {
	const goroutines = 32
	const perG = 2000
	ids := make(chan ID, goroutines*perG)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < perG; i++ {
				ids <- New()
			}
		}()
	}
	wg.Wait()
	close(ids)

	seen := make(map[ID]struct{}, goroutines*perG)
	for id := range ids {
		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate id: %s", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != goroutines*perG {
		t.Fatalf("seen=%d", len(seen))
	}
}

func TestRoundTrips(t *testing.T) {
	id := New()
	cases := []string{id.String(), id.Base62(), id.Base32(), id.Hex(), id.UUIDString()}
	for _, c := range cases {
		got, err := Parse(c)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c, err)
		}
		if got != id {
			t.Fatalf("roundtrip mismatch for %q", c)
		}
	}
}

func TestBase62FixedWidthLexicalSort(t *testing.T) {
	clk := &fixedClock{t: time.UnixMilli(1700000000000)}
	g := NewGenerator(WithClock(clk), WithRandomReader(repeatReader(0)))
	ids := make([]ID, 0, 1000)
	texts := make([]string, 0, 1000)
	for i := 0; i < 1000; i++ {
		if i%10 == 0 {
			clk.Add(time.Millisecond)
		}
		id, err := g.New()
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		texts = append(texts, id.String())
		if len(texts[len(texts)-1]) != EncodedLen {
			t.Fatalf("Base62 length=%d", len(texts[len(texts)-1]))
		}
	}
	textCopy := append([]string(nil), texts...)
	sort.Strings(textCopy)
	if !equalStrings(texts, textCopy) {
		t.Fatalf("Base62 strings are not lexically sortable")
	}
	idCopy := append([]ID(nil), ids...)
	sort.Slice(idCopy, func(i, j int) bool { return idCopy[i].Less(idCopy[j]) })
	if !equalIDs(ids, idCopy) {
		t.Fatalf("binary IDs are not sorted")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalIDs(a, b []ID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestJSONTextBinarySQL(t *testing.T) {
	id := New()
	data, err := json.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ID
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != id {
		t.Fatal("json mismatch")
	}

	text, err := id.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	if len(text) != EncodedLen {
		t.Fatalf("text length=%d", len(text))
	}
	var textID ID
	if err := textID.UnmarshalText(text); err != nil {
		t.Fatal(err)
	}
	if textID != id {
		t.Fatal("text mismatch")
	}

	bin, err := id.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bin, id[:]) {
		t.Fatal("binary mismatch")
	}
	var binID ID
	if err := binID.UnmarshalBinary(bin); err != nil {
		t.Fatal(err)
	}
	if binID != id {
		t.Fatal("binary unmarshal mismatch")
	}

	var _ driver.Valuer = id
	v, err := id.Value()
	if err != nil {
		t.Fatal(err)
	}
	var scanID ID
	if err := scanID.Scan(v); err != nil {
		t.Fatal(err)
	}
	if scanID != id {
		t.Fatal("sql scan mismatch")
	}
}

func TestAppendAPIs(t *testing.T) {
	id := New()
	if got := string(id.AppendText(nil)); got != id.String() {
		t.Fatalf("AppendText=%q String=%q", got, id.String())
	}
	if got := string(id.AppendHex(nil)); got != id.Hex() {
		t.Fatalf("AppendHex=%q Hex=%q", got, id.Hex())
	}
	if got := id.AppendBytes(nil); !bytes.Equal(got, id[:]) {
		t.Fatal("AppendBytes mismatch")
	}
}

func TestInvalidParse(t *testing.T) {
	bad := []string{"", "!", "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", "00000000-0000-0000-0000-00000000000x"}
	for _, s := range bad {
		if _, err := Parse(s); err == nil {
			t.Fatalf("expected parse error for %q", s)
		}
	}
}

func TestShortID(t *testing.T) {
	clk := &fixedClock{t: time.UnixMilli(flakeEpochUnixMilli + 1000)}
	f, err := NewFlake(7, WithFlakeClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	a, err := f.New()
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.New()
	if err != nil {
		t.Fatal(err)
	}
	if !(a < b) {
		t.Fatalf("short ids not monotonic: %s >= %s", a, b)
	}
	if len(a.String()) != ShortEncodedLen {
		t.Fatalf("short length=%d", len(a.String()))
	}
	if a.WorkerID() != 7 {
		t.Fatalf("worker=%d", a.WorkerID())
	}
	parsed, err := ParseShort(a.String())
	if err != nil {
		t.Fatal(err)
	}
	if parsed != a {
		t.Fatal("short parse mismatch")
	}
}

func TestBase62MaxRoundTrip(t *testing.T) {
	var id ID
	for i := range id {
		id[i] = 0xff
	}
	s := id.Base62()
	if len(s) != EncodedLen {
		t.Fatalf("length=%d", len(s))
	}
	got, err := ParseBase62(s)
	if err != nil {
		t.Fatal(err)
	}
	if got != id {
		t.Fatalf("max roundtrip mismatch: %s", s)
	}
}
