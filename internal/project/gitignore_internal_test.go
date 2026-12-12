// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/gitcache"
)

// ignoreCase is one .gitignore for the oracle test.
type ignoreCase struct {
	name    string // name is the folder: SessionsDir or StateDir.
	base    string // base is the base form, or "" for a file of filler lines.
	control bool   // control marks a base form that L1 does not count.
	line    string // line is the line under test, with its line ending.
	content string // content is the whole file.
}

// bothWays reports whether c counts for direction (b): agent-team counts the
// entry exactly when git ignores the folder. Only the variants of a base form
// that L1 counts do. A file of filler lines has no entry to compare.
func (c ignoreCase) bothWays() bool { return c.base != "" && !c.control }

// A file of filler lines and a control form do not count for direction (b), so
// that they cannot hide a run that compares no variant of a counted form.
func TestIgnoreCaseBothWays(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		c    ignoreCase
		want bool
	}{
		{"counted form", ignoreCase{base: "sessions/"}, true},
		{"control form", ignoreCase{base: "sessions", control: true}, false},
		{"filler lines only", ignoreCase{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.c.bothWays(); got != tt.want {
				t.Fatalf("bothWays() = %t, want %t", got, tt.want)
			}
		})
	}
}

// decorations returns the empty string, each part and each pair of parts,
// without repeats.
func decorations(parts ...string) []string {
	all := append([]string{""}, parts...)
	for _, a := range parts {
		for _, b := range parts {
			all = append(all, a+b)
		}
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// ignoreCases returns each variant of each base form for name, at each place
// in a file.
func ignoreCases(name string) []ignoreCase {
	forms := []struct {
		base    string
		control bool
	}{
		{name + "/", false},
		{"/" + name + "/", false},
		{name, true},
		{"/" + name, true},
		{"!" + name + "/", true},
		{"**/" + name + "/", true},
		{name + "/*", true},
	}
	// The filler lines must not match the path that the test gives git.
	const above, below = "above\n", "below\n"
	// places puts a line and its ending in a file.
	places := []struct {
		before, after string
		endings       []string
	}{
		{"", below, []string{"\n", "\r\n"}},     // the first line
		{above, below, []string{"\n", "\r\n"}},  // a middle line
		{above, "", []string{"\n", "\r\n", ""}}, // the last line
		{"", "", []string{""}},                  // the only line, without LF
	}
	prefixes := decorations(" ", "\t", "\ufeff")
	suffixes := decorations(" ", "  ", "\t", "\r", "\r\r", `\ `, "\r ")
	// A file of filler lines only shows that neither side sees an entry there.
	cases := []ignoreCase{{name: name, content: above + below}}
	for _, f := range forms {
		for _, pre := range prefixes {
			for _, suf := range suffixes {
				for _, p := range places {
					for _, end := range p.endings {
						line := pre + f.base + suf + end
						content := p.before + line + p.after
						cases = append(cases, ignoreCase{name, f.base, f.control, line, content})
					}
				}
			}
		}
	}
	return cases
}

// ignoreResult is what the two sides say about one case.
type ignoreResult struct {
	control bool // control marks a form that L1 does not count.
	present bool // present tells that agent-team counts the entry.
	ignored bool // ignored tells that git ignores the folder.
}

// mismatch returns why the two sides of r do not agree, or "" when they do. An
// entry that agent-team counts as present must be ignored by git. For a form
// that L1 counts, the two must also agree when git ignores it. A control form
// never counts, even when git ignores the folder.
func (r ignoreResult) mismatch() string {
	switch {
	case r.control && r.present:
		return "agent-team counts a form that does not count"
	case r.present && !r.ignored:
		return "agent-team counts the entry, git does not ignore the folder"
	case !r.control && !r.present && r.ignored:
		return "git ignores the folder, agent-team does not count the entry"
	}
	return ""
}

// The control forms are excluded from one direction only: git can ignore
// them, and agent-team must still not count them.
func TestIgnoreResultMismatch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		r    ignoreResult
		want bool // want tells that the two sides do not agree.
	}{
		{"both see it", ignoreResult{present: true, ignored: true}, false},
		{"neither sees it", ignoreResult{}, false},
		{"only agent-team sees it", ignoreResult{present: true}, true},
		{"only git sees it", ignoreResult{ignored: true}, true},
		{"control that only agent-team sees", ignoreResult{control: true, present: true}, true},
		{"control that both see", ignoreResult{control: true, present: true, ignored: true}, true},
		{"control that only git sees", ignoreResult{control: true, ignored: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.r.mismatch(); (got != "") != tt.want {
				t.Fatalf("mismatch %q", got)
			}
		})
	}
}

