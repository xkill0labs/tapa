package main

import (
	"strings"
	"testing"
)

func TestValidateArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		demo    bool
		device  string
		wantErr string
	}{
		{"no args", nil, false, "", ""},
		{"demo only", nil, true, "", ""},
		{"device only", nil, false, "/dev/input/event3", ""},
		{"minimal combo is fine", nil, true, "", ""},
		{"positional arg rejected", []string{"hello"}, false, "", "unexpected arguments: hello"},
		{"several positional args rejected", []string{"a", "b"}, false, "", "unexpected arguments: a b"},
		{"demo plus device rejected", nil, true, "/dev/input/event3", "--demo and --device"},
		{"positional wins first", []string{"x"}, true, "/dev/input/event0", "unexpected arguments"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateArgs(tc.args, tc.demo, tc.device)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("validateArgs() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("validateArgs() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}
