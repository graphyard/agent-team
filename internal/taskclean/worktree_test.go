// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

// treeCase is a git world and what the cleanup must say about it. A case with no
// rule must end.
type treeCase struct {
	name  string
	extra map[string]string // files of the first commit
	init  []string          // options of git init
	make  func(tb testing.TB, w *world)
	rules []int
	texts string
}

// attributes gives the text files of a repository an attribute.
func attributes(line string) map[string]string {
	return map[string]string{gitAttributes: "*.txt " + line + "\n"}
}

// widerList gives a repository a list that names more files than its
// .gitignore.
func widerList() map[string]string {
	return map[string]string{
		projectFile: "rebuilt_files: [\"bin/\", \"coverage*\", \"cache/\"]\n",
		gitIgnore:   "bin/\n*.log\nlocal/\ncoverage.out\n",
	}
}

// coverageOut is a file that .gitignore and the list of widerList name.
func coverageOut(tb testing.TB, w *world) {
	tb.Helper()
	put(tb, w.tree("coverage.out"), "built\n")
}

// checkoutAgain writes each file of the worktree again, with the filters that
// are set now.
func checkoutAgain(tb testing.TB, w *world) {
	tb.Helper()
	check(tb, os.Rename(w.tree("src"), filepath.Join(w.base, "home", "src")))
	git(tb, w.tree(""), "checkout", "-q", "--", ".")
}

// withFilter sets the filter local, which drops each line with LOCAL from the
// commit.
func withFilter(tb testing.TB, w *world) {
	tb.Helper()
	git(tb, w.project, "config", "filter.local.clean", "sed /LOCAL/d")
	git(tb, w.project, "config", "filter.local.smudge", "cat")
}

// withLocalLine puts a line in a file that the filter drops, so git status says
// nothing about it.
func withLocalLine(tb testing.TB, w *world) {
	tb.Helper()
	withFilter(tb, w)
	put(tb, w.tree(deepFile), "deep\n"+localLine)
	git(tb, w.tree(""), "add", deepFile)
	if out := git(tb, w.tree(""), "status", "--porcelain", "--untracked-files=no"); out != "" {
		tb.Fatalf("git status sees %q", out)
	}
}

// hidden changes a file after git got a flag for it.
func hidden(flag string) func(testing.TB, *world) {
	return func(tb testing.TB, w *world) {
		tb.Helper()
		git(tb, w.tree(""), "update-index", flag, deepFile)
		put(tb, w.tree(deepFile), otherText)
	}
}

// goodFiles are the worktrees that a cleanup removes.
func goodFiles() []treeCase {
	return []treeCase{
		{name: "no filter, and a link"},
		{name: "line ends", extra: attributes("text eol=crlf"), make: checkoutAgain},
		{
			name:  "an ident",
			extra: map[string]string{gitAttributes: "*.txt ident\n", "src/id.txt": "$Id$\n"}, make: checkoutAgain,
		},
		{name: "another encoding", extra: map[string]string{
			gitAttributes: "src/wide.txt working-tree-encoding=UTF-16LE\n", "src/wide.txt": "w\x00\n\x00",
		}, make: func(tb testing.TB, w *world) {
			tb.Helper()
			checkoutAgain(tb, w)
			if got := git(tb, w.tree(""), "cat-file", "blob", "HEAD:src/wide.txt"); got != "w" {
				tb.Fatalf("the commit has %q, want another encoding than the file", got)
			}
		}},
		{name: "a filter that changes nothing", extra: attributes("filter=local"), make: withFilter},
		{name: "a sparse checkout", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "sparse-checkout", "set", "src/sub")
			if exists(w.tree("src/sub/deep.txt")) == exists(w.tree("other")) {
				tb.Fatal("the checkout is not sparse")
			}
		}, extra: map[string]string{"other/x.txt": "x\n"}},
		{name: "a file after git reset", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree(deepFile), otherText)
			git(tb, w.tree(""), "add", "-A", "src")
			git(tb, w.tree(""), "reset", "-q", "--hard")
		}},
		{name: "a file of the commit in bin/", make: keepInBin},
		{name: "a repository in bin/", make: func(tb testing.TB, w *world) {
			tb.Helper()
			nested := w.tree("bin/nested")
			check(tb, os.MkdirAll(nested, 0o750))
			git(tb, nested, "init", "-q")
			put(tb, filepath.Join(nested, "a", "b.txt"), "b\n")
		}},
		{name: "a link in bin/", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.Symlink("/", w.tree("bin/root")))
		}},
		{name: "a list that names more than .gitignore", extra: widerList(), make: coverageOut},
		{name: "an index of the code search in a folder", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("src/.codegraph/codegraph.db"), "index\n")
		}},
		{name: "an empty folder", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.MkdirAll(w.tree("empty/empty"), 0o750))
		}},
	}
}

