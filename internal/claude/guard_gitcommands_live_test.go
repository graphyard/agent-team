// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build live

package claude_test

import (
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// gitVerbs returns the first words of the commands that have some.
func gitVerbs() map[string]string {
	return map[string]string{
		"worktree":         "remove, prune, move, add, lock, unlock, repair, list",
		"reflog":           "expire, delete, drop, show, list, exists",
		"notes":            "add, remove, list, show, prune, append, copy, merge",
		"submodule":        "deinit, update, status, init",
		"bisect":           "start, reset, log",
		"refs":             "migrate, verify, list, exists, optimize",
		"remote":           "prune, update, show",
		"sparse-checkout":  "set, init, disable, list, reapply",
		"bundle":           "create, unbundle, verify",
		"maintenance":      "run",
		"multi-pack-index": "write, expire, repack, verify",
		"commit-graph":     "write, verify",
		"rerere":           "clear, forget, diff, remaining, status, gc",
	}
}

// installedGitCommands returns the commands of "git help -a" of the installed git.
func installedGitCommands(t *testing.T, g gitTop) []string {
	t.Helper()
	text, err := gitRun(t, g.top, g.top, "help", "-a")
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, "User-facing") {
			break
		}
		if strings.HasPrefix(line, "   ") {
			found = append(found, strings.Fields(line)[0])
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// installedOptions returns the options in the help of the git command name, as in git.json.
func installedOptions(t *testing.T, g gitTop, name string) []string {
	t.Helper()
	text, err := gitRun(t, g.top, g.top, name, "-h")
	if err != nil && !isExit(err) {
		t.Fatal(err)
	}
	// An option, and the start of its value.
	helpOption := regexp.MustCompile(`(?:^|[^\w-])(--(?:\[no-\])?[a-z][a-z-]+|-[A-Za-z]\b)((?:\[?=?| )[<(\[])?`)
	var found []string
	for _, match := range helpOption.FindAllStringSubmatch(text, -1) {
		option := strings.ReplaceAll(match[1], "[no-]", "")
		if match[2] != "" && !strings.HasPrefix(match[2], "[") {
			option += "="
		}
		// git gc --detach works in the background, so no test can wait for its effect.
		if !slices.Contains(found, option) && (name != "gc" || option != "--detach") {
			found = append(found, option)
		}
	}
	return found
}

// TestLiveGuardGitCommands compares the recorded commands of git with those of the
// installed git, so that a new version of git shows each command to judge.
func TestLiveGuardGitCommands(t *testing.T) {
	t.Parallel()
	g := newGitTop(t)
	recorded := recordedGitCommands(t)
	installed := installedGitCommands(t, g)
	if len(installed) < 100 {
		t.Fatalf("git help -a names %d commands", len(installed))
	}
	for _, name := range installed {
		if !slices.Contains(recorded, name) {
			t.Errorf("git %s is new: judge it, and record it in testdata/help/git-commands.txt", name)
		}
	}
}

// TestLiveGuardGitForms gives the guard each command of the installed git with each
// option of its help, behind each of its first words and with each list of operands,
// and runs in git each form that passes. git help is left out: it can open a browser.
func TestLiveGuardGitForms(t *testing.T) {
	t.Parallel()
	g := newGitTop(t)
	verbs := gitVerbs()
	var ran atomic.Int64
	t.Cleanup(func() {
		t.Logf("git ran %d forms that pass", ran.Load())
		if ran.Load() < 60000 {
			t.Error("want 60000 forms or more")
		}
	})
	for _, name := range installedGitCommands(t, g) {
		if name == "help" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := append([]string{""}, listCell(verbs[name])...)
			forms := gitFormsOf(name, installedOptions(t, g, name), slices.Compact(first), listCell(gitOperands))
			ran.Add(int64(checkPassingGitForms(t, g, name, forms)))
		})
	}
}
