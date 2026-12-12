// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
)

const newIgnore = "# Written by agent-team.\n/sessions/\n/state/\n"

// inProject returns the path of name in the project folder of f.
func (f fixture) inProject(name string) string {
	return filepath.Join(f.root, project.DirName, name)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // a path in the test project
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func wantAbsent(t *testing.T, path string) {
	t.Helper()
	_, err := os.Lstat(path)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%s exists or cannot be read: %v", path, err)
	}
}

func remove(t *testing.T, path string) {
	t.Helper()
	err := os.Remove(path)
	if err != nil {
		t.Fatal(err)
	}
}

// writingCommands are the commands that write into the project folder.
func writingCommands() []string { return []string{nameLock, nameUpdate, nameBuild} }

func TestCLIWritesGitignore(t *testing.T) {
	t.Parallel()
	for _, name := range writingCommands() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			file := f.inProject(".gitignore")
			if name != nameLock {
				f.mustOK(t, nameLock)
				remove(t, file)
			}
			f.mustOK(t, name)
			if got := readFile(t, file); got != newIgnore {
				t.Fatalf("content %q, want %q", got, newIgnore)
			}
			// A second run changes nothing.
			f.mustOK(t, name)
			if got := readFile(t, file); got != newIgnore {
				t.Fatalf("content after the second run %q", got)
			}
		})
	}
}

func TestCLIReadingCommandsWriteNoGitignore(t *testing.T) {
	t.Parallel()
	tests := [][]string{
		{nameValidate},
		{nameExplain, memberFlag, leadMember},
		{nameFetch},
		{nameVersion},
	}
	for _, args := range tests {
		t.Run(args[0], func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			f.mustOK(t, nameLock)
			file := f.inProject(".gitignore")
			remove(t, file)
			f.mustOK(t, args...)
			wantAbsent(t, file)
		})
	}
}

// A command that cannot write .gitignore fails before it writes the lock
// file or the sessions folder.
func TestCLIGitignoreFailures(t *testing.T) {
	t.Parallel()
	setups := []struct {
		name  string
		setup func(t *testing.T, file string)
	}{
		{"folder", func(t *testing.T, file string) {
			t.Helper()
			err := os.Mkdir(file, dirPerm)
			if err != nil {
				t.Fatal(err)
			}
		}},
		{"symlink", func(t *testing.T, file string) {
			t.Helper()
			target := filepath.Join(t.TempDir(), "target")
			write(t, target, "keep\n")
			err := os.Symlink(target, file)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if got := readFile(t, target); got != "keep\n" {
					t.Errorf("symlink target changed: %q", got)
				}
			})
		}},
		{"unreadable file", func(t *testing.T, file string) {
			t.Helper()
			skipRoot(t)
			write(t, file, "keep\n")
			chmod(t, file, 0, filePerm)
		}},
		{"read-only project folder", func(t *testing.T, file string) {
			t.Helper()
			skipRoot(t)
			chmod(t, filepath.Dir(file), 0o500, dirPerm)
		}},
	}
	for _, tt := range setups {
		for _, name := range writingCommands() {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				t.Parallel()
				checkGitignoreFailure(t, name, tt.setup)
			})
		}
	}
}

// checkGitignoreFailure runs the command name in a project whose .gitignore
// setup makes it fail, and checks that the command changed neither the lock
// file nor the sessions folder.
func checkGitignoreFailure(t *testing.T, name string, setup func(t *testing.T, file string)) {
	t.Helper()
	f := newFixture(t, "v1")
	lock, sessions, file := f.inProject("agent-team.lock"), f.inProject("sessions"), f.inProject(".gitignore")
	var before string
	if name != nameLock {
		f.mustOK(t, nameLock)
		remove(t, file)
		// A command that writes the lock file again would drop this line.
		write(t, lock, readFile(t, lock)+"# mark\n")
		before = readFile(t, lock)
	}
	// The sessions folder exists, so that build could write a session in it.
	err := os.Mkdir(sessions, dirPerm)
	if err != nil {
		t.Fatal(err)
	}
	setup(t, file)
	r := f.exec(name)
	want := filepath.Join(project.DirName, ".gitignore")
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, want) {
		t.Fatalf("%+v, want stderr with %s", r, want)
	}
	if name == nameLock {
		wantAbsent(t, lock)
	} else if got := readFile(t, lock); got != before {
		t.Fatalf("lock file changed:\n%s", got)
	}
	ents, err := os.ReadDir(sessions)
	if err != nil || len(ents) != 0 {
		t.Fatalf("sessions folder changed: %v, %v", ents, err)
	}
}

// A build that fails a check writes no .gitignore.
func TestCLIBuildFailedCheckWritesNoGitignore(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	file := f.inProject(".gitignore")
	remove(t, file)
	r := f.exec(nameBuild, "--id", ".bad")
	if r.code != 1 {
		t.Fatalf("%+v", r)
	}
	wantAbsent(t, file)
}

func skipRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores file modes, so the setup does not cause a failure")
	}
}

// chmod sets the mode of path, and restores it when the test ends.
func chmod(t *testing.T, path string, mode, restore fs.FileMode) {
	t.Helper()
	err := os.Chmod(path, mode)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		err := os.Chmod(path, restore)
		if err != nil {
			t.Error(err)
		}
	})
}
