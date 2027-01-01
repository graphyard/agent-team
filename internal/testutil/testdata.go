// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"path/filepath"
	"testing"
)

// Testdata returns the absolute path of the file or folder elem of the folder
// testdata of the package under test. With no elem, it is testdata itself. It
// does not check that the path exists.
//
// A program that a test runs is a committed file there, not one that the test
// writes: a process that a parallel test starts can still hold a new program
// open for writing, and on Linux its run then fails with ETXTBSY. Run a script
// whose text depends on the test with sh <file>, which only reads it.
func Testdata(tb testing.TB, elem ...string) string {
	tb.Helper()

	path, err := filepath.Abs(filepath.Join(append([]string{"testdata"}, elem...)...))
	if err != nil {
		tb.Fatalf(failFormat, err)
	}

	return path
}
