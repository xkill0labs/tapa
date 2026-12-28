package draw

import (
	"testing"
	"time"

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
