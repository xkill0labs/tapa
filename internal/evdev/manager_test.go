package evdev

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestStopWaitsForSlowReader(t *testing.T) {
	m := NewManager(make(chan time.Time, 1), make(chan error, 1))
	ctx, cancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.cancel = cancel
	m.current = "all"
	m.mu.Unlock()

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		<-ctx.Done()
		time.Sleep(200 * time.Millisecond) // slow exit: a 50ms timeout would abandon this
	}()

	start := time.Now()
	m.stop()
	if elapsed := time.Since(start); elapsed < 150*time.Millisecond {
		t.Fatalf("stop returned after %v while a reader was still exiting", elapsed)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil || m.files != nil || m.paths != nil || m.current != "" {
		t.Fatalf("stop left stale state: cancel=%v files=%v paths=%v current=%q", m.cancel, m.files, m.paths, m.current)
	}
}

func TestStopIdempotent(t *testing.T) {
	m := NewManager(make(chan time.Time, 1), make(chan error, 1))
	m.stop()
	m.stop() // second stop: nothing to cancel, wait group already drained
	m.Close()
	m.Close()
}

func TestReadShutdownWhileBlockedOnFile(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	defer func() { _ = r.Close() }()

	ch := make(chan time.Time, 1)
	errs := make(chan error, 1)
	done := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		Read("pipe", r, ch, done, errs)
		close(returned)
	}()
	time.Sleep(120 * time.Millisecond) // let it block inside Read
	close(done)
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("file reader did not return after done closed (deadline poll broken)")
	}
	if len(errs) != 0 {
		t.Fatalf("clean shutdown reported an error: %v", <-errs)
	}
}
