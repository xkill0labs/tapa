package evdev

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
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
