package rhythm

import (
	"testing"
	"time"
)

func BenchmarkTap(b *testing.B) {
	r := New(40)
	now := time.Now()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		r.Tap(now.Add(time.Duration(i) * time.Millisecond))
	}
}

func BenchmarkTick(b *testing.B) {
	r := New(40)
	now := time.Now()
	r.Tap(now)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		r.Tick(now.Add(time.Duration(i) * 16 * time.Millisecond))
	}
}

func BenchmarkKPM(b *testing.B) {
	r := New(40)
	now := time.Now()
	for i := 0; i < 60; i++ {
		r.Tap(now.Add(-time.Duration(i) * 50 * time.Millisecond))
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = r.KPM(now)
	}
}
