package evdev

import (
	"context"
	"os"
	"slices"
	"sort"
	"sync"
	"time"
)

// Manager owns the lifecycle of evdev keyboard reader goroutines and file descriptors.
// Switching devices or shutting down cancels the active generation, closes its fds,
// and waits for all readers to exit before starting the next generation.
type Manager struct {
	mu      sync.Mutex
	opMu    sync.Mutex
	hits    chan<- time.Time
	errs    chan<- error
	cancel  context.CancelFunc
	files   []*os.File
	paths   []string
	wg      sync.WaitGroup
	current string
	// openFn opens devices for a selection; nil means Open. tests swap in
	// pipe-backed fakes so switching can be stress-tested without hardware.
	openFn func(path string) ([]*os.File, []string, []error, error)
}

// NewManager creates an input manager that sends key-press timestamps to hits
// and non-fatal read errors to errs.
func NewManager(hits chan<- time.Time, errs chan<- error) *Manager {
	return &Manager{hits: hits, errs: errs}
}

// Switch stops any active readers and starts reading from selection.
// An empty selection or "all" opens all detected usable keyboards.
// Otherwise selection is matched against device Name, Path, or RealPath.
// Switch, Sync, and Close are serialized on opMu: bubbletea runs commands
// concurrently, and two overlapping stop/open generations would leak or
// double-start readers.
func (m *Manager) Switch(selection string) (warnings []error, err error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	return m.switchLocked(selection)
}

func (m *Manager) switchLocked(selection string) (warnings []error, err error) {
	m.stop()

	open := m.openFn
	if open == nil {
		open = Open
	}
	var files []*os.File
	var opened []string
	if selection == "" || selection == "all" {
		files, opened, warnings, err = open("")
	} else {
		path := resolveSelection(selection)
		files, opened, warnings, err = open(path)
	}
	if err != nil {
		return warnings, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.cancel = cancel
	m.files = files
	m.paths = append([]string(nil), opened...)
	sort.Strings(m.paths)
	m.current = selection
	for i, f := range files {
		m.wg.Add(1)
		go func(name string, file *os.File) {
			defer m.wg.Done()
			Read(name, file, m.hits, ctx.Done(), m.errs)
		}(opened[i], f)
	}
	m.mu.Unlock()
	return warnings, nil
}

// Close stops all active readers, closes all file descriptors, and waits for exit.
func (m *Manager) Close() {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.stop()
}

func (m *Manager) stop() {
	m.mu.Lock()
	cancel := m.cancel
	files := m.files
	m.cancel = nil
	m.files = nil
	m.paths = nil
	m.current = ""
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	// wait without an arbitrary timeout, and close only after readers
	// exit: every reader polls its context at <=50ms cadence (nonblocking
	// raw reads on device files, see Read) and selects on done when
	// sending, so cancel alone guarantees exit within one poll interval.
	// closing first would not unblock a syscall read anyway, and closing
	// early risks fd reuse: a still-polling reader could read from the
	// next generation's device if the kernel hands out the same number.
	// returning early would report a completed shutdown while a
	// goroutine is still alive and could deliver stale events into the
	// next generation.
	<-done
	for _, f := range files {
		_ = f.Close()
	}
}

// Sync checks if the detected keyboard set changed and switches if needed.
// If the selected keyboard is currently disconnected, it falls back to all
// detected keyboards so typing keeps working, and switches back on reconnect.
func (m *Manager) Sync(selection string) (changed bool, err error) {
	m.opMu.Lock()
	defer m.opMu.Unlock()

	effective := selection
	var want []string
	if effective == "" || effective == "all" {
		want, err = FindKeyboards()
		if err != nil {
			want = nil
		}
	} else {
		p := resolveSelection(effective)
		if p != "" {
			want = []string{p}
		} else {
			effective = ""
			want, err = FindKeyboards()
			if err != nil {
				want = nil
			}
		}
	}
	sort.Strings(want)

	m.mu.Lock()
	same := slices.Equal(m.paths, want)
	m.mu.Unlock()
	if same {
		return false, nil
	}
	_, err = m.switchLocked(effective)
	return true, err
}
func resolveSelection(selection string) string {
	for _, d := range ListDevices() {
		if !d.Usable {
			continue
		}
		if d.Name == selection || d.Path == selection || d.RealPath == selection {
			return d.Path
		}
	}
	return selection
}
