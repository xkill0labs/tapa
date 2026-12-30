package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/xkill0labs/tapa/internal/rhythm"
)

func TestKeyboardPopupNavigationAndCancel(t *testing.T) {
	m := model{
		r:         rhythm.New(20),
		w:         40,
		h:         12,
		kbdOpen:   true,
		kbdItems:  []string{"all keyboards", "AT Translated Set 2 keyboard", "USB Keyboard"},
		kbdCursor: 0,
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(model)
	if m.kbdCursor != 1 {
		t.Fatalf("after down: cursor = %d, want 1", m.kbdCursor)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = next.(model)
	if m.kbdCursor != 2 {
		t.Fatalf("after j: cursor = %d, want 2", m.kbdCursor)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	m = next.(model)
	if m.kbdCursor != 1 {
		t.Fatalf("after k: cursor = %d, want 1", m.kbdCursor)
	}

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = next.(model)
	if m.kbdOpen {
		t.Fatal("expected popup to close on esc")
	}

	out := renderKeyboardPopup(m.kbdItems, m.kbdCursor, 0, 6, 40, 12)
	if !strings.Contains(out, "all keyboards") {
		t.Fatal("expected popup to render keyboard names")
	}
	// tiny terminal should not panic
	_ = renderKeyboardPopup(m.kbdItems, 0, 0, 6, 4, 2)
}
