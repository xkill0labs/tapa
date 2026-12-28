package evdev

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// 64-bit linux struct input_event: sec(8) + usec(8) + type(2) + code(2) + value(4)
const EventSize = 24

const (
	evKey    = 0x01
	keyMax   = 0x2ff
	keyEsc   = 1
	keyEnter = 28
	keyA     = 30
	keySpace = 57
)

// Open opens the specified device, or every detected keyboard when path is "".
//
// Device names lie (gaming mice ship macro keyboards, power buttons call
// themselves keyboards), so every candidate is checked with EVIOCGBIT before
// it is trusted. Some of those checks will fail, and that is fine: failures
// are returned as warnings when at least one device opened, and joined into
// the returned error when none did. Nothing gets skipped quietly anymore.
func Open(path string) (files []*os.File, opened []string, warnings []error, err error) {
	var paths []string
	if path != "" {
		paths = []string{path}
	} else {
		paths, err = FindKeyboards()
		if err != nil {
			return nil, nil, nil, err
		}
	}

	var failures []error
	for _, p := range paths {
		f, oerr := os.Open(p)
		if oerr != nil {
			failures = append(failures, fmt.Errorf("%s: %w", p, oerr))
			continue
		}
		ok, cerr := isKeyboardFile(f)
		if cerr != nil {
			failures = append(failures, fmt.Errorf("%s: capability check failed: %w", p, cerr))
			_ = f.Close()
			continue
		}
		if !ok {
			failures = append(failures, fmt.Errorf("%s: not a keyboard (no key capabilities)", p))
			_ = f.Close()
			continue
		}
		files = append(files, f)
		opened = append(opened, p)
	}
	if len(files) == 0 {
		return nil, nil, failures, fmt.Errorf("open %s: %w (add yourself with: sudo usermod -aG input $USER, or run with --demo)", paths[0], errors.Join(failures...))
	}
	return files, opened, failures, nil
}

// FindKeyboards discovers deduplicated keyboard device paths, then keeps only
// the ones that actually report keyboard keys via EVIOCGBIT. The by-path and
// by-id globs plus sysfs names are just candidate generators at this point.
func FindKeyboards() ([]string, error) {
	seen := make(map[string]bool)
	var candidates []string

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
		candidates = append(candidates, p)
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
	if len(candidates) == 0 {
		// last resort: scan event* names via sysfs, then confirm with EVIOCGBIT below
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
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no keyboard found under /dev/input (pass --device /dev/input/eventX or --demo)")
	}

	kept, capErrs := filterKeyboards(candidates, capablePath)
	if len(kept) == 0 {
		if len(capErrs) > 0 {
			return nil, fmt.Errorf("found %d candidate device(s) but none passed the keyboard capability check, first failure: %v (are you in the input group? otherwise pass --device /dev/input/eventX or --demo)", len(candidates), capErrs[0])
		}
		return nil, fmt.Errorf("found %d candidate device(s) but none report keyboard keys via EVIOCGBIT (pass --device /dev/input/eventX or --demo)", len(candidates))
	}
	return kept, nil
}

func capablePath(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	return isKeyboardFile(f)
}

// filterKeyboards keeps the paths capable() approves, in order. Capability
// errors are collected rather than swallowed so callers can show them.
func filterKeyboards(paths []string, capable func(string) (bool, error)) ([]string, []error) {
	var kept []string
	var errs []error
	for _, p := range paths {
		ok, err := capable(p)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		if ok {
			kept = append(kept, p)
		}
	}
	return kept, errs
}

func isKeyboardFile(f *os.File) (bool, error) {
	bits, err := keyboardBits(f)
	if err != nil {
		return false, err
	}
	return looksLikeKeyboard(bits), nil
}

// keyboardBits asks the kernel which EV_KEY codes this device reports.
func keyboardBits(f *os.File) ([]byte, error) {
	bits := make([]byte, keyMax/8+1)
	// EVIOCGBIT(EV_KEY): _IOC(_IOC_READ, 'E', 0x20+EV_KEY, len(bits))
	req := uintptr(2<<30 | len(bits)<<16 | 'E'<<8 | (0x20 + evKey))
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, uintptr(unsafe.Pointer(&bits[0])))
	if errno != 0 {
		return nil, errno
	}
	return bits, nil
}

func hasBit(bits []byte, code int) bool {
	if code < 0 || code/8 >= len(bits) {
		return false
	}
	return bits[code/8]>>(uint(code)%8)&1 == 1
}

// looksLikeKeyboard decides from the EV_KEY bitmask alone. A device needs
// real letter/enter keys, not just a couple of buttons calling themselves one.
func looksLikeKeyboard(bits []byte) bool {
	return hasBit(bits, keyA) && hasBit(bits, keyEnter)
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

// Read streams key-press timestamps from f until done is closed or the device
// dies. Delivery blocks when the channel is full instead of dropping events:
// a human typist cannot outrun the TUI loop for long, and backpressure into
// the kernel buffer beats silently losing keystrokes. Terminal failures are
// reported on errs (once) before Read returns, so a yanked keyboard at least
// says so instead of just going quiet.
func Read(name string, f io.Reader, ch chan<- time.Time, done <-chan struct{}, errs chan<- error) {
	buf := make([]byte, EventSize)
	for {
		// ReadFull preserves partial records instead of silently dropping them
		if _, err := io.ReadFull(f, buf); err != nil {
			select {
			case <-done:
				return
			default:
			}
			var rerr error
			if errors.Is(err, io.EOF) || errors.Is(err, syscall.ENODEV) {
				rerr = fmt.Errorf("%s: keyboard disconnected (%w)", name, err)
			} else {
				rerr = fmt.Errorf("%s: read failed: %w", name, err)
			}
			select {
			case errs <- rerr:
			case <-done:
			}
			return
		}
		if !ParseEvent(buf) {
			continue
		}
		// block, don't drop. losing a keystroke silently is worse than
		// making the kernel queue wait a moment.
		select {
		case ch <- time.Now():
		case <-done:
			return
		}
	}
}
