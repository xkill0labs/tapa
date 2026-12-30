package evdev

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func makeEvent(evType, evCode uint16, evVal uint32) []byte {
	buf := make([]byte, EventSize)
	binary.LittleEndian.PutUint16(buf[16:18], evType)
	binary.LittleEndian.PutUint16(buf[18:20], evCode)
	binary.LittleEndian.PutUint32(buf[20:24], evVal)
	return buf
}

func presses(n int) *bytes.Buffer {
	var buf bytes.Buffer
	for i := 0; i < n; i++ {
		buf.Write(makeEvent(1, uint16(i), 1))
	}
	return &buf
}

func TestParseEvent(t *testing.T) {
	tests := []struct {
		name string
		buf  []byte
		want bool
	}{
		{"key press", makeEvent(1, 30, 1), true},
		{"key release", makeEvent(1, 30, 0), false},
		{"key repeat", makeEvent(1, 30, 2), false},
		{"non-key event", makeEvent(2, 0, 1), false},
		{"short record", make([]byte, 12), false},
		{"empty record", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseEvent(tc.buf); got != tc.want {
				t.Fatalf("ParseEvent() = %v, want %v", got, tc.want)
			}
		})
	}
}

type chunkReader struct {
	chunks [][]byte
	idx    int
	err    error
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if c.idx >= len(c.chunks) {
		return 0, c.err
	}
	n := copy(p, c.chunks[c.idx])
	c.chunks[c.idx] = c.chunks[c.idx][n:]
	if len(c.chunks[c.idx]) == 0 {
		c.idx++
	}
	return n, nil
}

func TestReadPartialAndEOF(t *testing.T) {
	ev := makeEvent(1, 30, 1)
	rel := makeEvent(1, 30, 0)
	r := &chunkReader{
		chunks: [][]byte{ev[:10], ev[10:], rel},
		err:    io.EOF,
	}
	ch := make(chan time.Time, 4)
	errs := make(chan error, 1)
	done := make(chan struct{})
	defer close(done)

	Read("testdev", r, ch, done, errs)
	if len(ch) != 1 {
		t.Fatalf("got %d hits, want 1", len(ch))
	}
	if len(errs) != 1 {
		t.Fatalf("got %d reported errors, want 1", len(errs))
	}
}

func TestReadBlocksWhenFullThenDeliversEverything(t *testing.T) {
	ch := make(chan time.Time, 1)
	errs := make(chan error, 4)
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		Read("testdev", presses(3), ch, done, errs)
		close(returned)
	}()

	// reader should fill the 1-slot buffer then block, not drop the rest
	deadline := time.Now().Add(2 * time.Second)
	for len(ch) != 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	select {
	case <-returned:
		t.Fatal("reader returned while the channel was full, events may have been lost")
	default:
	}

	got := 0
	for got < 3 {
		select {
		case <-ch:
			got++
		case <-time.After(2 * time.Second):
			t.Fatalf("only delivered %d of 3 queued hits", got)
		}
	}
	close(done)
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("reader did not return after draining + done")
	}
}

func TestReadReportsErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"disconnect", io.EOF, "disconnected"},
		{"generic failure", errors.New("boom"), "read failed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := &chunkReader{err: tc.err}
			ch := make(chan time.Time, 1)
			errs := make(chan error, 1)
			done := make(chan struct{})
			defer close(done)

			Read("kbd0", r, ch, done, errs)
			if len(errs) != 1 {
				t.Fatalf("got %d reported errors, want 1", len(errs))
			}
			msg := (<-errs).Error()
			if !strings.Contains(msg, "kbd0") || !strings.Contains(msg, tc.want) {
				t.Fatalf("error %q does not mention device and %q", msg, tc.want)
			}
		})
	}
}

func TestReadShutdownWhileBlocked(t *testing.T) {
	ch := make(chan time.Time, 1)
	errs := make(chan error, 1)
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		Read("testdev", presses(10), ch, done, errs)
		close(returned)
	}()
	time.Sleep(150 * time.Millisecond) // let it fill the buffer and block on send
	close(done)
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("reader stayed blocked after done was closed")
	}
}

