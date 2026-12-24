// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	ignoreFile   = ".gitignore"
	ignoreHeader = "# Written by agent-team.\n"
	ignoreMode   = 0o644
)

// ErrNotRegular matches the [*NotRegularError] that [WriteGitignore] returns.
var ErrNotRegular = errors.New("not a regular file")

// NotRegularError reports a path that must be a regular file and is not one,
// such as a folder or a symbolic link. It matches [ErrNotRegular]. A
// *NotRegularError is safe for concurrent reads.
type NotRegularError struct {
	Path string // Path is the path of the entry.
}

// Error returns "<path> is not a regular file".
func (e *NotRegularError) Error() string {
	if e == nil {
		return ErrNotRegular.Error()
	}
	return e.Path + " is not a regular file"
}

// Unwrap returns [ErrNotRegular].
func (*NotRegularError) Unwrap() error { return ErrNotRegular }

// WriteGitignore gives .gitignore in the project folder an entry for each
// folder that agent-team generates there: sessions and state. A missing file
// gets a comment line and the entries "/sessions/" and "/state/". An existing
// file keeps its bytes and its mode bits, and gets a comment line and then
// only the entries that are missing, after a line break when it does not end
// with one. An entry is present when a line, with its line ending and its
// trailing spaces removed, is "<name>/" or "/<name>/". The line ending is an
// LF and at most one CR before it; a CR at the end of the file is a line ending
// too. A byte order mark at the start of the file is not part of the first
// line. A file that has both entries is not written, so it can be read-only. A
// file with a missing entry that the process cannot open for writing does not
// change. It returns an error that names the file and wraps the error of the
// open. That error matches [fs.ErrPermission] when the open fails with EACCES
// or EPERM, and not, for example, with EROFS.
//
// It writes a temporary file in the same folder and renames it, so a reader
// never sees a partial file. A path that is not a regular file, such as a
// symbolic link, returns a [*NotRegularError] that matches [ErrNotRegular].
// A nil p, or a p without Dir, returns an error that matches
// [ErrNilArgument]. Safe for concurrent use.
func WriteGitignore(p *Project) error {
	if p == nil || p.Dir == "" {
		return fmt.Errorf("write %s: no project folder: %w", ignoreFile, ErrNilArgument)
	}
	file := filepath.Join(p.Dir, ignoreFile)
	info, err := os.Lstat(file)
	var data []byte
	mode := fs.FileMode(ignoreMode)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf(errFmt, file, err)
	case !info.Mode().IsRegular():
		return &NotRegularError{Path: file}
	default:
		mode = info.Mode().Perm()
		data, err = os.ReadFile(file) //nolint:gosec // path built from the project folder
		if err != nil {
			return fmt.Errorf(errFmt, file, err)
		}
	}
	missing := missingIgnores(string(data))
	if len(missing) == 0 {
		return nil
	}
	if info != nil {
		// The rename below would replace a read-only file.
		err = checkWritable(file)
		if err != nil {
			return err
		}
	}
	if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
		data = append(data, '\n')
	}
	data = append(data, ignoreHeader...)
	for _, name := range missing {
		data = fmt.Appendf(data, "/%s/\n", name)
	}
	return WriteFile(file, data, mode)
}

// checkWritable returns an error when the process cannot open file for
// writing. It does not change the file.
func checkWritable(file string) error {
	f, err := os.OpenFile(file, os.O_WRONLY, 0) //nolint:gosec // path built from the project folder
	if err == nil {
		err = f.Close()
	}
	if err != nil {
		return fmt.Errorf(errFmt, file, err)
	}
	return nil
}

// missingIgnores returns the generated folders that have no entry in content.
// It reads a line as git does: it skips a byte order mark at the start of
// content, then removes one LF, one CR before it and the trailing spaces.
// TestMissingIgnoresAgreesWithGit checks this against git.
func missingIgnores(content string) []string {
	var lines []string
	for line := range strings.Lines(strings.TrimPrefix(content, "\ufeff")) {
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		line = strings.TrimRight(line, " ")
		lines = append(lines, strings.TrimPrefix(line, "/"))
	}
	return slices.DeleteFunc([]string{SessionsDir, StateDir}, func(name string) bool {
		return slices.Contains(lines, name+"/")
	})
}
