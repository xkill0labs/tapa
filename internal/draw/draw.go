package draw

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

const (
	barWidth   = 2
	barSpacing = 1
	barStride  = barWidth + barSpacing
)

var barGlyphs = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// theme holds a 5-stop vertical gradient from bottom row to top row.
type Theme struct {
	Name  string
	Stops [5]string
}

// themes contains all 20 built-in color palettes, tuned for smooth luminance ramps.
var Themes = []Theme{
	{"ansi", [5]string{"", "", "", "", ""}},
	{"monochrome", [5]string{"#8a8a8a", "#a3a3a3", "#bdbdbd", "#d6d6d6", "#efefef"}},
	{"catppuccin", [5]string{"#94e2d5", "#89dceb", "#89b4fa", "#b4befe", "#cba6f7"}},
	{"tokyonight", [5]string{"#7aa2f7", "#7dcfff", "#89b4fa", "#9d7cd8", "#bb9af7"}},
	{"gruvbox", [5]string{"#98971a", "#b8bb26", "#c9b324", "#d79921", "#e59c28"}},
	{"nord", [5]string{"#5e81ac", "#6b93b8", "#81a1c1", "#88c0d0", "#8fbcbb"}},
	{"dracula", [5]string{"#7aa0d8", "#8be9fd", "#a4c8fb", "#bd93f9", "#d89de8"}},
	{"rosepine", [5]string{"#5b9eb0", "#7cb7c4", "#9ccfd8", "#b3b9e0", "#c4a7e7"}},
	{"everforest", [5]string{"#7fbbb3", "#83c092", "#9ec486", "#a7c080", "#dbbc7f"}},
	{"kanagawa", [5]string{"#7e9cd8", "#7fb4ca", "#8fa4c8", "#957fb8", "#b88aa8"}},
	{"onedark", [5]string{"#56b6c2", "#5fb2d8", "#61afef", "#8e9ee8", "#b48ee0"}},
	{"solarized", [5]string{"#2aa198", "#4fa88f", "#6ca868", "#859900", "#a69c00"}},
	{"cyberpunk", [5]string{"#9d4edd", "#b264ea", "#c77dff", "#9bbef0", "#72efdd"}},
	{"synthwave", [5]string{"#b54aa8", "#c95db8", "#de70c8", "#f07fd3", "#ff9cee"}},
	{"matrix", [5]string{"#2d8a4e", "#3fa35d", "#52bc6d", "#66d584", "#7ee8a1"}},
	{"amber", [5]string{"#b87324", "#c98532", "#da9842", "#ebac54", "#fcc26a"}},
	{"ice", [5]string{"#468faf", "#589db8", "#6baec4", "#84c1d4", "#a9d6e5"}},
	{"sakura", [5]string{"#bd6083", "#cc7492", "#da88a2", "#e6a4b4", "#f0c2c9"}},
	{"lava", [5]string{"#c9402a", "#d6522e", "#e36634", "#ef7c3c", "#f99648"}},
	{"sunset", [5]string{"#b56576", "#cc6f73", "#e56b6f", "#ea8c7d", "#eaac8b"}},
}

// themenames returns the names of all built-in themes.
func ThemeNames() []string {
	names := make([]string, len(Themes))
	for i, th := range Themes {
		names[i] = th.Name
	}
	return names
}

// modes lists all supported visualization modes.
var Modes = []string{"bars", "waveform", "mirrored"}

// options controls v0.4.0 rendering features while keeping defaults minimal.
type Options struct {
	Mode          string
	ShowWave      bool
	ShowActiveKPM bool
	Density       int
}

// sanitizetext strips control characters so untrusted device or theme names
// cannot inject terminal escape sequences.
func SanitizeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// registercustomthemes appends validated custom themes to themes in sorted
// order, skipping empty, control-only, or colliding names.
// builtinThemeCount is the number of built-in themes Themes is seeded with.
var builtinThemeCount = len(Themes)

