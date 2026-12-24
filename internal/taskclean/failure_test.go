// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

// failure is a run that the system, or a change from outside, stops.
type failure struct {
	name   string
	make   setup
	target error
	text   string
}

// inArchive writes a file of the archive of the task, and then gives an entry of
// that archive another mode.
func inArchive(file, text, name string, bits os.FileMode) setup {
	return func(tb testing.TB, w *world, opts *taskclean.Options, h *taskclean.Hooks) {
		tb.Helper()
		put(tb, w.archived(file), text)
		withMode(filepath.Join(ownArch, name), bits, 0o700)(tb, w, opts, h)
	}
}

// at acts before the first step of a kind.
func at(step string, act func(w *world, path string) error) setup {
	return func(_ testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
		h.Before = onStep(step, 0, func(path string) error { return act(w, path) }).Before
	}
}

// startFailures are the failures before the first change.
func startFailures() []failure {
	return []failure{
		{"no working folder", func(_ testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
			o.From = filepath.Join(w.base, "gone")
		}, fs.ErrNotExist, "find the working folder"},
		{"no project", func(_ testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
			o.From = filepath.Join(w.base, "home")
		}, nil, ""},
		{"a file above the task folder", func(_ testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
			o.Dir = filepath.Join(w.base, "home", "keep.txt", "x", taskID)
		}, taskclean.ErrRefused, "is not in a work root of this project"},
		{"a work root with no rights", withMode("", 0, 0o700), fs.ErrPermission, "open "},
		{"a work root that cannot be listed", func(_ testing.TB, _ *world, _ *taskclean.Options, h *taskclean.Hooks) {
			h.ReadDir = func(string) ([]fs.DirEntry, error) { return nil, errStop }
		}, errStop, "read the work root"},
		{"a folder that goes after a look", func(tb testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
			tb.Helper()
			h.ReadDir = func(dir string) ([]fs.DirEntry, error) {
				list, err := os.ReadDir(dir)
				w.moveAway(tb, w.task)
				return list, err //nolint:wrapcheck // the code gets what os.ReadDir gives
			}
		}, fs.ErrNotExist, "read "},
		{"an archive with no rights", withMode(archive, 0, 0o700), fs.ErrPermission, archive},
		{
			"a folder of the archive with no rights", inArchive(briefFile, briefText, "briefs", 0),
			taskclean.ErrRefused, briefFile + ": permission denied",
		},
		{
			"a record with no rights", inArchive(record1, "", record1, 0),
			fs.ErrPermission, record1,
		},
	}
}

// saveFailures are the failures while the files go to the archive.
func saveFailures() []failure {
	return []failure{
		{"a read-only archive", withMode(archive, 0o500, 0o700), fs.ErrPermission, "make "},
		{"an archive that is a file later", func(tb testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
			tb.Helper()
			calls := 0
			h.Mounts = func() ([]string, error) {
				calls++
				if calls == 2 {
					put(tb, w.archived(""), otherText)
				}
				return nil, nil
			}
		}, taskclean.ErrStopped, "changed since the check: it is no folder"},
		{
			"a part file that cannot go", inArchive(partFile, "x", "", 0o500),
			fs.ErrPermission, "remove ",
		},
		{"a file in the place of a folder", at(taskclean.StepCopy, func(w *world, _ string) error {
			return os.WriteFile(w.archived("briefs"), nil, 0o600)
		}), nil, "make "},
		{"a file goes before its copy", at(taskclean.StepCopy, func(w *world, path string) error {
			return os.Rename(path, filepath.Join(w.base, "home", "moved"))
		}), fs.ErrNotExist, "write "},
		{"a file changes before its copy", at(taskclean.StepCopy, func(_ *world, path string) error {
			return os.WriteFile(path, []byte(otherText), 0o600)
		}), taskclean.ErrStopped, "changed since the check: its content is different"},
	}
}

