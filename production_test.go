package wuid

import (
	"bytes"
	"encoding/json"
	"os"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestParseBytesNoStringRoundTrips(t *testing.T) {
	id := New()
	cases := [][]byte{
		[]byte(id.String()),
		[]byte(id.Base32()),
		[]byte(id.Hex()),
		[]byte(id.UUIDString()),
	}
	for _, c := range cases {
		got, err := ParseBytes(c)
		if err != nil {
			t.Fatalf("ParseBytes(%q): %v", c, err)
		}
		if got != id {
			t.Fatalf("ParseBytes(%q) mismatch", c)
		}
	}
}

func TestStrictValidation(t *testing.T) {
	id := New()
	if !id.IsUUIDv7() {
		t.Fatal("generated ID should be UUIDv7")
	}
	if err := id.Validate(); err != nil {
		t.Fatal(err)
	}
	id[6] = 0x40
	if err := id.Validate(); err == nil {
		t.Fatal("expected invalid version")
	}
}

func TestUnmarshalJSONNullAndFastPath(t *testing.T) {
	id := New()
	data := []byte(`"` + id.String() + `"`)
	var got ID
	if err := got.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	if got != id {
		t.Fatal("json mismatch")
	}
	if err := got.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatal(err)
	}
	if !got.IsZero() {
		t.Fatal("null should reset to zero")
	}
	var viaStd ID
	if err := json.Unmarshal(data, &viaStd); err != nil {
		t.Fatal(err)
	}
	if viaStd != id {
		t.Fatal("json std mismatch")
	}
}

func TestAppendMoreAPIs(t *testing.T) {
	id := New()
	if got := string(id.AppendString(nil)); got != id.String() {
		t.Fatal("AppendString mismatch")
	}
	if got := string(id.AppendBase32(nil)); got != id.Base32() {
		t.Fatal("AppendBase32 mismatch")
	}
	if got := string(id.AppendUUID(nil)); got != id.UUIDString() {
		t.Fatal("AppendUUID mismatch")
	}
}

func TestShardedGeneratorShardCountAndExplicitShard(t *testing.T) {
	g, err := NewShardedGenerator(3)
	if err != nil {
		t.Fatal(err)
	}
	if g.ShardCount() != 4 {
		t.Fatalf("ShardCount=%d, want rounded power of two 4", g.ShardCount())
	}
	if _, err := g.NewFromShard(10); err != nil {
		t.Fatal(err)
	}
}

func TestShardedGeneratorConcurrentUnique(t *testing.T) {
	g, err := NewShardedGenerator(8)
	if err != nil {
		t.Fatal(err)
	}
	const goroutines = 32
	const perG = 2000
	ids := make(chan ID, goroutines*perG)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < perG; j++ {
				id, err := g.New()
				if err != nil {
					t.Errorf("New: %v", err)
					return
				}
				ids <- id
			}
		}()
	}
	wg.Wait()
	close(ids)
	seen := make(map[ID]struct{}, goroutines*perG)
	for id := range ids {
		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate: %s", id)
		}
		seen[id] = struct{}{}
	}
}

func TestWorkerIDFromEnv(t *testing.T) {
	const env = "WUID_TEST_WORKER_ID"
	t.Setenv(env, "17")
	id, err := WorkerIDFromEnv(env)
	if err != nil {
		t.Fatal(err)
	}
	if id != 17 {
		t.Fatalf("worker id=%d", id)
	}
	f, err := NewFlakeFromEnv(env)
	if err != nil {
		t.Fatal(err)
	}
	sid, err := f.New()
	if err != nil {
		t.Fatal(err)
	}
	if sid.WorkerID() != 17 {
		t.Fatalf("short worker id=%d", sid.WorkerID())
	}
	os.Unsetenv(env)
}

func TestShortIDRoundTripAndSorting(t *testing.T) {
	clk := &fixedClock{t: time.UnixMilli(flakeEpochUnixMilli + 1000)}
	f, err := NewFlake(7, WithFlakeClock(clk))
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]ShortID, 100)
	texts := make([]string, 100)
	for i := range ids {
		ids[i], err = f.New()
		if err != nil {
			t.Fatal(err)
		}
		texts[i] = ids[i].String()
		if got, err := ParseShort(texts[i]); err != nil || got != ids[i] {
			t.Fatalf("ParseShort(%q)=%v,%v", texts[i], got, err)
		}
	}
	copyTexts := append([]string(nil), texts...)
	sort.Strings(copyTexts)
	if !equalStrings(texts, copyTexts) {
		t.Fatal("short ids are not lexically sorted")
	}
	if !bytes.Equal(ids[0].AppendText(nil), ids[0].AppendBase62(nil)) {
		t.Fatal("short append mismatch")
	}
}
