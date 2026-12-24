// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// gitStops runs a git command that must stop in the middle with an error.
func gitStops(tb testing.TB, dir string, args ...string) {
	tb.Helper()
	cmd := gitCommand(tb.Context(), dir, args...)
	cmd.Env = testutil.GitEnv()
	out, err := cmd.CombinedOutput()
	if _, ok := errors.AsType[*exec.ExitError](err); !ok {
		tb.Fatalf("git %q: err = %v, want a stop: %s", args, err, out)
	}
}

// commitWork commits a text of the work file on the branch that dir has.
func commitWork(tb testing.TB, dir, content string) {
	tb.Helper()
	put(tb, filepath.Join(dir, workFile), content)
	git(tb, dir, "add", workFile)
	git(tb, dir, "commit", "-q", "-m", content)
}

// withSides gives the task branch three landed texts of the work file, and makes
// the branches side1 and side2 with other ones. So each change of a side, and
// each revert of an older text, is a conflict.
func withSides(tb testing.TB, dir string) {
	tb.Helper()
	commitWork(tb, dir, "two\n")
	commitWork(tb, dir, "three\n")
	start := git(tb, dir, "rev-parse", "--abbrev-ref", "HEAD")
	for _, side := range []string{"side1", "side2"} {
		git(tb, dir, "checkout", "-q", "-b", side, start+"~1")
		commitWork(tb, dir, side+"\n")
	}
	git(tb, dir, "checkout", "-q", start)
	land(tb, dir)
}

// solve ends a conflict with the text of the commit, so git status is empty.
func solve(tb testing.TB, dir string) {
	tb.Helper()
	git(tb, dir, "checkout", "-q", "HEAD", "--", workFile)
}

// goByHand commits in the middle of a list of commits, and lands the commit.
func goByHand(tb testing.TB, dir string) {
	tb.Helper()
	git(tb, dir, "commit", "-q", "--allow-empty", "-m", "by hand")
	land(tb, dir)
}

// stopped returns the setup of a git command that stops in a conflict, which the
// user then solves.
func stopped(args ...string) func(testing.TB, *world) {
	return func(tb testing.TB, w *world) {
		tb.Helper()
		withSides(tb, w.tree(""))
		gitStops(tb, w.tree(""), args...)
		solve(tb, w.tree(""))
	}
}

// openList returns the setup of a list of commits after a commit by hand in its
// middle. git then has no CHERRY_PICK_HEAD and no REVERT_HEAD.
func openList(args ...string) func(testing.TB, *world) {
	return func(tb testing.TB, w *world) {
		tb.Helper()
		stopped(args...)(tb, w)
		goByHand(tb, w.tree(""))
	}
}

// openStates are the open states of git in a worktree. git makes each one, and
// git status names no file in it.
func openStates() []treeCase {
	const patches, list = "BASETREE has an open rebase or am", "BASETREE has an open list of cherry-picks or reverts"
	return []treeCase{
		{name: "a merge", make: func(tb testing.TB, w *world) {
			tb.Helper()
			withSides(tb, w.tree(""))
			git(tb, w.tree(""), "merge", "-q", "-s", "ours", "--no-commit", "side1")
		}, texts: "BASETREE has an open merge"},
		{name: "changes that a merge put aside", make: func(tb testing.TB, w *world) {
			tb.Helper()
			withSides(tb, w.tree(""))
			put(tb, w.tree(deepFile), otherText)
			git(tb, w.tree(""), "merge", "-q", "-s", "ours", "--squash", "--autostash", "side1")
		}, texts: "BASETREE has an open autostash of a merge"},
		{name: "a rebase", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "-c", "sequence.editor=echo break >", "rebase", "-q", "-i", "HEAD~1")
		}, texts: "BASETREE has an open rebase"},
		{name: "a rebase with patches", make: stopped("rebase", "-q", "--apply", "side1"), texts: patches},
		{name: "an am", make: func(tb testing.TB, w *world) {
			tb.Helper()
			withSides(tb, w.tree(""))
			patch := filepath.Join(w.base, "home", "x.patch")
			git(tb, w.tree(""), "format-patch", "-q", "-1", "--output="+patch, "side1")
			gitStops(tb, w.tree(""), "am", "-q", patch)
		}, texts: patches},
		{name: "a cherry-pick", make: stopped("cherry-pick", "side1"), texts: "BASETREE has an open cherry-pick"},
		{name: "a revert", make: stopped("revert", "--no-edit", "HEAD~1"), texts: "BASETREE has an open revert"},
		{name: "a list of cherry-picks", make: openList("cherry-pick", "side1", "side2"), texts: list},
		{name: "a list of reverts", make: openList("revert", "--no-edit", "HEAD~1", "HEAD~2"), texts: list},
		{name: "a bisect", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "bisect", "start")
		}, texts: "BASETREE has an open bisect"},
		{name: "a merge of notes", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "notes", "add", "-m", "ours")
			git(tb, w.tree(""), "notes", "--ref=other", "add", "-m", "theirs")
			gitStops(tb, w.tree(""), "notes", "merge", "other")
		}, texts: "BASETREE has an open merge of notes"},
	}
}

// TestOpenWork lets git make each open state, with each format of its refs: only
// the format "files" has a file for CHERRY_PICK_HEAD.
func TestOpenWork(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 2*11)
	for _, format := range []string{"files", "reftable"} {
		for _, tc := range openStates() {
			t.Run(format+", "+tc.name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				tc.rules, tc.init = []int{23}, []string{"--ref-format=" + format}
				runTree(t, &tc, nil)
			})
		}
	}
}

// TestNoOpenWork has states that look like open work, and end in a cleanup.
func TestNoOpenWork(t *testing.T) {
	t.Parallel()
	tests := []treeCase{
		{name: "the format reftable", init: []string{"--ref-format=reftable"}},
		{name: "a list that ended", make: func(tb testing.TB, w *world) {
			tb.Helper()
			openList("cherry-pick", "side1", "side2")(tb, w)
			gitStops(tb, w.tree(""), "cherry-pick", "--continue")
			solve(tb, w.tree(""))
			goByHand(tb, w.tree(""))
		}},
		{name: "a cherry-pick in the main checkout", make: func(tb testing.TB, w *world) {
			tb.Helper()
			withSides(tb, w.tree(""))
			git(tb, w.project, "merge", "-q", "--ff-only", branch)
			gitStops(tb, w.project, "cherry-pick", "side1")
		}},
	}
	compared := testutil.CountCases(t, 3)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			runTree(t, &tc, nil, branchRef)
		})
	}
}
