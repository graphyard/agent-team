// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// folder is an open folder. Its methods take a name in it, or a path below it,
// and go through the handle, so another folder in its place is not used.
type folder struct {
	dir *os.Root
	// path is the absolute path, for the messages.
	path string
}

// openFolder opens the folder path with its links resolved.
func openFolder(path string) (*folder, error) {
	dir, err := os.OpenRoot(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", quote(path), cause(err))
	}
	return &folder{dir: dir, path: path}, nil
}

func (f *folder) abs(name string) string { return filepath.Join(f.path, name) }

// close closes the handle. Nothing is written through a handle of a folder, so
// no error can lose something.
func (f *folder) close() {
	if f != nil {
		_ = f.dir.Close() //nolint:errcheck // see the doc comment
	}
}

// open opens the folder name of f. The folder must be the one of want, and the
// name must not be a link.
func (f *folder) open(name string, want fs.FileInfo) (*folder, error) {
	path := f.abs(name)
	dir, err := f.dir.OpenRoot(name)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", quote(path), cause(err))
	}
	child := &folder{dir: dir, path: path}
	opened, err := dir.Stat(".")
	if err == nil {
		err = f.isStill(name, opened, want)
	}
	if err != nil {
		child.close()
		return nil, err
	}
	return child, nil
}

// isStill returns an error when the file or folder that was opened by name, or
// the entry name now, is not the one of want.
func (f *folder) isStill(name string, opened, want fs.FileInfo) error {
	if !sameInfo(opened, want) {
		return &StoppedError{Path: f.abs(name), Reason: "another file or folder was in its place"}
	}
	return f.lookAgain(name, want)
}

// lookAgain returns an error when the entry name is not the one of want.
func (f *folder) lookAgain(name string, want fs.FileInfo) error {
	info, err := f.dir.Lstat(name)
	if err != nil {
		return &StoppedError{Path: f.abs(name), Reason: cause(err).Error()}
	}
	if !sameInfo(info, want) {
		return &StoppedError{Path: f.abs(name), Reason: "it is another file or folder"}
	}
	return nil
}

// hash returns the SHA-256 of the file name, which must be a regular file and
// no link. A want that is not nil is the file that it must be.
func (f *folder) hash(name string, want fs.FileInfo) (string, error) {
	info, err := f.dir.Lstat(name)
	if err != nil {
		return "", err //nolint:wrapcheck // the callers name the path
	}
	if !info.Mode().IsRegular() || want != nil && !sameInfo(info, want) {
		return "", &StoppedError{Path: f.abs(name), Reason: "it is another file"}
	}
	file, err := f.dir.Open(name)
	if err != nil {
		return "", err //nolint:wrapcheck // the callers name the path
	}
	defer file.Close() //nolint:errcheck // the file is only read
	return f.hashOpen(file, name, info)
}

// hashOpen returns the SHA-256 of file, which was opened by name and must be the
// file of want.
func (f *folder) hashOpen(file *os.File, name string, want fs.FileInfo) (string, error) {
	opened, err := file.Stat()
	if err == nil {
		err = f.isStill(name, opened, want)
	}
	if err != nil {
		return "", err
	}
	return sumOf(file)
}

// sumOf returns the SHA-256 of what is left of r.
func sumOf(r io.Reader) (string, error) {
	hash := sha256.New()
	_, err := io.Copy(hash, r)
	return hex.EncodeToString(hash.Sum(nil)), err
}

// sameInfo reports whether a and b are the same file with the same kind.
func sameInfo(a, b fs.FileInfo) bool {
	return a.Mode().Type() == b.Mode().Type() && os.SameFile(a, b)
}

// cause returns the error of the system without the path, which the caller
// prints.
func cause(err error) error {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err
	}
	return err
}
