// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

// detach puts the worktree on no branch, with a commit that no ref holds.
func detach(tb testing.TB, w *world) {
	tb.Helper()
	git(tb, w.tree(""), "checkout", "-q", "--detach")
	git(tb, w.tree(""), "commit", "-q", "--allow-empty", "-m", "on no branch")
}

// notLanded puts a commit on the branch that is not in the default branch.
func notLanded(tb testing.TB, w *world) {
	tb.Helper()
	git(tb, w.tree(""), "commit", "-q", "--allow-empty", "-m", "a commit that did not land")
}

// treeGone moves the folder of the worktree away.
func treeGone(tb testing.TB, w *world) {
	tb.Helper()
	w.moveAway(tb, w.tree(""))
}

// noRemote removes the remote of the project.
func noRemote(tb testing.TB, w *world) {
	tb.Helper()
	git(tb, w.project, "remote", "remove", "origin")
}

// worktreeRefusals are the refusals for the places and the states of worktrees.
func worktreeRefusals() []treeCase {
	return []treeCase{
		{name: "a .git file that names nothing", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, filepath.Join(w.task, "worktrees", "x", ".git"), "gitdir: /nowhere\n")
		}, rules: []int{16}, texts: "git rev-parse in |/worktrees/x: "},
		{name: "a worktree with no .git file", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.Remove(w.tree(".git")))
		}, rules: []int{17}, texts: "BASETREE" + noDotGit},
		{name: "a broken repository of the project", make: func(tb testing.TB, w *world) {
			tb.Helper()
			w.moveAway(tb, w.tree(""))
			put(tb, filepath.Join(w.project, ".git", "HEAD"), "x\n")
		}, rules: []int{16}, texts: "git rev-parse in BASEPROJECT: "},
		{name: "a file, a clone and a plain folder", make: func(tb testing.TB, w *world) {
			tb.Helper()
			dir := filepath.Join(w.task, "worktrees")
			put(tb, filepath.Join(dir, "a"), "a\n")
			git(tb, dir, "clone", "-q", w.project+".git", "b")
			put(tb, filepath.Join(dir, "c", "sub", "x"), "x\n")
		}, rules: []int{17, 17, 17}, texts: "/worktrees/a is no worktree that git knows|" +
			"/worktrees/b is no worktree that git knows|/worktrees/c" + noDotGit},
		{name: "a worktree in outputs/", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "worktree", "add", "-q", "--detach", filepath.Join(w.task, "outputs", "x"))
		}, rules: []int{6, 18}, texts: "/outputs/x/src/link is a link|/outputs/x is a worktree outside worktrees/"},
		{name: "a worktree in a worktree", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "worktree", "add", "-q", "--detach", w.tree("bin/x"))
		}, rules: []int{18}, texts: "BASETREE/bin/x is a worktree outside worktrees/"},
		{name: "a .git file in outputs/", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, filepath.Join(w.task, "outputs", "x", ".git"), "gitdir: /nowhere\n")
		}, rules: []int{18}, texts: "/outputs/x is a worktree outside worktrees/"},
		{name: "a locked worktree", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "worktree", "lock", "--reason", "a disk that is away", w.tree(""))
		}, rules: []int{22}, texts: "BASETREE is locked: \"a disk that is away\""},
		{name: "each kind of ref of a worktree", make: func(tb testing.TB, w *world) {
			tb.Helper()
			for _, kind := range []string{"bisect", "rewritten", "worktree"} {
				git(tb, w.tree(""), "update-ref", "refs/"+kind+"/own", "HEAD")
			}
		}, rules: []int{23, 23, 23}, texts: "has an open refs/bisect/own|refs/rewritten/own|refs/worktree/own"},
		{name: "a submodule", make: func(tb testing.TB, w *world) {
			tb.Helper()
			head := git(tb, w.tree(""), "rev-parse", "HEAD")
			git(tb, w.tree(""), "update-index", "--add", "--cacheinfo", "160000,"+head+",libs/sub")
			git(tb, w.tree(""), "commit", "-q", "-m", "a submodule")
			land(tb, w.tree(""))
		}, rules: []int{24}, texts: "BASETREE has the submodule libs/sub"},
		{name: "the repository of a submodule", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, filepath.Join(w.adminDir(), "modules", "old", "HEAD"), "x\n")
		}, rules: []int{24}, texts: "BASETREE has the submodule old"},
		{name: "a gone folder with a staged change", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree(deepFile), otherText)
			git(tb, w.tree(""), "add", deepFile)
			treeGone(tb, w)
		}, rules: []int{27}, texts: "the folder BASETREE is gone, and its index has changes: " + deepFile},
		{name: "a gone folder that is locked", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "worktree", "lock", w.tree(""))
			treeGone(tb, w)
		}, rules: []int{22}, texts: "BASETREE is locked"},
		{name: "a gone folder with an open cherry-pick", make: func(tb testing.TB, w *world) {
			tb.Helper()
			stopped("cherry-pick", "side1")(tb, w)
			treeGone(tb, w)
		}, rules: []int{23}, texts: "BASETREE has an open cherry-pick"},
		{name: "a list that names each file", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, filepath.Join(w.project, ".agent-team", "project.yaml"), "rebuilt_files: [\"bin/\", \"[a-z]*\"]\n")
		}, rules: []int{34}, texts: "rebuilt_files of BASEPROJECT/.agent-team/project.yaml names each file"},
	}
}

