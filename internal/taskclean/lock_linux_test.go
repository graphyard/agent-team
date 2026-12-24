// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"os"
	"strconv"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
)

// TestLockEndsWithTheRun holds a copy of each handle of the task folder, as a
// child process has it between its fork and its exec. The lock must end with the
// run and not with the last copy.
func TestLockEndsWithTheRun(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	copies := 0
	_, err := w.clean(t, onStep(taskclean.StepRemove, 0, func(string) error {
		list, err := os.ReadDir("/proc/self/fd")
		if err != nil {
			return err //nolint:wrapcheck // the test prints it
		}
		for _, item := range list {
			target, linkErr := os.Readlink("/proc/self/fd/" + item.Name())
			if linkErr != nil || target != w.task {
				continue
			}
			fd, convErr := strconv.Atoi(item.Name())
			held, dupErr := syscall.Dup(fd)
			if convErr != nil || dupErr != nil {
				return errors.Join(convErr, dupErr)
			}
			syscall.CloseOnExec(held)
			t.Cleanup(func() { check(t, syscall.Close(held)) })
			copies++
		}
		return errStop
	}))
	if !errors.Is(err, errStop) || copies < 2 {
		t.Fatalf("err = %v with %d copies, want the stop and the handles of the folder and the lock", err, copies)
	}
	w.mustClean(t, done)
}
