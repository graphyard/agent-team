// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package testutil holds helpers for the tests of agent-team.
package testutil

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	leakGrace       = 2 * time.Second
	pollInterval    = 10 * time.Millisecond
	stackBufferSize = 64 << 10
	stackGrowth     = 2
)

// VerifyTestMain runs the tests of a package and then checks for leaked
// goroutines. A goroutine has leaked if it did not exist before the tests and
// it still runs after a grace period of 2 seconds. Goroutines whose top
// function is in the testing or runtime packages do not count. VerifyTestMain
// writes the stacks of leaked goroutines to stderr and returns 1 if there are
// any. Otherwise, it returns the result of m.Run.
//
// Call it from TestMain in each package that starts goroutines:
//
//	func TestMain(m *testing.M) {
//		os.Exit(testutil.VerifyTestMain(m))
//	}
func VerifyTestMain(m *testing.M) int {
	baseline := goroutineIDs()
	code := m.Run()

	leaked := leakedSince(baseline, leakGrace)
	if len(leaked) > 0 {
		fmt.Fprintf(os.Stderr, "testutil: %d leaked goroutines:\n\n%s\n", len(leaked), strings.Join(leaked, "\n\n"))
	}

	return exitCode(code, leaked)
}

// exitCode returns 1 if a goroutine leaked, and otherwise code, the result of
// the tests.
func exitCode(code int, leaked []string) int {
	if len(leaked) > 0 {
		return 1
	}

	return code
}

// leakedSince returns the stacks of the goroutines whose ID is not in baseline.
// It polls until no such goroutine remains or grace has passed.
func leakedSince(baseline map[string]bool, grace time.Duration) []string {
	deadline := time.Now().Add(grace)

	for {
		leaked := newGoroutines(baseline)
		if len(leaked) == 0 || !time.Now().Before(deadline) {
			return leaked
		}

		time.Sleep(pollInterval)
	}
}

// goroutineIDs returns the IDs of all goroutines that run now. The runtime
// never reuses a goroutine ID, so an ID identifies one goroutine.
func goroutineIDs() map[string]bool {
	stacks := goroutineStacks()

	ids := make(map[string]bool, len(stacks))
	for _, stack := range stacks {
		ids[goroutineID(stack)] = true
	}

	return ids
}

func newGoroutines(baseline map[string]bool) []string {
	var leaked []string

	for _, stack := range goroutineStacks() {
		if !baseline[goroutineID(stack)] && !ignored(topFunction(stack)) {
			leaked = append(leaked, stack)
		}
	}

	return leaked
}

// goroutineStacks returns one stack trace for each goroutine.
func goroutineStacks() []string {
	buf := make([]byte, stackBufferSize)

	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return strings.Split(string(buf[:n]), "\n\n")
		}

		buf = make([]byte, stackGrowth*len(buf))
	}
}

// goroutineID returns the ID from the "goroutine N [state]:" header line of a
// goroutine stack.
func goroutineID(stack string) string {
	rest, _ := strings.CutPrefix(stack, "goroutine ")
	id, _, _ := strings.Cut(rest, " [")

	return id
}

// topFunction returns the name of the first function in a goroutine stack,
// without its arguments. The first line of the stack is the goroutine header.
func topFunction(stack string) string {
	_, frames, _ := strings.Cut(stack, "\n")
	function, _, _ := strings.Cut(frames, "\n")

	if i := strings.LastIndex(function, "("); i > 0 {
		function = function[:i]
	}

	return function
}

// ignored reports whether function belongs to the testing or runtime
// packages, or to os/signal, whose handler the fuzzing engine starts.
func ignored(function string) bool {
	for _, prefix := range []string{"testing.", "testing/", "runtime.", "runtime/", "os/signal."} {
		if strings.HasPrefix(function, prefix) {
			return true
		}
	}

	return false
}
