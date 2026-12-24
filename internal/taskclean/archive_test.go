// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

// keptCase is a file of the archive that a run must not change.
type keptCase struct {
	name   string
	before func(tb testing.TB, w *world) // the archive before the run
	step   string
	act    func(w *world) error // runs before the first such step
	stops  bool                 // the run stops, and the task folder stays
	file   string               // of the archive
	want   string
}

func TestArchiveIsNeverOverwritten(t *testing.T) {
	t.Parallel()
	hand := func(w *world) string { return w.archived("notes-by-hand.md") }
	oldRecord := "run 2026-12-11T10:00:00Z agent-team 1\n"
	tests := []keptCase{
		{
			name: "a file comes between the check and the copy", step: taskclean.StepLink,
			act: func(w *world) error {
				return errors.Join(os.MkdirAll(filepath.Dir(w.archived(briefFile)), 0o750),
					os.WriteFile(w.archived(briefFile), []byte(otherText), 0o600))
			},
			stops: true, file: briefFile, want: otherText,
		},
		{
			name: "a cleanup.part that is linked is left from a stop",
			before: func(tb testing.TB, w *world) {
				tb.Helper()
				put(tb, hand(w), otherText)
				check(tb, os.Link(hand(w), w.archived(partFile)))
			},
			file: "notes-by-hand.md", want: otherText,
		},
		{
			name: "a cleanup.part comes before the copy", step: taskclean.StepCopy,
			before: func(tb testing.TB, w *world) { tb.Helper(); put(tb, hand(w), otherText) },
			act:    func(w *world) error { return os.Link(hand(w), w.archived(partFile)) },
			stops:  true, file: "notes-by-hand.md", want: otherText,
		},
		{
			name:   "a record of an earlier run",
			before: func(tb testing.TB, w *world) { tb.Helper(); put(tb, w.archived(record1), oldRecord) },
			file:   record1, want: oldRecord,
		},
		{
			name: "a record comes before this run writes its own", step: taskclean.StepRecord,
			act:  func(w *world) error { return os.WriteFile(w.archived(record1), []byte(oldRecord), 0o600) },
			file: record1, want: oldRecord,
		},
		{
			name:   "a file that is there with the same text",
			before: func(tb testing.TB, w *world) { tb.Helper(); put(tb, w.archived(briefFile), briefText) },
			file:   briefFile, want: briefText,
		},
	}
	compared := testutil.CountCases(t, 6)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newWorld(t, taskFiles())
			if tc.before != nil {
				tc.before(t, w)
			}
			ran := false
			_, err := w.clean(t, onStep(tc.step, 0, func(string) error {
				ran = true
				return tc.act(w)
			}))
			if ran != (tc.act != nil) {
				t.Errorf("the act ran: %t", ran)
			}
			tc.check(t, w, err)
		})
	}
}

// check looks at the world after a run that ended with err.
func (tc *keptCase) check(t *testing.T, w *world, err error) {
	t.Helper()
	if (err != nil) != tc.stops || exists(w.task) != tc.stops {
		t.Fatalf("err = %v, the task folder is there: %t, want a stop: %t", err, exists(w.task), tc.stops)
	}
	if got := text(t, w.archived(tc.file)); got != tc.want {
		t.Errorf("%s is %q, want %q", tc.file, got, tc.want)
	}
	if !tc.stops && exists(w.archived(partFile)) {
		t.Error("cleanup.part is left")
	}
}

func TestArchiveHasEachFile(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	script := filepath.Join(w.task, "outputs", "run.sh")
	put(t, script, "#!/bin/sh\n")
	check(t, os.Chmod(script, 0o500)) //nolint:gosec // the test needs the x bit
	before := w.outside(t)
	want := files(snapshot(t, w.task))
	w.mustClean(t, done)
	same(t, "the archive", files(snapshot(t, w.archived(""))), want)
	same(t, "outside", w.outside(t), before)
	if exists(w.task) {
		t.Error("the task folder is still there")
	}
	info, err := os.Stat(w.archived("outputs/run.sh"))
	if err != nil || info.Mode()&0o700 != 0o700 {
		t.Errorf("err = %v, info %v: want a copy of the script with the x bit and the write bit", err, info)
	}
	record := strings.Split(text(t, w.archived(record1)), "\n")
	// 1 line run, 7 lines file, 1 line result, and the end of the last line.
	if len(record) != 10 || !strings.HasPrefix(record[0], "run 2") || !strings.HasPrefix(record[8], "result done 2") {
		t.Errorf("the record is %q", record)
	}
	line := fmt.Sprintf("file %x 6 %q", sha256.Sum256([]byte(briefText)), briefFile)
	if !slices.Contains(record, line) {
		t.Errorf("the record has no line %q: %q", line, record)
	}
	w.mustClean(t, nothing)
	if exists(w.archived(record2)) {
		t.Error("a run with nothing to do wrote a record")
	}
}

// TestNoCopyOfAChangedFile changes a file between the check and its copy. The
// archive must not get the new text under the name of the file.
func TestNoCopyOfAChangedFile(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	mustStop(t, w, taskclean.StepCopy, 0, func(path string) error {
		return os.WriteFile(path, []byte(otherText), 0o600)
	}, taskclean.ErrStopped)
	if text(t, filepath.Join(w.task, briefFile)) != otherText || exists(w.archived(briefFile)) {
		t.Error("the changed file has a copy, or another file changed")
	}
}

func TestSyncBeforeRemoval(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	files, folders, removed := 0, 0, 0
	_, err := w.clean(t, taskclean.Hooks{
		Sync: func(f *os.File) error {
			if isFolder(f.Name()) {
				folders++
			} else {
				files++
			}
			return nil
		},
		Before: func(step, path string) error {
			if step != taskclean.StepRemove {
				return nil
			}
			removed++
			// 6 copies and the record; the work root, archive/, archive/<id>/
			// and its 3 folders.
			if files != 7 || folders != 6 {
				t.Errorf("%s: synced %d files and %d folders before it, want 7 and 6", path, files, folders)
			}
			return nil
		},
	})
	check(t, err)
	if removed != removals {
		t.Errorf("%d removals, want %d", removed, removals)
	}
	if files != 8 || folders != 6 {
		t.Errorf("synced %d files and %d folders, want 8 and 6: only the record after the removals", files, folders)
	}
}

func TestSyncFails(t *testing.T) {
	t.Parallel()
	for n := range 13 {
		w := newWorld(t, taskFiles())
		before := snapshot(t, w.task)
		_, err := w.clean(t, taskclean.Hooks{Sync: func(*os.File) error {
			n--
			if n == -1 {
				return errStop
			}
			return nil
		}})
		if !errors.Is(err, errStop) {
			t.Errorf("err = %v, want the error of the sync", err)
		}
		same(t, "the task folder", snapshot(t, w.task), before)
	}
}
