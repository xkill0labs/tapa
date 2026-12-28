package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 64-bit linux struct input_event is 24 bytes: sec(8) + usec(8) + type(2)
// + code(2) + value(4). hard-coding that here is a bit fragile, but reading
// fixed-size records is all this needs to do, and it works on amd64/arm64.
const inputEventSize = 24

func openEvdev(path string) (*os.File, string, error) {
	if path == "" {
		var err error
		path, err = findKeyboard()
		if err != nil {
			return nil, "", err
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, path, fmt.Errorf("open %s: %w (you probably need to join the input group: sudo usermod -aG input $USER, or just use --demo)", path, err)
	}
	return f, path, nil
}

func findKeyboard() (string, error) {
	// by-path first: the names say which physical port a device is on, and
	// the -event-kbd suffix is what keeps us off mice and power buttons.
	matches, err := filepath.Glob("/dev/input/by-path/*-event-kbd")
	if err == nil && len(matches) > 0 {
		sort.Strings(matches)
		return matches[0], nil
	}

	// by-id next. same keyboard-only suffix, just keyed to the device
	// itself rather than the port it happens to be plugged into.
	matches, err = filepath.Glob("/dev/input/by-id/*-event-kbd")
	if err == nil && len(matches) > 0 {
		sort.Strings(matches)
		return matches[0], nil
	}

	// last resort: read the device names from sysfs and guess. this is
	// less reliable than the by-path/by-id links, but on odd setups it's
	// sometimes all there is.
	sysPaths, err := filepath.Glob("/sys/class/input/event*/device/name")
	if err != nil {
		return "", fmt.Errorf("scan input devices: %w", err)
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
				return "/dev/input/" + parts[4], nil
			}
		}
	}

	return "", fmt.Errorf("no keyboard found under /dev/input (pass --device /dev/input/eventX, or try --demo)")
}

func readEvdev(f *os.File, ch chan<- time.Time, done <-chan struct{}) {
	buf := make([]byte, inputEventSize)
	for {
		n, err := f.Read(buf)
		if err != nil {
			return
		}
		if n != inputEventSize {
			continue
		}

		evType := binary.LittleEndian.Uint16(buf[16:18])
		// buf[18:20] is the key code, and we deliberately never read it.
		// tapa only cares that a key was pressed, not which one. keep it that way.
		evVal := binary.LittleEndian.Uint32(buf[20:24])

		if evType == 1 && evVal == 1 {
			select {
			case ch <- time.Now():
			case <-done:
				return
			default:
				// the TUI is momentarily busy. drop this hit rather than
				// block here and stall evdev reads; one missed beat is fine.
			}
		}
	}
}
