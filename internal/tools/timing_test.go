// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMakefileTestRuns checks each line of the Makefile that runs go test, in
// order. Only the timing test, the function coverage, the run with a linked
// TMPDIR, the sources check and the indexes run without -race. Each run of make
// test has the limit TEST_LIMIT for a package.
func TestMakefileTestRuns(t *testing.T) {
	t.Parallel()

	if got := makeVariable(t, "TEST_LIMIT"); got != "30m" {
		t.Errorf("the Makefile has TEST_LIMIT %q, want 30m", got)
	}

	want := []string{
		"go test -race -shuffle=on -count=1 -timeout $(TEST_LIMIT) " +
			"-coverprofile=coverage.out -skip '$(TIMING_TEST)' ./...",
		"go test -count=1 -timeout $(TEST_LIMIT) " +
			"-coverpkg=./... -coverprofile=coverage-funcs.out -skip '$(TIMING_TEST)' ./...",
		"go test -count=1 -timeout $(TEST_LIMIT) -run '$(TIMING_TEST)' ./internal/session/",
		"$(LINKED_TMPDIR) go test -count=1 -timeout $(TEST_LIMIT) -run '$(LINK_TESTS)' " +
			"./internal/claude/ ./internal/teamcore/",
		"go -C internal/tools test -race -shuffle=on -count=1 -timeout $(TEST_LIMIT) ./...",
		"go test -tags sourcescheck -count=1 -v ./internal/sourcescheck/",
		"AGENT_TEAM_UPDATE_GOLDEN=1 go test -count=1 -run '$(INDEX_TESTS)' ./internal/resolve/",
	}
	compared := countCases(t, 7)

	for i, line := range regexp.MustCompile(`(?m)^\t.*\bgo\b.*\btest\b.*$`).FindAllString(readText(t, makefile), -1) {
		compared()

		if i >= len(want) || line != "\t"+want[i] {
			t.Errorf("test run %d of the Makefile is %q, want the lines %q", i+1, line, want)
		}
	}
}

// TestMacJobRunsTimingTestAlone checks that the macOS job of the Platforms
// workflow names the timing test as the Makefile does, and that its limit of a
// package ends before the limit of the job, so that the log names the tests that
// still run. TestWorkflows pins the values and the steps of the job. The pattern
// matches one test of internal/session: go test -run passes when no test matches.
func TestMacJobRunsTimingTestAlone(t *testing.T) {
	t.Parallel()

	pattern := strings.ReplaceAll(makeVariable(t, "TIMING_TEST"), "$$", "$")
	platforms := parseWorkflow(t, readText(t, workflowsDir+"/"+platformsWorkflow))

	job := mapping(mapping(platforms[jobsKey])["macos"])
	if job == nil {
		t.Fatalf("%s has no macos job", platformsWorkflow)
	}

	if got := mapping(job["env"])["TIMING_TEST"]; got != pattern {
		t.Errorf("the macos job has TIMING_TEST %q, want %q", got, pattern)
	}

	// macOS runs the tests slower, so a package has more time there than in make test.
	shortest, errMake := time.ParseDuration(makeVariable(t, "TEST_LIMIT"))
	limit, errLimit := time.ParseDuration(fmt.Sprint(mapping(job["env"])["TEST_LIMIT"]))
	longest, errJob := time.ParseDuration(fmt.Sprintf("%vm", job["timeout-minutes"]))

	err := errors.Join(errMake, errLimit, errJob)
	if err != nil || limit <= shortest || limit >= longest {
		t.Errorf("the macos job has %s for a package and %s in all (%v), want a package limit between %s and that",
			limit, longest, err, shortest)
	}

	if matched := matchingTests(t, pattern, "session"); len(matched) != 1 {
		t.Errorf("TIMING_TEST %q matches %q of internal/session, want 1 test", pattern, matched)
	}
}

// TestMakefileRunsTestsWithALinkedTMPDIR checks the TMPDIR of the run of make
// test for the tests that resolve links: a link to a folder outside /tmp. The
// pattern of that run names each of them: go test -run passes when no test
// matches.
func TestMakefileRunsTestsWithALinkedTMPDIR(t *testing.T) {
	t.Parallel()

	const linked = `dir=$$(mktemp -d /var/tmp/agent-team.XXXXXX) && trap 'rm -r -- "$${dir:?}"' EXIT && ` +
		`mkdir "$$dir/real" && ln -s real "$$dir/link" && GOTMPDIR= TMPDIR="$$dir/link"`

	if got := makeVariable(t, "LINKED_TMPDIR"); got != linked {
		t.Errorf("the Makefile has LINKED_TMPDIR %q, want %q", got, linked)
	}

	pattern := strings.ReplaceAll(makeVariable(t, "LINK_TESTS"), "$$", "$")
	want := []string{
		"TestGuardGitConfigListNamesNoProgram", "TestGuardRandomWordsOfRemoval", "TestGuardRecursiveSimpleForm",
		"TestGuardVariableNames", "TestLockEndsWithACopy", "TestOldSessionConfig", "TestSessionConfig",
		"TestStartChecksLogin", "TestTakesForeign",
	}

	if got := matchingTests(t, pattern, "claude", "teamcore"); !slices.Equal(got, want) {
		t.Errorf("LINK_TESTS %q matches %q, want %q", pattern, got, want)
	}
}

// matchingTests returns the names of the tests of the packages below internal/
// that pattern matches, in order.
func matchingTests(t *testing.T, pattern string, packages ...string) []string {
	t.Helper()

	name := regexp.MustCompile(pattern)
	test := regexp.MustCompile(`(?m)^func (Test\w*)\(`)

	var matched []string

	for _, pkg := range packages {
		files, err := filepath.Glob(repoRoot + "/internal/" + pkg + "/*_test.go")
		if err != nil {
			t.Fatal(err)
		}

		for _, file := range files {
			for _, m := range test.FindAllStringSubmatch(readText(t, file), -1) {
				if name.MatchString(m[1]) {
					matched = append(matched, m[1])
				}
			}
		}
	}

	slices.Sort(matched)

	return matched
}