// commitRefusals are the refusals for commits, branches and remotes.
func commitRefusals() []treeCase {
	return []treeCase{
		{name: "the branch of a repository above the work root", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.base, "init", "-q", "--template=")
			git(tb, w.base, "commit", "-q", "--allow-empty", "-m", "x")
			git(tb, w.base, "branch", branch)
			put(tb, filepath.Join(w.task, "worktrees", "x", "a"), "a\n")
		}, rules: []int{17}, texts: "/worktrees/x" + noDotGit},
		{name: "the branch is in use in the main checkout", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "checkout", "-q", "--detach")
			git(tb, w.project, "checkout", "-q", branch)
		}, rules: []int{19}, texts: branch + " is in use in BASEPROJECT"},
		{name: "a branch that did not land", make: notLanded, rules: []int{25}, texts: branch +
			" in BASEPROJECT has 1 commits that are not in origin/main: |a commit that did not land"},
		{name: "a commit on no ref", make: detach, rules: []int{26}, texts: "BASETREE is at |, which no branch holds"},
		{name: "a gone folder with a commit that no branch holds", make: func(tb testing.TB, w *world) {
			tb.Helper()
			detach(tb, w)
			treeGone(tb, w)
		}, rules: []int{26}, texts: "BASETREE is at |, which no branch holds"},
		{name: "no remote", make: noRemote, rules: []int{28}, texts: "BASEPROJECT has no remote origin"},
		{name: "two remotes, none is origin", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "remote", "rename", "origin", "a")
			git(tb, w.project, "remote", "add", "b", w.project+".git")
		}, rules: []int{28}, texts: "BASEPROJECT has no remote origin"},
		{name: "a remote with no default branch", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project+".git", "symbolic-ref", "HEAD", "refs/heads/none")
		}, rules: []int{29}, texts: "the remote origin of BASEPROJECT names no default branch"},
		{name: "a remote that is away", make: func(tb testing.TB, w *world) {
			tb.Helper()
			w.moveAway(tb, w.project+".git")
		}, rules: []int{30}, texts: "cannot fetch from the remote origin of BASEPROJECT: "},
		{name: "a branch that is a symbolic ref", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "checkout", "-q", "--detach")
			git(tb, w.project, "branch", "-m", branch, "keep")
			git(tb, w.project, "symbolic-ref", branchRef, "refs/heads/keep")
		}, rules: []int{33}, texts: branch + " in BASEPROJECT is only a name for refs/heads/keep"},
	}
}

func TestGitRefusals(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 15+10)
	for _, tc := range slices.Concat(worktreeRefusals(), commitRefusals()) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			runTree(t, &tc, nil)
		})
	}
}

