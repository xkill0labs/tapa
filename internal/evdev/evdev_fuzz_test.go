package evdev

import "testing"

func FuzzParseEvent(f *testing.F) {
	f.Add(make([]byte, EventSize))
	f.Add([]byte{1, 2, 3})
	f.Fuzz(func(t *testing.T, data []byte) {
		_ = ParseEvent(data)
	})
}
