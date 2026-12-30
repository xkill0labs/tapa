package config

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzConfigLoad(f *testing.F) {
	f.Add([]byte(`{"theme":"catppuccin","fps":60}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{bad`))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(p, data, 0o600); err != nil {
			return
		}
		_, _ = Load(p)
	})
}
