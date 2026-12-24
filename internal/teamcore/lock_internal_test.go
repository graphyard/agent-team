// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"os"
	"path/filepath"
	"strconv"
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
	tm.manifest("hub", lead)
	s, unlock, err := lock(old)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if old.Hub != dev || s.Hub != lead {
		t.Errorf("hub %q before the lock and %q after it, want %q and %q", old.Hub, s.Hub, dev, lead)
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