// removeFailures are the failures while the task folder goes.
func removeFailures() []failure {
	return []failure{
		{"a file goes before its removal", at(taskclean.StepRemove, func(w *world, path string) error {
			return os.Rename(path, filepath.Join(w.base, "home", "moved"))
		}), taskclean.ErrStopped, "changed since the check: no such file or directory"},
		{"a copy is a named pipe", at(taskclean.StepRemove, func(w *world, _ string) error {
			copied := w.archived(briefFile)
			return errors.Join(os.Rename(copied, filepath.Join(w.base, "home", "moved")), syscall.Mkfifo(copied, 0o600))
		}), taskclean.ErrStopped, "it is no copy of the file of the task"},
		{"a file in an empty worktree folder", func(tb testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
			tb.Helper()
			check(tb, os.MkdirAll(filepath.Join(w.task, "worktrees", "x"), 0o750))
			h.Before = onStep(taskclean.StepRemove, 0, func(path string) error {
				return os.WriteFile(filepath.Join(path, "added"), nil, 0o600)
			}).Before
		}, taskclean.ErrStopped, "worktrees/x" + isNew + "added"},
		{"a folder is read-only later", func(tb testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
			tb.Helper()
			dir := filepath.Join(w.task, "briefs")
			h.Before = onStep(taskclean.StepRemove, 0, func(string) error {
				return os.Chmod(dir, 0o500) //nolint:gosec // a folder needs x
			}).Before
			tb.Cleanup(func() { check(tb, os.Chmod(dir, 0o700)) }) //nolint:gosec // a folder needs x
		}, fs.ErrPermission, "remove "},
		{"a record that cannot be written", at(taskclean.StepResult, func(_ *world, path string) error {
			return os.Chmod(path, 0o400)
		}), fs.ErrPermission, "write "},
	}
}

// TestFailures stops a run in each place where the system can refuse. The error
// says what happened, and each file is still somewhere.
func TestFailures(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 9+6+5)
	for _, group := range [][]failure{startFailures(), saveFailures(), removeFailures()} {
		for _, tt := range group {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				w := newWorld(t, taskFiles())
				opts := w.options()
				var h taskclean.Hooks
				tt.make(t, w, &opts, &h)
				_, err := w.cleanWith(t, opts, h)
				if err == nil {
					t.Fatal("the run did not fail")
				}
				if tt.target != nil && !errors.Is(err, tt.target) || !strings.Contains(err.Error(), tt.text) {
					t.Errorf("err = %v, want %v with %q", err, tt.target, tt.text)
				}
				noneLost(t, w)
			})
		}
	}
}

// noneLost fails tb for a file of the task that is neither in the task folder
// nor in the archive. A test that moved one file away as "moved" may lack one.
func noneLost(tb testing.TB, w *world) {
	tb.Helper()
	for _, dir := range []string{w.root, filepath.Join(w.root, archive), w.archived("")} {
		if isFolder(dir) {
			check(tb, os.Chmod(dir, 0o700)) //nolint:gosec // a folder needs x
		}
	}
	allowed := 0
	if exists(filepath.Join(w.base, "home", "moved")) {
		allowed = 1
	}
	var missing []string
	for name, content := range taskFiles() {
		if exists(filepath.Join(w.task, name)) || exists(filepath.Join(w.base, "home", "moved-"+taskID, name)) {
			continue
		}
		if !exists(w.archived(name)) || isFile(w.archived(name)) && text(tb, w.archived(name)) != content {
			missing = append(missing, name)
		}
	}
	if len(missing) > allowed {
		tb.Errorf("%q are lost, want at most %d", missing, allowed)
	}
}

func isFile(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular()
}

// swapWriter is an output that swaps the task folder when the plan arrives.
type swapWriter struct{ swap func() error }

func (s *swapWriter) Write(b []byte) (int, error) { return len(b), s.swap() }

// TestSwapAfterThePlan puts another folder in the place of the task folder
// between the plan and the second check.
func TestSwapAfterThePlan(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	other := filepath.Join(w.root, otherID)
	before := snapshot(t, other)
	out := &swapWriter{swap: func() error {
		return errors.Join(os.Rename(w.task, w.task+"-moved"), os.Rename(other, w.task))
	}}
	err := taskclean.Run(t.Context(), out, w.options())
	if !errors.Is(err, taskclean.ErrStopped) {
		t.Errorf("err = %v, want a StoppedError", err)
	}
	same(t, "the other task", snapshot(t, w.task), before)
}
