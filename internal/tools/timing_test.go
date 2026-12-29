// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMakefileTestRuns checks each line of the Makefile that runs go test, in
// order. Only the timing test, the function coverage, the sources check and the
// indexes run without -race. Each run of make test has the limit TEST_LIMIT for
// a package.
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
		"go -C internal/tools test -race -shuffle=on -count=1 -timeout $(TEST_LIMIT) ./...",
		"go test -tags sourcescheck -count=1 -v ./internal/sourcescheck/",
		"AGENT_TEAM_UPDATE_GOLDEN=1 go test -count=1 -run '$(INDEX_TESTS)' ./internal/resolve/",
	}
	compared := countCases(t, 6)

	for i, line := range regexp.MustCompile(`(?m)^\t.*\bgo\b.*\btest\b.*$`).FindAllString(readText(t, makefile), -1) {
		compared()

		if i >= len(want) || line != "\t"+want[i] {
			t.Errorf("test run %d of the Makefile is %q, want the lines %q", i+1, line, want)
		}
	}
}

// TestMacJobRunsTimingTestAlone checks that the macOS job of the Platforms
// workflow names the timing test as the Makefile does. TestWorkflows pins the
// steps of the job. The pattern matches one test of internal/session: go test
// -run passes when no test matches.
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

	files, err := filepath.Glob(repoRoot + "/internal/session/*_test.go")
	if err != nil {
		t.Fatal(err)
	}

	name := regexp.MustCompile(pattern)
	matched := 0

	for _, file := range files {
		for _, m := range regexp.MustCompile(`(?m)^func (Test\w*)\(`).FindAllStringSubmatch(readText(t, file), -1) {
			if name.MatchString(m[1]) {
				matched++
			}
		}
	}

	if matched != 1 {
		t.Errorf("TIMING_TEST %q matches %d tests of internal/session, want 1", pattern, matched)
	}
}
