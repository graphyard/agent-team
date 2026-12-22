// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestIgnoreCase checks that each alias opens its file or folder, also a
// file below a folder alias, and that a listing gives only the stored names.
// An alias that the disk finds already, as on a disk that ignores case, gets no
// link and stays in the listing.
func TestIgnoreCase(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "Dir/a.md", "a")
	list := testutil.IgnoreCase(t,
		filepath.Join(root, "Dir"), filepath.Join(root, "dir"), filepath.Join(root, "dir", "A.md"))

	paths := testutil.CountCases(t, 4)
	for _, p := range []string{"Dir/a.md", "dir/a.md", "Dir/A.md", "dir/A.md"} {
		paths()
		data, rerr := os.ReadFile(filepath.Join(root, p)) //nolint:gosec // a file of the test
		if rerr != nil || string(data) != "a" {
			t.Errorf("read %s: %q, %v", p, data, rerr)
		}
		info, lerr := os.Lstat(filepath.Join(root, p))
		if lerr != nil || !info.Mode().IsRegular() {
			t.Errorf("lstat %s: %v, %v; want a regular file", p, info, lerr)
		}
	}
	folders := testutil.CountCases(t, 3)
	for dir, want := range map[string]string{"": "Dir", "Dir": "a.md", "dir": "a.md"} {
		folders()
		entries, derr := list(filepath.Join(root, dir))
		if got := names(entries); derr != nil || !slices.Equal(got, []string{want}) {
			t.Errorf("list %q = %v, %v; want %s", dir, got, derr, want)
		}
	}
	_, err := list(filepath.Join(root, "none"))
	if !os.IsNotExist(err) {
		t.Errorf("list of a missing folder: %v", err)
	}
}

// TestIgnoreCaseRefusesAlias checks that an alias with no entry of another
// case, and an alias in a missing folder, stop the test.
func TestIgnoreCaseRefusesAlias(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "a.md", "a")
	cases := map[string]string{"b.md": "find another case of", "none/A.md": "none"}
	compared := testutil.CountCases(t, 2)
	for alias, want := range cases {
		compared()
		r := &recorder{}
		done := make(chan struct{})
		go func() {
			defer close(done)
			testutil.IgnoreCase(r, filepath.Join(root, filepath.FromSlash(alias)))
		}()
		<-done
		if len(r.fatals) != 1 || !strings.Contains(r.fatals[0], want) {
			t.Errorf("%s: fatals = %q, want one with %q", alias, r.fatals, want)
		}
	}
}

func names(entries []fs.DirEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name()
	}
	return out
}
