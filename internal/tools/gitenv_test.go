// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// gitStarts returns the number of functions of the Go source that start git by
// name, and the first lines of those that can give it a GIT_ variable of the
// caller: each one neither uses WithoutGitVars nor sets Env without a call of
// Environ. It does not read the lines that hold only a comment.
func gitStarts(source string) (starts int, bad []string) { //nolint:nonamedreturns // names the results
	comments := regexp.MustCompile(`(?m)^\s*//.*$`)
	start := regexp.MustCompile(`exec\.Command(Context\([^,]*,|\()\s*"git"`)

	for _, fn := range strings.Split(comments.ReplaceAllString(source, ""), "\nfunc ")[1:] {
		if !start.MatchString(fn) {
			continue
		}

		starts++

		inherits := !strings.Contains(fn, ".Env") || strings.Contains(fn, "Environ(")
		if inherits && !strings.Contains(fn, "WithoutGitVars") {
			line, _, _ := strings.Cut(fn, "\n")
			bad = append(bad, line)
		}
	}

	return starts, bad
}

// TestTestsStartGitWithoutCallerVariables checks each function of the tests and
// of internal/testutil that starts git by name. It does not see git that a test
// starts through a variable or a shell.
func TestTestsStartGitWithoutCallerVariables(t *testing.T) {
	t.Parallel()

	files, err := goFiles(repoRoot)
	if err != nil {
		t.Fatal(err)
	}

	total := 0

	for _, path := range files {
		if !strings.HasSuffix(path, "_test.go") && !strings.Contains(filepath.ToSlash(path), "/internal/testutil/") {
			continue
		}

		starts, bad := gitStarts(readText(t, path))
		total += starts

		for _, line := range bad {
			t.Errorf("%s: func %s starts git with the GIT_ variables of the caller: use testutil.GitEnv", path, line)
		}
	}

	// The functions that start git, and TestGitStarts, whose cases hold the
	// text of a start. Change the number with them.
	if total != 8 {
		t.Errorf("checked %d functions that start git, want 8", total)
	}
}

// TestGitStarts gives the check of the functions that start git its cases.
func TestGitStarts(t *testing.T) {
	t.Parallel()

	const run = `c := exec.CommandContext(t.Context(), "git", "status")` + "\n"

	flagged := []string{"f() {"}

	cases := []struct {
		name, body string
		starts     int
		bad        []string
	}{
		{"no environment", run + `c.Run()`, 1, flagged},
		{"the environment of the process", run + `c.Env = append(os.Environ(), "A=1")`, 1, flagged},
		{"the environment of the command", run + `c.Env = append(c.Environ(), "A=1")`, 1, flagged},
		{"the arguments on the next line", "exec.Command(\n\"git\", \"status\").Run()", 1, flagged},
		{"GitEnv", run + `c.Env = testutil.GitEnv()`, 1, nil},
		{
			"GitEnv and the environment of the process", run + `c.Env = append(GitEnv(), os.Environ()...)`, 1,
			flagged,
		},
		{"WithoutGitVars", run + `c.Env = testutil.WithoutGitVars(os.Environ())`, 1, nil},
		{"own environment", run + `c.Dir, c.Env = dir, []string{"A=1"}`, 1, nil},
		{"a comment does not excuse", run + "// WithoutGitVars\nc.Run()", 1, flagged},
		{"another program", `exec.Command("sh", "-c", "git status").Run()`, 0, nil},
		{"git as an argument of another call", `fake.Command("git")`, 0, nil},
	}
	compared := countCases(t, 11)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			starts, bad := gitStarts("package a\n\nfunc f() {\n" + tc.body + "\n}\n")

			compared()

			if starts != tc.starts || !slices.Equal(bad, tc.bad) {
				t.Errorf("gitStarts = %d, %q; want %d, %q", starts, bad, tc.starts, tc.bad)
			}
		})
	}
}

// TestSearchIgnoresCallerRepository runs the documented search of
// TestSameKindScript with GIT_DIR of another repository. It must search the
// files of its own folder.
//
// Not parallel: t.Setenv changes the environment.
func TestSearchIgnoresCallerRepository(t *testing.T) {
	dir, other := newRepo(t), newRepo(t)
	writeFile(t, filepath.Join(dir, "own.md"), "same kind\n", 0o600)
	writeFile(t, filepath.Join(other, "other.md"), "same kind\n", 0o600)
	git(t, dir, "add", "own.md")
	git(t, other, "add", "other.md")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))

	if got := documentedSearch(t, dir, "same kind"); !slices.Equal(got, []string{"own.md:1"}) {
		t.Errorf("documented search = %q, want the hit of own.md", got)
	}
}
