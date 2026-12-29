package draw

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

func TestRenderBoundsAndThemes(t *testing.T) {
	now := time.Now()
	r := rhythm.New(16)
	r.Tap(now)
	r.Tick(now)

	for w := 0; w <= 40; w++ {
		for h := 0; h <= 15; h++ {
			_ = Render(r, now, w, h, 0, 6, false)
		}
	}

	for i := -2; i <= len(Themes)+2; i++ {
		if out := Render(r, now, 30, 8, i, 6, false); out == "" {
			t.Fatalf("empty render for themeIdx=%d", i)
		}
	}
	if len(Themes) != 20 {
		t.Fatalf("got %d themes, want 20", len(Themes))
	}
}

func TestTruncateWidthUnicode(t *testing.T) {
	s := "hi 世界 🎉 ok"
	got := TruncateWidth(s, 7)
	if w := lipgloss.Width(got); w > 7 {
		t.Fatalf("TruncateWidth(%q, 7) width = %d, want <= 7 (%q)", s, w, got)
	}
	if TruncateWidth(s, 0) != "" {
		t.Fatal("expected empty string for maxW=0")
	}
}

func TestModesAndRollingWaveOverlay(t *testing.T) {
	now := time.Now()
	r := rhythm.New(20)
	r.Tap(now)
	for i := 0; i < 8; i++ {
		r.Tick(now.Add(time.Duration(i) * 16 * time.Millisecond))
	}
	for _, mode := range Modes {
		for _, showWave := range []bool{false, true} {
			for _, showAct := range []bool{false, true} {
				out := RenderWithOptions(r, now, 40, 10, 2, 6, false, Options{
					Mode:          mode,
					ShowWave:      showWave,
					ShowActiveKPM: showAct,
				})
				if out == "" {
					t.Fatalf("empty output for mode=%s showWave=%v showAct=%v", mode, showWave, showAct)
				}
			}
		}
	}
	// tiny dimensions should never panic in any mode.
	for _, mode := range Modes {
		_ = RenderWithOptions(r, now, 1, 1, 0, 6, false, Options{Mode: mode, ShowWave: true, ShowActiveKPM: true})
		_ = RenderWithOptions(r, now, 2, 2, 0, 6, false, Options{Mode: mode, ShowWave: true, ShowActiveKPM: true})
	}
}

func TestSanitizeText(t *testing.T) {
	if got := SanitizeText("kb\x1b[31m\n\t ok "); got != "kb[31m ok" {
		t.Fatalf("SanitizeText = %q, want %q", got, "kb[31m ok")
	}
}

func TestRenderLineWidthsNeverExceedPane(t *testing.T) {
	now := time.Now()
	r := rhythm.New(16)
	r.Tap(now)
	r.Tick(now)
	for _, w := range []int{1, 2, 3, 4, 5, 8, 19, 20, 21, 30, 40, 80} {
		for _, h := range []int{1, 2, 4, 8} {
			out := Render(r, now, w, h, 0, 6, false)
			for i, line := range strings.Split(out, "\n") {
				if got := lipgloss.Width(line); got > w {
					t.Fatalf("w=%d h=%d line %d display width %d exceeds pane: %q", w, h, i, got, line)
				}
			}
		}
	}
}

func TestOneColumnRender(t *testing.T) {
	now := time.Now()
	r := rhythm.New(8)
	r.Tap(now)
	r.Tick(now)
	rows := Bars(r.Bins, 1, 4)
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want 4", len(rows))
	}
	for y, row := range rows {
		if len([]rune(row)) != 1 {
			t.Fatalf("row %d has width %d, want 1", y, len([]rune(row)))
		}
	}
}
