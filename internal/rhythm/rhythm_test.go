package rhythm

import (
	"math"
	"testing"
	"time"
)

func TestDecay(t *testing.T) {
	now := time.Now()
	r := New(16)
	r.Tap(now)
	if r.energy <= 0 {
		t.Fatalf("expected positive energy after tap, got %v", r.energy)
	}
	before := r.energy
	r.Tick(now.Add(100 * time.Millisecond))
	if r.energy >= before {
		t.Fatalf("expected energy to decay, got %v >= %v", r.energy, before)
	}
}

func TestKPMWindow(t *testing.T) {
	now := time.Now()
	r := New(16)
	for i := 0; i < 6; i++ {
		r.Tap(now.Add(-time.Duration(i) * 500 * time.Millisecond))
	}
	if got := r.KPM(now); got != 60 {
		t.Fatalf("got %d kpm, want 60", got)
	}
	if after := r.KPM(now.Add(Window + time.Second)); after != 0 {
		t.Fatalf("got %d kpm after window expiry, want 0", after)
	}
}

func TestKPMOutOfOrderTimestamps(t *testing.T) {
	now := time.Now()
	r := New(8)
	r.hits = []time.Time{
		now.Add(-2 * time.Second),
		now.Add(-Window - time.Millisecond),
		now.Add(-Window),
		now.Add(-8 * time.Second),
		now.Add(-1 * time.Second),
	}
	if got := r.KPM(now); got != 30 {
		t.Fatalf("got %d kpm, want 30", got)
	}
}

func TestKPMFutureAndBoundaryTimestamps(t *testing.T) {
	now := time.Now()
	r := New(8)
	r.hits = []time.Time{
		now.Add(-Window),                   // exactly at the cutoff: kept
		now.Add(-Window - time.Nanosecond), // 1ns too old: dropped
		now.Add(2 * time.Minute),           // future timestamp: kept, still counts
	}
	if got := r.KPM(now); got != 20 {
		t.Fatalf("got %d kpm, want 20 (boundary + future hits kept, 1ns-old dropped)", got)
	}
}

func TestReset(t *testing.T) {
	now := time.Now()
	r := New(8)
	for i := 0; i < 5; i++ {
		r.Tap(now)
	}
	r.Tick(now)
	if r.Peak() == 0 {
		t.Fatal("expected non-zero peak")
	}
	r.Reset()
	if r.Peak() != 0 || len(r.hits) != 0 {
		t.Fatalf("got peak=%d hits=%d after reset, want 0/0", r.Peak(), len(r.hits))
	}
}

func TestResize(t *testing.T) {
	now := time.Now()
	r := New(10)
	r.Tap(now)
	r.Tick(now)
	last := r.Bins[len(r.Bins)-1]
	r.Resize(20)
	if len(r.Bins) != 20 || len(r.targets) != 20 || len(r.prev) != 20 {
		t.Fatalf("got len %d/%d/%d, want 20/20/20", len(r.Bins), len(r.targets), len(r.prev))
	}
	if r.Bins[19] != last {
		t.Fatalf("expected right edge to be preserved, got %v want %v", r.Bins[19], last)
	}
	r.Resize(5)
	if len(r.Bins) != 5 || len(r.targets) != 5 || len(r.prev) != 5 {
		t.Fatalf("got len %d/%d/%d, want 5/5/5", len(r.Bins), len(r.targets), len(r.prev))
	}
}

func TestIdleSettlesToZero(t *testing.T) {
	now := time.Now()
	r := New(12)
	r.Tap(now)
	for i := 0; i < 200; i++ {
		r.Tick(now.Add(time.Duration(i) * 16 * time.Millisecond))
	}
	for i, v := range r.Bins {
		if v != 0 {
			t.Fatalf("expected bin %d to settle to 0 when idle, got %v", i, v)
		}
	}
}

func TestClamp01(t *testing.T) {
	if got := Clamp01(math.NaN()); got != 0 {
		t.Fatalf("Clamp01(NaN) = %v, want 0", got)
	}
	if got := Clamp01(math.Inf(1)); got != 1 {
		t.Fatalf("Clamp01(+Inf) = %v, want 1", got)
	}
	if got := Clamp01(-0.5); got != 0 {
		t.Fatalf("Clamp01(-0.5) = %v, want 0", got)
	}
}
