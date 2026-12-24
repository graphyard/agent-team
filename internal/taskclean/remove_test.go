// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

// removals is the count of removals in the task of taskFiles: 6 files, and 3
// folders with the task folder above them.
const removals = 10

// onStep returns a hook that calls act before the n-th step of the given kind,
// counted from 0.
func onStep(step string, n int, act func(path string) error) taskclean.Hooks {
	return taskclean.Hooks{Before: func(got, path string) error {
		if got != step {
			return nil
		}
		n--
		if n != -1 {
			return nil
		}
		return act(path)
	}}
}

// isFolder reports whether path is a folder and no link.
func isFolder(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// folderOf returns path when it is a folder, and else the folder of path.
func folderOf(path string) string {
	if isFolder(path) {
		return path
	}
	return filepath.Dir(path)
}

// mustStop runs the cleanup of w with a hook that changes the n-th step. The
// run must stop with an error that matches target; nil is any error. It returns
// the text of the error.
func mustStop(t *testing.T, w *world, step string, n int, act func(path string) error, target error) string {
	t.Helper()
	ran := false
	_, err := w.clean(t, onStep(step, n, func(path string) error {
		ran = true
		return act(path)
	}))
	if !ran || err == nil || target != nil && !errors.Is(err, target) {
		t.Fatalf("ran = %t, err = %v, want a run that stops with %v", ran, err, target)
	}
	return fmt.Sprint(err)
}

func TestAddedEntryStays(t *testing.T) {
	t.Parallel()
	kinds := []struct {
		name string
		add  func(path string) error
	}{
		{"file", func(p string) error { return os.WriteFile(p, []byte(otherText), 0o600) }},
		{"folder", func(p string) error {
			return errors.Join(os.Mkdir(p, 0o750), os.WriteFile(filepath.Join(p, "x"), nil, 0o600))
		}},
		{"link", func(p string) error { return os.Symlink("../"+otherID, p) }},
	}
	compared := testutil.CountCases(t, removals*3)
	for _, kind := range kinds {
		for n := range removals {
			t.Run(kind.name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				w := newWorld(t, taskFiles())
				before := w.outside(t)
				var added string
				message := mustStop(t, w, taskclean.StepRemove, n, func(path string) error {
					added = filepath.Join(folderOf(path), "late-one")
					return kind.add(added)
				}, taskclean.ErrStopped)
				if !exists(added) {
					t.Errorf("removal %d: %s is lost", n, added)
				}
				if want := filepath.Dir(added) + isNew + "late-one"; message != want {
					t.Errorf("removal %d: the message is %q, want %q", n, message, want)
				}
				same(t, "outside", w.outside(t), before)
			})
		}
	}
}

// isNew is the text between a folder and its entries that came after the check.
const isNew = " changed since the check: it has new entries: "

// TestManyAddedEntries adds one entry more than a message names.
func TestManyAddedEntries(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	names := make([]string, 21)
	for n := range names {
		names[n] = fmt.Sprintf("late-%02d", n)
	}
	message := mustStop(t, w, taskclean.StepRemove, 0, func(path string) error {
		for _, name := range names {
			put(t, filepath.Join(filepath.Dir(path), name), otherText)
		}
		return nil
	}, taskclean.ErrStopped)
	want := filepath.Join(w.task, "briefs") + isNew + strings.Join(names[:20], ", ") + ", and 1 more"
	if message != want {
		t.Errorf("the message is %q, want %q", message, want)
	}
}

