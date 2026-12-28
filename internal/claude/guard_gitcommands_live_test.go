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

// gitVerbs returns the first words of the commands that have some: those of
// gitCommands, and of the commands whose options do not decide.
func gitVerbs(t *testing.T) map[string]string {
	t.Helper()
	verbs := map[string]string{
		"remote":       "prune, update, show",
		"bundle":       "create, unbundle, verify",
		"maintenance":  "run",
		"commit-graph": "write, verify",
		"rerere":       "clear, forget, diff, remaining, status, gc",
	}
	for _, row := range tableRows(t, gitCommands, 6) {
		verbs[row[0]] = row[4]
	}
	return verbs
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

// crashingForm is the one form that TestLiveGuardGitForms does not run, because git
// 2.53.0 crashes on it: it ends with a segmentation fault. A crash on each other form
// fails the test.
const crashingForm = "git diff --find-object=other --all"

// TestLiveGuardGitForms gives the guard each command of the installed git with each
// option of its help, behind each of its first words and with each list of operands,
// and runs in git each form that passes, but crashingForm. git help is left out: it
// can open a browser.
func TestLiveGuardGitForms(t *testing.T) {
	t.Parallel()
	g := newGitTop(t)
	verbs := gitVerbs(t)
	var ran, leftOut atomic.Int64
	t.Cleanup(func() {
		t.Logf("git ran %d forms that pass", ran.Load())
		if ran.Load() < 60000 {
			t.Error("want 60000 forms or more")
		}
		if leftOut.Load() != 1 {
			t.Errorf("left out %d forms, want only %q", leftOut.Load(), crashingForm)
		}
	})
	for _, name := range installedGitCommands(t, g) {
		if name == "help" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := append([]string{""}, listCell(verbs[name])...)
			slices.Sort(first)
			forms := gitFormsOf(name, installedOptions(t, g, name), slices.Compact(first), listCell(gitOperands))
			kept := slices.DeleteFunc(slices.Clone(forms), func(form string) bool { return form == crashingForm })
			leftOut.Add(int64(len(forms) - len(kept)))
			ran.Add(int64(checkPassingGitForms(t, g, name, kept)))
		})
	}
}
