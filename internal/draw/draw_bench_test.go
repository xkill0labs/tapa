package draw

import (
	"testing"
	"time"

	"github.com/xkill0labs/tapa/internal/rhythm"
)

func BenchmarkRenderBars(b *testing.B) {
	r := rhythm.New(40)
	now := time.Now()
	r.Tap(now)
	r.Tick(now)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = RenderWithOptions(r, now, 80, 12, 2, 6, false, Options{Mode: "bars", ShowActiveKPM: true})
	}
}

func BenchmarkRenderWaveform(b *testing.B) {
	r := rhythm.New(40)
	now := time.Now()
	r.Tap(now)
	r.Tick(now)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = RenderWithOptions(r, now, 80, 12, 2, 6, false, Options{Mode: "waveform", ShowActiveKPM: true})
	}
}

func BenchmarkRenderMirrored(b *testing.B) {
	r := rhythm.New(40)
	now := time.Now()
	r.Tap(now)
	r.Tick(now)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = RenderWithOptions(r, now, 80, 12, 2, 6, false, Options{Mode: "mirrored", ShowActiveKPM: true})
	}
}
