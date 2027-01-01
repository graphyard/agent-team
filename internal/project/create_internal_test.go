// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestNewFile checks that newFile makes a file, with and without links in the file
// system, that it keeps a file that is there, and that no temporary file stays.
func TestNewFile(t *testing.T) {
	t.Parallel()
	const newText, oldText = "new\n", "old\n"
	noLinks := func(string, string) error { return errors.ErrUnsupported }
	tests := []struct {
		name, before string
		link         func(from, to string) error
		want         string
	}{
		{"links", "", os.Link, newText},
		{"no links", "", noLinks, newText},
		{"links, and a file is there", oldText, os.Link, oldText},
		{"no links, and a file is there", oldText, noLinks, oldText},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			file := filepath.Join(dir, "f")
			if tt.before != "" {
				err := os.WriteFile(file, []byte(tt.before), 0o600)
				if err != nil {
					t.Fatal(err)
				}
			}
			err := newFile(file, []byte(newText), tt.link)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(file) //nolint:gosec // a file in the test folder
			if err != nil || string(got) != tt.want {
				t.Errorf("the file is %q, %v, want %q", got, err, tt.want)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Errorf("the folder has %v, %v", entries, err)
			}
			compared()
		})
	}
}

// TestNewFileFails checks the error of newFile for a folder that is not there, and
// that fill removes a file that it cannot write.
func TestNewFileFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	err := newFile(filepath.Join(dir, "none", "f"), nil, os.Link)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
	// The temporary file is gone, so its removal fails.
	err = newFile(filepath.Join(dir, "f"), nil, os.Rename)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
	f, err := os.CreateTemp(dir, "closed")
	if err != nil {
		t.Fatal(err)
	}
	err = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	err = fill(f, []byte("x"), 0o600)
	if !errors.Is(err, fs.ErrClosed) {
		t.Errorf("err = %v, want fs.ErrClosed", err)
	}
	_, err = os.Lstat(f.Name())
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file stays: %v", err)
	}
}