// badFiles are the worktrees with something that nothing can make again.
func badFiles() []treeCase {
	return []treeCase{
		{
			name: "a line that the filter drops", extra: attributes("filter=local"), make: withLocalLine,
			rules: []int{32}, texts: "git cannot make BASETREE/" + deepFile + " again",
		},
		{
			name: "a filter that fails", extra: attributes("filter=local"), make: func(tb testing.TB, w *world) {
				tb.Helper()
				withLocalLine(tb, w)
				git(tb, w.project, "config", "filter.local.smudge", "false")
			}, rules: []int{32}, texts: "git cannot make BASETREE/" + deepFile + " again",
		},
		{
			name: "a required filter", extra: attributes("filter=local"), make: func(tb testing.TB, w *world) {
				tb.Helper()
				withLocalLine(tb, w)
				git(tb, w.project, "config", "filter.local.smudge", "false")
				git(tb, w.project, "config", "filter.local.required", "true")
			}, rules: []int{32}, texts: "the filter of BASETREE/" + deepFile + " fails: ",
		},
		{
			name: "assume-unchanged", make: hidden("--assume-unchanged"),
			rules: []int{32}, texts: deepFile + " again: its filter changes it, or git does not see a change",
		},
		{name: "skip-worktree", make: hidden("--skip-worktree"), rules: []int{32}, texts: deepFile + " again"},
		{name: "a link to the text of the file", make: func(tb testing.TB, w *world) {
			tb.Helper()
			hidden("--assume-unchanged")(tb, w)
			check(tb, errors.Join(os.Remove(w.tree(deepFile)), os.Symlink("deep\n", w.tree(deepFile))))
		}, rules: []int{32}, texts: deepFile + " again"},
		{name: "a change that the time and the size hide", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.project, "config", "core.trustctime", "false")
			old := time.Unix(1_700_000_000, 0)
			check(tb, os.Chtimes(w.tree(deepFile), old, old))
			git(tb, w.tree(""), "update-index", "--refresh")
			put(tb, w.tree(deepFile), "DEEP\n")
			check(tb, os.Chtimes(w.tree(deepFile), old, old))
			if out := git(tb, w.tree(""), "status", "--porcelain", "--untracked-files=no"); out != "" {
				tb.Fatalf("git status sees %q", out)
			}
		}, rules: []int{32}, texts: deepFile + " again"},
		{name: "a changed file", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree(deepFile), otherText)
		}, rules: []int{20, 32}, texts: "BASETREE has changes: " + deepFile},
		{name: "a staged text that the file has no more", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree(deepFile), otherText)
			git(tb, w.tree(""), "add", deepFile)
			put(tb, w.tree(deepFile), "deep\n")
		}, rules: []int{20}, texts: "BASETREE has changes: " + deepFile},
		{name: "the same with assume-unchanged", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree(deepFile), otherText)
			git(tb, w.tree(""), "add", deepFile)
			git(tb, w.tree(""), "update-index", "--assume-unchanged", deepFile)
			put(tb, w.tree(deepFile), "deep\n")
		}, rules: []int{20}, texts: "BASETREE has changes: " + deepFile},
		{name: "a staged new file that is gone", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("new.txt"), otherText)
			git(tb, w.tree(""), "add", "new.txt")
			check(tb, os.Remove(w.tree("new.txt")))
		}, rules: []int{20}, texts: "BASETREE has changes: new.txt"},
		{name: "a staged file with a new name", make: func(tb testing.TB, w *world) {
			tb.Helper()
			git(tb, w.tree(""), "mv", deepFile, "src/moved.txt")
		}, rules: []int{20}, texts: "BASETREE has changes: src/moved.txt, " + deepFile},
		{name: "a missing file with no record", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.Remove(w.tree(deepFile)))
		}, rules: []int{20}, texts: "BASETREE has changes: " + deepFile},
	}
}