// TestSecondRepositoryIsNamed has two repositories with a branch of the task. A
// refusal about the second one must name it.
func TestSecondRepositoryIsNamed(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 4)
	for _, tc := range commitRefusals() {
		if !slices.Contains([]int{25, 29, 30, 33}, tc.rules[0]) {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newGitWorld(t, nil)
			newRepository(t, w.other(), projectFiles())
			w.addTree(t, w.other())
			second := *w
			second.project = w.other()
			tc.make(t, &second)
			texts := strings.ReplaceAll(tc.texts, "BASEPROJECT", w.other())
			o := w.options()
			o.Apply = false
			checkRefused(t, w, &refusal{rules: tc.rules, texts: texts}, o, taskclean.Hooks{})
		})
	}
}

// TestNoTemporaryFolder has no place for the list of the rebuilt files.
func TestNoTemporaryFolder(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	before := w.outside(t)
	h := taskclean.Hooks{Git: gitCommand, TempDir: filepath.Join(w.base, "none")}
	err := taskclean.RunWith(t.Context(), &strings.Builder{}, w.options(), h)
	if err == nil {
		t.Fatal("the run did not fail")
	}
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "write the list of the rebuilt files") {
		t.Errorf("err = %v, want the missing folder", err)
	}
	same(t, "outside", notGit(w.outside(t)), notGit(before))
	noneLost(t, w)
}

func TestNoGit(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	hooks := taskclean.Hooks{Git: func(ctx context.Context, dir string, _ ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "no-such-program-of-this-test")
		cmd.Dir = dir
		return cmd
	}}
	checkRefused(t, w, &refusal{rules: []int{15}, texts: "git is not on PATH"}, w.options(), hooks)
	plain := newWorld(t, taskFiles())
	out, err := plain.clean(t, hooks)
	if err != nil || !strings.Contains(out, done) {
		t.Errorf("a task with no repository: %v, output %q", err, out)
	}
}

// TestPlanChangesNoRepository makes the plan of a repository in which git would
// fetch a tag and a branch of a submodule, pack the objects and write the index
// again. As the control, a second plan has a plain git fetch, whose automatic
// maintenance must pack the objects. Else the first plan could not show that it
// starts none.
func TestPlanChangesNoRepository(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	for range 2 {
		git(t, w.project, "commit", "-q", "--allow-empty", "-m", "x")
		git(t, w.project, "repack", "-q", "-d")
	}
	git(t, w.project, "config", "gc.autoPackLimit", "1")
	// Since git 2.54 the default strategy is geometric, which does not read gc.autoPackLimit.
	git(t, w.project, "config", "maintenance.strategy", "gc")
	git(t, w.project, "config", "gc.autoDetach", "false")
	git(t, w.project, "config", "maintenance.autoDetach", "false")
	git(t, w.project, "config", "protocol.file.allow", "always")
	git(t, w.project, "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", w.project+".git", "sub")
	git(t, filepath.Join(w.project, "sub"), "config", "maintenance.autoDetach", "false")
	git(t, w.project, "config", "fetch.recurseSubmodules", "true")
	git(t, w.project+".git", "branch", "late", mainBranch)
	git(t, w.project+".git", "tag", "late", mainBranch)
	old := time.Unix(1_700_000_000, 0)
	check(t, os.Chtimes(w.tree(deepFile), old, old))
	plan := func(h taskclean.Hooks) {
		o := w.options()
		o.Apply = false
		out, err := w.cleanWith(t, o, h)
		if err != nil || !strings.Contains(out, "--apply") {
			t.Errorf("err = %v, output %q", err, out)
		}
	}
	before := snapshot(t, w.base)
	plan(taskclean.Hooks{})
	same(t, "everything", snapshot(t, w.base), before)

	packs := filepath.Join(w.project, ".git", "objects", "pack")
	before = snapshot(t, packs)
	plan(onGit("fetch --quiet", func([]string) []string { return []string{"fetch", "-q"} }))
	if maps.Equal(snapshot(t, packs), before) {
		t.Error("a plain git fetch packs nothing, so the test cannot see the maintenance")
	}
}

