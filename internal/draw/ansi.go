package draw

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"
)

var (
	ansiMu    sync.RWMutex
	ansiCache = make(map[int]ansiRGB)
	osc4Re    = regexp.MustCompile(`rgb:([0-9a-fA-F]{2,4})/([0-9a-fA-F]{2,4})/([0-9a-fA-F]{2,4})`)
)

type ansiRGB struct {
	r, g, b uint8
	ok      bool
}

// queryansicolor returns the cached rgb value for ansi slot idx. it never
// touches the terminal: querying is I/O on the same tty bubble tea reads
// keystrokes from, and two readers racing one input stream eat each other's
// bytes. callers prewarm the cache before the TUI starts (see below); a
// cache miss simply means "fall back to the plain ansi colour".
func queryANSIColor(idx int) (uint8, uint8, uint8, bool) {
	ansiMu.RLock()
	defer ansiMu.RUnlock()
	cached, found := ansiCache[idx]
	if !found {
		return 0, 0, 0, false
	}
	return cached.r, cached.g, cached.b, cached.ok
}

// prewarmansicolors asks the terminal for the rgb value of each slot exactly
// once and caches the answers. call this before starting the TUI input loop:
// querying mid-session would compete with bubble tea for tty reads and could
// swallow real keystrokes. unsupported terminals just cache a miss.
func PrewarmANSIColors(slots []int) {
	for _, idx := range slots {
		ansiMu.RLock()
		_, found := ansiCache[idx]
		ansiMu.RUnlock()
		if found {
			continue
		}
		r, g, b, ok := readOSC4(idx)
		ansiMu.Lock()
		ansiCache[idx] = ansiRGB{r: r, g: g, b: b, ok: ok}
		ansiMu.Unlock()
	}
}

// openosc4tty opens the controlling terminal for OSC 4 queries. it is a
// variable so tests can substitute a fake connection.
var openOSC4TTY = func() (io.ReadWriter, error) {
	return os.OpenFile("/dev/tty", os.O_RDWR, 0)
}

// queryosc4 writes one OSC 4 palette query to conn and parses the reply.
func queryOSC4(conn io.ReadWriter, idx int) (uint8, uint8, uint8, bool) {
	if _, err := fmt.Fprintf(conn, "\x1b]4;%d;?\x07", idx); err != nil {
		return 0, 0, 0, false
	}
	buf := make([]byte, 128)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		return 0, 0, 0, false
	}
	return parseOSC4(string(buf[:n]))
}

// queryosc4poll writes the query then polls a nonblocking conn until a
// parseable response arrives or the deadline passes.
func queryOSC4Poll(conn io.ReadWriter, idx int, timeout time.Duration) (uint8, uint8, uint8, bool) {
	if _, err := fmt.Fprintf(conn, "\x1b]4;%d;?\x07", idx); err != nil {
		return 0, 0, 0, false
	}
	deadline := time.Now().Add(timeout)
	var buf []byte
	chunk := make([]byte, 128)
	for time.Now().Before(deadline) {
		n, err := conn.Read(chunk)
		if n > 0 {
			buf = append(buf, chunk[:n]...)
			if r, g, b, ok := parseOSC4(string(buf)); ok {
				return r, g, b, true
			}
		}
		if err != nil && !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, os.ErrDeadlineExceeded) && n == 0 {
			return 0, 0, 0, false
		}
		time.Sleep(5 * time.Millisecond)
	}
	if r, g, b, ok := parseOSC4(string(buf)); ok {
		return r, g, b, true
	}
	// drain anything that showed up late so reply bytes do not leak into
	// the shell prompt or the TUI input queue afterwards
	_, _ = conn.Read(chunk)
	return 0, 0, 0, false
}

// readosc4 queries /dev/tty for slot idx, waiting briefly for rgb:rrrr/gggg/bbbb.
// only called from PrewarmANSIColors, before the TUI takes over the terminal.
// the tty goes into raw mode for the query: in cooked mode the terminal's
// reply gets echoed to the screen as ^[]4;... garbage and reads block until
// newline, which is how responses used to end up splattered across the
// prompt. raw mode disables echo and lets reads return immediately.
func readOSC4(idx int) (uint8, uint8, uint8, bool) {
	tty, err := openOSC4TTY()
	if err != nil {
		return 0, 0, 0, false
	}
	if closer, ok := tty.(io.Closer); ok {
		defer func() { _ = closer.Close() }()
	}
	f, isFile := tty.(*os.File)
	if !isFile {
		return queryOSC4(tty, idx)
	}
	if oldState, rerr := term.MakeRaw(f.Fd()); rerr == nil {
		defer func() { _ = term.Restore(f.Fd(), oldState) }()
	}
	if cerr := syscall.SetNonblock(int(f.Fd()), true); cerr != nil {
		return queryOSC4(tty, idx)
	}
	defer func() { _ = syscall.SetNonblock(int(f.Fd()), false) }()
	return queryOSC4Poll(f, idx, 75*time.Millisecond)
}

// parseosc4 extracts 8-bit rgb channels from an osc 4 terminal response.
func parseOSC4(resp string) (uint8, uint8, uint8, bool) {
	m := osc4Re.FindStringSubmatch(resp)
	if len(m) != 4 {
		return 0, 0, 0, false
	}
	r, ok1 := parseChannel(m[1])
	g, ok2 := parseChannel(m[2])
	b, ok3 := parseChannel(m[3])
	if !ok1 || !ok2 || !ok3 {
		return 0, 0, 0, false
	}
	return r, g, b, true
}

// parsechannel converts a 2- to 4-digit hex channel into an 8-bit value by
// scaling against the maximum for its digit count (3-digit values like
// "f00" are 12-bit: scale, don't truncate).
func parseChannel(s string) (uint8, bool) {
	v, err := strconv.ParseUint(s, 16, 16)
	if err != nil {
		return 0, false
	}
	max := uint64((1 << (4 * len(s))) - 1)
	return uint8(v * 255 / max), true
}

// buildrampsfromrgb builds a smooth 5-stop same-hue dark-to-light gradient
// centered on the terminal's actual ansi color.
func buildRampFromRGB(r, g, b uint8) [5]string {
	mix := func(tr, tg, tb uint8, t float64) string {
		nr := lerpLinear(r, tr, t)
		ng := lerpLinear(g, tg, t)
		nb := lerpLinear(b, tb, t)
		return fmt.Sprintf("#%02x%02x%02x", nr, ng, nb)
	}
	return [5]string{
		mix(0, 0, 0, 0.55),
		mix(0, 0, 0, 0.28),
		fmt.Sprintf("#%02x%02x%02x", r, g, b),
		mix(255, 255, 255, 0.30),
		mix(255, 255, 255, 0.60),
	}
}
