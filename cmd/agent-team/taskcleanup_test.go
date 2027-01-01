// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// Names that the cleanup tests use more than once.
const (
	applyFlag  = "--apply"
	cleanupID  = "2026-12-11-login"
	cleanupCmd = "cleanup"
)

// cleanupWorld is a project in no repository, with a task folder.
type cleanupWorld struct {
	env  environment
	task string
}

func newCleanupWorld(t *testing.T) *cleanupWorld {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, data := filepath.Join(base, "proj"), filepath.Join(base, "data", "agent-team")
	// The command reads no lock file and no library.
	write(t, filepath.Join(root, project.DirName, "project.yaml"), "{}\n")
	w := &cleanupWorld{
		env:  environment{dir: root, dataDir: data},
		task: filepath.Join(resolve.WorkRoot(data, root, "default"), cleanupID),
	}
	write(t, filepath.Join(w.task, fileTaskBrief), goodTaskBrief)
	return w
}

func (w *cleanupWorld) exec(ctx context.Context, args ...string) result {
	var out, errb bytes.Buffer
	code := run(ctx, append([]string{taskCmd, cleanupCmd}, args...), &out, &errb, w.env)
	return result{code, out.String(), errb.String()}
}

// isThere reports whether path exists.
func isThere(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestTaskCleanup(t *testing.T) {
	t.Parallel()
	w := newCleanupWorld(t)
	archived := filepath.Join(filepath.Dir(w.task), "archive", cleanupID)

	r := w.exec(t.Context(), w.task)
	const next = "to do this, run the command again with --apply\n"
	if r.code != 0 || r.stderr != "" || !strings.HasSuffix(r.stdout, next) || !isThere(w.task) || isThere(archived) {
		t.Fatalf("the plan: %+v, the archive is there: %t", r, isThere(archived))
	}
	plan := strings.TrimSuffix(r.stdout, next)

	r = w.exec(t.Context(), applyFlag, w.task)
	want := plan + "cleanup done: the archive is " + archived + "\n"
	if r.code != 0 || r.stderr != "" || r.stdout != want || isThere(w.task) {
		t.Fatalf("the cleanup: %+v, want %q", r, want)
	}
	if !isThere(filepath.Join(archived, fileTaskBrief)) || !isThere(filepath.Join(archived, "cleanup-1.txt")) {
		t.Error("the archive has no copy or no record")
	}

	r = w.exec(t.Context(), applyFlag, w.task)
	if r.code != 0 || r.stderr != "" || r.stdout != "nothing to do: the archive is "+archived+"\n" {
		t.Errorf("the run after the end: %+v", r)
	}
}

func TestTaskCleanupFails(t *testing.T) {
	t.Parallel()
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	cases := []struct {
		name string
		ctx  context.Context //nolint:containedctx // the context is the case
		dir  func(task string) string
		want string
	}{
		{"a refusal", t.Context(), filepath.Dir, "is not a task ID\n"},
		{"no such task", t.Context(), func(task string) string { return task + "-x" }, "no record of its cleanup\n"},
		{"ctrl+c", canceled, filepath.Clean, "context canceled\n"},
	}
	compared := testutil.CountCases(t, 3)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newCleanupWorld(t)
			r := w.exec(c.ctx, applyFlag, c.dir(w.task))
			if r.code != 1 || r.stdout != "" || !strings.HasPrefix(r.stderr, "agent-team: ") ||
				!strings.Contains(r.stderr, c.want) || !isThere(w.task) {
				t.Errorf("%+v, want code 1 and %q", r, c.want)
			}
		})
	}
}

// TestTaskCleanupDefaults runs the command as a user does: in the project, with
// the data folder of the user. With no home folder there is none, and a removed
// working folder has no project.
func TestTaskCleanupDefaults(t *testing.T) {
	// Not parallel: t.Chdir and t.Setenv change the process.
	w := newCleanupWorld(t)
	t.Chdir(w.env.dir)
	t.Setenv("XDG_DATA_HOME", filepath.Dir(w.env.dataDir))
	w.env = environment{}
	r := w.exec(t.Context(), w.task)
	if r.code != 0 || r.stderr != "" || !strings.Contains(r.stdout, fileTaskBrief) {
		t.Errorf("the plan: %+v", r)
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "")
	r = w.exec(t.Context(), applyFlag, w.task)
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "HOME") || !isThere(w.task) {
		t.Errorf("with no home folder: %+v", r)
	}
	gone := filepath.Join(filepath.Dir(w.task), "gone")
	err := os.Mkdir(gone, dirPerm)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(gone)
	remove(t, gone)
	dir, err := os.Getwd()
	if err == nil {
		t.Skipf("this system still names the removed working folder %s, so the command does not fail on it; "+
			"run it on Linux", dir)
	}
	r = w.exec(t.Context(), applyFlag, w.task)
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "working folder: ") || !isThere(w.task) {
		t.Errorf("in a removed folder: %+v", r)
	}
}

// TestTaskCleanupKeepBranch checks that the flag reaches the cleanup: a branch
// that did not land stops the run only without it.
func TestTaskCleanupKeepBranch(t *testing.T) {
	t.Parallel()
	w := newCleanupWorld(t)
	testutil.Git(t, w.env.dir, "init", "-q")
	testutil.Git(t, w.env.dir, "commit", "-q", "--allow-empty", "-m", "a commit")
	testutil.Git(t, w.env.dir, "branch", "task/"+cleanupID)
	r := w.exec(t.Context(), w.task)
	if r.code != 1 || !strings.Contains(r.stderr, "has no remote origin") {
		t.Errorf("without the flag: %+v", r)
	}
	r = w.exec(t.Context(), w.task, "--keep-branch")
	if r.code != 0 || r.stderr != "" || !strings.Contains(r.stdout, "it stays") {
		t.Errorf("with the flag: %+v", r)
	}
}

func TestTaskCleanupUsage(t *testing.T) {
	t.Parallel()
	w := newCleanupWorld(t)
	const usageLine = "usage: agent-team task cleanup [--apply] [--keep-branch] <task folder>\n"
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no folder", nil, "a task folder is required\n" + usageLine},
		{"an empty folder", []string{""}, "a task folder is required\n" + usageLine},
		{"two folders", []string{w.task, w.task}, `unexpected argument "` + w.task + "\"\n" + usageLine},
		{
			"a flag after two dashes",
			[]string{w.task, dashes, applyFlag},
			"unexpected argument \"--apply\"\n" + usageLine,
		},
		{"an unknown flag", []string{bogusFlag, w.task}, usageLine},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := w.exec(t.Context(), c.args...)
			if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, c.want) || !isThere(w.task) {
				t.Errorf("%+v, want code 2 and %q", r, c.want)
			}
		})
	}
}
