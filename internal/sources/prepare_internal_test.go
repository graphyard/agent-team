// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPlaceLostRace gives place a target that another call placed first: the
// rename fails and place succeeds.
func TestPlaceLostRace(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	target := filepath.Join(parent, "dir")
	tmp := filepath.Join(parent, tempPrefix+"mine")

	for _, d := range []string{filepath.Join(target, "a"), filepath.Join(tmp, "b")} {
		err := os.MkdirAll(d, 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}

	err := place(tmp, target)
	if err != nil {
		t.Fatalf("lost race: %v", err)
	}

	_, err = os.Stat(filepath.Join(target, "a"))
	if err != nil {
		t.Errorf("first folder replaced: %v", err)
	}

	err = place(filepath.Join(parent, "missing"), filepath.Join(parent, "other"))
	if err == nil {
		t.Error("rename of a missing folder: no error")
	}
}

// TestFileErrors gives the file helpers paths that the system refuses.
func TestFileErrors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "file")

	err := os.WriteFile(file, nil, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	empty := func() io.Reader { return strings.NewReader("") } // one reader per case
	fail := func(string) error { return errFill }

	cases := map[string]func() error{
		"build below a file":       func() error { return build(filepath.Join(file, "x"), nil) },
		"setModes of nothing":      func() error { return setModes(filepath.Join(dir, "missing")) },
		"writeFile below a file":   func() error { return writeFile(filepath.Join(file, "x"), empty(), 0) },
		"writeFile onto a folder":  func() error { return writeFile(dir, empty(), 0) },
		"build with a failed fill": func() error { return build(filepath.Join(dir, "t"), fail) },
	}

	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if call() == nil {
				t.Error("no error")
			}
		})
	}
}

var errFill = errors.New("fill failed")
