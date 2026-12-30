package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadMissing(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	cfg, err := Load(p)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Theme != "" || cfg.Color != 0 {
		t.Fatalf("got %+v, want zero Config", cfg)
	}
}

func TestSaveAndLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tapa", "config.json")
	want := Config{Theme: "tokyonight", Color: 3}
	if err := Save(p, want); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	got, err := Load(p)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSavePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tapa")
	p := filepath.Join(dir, "config.json")
	if err := Save(p, Config{Theme: "nord", Color: 1}); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Fatalf("config file mode = %o, want 600", got)
	}
	di, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := di.Mode().Perm(); got != 0o700 {
		t.Fatalf("config dir mode = %o, want 700", got)
	}
}

func TestSaveFailureLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	defer func() { _ = os.Chmod(dir, 0o700) }()

	err := Save(filepath.Join(dir, "config.json"), Config{Theme: "nord"})
	if err == nil {
		t.Fatal("expected Save to fail in a read-only dir, got nil")
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, ".config-*.tmp"))
	if len(leftovers) != 0 {
		t.Fatalf("temp files left behind after failed save: %v", leftovers)
	}
}

var validStops = [5]string{"#111111", "#222222", "#333333", "#444444", "#555555"}

func TestValidateRejectsControlThemeNames(t *testing.T) {
	for _, name := range []string{"bad\x1b[31mred", "bad\nname", "tab\tname"} {
		cfg := Config{CustomThemes: map[string][5]string{name: validStops}}
		err := cfg.Validate()
		if err == nil {
			t.Fatalf("Validate() accepted control-char theme name %q", name)
		}
		if strings.Contains(err.Error(), "\x1b") || strings.Contains(err.Error(), "\n") {
			t.Fatalf("error leaks raw control characters: %q", err.Error())
		}
	}
}

func TestValidateRejectsLongThemeName(t *testing.T) {
	name := strings.Repeat("a", maxCustomThemeNameLen+1)
	cfg := Config{CustomThemes: map[string][5]string{name: validStops}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Fatalf("Validate() = %v, want a too-long error", err)
	}
	// exactly at the limit is fine
	cfg = Config{CustomThemes: map[string][5]string{strings.Repeat("a", maxCustomThemeNameLen): validStops}}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() rejected a max-length name: %v", err)
	}
}

func TestSaveFixesExistingDirPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tapa")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Save(filepath.Join(dir, "config.json"), Config{Theme: "nord"}); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	di, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := di.Mode().Perm(); got != 0o700 {
		t.Fatalf("existing dir mode after Save = %o, want 700 (corrected)", got)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte("{bad"), 0o644); err != nil {
		t.Fatalf("write error: %v", err)
	}
	if _, err := Load(p); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestSaveRenameFailureCleansTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")
	// rename a regular file onto an existing directory must fail
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Save(target, Config{Theme: "nord"}); err == nil {
		t.Fatal("expected Save to fail when the target is a directory")
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, ".config-*.tmp"))
	if len(leftovers) != 0 {
		t.Fatalf("temp files left behind after failed rename: %v", leftovers)
	}
}

func TestLoadUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"theme":"nord"}`), 0o000); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err == nil {
		t.Fatal("expected error for unreadable config, got nil")
	}
	if cfg.Theme != "" {
		t.Fatalf("unreadable load returned partial config %+v, want zero", cfg)
	}
}

func TestLoadInvalidCustomThemeReturnsZero(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	bad := `{"theme":"nord","custom_themes":{"bad":["#12","#222222","#333333","#444444","#555555"]}}`
	if err := os.WriteFile(p, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err == nil {
		t.Fatal("expected error for invalid custom theme color, got nil")
	}
	if cfg.Theme != "" || len(cfg.CustomThemes) != 0 {
		t.Fatalf("invalid load returned partial config %+v, want zero", cfg)
	}
}

func TestLoadControlCharThemeNameRejected(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	// \u001b in the JSON string decodes to a raw ESC in the theme name
	raw, _ := json.Marshal(map[string]any{"custom_themes": map[string][5]string{"bad\x1b[31mred": validStops}})
	if err := os.WriteFile(p, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(p)
	if err == nil {
		t.Fatal("expected rejection of control-char theme name, got nil")
	}
	if strings.Contains(err.Error(), "\x1b") {
		t.Fatalf("validation error leaks raw ESC byte: %q", err.Error())
	}
}
