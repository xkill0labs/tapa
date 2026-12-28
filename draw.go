package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

// cava-style layout: 2-wide bars with a 1-char gap. anything thinner
// turns to mush, and you lose the little bit of breathing room between bars.
const (
	barWidth   = 2
	barSpacing = 1
	barStride  = barWidth + barSpacing
)

// eighth-blocks: 8 sub-levels in each terminal row, which buys a surprising
// amount of vertical resolution for something drawn entirely from text
var barGlyphs = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// five hex stops for the vertical gradient, bottom row first. lerpTheme
// fills in a shade for every row in between, so we only hand-pick these five.
type theme struct {
	name  string
	stops [5]string
}

// i tuned these by eye. on a short pane there are only a few rows to work
// with, so a harsh jump between neighbouring stops shows up straight away.
var themes = []theme{
	{"ansi", [5]string{"", "", "", "", ""}},
	{"catppuccin", [5]string{"#94e2d5", "#89dceb", "#89b4fa", "#cba6f7", "#f38ba8"}},
	{"tokyonight", [5]string{"#565f89", "#7aa2f7", "#7dcfff", "#9d7cd8", "#bb9af7"}},
	{"gruvbox", [5]string{"#98971a", "#b8bb26", "#d79921", "#fabd2f", "#fe8019"}},
	{"nord", [5]string{"#5e81ac", "#6b93b8", "#81a1c1", "#88c0d0", "#8fbcbb"}},
	{"dracula", [5]string{"#6272a4", "#7aa0d8", "#8be9fd", "#bd93f9", "#ff79c6"}},
	{"rosepine", [5]string{"#31748f", "#5b9eb0", "#9ccfd8", "#c4a7e7", "#ebbcba"}},
	{"everforest", [5]string{"#7fbbb3", "#83c092", "#9ec486", "#a7c080", "#dbbc7f"}},
	{"kanagawa", [5]string{"#658594", "#7e9cd8", "#7fb4ca", "#957fb8", "#d27e99"}},
	{"onedark", [5]string{"#56b6c2", "#5fb2d8", "#61afef", "#9c8ce6", "#c678dd"}},
	{"solarized", [5]string{"#268bd2", "#2aa198", "#58a274", "#859900", "#b58900"}},
	{"cyberpunk", [5]string{"#7b2cbf", "#9d4edd", "#c77dff", "#72efdd", "#00f5d4"}},
	{"synthwave", [5]string{"#7209b7", "#a53860", "#d45087", "#ff7edb", "#ff9cee"}},
	{"matrix", [5]string{"#005f00", "#007f00", "#00a63e", "#00c853", "#69f0ae"}},
	{"amber", [5]string{"#8c5200", "#b36b00", "#d98c00", "#ffaa00", "#ffd166"}},
	{"ice", [5]string{"#2a6f97", "#3a7fa8", "#468faf", "#61a5c2", "#a9d6e5"}},
	{"sakura", [5]string{"#a44a6f", "#bd6083", "#d47c96", "#e6a4b4", "#f3d7ca"}},
	{"lava", [5]string{"#9d0208", "#d00000", "#dc2f02", "#e85d04", "#faa307"}},
}

func render(r *rhythm, now time.Time, w, h int, themeIdx, colorIdx int, minimal bool) string {
	if w <= 0 || h <= 0 {
		return ""
	}

	showStatus := !minimal && w >= 20 && h >= 4
	waveH := h
	if showStatus {
		waveH = h - 2
	}

	th := themes[themeIdx%len(themes)]
	styles := makeRowStyles(th, colorIdx, waveH)
	rows := drawBars(r.bins, w, waveH)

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
		if th.name == "ansi" {
			accent = accent.Foreground(lipgloss.ANSIColor(colorIdx + 8))
			label = label.Foreground(lipgloss.ANSIColor(colorIdx))
		} else {
			accent = accent.Foreground(lipgloss.Color(th.stops[len(th.stops)-1]))
			label = label.Foreground(lipgloss.Color(th.stops[2]))
		}
		status := fmt.Sprintf("%s %s   %s %s   %s",
			accent.Render(fmt.Sprintf("%3d", r.kpm(now))),
			label.Render("kpm"),
			label.Render("peak"),
			accent.Render(fmt.Sprintf("%d", r.peak)),
			label.Render(th.name),
		)
		status = lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(status)
		b.WriteString("\n\n")
		b.WriteString(status)
	}
	return b.String()
}

func makeRowStyles(th theme, colorIdx, h int) []lipgloss.Style {
	out := make([]lipgloss.Style, h)
	for y := 0; y < h; y++ {
		ratio := float64(h-1-y) / math.Max(1.0, float64(h-1))
		if th.name == "ansi" {
			// ansi slots only come in a few discrete shades, and interpolating
			// between them just gives you ugly banding. one clean colour wins.
			out[y] = lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(colorIdx))
			continue
		}
		hexColor := lerpTheme(th.stops, ratio)
		out[y] = lipgloss.NewStyle().Foreground(lipgloss.Color(hexColor))
	}
	return out
}

// blend between the five stops. every row gets its own shade this way,
// which matters on tall panes where stepping between whole stops would band.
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
	r := uint8(math.Round(float64(r1) + (float64(r2)-float64(r1))*t))
	g := uint8(math.Round(float64(g1) + (float64(g2)-float64(g1))*t))
	b := uint8(math.Round(float64(b1) + (float64(b2)-float64(b1))*t))
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func parseHex(s string) (uint8, uint8, uint8) {
	var r, g, b uint8
	_, _ = fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return r, g, b
}

// fit as many 2-wide bars (plus their 1-char gap) into w as will go.
// the pane can be any width at all, including silly ones, so don't assume.
func drawBars(bins []float64, w, h int) []string {
	levels := len(barGlyphs) - 1
	bw := barWidth
	numBars := (w + barSpacing) / barStride
	if w < barWidth {
		// keep single-column panes strictly within w so we never wrap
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
	v := bins[idx]
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
