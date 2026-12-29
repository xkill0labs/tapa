package draw

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"sync"
	"time"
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

// queryansicolor asks the terminal for the actual rgb value of ansi slot idx
// using osc 4. results are cached so each slot is queried at most once, and
// a short deadline ensures unsupported terminals never block.
func queryANSIColor(idx int) (uint8, uint8, uint8, bool) {
	ansiMu.RLock()
	if cached, found := ansiCache[idx]; found {
		ansiMu.RUnlock()
		return cached.r, cached.g, cached.b, cached.ok
	}
	ansiMu.RUnlock()

	r, g, b, ok := readOSC4(idx)

	ansiMu.Lock()
	ansiCache[idx] = ansiRGB{r: r, g: g, b: b, ok: ok}
	ansiMu.Unlock()
	return r, g, b, ok
}

// readosc4 writes the osc 4 query to /dev/tty and waits briefly for rgb:rrrr/gggg/bbbb.
func readOSC4(idx int) (uint8, uint8, uint8, bool) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return 0, 0, 0, false
	}
	defer func() { _ = tty.Close() }()

	if _, err := fmt.Fprintf(tty, "\x1b]4;%d;?\x07", idx); err != nil {
		return 0, 0, 0, false
	}
	if err := tty.SetReadDeadline(time.Now().Add(60 * time.Millisecond)); err != nil {
		return 0, 0, 0, false
	}
	buf := make([]byte, 128)
	n, err := tty.Read(buf)
	if err != nil || n == 0 {
		return 0, 0, 0, false
	}
	return parseOSC4(string(buf[:n]))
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

// parsechannel converts a 2-digit or 4-digit hex channel into an 8-bit value.
func parseChannel(s string) (uint8, bool) {
	v, err := strconv.ParseUint(s, 16, 16)
	if err != nil {
		return 0, false
	}
	if len(s) == 4 {
		return uint8(v >> 8), true
	}
	return uint8(v), true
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
