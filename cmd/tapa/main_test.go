package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xkill0labs/tapa/internal/config"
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
