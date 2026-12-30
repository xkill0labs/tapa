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

// ErrDropped reports that the kernel input queue overflowed and events were
// lost (SYN_DROPPED). It is non-fatal: the reader resyncs at the next
// SYN_REPORT on its own, so callers should not tear down the device for it.
var ErrDropped = errors.New("input events dropped (SYN_DROPPED)")

// 64-bit linux struct input_event: sec(8) + usec(8) + type(2) + code(2) + value(4)
const EventSize = 24

const (
	evSyn      = 0x00
	evKey      = 0x01
	evRel      = 0x02
	synDropped = 0x03
	relX       = 0x00
	relY       = 0x01
	keyMax     = 0x2ff
	keyEsc     = 1
	keyEnter   = 28
	keyA       = 30
	keySpace   = 57
)

// open opens the specified device, or every detected keyboard when path is "".
//
// device names lie (gaming mice ship macro keyboards, power buttons call
// themselves keyboards), so every candidate is checked with eviocgbit before
// it is trusted. some of those checks will fail, and that is fine: failures
// are returned as warnings when at least one device opened, and joined into
// the returned error when none did. nothing gets skipped quietly anymore.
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
		return nil, nil, failures, fmt.Errorf("open keyboard device(s): %w (check session/udev permissions or run with --demo)", errors.Join(failures...))
	}
	return files, opened, failures, nil
}

// deviceinfo describes a candidate input device for diagnostics (--list-devices).
type DeviceInfo struct {
	Name       string
	Path       string
	RealPath   string
	Accessible bool
	Usable     bool
	Reason     string
}

// listdevices inspects candidate keyboard devices and returns diagnostic info
// without exposing key identities or typed content.
func ListDevices() []DeviceInfo {
	candidates := discoverCandidates()
	infos := make([]DeviceInfo, 0, len(candidates))
	for _, p := range candidates {
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			real = p
		}
		info := DeviceInfo{
			Path:     p,
			RealPath: real,
			Name:     readDeviceName(real),
		}
		f, err := os.Open(p)
		if err != nil {
			info.Reason = err.Error()
			infos = append(infos, info)
			continue
		}
		info.Accessible = true
		ok, cerr := isKeyboardFile(f)
		_ = f.Close()
		if cerr != nil {
			info.Reason = fmt.Sprintf("capability check failed: %v", cerr)
		} else if !ok {
			info.Reason = "not a keyboard (missing EV_KEY letter/enter capabilities)"
		} else {
			info.Usable = true
		}
		infos = append(infos, info)
	}
	return infos
}