// TestNothingToProve removes the remote of a repository in which the task has no
// worktree and no branch.
func TestNothingToProve(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	treeGone(t, w)
	git(t, w.project, "worktree", "prune")
	git(t, w.project, "update-ref", "-d", branchRef)
	noRemote(t, w)
	before, refsBefore := w.outside(t), refs(t, w.project)
	w.mustClean(t, done)
	w.mustEnd(t, before, refsBefore)
}

// goodRepositories are the states of repositories that a cleanup can end.
func goodRepositories() []treeCase {
	return []treeCase{
		{name: "a landed commit", texts: "worktree worktrees/proj 6 files are in commit |, which is in origin/main" +
			"|rebuilt worktrees/proj/.codegraph/ a rebuild makes it again" +
			"|rebuilt worktrees/proj/bin/ a rebuild makes it again|branch " + branch + " "},
		{name: "the main checkout is behind", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "update-ref", "-d", "refs/remotes/origin/main")
			git(tb, w.project, "fetch", "-q")
		}},
		{name: "a gone folder", make: treeGone, texts: "worktree worktrees/proj no file is left, and commit "},
		{name: "a branch with no worktree", make: func(tb testing.TB, w *world) {
			tb.Helper()
			treeGone(tb, w)
			git(tb, w.project, "worktree", "prune")
		}, texts: "branch " + branch + " "},
		{name: "one remote with another name", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "remote", "rename", "origin", "up")
		}, texts: ", which is in up/main"},
		{name: "a remote next to origin", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "remote", "add", "a", w.project+"-none.git")
		}, texts: ", which is in origin/main"},
		{name: "relative paths of git", make: func(tb testing.TB, w *world) {
			tb.Helper()
			link := filepath.Join(w.adminDir(), "gitdir")
			rel, err := filepath.Rel(filepath.Dir(link), w.tree(".git"))
			check(tb, err)
			put(tb, link, rel+"\n")
		}},
		{name: "a list with one file", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, filepath.Join(w.project, ".agent-team", "project.yaml"), "rebuilt_files: [\"bin/\", \"*.log\"]\n")
			put(tb, w.tree("src/build.log"), "built\n")
		}, texts: "rebuilt worktrees/proj/src/build.log a rebuild makes it again"},
		{name: "a worktree on another branch", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "checkout", "-q", "-b", "side")
			git(tb, w.tree(""), "commit", "-q", "--allow-empty", "-m", "on the side")
		}, texts: ", which is in side|branch side it stays"},
		{name: "a lightweight tag on another branch", make: func(tb testing.TB, w *world) {
			tb.Helper()
			detach(tb, w)
			git(tb, w.tree(""), "tag", "keep")
		}, texts: ", which is in keep"},
		{name: "a commit in another branch of the remote", make: func(tb testing.TB, w *world) {
			tb.Helper()
			detach(tb, w)
			git(tb, w.tree(""), "push", "-q", "origin", "HEAD:refs/heads/side")
		}, texts: ", which is in origin/side"},
	}
}

func TestGoodRepositories(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 11)
	for _, tc := range goodRepositories() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			runTree(t, &tc, nil, branchRef)
		})
	}
}

