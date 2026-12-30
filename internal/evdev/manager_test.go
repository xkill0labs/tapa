package evdev

import (
	"context"
	"os"
	"runtime"
	"strings"
	"sync"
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

// fakeOpener hands out a fresh pipe per open call and remembers the write
// end per selection, standing in for a hot-swappable keyboard device.
type fakeOpener struct {
	mu      sync.Mutex
	writers map[string]*os.File
	readers []*os.File
}

func (f *fakeOpener) open(path string) ([]*os.File, []string, []error, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, nil, err
	}
	f.mu.Lock()
	if f.writers == nil {
		f.writers = map[string]*os.File{}
	}
	if old, ok := f.writers[path]; ok {
		_ = old.Close()
	}
	f.writers[path] = w
	f.readers = append(f.readers, r)
	f.mu.Unlock()
	return []*os.File{r}, []string{path}, nil, nil
}

func (f *fakeOpener) peekWriter(sel string) *os.File {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.writers[sel]
}

func (f *fakeOpener) write(t *testing.T, sel string) {
	t.Helper()
	f.mu.Lock()
	w := f.writers[sel]
	f.mu.Unlock()
	if w == nil {
		t.Fatalf("no fake writer for %q", sel)
	}
	if _, err := w.Write(makeEvent(1, 30, 1)); err != nil {
		t.Fatalf("write to fake %s: %v", sel, err)
	}
}

func (f *fakeOpener) closeWriter(sel string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if w := f.writers[sel]; w != nil {
		_ = w.Close()
		delete(f.writers, sel)
	}
}

func (f *fakeOpener) closeAll() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, w := range f.writers {
		_ = w.Close()
	}
	for _, r := range f.readers {
		_ = r.Close()
	}
}

func TestManagerSwitchStressAndReconnect(t *testing.T) {
	hits := make(chan time.Time, 64)
	errs := make(chan error, 64)
	fake := &fakeOpener{}
	mgr := NewManager(hits, errs)
	mgr.openFn = fake.open
	defer fake.closeAll()
	defer mgr.Close()

	expectHit := func(sel string) {
		t.Helper()
		select {
		case <-hits:
		case <-time.After(2 * time.Second):
			t.Fatalf("no hit from device %q", sel)
		}
	}
	expectNoHit := func(what string) {
		t.Helper()
		select {
		case <-hits:
			t.Fatalf("unexpected hit: %s", what)
		case <-time.After(250 * time.Millisecond):
		}
	}

	baseline := runtime.NumGoroutine()
	for cycle := 0; cycle < 8; cycle++ {
		if _, err := mgr.Switch("a"); err != nil {
			t.Fatalf("cycle %d switch a: %v", cycle, err)
		}
		fake.write(t, "a")
		expectHit("a")

		if _, err := mgr.Switch("b"); err != nil {
			t.Fatalf("cycle %d switch b: %v", cycle, err)
		}
		fake.write(t, "b")
		expectHit("b")

		// device a was deselected: its reader must be gone, so a press
		// on its pipe delivers nothing instead of leaking through. the
		// write itself may fail with EPIPE (reader fd closed) - that is
		// fine and is itself proof the reader is gone.
		if w := fake.peekWriter("a"); w != nil {
			_, _ = w.Write(makeEvent(1, 30, 1))
		}
		expectNoHit("stale device a delivered after switching to b")
	}

	// disconnect: close b's writer, the reader must report it
	fake.closeWriter("b")
	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "disconnected") {
			t.Fatalf("disconnect error = %v, want a disconnected report", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no disconnect report after writer close")
	}

	// reconnect: switching to b again hands out a fresh pipe and reads work
	if _, err := mgr.Switch("b"); err != nil {
		t.Fatalf("reconnect switch b: %v", err)
	}
	fake.write(t, "b")
	expectHit("b after reconnect")

	mgr.Close()
	// no goroutine leaks from ten generations of readers
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > baseline+3 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > baseline+3 {
		t.Fatalf("goroutine leak after stress: baseline %d, now %d", baseline, n)
	}
}
