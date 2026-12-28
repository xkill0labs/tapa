package rhythm

import (
	"math"
	"time"
)

// Window is the rolling interval used to calculate keys per minute.
const Window = 6 * time.Second

// State tracks bar heights, animation energy, and recent key-press timestamps.
type State struct {
	Bins    []float64
	targets []float64
	prev    []float64
	energy  float64
	hits    []time.Time
	peak    int
	phase   float64
}

func New(n int) *State {
	if n < 1 {
		n = 1
	}
	return &State{
		Bins:    make([]float64, n),
		targets: make([]float64, n),
		prev:    make([]float64, n),
	}
}

func (r *State) Resize(n int) {
	if n < 1 {
		n = 1
	}
	if n == len(r.Bins) {
		return
	}
	nextBins := make([]float64, n)
	nextTargets := make([]float64, n)
	nextPrev := make([]float64, n)
	copyCount := min(len(r.Bins), n)
	copy(nextBins[n-copyCount:], r.Bins[len(r.Bins)-copyCount:])
	copy(nextTargets[n-copyCount:], r.targets[len(r.targets)-copyCount:])
	copy(nextPrev[n-copyCount:], r.prev[len(r.prev)-copyCount:])
	r.Bins = nextBins
	r.targets = nextTargets
	r.prev = nextPrev
}

func (r *State) Tap(now time.Time) {
	r.hits = append(r.hits, now)
	if len(r.Bins) == 0 {
		return
	}

	// feed energy into the target curve so keypresses swell smoothly instead of popping
	r.energy = math.Min(1.0, r.energy+0.34)
	n := len(r.Bins)
	center := float64(n) * (0.2 + 0.6*math.Abs(math.Sin(r.phase*1.5+float64(len(r.hits))*0.85)))
	spread := math.Max(3.5, float64(n)*0.24)
	for i := range r.targets {
		dist := (float64(i) - center) / spread
		bump := math.Exp(-dist*dist) * (0.50 + 0.30*math.Abs(math.Cos(float64(i)*0.4+r.phase)))
		r.targets[i] = Clamp01(r.targets[i] + bump)
	}
}

func (r *State) Tick(now time.Time) {
	r.phase += 0.055
	r.energy *= 0.945

	n := len(r.Bins)
	for i := range r.Bins {
		if r.energy > 0.008 {
			x := float64(i)
			if n > 1 {
				x = float64(i) / float64(n-1)
			}
			env := 0.50 + 0.50*math.Sin(x*math.Pi)
			wave := 0.45 + 0.30*math.Sin(r.phase*1.4+float64(i)*0.32) +
				0.25*math.Sin(r.phase*2.2-float64(i)*0.18)
			flow := Clamp01(wave * env * r.energy)
			if flow > r.targets[i] {
				r.targets[i] += (flow - r.targets[i]) * 0.25
			}
		}

		// cava-style integral + gravity smoothing: fast rise, cushioned falloff
		val := r.targets[i]
		if val < r.prev[i] {
			val = r.prev[i]*0.86 + val*0.14
		}
		r.Bins[i] = Clamp01(r.prev[i]*0.52 + val*0.48)
		r.prev[i] = r.Bins[i]

		r.targets[i] *= 0.92
		if r.targets[i] < 0.004 {
			r.targets[i] = 0
		}
		if r.Bins[i] < 0.004 {
			r.Bins[i] = 0
			r.prev[i] = 0
		}
	}

	// smooth into a copy so left and right neighbours both come from the same frame
	if n > 2 {
		smooth := make([]float64, n)
		copy(smooth, r.Bins)
		for i := 1; i < n-1; i++ {
			smooth[i] = Clamp01(r.Bins[i]*0.72 + (r.Bins[i-1]+r.Bins[i+1])*0.14)
		}
		copy(r.Bins, smooth)
	}

	r.prune(now)
	if cur := r.KPM(now); cur > r.peak {
		r.peak = cur
	}
}

func (r *State) prune(now time.Time) {
	cutoff := now.Add(-Window)
	keep := r.hits[:0]
	for _, t := range r.hits {
		if !t.Before(cutoff) {
			keep = append(keep, t)
		}
	}
	r.hits = keep
}

func (r *State) KPM(now time.Time) int {
	r.prune(now)
	if len(r.hits) == 0 {
		return 0
	}
	return int(math.Round(float64(len(r.hits)) * (float64(time.Minute) / float64(Window))))
}

func (r *State) Peak() int {
	return r.peak
}

func (r *State) Reset() {
	r.peak = 0
	r.hits = r.hits[:0]
}

func Clamp01(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if math.IsInf(v, 1) || v > 1 {
		return 1
	}
	return v
}
