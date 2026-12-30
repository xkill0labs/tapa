package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

const (
	DefaultMode              = "bars"
	DefaultFPS               = 60
	DefaultDecay             = 0.92
	DefaultSensitivity       = 1.0
	DefaultWaveTauMs         = 1200
	DefaultActiveThresholdMs = 2000
	maxCustomThemeNameLen    = 32
)

var validModes = map[string]bool{
	"bars":     true,
	"waveform": true,
	"mirrored": true,
}

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// config holds the user's saved theme, visualization, and animation settings.
type Config struct {
	Theme             string               `json:"theme"`
	Color             int                  `json:"color"`
	Mode              string               `json:"mode"`
	ShowWave          *bool                `json:"show_wave"`
	ShowActiveKPM     *bool                `json:"show_active_kpm"`
	WaveTauMs         int                  `json:"wave_tau_ms"`
	ActiveThresholdMs int                  `json:"active_threshold_ms"`
	Decay             float64              `json:"decay"`
	Sensitivity       float64              `json:"sensitivity"`
	FPS               int                  `json:"fps"`
	CustomThemes      map[string][5]string `json:"custom_themes,omitempty"`
	Keyboard          string               `json:"keyboard,omitempty"`
	Minimal           *bool                `json:"minimal,omitempty"`
	Density           int                  `json:"density,omitempty"`
}

// MinimalEnabled returns whether minimal mode (no footer) is enabled (default false).
func (c Config) MinimalEnabled() bool {
	if c.Minimal == nil {
		return false
	}
	return *c.Minimal
}

// showwaveenabled returns whether the rolling waveform overlay is enabled (default false).
func (c Config) ShowWaveEnabled() bool {
	if c.ShowWave == nil {
		return false
	}
	return *c.ShowWave
}

// showactivekpmenabled returns whether active-time kpm is shown in the footer (default true).
func (c Config) ShowActiveKPMEnabled() bool {
	if c.ShowActiveKPM == nil {
		return true
	}
	return *c.ShowActiveKPM
}

// validate checks fields and clamps/normalizes out-of-range values into safe defaults.
// it returns an error if a structural field (such as a custom theme color) is invalid.
func (c *Config) Validate() error {
	if c.Color < 0 || c.Color > 6 {
		c.Color = 0
	}
	if c.Density < 0 {
		c.Density = 0
	} else if c.Density > 4 {
		c.Density = 4
	}
	if c.Mode != "" {
		c.Mode = strings.ToLower(strings.TrimSpace(c.Mode))
		if !validModes[c.Mode] {
			return fmt.Errorf("invalid mode %q (expected bars, waveform, or mirrored)", c.Mode)
		}
	}
	if c.WaveTauMs != 0 {
		if c.WaveTauMs < 100 {
			c.WaveTauMs = 100
		} else if c.WaveTauMs > 15000 {
			c.WaveTauMs = 15000
		}
	}
	if c.ActiveThresholdMs != 0 {
		if c.ActiveThresholdMs < 200 {
			c.ActiveThresholdMs = 200
		} else if c.ActiveThresholdMs > 30000 {
			c.ActiveThresholdMs = 30000
		}
	}
	if c.Decay != 0 {
		if c.Decay < 0.50 {
			c.Decay = 0.50
		} else if c.Decay > 0.99 {
			c.Decay = 0.99
		}
	}
	if c.Sensitivity != 0 {
		if c.Sensitivity < 0.2 {
			c.Sensitivity = 0.2
		} else if c.Sensitivity > 5.0 {
			c.Sensitivity = 5.0
		}
	}
	if c.FPS != 0 {
		if c.FPS < 10 {
			c.FPS = 10
		} else if c.FPS > 120 {
			c.FPS = 120
		}
	}
	for name, stops := range c.CustomThemes {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("custom theme name cannot be empty")
		}
		// theme names end up in status lines and error messages, so control
		// characters (ESC especially) are rejected outright, not just trimmed.
		// %q in the messages below escapes anything sneaky that slips through.
		if utf8.RuneCountInString(name) > maxCustomThemeNameLen {
			return fmt.Errorf("custom theme name %q is too long (max %d characters)", name, maxCustomThemeNameLen)
		}
		for _, r := range name {
			if unicode.IsControl(r) {
				return fmt.Errorf("custom theme name %q contains control characters", name)
			}
		}
		for i, s := range stops {
			if !hexColorRe.MatchString(s) {
				return fmt.Errorf("custom theme %q stop %d: invalid hex color %q (expected #RRGGBB)", name, i, s)
			}
		}
	}
	return nil
}

// path returns the default config file path under xdg_config_home or ~/.config.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tapa", "config.json"), nil
}

// load reads config from path. a missing or empty file returns an empty config and nil error.
func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, nil
		}
		return Config{}, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return Config{}, nil
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// save writes cfg to path atomically via a temp file in the same directory.
// the temp file is removed again if anything fails halfway, and both the
// directory (0700) and the file (0600) are owner-only: your saved theme is
// not interesting, but it is still yours. a pre-existing tapa config dir
// gets its permissions corrected too; MkdirAll alone would leave a lax
// 0755 dir exactly as lax as it found it.
func Save(path string, cfg Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	if filepath.Base(dir) == "tapa" {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("chmod config dir: %w", err)
		}
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	b = append(b, '\n')

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create config temp file: %w", err)
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write config: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close config: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename config into place: %w", err)
	}
	ok = true
	// sync the directory so the rename itself survives a crash, not just
	// the file contents (already fsynced above). filesystems that cannot
	// sync directories report EINVAL, which is harmless and not worth
	// failing the save over; anything else is real and gets reported.
	if err := syncDir(dir); err != nil && !errors.Is(err, syscall.EINVAL) {
		return fmt.Errorf("sync config dir: %w", err)
	}
	return nil
}

func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return f.Sync()
}