// TestKeepBranch runs with the flag. A branch that did not land stays, and no
// other refusal goes.
func TestKeepBranch(t *testing.T) {
	t.Parallel()
	unlanded := func(then func(testing.TB, *world)) func(testing.TB, *world) {
		return func(tb testing.TB, w *world) {
			tb.Helper()
			notLanded(tb, w)
			then(tb, w)
		}
	}
	tests := []struct {
		treeCase

		gone []string
	}{
		{treeCase{name: "a branch that did not land", make: notLanded, texts: "branch " + branch + " it stays"}, nil},
		{treeCase{name: "a branch that landed", texts: "branch " + branch + " "}, []string{branchRef}},
		{treeCase{name: "no remote", make: unlanded(noRemote), texts: "branch " + branch + " it stays"}, nil},
		{treeCase{name: "no default branch", make: unlanded(func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project+".git", "symbolic-ref", "HEAD", "refs/heads/none")
		}), texts: "branch " + branch + " it stays"}, nil},
		{treeCase{name: "in use in the main checkout", make: unlanded(func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "checkout", "-q", "--detach")
			git(tb, w.project, "checkout", "-q", branch)
			git(tb, w.project, "checkout", "-q", "--", ".")
		}), texts: "branch " + branch + " it stays"}, nil},
		{treeCase{name: "a commit on no ref", make: detach, rules: []int{26}, texts: "which no branch holds"}, nil},
		{treeCase{name: "a commit on no ref, and no remote", make: func(tb testing.TB, w *world) {
			tb.Helper()
			detach(tb, w)
			noRemote(tb, w)
			for _, line := range refs(tb, w.project) {
				if name, _, _ := strings.Cut(line, " "); strings.HasPrefix(name, "refs/remotes/") {
					git(tb, w.project, "update-ref", "-d", name)
				}
			}
		}, rules: []int{26}, texts: "which no branch holds"}, nil},
		{treeCase{name: "a remote that is away", make: unlanded(func(tb testing.TB, w *world) {
			tb.Helper()
			w.moveAway(tb, w.project+".git")
		}), rules: []int{30}, texts: "cannot fetch from the remote origin of BASEPROJECT: "}, nil},
	}
	compared := testutil.CountCases(t, 8)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			runTree(t, &tc.treeCase, func(o *taskclean.Options) { o.KeepBranch = true }, tc.gone...)
		})
	}
}

// TestTwoRepositories cleans up a task with a worktree of another repository,
// which only its worktree names.
func TestTwoRepositories(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	other := w.other()
	newRepository(t, other, projectFiles())
	w.addTree(t, other)
	before, refsBefore := w.outside(t), refs(t, w.project)
	// The run stops when the folders of both worktrees are gone, so only the
	// record names the other repository.
	_, err := w.clean(t, onStep(taskclean.StepBranch, 0, func(string) error { return errStop }))
	if !errors.Is(err, errStop) || exists(w.tree("")) || !slices.ContainsFunc(refs(t, other), isTaskBranch) {
		t.Fatalf("err = %v, want a stop before the first branch goes", err)
	}
	w.mustClean(t, done)
	w.mustEnd(t, before, refsBefore, branchRef)
	if slices.ContainsFunc(refs(t, other), isTaskBranch) {
		t.Error("the branch of the other repository is there")
	}
}

func isTaskBranch(line string) bool { return strings.HasPrefix(line, branchRef+" ") }

// TestNewestRecordWins gives 10 records about the branch. Without a task folder,
// the newest one decides whether the branch is of the task.
func TestNewestRecordWins(t *testing.T) {
	t.Parallel()
	const kept, landed = "kept", "landed"
	for _, tc := range []struct{ old, newest, last string }{{kept, landed, done}, {landed, kept, nothing}} {
		w := newGitWorld(t, nil)
		w.moveAway(t, w.task)
		git(t, w.project, "worktree", "prune")
		commit := git(t, w.project, "rev-parse", branchRef)
		for n := 1; n <= 10; n++ {
			end := tc.old
			if n == 10 {
				end = tc.newest
			}
			put(t, w.archived("cleanup-"+strconv.Itoa(n)+".txt"),
				"branch "+strconv.Quote(branch)+" commit "+commit+" repository "+
					strconv.Quote(filepath.Join(w.project, ".git"))+" "+end+"\n")
		}
		w.mustClean(t, tc.last)
		if left := slices.ContainsFunc(refs(t, w.project), isTaskBranch); left != (tc.newest == kept) {
			t.Errorf("the newest record says %s, and the branch is there: %t", tc.newest, left)
		}
	}
}

// TestFolderGoneTooEarly removes the task folder by hand after a stop. What the
// records name still goes.
func TestFolderGoneTooEarly(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	refsBefore := refs(t, w.project)
	_, err := w.clean(t, onStep(taskclean.StepForget, 0, func(string) error { return errStop }))
	if !errors.Is(err, errStop) {
		t.Fatalf("err = %v, want the stop", err)
	}
	w.moveAway(t, w.task)
	w.mustClean(t, done)
	w.mustEnd(t, w.outside(t), refsBefore, branchRef)
	w.mustClean(t, nothing)
}