func TestSwappedFolderStops(t *testing.T) {
	t.Parallel()
	moved := func(path string) string { return path + "-moved" }
	archiveSwap := func(p string) error { return errors.Join(os.Rename(p, moved(p)), os.Symlink(otherID, p)) }
	tests := []struct {
		name string
		step string
		n    int // the folders are entered in the order task folder, briefs, outputs
		swap func(path string) error
		keep string // a file below the task folder or the work root that must stay
	}{
		{"a folder is a link to a folder next to it", taskclean.StepEnter, 1, func(p string) error {
			return errors.Join(os.Rename(p, moved(p)), os.Symlink(filepath.Base(moved(p)), p))
		}, taskID + "/briefs-moved/brief-developer.md"},
		{"a folder is a link out of the task", taskclean.StepEnter, 1, func(p string) error {
			return errors.Join(os.Rename(p, moved(p)), os.Symlink("../../"+otherID+"/briefs", p))
		}, taskID + "/briefs-moved/brief-developer.md"},
		{"a folder is another real folder", taskclean.StepEnter, 1, func(p string) error {
			const name = "brief-developer.md"
			return errors.Join(os.Rename(p, moved(p)), os.Mkdir(p, 0o750),
				os.Rename(filepath.Join(moved(p), name), filepath.Join(p, name)))
		}, taskID + "/" + briefFile},
		{"the task folder is a link to another task", taskclean.StepOpen, 0, func(p string) error {
			return errors.Join(os.Rename(p, moved(p)), os.Symlink(otherID, p))
		}, otherID + "/" + briefFile},
		{"the task folder is a link to itself with another name", taskclean.StepOpen, 0, func(p string) error {
			return errors.Join(os.Rename(p, moved(p)), os.Symlink(filepath.Base(moved(p)), p))
		}, taskID + "-moved/" + briefFile},
		{"the task folder is another real folder", taskclean.StepOpen, 0, func(p string) error {
			return errors.Join(os.Rename(p, moved(p)), os.Rename(filepath.Join(filepath.Dir(p), otherID), p))
		}, taskID + "/" + briefFile},
		{
			"archive/ is a link to another task before the check", taskclean.StepOpen, 1, archiveSwap,
			archive + "-moved/" + oldID + "/findings.md",
		},
		{
			"archive/ is a link to another task before the first copy", taskclean.StepOpen, 3, archiveSwap,
			archive + "-moved/" + oldID + "/findings.md",
		},
	}
	compared := testutil.CountCases(t, 8)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newWorld(t, taskFiles())
			keep := filepath.Join(w.root, tc.keep)
			mustStop(t, w, tc.step, tc.n, tc.swap, nil)
			if !exists(keep) {
				t.Errorf("%s is lost", keep)
			}
			wrote := exists(w.archived("")) || exists(filepath.Join(w.root, otherID, taskID))
			if tc.step == taskclean.StepOpen && wrote {
				t.Error("the run wrote an archive")
			}
		})
	}
}

func TestChangedFileStays(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(w *world, path string) error
		want   string // the file after the run
	}{
		{"the file changes", func(_ *world, p string) error {
			return os.WriteFile(p, []byte("BRIEF\n"), 0o600)
		}, "BRIEF\n"},
		{"its copy changes", func(w *world, _ string) error {
			return os.WriteFile(w.archived(briefFile), []byte("BRIEF\n"), 0o600)
		}, briefText},
		{"its copy is gone", func(w *world, _ string) error { return os.Remove(w.archived(briefFile)) }, briefText},
		{"it becomes a link to the same text", func(_ *world, p string) error {
			return errors.Join(os.Rename(p, p+"-moved"), os.Symlink(filepath.Base(p)+"-moved", p))
		}, briefText},
		{"it becomes another file with the same text", func(_ *world, p string) error {
			return errors.Join(os.Rename(p, p+"-moved"), os.WriteFile(p, []byte(briefText), 0o600))
		}, briefText},
	}
	compared := testutil.CountCases(t, 5)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newWorld(t, taskFiles())
			before := w.outside(t)
			// The first removal is the file of briefs/.
			change := func(p string) error { return tc.change(w, p) }
			mustStop(t, w, taskclean.StepRemove, 0, change, taskclean.ErrStopped)
			if path := filepath.Join(w.task, briefFile); !exists(path) || text(t, path) != tc.want {
				t.Errorf("%s is lost or changed, want %q", path, tc.want)
			}
			same(t, "outside", w.outside(t), before)
		})
	}
}
