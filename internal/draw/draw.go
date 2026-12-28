package draw

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

const (
	barWidth   = 2
	barSpacing = 1
	barStride  = barWidth + barSpacing
)

var barGlyphs = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// Theme holds a 5-stop vertical gradient from bottom row to top row.
type Theme struct {
	Name  string
	Stops [5]string
}

// Themes contains all 20 built-in color palettes, tuned for smooth luminance ramps.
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

// ThemeNames returns the names of all built-in themes.
func ThemeNames() []string {
	names := make([]string, len(Themes))
	for i, th := range Themes {
		names[i] = th.Name
	}
	return names
}

// Render draws the shaded cava bars and optional centered status footer.
func Render(r *rhythm.State, now time.Time, w, h int, themeIdx, colorIdx int, minimal bool) string {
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
	rows := Bars(r.Bins, w, waveH)

	var b strings.Builder
	for y, line := range rows {
		if y > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(styles[y].Render(line))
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
		plain := fmt.Sprintf("%3d kpm   peak %d   %s", r.KPM(now), r.Peak(), th.Name)
		var status string
		if len(plain) > w {
			status = label.Render(plain[:w])
		} else {
			status = fmt.Sprintf("%s %s   %s %s   %s",
				accent.Render(fmt.Sprintf("%3d", r.KPM(now))),
				label.Render("kpm"),
				label.Render("peak"),
				accent.Render(fmt.Sprintf("%d", r.Peak())),
				label.Render(th.Name),
			)
			status = lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(status)
		}
		b.WriteString("\n\n")
		b.WriteString(status)
	}
	return b.String()
}

func makeRowStyles(th Theme, colorIdx, h int) []lipgloss.Style {
	out := make([]lipgloss.Style, h)
	for y := 0; y < h; y++ {
		ratio := float64(h-1-y) / math.Max(1.0, float64(h-1))
		if th.Name == "ansi" {
			out[y] = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(colorIdx))
			continue
		}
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

// Bars auto-fits cava-style spaced block bars into w columns and h rows.
func Bars(bins []float64, w, h int) []string {
	levels := len(barGlyphs) - 1
	bw := barWidth
	numBars := (w + barSpacing) / barStride
	if w < barWidth {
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
