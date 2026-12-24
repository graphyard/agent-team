// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
)

var (
	columns = regexp.MustCompile(` {2,}`)
	// changing is a commit or a count, which differ in each task.
	changing = regexp.MustCompile(`\b([0-9a-f]{8}|\d+)\b`)
)

// fixedTexts returns the fixed text of each line of a plan: the line without its
// path, and with N for each commit and count. Of equal lines in a row, it returns
// one.
func fixedTexts(plan string) []string {
	var rows []string
	for line := range strings.Lines(plan) {
		parts := columns.Split(strings.TrimSpace(line), 3)
		if len(parts) == 3 {
			parts = slices.Delete(parts, 1, 2)
		}
		rows = append(rows, changing.ReplaceAllString(strings.Join(parts, " "), "N"))
	}
	return slices.Compact(rows)
}

// TestExampleOfThePage compares the example of a plan in section 10.2 of the
// generator design with the plan of a task.
func TestExampleOfThePage(t *testing.T) {
	t.Parallel()
	_, section, _ := strings.Cut(text(t, "../../docs/20-config-generator.md"), "\n### 10.2 ")
	_, after, _ := strings.Cut(section, "\n**The output.**")
	_, after, _ = strings.Cut(after, "\n```text\n")
	example, _, _ := strings.Cut(after, "```\n")
	w := newGitWorld(t, nil)
	o := w.options()
	o.Apply = false
	plan, err := w.cleanWith(t, o, taskclean.Hooks{})
	check(t, err)
	got, want := fixedTexts(example), fixedTexts(plan)
	if len(want) != 6 || !slices.Equal(got, want) {
		t.Errorf("the texts of the example are\n%q\nwant the 6 texts of a plan\n%q", got, want)
	}
}
