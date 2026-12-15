// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"sync/atomic"
	"testing"
)

// CountCases returns the function that a case calls after it compared its
// result. When the test ends, after its parallel subtests, it fails tb unless
// the function was called want times. The function is safe for concurrent use.
func CountCases(tb testing.TB, want int32) func() {
	tb.Helper()
	var compared atomic.Int32
	// Cleanup runs after the parallel subtests end.
	tb.Cleanup(func() {
		if got := compared.Load(); got != want {
			tb.Errorf("compared %d cases, want %d", got, want)
		}
	})
	return func() { compared.Add(1) }
}
