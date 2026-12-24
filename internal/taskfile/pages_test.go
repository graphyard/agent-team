// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// TestPagesListTaskFiles checks that each page that lists the files that the
// command reads has the names of the files at the top, no other name, and the word
// that starts the name of each other file.
func TestPagesListTaskFiles(t *testing.T) {
	t.Parallel()
	pages := []struct{ page, start, end string }{
		{"README.md", "\n| `agent-team task check ", ". With "},
		{"docs/30-team-workflow.md", "\n**The command.** ", "in `outputs/`"},
		{"docs/20-config-generator.md", " Without a `<file>`, the command checks each", " It checks the files of no"},
	}
	names, words := taskfile.TopNames(), taskfile.ScanWords()
	if len(names) != 4 || len(words) != 4 {
		t.Fatalf("the command reads %q and the names that start with %q, want 4 and 4", names, words)
	}
	fileName := regexp.MustCompile("`([a-z-]+\\.md)`")
	compared := testutil.CountCases(t, 3)
	for _, p := range pages {
		t.Run(p.page, func(t *testing.T) {
			t.Parallel()
			defer compared()
			part := testutil.PagePart(t, p.page, p.start, p.end)
			var got []string
			for _, m := range fileName.FindAllStringSubmatch(part, -1) {
				got = append(got, m[1])
			}
			slices.Sort(got)
			if got = slices.Compact(got); !slices.Equal(got, names) {
				t.Errorf("the page names %q, want %q", got, names)
			}
			rest := fileName.ReplaceAllString(part, "") // task-brief.md also has the word brief
			for _, word := range words {
				if !regexp.MustCompile(`\b` + word + `\b`).MatchString(rest) {
					t.Errorf("the page does not name the files that start with %q", word)
				}
			}
		})
	}
}
