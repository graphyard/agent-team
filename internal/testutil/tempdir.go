// Copyright 2027 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"path/filepath"
	"testing"
)

// TempDir returns a new temporary folder of tb with no link in its path. TMPDIR
// can be a link, as on macOS, and git and the code under test give a path with
// its links resolved. It fails tb on an error.
func TempDir(tb testing.TB) string {
	tb.Helper()

	dir, err := filepath.EvalSymlinks(tb.TempDir())
	if err != nil {
		tb.Fatalf(failFormat, err)
	}

	return dir
}
