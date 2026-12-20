// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMacJobRunsTimingTestAlone checks lines of the macOS job of the Scheduled
// workflow and of the Makefile. Both files have a -race run of ./... that skips
// the timing test, and a -race run of that test alone. The job names the test
// as the Makefile does, has the run of the test alone in a step of its own that
// also runs after a failed step, and has the text go test only in these two
// runs. The name matches one test of internal/session: go test -run passes when
// no test matches.
func TestMacJobRunsTimingTestAlone(t *testing.T) {
	t.Parallel()

	pattern := strings.ReplaceAll(makeVariable(t, "TIMING_TEST"), "$$", "$")
	workflow := readText(t, repoRoot+"/.github/workflows/scheduled.yml")

	job := regexp.MustCompile(`(?s)\n {2}macos:\n(.*?)\n {2}[a-z]+:\n`).FindStringSubmatch(workflow)
	if job == nil {
		t.Fatal("scheduled.yml has no macos job")
	}

	const inJob, inMake = "macos job", "Makefile"

	texts := map[string]string{inJob: job[1], inMake: readText(t, makefile)}
	wants := []struct {
		in, text string
		count    int
	}{
		{inJob, "\n      TIMING_TEST: " + pattern + "\n", 1},
		{inJob, "\n      - run: go test -race -shuffle=on -skip \"$TIMING_TEST\" ./...\n", 1},
		{inJob, "\n      - if: success() || failure()\n" +
			"        run: go test -race -count=1 -v -run \"$TIMING_TEST\" ./internal/session/\n", 1},
		{inJob, "go test", 2},      // only the two runs hold it
		{inJob, "TIMING_TEST:", 1}, // only the env of the job holds it
		{inMake, "\n\tgo test -race -shuffle=on -count=1 -coverprofile=coverage.out" +
			" -skip '$(TIMING_TEST)' ./...\n", 1},
		{inMake, "\n\tgo test -race -count=1 -run '$(TIMING_TEST)' ./internal/session/\n", 1},
	}
	compared := countCases(t, 7)

	for _, want := range wants {
		compared()

		if got := strings.Count(texts[want.in], want.text); got != want.count {
			t.Errorf("the %s has %q %d times, want %d", want.in, want.text, got, want.count)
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
