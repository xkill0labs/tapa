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

func TestRegisterCustomThemesRebuilds(t *testing.T) {
	defer RegisterCustomThemes(nil)
	stopsA := [5]string{"#111111", "#222222", "#333333", "#444444", "#555555"}
	stopsB := [5]string{"#666666", "#777777", "#888888", "#999999", "#aaaaaa"}

	RegisterCustomThemes(map[string][5]string{"zzcustom": stopsA, "aacustom": stopsB})
	if len(Themes) != builtinThemeCount+2 {
		t.Fatalf("got %d themes, want %d builtins + 2 customs", len(Themes), builtinThemeCount)
	}
	if Themes[builtinThemeCount].Name != "aacustom" || Themes[builtinThemeCount+1].Name != "zzcustom" {
		t.Fatalf("customs not in sorted order after builtins: %v, %v", Themes[builtinThemeCount].Name, Themes[builtinThemeCount+1].Name)
	}

	// modifying a custom theme replaces its stops instead of being ignored
	RegisterCustomThemes(map[string][5]string{"aacustom": stopsA, "zzcustom": stopsB})
	if len(Themes) != builtinThemeCount+2 || Themes[builtinThemeCount].Stops != stopsA {
		t.Fatalf("modified custom theme not applied: len=%d first custom=%+v", len(Themes), Themes[builtinThemeCount])
	}

	// removing every custom theme shrinks the list back to the built-ins
	RegisterCustomThemes(nil)
	if len(Themes) != builtinThemeCount {
		t.Fatalf("got %d themes after clearing customs, want %d builtins", len(Themes), builtinThemeCount)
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

func TestRegisterCustomThemesReplace(t *testing.T) {
	// other tests assert len(Themes) == 20; always restore the built-ins
	defer RegisterCustomThemes(nil)
	stops := [5]string{"#111111", "#222222", "#333333", "#444444", "#555555"}

	RegisterCustomThemes(map[string][5]string{"aaa-custom": stops})
	if len(Themes) != 21 {
		t.Fatalf("after registering one custom theme: got %d themes, want 21", len(Themes))
	}
	RegisterCustomThemes(map[string][5]string{"bbb-custom": stops})
	if len(Themes) != 21 {
		t.Fatalf("after replacing customs: got %d themes, want 21", len(Themes))
	}
	for _, th := range Themes {
		if th.Name == "aaa-custom" {
			t.Fatal("custom theme removed from config is still registered")
		}
	}
	RegisterCustomThemes(nil)
	if len(Themes) != 20 {
		t.Fatalf("after clearing customs: got %d themes, want 20 built-ins", len(Themes))
	}
}

func TestBarsWithDensity(t *testing.T) {
	now := time.Now()
	r := rhythm.New(16)
	r.Tap(now)
	r.Tick(now)
	for d := 0; d <= 4; d++ {
		rows := BarsWithDensity(r.Bins, 40, 6, d)
		if len(rows) != 6 {
			t.Fatalf("density=%d: got %d rows, want 6", d, len(rows))
		}
		for y, row := range rows {
			if len([]rune(row)) > 40 {
				t.Fatalf("density=%d row %d overflowed width 40: got %d", d, y, len([]rune(row)))
			}
		}
	}
}
