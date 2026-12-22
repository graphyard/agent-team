// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/project"
)

const (
	ignoreName = ".gitignore"
	header     = "# Written by agent-team.\n"
	bothLines  = "/sessions/\n/state/\n"
)

func TestWriteGitignore(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, old, want string
	}{
		{"empty file", "", header + bothLines},
		{"other lines", "# mine\n\n*.tmp\n", "# mine\n\n*.tmp\n" + header + bothLines},
		{"no final newline", "*.tmp", "*.tmp\n" + header + bothLines},
		{"CRLF and other bytes kept", "a\r\n\xff\t \r\n", "a\r\n\xff\t \r\n" + header + bothLines},
		{"has sessions", "/sessions/\n", "/sessions/\n" + header + "/state/\n"},
		{"has state", "state/\nx\n", "state/\nx\n" + header + "/sessions/\n"},
		{"has one without final newline", "/state/", "/state/\n" + header + "/sessions/\n"},
		{"earlier comment line", header + "/sessions/\n", header + "/sessions/\n" + header + "/state/\n"},
		{
			"other forms do not count", "sessions\n!state/\n/sessions/*\n**/state/\n#/state/\n",
			"sessions\n!state/\n/sessions/*\n**/state/\n#/state/\n" + header + bothLines,
		},
		{"tab does not count as a space", "sessions/\t\n/state/\n", "sessions/\t\n/state/\n" + header + "/sessions/\n"},
		{"has both", bothLines, bothLines},
		{"has both without anchors", "state/\nsessions/", "state/\nsessions/"},
		{"has both with trailing spaces", "sessions/   \n/state/ \n", "sessions/   \n/state/ \n"},
		{"leading spaces do not count", "  sessions/\n/state/\n", "  sessions/\n/state/\n" + header + "/sessions/\n"},
		{
			"two carriage returns do not count", "sessions/\r\r\n/state/\n",
			"sessions/\r\r\n/state/\n" + header + "/sessions/\n",
		},
		{"has both after a byte order mark", "\ufeffsessions/\n/state/\n", "\ufeffsessions/\n/state/\n"},
		{"has both with CRLF", "sessions/\r\n/state/\r\n", "sessions/\r\n/state/\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkAppend(t, tt.old, tt.want)
		})
	}
}

// checkAppend calls WriteGitignore two times on a project whose .gitignore
// holds old, and checks that the file then holds want.
func checkAppend(t *testing.T, old, want string) {
	t.Helper()
	p := mkProject(t, "schema: 1\n")
	file := filepath.Join(p.Dir, ignoreName)
	writeFile(t, file, old)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	err := os.Chtimes(file, past, past)
	if err != nil {
		t.Fatal(err)
	}
	// A file that needs no change can be read-only.
	if old == want {
		err = os.Chmod(file, 0o400)
		if err != nil {
			t.Fatal(err)
		}
	}
	before := stat(t, file)
	// The second call shows that a repeated call changes nothing.
	for range 2 {
		err = project.WriteGitignore(p)
		if err != nil {
			t.Fatal(err)
		}
		wantContent(t, file, want)
	}
	after := stat(t, file)
	if after.Mode() != before.Mode() {
		t.Errorf("mode %v, want %v", after.Mode(), before.Mode())
	}
	if old == want && (!os.SameFile(before, after) || !after.ModTime().Equal(past)) {
		t.Error("file was written again")
	}
	wantOnly(t, p.Dir, ignoreName, "project.yaml")
}

func TestWriteGitignoreNewFile(t *testing.T) {
	t.Parallel()
	p := mkProject(t, "schema: 1\n")
	file := filepath.Join(p.Dir, ignoreName)
	err := project.WriteGitignore(p)
	if err != nil {
		t.Fatal(err)
	}
	wantContent(t, file, header+bothLines)
	if mode := stat(t, file).Mode(); mode != 0o644 {
		t.Errorf("mode %v, want 0644", mode)
	}
	wantOnly(t, p.Dir, ignoreName, "project.yaml")
}

func TestWriteGitignoreNotRegular(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(file, target string) error
	}{
		{"folder", func(file, _ string) error { return os.Mkdir(file, 0o750) }},
		{"symlink to a file", func(file, target string) error {
			return errors.Join(os.WriteFile(target, []byte("x\n"), 0o600), os.Symlink(target, file))
		}},
		{"dangling symlink", func(file, target string) error { return os.Symlink(target, file) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := mkProject(t, "schema: 1\n")
			file := filepath.Join(p.Dir, ignoreName)
			target := filepath.Join(t.TempDir(), "target")
			err := tt.setup(file, target)
			if err != nil {
				t.Fatal(err)
			}
			before := readTarget(t, target)
			err = project.WriteGitignore(p)
			var typed *project.NotRegularError
			if !errors.Is(err, project.ErrNotRegular) || !errors.As(err, &typed) || typed.Path != file {
				t.Fatalf("error %v", err)
			}
			if want := file + " is not a regular file"; err.Error() != want {
				t.Errorf("message %q, want %q", err, want)
			}
			if after := readTarget(t, target); after != before {
				t.Errorf("target changed: %q", after)
			}
		})
	}
}

func TestWriteGitignoreProjectFolderIsFile(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "file")
	writeFile(t, dir, "x\n")
	err := project.WriteGitignore(&project.Project{Dir: dir})
	_, ok := errors.AsType[*fs.PathError](err)
	if !ok {
		t.Fatalf("error %v", err)
	}
}

func TestWriteGitignoreAccessFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, dir string)
	}{
		{"unreadable file", func(t *testing.T, dir string) {
			t.Helper()
			file := filepath.Join(dir, ignoreName)
			writeFile(t, file, "x\n")
			err := os.Chmod(file, 0)
			if err != nil {
				t.Fatal(err)
			}
		}},
		{"read-only file with a missing entry", func(t *testing.T, dir string) {
			t.Helper()
			file := filepath.Join(dir, ignoreName)
			writeFile(t, file, "/state/\n")
			err := os.Chmod(file, 0o400)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { wantContent(t, file, "/state/\n") })
		}},
		{"read-only folder", func(t *testing.T, dir string) {
			t.Helper()
			err := os.Chmod(dir, 0o500) //nolint:gosec // a folder needs the x bit
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				err := os.Chmod(dir, 0o750) //nolint:gosec // a folder needs the x bit
				if err != nil {
					t.Error(err)
				}
			})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if os.Geteuid() == 0 {
				t.Skip("root ignores file modes, so the setup does not cause a failure")
			}
			p := mkProject(t, "schema: 1\n")
			tt.setup(t, p.Dir)
			err := project.WriteGitignore(p)
			file := filepath.Join(p.Dir, ignoreName)
			if !errors.Is(err, fs.ErrPermission) || !strings.HasPrefix(err.Error(), file+": ") {
				t.Fatalf("error %v", err)
			}
		})
	}
}

// readTarget returns the content of the symlink target file, and "" when
// there is no such file.
func readTarget(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file) //nolint:gosec // a path in a test folder
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return string(data)
}

func stat(t *testing.T, file string) fs.FileInfo {
	t.Helper()
	info, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func wantContent(t *testing.T, file, want string) {
	t.Helper()
	got, err := os.ReadFile(file) //nolint:gosec // a path in the test project
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("content %q, want %q", got, want)
	}
}

// wantOnly fails t unless dir holds just the names, so that no temporary file
// is left.
func wantOnly(t *testing.T, dir string, names ...string) {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(ents))
	for _, e := range ents {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, names) {
		t.Fatalf("entries %v, want %v", got, names)
	}
}