func setBit(bits []byte, code int) {
	bits[code/8] |= 1 << (uint(code) % 8)
}

func TestLooksLikeKeyboard(t *testing.T) {
	withKeys := func(codes ...int) []byte {
		bits := make([]byte, keyMax/8+1)
		for _, c := range codes {
			setBit(bits, c)
		}
		return bits
	}
	tests := []struct {
		name string
		bits []byte
		want bool
	}{
		{"a and enter", withKeys(keyA, keyEnter), true},
		{"a and enter and esc", withKeys(keyA, keyEnter, keyEsc, keySpace), true},
		{"enter only", withKeys(keyEnter), false},
		{"a only", withKeys(keyA), false},
		{"space and esc only", withKeys(keySpace, keyEsc), false},
		{"mouse buttons", withKeys(0x110, 0x111, 0x112), false},
		{"empty", make([]byte, keyMax/8+1), false},
		{"nil", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := looksLikeKeyboard(tc.bits); got != tc.want {
				t.Fatalf("looksLikeKeyboard() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFilterKeyboards(t *testing.T) {
	capable := func(p string) (bool, error) {
		switch p {
		case "/dev/input/event0":
			return true, nil
		case "/dev/input/event1":
			return false, nil // e.g. a mouse that calls itself a keyboard
		case "/dev/input/event2":
			return false, errors.New("permission denied")
		case "/dev/input/event3":
			return true, nil
		}
		return false, nil
	}
	paths := []string{"/dev/input/event0", "/dev/input/event1", "/dev/input/event2", "/dev/input/event3"}
	kept, errs := filterKeyboards(paths, capable)
	if len(kept) != 2 || kept[0] != "/dev/input/event0" || kept[1] != "/dev/input/event3" {
		t.Fatalf("kept = %v, want [event0 event3]", kept)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "event2") {
		t.Fatalf("errs = %v, want one error naming event2", errs)
	}
}

type readStep struct {
	data []byte
	err  error
}

type stepReader struct {
	steps []readStep
	idx   int
	off   int
}

func (s *stepReader) Read(p []byte) (int, error) {
	if s.idx >= len(s.steps) {
		return 0, io.EOF
	}
	st := s.steps[s.idx]
	if st.data == nil {
		s.idx++
		return 0, st.err
	}
	n := copy(p, st.data[s.off:])
	s.off += n
	if s.off >= len(st.data) {
		s.idx++
		s.off = 0
	}
	return n, nil
}

func TestReadPartialAcrossEINTR(t *testing.T) {
	ev := makeEvent(1, 30, 1)
	r := &stepReader{steps: []readStep{
		{data: ev[:10]},
		{err: syscall.EINTR},
		{err: syscall.EINTR},
		{data: ev[10:]},
	}}
	ch := make(chan time.Time, 2)
	errs := make(chan error, 2)
	done := make(chan struct{})
	defer close(done)

	Read("kbd", r, ch, done, errs)
	if len(ch) != 1 {
		t.Fatalf("got %d hits, want 1 (partial record across EINTRs must stay aligned)", len(ch))
	}
}

func TestReadSynDroppedResync(t *testing.T) {
	r := &stepReader{steps: []readStep{
		{data: makeEvent(1, 30, 1)}, // press before the drop: counts
		{data: makeEvent(0, 3, 0)},  // SYN_DROPPED
		{data: makeEvent(1, 31, 1)}, // press while desynced: ignored
		{data: makeEvent(0, 0, 0)},  // SYN_REPORT: resync
		{data: makeEvent(1, 32, 1)}, // press after resync: counts
	}}
	ch := make(chan time.Time, 4)
	errs := make(chan error, 4)
	done := make(chan struct{})
	defer close(done)

	Read("kbd", r, ch, done, errs)
	if len(ch) != 2 {
		t.Fatalf("got %d hits, want 2 (desynced press must be ignored)", len(ch))
	}
	if len(errs) == 0 || !strings.Contains((<-errs).Error(), "SYN_DROPPED") {
		t.Fatalf("expected a SYN_DROPPED report, errs=%v", errs)
	}
}

func TestReadSynDroppedErrorIsSentinel(t *testing.T) {
	r := &stepReader{steps: []readStep{
		{data: makeEvent(0, 3, 0)}, // SYN_DROPPED
	}}
	ch := make(chan time.Time, 4)
	errs := make(chan error, 4)
	done := make(chan struct{})
	defer close(done)

	Read("kbd", r, ch, done, errs)
	if len(errs) == 0 {
		t.Fatal("expected a SYN_DROPPED report, got none")
	}
	err := <-errs
	if !errors.Is(err, ErrDropped) {
		t.Fatalf("SYN_DROPPED error %v does not wrap ErrDropped", err)
	}
}

type blockingPartialReader struct {
	first    []byte
	released chan struct{}
	served   bool
}

func (b *blockingPartialReader) Read(p []byte) (int, error) {
	if !b.served {
		b.served = true
		return copy(p, b.first), nil
	}
	<-b.released
	return 0, io.EOF
}

func TestReadShutdownDuringPartialRead(t *testing.T) {
	ch := make(chan time.Time, 1)
	errs := make(chan error, 1)
	done := make(chan struct{})
	rel := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		Read("kbd", &blockingPartialReader{first: makeEvent(1, 30, 1)[:5], released: rel}, ch, done, errs)
		close(returned)
	}()
	time.Sleep(100 * time.Millisecond) // let the partial record land
	close(done)
	close(rel)
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("reader did not return after shutdown during a partial read")
	}
	if len(ch) != 0 || len(errs) != 0 {
		t.Fatalf("shutdown mid-record delivered hits=%d errs=%d, want both 0", len(ch), len(errs))
	}
}

type emptyReader struct{}

func (emptyReader) Read(p []byte) (int, error) { return 0, nil }

func TestReadGivesUpOnEmptyReads(t *testing.T) {
	ch := make(chan time.Time, 1)
	errs := make(chan error, 1)
	done := make(chan struct{})
	defer close(done)
	returned := make(chan struct{})
	go func() {
		Read("kbd", emptyReader{}, ch, done, errs)
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("reader spun forever on (0, nil) reads")
	}
	if len(errs) != 1 || !strings.Contains((<-errs).Error(), "no data") {
		t.Fatalf("expected one no-data report, errs=%v", errs)
	}
}

// TestManagerConcurrentOps hammers Switch/Sync from several goroutines at
// once, the way concurrent bubbletea commands can. The point is the race
// detector and freedom from deadlock/panic; on machines without usable
// keyboards every call simply takes the error path, which still exercises
// the serialized stop/open generations.
func TestManagerConcurrentOps(t *testing.T) {
	hits := make(chan time.Time, 256)
	errs := make(chan error, 256)
	mgr := NewManager(hits, errs)
	defer mgr.Close()

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				_, _ = mgr.Switch("")
				_, _ = mgr.Sync("")
				_, _ = mgr.Sync("all")
			}
		}()
	}
	wg.Wait()
}

func TestReadHighNumberedFD(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	// move the read end past select()'s FD_SETSIZE ceiling (1024): the old
	// select-based reader panicked indexing its FdSet here, poll(2) does not care
	if err := syscall.Dup3(int(r.Fd()), 2000, 0); err != nil {
		t.Skipf("dup3 to fd 2000 unavailable: %v", err)
	}
	hiFile := os.NewFile(uintptr(2000), "pipe-hi")
	_ = r.Close()
	defer func() { _ = hiFile.Close() }()

	ch := make(chan time.Time, 2)
	errs := make(chan error, 2)
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		Read("hi", hiFile, ch, done, errs)
		close(returned)
	}()

	if _, err := w.Write(makeEvent(1, 30, 1)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("no hit delivered on high-numbered fd")
	}

	close(done)
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("reader on high-numbered fd did not shut down")
	}
}
