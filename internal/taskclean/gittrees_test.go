// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"context"
	"errors"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

// TestStopAndGoOnWithGit stops a run before each step from the record on, on a
// worktree with a filter and behind a link. Its list names more than its
// .gitignore, and cache/ is ignored only by a .gitignore of its own. A stop
// before the record leaves everything of git as it was, and TestStopAndGoOn has
// those stops.
func TestStopAndGoOnWithGit(t *testing.T) {
	t.Parallel()
	build := func() *world {
		w := newFilteredWorld(t, widerList())
		coverageOut(t, w)
		put(t, w.tree("cache/"+gitIgnore), "*\n")
		put(t, w.tree("cache/data/made"), "built\n")
		put(t, w.tree("cache/made"), "built\n")
		w.useLink(t)
		return w
	}
	want := wantArchive()
	list := events(t, build)
	isRecord := func(event string) bool { return strings.HasPrefix(event, taskclean.StepRecord+" ") }
	first := slices.IndexFunc(list, isRecord)
	// 24 steps come before the record. The task folder has 23 steps from the
	// record on, and worktrees/ 3 more: two entries and its removal. The worktree
	// has 16 files with .git, and 9 folders. For it, worktrees/ is entered one
	// time, each folder two times, and its top once more for .git: 20. The
	// removals: 25. The commit, the entry in the repository and the branch: 3.
	const stops = 23 + 3 + 20 + 25 + 3
	if first != 24 || len(list) != first+stops {
		t.Fatalf("%d steps, the record is step %d; want %d and 24: %q", len(list), first, 24+stops, list)
	}
	compared := testutil.CountCases(t, stops)
	for n := first; n < len(list); n++ {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := build()
			before, refsBefore := w.outside(t), refs(t, w.project)
			goesOn(t, w, "a stop before "+list[n], stopAt(n), want)
			w.mustEnd(t, before, refsBefore, branchRef)
		})
	}
}

// gitCalls is the count of the git commands in the cleanup of a new git world:
// 21 in each of the two checks, 1 for the list of the rebuilt files, and 5 in
// the removal.
const gitCalls = 48

// failGit returns a hook in which act decides about the n-th git command,
// counted from 0. act returns other arguments for it.
func failGit(n int, act func(args []string) []string) taskclean.Hooks {
	return taskclean.Hooks{Git: func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		if n == 0 {
			args = act(args)
		}
		n--
		return gitCommand(ctx, dir, args...)
	}}
}

// TestGitFails makes each git command of a run fail one time. The run must stop
// with an error, and the next run must end.
func TestGitFails(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, gitCalls)
	reference := newGitWorld(t, nil)
	calls := 0
	_, err := reference.clean(t, taskclean.Hooks{Git: func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		calls++
		return gitCommand(ctx, dir, args...)
	}})
	if err != nil || calls != gitCalls {
		t.Fatalf("err = %v after %d git commands, want %d", err, calls, gitCalls)
	}
	for n := range gitCalls {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newGitWorld(t, nil)
			before, refsBefore := w.outside(t), refs(t, w.project)
			var failed []string
			h := failGit(n, func(args []string) []string {
				failed = args
				return []string{"--no-such-option"}
			})
			_, err := w.clean(t, h)
			if err == nil || !strings.Contains(err.Error(), "no-such-option") {
				t.Errorf("git %q failed, and the run ended with %v", failed, err)
			}
			if errors.Is(err, taskclean.ErrRefused) && (!exists(w.tree(deepFile)) || exists(w.archived(""))) {
				t.Errorf("git %q failed, and the run says that nothing changed", failed)
			}
			w.mustClean(t, done)
			w.mustEnd(t, before, refsBefore, branchRef)
		})
	}
}

// onGit returns a hook that calls act before each git command whose arguments
// have the text command. act returns the arguments that git gets.
func onGit(command string, act func(args []string) []string) taskclean.Hooks {
	return taskclean.Hooks{Git: func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		if strings.Contains(strings.Join(args, " "), command) {
			args = act(args)
		}
		return gitCommand(ctx, dir, args...)
	}}
}

