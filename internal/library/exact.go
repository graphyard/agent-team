// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// WithReadDir returns a set of the libraries of s that lists folders with
// readDir, which must be safe for concurrent use, in place of [os.ReadDir]. A
// nil s gives a set with no library, and a nil readDir gives os.ReadDir.
func (s *Set) WithReadDir(readDir func(dir string) ([]fs.DirEntry, error)) *Set {
	out := &Set{readDir: readDir}
	if s != nil {
		out.libs = s.libs
	}
	return out
}

// Exact returns nil when each name of the path from the folder root to abs is,
// byte for byte, the name of an entry of its folder. So a disk that ignores
// case, or that takes another Unicode form of a name, does not decide which
// file a name finds. No name of root is compared, and no ".." that climbs from
// root. No name in the target of a symbolic link is compared. A folder that
// cannot be listed returns the error of the listing, which names the folder,
// whether the name is there or not. In a folder that can be listed, a name that
// is not there returns an error that matches [fs.ErrNotExist]. A nil s lists
// with [os.ReadDir]. Safe for concurrent use.
func (s *Set) Exact(root, abs string) error {
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return fmt.Errorf(errFmt, abs, err)
	}
	dir := filepath.Clean(root)
	for name := range strings.SplitSeq(rel, string(filepath.Separator)) {
		next := filepath.Join(dir, name)
		if name != "." && name != ".." {
			entries, err := s.list(dir)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == name }) {
				return &fs.PathError{Op: "find", Path: next, Err: fs.ErrNotExist}
			}
		}
		dir = next
	}
	return nil
}

// ReadDir lists the folder dir as [os.ReadDir] does, when [Set.Exact] of root
// and dir returns nil, and else returns that error. So a folder that is not
// there, also one whose name differs by case, gives the error of Exact. A nil s
// lists with os.ReadDir. Safe for concurrent use.
func (s *Set) ReadDir(root, dir string) ([]fs.DirEntry, error) {
	err := s.Exact(root, dir)
	if err != nil {
		return nil, err
	}
	return s.list(dir)
}

// find reports whether the file at abs exists and [Set.Exact] of root and abs
// returns nil. Each failure of [os.Stat] on abs means that it does not exist,
// and then no folder is listed. An error is a folder of the path of a file that
// the disk finds, which cannot be listed.
func (s *Set) find(root, abs string) (bool, error) {
	_, err := os.Stat(abs)
	if err == nil {
		err = s.Exact(root, abs)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	return err == nil, nil
}

// list lists dir with the listing of s.
func (s *Set) list(dir string) ([]fs.DirEntry, error) {
	if s == nil || s.readDir == nil {
		return os.ReadDir(dir) //nolint:wrapcheck // the callers give the error its context
	}
	return s.readDir(dir)
}
