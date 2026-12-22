// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// IgnoreCase makes the disk act, for each path of aliases, as a disk that
// ignores case, on each disk. An alias is an absolute path whose last name
// differs only by case from one entry of its folder. A folder above it can be
// an earlier alias. IgnoreCase gives an alias of a folder as a symbolic link,
// and each other alias as a hard link, so a call that goes to the disk opens
// it. It returns the listing of this disk: [os.ReadDir] without the links, so
// that only the stored names are in it. For an alias that the disk finds
// already, as on a disk that ignores case, it makes no link. It fails tb when
// an alias that the disk does not find has no such entry, or when a link cannot
// be made. The returned function is safe for concurrent use.
func IgnoreCase(tb testing.TB, aliases ...string) func(dir string) ([]fs.DirEntry, error) {
	tb.Helper()
	links := map[string]bool{}
	for _, alias := range aliases {
		_, err := os.Lstat(alias)
		if err == nil {
			continue // the disk finds it already
		}
		dir, err := filepath.EvalSymlinks(filepath.Dir(alias))
		if err != nil {
			tb.Fatalf(failFormat, err)
		}
		link := filepath.Join(dir, filepath.Base(alias))
		err = linkOtherCase(link)
		if err != nil {
			tb.Fatalf(failFormat, err)
		}
		links[link] = true
	}
	return func(dir string) ([]fs.DirEntry, error) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err //nolint:wrapcheck // the listing gives the error of os.ReadDir
		}
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return nil, err //nolint:wrapcheck // the caller reports it
		}
		link := func(e fs.DirEntry) bool { return links[filepath.Join(resolved, e.Name())] }
		return slices.DeleteFunc(entries, link), nil
	}
}

// linkOtherCase makes link to the entry of its folder whose name differs from
// the name of link only by case.
func linkOtherCase(link string) error {
	dir, name := filepath.Dir(link), filepath.Base(link)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err //nolint:wrapcheck // the caller reports it
	}
	i := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return strings.EqualFold(e.Name(), name) })
	if i < 0 {
		return &fs.PathError{Op: "find another case of", Path: link, Err: fs.ErrNotExist}
	}
	if entries[i].IsDir() {
		return os.Symlink(entries[i].Name(), link) //nolint:wrapcheck // as above
	}
	return os.Link(filepath.Join(dir, entries[i].Name()), link) //nolint:wrapcheck // as above
}
