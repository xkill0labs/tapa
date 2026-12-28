package main

import (
	"math"
	"time"
)

// kpm is measured over just this window, then scaled up to a per-minute
// figure in kpm(). a short window means it tracks how you're typing now,
// rather than averaging whatever you did five minutes ago.
const kpmWindow = 6 * time.Second

type rhythm struct {
	bins    []float64
	targets []float64
	prev    []float64
	energy  float64
	hits    []time.Time
	peak    int
	phase   float64
}

func newRhythm(n int) *rhythm {
	if n < 1 {
		n = 1
	}
	return &rhythm{
		bins:    make([]float64, n),
		targets: make([]float64, n),
		prev:    make([]float64, n),
	}
}

func (r *rhythm) resize(n int) {
	if n < 1 {
		n = 1
	}
	if n == len(r.bins) {
		return
	}
	nextBins := make([]float64, n)
	nextTargets := make([]float64, n)
	nextPrev := make([]float64, n)
	copyCount := min(len(r.bins), n)
	copy(nextBins[n-copyCount:], r.bins[len(r.bins)-copyCount:])
	copy(nextTargets[n-copyCount:], r.targets[len(r.targets)-copyCount:])
	copy(nextPrev[n-copyCount:], r.prev[len(r.prev)-copyCount:])
	r.bins = nextBins
	r.targets = nextTargets
	r.prev = nextPrev
}

func (r *rhythm) tap(now time.Time) {
	r.hits = append(r.hits, now)
	if len(r.bins) == 0 {
		return
	}

	// add energy into the target curve as a smooth bump, so a keypress makes
	// the bars swell rather than pop in and out. the centre wanders around
	// (phase + hit count), so successive presses don't all land in one spot.
	r.energy = math.Min(1.0, r.energy+0.34)
	n := len(r.bins)
	center := float64(n) * (0.2 + 0.6*math.Abs(math.Sin(r.phase*1.5+float64(len(r.hits))*0.85)))
	spread := math.Max(3.5, float64(n)*0.24)
	for i := range r.targets {
		dist := (float64(i) - center) / spread
		bump := math.Exp(-dist*dist) * (0.50 + 0.30*math.Abs(math.Cos(float64(i)*0.4+r.phase)))
		r.targets[i] = math.Min(1.0, r.targets[i]+bump)
	}
}

func (r *rhythm) tick(now time.Time) {
	r.phase += 0.055
	r.energy *= 0.945

	n := len(r.bins)
	for i := range r.bins {
		if r.energy > 0.008 {
			x := float64(i)
			if n > 1 {
				x = float64(i) / float64(n-1)
			}
			env := 0.50 + 0.50*math.Sin(x*math.Pi)
			wave := 0.45 + 0.30*math.Sin(r.phase*1.4+float64(i)*0.32) +
				0.25*math.Sin(r.phase*2.2-float64(i)*0.18)
			flow := math.Max(0, math.Min(1.0, wave*env*r.energy))
			if flow > r.targets[i] {
				r.targets[i] += (flow - r.targets[i]) * 0.25
			}
		}

		// cava-style smoothing: rise quickly towards the target, but let
		// falls trail off gently (that's the 0.86 gravity), then blend
		// with the previous frame. without all this the bars just twitch.
		val := r.targets[i]
		if val < r.prev[i] {
			val = r.prev[i]*0.86 + val*0.14
		}
		r.bins[i] = r.prev[i]*0.52 + val*0.48
		r.prev[i] = r.bins[i]

		r.targets[i] *= 0.92
		if r.targets[i] < 0.004 {
			r.targets[i] = 0
		}
		if r.bins[i] < 0.004 {
			r.bins[i] = 0
			r.prev[i] = 0
		}
	}

	// smooth into a copy so left and right neighbours both come from the same frame
	if n > 2 {
		smooth := make([]float64, n)
		copy(smooth, r.bins)
		for i := 1; i < n-1; i++ {
			smooth[i] = r.bins[i]*0.72 + (r.bins[i-1]+r.bins[i+1])*0.14
		}
		copy(r.bins, smooth)
	}

	r.prune(now)
	if cur := r.kpm(now); cur > r.peak {
		r.peak = cur
	}
}

func (r *rhythm) prune(now time.Time) {
	cutoff := now.Add(-kpmWindow)
	i := 0
	for i < len(r.hits) && r.hits[i].Before(cutoff) {
		i++
	}
	if i > 0 {
		r.hits = append(r.hits[:0], r.hits[i:]...)
	}
}

func (r *rhythm) kpm(now time.Time) int {
	r.prune(now)
	if len(r.hits) == 0 {
		return 0
	}
	return int(math.Round(float64(len(r.hits)) * (float64(time.Minute) / float64(kpmWindow))))
}

func (r *rhythm) resetPeak() {
	r.peak = 0
	r.hits = r.hits[:0]
}
