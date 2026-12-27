// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/testutil"
)

// Names that the tests with git use more than once.
const (
	branch     = "task/" + taskID
	branchRef  = "refs/heads/" + branch
	mainBranch = "main"
	workFile   = "work.txt"
	deepFile   = "src/sub/deep.txt"
	localLine  = "a LOCAL line\n"
	// The two files of git that a repository of a test has.
	gitIgnore     = ".gitignore"
	gitAttributes = ".gitattributes"
	projectFile   = ".agent-team/project.yaml"
)

// gitCommand is the git command of the package, without the settings of the
// user. It leaves the automatic maintenance of git on, so that a test can see that
// the package starts it. A setup uses [git] or [testutil.GitCommand], which turn
// it off.
func gitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := gitcache.Command(ctx, dir, args...)
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	return cmd
}

// git is [testutil.Git] with a short name.
func git(tb testing.TB, dir string, args ...string) string {
	tb.Helper()
	return testutil.Git(tb, dir, args...)
}

// projectFiles returns the files of the first commit of a repository.
func projectFiles() map[string]string {
	return map[string]string{
		projectFile:    "rebuilt_files: [\"bin/\"]\n",
		gitIgnore:      "bin/\n*.log\nlocal/\n",
		"src/main.txt": "main\n",
		deepFile:       "deep\n",
	}
}

// newRepository makes a repository with a bare remote, and pushes its first
// commit. The options go to git init.
func newRepository(tb testing.TB, dir string, content map[string]string, options ...string) {
	tb.Helper()
	remote := dir + ".git"
	check(tb, os.MkdirAll(dir, 0o750))
	git(tb, filepath.Dir(dir), "init", "-q", "--template=", "--bare", "-b", mainBranch, remote)
	git(tb, dir, append([]string{"init", "-q", "--template=", "-b", mainBranch}, options...)...)
	git(tb, dir, "remote", "add", "origin", remote)
	for name, text := range content {
		put(tb, filepath.Join(dir, name), text)
	}
	check(tb, os.Symlink("main.txt", filepath.Join(dir, "src", "link")))
	commitAll(tb, dir)
	git(tb, dir, "push", "-q", "-u", "origin", mainBranch)
}

// commitAll commits each file of dir that git does not ignore.
func commitAll(tb testing.TB, dir string) {
	tb.Helper()
	git(tb, dir, "add", "-A")
	git(tb, dir, "commit", "-q", "--allow-empty", "-m", "a change")
}

// land pushes the commit of the worktree tree to the default branch.
func land(tb testing.TB, tree string) {
	tb.Helper()
	git(tb, tree, "push", "-q", "origin", "HEAD:"+mainBranch)
}

// addTree adds a worktree of the repository dir to the task of w, with a commit
// that landed, an ignored folder that a rebuild makes again, and an index of
// the code search that git does not ignore.
func (w *world) addTree(tb testing.TB, dir string) {
	tb.Helper()
	tree := filepath.Join(w.task, "worktrees", filepath.Base(dir))
	git(tb, dir, "worktree", "add", "-q", "--no-track", "-b", branch, tree, "origin/"+mainBranch)
	put(tb, filepath.Join(tree, workFile), "work\n")
	commitAll(tb, tree)
	land(tb, tree)
	put(tb, filepath.Join(tree, "bin", "sub", "tool"), "built\n")
	put(tb, filepath.Join(tree, ".codegraph", gitIgnore), "*\n!.gitignore\n")
	put(tb, filepath.Join(tree, ".codegraph", "codegraph.db"), "index\n")
}

// newGitWorld makes a world whose project is a repository with a worktree of the
// task. The first commit has extra too. The options go to git init.
func newGitWorld(tb testing.TB, extra map[string]string, options ...string) *world {
	tb.Helper()
	w := newWorld(tb, taskFiles())
	content := projectFiles()
	maps.Copy(content, extra)
	newRepository(tb, w.project, content, options...)
	w.addTree(tb, w.project)
	return w
}

// newFilteredWorld makes a git world with a filter, in which each text file of
// the worktree differs from the commit. The first commit has extra too.
func newFilteredWorld(tb testing.TB, extra map[string]string) *world {
	tb.Helper()
	content := map[string]string{
		gitAttributes: "*.txt filter=local\n", "src/" + gitAttributes: "*.txt text eol=crlf\n",
	}
	maps.Copy(content, extra)
	w := newGitWorld(tb, content)
	withFilter(tb, w)
	checkoutAgain(tb, w)
	return w
}

// keepInBin commits a file in the ignored folder bin/ of the worktree.
func keepInBin(tb testing.TB, w *world) {
	tb.Helper()
	put(tb, w.tree("bin/keep.txt"), "keep\n")
	git(tb, w.tree(""), "add", "-f", "bin/keep.txt")
	git(tb, w.tree(""), "commit", "-q", "-m", "keep")
	land(tb, w.tree(""))
}

// other is the folder of the second repository of a world.
func (w *world) other() string { return filepath.Join(w.base, "other") }

// tree returns a path in the worktree of the project.
func (w *world) tree(name string) string {
	return filepath.Join(w.task, "worktrees", filepath.Base(w.project), name)
}

// adminDir returns the folder of git for the worktree of the project.
func (w *world) adminDir() string {
	return filepath.Join(w.project, ".git", "worktrees", filepath.Base(w.project))
}

// commitOn makes a commit on top of the commit of ref, and returns its ID.
func commitOn(tb testing.TB, dir, ref string) string {
	tb.Helper()
	return git(tb, dir, "commit-tree", "-p", ref, "-m", "a later commit", ref+"^{tree}")
}

// refs returns the refs of the repository dir with their commits.
func refs(tb testing.TB, dir string) []string {
	tb.Helper()
	lines := strings.Split(git(tb, dir, "for-each-ref", "--format=%(refname) %(objectname) %(symref)"), "\n")
	return slices.DeleteFunc(lines, func(line string) bool { return line == "" })
}

// notGit returns the entries of a snapshot that are not in the .git folder of a
// repository.
func notGit(all map[string]string) map[string]string {
	all = maps.Clone(all)
	maps.DeleteFunc(all, func(path, _ string) bool {
		return strings.Contains(path, ".git/") && !strings.HasPrefix(path, "data/")
	})
	return all
}

// mustEnd checks the end of a cleanup of the git world w: the task folder and
// each worktree are gone, the archive has the files, everything else is the
// same, and of the refs only the branches in gone went.
func (w *world) mustEnd(tb testing.TB, before map[string]string, refsBefore []string, gone ...string) {
	tb.Helper()
	if exists(w.task) {
		tb.Error("the task folder is there")
	}
	same(tb, "outside", notGit(w.outside(tb)), notGit(before))
	same(tb, "the archive", files(snapshot(tb, w.archived(""))), wantArchive())
	list := git(tb, w.project, "worktree", "list", "--porcelain")
	if strings.Contains(list, w.task) {
		tb.Errorf("git knows a worktree of the task: %s", list)
	}
	left := slices.DeleteFunc(slices.Clone(refsBefore), func(line string) bool {
		name, _, _ := strings.Cut(line, " ")
		return slices.Contains(gone, name)
	})
	if got := refs(tb, w.project); !slices.Equal(got, left) || len(left) != len(refsBefore)-len(gone) {
		tb.Errorf("the refs are %q, want %q", got, left)
	}
}
