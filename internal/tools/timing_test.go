// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMacJobRunsTimingTestAlone checks that the macOS job of the Platforms
// workflow names the timing test as the Makefile does, and that the Makefile
// has a -race run of ./... that skips that test and a run of it alone without
// -race. TestWorkflows pins the steps of the job. The pattern matches one test
// of internal/session: go test -run passes when no test matches.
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

	text := readText(t, makefile)
	compared := countCases(t, 2)

	for _, line := range []string{
		"\n\tgo test -race -shuffle=on -count=1 -coverprofile=coverage.out -skip '$(TIMING_TEST)' ./...\n",
		"\n\tgo test -count=1 -run '$(TIMING_TEST)' ./internal/session/\n",
	} {
		compared()

		if got := strings.Count(text, line); got != 1 {
			t.Errorf("the Makefile has %q %d times, want 1", line, got)
		}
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
