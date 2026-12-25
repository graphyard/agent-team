// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// gitOperands are the lists of operands, as in a line of gitCommands. They name each
// kind of thing in the repositories of a gitTop: refs, commits, files and the remote.
const gitOperands = "-, other, HEAD~1, other HEAD~1, ., f.txt, HEAD~1 f.txt, t1, refs/heads/other, " +
	"refs/heads/other HEAD~1, origin, --all, refs/heads/other refs/heads/main, origin main:other, " +
	". HEAD:refs/heads/other, x1 other"

// gitNotRun are the commands that serve, open a window, send mail, reach a server or
// use the logins of the user. The guard must refuse each form, and no test runs one.
const gitNotRun = "archimport, citool, credential, credential-cache, credential-store, cvsexportcommit, " +
	"cvsimport, cvsserver, daemon, difftool, gitk, gitweb, gui, http-backend, imap-send, instaweb, mergetool, " +
	"p4, scalar, send-email, svn"

// recordedGitCommands returns the commands of "git help -a" of git 2.53.0.
func recordedGitCommands(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(testutil.Testdata(t, "help", "git-commands.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// checkPassingGitForms runs in git each of forms of the command name that the guard
// passes, and returns how many it passes. No form that passes in the own worktree
// changes something shared. No form that passes in the worktree of another task does
// this, or throws away a change. A form of gitNotRun fails when it passes.
func checkPassingGitForms(t *testing.T, g gitTop, name string, forms []string) int {
	t.Helper()
	guard := layoutGuard(t, g.top, memberDev)
	own := commandDecisions(t, guard, g.own(), g.expand, forms)
	other := commandDecisions(t, guard, g.other(), g.expand, forms)
	dir, ran := t.TempDir(), 0
	notRun := slices.Contains(listCell(gitNotRun), name)
	for i, form := range forms {
		if own[i] != pass && other[i] != pass {
			continue
		}
		if notRun {
			t.Errorf("%s: it passes, and a test cannot run it", form)
			continue
		}
		ran++
		found := gitEffect(t, g, filepath.Join(dir, "top"), form)
		if passesByDecision(form) {
			continue
		}
		if found.shares && own[i] == pass {
			t.Errorf("%s: it changes something shared, and passes", form)
		}
		if found != (effectOfGit{}) && other[i] == pass {
			t.Errorf("%s: %+v, and it passes in the worktree of another task", form, found)
		}
	}
	return ran
}

// TestGuardGitCommandsAgreeWithGit gives the guard each command of git with no
// option and with each list of operands. It runs in git each form that passes.
// TestGuardGitSharedAgreesWithGit has the commands whose options decide.
func TestGuardGitCommandsAgreeWithGit(t *testing.T) {
	t.Parallel()
	commands := recordedGitCommands(t)
	byForm := recordedOptions(t, "git.json")
	g := newGitTop(t)
	compared, ran := testutil.CountCases(t, 123), testutil.CountCases(t, 1312)
	for _, name := range commands {
		if _, ok := byForm[name]; ok {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compared()
			forms := gitForms(name, []string{""}, []string{""}, listCell(gitOperands))
			for range checkPassingGitForms(t, g, name, forms) {
				ran()
			}
		})
	}
}