// TestGitAnswers gives the check an answer of git that it cannot use. The run is
// refused, and the next run ends.
func TestGitAnswers(t *testing.T) {
	t.Parallel()
	const moved, ignored = "home/moved", "a.log"
	tests := []struct {
		name, command string
		act           func(w *world, args []string) []string
		text          string
	}{
		{"the folder of git goes", "ls-remote", func(w *world, args []string) []string {
			check(t, os.Rename(w.adminDir(), filepath.Join(w.base, moved)))
			return args
		}, "the repository has no folder for this worktree"},
		{"no blob", "cat-file --batch", func(*world, []string) []string {
			return []string{"version"}
		}, "read a blob: "},
		{"no list of the ignored files", "--others --exclude-standard", func(*world, []string) []string {
			return []string{"--no-such-option"}
		}, "no-such-option"},
	}
	compared := testutil.CountCases(t, 3)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newGitWorld(t, nil)
			before, refsBefore := w.outside(t), refs(t, w.project)
			put(t, w.tree(ignored), "x\n")
			_, err := w.clean(t, onGit(tc.command, func(args []string) []string { return tc.act(w, args) }))
			if !errors.Is(err, taskclean.ErrRefused) || !strings.Contains(err.Error(), tc.text) {
				t.Errorf("err = %v, want a refusal with %q", err, tc.text)
			}
			if exists(filepath.Join(w.base, moved)) {
				check(t, os.Rename(filepath.Join(w.base, moved), w.adminDir()))
			}
			check(t, os.Remove(w.tree(ignored)))
			w.mustClean(t, done)
			w.mustEnd(t, before, refsBefore, branchRef)
		})
	}
}

// TestCanceledInGit ends the context right before a git command. A command that
// changes the repository still ends its work, and the run stops after it.
func TestCanceledInGit(t *testing.T) {
	t.Parallel()
	const forget = "worktree remove"
	tests := []struct {
		command string
		ends    bool
	}{{"ls-remote", false}, {"--work-tree=", false}, {"status", false}, {forget, true}}
	compared := testutil.CountCases(t, 4)
	for _, tc := range tests {
		t.Run(tc.command, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newGitWorld(t, nil)
			before, refsBefore := w.outside(t), refs(t, w.project)
			ctx, cancel := context.WithCancel(t.Context())
			h := onGit(tc.command, func(args []string) []string {
				cancel()
				return args
			})
			h.TempDir = w.base
			err := taskclean.RunWith(ctx, io.Discard, w.options(), h)
			if !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v, want the error of the context", err)
			}
			if known := strings.Contains(git(t, w.project, "worktree", "list"), w.task); known == tc.ends {
				t.Errorf("git knows the worktree: %t, want %t", known, !tc.ends)
			}
			w.mustClean(t, done)
			w.mustEnd(t, before, refsBefore, branchRef)
		})
	}
}

// TestGitOutOfTheProcessGroup looks at the commands of git that change
// something. The terminal sends ctrl+c to each process of its group.
func TestGitOutOfTheProcessGroup(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	changing := map[string]*exec.Cmd{}
	_, err := w.clean(t, taskclean.Hooks{Git: func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		cmd := gitCommand(ctx, dir, args...)
		if args[0] == "update-ref" || args[0] == "worktree" && args[1] == "remove" {
			changing[args[0]] = cmd
		}
		return cmd
	}})
	check(t, err)
	if len(changing) != 2 {
		t.Fatalf("%d commands, want 2", len(changing))
	}
	for name, cmd := range changing {
		if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setpgid {
			t.Errorf("git %s runs in the process group of the test", name)
		}
	}
}

// gitTree says how one generated world with git looks, and what happens in the
// middle of its cleanup.
type gitTree struct {
	two, filter, link, ignoresIndex bool
	ignored                         []string
	kind                            change
	at                              int
}