// unnamedFiles are the worktrees with something that is in no commit and in no
// list.
func unnamedFiles() []treeCase {
	return []treeCase{
		{name: "a new file that the list names", extra: widerList(), make: func(tb testing.TB, w *world) {
			tb.Helper()
			coverageOut(tb, w)
			put(tb, w.tree("internal/coverage_extra.go"), "new\n")
		}, rules: []int{20}, texts: "BASETREE has changes: internal/coverage_extra.go"},
		{name: "an untracked file", make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("src/new.txt"), "new\n")
			git(tb, w.project, "config", "status.showUntrackedFiles", "no")
		}, rules: []int{20}, texts: "BASETREE has changes: src/new.txt"},
		{name: "an untracked link", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.Symlink("main.txt", w.tree("src/new")))
		}, rules: []int{20}, texts: "BASETREE has changes: src/new"},
		{name: "21 untracked files", make: func(tb testing.TB, w *world) {
			tb.Helper()
			for n := range 21 {
				put(tb, w.tree("src/new"+string(rune('a'+n))), "new\n")
			}
		}, rules: []int{20}, texts: "src/newa, src/newb, |src/newt, and 1 more"},
		{
			name: "an ignored file and an ignored folder", make: func(tb testing.TB, w *world) {
				tb.Helper()
				put(tb, w.tree("a.log"), "a\n")
				put(tb, w.tree("local/sub/b.txt"), "b\n")
				put(tb, w.tree("local/c.txt"), "c\n")
			}, rules: []int{21, 21},
			texts: "BASETREE/a.log is ignored by git, and rebuilt_files of BASEPROJECT/.agent-team/project.yaml " +
				"does not name it. An old checkout can be the cause|BASETREE/local/ is ignored",
		},
		{name: "a changed file of the commit in bin/", make: func(tb testing.TB, w *world) {
			tb.Helper()
			keepInBin(tb, w)
			put(tb, w.tree("bin/keep.txt"), otherText)
		}, rules: []int{20, 32}, texts: "has changes: bin/keep.txt"},
		{name: "a repository that is not in the list", make: func(tb testing.TB, w *world) {
			tb.Helper()
			nested := w.tree("nested")
			check(tb, os.MkdirAll(nested, 0o750))
			git(tb, nested, "init", "-q")
			git(tb, nested, "commit", "-q", "--allow-empty", "-m", "x")
		}, rules: []int{20}, texts: "has changes: nested/.git/"},
		{name: "a named pipe", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, syscall.Mkfifo(w.tree("src/pipe"), 0o600))
		}, rules: []int{6}, texts: "BASETREE/src/pipe is a named pipe"},
		{name: "a file with no read right", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.Chmod(w.tree(deepFile), 0))
		}, rules: []int{20, 9}, texts: "has changes: " + deepFile + "|cannot read BASETREE/" + deepFile},
		{name: "a read-only folder", make: func(tb testing.TB, w *world) {
			tb.Helper()
			check(tb, os.Chmod(w.tree("src/sub"), 0o500))                        //nolint:gosec // a folder needs x
			tb.Cleanup(func() { check(tb, os.Chmod(w.tree("src/sub"), 0o700)) }) //nolint:gosec // a folder needs x
		}, rules: []int{10}, texts: "cannot remove files in BASETREE/src/sub: it is read-only"},
	}
}

