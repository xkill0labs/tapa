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
	if r.TotalHits() != 0 || r.ActiveTime() != 0 || r.ActiveKPM() != 0 {
		t.Fatalf("expected all session stats to reset, got total=%d active=%v kpm=%d", r.TotalHits(), r.ActiveTime(), r.ActiveKPM())
	}
}

func TestRollingWaveformDecayAndResponse(t *testing.T) {
	base := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	fast := NewWithOptions(12, Options{WaveTau: 200 * time.Millisecond})
	slow := NewWithOptions(12, Options{WaveTau: 3000 * time.Millisecond})

	fast.Tap(base)
	slow.Tap(base)
	for i := 1; i <= 10; i++ {
		now := base.Add(time.Duration(i) * 16 * time.Millisecond)
		fast.Tick(now)
		slow.Tick(now)
	}
	var fastSum, slowSum float64
	for i := range fast.Wave {
		fastSum += fast.Wave[i]
		slowSum += slow.Wave[i]
	}
	if fastSum <= slowSum {
		t.Fatalf("expected faster WaveTau to respond quicker: fast=%f slow=%f", fastSum, slowSum)
	}
	if fastSum == 0 {
		t.Fatal("expected non-zero rolling waveform after taps")
	}

	// let both decay with no further input.
	for i := 11; i <= 300; i++ {
		now := base.Add(time.Duration(i) * 16 * time.Millisecond)
		fast.Tick(now)
		slow.Tick(now)
	}
	var afterFast float64
	for i := range fast.Wave {
		afterFast += fast.Wave[i]
	}
	if afterFast >= fastSum {
		t.Fatalf("expected rolling waveform to decay: before=%f after=%f", fastSum, afterFast)
	}
}

func TestActiveTimeKPM(t *testing.T) {
	base := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	r := NewWithOptions(8, Options{ActiveThreshold: 2 * time.Second})

	// zero active time initially.
	if r.ActiveKPM() != 0 {
		t.Fatalf("expected 0 ActiveKPM initially, got %d", r.ActiveKPM())
	}

	// burst 1: 6 taps spaced 500ms apart (2.5s active).
	for i := 0; i < 6; i++ {
		r.Tap(base.Add(time.Duration(i) * 500 * time.Millisecond))
	}
	// long idle gap: 30s (excluded).
	// burst 2: 5 taps spaced 500ms apart (2.0s active).
	burst2 := base.Add(33 * time.Second)
	for i := 0; i < 5; i++ {
		r.Tap(burst2.Add(time.Duration(i) * 500 * time.Millisecond))
	}

	if got := r.TotalHits(); got != 11 {
		t.Fatalf("TotalHits = %d, want 11", got)
	}
	wantActive := 4500 * time.Millisecond
	if got := r.ActiveTime(); got != wantActive {
		t.Fatalf("ActiveTime = %v, want %v", got, wantActive)
	}
	if got := r.ActiveKPM(); got <= 0 {
		t.Fatalf("expected positive ActiveKPM, got %d", got)
	}

	// out-of-order tap should not reduce activetime.
	r.Tap(base.Add(1 * time.Second))
	if got := r.ActiveTime(); got < wantActive {
		t.Fatalf("ActiveTime moved backwards: %v < %v", got, wantActive)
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
