package config

import (
	"os"
	"path/filepath"
	"reflect"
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

func TestLoadInvalidJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte("{bad"), 0o644); err != nil {
		t.Fatalf("write error: %v", err)
	}
	if _, err := Load(p); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
