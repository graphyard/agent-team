// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil //nolint:testpackage // The tests cover the unexported leakedSince.

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// The tests do not call t.Parallel: goroutines of parallel tests would look
// like leaks. synctest gives each test its own bubble and fake clock.

func TestLeakedSince_DetectsLeak(t *testing.T) { //nolint:paralleltest // See the comment above.
	synctest.Test(t, func(t *testing.T) {
		baseline := goroutineIDs()
		done := make(chan struct{})

		go func() { <-done }()

		leaked := leakedSince(baseline, 100*time.Millisecond)

		close(done)

		if len(leaked) != 1 {
			t.Fatalf("leakedSince() returned %d stacks, want 1:\n%s", len(leaked), strings.Join(leaked, "\n\n"))
		}

		if !strings.Contains(leaked[0], "TestLeakedSince_DetectsLeak") {
			t.Errorf("leaked stack does not name the test function:\n%s", leaked[0])
		}
	})
}

func TestLeakedSince_Clean(t *testing.T) { //nolint:paralleltest // See the comment above.
	synctest.Test(t, func(t *testing.T) {
		baseline := goroutineIDs()

		leaked := leakedSince(baseline, 100*time.Millisecond)
		if len(leaked) != 0 {
			t.Errorf("leakedSince() = %d stacks, want none:\n%s", len(leaked), strings.Join(leaked, "\n\n"))
		}
	})
}

func TestLeakedSince_WaitsForGrace(t *testing.T) { //nolint:paralleltest // See the comment above.
	synctest.Test(t, func(t *testing.T) {
		baseline := goroutineIDs()

		go func() { time.Sleep(50 * time.Millisecond) }()

		leaked := leakedSince(baseline, 500*time.Millisecond)
		if len(leaked) != 0 {
			t.Errorf("leakedSince() = %d stacks, want none:\n%s", len(leaked), strings.Join(leaked, "\n\n"))
		}
	})
}

// TestLeakedSince_SameFunctionAsExisting checks that a new goroutine leaks even
// if a goroutine that existed before the baseline is blocked in the same
// function.
func TestLeakedSince_SameFunctionAsExisting(t *testing.T) { //nolint:paralleltest // See the comment above.
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})

		go blockUntil(done)

		synctest.Wait()

		baseline := goroutineIDs()

		go blockUntil(done)

		leaked := leakedSince(baseline, 100*time.Millisecond)

		close(done)

		if len(leaked) != 1 {
			t.Fatalf("leakedSince() returned %d stacks, want 1:\n%s", len(leaked), strings.Join(leaked, "\n\n"))
		}
	})
}

func blockUntil(done <-chan struct{}) { <-done }

// TestExitCode and TestTopFunctionAndIgnored start no goroutine, so they run
// in parallel.
func TestExitCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code   int
		leaked []string
		want   int
	}{
		{code: 0, want: 0},
		{code: 2, want: 2},
		{code: 0, leaked: []string{"stack"}, want: 1},
		{code: 2, leaked: []string{"stack"}, want: 1},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.code, len(tt.leaked)), func(t *testing.T) {
			t.Parallel()

			if got := exitCode(tt.code, tt.leaked); got != tt.want {
				t.Errorf("exitCode(%d, %v) = %d, want %d", tt.code, tt.leaked, got, tt.want)
			}
		})
	}
}

func TestTopFunctionAndIgnored(t *testing.T) {
	t.Parallel()

	tests := []struct {
		top     string
		want    string
		ignored bool
	}{
		{top: "main.worker(0xc000012345, 0x1)", want: "main.worker"},
		{top: "testing.tRunner(0xc000102000, 0x5d1f60)", want: "testing.tRunner", ignored: true},
		{top: "testing/synctest.Run(...)", want: "testing/synctest.Run", ignored: true},
		{top: "runtime.gopark(0x0?)", want: "runtime.gopark", ignored: true},
		{top: "runtime/pprof.profileWriter(0x0)", want: "runtime/pprof.profileWriter", ignored: true},
		{top: "os/signal.loop()", want: "os/signal.loop", ignored: true},
		{top: "mytesting.helper()", want: "mytesting.helper"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			stack := "goroutine 7 [chan receive]:\n" + tt.top + "\n\t/src/x.go:1 +0x1"

			got := topFunction(stack)
			if got != tt.want || ignored(got) != tt.ignored {
				t.Errorf("topFunction = %q, ignored %v, want %q, %v", got, ignored(got), tt.want, tt.ignored)
			}
		})
	}
}
