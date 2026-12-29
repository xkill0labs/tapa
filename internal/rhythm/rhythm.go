package rhythm

import (
	"math"
	"time"
)

const (
	// window is the rolling interval used to calculate keys per minute.
	Window = 6 * time.Second

	// defaultdecay is the per-frame bar decay multiplier at 60 fps.
	DefaultDecay = 0.92

	// defaultsensitivity scales tap energy and bar bump amplitude.
	DefaultSensitivity = 1.0

	// defaultwavetau is the smoothing time constant for the rolling waveform overlay.
	DefaultWaveTau = 1200 * time.Millisecond

	// defaultactivethreshold is the inactivity gap that ends an active typing period.
	DefaultActiveThreshold = 2000 * time.Millisecond
)

// options configures animation and statistical parameters for state.
type Options struct {
	Decay           float64
	Sensitivity     float64
	WaveTau         time.Duration
	ActiveThreshold time.Duration
}

// state tracks bar heights, smoothed rolling waveform, animation energy,
// active-time statistics, and recent key-press timestamps.
type State struct {
	Bins    []float64
	Wave    []float64
	targets []float64
	prev    []float64
	smooth  []float64
	energy  float64
	hits    []time.Time
	peak    int
	phase   float64

	totalHits    int
	activeHits   int
	sessionStart time.Time
	lastTap      time.Time
	lastTick     time.Time
	activeTime   time.Duration

	decay           float64
	sensitivity     float64
	waveTau         time.Duration
	activeThreshold time.Duration
}

func New(n int) *State {
	return NewWithOptions(n, Options{})
}

func NewWithOptions(n int, opts Options) *State {
	if n < 1 {
		n = 1
	}
	s := &State{
		Bins:            make([]float64, n),
		Wave:            make([]float64, n),
		targets:         make([]float64, n),
		prev:            make([]float64, n),
		smooth:          make([]float64, n),
		decay:           DefaultDecay,
		sensitivity:     DefaultSensitivity,
		waveTau:         DefaultWaveTau,
		activeThreshold: DefaultActiveThreshold,
	}
	s.Configure(opts)
	return s
}

