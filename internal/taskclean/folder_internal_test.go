// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestFolderStops calls the functions that compare an open file or folder with
// the one of the check. A swap between the look at a name and its open has no
// step for a hook, so the test gives the two sides itself.
func TestFolderStops(t *testing.T) {
	t.Parallel()
	const (
		aFile = "a"
		aLink = "link"
		aDir  = "folder"
	)
	root := t.TempDir()
	err := errors.Join(
		os.WriteFile(filepath.Join(root, aFile), []byte("text"), 0o600),
		os.WriteFile(filepath.Join(root, "b"), []byte("text"), 0o600),
		os.Symlink(aFile, filepath.Join(root, aLink)),
		os.Mkdir(filepath.Join(root, aDir), 0o750),
	)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := openFolder(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dir.close)
	info := func(name string) fs.FileInfo {
		got, statErr := dir.dir.Lstat(name)
		if statErr != nil {
			t.Fatal(statErr)
		}
		return got
	}
	a, b := info(aFile), info("b")
	hash := func(name string, want fs.FileInfo) error {
		_, hashErr := dir.hash(name, want)
		return hashErr
	}
	other, err := dir.dir.Open("b")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Close() }) //nolint:errcheck // the file is only read
	_, swapped := dir.hashOpen(other, aFile, a)
	tests := []struct {
		name string
		err  error
		stop bool
	}{
		{"the open file is the one", dir.isStill(aFile, a, a), false},
		{"another file was open", dir.isStill(aFile, b, a), true},
		{"another file has the name now", dir.isStill(aFile, b, b), true},
		{"the name is gone", dir.isStill("gone", a, a), true},
		{"the hash of the file", hash(aFile, a), false},
		{"the hash of a file with no known one", hash(aFile, nil), false},
		{"the hash of another file with the same text", hash(aFile, b), true},
		{"the hash of an open file that is another one", swapped, true},
		{"the hash of a link", hash(aLink, nil), true},
		{"the hash of a folder", hash(aDir, nil), true},
	}
	compared := testutil.CountCases(t, 10)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if errors.Is(tc.err, ErrStopped) != tc.stop || !tc.stop && tc.err != nil {
				t.Errorf("err = %v, want a stop: %t", tc.err, tc.stop)
			}
		})
	}
}

// TestFolderCannotBeRead gives the check a folder whose list fails after its
// open. A folder with no list must be no empty folder.
func TestFolderCannotBeRead(t *testing.T) {
	t.Parallel()
	dir, err := openFolder(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir.close()
	var p plan
	scan(&p, dir, "")
	if len(p.refusals) != 1 || p.refusals[0].Rule != ruleUnreadable {
		t.Errorf("the refusals are %v, want one of rule %d", p.refusals, ruleUnreadable)
	}
}
