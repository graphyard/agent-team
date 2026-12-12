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
	control bool   // control marks a base form that L1 does not count.
	line    string // line is the line under test, with its line ending.
	content string // content is the whole file.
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
						cases = append(cases, ignoreCase{name, f.control, line, p.before + line + p.after})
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

// missingIgnores agrees with git check-ignore on each variant of an entry.
func TestMissingIgnoresAgreesWithGit(t *testing.T) {
	t.Parallel()
	cases := slices.Concat(ignoreCases(SessionsDir), ignoreCases(StateDir))
	ignored := gitIgnores(t, cases)

	var compared, exact, ignoredCount int
	wrong := map[string]bool{}
	for i, c := range cases {
		present := !slices.Contains(missingIgnores(c.content), c.name)
		compared++
		if !c.control {
			exact++
		}
		if ignored[i] {
			ignoredCount++
		}
		reason := ignoreResult{control: c.control, present: present, ignored: ignored[i]}.mismatch()
		if reason != "" {
			wrong[fmt.Sprintf("line %q: %s", c.line, reason)] = true
		}
	}
	t.Logf("compared %d cases, %d of them in both directions; git ignored %d", compared, exact, ignoredCount)
	// A run that compares nothing, or an oracle that ignores all or nothing,
	// proves nothing.
	if compared == 0 || exact == 0 || ignoredCount == 0 || ignoredCount == compared {
		t.Fatalf("compared %d, exact %d, ignored %d", compared, exact, ignoredCount)
	}
	if len(wrong) > 0 {
		lines := slices.Sorted(maps.Keys(wrong))
		t.Errorf("%d lines differ from git:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}