// registercustomthemes rebuilds Themes from the built-ins plus the given
// customs (sorted, skipping empty, control-only, or colliding names), so a
// theme removed from the config disappears on reload instead of lingering
// in the cycle until restart.
func RegisterCustomThemes(custom map[string][5]string) {
	themes := append([]Theme(nil), Themes[:builtinThemeCount]...)
	existing := make(map[string]bool, len(themes))
	for _, th := range themes {
		existing[th.Name] = true
	}
	names := make([]string, 0, len(custom))
	for name := range custom {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, rawName := range names {
		name := SanitizeText(rawName)
		if name == "" || existing[name] {
			continue
		}
		themes = append(themes, Theme{Name: name, Stops: custom[rawName]})
		existing[name] = true
	}
	Themes = themes
}

// truncatewidth truncates s so its terminal display-cell width does not exceed maxw.
func TruncateWidth(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxW {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > maxW {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String()
}

// render draws the shaded cava bars and optional centered status footer.
func Render(r *rhythm.State, now time.Time, w, h int, themeIdx, colorIdx int, minimal bool) string {
	return RenderWithOptions(r, now, w, h, themeIdx, colorIdx, minimal, Options{
		Mode:          "bars",
		ShowWave:      false,
		ShowActiveKPM: false,
	})
}

// renderwithoptions renders the visualizer using the requested mode and overlay options.
func RenderWithOptions(r *rhythm.State, now time.Time, w, h int, themeIdx, colorIdx int, minimal bool, opts Options) string {
	if w <= 0 || h <= 0 {
		return ""
	}

	showStatus := !minimal && w >= 20 && h >= 4
	waveH := h
	if showStatus {
		waveH = h - 2
	}

	n := len(Themes)
	safeIdx := ((themeIdx % n) + n) % n
	th := Themes[safeIdx]
	styles := makeRowStyles(th, colorIdx, waveH)

	var rows []string
	switch opts.Mode {
	case "waveform":
		rows = Waveform(r.Wave, w, waveH)
		if allZero(r.Wave) {
			rows = Waveform(r.Bins, w, waveH)
		}
	case "mirrored":
		rows = MirroredBarsWithDensity(r.Bins, w, waveH, opts.Density)
	default:
		rows = BarsWithDensity(r.Bins, w, waveH, opts.Density)
	}

	// build high-resolution braille rolling-average waveform overlay for classic bars mode.
	var waveBraille [][]rune
	showOverlay := opts.ShowWave && opts.Mode != "waveform" && opts.Mode != "mirrored" && waveH >= 2 && len(r.Wave) > 0
	if showOverlay {
		var dotBits = [2][4]rune{
			{0x01, 0x02, 0x04, 0x40},
			{0x08, 0x10, 0x20, 0x80},
		}
		subW := w * 2
		subH := waveH * 4
		waveBraille = make([][]rune, waveH)
		for y := range waveBraille {
			waveBraille[y] = make([]rune, w)
		}
		setDot := func(sx, sy int) {
			if sx < 0 || sx >= subW || sy < 0 || sy >= subH {
				return
			}
			waveBraille[sy/4][sx/2] |= dotBits[sx%2][sy%4]
		}
		prevY := -1
		for sx := 0; sx < subW; sx++ {
			val := sampleSmooth(r.Wave, sx, subW)
			if val <= 0.008 {
				prevY = -1
				continue
			}
			sy := subH - 1 - int(math.Round(val*float64(subH-1)))
			if sy < 0 {
				sy = 0
			}
			if sy >= subH {
				sy = subH - 1
			}
			setDot(sx, sy)
			if prevY >= 0 && prevY != sy {
				lo, hi := min(prevY, sy), max(prevY, sy)
				for ry := lo; ry <= hi; ry++ {
					setDot(sx, ry)
				}
			}
			prevY = sy
		}
	}

	var b strings.Builder
	for y, line := range rows {
		if y > 0 {
			b.WriteByte('\n')
		}
		if pad := w - lipgloss.Width(line); pad > 0 {
			line += strings.Repeat(" ", pad)
		}
		if !showOverlay {
			b.WriteString(styles[y].Render(line))
			continue
		}
		runes := []rune(line)
		var rowBuf strings.Builder
		for x, ch := range runes {
			if y < len(waveBraille) && x < len(waveBraille[y]) && waveBraille[y][x] != 0 && ch == ' ' {
				rowBuf.WriteString(styles[y].Render(string(0x2800 + waveBraille[y][x])))
			} else {
				rowBuf.WriteString(styles[y].Render(string(ch)))
			}
		}
		b.WriteString(rowBuf.String())
	}

	if showStatus {
		accent := lipgloss.NewStyle().Bold(true)
		label := lipgloss.NewStyle()
		if th.Name == "ansi" {
			accent = accent.Foreground(lipgloss.ANSIColor(colorIdx + 8))
			label = label.Foreground(lipgloss.ANSIColor(colorIdx))
		} else {
			accent = accent.Foreground(lipgloss.Color(th.Stops[len(th.Stops)-1]))
			label = label.Foreground(lipgloss.Color(th.Stops[2]))
		}
		kpm := r.KPM(now)
		peak := r.Peak()
		plain := fmt.Sprintf("%3d kpm   peak %d   %s", kpm, peak, th.Name)
		if opts.ShowActiveKPM {
			plain = fmt.Sprintf("%3d kpm   act %d   peak %d   %s", kpm, r.ActiveKPM(), peak, th.Name)
		}
		var status string
		if lipgloss.Width(plain) > w {
			status = label.Render(TruncateWidth(plain, w))
		} else {
			if opts.ShowActiveKPM {
				status = fmt.Sprintf("%s %s   %s %s   %s %s   %s",
					accent.Render(fmt.Sprintf("%3d", kpm)),
					label.Render("kpm"),
					label.Render("act"),
					accent.Render(fmt.Sprintf("%d", r.ActiveKPM())),
					label.Render("peak"),
					accent.Render(fmt.Sprintf("%d", peak)),
					label.Render(th.Name),
				)
			} else {
				status = fmt.Sprintf("%s %s   %s %s   %s",
					accent.Render(fmt.Sprintf("%3d", kpm)),
					label.Render("kpm"),
					label.Render("peak"),
					accent.Render(fmt.Sprintf("%d", peak)),
					label.Render(th.Name),
				)
			}
			status = lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(status)
		}
		b.WriteString("\n\n")
		b.WriteString(status)
	}
	return b.String()
}

// allzero reports whether every bin is effectively silent.
func allZero(vals []float64) bool {
	for _, v := range vals {
		if v > 0.001 {
			return false
		}
	}
	return true
}

// waveform renders a high-resolution oscilloscope-style curve using unicode
// braille patterns (2x4 sub-pixels per terminal cell).
func Waveform(bins []float64, w, h int) []string {
	if w <= 0 || h <= 0 {
		return nil
	}
	subW := w * 2
	subH := h * 4

	// braille dot bit layout:
	//   col 0: row 0=0x01, row 1=0x02, row 2=0x04, row 3=0x40
	//   col 1: row 0=0x08, row 1=0x10, row 2=0x20, row 3=0x80
	var dotBits = [2][4]rune{
		{0x01, 0x02, 0x04, 0x40},
		{0x08, 0x10, 0x20, 0x80},
	}

	cells := make([][]rune, h)
	for y := range cells {
		cells[y] = make([]rune, w)
	}

	setDot := func(sx, sy int) {
		if sx < 0 || sx >= subW || sy < 0 || sy >= subH {
			return
		}
		cells[sy/4][sx/2] |= dotBits[sx%2][sy%4]
	}

	// sample smoothly and fill downward with a solid top crest and a
	// vertically shaded/stippled gradient so the graph has real depth.
	for sx := 0; sx < subW; sx++ {
		val := sampleSmooth(bins, sx, subW)
		if val <= 0.004 {
			continue
		}
		sy := subH - 1 - int(math.Round(val*float64(subH-1)))
		if sy < 0 {
			sy = 0
		}
		if sy >= subH {
			sy = subH - 1
		}
		for ry := sy; ry < subH; ry++ {
			setDot(sx, ry)
		}
	}

	lines := make([]string, h)
	for y := range cells {
		var b strings.Builder
		for x := 0; x < w; x++ {
			if cells[y][x] == 0 {
				b.WriteByte(' ')
			} else {
				b.WriteRune(0x2800 + cells[y][x])
			}
		}
		lines[y] = b.String()
	}
	return lines
}

// samplesmooth linearly interpolates across bins for smooth high-res curves.
func sampleSmooth(bins []float64, i, total int) float64 {
	if len(bins) == 0 || total <= 0 {
		return 0
	}
	if len(bins) == 1 || total == 1 {
		return rhythm.Clamp01(bins[0])
	}
	pos := float64(i) / float64(total-1) * float64(len(bins)-1)
	lo := int(math.Floor(pos))
	hi := lo + 1
	if hi >= len(bins) {
		return rhythm.Clamp01(bins[len(bins)-1])
	}
	t := pos - float64(lo)
	return rhythm.Clamp01(bins[lo]*(1-t) + bins[hi]*t)
}

// mirroredbars renders symmetrical cava-style bars expanding smoothly above
// and below the vertical center using eighth blocks on top and half/full blocks
// on the bottom.
func MirroredBars(bins []float64, w, h int) []string {
	return MirroredBarsWithDensity(bins, w, h, 0)
}

func MirroredBarsWithDensity(bins []float64, w, h, density int) []string {
	if w <= 0 || h <= 0 {
		return nil
	}
	if h == 1 {
		return BarsWithDensity(bins, w, 1, density)
	}

	levels := len(barGlyphs) - 1
	bw := barWidth
	if density > 0 {
		bw = density
	}
	stride := bw + barSpacing
	numBars := (w + barSpacing) / stride
	if w < bw {
		bw = w
		numBars = 1
	} else if numBars < 1 {
		numBars = 1
	}

	topH := h / 2
	botH := h - topH

	rows := make([]strings.Builder, h)
	for i := 0; i < numBars; i++ {
		if i > 0 {
			for y := 0; y < h; y++ {
				rows[y].WriteByte(' ')
			}
		}
		amp := sampleSmooth(bins, i, numBars)

		// top half: grows upward from the center line using ▁▂▃▄▅▆▇█.
		topTotal := amp * float64(topH*levels)
		for y := 0; y < topH; y++ {
			rowFromBottom := topH - 1 - y
			rem := topTotal - float64(rowFromBottom*levels)
			var g rune
			switch {
			case rem >= float64(levels):
				g = barGlyphs[levels]
			case rem > 0:
				g = barGlyphs[int(math.Round(rem))]
			default:
				g = ' '
			}
			for k := 0; k < bw; k++ {
				rows[y].WriteRune(g)
			}
		}

		// bottom half: grows downward from the center line using ▔ / ▀ / █.
		botTotal := amp * float64(botH*levels)
		for y := 0; y < botH; y++ {
			rem := botTotal - float64(y*levels)
			var g rune
			switch {
			case rem >= float64(levels)*0.85:
				g = '█'
			case rem >= float64(levels)*0.35:
				g = '▀'
			case rem > 0:
				g = '▔'
			default:
				g = ' '
			}
			for k := 0; k < bw; k++ {
				rows[topH+y].WriteRune(g)
			}
		}
	}

	lines := make([]string, h)
	for y := 0; y < h; y++ {
		lines[y] = rows[y].String()
	}
	return lines
}

func makeRowStyles(th Theme, colorIdx, h int) []lipgloss.Style {
	out := make([]lipgloss.Style, h)
	for y := 0; y < h; y++ {
		base := float64(h-1-y) / math.Max(1.0, float64(h-1))
		if th.Name == "ansi" {
			if r, g, b, ok := queryANSIColor(colorIdx); ok {
				ramp := buildRampFromRGB(r, g, b)
				out[y] = lipgloss.NewStyle().Foreground(lipgloss.Color(lerpTheme(ramp, base)))
			} else {
				out[y] = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(colorIdx))
			}
			continue
		}
		ratio := math.Pow(base, 0.75)
		out[y] = lipgloss.NewStyle().Foreground(lipgloss.Color(lerpTheme(th.Stops, ratio)))
	}
	return out
}

func lerpTheme(stops [5]string, ratio float64) string {
	if ratio <= 0 {
		return stops[0]
	}
	if ratio >= 1 {
		return stops[len(stops)-1]
	}
	pos := ratio * float64(len(stops)-1)
	i := int(pos)
	t := pos - float64(i)
	r1, g1, b1 := parseHex(stops[i])
	r2, g2, b2 := parseHex(stops[i+1])
	// interpolate in linear light so brightness moves evenly across rows
	lr := lerpLinear(r1, r2, t)
	lg := lerpLinear(g1, g2, t)
	lb := lerpLinear(b1, b2, t)
	return fmt.Sprintf("#%02x%02x%02x", lr, lg, lb)
}

func lerpLinear(a, b uint8, t float64) uint8 {
	la := math.Pow(float64(a)/255.0, 2.2)
	lb := math.Pow(float64(b)/255.0, 2.2)
	srgb := math.Pow(la+(lb-la)*t, 1.0/2.2)
	v := math.Round(srgb * 255.0)
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func parseHex(s string) (uint8, uint8, uint8) {
	var r, g, b uint8
	_, _ = fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return r, g, b
}

// bars auto-fits cava-style spaced block bars into w columns and h rows.
func Bars(bins []float64, w, h int) []string {
	return BarsWithDensity(bins, w, h, 0)
}

func BarsWithDensity(bins []float64, w, h, density int) []string {
	levels := len(barGlyphs) - 1
	bw := barWidth
	if density > 0 {
		// density 1..4 maps bar width from 1 (most bars) to 4 (chunky bars)
		bw = density
	}
	stride := bw + barSpacing
	numBars := (w + barSpacing) / stride
	if w < bw {
		bw = w
		numBars = 1
	} else if numBars < 1 {
		numBars = 1
	}

	rows := make([]strings.Builder, h)
	for i := 0; i < numBars; i++ {
		if i > 0 {
			for y := 0; y < h; y++ {
				rows[y].WriteByte(' ')
			}
		}

		total := sample(bins, i, numBars) * float64(h*levels)
		for y := 0; y < h; y++ {
			rowFromBottom := h - 1 - y
			rem := total - float64(rowFromBottom*levels)
			var g rune
			switch {
			case rem >= float64(levels):
				g = barGlyphs[levels]
			case rem > 0:
				g = barGlyphs[int(math.Round(rem))]
			default:
				g = ' '
			}
			for k := 0; k < bw; k++ {
				rows[y].WriteRune(g)
			}
		}
	}

	lines := make([]string, h)
	for y := 0; y < h; y++ {
		lines[y] = rows[y].String()
	}
	return lines
}

func sample(bins []float64, i, total int) float64 {
	if len(bins) == 0 || total <= 0 {
		return 0
	}
	idx := i * len(bins) / total
	if idx >= len(bins) {
		idx = len(bins) - 1
	}
	return rhythm.Clamp01(bins[idx])
}
