package draw

import (
	"bytes"
	"io"
	"strings"
	"syscall"
	"testing"
	"time"
)

type fakeTTY struct {
	resp    []byte
	written bytes.Buffer
}

func (f *fakeTTY) Write(p []byte) (int, error) { return f.written.Write(p) }

func (f *fakeTTY) Read(p []byte) (int, error) {
	if len(f.resp) == 0 {
		return 0, io.EOF
	}
	n := copy(p, f.resp)
	f.resp = f.resp[n:]
	return n, nil
}

func clearANSICache(idx int) {
	ansiMu.Lock()
	delete(ansiCache, idx)
	ansiMu.Unlock()
}

func TestQueryOSC4ParsesResponse(t *testing.T) {
	conn := &fakeTTY{resp: []byte("\x1b]4;6;rgb:00ab/cdef/1234\x1b\\")}
	r, g, b, ok := queryOSC4(conn, 6)
	if !ok {
		t.Fatal("queryOSC4 failed to parse a valid response")
	}
	if r != 0x00 || g != 0xcd || b != 0x12 {
		t.Fatalf("got (%02x,%02x,%02x), want (00,cd,12)", r, g, b)
	}
	if !strings.Contains(conn.written.String(), "]4;6;?") {
		t.Fatalf("written query %q does not ask for slot 6", conn.written.String())
	}
}

func TestPrewarmCachesAndQueryIsCacheOnly(t *testing.T) {
	clearANSICache(42)
	defer clearANSICache(42)

	dials := 0
	oldDial := openOSC4TTY
	openOSC4TTY = func() (io.ReadWriter, error) {
		dials++
		return &fakeTTY{resp: []byte("\x1b]4;42;rgb:ffff/0000/8080\x07")}, nil
	}
	defer func() { openOSC4TTY = oldDial }()

	PrewarmANSIColors([]int{42})
	r, g, b, ok := queryANSIColor(42)
	if !ok || r != 0xff || g != 0x00 || b != 0x80 {
		t.Fatalf("after prewarm got (%02x,%02x,%02x,%v), want (ff,00,80,true)", r, g, b, ok)
	}
	// the render path must never open the tty again: querying is cache-only
	_, _, _, _ = queryANSIColor(42)
	if dials != 1 {
		t.Fatalf("tty opened %d times, want exactly 1 (prewarm only)", dials)
	}
}

func TestParseOSC4ThreeDigitChannels(t *testing.T) {
	// 3-digit hex channels are 12-bit values and must be scaled to 8-bit,
	// not truncated to their low byte.
	r, g, b, ok := parseOSC4("\x1b]4;6;rgb:fff/800/000\x07")
	if !ok || r != 255 || g != 127 || b != 0 {
		t.Fatalf("parseOSC4 3-digit got (%d,%d,%d,%v), want (255,127,0,true)", r, g, b, ok)
	}
}

func TestQueryANSIColorMiss(t *testing.T) {
	clearANSICache(43)
	if _, _, _, ok := queryANSIColor(43); ok {
		t.Fatal("cache miss reported ok, render path would do I/O or lie")
	}
}

// flakyConn returns EAGAIN a couple of times then delivers the response,
// like a real terminal whose reply takes a few ms to show up.
type flakyConn struct {
	resp    []byte
	reads   int
	written bytes.Buffer
}

func (f *flakyConn) Write(p []byte) (int, error) { return f.written.Write(p) }

func (f *flakyConn) Read(p []byte) (int, error) {
	f.reads++
	if f.reads <= 2 {
		return 0, syscall.EAGAIN
	}
	n := copy(p, f.resp)
	f.resp = f.resp[n:]
	return n, nil
}

func TestQueryOSC4PollWaitsForResponse(t *testing.T) {
	conn := &flakyConn{resp: []byte("\x1b]4;6;rgb:00ab/cdef/1234\x07")}
	r, g, b, ok := queryOSC4Poll(conn, 6, time.Second)
	if !ok || r != 0x00 || g != 0xcd || b != 0x12 {
		t.Fatalf("poll got (%02x,%02x,%02x,%v), want (00,cd,12,true)", r, g, b, ok)
	}
}

func TestQueryOSC4PollTimesOutCleanly(t *testing.T) {
	conn := &flakyConn{}
	start := time.Now()
	_, _, _, ok := queryOSC4Poll(conn, 6, 120*time.Millisecond)
	if ok {
		t.Fatal("silent terminal reported ok")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("poll took %v, deadline was 120ms", elapsed)
	}
}