func newGitTree(choose chooser) gitTree {
	names := []string{"top", "a b", "sub/deep", `q"q/x`, "ü/y/z"}
	g := gitTree{
		two: choose(3) == 0, filter: choose(3) == 0, link: choose(3) == 0, ignoresIndex: choose(2) == 0,
		kind: change(choose(int(changes))), at: choose(24),
	}
	for range 1 + choose(3) {
		g.ignored = append(g.ignored, "bin/"+names[choose(len(names))]+strconv.Itoa(choose(9)))
	}
	return g
}

// TestGeneratedGitTrees cleans up worktrees of real repositories with one change
// in the middle. Nothing outside changes, and each file that is gone has a copy.
func TestGeneratedGitTrees(t *testing.T) {
	t.Parallel()
	const trees = 24
	random := rand.New(rand.NewPCG(20261224, 2)) //nolint:gosec // the trees must be the same in each run
	count := map[string]int{}
	var kinds [changes]int
	compared := testutil.CountCases(t, trees)
	for n := range trees {
		g := newGitTree(random.IntN)
		kinds[g.kind]++
		for name, is := range map[string]bool{
			"two": g.two, "filter": g.filter, "linked": g.link, "ignores": g.ignoresIndex, "not": !g.ignoresIndex,
		} {
			if is {
				count[name]++
			}
		}
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			t.Parallel()
			defer compared()
			cleanGitTree(t, &g)
		})
	}
	want := map[string]int{"two": 7, "filter": 7, "linked": 7, "ignores": 12, "not": 12}
	if !maps.Equal(count, want) {
		t.Errorf("the trees are %v, want %v", count, want)
	}
	if want := [changes]int{4, 6, 3, 5, 6}; kinds != want {
		t.Errorf("the trees of each change are %v, want %v", kinds, want)
	}
}

// buildGitTree makes the world of g.
func buildGitTree(t *testing.T, g *gitTree) *world {
	t.Helper()
	extra := map[string]string{}
	if g.ignoresIndex {
		extra[gitIgnore] = projectFiles()[gitIgnore] + ".codegraph/\n"
	}
	var w *world
	if g.filter {
		w = newFilteredWorld(t, extra)
	} else {
		w = newGitWorld(t, extra)
	}
	if g.two {
		newRepository(t, w.other(), projectFiles())
		w.addTree(t, w.other())
	}
	for _, name := range g.ignored {
		put(t, w.tree(name), "built\n")
	}
	if g.link {
		w.useLink(t)
	}
	return w
}

func cleanGitTree(t *testing.T, g *gitTree) {
	t.Helper()
	w := buildGitTree(t, g)
	before, refsBefore, otherBefore := w.outside(t), refs(t, w.project), g.otherRefs(t, w)
	h, happened := disturb(w, g.kind, g.at), false
	act, left := h.Before, g.at
	h.Before = func(step, path string) error {
		if step == taskclean.StepRemove {
			happened = happened || left == 0
			left--
		}
		return act(step, path)
	}
	_, err := w.clean(t, h)
	if errors.Is(err, errStop) {
		_, err = w.clean(t, taskclean.Hooks{})
	}
	calm := g.kind == changeNone || g.kind == changeStop || !happened
	if calm && err != nil || !calm && err == nil && g.kind != changeContent {
		t.Fatalf("%+v: err = %v, and the change happened: %t", *g, err, happened)
	}
	if err == nil {
		w.mustEnd(t, before, refsBefore, branchRef)
	}
	after := notGit(w.outside(t))
	maps.DeleteFunc(after, func(path, _ string) bool { return strings.Contains(path, taskID+"-moved") })
	same(t, "outside", after, notGit(before))
	noneLost(t, w)
	got := slices.DeleteFunc(slices.Concat(refs(t, w.project), g.otherRefs(t, w)), isTaskBranch)
	want := slices.DeleteFunc(slices.Concat(refsBefore, otherBefore), isTaskBranch)
	if !slices.Equal(got, want) {
		t.Errorf("the refs are %q, want %q", got, want)
	}
}

// otherRefs returns the refs of the second repository of w, when g has one.
func (g *gitTree) otherRefs(tb testing.TB, w *world) []string {
	tb.Helper()
	if !g.two {
		return nil
	}
	return refs(tb, w.other())
}