// runTree runs the cleanup of one case and checks its end.
func runTree(t *testing.T, tc *treeCase, opts func(*taskclean.Options), gone ...string) {
	t.Helper()
	w := newGitWorld(t, tc.extra, tc.init...)
	if tc.make != nil {
		tc.make(t, w)
	}
	o := w.options()
	if opts != nil {
		opts(&o)
	}
	if len(tc.rules) > 0 {
		// A fetch now, so that a refused run writes nothing.
		cmd := testutil.GitCommand(t.Context(), w.project, "fetch", "-q", "--no-write-fetch-head")
		_ = cmd.Run() //nolint:errcheck // a case can have no remote
		texts := strings.NewReplacer("BASETREE", w.tree(""), "BASEPROJECT", w.project).Replace(tc.texts)
		want := refusal{rules: tc.rules, texts: texts}
		for _, apply := range []bool{false, true} {
			o.Apply = apply
			checkRefused(t, w, &want, o, taskclean.Hooks{})
		}
		return
	}
	before, refsBefore := w.outside(t), refs(t, w.project)
	out, err := w.cleanWith(t, o, taskclean.Hooks{})
	if err != nil {
		t.Fatalf("%v; output %q", err, out)
	}
	for part := range strings.SplitSeq(tc.texts, "|") {
		if !strings.Contains(squeeze(out), part) {
			t.Errorf("the output lacks %q: %s", part, out)
		}
	}
	w.mustEnd(t, before, refsBefore, gone...)
	out, err = w.cleanWith(t, o, taskclean.Hooks{})
	if err != nil || !strings.HasPrefix(out, nothing) {
		t.Errorf("the run after the end: %v, output %q", err, out)
	}
}

func TestWorktreeFiles(t *testing.T) {
	t.Parallel()
	good, bad := goodFiles(), slices.Concat(badFiles(), unnamedFiles())
	compared := testutil.CountCases(t, 13+23)
	for _, tc := range slices.Concat(good, bad) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			runTree(t, &tc, nil, branchRef)
		})
	}
	if len(good) != 13 || len(bad) != 23 {
		t.Errorf("%d good and %d bad worktrees, want 13 and 23", len(good), len(bad))
	}
}

// listedPatterns returns the patterns of rebuilt_files in the text of a page or
// of a project file.
func listedPatterns(tb testing.TB, path string) []string {
	tb.Helper()
	match := regexp.MustCompile(`(?m)^rebuilt_files: (\[.*?\])`).FindStringSubmatch(text(tb, path))
	if match == nil {
		tb.Fatalf("%s has no rebuilt_files", path)
	}
	var patterns []string
	check(tb, json.Unmarshal([]byte(match[1]), &patterns))
	return patterns
}

// TestListedFileMustBeIgnored takes each pattern of this project and of the
// docs, and some wide ones. A file that the pattern names goes when .gitignore
// has the pattern too, and stops the cleanup when git calls it a new file.
func TestListedFileMustBeIgnored(t *testing.T) {
	t.Parallel()
	patterns := slices.Concat(
		listedPatterns(t, "../../.agent-team/project.yaml"), listedPatterns(t, "../../docs/20-config-generator.md"),
		[]string{"coverage*", "*.md", "*.codegraph/"},
	)
	compared := testutil.CountCases(t, 2*10)
	for n, pattern := range patterns {
		// A file that the pattern names: "bin/" gives bin/made.
		file := strings.ReplaceAll(strings.TrimPrefix(pattern, "/"), "*", "x")
		if strings.HasSuffix(file, "/") {
			file += "made"
		}
		for _, ignored := range []bool{true, false} {
			t.Run(fmt.Sprintf("%d %s, ignored %t", n, file, ignored), func(t *testing.T) {
				t.Parallel()
				defer compared()
				list, err := json.Marshal([]string{"bin/sub/", pattern})
				check(t, err)
				tc := treeCase{extra: map[string]string{
					projectFile: "rebuilt_files: " + string(list) + "\n",
					gitIgnore:   "bin/sub/\n",
				}, make: func(tb testing.TB, w *world) {
					tb.Helper()
					put(tb, w.tree(file), "made\n")
				}}
				if ignored {
					tc.extra[gitIgnore] += pattern + "\n"
				} else {
					tc.rules, tc.texts = []int{20}, "BASETREE has changes: "+file
				}
				runTree(t, &tc, nil, branchRef)
			})
		}
	}
}

// TestPythonCacheInASubfolder uses the list and the .gitignore of this
// repository: a probe that loads a Python file of a subfolder leaves a cache
// there.
func TestPythonCacheInASubfolder(t *testing.T) {
	t.Parallel()
	tc := treeCase{extra: map[string]string{
		projectFile: text(t, "../../"+projectFile), gitIgnore: text(t, "../../"+gitIgnore),
	}, make: func(tb testing.TB, w *world) {
		tb.Helper()
		put(tb, w.tree("src/sub/__pycache__/guard.cpython-314.pyc"), "cache\n")
	}}
	runTree(t, &tc, nil, branchRef)
}

