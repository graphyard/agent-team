// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/session"
)

// TestLockReadsAgain checks that lock returns the session as it is after the
// lock.
func TestLockReadsAgain(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	old, err := session.Open(tm.dir)
	if err != nil {
		t.Fatal(err)
	}
	tm.manifest(keyHub, lead)
	s, unlock, err := lock(old)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if old.Hub != dev || s.Hub != lead {
		t.Errorf("hub %q before the lock and %q after it, want %q and %q", old.Hub, s.Hub, dev, lead)
	}
}

// startChanged starts tm with a task and changes the manifest after start opened
// the session and before it has the lock: the task file is a pipe, which holds
// start there.
func (tm *team) startChanged(key string, v any) error {
	tm.t.Helper()
	pipe := filepath.Join(tm.t.TempDir(), "task")
	tm.check(syscall.Mkfifo(pipe, filePerm))
	done := make(chan error)
	go func() { done <- tm.start(StartOptions{TaskFile: pipe}) }()
	// The open waits until start opens the pipe.
	f, err := os.OpenFile(pipe, os.O_WRONLY, 0) //nolint:gosec // G304: a file of the test.
	tm.check(err)
	tm.manifest(key, v)
	_, err = f.WriteString("the task")
	tm.check(err)
	tm.check(f.Close())
	return <-done
}

// TestStartUsesLockedSession checks that start uses the manifest that it reads
// after the lock.
func TestStartUsesLockedSession(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.check(tm.startChanged(keyHub, lead))
	got := slices.DeleteFunc(tm.fake.lines(), func(l string) bool { return !strings.HasPrefix(l, "hc run") })
	if len(got) != 2 || !strings.HasSuffix(got[1], " "+lead+" the task") {
		t.Errorf("runs %q, want the new hub last, with the task", got)
	}
	hasParts(t, "stdout", tm.out.String(), "-- attach "+lead)
}

// TestStartRefusesChangedSession checks a manifest that start must refuse after
// the lock. A second start gets the lock, so the first one freed it.
func TestStartRefusesChangedSession(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		key  string
		v    any
		want string
	}{{keyHub, "", "--task needs a hub"}, {keySchema, 2, "schema 2"}} {
		t.Run(c.key, func(t *testing.T) {
			t.Parallel()
			tm := twoMembers(t)
			tm.failed(tm.startChanged(c.key, c.v), c.want)
			if tm.left() != hasLock || len(tm.fake.lines()) > 0 {
				t.Errorf("left %q after the calls %q, want only the lock", tm.left(), tm.fake.lines())
			}
			tm.manifest(c.key, map[string]any{keyHub: dev, keySchema: 1}[c.key])
			tm.check(tm.start(StartOptions{}))
		})
	}
}

// TestLockRefusesLink checks that lock makes and opens no file through a link.
func TestLockRefusesLink(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	target := filepath.Join(t.TempDir(), "target")
	tm.check(os.Symlink(target, filepath.Join(tm.dir, lockFile)))
	tm.failed(tm.start(StartOptions{}), lockFile)
	tm.failed(tm.stop(), lockFile)
	if tm.exists(target) {
		t.Error("the lock made a file through the link")
	}
}

// TestLockEndsWithACopy checks that the end of a command frees the lock also
// when a copy of the open file is left. A program that another goroutine starts
// has such a copy until its exec.
func TestLockEndsWithACopy(t *testing.T) {
	t.Parallel()
	s, err := session.Open(twoMembers(t).dir)
	if err != nil {
		t.Fatal(err)
	}
	_, unlock, err := lock(s)
	if err != nil {
		t.Fatal(err)
	}
	const fds = "/proc/self/fd"
	files, err := os.ReadDir(fds)
	if err != nil {
		t.Skip("no /proc")
	}
	var open []int
	for _, f := range files {
		name, _ := os.Readlink(filepath.Join(fds, f.Name())) //nolint:errcheck // Other tests close files.
		fd, ferr := strconv.Atoi(f.Name())
		if ferr == nil && name == filepath.Join(s.Dir, lockFile) {
			open = append(open, fd)
		}
	}
	if len(open) != 1 {
		t.Fatalf("open lock files %v, want 1", open)
	}
	dup, err := syscall.Dup(open[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Close(dup) }) //nolint:errcheck // Nothing was written.
	unlock()
	_, again, err := lock(s)
	if err != nil {
		t.Fatalf("the lock is not free: %v", err)
	}
	again()
}