// gitRunner returns a function that runs git in dir, with stdin as its input,
// and returns its output. git runs with the environment of the cache and
// without the configuration files of the user.
func gitRunner(t *testing.T, dir string) func(stdin string, args ...string) string {
	t.Helper()
	return func(stdin string, args ...string) string {
		t.Helper()
		cmd := gitcache.Command(t.Context(), dir, args...)
		cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		cmd.Stdin = strings.NewReader(stdin)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		// check-ignore exits 1 when it ignores no path.
		exit, ok := errors.AsType[*exec.ExitError](err)
		if err != nil && (!ok || exit.ExitCode() != 1) {
			t.Fatalf("git %v: %v\n%s", args, err, stderr.String())
		}
		return string(out)
	}
}

// gitIgnores reports for each case whether git ignores its folder. It puts the
// content of each case in the .gitignore of a folder of a repository and asks
// git about a file under the folder. The cases go in batches that use the same
// folders again, because making a folder for each case is slow.
func gitIgnores(t *testing.T, cases []ignoreCase) []bool {
	t.Helper()
	const batch = 2000
	repo := t.TempDir()
	git := gitRunner(t, repo)
	git("", "init", "--quiet", "--template=")
	folders := make([]string, min(batch, len(cases)))
	for i := range folders {
		folders[i] = fmt.Sprintf("c%04d", i)
		err := os.Mkdir(filepath.Join(repo, folders[i]), 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}
	ignored := make([]bool, 0, len(cases))
	for chunk := range slices.Chunk(cases, batch) {
		paths := make([]string, len(chunk))
		for i, c := range chunk {
			err := os.WriteFile(filepath.Join(repo, folders[i], ignoreFile), []byte(c.content), 0o600)
			if err != nil {
				t.Fatal(err)
			}
			paths[i] = folders[i] + "/" + c.name + "/sub/f"
		}
		out := git(strings.Join(paths, "\n")+"\n", "-c", "core.excludesFile=/dev/null", "check-ignore", "--stdin")
		found := map[string]bool{}
		for p := range strings.Lines(out) {
			found[strings.TrimSuffix(p, "\n")] = true
		}
		for _, p := range paths {
			ignored = append(ignored, found[p])
		}
	}
	return ignored
}

// ignoreKey names one group of the oracle test.
type ignoreKey struct{ name, base string }

func (k ignoreKey) String() string { return fmt.Sprintf("%s %q", k.name, k.base) }

// ignoreGroup is one group of cases that the oracle test must compare.
type ignoreGroup struct {
	key      ignoreKey
	bothWays bool // bothWays tells that the group counts for direction (b).
	cases    int
}

// bothWaysCases is the number of cases of g that count for direction (b).
func (g ignoreGroup) bothWaysCases() int {
	if g.bothWays {
		return g.cases
	}
	return 0
}

// ignoreGroups returns each group that the oracle test must compare. The list is
// fixed and is not made from ignoreCases, so that a group that ignoreCases does
// not build fails the test. A change of the forms or the decorations changes
// this list too.
func ignoreGroups() []ignoreGroup {
	return []ignoreGroup{
		{ignoreKey{SessionsDir, ""}, false, 1},
		{ignoreKey{SessionsDir, "sessions/"}, true, 5200},
		{ignoreKey{SessionsDir, "/sessions/"}, true, 5200},
		{ignoreKey{SessionsDir, "sessions"}, false, 5200},
		{ignoreKey{SessionsDir, "/sessions"}, false, 5200},
		{ignoreKey{SessionsDir, "!sessions/"}, false, 5200},
		{ignoreKey{SessionsDir, "**/sessions/"}, false, 5200},
		{ignoreKey{SessionsDir, "sessions/*"}, false, 5200},
		{ignoreKey{StateDir, ""}, false, 1},
		{ignoreKey{StateDir, "state/"}, true, 5200},
		{ignoreKey{StateDir, "/state/"}, true, 5200},
		{ignoreKey{StateDir, "state"}, false, 5200},
		{ignoreKey{StateDir, "/state"}, false, 5200},
		{ignoreKey{StateDir, "!state/"}, false, 5200},
		{ignoreKey{StateDir, "**/state/"}, false, 5200},
		{ignoreKey{StateDir, "state/*"}, false, 5200},
	}
}

// ignoreTally counts the cases of one group.
type ignoreTally struct {
	compared        int // compared is the number of cases.
	ignored         int // ignored is the number that git ignores.
	bothWays        int // bothWays is the number compared in direction (b).
	bothWaysIgnored int // bothWaysIgnored is how many of those git ignores.
}

// compareIgnores compares missingIgnores with what git says about each case
// that index selects. It reports the lines that differ.
func compareIgnores(t *testing.T, cases []ignoreCase, ignored []bool, index []int) ignoreTally {
	t.Helper()
	var tally ignoreTally
	wrong := map[string]bool{}
	for _, i := range index {
		c := cases[i]
		present := !slices.Contains(missingIgnores(c.content), c.name)
		tally.compared++
		if ignored[i] {
			tally.ignored++
		}
		if c.bothWays() {
			tally.bothWays++
			if ignored[i] {
				tally.bothWaysIgnored++
			}
		}
		reason := ignoreResult{control: c.control, present: present, ignored: ignored[i]}.mismatch()
		if reason != "" {
			wrong[fmt.Sprintf("line %q: %s", c.line, reason)] = true
		}
	}
	if len(wrong) > 0 {
		lines := slices.Sorted(maps.Keys(wrong))
		t.Errorf("%d lines differ from git:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	return tally
}

// checkGroupTally checks the counts of one group against its row of
// ignoreGroups: what the group compared, not only what it built.
func checkGroupTally(t *testing.T, g ignoreGroup, tally ignoreTally) {
	t.Helper()
	if tally.compared != g.cases {
		t.Errorf("group %s: compared %d cases, want %d", g.key, tally.compared, g.cases)
	}
	if tally.bothWays != g.bothWaysCases() {
		t.Errorf("group %s: %d cases in direction (b), want %d", g.key, tally.bothWays, g.bothWaysCases())
	}
	// The totals can hide a form that git never ignores.
	if g.bothWays && tally.bothWaysIgnored == 0 {
		t.Errorf("group %s: git ignores none of its cases in direction (b)", g.key)
	}
}

// checkTotalTally adds up the tallies and checks the totals against the sums of
// ignoreGroups. git decides the two ignored counts, so for them it checks only
// that neither is 0 and that git ignores fewer than all the cases.
func checkTotalTally(t *testing.T, groups []ignoreGroup, tallies []ignoreTally) {
	t.Helper()
	var total ignoreTally
	for _, tally := range tallies {
		total.compared += tally.compared
		total.ignored += tally.ignored
		total.bothWays += tally.bothWays
		total.bothWaysIgnored += tally.bothWaysIgnored
	}
	t.Logf("compared %d cases, %d of them in both directions, %d of those ignored by git; git ignored %d",
		total.compared, total.bothWays, total.bothWaysIgnored, total.ignored)
	var listed, listedBothWays int
	for _, g := range groups {
		listed += g.cases
		listedBothWays += g.bothWaysCases()
	}
	if total.compared != listed || total.bothWays != listedBothWays {
		t.Errorf("total: %+v, want %d compared and %d in direction (b)", total, listed, listedBothWays)
	}
	if total.ignored == 0 || total.ignored == total.compared || total.bothWaysIgnored == 0 {
		t.Errorf("total: %+v, the ignored counts of git prove nothing", total)
	}
}

// missingIgnores agrees with git check-ignore on each variant of an entry.
//
// Each group of ignoreGroups is one parallel subtest, with its cases in a loop.
// The owner accepted this on 2026-12-12 as an exception to the rule that each
// case is a subtest.
//
//nolint:tparallel // The group "cases" is not parallel: the counts are read after it returns.
func TestMissingIgnoresAgreesWithGit(t *testing.T) {
	t.Parallel()
	cases := slices.Concat(ignoreCases(SessionsDir), ignoreCases(StateDir))
	ignored := gitIgnores(t, cases)

	groups := map[ignoreKey][]int{}
	for i, c := range cases {
		key := ignoreKey{c.name, c.base}
		groups[key] = append(groups[key], i)
	}
	want := ignoreGroups()
	extra := maps.Clone(groups)
	for _, g := range want {
		delete(extra, g.key)
		if got := len(groups[g.key]); got != g.cases {
			t.Errorf("group %s: %d cases, want %d", g.key, got, g.cases)
		}
	}
	for key, index := range extra {
		t.Errorf("group %s: %d cases, but the group is not in ignoreGroups", key, len(index))
	}

	tallies := make([]ignoreTally, len(want))
	// The group returns after its parallel subtests end.
	t.Run("cases", func(t *testing.T) {
		for n, g := range want {
			t.Run(g.key.String(), func(t *testing.T) {
				t.Parallel()
				tally := compareIgnores(t, cases, ignored, groups[g.key])
				checkGroupTally(t, g, tally)
				tallies[n] = tally
			})
		}
	})

	checkTotalTally(t, want, tallies)
}
