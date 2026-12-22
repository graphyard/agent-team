// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// makeIndexCommand matches the one command of the make target index: the golden
// files are written again (AGENT_TEAM_UPDATE_GOLDEN=1) by the tests that the
// pattern selects, in the package that holds the index tests.
var makeIndexCommand = regexp.MustCompile(
	`(?m)^AGENT_TEAM_UPDATE_GOLDEN=1 go test -count=1 -run '([^']+)' (\S+)$`)

// indexTestNames are the tests that compare an index with its generated text:
// TestLessonIndex for the lesson index and TestBacklogIndex for the backlog
// index.
func indexTestNames() []string { return []string{"TestBacklogIndex", "TestLessonIndex"} }

// TestMakeIndexTarget checks the make target index without running the tests: a
// dry run (make -n) prints its command, and go test -list shows which tests the
// pattern of that command selects. The command must write the golden files
// again, name this package, and select the two tests of the indexes and no other.
func TestMakeIndexTarget(t *testing.T) {
	t.Parallel()
	dry := exec.CommandContext(t.Context(), "make", "-n", "-C", repoDir(), "index") //nolint:gosec // Fixed arguments.
	out, err := dry.CombinedOutput()
	if err != nil {
		t.Fatalf("make -n index: %v\n%s", err, out)
	}
	m := makeIndexCommand.FindStringSubmatch(string(out))
	if m == nil {
		t.Fatalf("make -n index prints no command of the form %s:\n%s", makeIndexCommand, out)
	}
	if m[2] != "./internal/resolve/" {
		t.Errorf("make index runs the package %s, want ./internal/resolve/", m[2])
	}
	//nolint:gosec // The pattern and the package are those of the Makefile.
	list := exec.CommandContext(t.Context(), "go", "test", "-list", m[1], m[2])
	list.Dir = repoDir()
	listed, err := list.Output()
	if err != nil {
		t.Fatalf("go test -list %s %s: %v", m[1], m[2], err)
	}
	var names []string
	for line := range strings.SplitSeq(string(listed), "\n") {
		if strings.HasPrefix(line, "Test") {
			names = append(names, line)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, indexTestNames()) {
		t.Errorf("make index selects the tests %v, want %v", names, indexTestNames())
	}
}
