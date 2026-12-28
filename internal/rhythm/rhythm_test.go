package rhythm

import (
	"testing"
	"time"
)

func TestDecay(t *testing.T) {
	now := time.Now()
	r := newRhythm(16)
	r.tap(now)
	if r.energy <= 0 {
		t.Fatalf("expected positive energy after tap, got %v", r.energy)
	}
	before := r.energy
	r.tick(now.Add(100 * time.Millisecond))
	if r.energy >= before {
		t.Fatalf("expected energy to decay, got %v >= %v", r.energy, before)
	}
}

func TestKPMWindow(t *testing.T) {
	now := time.Now()
	r := newRhythm(16)
	for i := 0; i < 6; i++ {
		r.tap(now.Add(-time.Duration(i) * 500 * time.Millisecond))
	}
	got := r.kpm(now)
	if got != 60 {
		t.Fatalf("got %d kpm, want 60", got)
	}
	// and hits older than the window should fall out - that's the whole point of pruning
	if after := r.kpm(now.Add(kpmWindow + time.Second)); after != 0 {
		t.Fatalf("got %d kpm after window expiry, want 0", after)
	}
}

func TestResetPeak(t *testing.T) {
	now := time.Now()
	r := newRhythm(8)
	for i := 0; i < 5; i++ {
		r.tap(now)
	}
	r.tick(now)
	if r.peak == 0 {
		t.Fatal("expected non-zero peak")
	}
	r.resetPeak()
	if r.peak != 0 {
		t.Fatalf("got peak %d after reset, want 0", r.peak)
	}
}

func TestResize(t *testing.T) {
	now := time.Now()
	r := newRhythm(10)
	r.tap(now)
	r.tick(now)
	last := r.bins[len(r.bins)-1]
	r.resize(20)
	if len(r.bins) != 20 || len(r.targets) != 20 {
		t.Fatalf("got len %d/%d, want 20/20", len(r.bins), len(r.targets))
	}
	if r.bins[19] != last {
		t.Fatalf("expected right edge to be preserved, got %v want %v", r.bins[19], last)
	}
	r.resize(5)
	if len(r.bins) != 5 || len(r.targets) != 5 {
		t.Fatalf("got len %d/%d, want 5/5", len(r.bins), len(r.targets))
	}
}

func TestIdleSettlesToZero(t *testing.T) {
	now := time.Now()
	r := newRhythm(12)
	r.tap(now)
	for i := 0; i < 200; i++ {
		r.tick(now.Add(time.Duration(i) * 16 * time.Millisecond))
	}
	for i, v := range r.bins {
		if v != 0 {
			t.Fatalf("expected bin %d to settle to 0 when idle, got %v", i, v)
		}
	}
}

func TestTinyPaneRender(t *testing.T) {
	now := time.Now()
	r := newRhythm(8)
	r.tap(now)
	out := render(r, now, 12, 2, 0, 6, false)
	if out == "" {
		t.Fatal("expected clipped wave output on tiny pane")
	}
}

func TestOneColumnRender(t *testing.T) {
	now := time.Now()
	r := newRhythm(8)
	r.tap(now)
	r.tick(now)
	rows := drawBars(r.bins, 1, 4)
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want 4", len(rows))
	}
	for y, row := range rows {
		if len([]rune(row)) != 1 {
			t.Fatalf("row %d has width %d, want 1", y, len([]rune(row)))
		}
	}
}
