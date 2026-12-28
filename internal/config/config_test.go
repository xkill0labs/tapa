package config

import (
	"os"
	"path/filepath"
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
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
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