// readdevicename reads the human-readable device name from sysfs if available.
func readDeviceName(devPath string) string {
	base := filepath.Base(devPath)
	b, err := os.ReadFile(filepath.Join("/sys/class/input", base, "device", "name"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// discovercandidates gathers symlink-deduplicated keyboard paths from by-path, by-id, and sysfs.
func discoverCandidates() []string {
	seen := make(map[string]bool)
	var candidates []string

	add := func(p string) {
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
	addSysfsCandidates(add)
	return candidates
}

// addsysfscandidates scans /sys/class/input event names as a fallback candidate source.
func addSysfsCandidates(add func(string)) {
	sysPaths, err := filepath.Glob("/sys/class/input/event*/device/name")
	if err != nil {
		return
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

// findkeyboards discovers deduplicated keyboard device paths, then keeps only
// the ones that actually report keyboard keys via eviocgbit. if preferred
// by-path/by-id candidates exist but all fail validation, it falls back to
// sysfs name discovery.
func FindKeyboards() ([]string, error) {
	candidates := discoverCandidates()
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no keyboard found under /dev/input (pass --device /dev/input/eventX or --demo)")
	}

	kept, capErrs := filterKeyboards(candidates, capablePath)
	if len(kept) == 0 {
		if len(capErrs) > 0 {
			return nil, fmt.Errorf("found %d candidate device(s) but none passed the keyboard capability check, first failure: %v (check session/udev permissions or pass --device /dev/input/eventX or --demo)", len(candidates), capErrs[0])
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

// filterkeyboards keeps the paths capable() approves, in order. capability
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
	if !looksLikeKeyboard(bits) {
		return false, nil
	}
	// reject mice / gaming mice that expose a macro keyboard interface
	// while also reporting relative pointer axes (rel_x / rel_y).
	if relBits, rerr := evBits(f, evRel, 16); rerr == nil {
		if hasBit(relBits, relX) && hasBit(relBits, relY) {
			return false, nil
		}
	}
	return true, nil
}

// keyboardbits asks the kernel which ev_key codes this device reports.
func keyboardBits(f *os.File) ([]byte, error) {
	return evBits(f, evKey, keyMax/8+1)
}

// evbits queries the kernel for the bitmask of supported codes for evtype.
func evBits(f *os.File, evType int, size int) ([]byte, error) {
	bits := make([]byte, size)
	// eviocgbit(evtype): _ioc(_ioc_read, 'e', 0x20+evtype, len(bits))
	req := uintptr(2<<30 | len(bits)<<16 | 'E'<<8 | (0x20 + evType))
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

// lookslikekeyboard decides from the ev_key bitmask alone. a device needs
// real letter/enter keys, not just a couple of buttons calling themselves one.
func looksLikeKeyboard(bits []byte) bool {
	return hasBit(bits, keyA) && hasBit(bits, keyEnter)
}

// parseevent checks only ev_key (1) press (1).
// tapa skips buf[18:20] completely so it never reads what key you pressed.
func ParseEvent(buf []byte) bool {
	if len(buf) != EventSize {
		return false
	}
	evType := binary.LittleEndian.Uint16(buf[16:18])
	evVal := binary.LittleEndian.Uint32(buf[20:24])
	return evType == 1 && evVal == 1
}

// issynreport reports whether buf is a SYN_REPORT event, which ends a frame
// batch and also terminates the resync period after a SYN_DROPPED.
func isSynReport(buf []byte) bool {
	if len(buf) != EventSize {
		return false
	}
	return binary.LittleEndian.Uint16(buf[16:18]) == evSyn &&
		binary.LittleEndian.Uint16(buf[18:20]) == 0
}

// isdroppedevent reports whether buf is a linux syn_dropped event indicating
// that the kernel input queue overflowed and events were lost.
func isDroppedEvent(buf []byte) bool {
	if len(buf) != EventSize {
		return false
	}
	evType := binary.LittleEndian.Uint16(buf[16:18])
	evCode := binary.LittleEndian.Uint16(buf[18:20])
	return evType == evSyn && evCode == synDropped
}

// read streams key-press timestamps from f until done is closed or the device
// dies. partial reads are preserved across eintr interruptions so records stay
// aligned, and syn_dropped notifications are surfaced non-blockingly on errs.
// after a syn_dropped the stream is desynced mid-batch, so events are ignored
// until the next SYN_REPORT resynchronises the client with the kernel.
func Read(name string, f io.Reader, ch chan<- time.Time, done <-chan struct{}, errs chan<- error) {
	buf := make([]byte, EventSize)
	offset := 0
	desync := false
	emptyReads := 0
	// readers on real device files poll a short read deadline so shutdown
	// can interrupt a blocked Read within one poll interval instead of
	// relying on Close() from another goroutine, which does not reliably
	// unblock a character-device read. readers without deadline support
	// (buffers, pipes in tests) keep the plain blocking loop.
	// real device files are read via select(2) readiness polling + raw
	// syscall.Read: os.File deadlines only work on netpoller-registered
	// fds, and evdev fds are effectively invisible to the runtime poller
	// (deadline silently ignored, Close does not unblock a blocked read,
	// and toggling O_NONBLOCK behind the poller's back does not stick).
	// select(2) with a short timeout is kernel truth for evdev and pipes
	// alike: poll, check done, read only when readable. the poll cadence
	// is the shutdown guarantee the manager's unbounded wait relies on.
	fileFd := -1
	if osf, ok := f.(*os.File); ok {
		fileFd = int(osf.Fd())
	}
	deadliner, canDeadline := f.(interface{ SetReadDeadline(time.Time) error })
	if fileFd >= 0 {
		canDeadline = false
	} else if canDeadline && deadliner.SetReadDeadline(time.Time{}) != nil {
		canDeadline = false
	}
	for {
		if canDeadline {
			_ = deadliner.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
			select {
			case <-done:
				return
			default:
			}
		}
		var n int
		var err error
		if fileFd >= 0 {
			for {
				select {
				case <-done:
					clear(buf)
					return
				default:
				}
				var rfds syscall.FdSet
				rfds.Bits[fileFd/64] |= 1 << (uint(fileFd) % 64)
				tv := syscall.NsecToTimeval(int64(5 * time.Millisecond))
				ready, serr := syscall.Select(fileFd+1, &rfds, nil, nil, &tv)
				if serr != nil {
					if errors.Is(serr, syscall.EINTR) {
						continue
					}
					err = serr
					break
				}
				if ready == 0 {
					continue
				}
				n, err = syscall.Read(fileFd, buf[offset:])
				if errors.Is(err, syscall.EAGAIN) {
					continue // spurious wakeup: poll again
				}
				if n == 0 && err == nil {
					err = io.EOF // raw reads report EOF as (0, nil)
				}
				break
			}
		} else {
			n, err = f.Read(buf[offset:])
		}
		if n > 0 {
			offset += n
			emptyReads = 0
		} else if err == nil {
			// a reader returning (0, nil) forever would spin this loop hot
			emptyReads++
			if emptyReads > 1024 {
				select {
				case errs <- fmt.Errorf("%s: reader returned no data repeatedly, giving up", name):
				case <-done:
				}
				return
			}
		}
		if offset < EventSize {
			if err == nil || errors.Is(err, syscall.EINTR) ||
				(canDeadline && errors.Is(err, os.ErrDeadlineExceeded)) {
				select {
				case <-done:
					return
				default:
				}
				continue
			}
			clear(buf)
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
		offset = 0
		if isDroppedEvent(buf) {
			// kernel queue overflowed: everything until the next
			// SYN_REPORT is untrustworthy, so stop believing events
			desync = true
			clear(buf)
			select {
			case errs <- fmt.Errorf("%s: %w", name, ErrDropped):
			default:
			}
			continue
		}
		if desync {
			if isSynReport(buf) {
				desync = false
			}
			clear(buf)
			continue
		}
		isPress := ParseEvent(buf)
		// immediately clear the event buffer so keycode bytes (buf[18:20])
		// do not remain in memory longer than necessary.
		clear(buf)
		if !isPress {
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