// TestLateChangeInAWorktree changes a file of the commit right before its
// removal.
func TestLateChangeInAWorktree(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	file := w.tree(deepFile)
	_, err := w.clean(t, taskclean.Hooks{Before: func(step, path string) error {
		if step == taskclean.StepRemove && path == file {
			put(t, file, otherText)
		}
		return nil
	}})
	if !errors.Is(err, taskclean.ErrStopped) || !exists(file) || text(t, file) != otherText {
		t.Errorf("err = %v, and the changed file is there: %t; want a stop before its removal", err, exists(file))
	}
}

// TestLateFileInAWorktree adds a file to the folder of a worktree right before
// the folder goes. The .git file is gone then, so the next run must say what to
// do with the file.
func TestLateFileInAWorktree(t *testing.T) {
	t.Parallel()
	w := newGitWorld(t, nil)
	before, refsBefore := w.outside(t), refs(t, w.project)
	late := w.tree("late.txt")
	_, err := w.clean(t, taskclean.Hooks{Before: func(step, path string) error {
		if step == taskclean.StepRemove && path == w.tree("") {
			put(t, late, otherText)
		}
		return nil
	}})
	if want := w.tree("") + isNew + "late.txt"; !errors.Is(err, taskclean.ErrStopped) || fmt.Sprint(err) != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
	if exists(w.tree(".git")) || !exists(late) {
		t.Fatalf("the .git file is there: %t, and the new file: %t", exists(w.tree(".git")), exists(late))
	}
	checkRefused(t, w, &refusal{rules: []int{17}, texts: w.tree("") + noDotGit}, w.options(), taskclean.Hooks{})
	check(t, os.Remove(late))
	w.mustClean(t, done)
	w.mustEnd(t, before, refsBefore, branchRef)
}

// noDotGit is the end of the refusal of a folder in worktrees/ with no .git.
const noDotGit = " has no .git, so it is no worktree: move its files out of the task folder"

// TestWorktreeOfAStoppedRun stops a run in the files of a worktree, changes the
// rest and runs again.
func TestWorktreeOfAStoppedRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		after string // the run stops after it removed this file
		make  func(tb testing.TB, w *world)
		rules []int
		texts string
	}{
		{name: "after .gitignore", after: gitIgnore},
		{name: "after .gitattributes", after: "src/" + gitAttributes},
		{name: "a new file", after: gitIgnore, make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("src/new.txt"), "new\n")
		}, rules: []int{20}, texts: "has changes: src/new.txt"},
		{name: "a new file that the list names", after: gitAttributes, make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("src/coverage_extra.go"), "new\n")
		}, rules: []int{20}, texts: "has changes: src/coverage_extra.go"},
		{name: "the same after .gitignore", after: gitIgnore, make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("src/coverage_extra.go"), "new\n")
		}, rules: []int{20}, texts: "has changes: src/coverage_extra.go"},
		{name: "a new ignored file", after: gitAttributes, make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree("src/a.log"), "new\n")
		}, rules: []int{21}, texts: "src/a.log is ignored by git"},
		{name: "a changed file", after: gitIgnore, make: func(tb testing.TB, w *world) {
			tb.Helper()
			put(tb, w.tree(deepFile), otherText)
		}, rules: []int{20, 32}, texts: "has changes: " + deepFile},
	}
	compared := testutil.CountCases(t, 7)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newFilteredWorld(t, widerList())
			before, refsBefore := w.outside(t), refs(t, w.project)
			_, err := w.clean(t, taskclean.Hooks{Before: func(string, string) error {
				if exists(w.tree(tc.after)) || exists(w.task) == exists(w.archived("x")) {
					return nil
				}
				return errStop
			}})
			if !errors.Is(err, errStop) || exists(w.tree(tc.after)) || !exists(w.tree(".git")) {
				t.Fatalf("err = %v, want a stop after %s", err, tc.after)
			}
			if tc.make != nil {
				tc.make(t, w)
				checkRefused(t, w, &refusal{rules: tc.rules, texts: tc.texts}, w.options(), taskclean.Hooks{})
				return
			}
			w.mustClean(t, done)
			w.mustEnd(t, before, refsBefore, branchRef)
		})
	}
}
