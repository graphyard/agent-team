// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestTestdata checks the path of testdata, and of a file in a folder of it.
func TestTestdata(t *testing.T) {
	t.Parallel()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := testutil.Testdata(t), filepath.Join(dir, "testdata"); got != want {
		t.Errorf("Testdata() = %q, want %q", got, want)
	}
	if got, want := testutil.Testdata(t, "a", "b"), filepath.Join(dir, "testdata", "a", "b"); got != want {
		t.Errorf("Testdata(a, b) = %q, want %q", got, want)
	}
}
