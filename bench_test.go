package wuid

import (
	"sync/atomic"
	"testing"
)

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = New()
	}
}

func BenchmarkGeneratorNew(b *testing.B) {
	g := NewGenerator()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = g.New()
	}
}

func BenchmarkParallelNew(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = New()
		}
	})
}

func BenchmarkShardedGeneratorNewParallel(b *testing.B) {
	g, err := NewShardedGenerator(0)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = g.New()
		}
	})
}

func BenchmarkNewString(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = NewString()
	}
}

func BenchmarkAppendNewText(b *testing.B) {
	buf := make([]byte, 0, EncodedLen)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		buf = AppendNewText(buf)
	}
	_ = buf
}

func BenchmarkBase62(b *testing.B) {
	id := New()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = id.Base62()
	}
}

func BenchmarkAppendText(b *testing.B) {
	id := New()
	buf := make([]byte, 0, EncodedLen)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		buf = id.AppendText(buf)
	}
	_ = buf
}

func BenchmarkAppendUUID(b *testing.B) {
	id := New()
	buf := make([]byte, 0, UUIDLen)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		buf = id.AppendUUID(buf)
	}
	_ = buf
}

func BenchmarkHex(b *testing.B) {
	id := New()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = id.Hex()
	}
}

func BenchmarkParseBase62(b *testing.B) {
	text := New().String()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = ParseBase62(text)
	}
}

func BenchmarkParseBytesBase62(b *testing.B) {
	text := []byte(New().String())
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = ParseBytes(text)
	}
}

func BenchmarkFlakeNew(b *testing.B) {
	f, err := NewFlake(1)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = f.New()
	}
}

func BenchmarkFlakeAppendText(b *testing.B) {
	f, err := NewFlake(1)
	if err != nil {
		b.Fatal(err)
	}
	buf := make([]byte, 0, ShortEncodedLen)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		id, _ := f.New()
		buf = buf[:0]
		buf = id.AppendText(buf)
	}
	_ = buf
}

func BenchmarkFastGeneratorNew(b *testing.B) {
	g, err := NewFastGenerator()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = g.New()
	}
}

func BenchmarkFastShardedNewFromShardParallel(b *testing.B) {
	g, err := NewFastShardedGenerator(0)
	if err != nil {
		b.Fatal(err)
	}
	var shardSeed uint64
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		shard := atomic.AddUint64(&shardSeed, 1)
		for pb.Next() {
			_ = g.NewFromShard(shard)
		}
	})
}
