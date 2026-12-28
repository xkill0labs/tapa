package evdev

import (
	"bytes"
	"encoding/binary"
	"errors"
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
		err:    errors.New("eof"),
	}
	ch := make(chan time.Time, 4)
	done := make(chan struct{})
	defer close(done)

	Read(r, ch, done)
	if len(ch) != 1 {
		t.Fatalf("got %d hits, want 1", len(ch))
	}
}

func TestReadQueueSaturation(t *testing.T) {
	var buf bytes.Buffer
	for i := 0; i < 10; i++ {
		buf.Write(makeEvent(1, uint16(i), 1))
	}
	ch := make(chan time.Time, 2)
	done := make(chan struct{})
	defer close(done)

	Read(&buf, ch, done)
	if len(ch) != 2 {
		t.Fatalf("got %d hits in saturated buffer, want 2", len(ch))
	}
}
