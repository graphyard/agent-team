// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
)

// stopAt returns a hook that stops the run before step n, counted from 0.
func stopAt(n int) taskclean.Hooks {
	return taskclean.Hooks{Before: func(string, string) error {
		n--
		if n == -1 {
			return errStop
		}
		return nil
	}}
}

// cutWriter writes the first left bytes and then stops the run.
type cutWriter struct {
	w    io.Writer
	left int
}

func (c *cutWriter) Write(p []byte) (int, error) {
	if len(p) <= c.left {
		c.left -= len(p)
		return c.w.Write(p) //nolint:wrapcheck // the test compares the error
	}
	n, err := c.w.Write(p[:c.left])
	c.left -= n
	return n, errors.Join(err, errStop)
}

// goesOn stops the cleanup of w with the hooks h, runs it again, and compares
// the end with the end of a run that did not stop.
func goesOn(t *testing.T, w *world, what string, h taskclean.Hooks, want map[string]string) {
	t.Helper()
	before := w.outside(t)
	_, err := w.clean(t, h)
	if !errors.Is(err, errStop) {
		t.Fatalf("%s: err = %v, want the stop", what, err)
	}
	out, err := w.clean(t, taskclean.Hooks{})
	if err != nil {
		t.Fatalf("%s: the second run: %v", what, err)
	}
	if !strings.Contains(out, done) && !strings.Contains(out, nothing) {
		t.Errorf("%s: the second run says %q", what, out)
	}
	if exists(w.task) {
		t.Errorf("%s: the task folder is there", what)
	}
	same(t, what+": the archive", files(snapshot(t, w.archived(""))), want)
	same(t, what+": outside", w.outside(t), before)
	w.mustClean(t, nothing)
}

func TestStopAndGoOn(t *testing.T) {
	t.Parallel()
	build := func() *world { return newWorld(t, taskFiles()) }
	list := events(t, build)
	want := taskFiles()
	for name, content := range want {
		want[name] = "file " + content
	}
	// The task folder is opened one time, archive/ in each of the two checks
	// and before the first copy, and then archive/<id>/: 5. The part file of an
	// earlier run: 1. For each of 6 files copy, link and part: 18. The record,
	// its link and its part: 3. Each of 4 folders is entered two times: 8. The
	// removals: 10. The result and the end: 2.
	if len(list) != 47 {
		t.Errorf("%d steps, want 47: %q", len(list), list)
	}
	for n, event := range list {
		goesOn(t, build(), "a stop before "+event, stopAt(n), want)
	}
}

// TestStopInTheRecord stops at each byte of a record and of its line result.
func TestStopInTheRecord(t *testing.T) {
	t.Parallel()
	build := func() *world { return newWorld(t, map[string]string{taskBrief: "x\n"}) }
	reference := build()
	reference.mustClean(t, done)
	record, result, found := strings.Cut(text(t, reference.archived(record1)), "result ")
	if !found || strings.Count(record, "\n") != 2 {
		t.Fatalf("the record is %q", record)
	}
	stops := 0
	for _, part := range []struct {
		step string
		size int
	}{{taskclean.StepRecord, len(record)}, {taskclean.StepResult, len("result ") + len(result)}} {
		for cut := range part.size {
			goesOn(t, build(), part.step+", byte "+strconv.Itoa(cut), taskclean.Hooks{
				Writer: func(step string, w io.Writer) io.Writer {
					if step == part.step {
						return &cutWriter{w: w, left: cut}
					}
					return w
				},
			}, map[string]string{taskBrief: "file x\n"})
			stops++
		}
	}
	if stops != len(record)+len("result ")+len(result) || stops < 150 {
		t.Errorf("%d stops, want one for each of the bytes of the record", stops)
	}
}

func TestCanceledContext(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	ctx, cancel := context.WithCancel(t.Context())
	h := onStep(taskclean.StepRemove, 3, func(string) error { cancel(); return nil })
	err := taskclean.RunWith(ctx, io.Discard, w.options(), h)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want the error of the context", err)
	}
	if !exists(w.task) {
		t.Error("the task folder is gone")
	}
	w.mustClean(t, done)
}
