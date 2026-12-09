// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestChildCommand checks the command of RunChild: the time that is left
// before the deadline is its -test.timeout, no deadline gives no timeout,
// and its wait delay is childWaitDelay, so that RunChild does not wait for
// a process that holds the output of the child.
func TestChildCommand(t *testing.T) {
	t.Parallel()

	deadline := time.Now().Add(time.Hour)
	cmd := childCommand(t.Context(), deadline, "^TestX$", "ENV", "v")

	if cmd.WaitDelay != childWaitDelay {
		t.Errorf("WaitDelay = %v, want %v", cmd.WaitDelay, childWaitDelay)
	}

	i := slices.IndexFunc(cmd.Args, func(a string) bool { return strings.HasPrefix(a, "-test.timeout=") })
	if i < 0 {
		t.Fatalf("no -test.timeout in %v", cmd.Args)
	}

	got, err := time.ParseDuration(strings.TrimPrefix(cmd.Args[i], "-test.timeout="))
	if err != nil || got <= 0 || got > time.Hour {
		t.Errorf("%s: want a duration above 0 and at most an hour (%v)", cmd.Args[i], err)
	}

	if !slices.Contains(cmd.Args, "-test.run=^TestX$") {
		t.Errorf("no -test.run in %v", cmd.Args)
	}

	none := childCommand(t.Context(), time.Time{}, "^TestX$", "ENV", "v")
	if slices.ContainsFunc(none.Args, func(a string) bool { return strings.HasPrefix(a, "-test.timeout=") }) {
		t.Errorf("a test with no deadline gave -test.timeout: %v", none.Args)
	}
}

// TestChildFailed checks the rule of RequireChildFails: a child fails the
// test only when it did not pass, its output has the FAIL line of the test
// and the wanted message, and it did not panic.
func TestChildFailed(t *testing.T) {
	t.Parallel()

	const (
		name = "TestX/sub"
		want = "wrong value"
		fail = "--- FAIL: TestX/sub (0.00s)\n    x_test.go:1: wrong value\nFAIL\n"
	)

	tests := []struct {
		name   string
		out    string
		passed bool
		want   bool
	}{
		{name: "fails", out: fail, want: true},
		{name: "passed", out: fail, passed: true},
		{name: "other-test", out: strings.ReplaceAll(fail, name, "TestX/other")},
		{name: "other-message", out: strings.ReplaceAll(fail, want, "other")},
		{name: "panic", out: fail + "panic: boom\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := childFailed(tt.out, tt.passed, name, want); got != tt.want {
				t.Errorf("childFailed(%q, %v) = %v, want %v", tt.out, tt.passed, got, tt.want)
			}
		})
	}
}
