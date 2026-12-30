package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xkill0labs/tapa/internal/config"
	"github.com/xkill0labs/tapa/internal/draw"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

func TestValidateArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		demo    bool
		device  string
		wantErr string
	}{
		{"no args", nil, false, "", ""},
		{"demo only", nil, true, "", ""},
		{"device only", nil, false, "/dev/input/event3", ""},
		{"minimal combo is fine", nil, true, "", ""},
		{"positional arg rejected", []string{"hello"}, false, "", "unexpected arguments: hello"},
		{"several positional args rejected", []string{"a", "b"}, false, "", "unexpected arguments: a b"},
		{"demo plus device rejected", nil, true, "/dev/input/event3", "--demo and --device"},
		{"positional wins first", []string{"x"}, true, "/dev/input/event0", "unexpected arguments"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateArgs(tc.args, tc.demo, tc.device)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("validateArgs() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("validateArgs() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestSaveConfigPersistsMinimal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tapa", "config.json")
	m := model{
		r:        rhythm.New(4),
		cfgPath:  p,
		themeIdx: 0,
		modeIdx:  0,
		minimal:  true,
		fps:      60,
	}
	m.saveConfig()
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load() after saveConfig: %v", err)
	}
	if !cfg.MinimalEnabled() {
		t.Fatal("minimal toggle was not persisted to config (want minimal=true)")
	}
}

func TestReloadWithoutMinimalFieldKeepsFlag(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")
	if err := os.WriteFile(p, []byte(`{"theme":"nord"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := model{
		r:       rhythm.New(4),
		cfgPath: p,
		minimal: true, // as if passed via --minimal
	}
	next, _ := m.Update(reloadCfgMsg{})
	mm := next.(model)
	if !mm.minimal {
		t.Fatal("reload of a config without the minimal field clobbered minimal=false")
	}
}

func TestPopupsZeroSizeNoPanic(t *testing.T) {
	_ = renderHelpPopup(0, 6, 0, 0)
	_ = renderThemePopup(0, 0, 0)
	_ = renderKeyboardPopup([]string{"all keyboards"}, 0, 0, 6, 0, 0)
}

var testStops = [5]string{"#111111", "#222222", "#333333", "#444444", "#555555"}

func TestResolveThemeIndex(t *testing.T) {
	defer draw.RegisterCustomThemes(nil)
	draw.RegisterCustomThemes(map[string][5]string{"zztest": testStops})

	tests := []struct {
		name     string
		want     string
		fallback string
		expect   string
	}{
		{"want builtin", "nord", "catppuccin", "nord"},
		{"want custom", "zztest", "catppuccin", "zztest"},
		{"want removed falls back to prev", "gone", "nord", "nord"},
		{"both gone falls back to catppuccin", "gone", "alsogone", "catppuccin"},
		{"empty want keeps prev", "", "nord", "nord"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			idx := resolveThemeIndex(tc.want, tc.fallback)
			if idx < 0 || idx >= len(draw.Themes) {
				t.Fatalf("resolveThemeIndex(%q,%q) = %d out of range [0,%d)", tc.want, tc.fallback, idx, len(draw.Themes))
			}
			if got := draw.Themes[idx].Name; got != tc.expect {
				t.Fatalf("resolved theme = %q, want %q", got, tc.expect)
			}
		})
	}
}

func TestReloadRemovedCustomThemeDoesNotPanic(t *testing.T) {
	defer draw.RegisterCustomThemes(nil)
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")

	withCustom := `{"theme":"zztest","custom_themes":{"zztest":["#111111","#222222","#333333","#444444","#555555"]}}`
	if err := os.WriteFile(p, []byte(withCustom), 0o600); err != nil {
		t.Fatal(err)
	}
	m := model{r: rhythm.New(4), cfgPath: p}
	next, _ := m.Update(reloadCfgMsg{})
	m = next.(model)
	if got := themeNameAt(m.themeIdx); got != "zztest" {
		t.Fatalf("after first reload theme = %q, want zztest", got)
	}
	// picker open on the custom theme when it gets removed from the file
	m.themeCursor = m.themeIdx
	m.themePrev = m.themeIdx

	withoutCustom := `{"theme":"zztest"}`
	if err := os.WriteFile(p, []byte(withoutCustom), 0o600); err != nil {
		t.Fatal(err)
	}
	next, _ = m.Update(reloadCfgMsg{})
	m = next.(model)
	if m.themeIdx < 0 || m.themeIdx >= len(draw.Themes) {
		t.Fatalf("themeIdx %d stale after custom removal (len=%d)", m.themeIdx, len(draw.Themes))
	}
	if got := themeNameAt(m.themeIdx); got != "catppuccin" {
		t.Fatalf("after removal theme = %q, want catppuccin fallback", got)
	}
	if m.themeCursor >= len(draw.Themes) || m.themePrev >= len(draw.Themes) {
		t.Fatalf("picker indexes not clamped: cursor=%d prev=%d len=%d", m.themeCursor, m.themePrev, len(draw.Themes))
	}
	m.saveConfig() // must not panic, and must persist the fallback theme
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatalf("Load after saveConfig: %v", err)
	}
	if cfg.Theme != "catppuccin" {
		t.Fatalf("persisted theme = %q, want catppuccin", cfg.Theme)
	}
}