// configure updates animation and statistical parameters, clamping invalid
// values into safe ranges.
func (r *State) Configure(opts Options) {
	if opts.Decay > 0 {
		if opts.Decay < 0.50 {
			r.decay = 0.50
		} else if opts.Decay > 0.99 {
			r.decay = 0.99
		} else {
			r.decay = opts.Decay
		}
	}
	if opts.Sensitivity > 0 {
		if opts.Sensitivity < 0.2 {
			r.sensitivity = 0.2
		} else if opts.Sensitivity > 5.0 {
			r.sensitivity = 5.0
		} else {
			r.sensitivity = opts.Sensitivity
		}
	}
	if opts.WaveTau > 0 {
		if opts.WaveTau < 100*time.Millisecond {
			r.waveTau = 100 * time.Millisecond
		} else if opts.WaveTau > 15*time.Second {
			r.waveTau = 15 * time.Second
		} else {
			r.waveTau = opts.WaveTau
		}
	}
	if opts.ActiveThreshold > 0 {
		if opts.ActiveThreshold < 200*time.Millisecond {
			r.activeThreshold = 200 * time.Millisecond
		} else if opts.ActiveThreshold > 30*time.Second {
			r.activeThreshold = 30 * time.Second
		} else {
			r.activeThreshold = opts.ActiveThreshold
		}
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
	nextWave := make([]float64, n)
	nextTargets := make([]float64, n)
	nextPrev := make([]float64, n)
	copyCount := min(len(r.Bins), n)
	copy(nextBins[n-copyCount:], r.Bins[len(r.Bins)-copyCount:])
	copy(nextWave[n-copyCount:], r.Wave[len(r.Wave)-copyCount:])
	copy(nextTargets[n-copyCount:], r.targets[len(r.targets)-copyCount:])
	copy(nextPrev[n-copyCount:], r.prev[len(r.prev)-copyCount:])
	r.Bins = nextBins
	r.Wave = nextWave
	r.targets = nextTargets
	r.prev = nextPrev
	r.smooth = make([]float64, n)
}

func (r *State) Tap(now time.Time) {
	// ensure monotonic progression when events arrive slightly out of order.
	if r.sessionStart.IsZero() {
		r.sessionStart = now
	}
	if !r.lastTap.IsZero() && now.Before(r.lastTap) {
		// out-of-order event: keep clock from moving backwards.
		now = r.lastTap
	}

	r.totalHits++
	if !r.lastTap.IsZero() {
		gap := now.Sub(r.lastTap)
		if gap > 0 && gap <= r.activeThreshold {
			r.activeTime += gap
			r.activeHits++
		}
	}
	r.lastTap = now

	r.hits = append(r.hits, now)
	r.prune(now)
	if len(r.Bins) == 0 {
		return
	}

	// feed energy into the target curve so keypresses swell smoothly instead of popping
	r.energy = math.Min(1.0, r.energy+0.34*r.sensitivity)
	n := len(r.Bins)
	center := float64(n) * (0.2 + 0.6*math.Abs(math.Sin(r.phase*1.5+float64(len(r.hits))*0.85)))
	spread := math.Max(3.5, float64(n)*0.24)
	for i := range r.targets {
		dist := (float64(i) - center) / spread
		bump := math.Exp(-dist*dist) * (0.50 + 0.30*math.Abs(math.Cos(float64(i)*0.4+r.phase))) * r.sensitivity
		r.targets[i] = Clamp01(r.targets[i] + bump)
	}
}

func (r *State) Tick(now time.Time) {
	var dt time.Duration
	if r.lastTick.IsZero() {
		r.lastTick = now
		dt = time.Second / 60
	} else if now.Before(r.lastTick) {
		// never let time move backwards on clock skew.
		now = r.lastTick
		dt = 0
	} else {
		dt = now.Sub(r.lastTick)
		r.lastTick = now
	}

	// scale frame-based constants to elapsed time relative to a 60 fps baseline
	// so changing fps changes smoothness, not animation or decay speed.
	frames := dt.Seconds() * 60.0
	if frames < 0 {
		frames = 0
	}
	energyDecay := math.Pow(0.945, frames)
	targetDecay := math.Pow(r.decay, frames)
	// every per-frame coefficient below is expressed as retention at 60fps
	// and raised to the elapsed frame count, so 30fps and 120fps land on
	// the same curve instead of smoothing twice as hard at 120fps.
	chase := 1 - math.Pow(0.75, frames)   // was: targets += (flow-targets)*0.25 per frame
	gravityKeep := math.Pow(0.86, frames) // was: prev*0.86 + val*0.14 per frame
	blendKeep := math.Pow(0.52, frames)   // was: prev*0.52 + val*0.48 per frame

	if frames == 0 {
		// zero-length tick (repeat same-instant calls, clock skew clamp):
		// stats may refresh, but animation state must not move at all.
		// without this the blend below would rewrite Bins from prev
		// (which spatial smoothing deliberately left unblurred).
		r.prune(now)
		if cur := r.KPM(now); cur > r.peak {
			r.peak = cur
		}
		return
	}

	r.phase += 0.055 * frames
	r.energy *= energyDecay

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
				r.targets[i] += (flow - r.targets[i]) * chase
			}
		}

		// cava-style integral + gravity smoothing: fast rise, cushioned falloff.
		// gravityKeep/blendKeep are the 60fps retentions scaled to dt (see above).
		val := r.targets[i]
		if val < r.prev[i] {
			val = r.prev[i]*gravityKeep + val*(1-gravityKeep)
		}
		r.Bins[i] = Clamp01(r.prev[i]*blendKeep + val*(1-blendKeep))
		r.prev[i] = r.Bins[i]

		r.targets[i] *= targetDecay
		if r.targets[i] < 0.004 {
			r.targets[i] = 0
		}
		if r.Bins[i] < 0.004 {
			r.Bins[i] = 0
			r.prev[i] = 0
		}
	}

	// spatial smoothing, scaled by elapsed frames like everything else:
	// alpha is the old per-frame neighbour mix (0.28 at 60fps) converted to
	// dt, so tick rate no longer changes blur strength, and a zero-length
	// tick (frames == 0, alpha == 0) leaves the bars completely untouched
	// instead of blurring them once per call for free.
	if n > 2 && frames > 0 {
		alpha := 1 - math.Pow(0.72, frames)
		if len(r.smooth) != n {
			r.smooth = make([]float64, n)
		}
		copy(r.smooth, r.Bins)
		for i := 1; i < n-1; i++ {
			avg := (r.Bins[i-1] + r.Bins[i+1]) * 0.5
			r.smooth[i] = Clamp01(r.Bins[i]*(1-alpha) + avg*alpha)
		}
		copy(r.Bins, r.smooth)
	}

	// update rolling average waveform using exponential time-based smoothing.
	// alpha = 1 - exp(-dt / tau)
	if r.waveTau > 0 && dt >= 0 {
		alpha := 1.0 - math.Exp(-dt.Seconds()/r.waveTau.Seconds())
		for i := range r.Wave {
			r.Wave[i] = Clamp01(r.Wave[i] + alpha*(r.Bins[i]-r.Wave[i]))
			if r.Wave[i] < 0.002 && r.Bins[i] == 0 {
				r.Wave[i] = 0
			}
		}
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
		// future timestamps (clock skew, synthetic inputs) never count
		if !t.Before(cutoff) && !t.After(now) {
			keep = append(keep, t)
		}
	}
	// clear obsolete entries in the backing array so references aren't retained.
	clear(r.hits[len(keep):])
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

// totalhits returns the total counted key-press events since start or reset().
func (r *State) TotalHits() int {
	return r.totalHits
}

// sessionduration returns elapsed time since the first key-press event, or 0
// if no events have occurred or now precedes sessionstart.
func (r *State) SessionDuration(now time.Time) time.Duration {
	if r.sessionStart.IsZero() || now.Before(r.sessionStart) {
		return 0
	}
	return now.Sub(r.sessionStart)
}

// activetime returns cumulative typing burst time, excluding inactivity gaps
// longer than the configured activethreshold.
func (r *State) ActiveTime() time.Duration {
	return r.activeTime
}

// activekpm returns measured active-burst keypresses per active typing minute.
// only intervals within activethreshold count toward activehits and activetime,
// so a single keypress yields 0 and two keypresses 1s apart yield 60 kpm.
func (r *State) ActiveKPM() int {
	if r.activeHits == 0 || r.activeTime <= 0 {
		return 0
	}
	minutes := r.activeTime.Minutes()
	if minutes <= 0 || math.IsNaN(minutes) || math.IsInf(minutes, 0) {
		return 0
	}
	val := math.Round(float64(r.activeHits) / minutes)
	if math.IsInf(val, 0) || math.IsNaN(val) || val > float64(math.MaxInt32) {
		return math.MaxInt32
	}
	return int(val)
}

func (r *State) Reset() {
	r.peak = 0
	r.energy = 0
	r.phase = 0
	r.totalHits = 0
	r.activeHits = 0
	r.sessionStart = time.Time{}
	r.lastTap = time.Time{}
	r.lastTick = time.Time{}
	r.activeTime = 0
	clear(r.Bins)
	clear(r.Wave)
	clear(r.targets)
	clear(r.prev)
	clear(r.smooth)
	clear(r.hits)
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
