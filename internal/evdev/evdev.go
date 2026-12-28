package evdev

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 64-bit linux struct input_event: sec(8) + usec(8) + type(2) + code(2) + value(4)
const EventSize = 24

// Open opens either the specified device path or all detected *-event-kbd devices.
func Open(path string) ([]*os.File, []string, error) {
	var paths []string
	if path != "" {
		paths = []string{path}
	} else {
		var err error
		paths, err = FindKeyboards()
		if err != nil {
			return nil, nil, err
		}
	}

	var files []*os.File
	var opened []string
	var lastErr error
	var failedPath string
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			lastErr = err
			failedPath = p
			continue
		}
		files = append(files, f)
		opened = append(opened, p)
	}
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("open %s: %w (add yourself with: sudo usermod -aG input $USER, or run with --demo)", failedPath, lastErr)
	}
	return files, opened, nil
}

// FindKeyboards discovers deduplicated keyboard event device paths.
func FindKeyboards() ([]string, error) {
	seen := make(map[string]bool)
	var out []string

	add := func(p string) {
		// resolve symlinks so pci-* and usb-* aliases don't open the same eventN twice
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			real = p
		}
		if seen[real] {
			return
		}
		seen[real] = true
		out = append(out, p)
	}

	// listen to every *-event-kbd device so a gaming mouse macro interface
	// can't steal focus from the real keyboard
	for _, pattern := range []string{
		"/dev/input/by-path/*-event-kbd",
		"/dev/input/by-id/*-event-kbd",
	} {
		matches, err := filepath.Glob(pattern)
		if err == nil {
			sort.Strings(matches)
			for _, m := range matches {
				add(m)
			}
		}
	}
	if len(out) > 0 {
		return out, nil
	}

	// last resort: scan event* names via sysfs
	sysPaths, err := filepath.Glob("/sys/class/input/event*/device/name")
	if err != nil {
		return nil, fmt.Errorf("scan input devices: %w", err)
	}
	sort.Strings(sysPaths)
	for _, p := range sysPaths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(string(b)))
		if strings.Contains(name, "keyboard") || strings.Contains(name, "at translated") {
			parts := strings.Split(p, string(os.PathSeparator))
			if len(parts) >= 5 {
				add("/dev/input/" + parts[4])
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no keyboard found under /dev/input (pass --device /dev/input/eventX or --demo)")
	}
	return out, nil
}

// ParseEvent checks only EV_KEY (1) press (1).
// tapa skips buf[18:20] completely so it never reads what key you pressed.
func ParseEvent(buf []byte) bool {
	if len(buf) != EventSize {
		return false
	}
	evType := binary.LittleEndian.Uint16(buf[16:18])
	evVal := binary.LittleEndian.Uint32(buf[20:24])
	return evType == 1 && evVal == 1
}

// Read streams key-press timestamps from f until EOF, read error, or done is closed.
func Read(f io.Reader, ch chan<- time.Time, done <-chan struct{}) {
	buf := make([]byte, EventSize)
	for {
		// ReadFull preserves partial reads instead of silently dropping records
		if _, err := io.ReadFull(f, buf); err != nil {
			return
		}
		if !ParseEvent(buf) {
			continue
		}
		select {
		case ch <- time.Now():
		case <-done:
			return
		default:
			// drop if the tui loop is momentarily busy rather than stalling reads
		}
	}
}