// beforeUpdate acts right before git update-ref.
func beforeUpdate(act func()) taskclean.Hooks {
	return taskclean.Hooks{Git: func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		if args[0] == "update-ref" {
			act()
		}
		return gitCommand(ctx, dir, args...)
	}}
}

// lateChange is a commit or a ref that comes after the check.
type lateChange struct {
	name   string
	make   func(tb testing.TB, w *world) taskclean.Hooks
	target error
	stays  []string // refs that must be there at the end
	text   string   // a part of the message
}

func lateChanges() []lateChange {
	return []lateChange{
		{"a commit on the branch", func(tb testing.TB, w *world) taskclean.Hooks {
			tb.Helper()
			return beforeUpdate(func() {
				git(tb, w.project, "update-ref", branchRef, commitOn(tb, w.project, branchRef))
			})
		}, nil, []string{branchRef}, "git update-ref in BASEPROJECT: "},
		{"a commit in a worktree on no branch", func(tb testing.TB, w *world) taskclean.Hooks {
			tb.Helper()
			git(tb, w.tree(""), "checkout", "-q", "--detach")
			return onStep(taskclean.StepHead, 0, func(string) error {
				git(tb, w.tree(""), "commit", "-q", "--allow-empty", "-m", "late")
				return nil
			})
		}, taskclean.ErrStopped, []string{branchRef}, "BASETREE changed since the check: it is at commit "},
		{
			"the branch becomes a symbolic ref", func(tb testing.TB, w *world) taskclean.Hooks {
				tb.Helper()
				git(tb, w.project, "branch", "keep", branch)
				return onStep(taskclean.StepBranch, 0, func(string) error {
					git(tb, w.project, "symbolic-ref", branchRef, "refs/heads/keep")
					return nil
				})
			}, taskclean.ErrStopped,
			[]string{branchRef, "refs/heads/keep"},
			branch + " changed since the check: it is only a name for refs/heads/keep in BASEPROJECT",
		},
		{"a symbolic ref right before the removal", func(tb testing.TB, w *world) taskclean.Hooks {
			tb.Helper()
			git(tb, w.project, "branch", "keep", branch)
			return beforeUpdate(func() {
				git(tb, w.project, "symbolic-ref", branchRef, "refs/heads/keep")
			})
		}, errAny, []string{"refs/heads/keep"}, ""},
		{"another worktree takes the branch", func(tb testing.TB, w *world) taskclean.Hooks {
			tb.Helper()
			return onStep(taskclean.StepBranch, 0, func(string) error {
				git(tb, w.project, "worktree", "add", "-q", filepath.Join(w.base, "home", "late"), branch)
				return nil
			})
		}, taskclean.ErrStopped, []string{branchRef}, branch + " changed since the check: it is in use in "},
	}
}

// TestCommitAfterTheCheck brings a commit or a ref between the check and the
// step that would lose it.
func TestCommitAfterTheCheck(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 5)
	for _, tc := range lateChanges() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newGitWorld(t, nil)
			_, err := w.clean(t, tc.make(t, w))
			if !errors.Is(tc.target, errAny) && (err == nil || tc.target != nil && !errors.Is(err, tc.target)) {
				t.Errorf("err = %v, want %v", err, tc.target)
			}
			want := strings.NewReplacer("BASETREE", w.tree(""), "BASEPROJECT", w.project).Replace(tc.text)
			if want != "" && !strings.Contains(err.Error(), want) {
				t.Errorf("err = %v, want the text %q", err, want)
			}
			for _, ref := range tc.stays {
				// It fails the test when the ref is gone.
				git(t, w.project, "show-ref", "--verify", ref)
			}
			if strings.Contains(tc.name, "on no branch") && !exists(w.tree(".git")) {
				t.Error("the .git file with the commit is gone")
			}
		})
	}
}

// errAny is the target of a case that can end with or without an error.
var errAny = errors.New("any end")