// TestCreateAfterAnotherRun checks the order in which another run makes project.yaml
// after the look of this one: checkAbove must not take the project of this folder for
// one above it.
func TestCreateAfterAnotherRun(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	err := Create(root)
	if err == nil {
		err = checkAbove(root)
	}
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

// TestCreate checks that Create makes a project file that Find reads, also in a
// project folder that is there, and that a second call keeps it.
func TestCreate(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	setUp(t, root, []string{"folder " + DirName})
	for range 2 {
		err := Create(root)
		if err != nil {
			t.Fatal(err)
		}
	}
	p, err := Find(root)
	if err != nil || p.Root != root {
		t.Fatalf("Find = %+v, %v", p, err)
	}
}

// TestCreateBelowProject checks that Create accepts a folder below another project
// when it has a project file of its own.
func TestCreateBelowProject(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	setUp(t, top, []string{
		"file .agent-team/project.yaml " + firstSetting(), "file r/.agent-team/project.yaml " + firstSetting(),
	})
	err := Create(filepath.Join(top, "r"))
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

// setUp makes the paths of steps below top. A step is a kind, a path and, for a
// link its target, for a file its text.
func setUp(t *testing.T, top string, steps []string) {
	t.Helper()
	for _, step := range steps {
		words := append(strings.SplitN(step, " ", 3), "")
		path := filepath.Join(top, words[1])
		err := os.MkdirAll(filepath.Dir(path), 0o750)
		if err != nil {
			t.Fatal(err)
		}
		switch words[0] {
		case "folder":
			err = os.Mkdir(path, 0o750)
		case "link":
			err = os.Symlink(words[2], path)
		default:
			err = os.WriteFile(path, []byte(words[2]), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestCreateRefuses checks the kind and the end of each error of Create in the
// folder "r", and that it makes no project file then.
func TestCreateRefuses(t *testing.T) {
	t.Parallel()
	const kept = ": init changes nothing here"
	tests := []struct {
		name  string
		steps []string
		is    error
		want  string
	}{
		{
			"the folder is a link",
			[]string{"link r/.agent-team .."},
			ErrNotCreated, "r/.agent-team is a link" + kept,
		},
		{
			"the folder is a file",
			[]string{"file r/.agent-team x"},
			ErrNotCreated, "r/.agent-team is no folder" + kept,
		},
		{
			"the project file is a folder",
			[]string{"folder r/.agent-team/project.yaml"},
			ErrNotCreated, "r/.agent-team/project.yaml is no file" + kept,
		},
		{
			"the lock file is a link to nothing",
			[]string{"link r/.agent-team/agent-team.lock none"},
			ErrNotCreated, "r/.agent-team/agent-team.lock is a link" + kept,
		},
		{
			"below a project",
			[]string{"folder r", "file .agent-team/project.yaml " + firstSetting()},
			ErrBelowProject, "then run agent-team init",
		},
		{
			"below a project file that is not valid",
			[]string{"folder r", "file .agent-team/project.yaml"},
			errNoSettings, "has no settings: write the line schema: 2 in it",
		},
		{"the root is not there", nil, fs.ErrNotExist, "no such file or directory"},
		{"the root is a file", []string{"file r x"}, syscall.ENOTDIR, "not a directory"},
	}
	compared := testutil.CountCases(t, 8)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			top := t.TempDir()
			setUp(t, top, tt.steps)
			root := filepath.Join(top, "r")
			err := Create(root)
			if !errors.Is(err, tt.is) || !strings.HasSuffix(err.Error(), tt.want) {
				t.Errorf("err = %v, want %v with the end %q", err, tt.is, tt.want)
			}
			info, err := os.Stat(filepath.Join(root, DirName, projectFile))
			if err == nil && info.Mode().IsRegular() {
				t.Error("Create made a project file")
			}
		})
	}
}

// TestCreateNoAccess checks that the error of Create names the step that the folder r
// or its project folder does not allow.
func TestCreateNoAccess(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes in each folder")
	}
	compared := testutil.CountCases(t, 2)
	for _, tt := range []struct {
		name, closed string
		mode         fs.FileMode
		step, path   string
	}{
		{"no write in the root", "r", 0o500, "mkdir ", "r/.agent-team"},
		{"no look into the folder", "r/.agent-team", 0, "lstat ", "r/.agent-team/agent-team.lock"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			top := t.TempDir()
			setUp(t, top, []string{"folder " + tt.closed})
			err := os.Chmod(filepath.Join(top, tt.closed), tt.mode)
			if err != nil {
				t.Fatal(err)
			}
			err = Create(filepath.Join(top, "r"))
			want := tt.step + filepath.Join(top, tt.path) + ": permission denied"
			if !errors.Is(err, fs.ErrPermission) || !strings.HasSuffix(err.Error(), want) {
				t.Errorf("err = %v, want one with the end %q", err, want)
			}
		})
	}
}

// TestFillSyncs checks that fill puts the data on the disk before it ends, and that an
// error of this leaves no file. A socket takes a write and refuses a sync. The test gives
// the socket the name of a file, and fill removes that file.
func TestFillSyncs(t *testing.T) {
	t.Parallel()
	name := filepath.Join(t.TempDir(), "f")
	err := os.WriteFile(name, nil, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.Close(pair[1]) }() //nolint:errcheck // Nothing reads it.
	f := os.NewFile(uintptr(pair[0]), name)
	if f.Sync() == nil {
		t.Skip("this system syncs a socket, so the test has no file whose sync fails; run it on Linux")
	}
	err = fill(f, []byte("x"), 0o600)
	if err == nil || !strings.HasPrefix(err.Error(), "sync "+name+": ") {
		t.Errorf("err = %v, want the error of the sync", err)
	}
	_, err = os.Lstat(name)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file stays: %v", err)
	}
}

// TestWriteFileFails checks that a WriteFile that cannot rename leaves no temporary
// file.
func TestWriteFileFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	err := os.Mkdir(file, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = WriteFile(file, nil, lockMode)
	if err == nil || !strings.HasPrefix(err.Error(), file+": rename ") {
		t.Errorf("err = %v, want the error of the rename", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the folder has %v, %v", entries, err)
	}
}
