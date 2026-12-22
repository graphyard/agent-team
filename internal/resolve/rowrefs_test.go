// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// oldRowForms returns the forms of a reference from before the move, when a backlog
// item was a row of a table: the words "row that starts" ("rows that start",
// "the one that starts", with or without "with") and the word "row" or "rows",
// with or without a colon and a capital letter. Each is refused only when a
// quoted text follows (design section 4), so that a sentence such as "the one
// that starts the work" is valid. Whitespace joins the words, so a phrase that
// wraps over two lines is found.
func oldRowForms() []*regexp.Regexp {
	return []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(?:rows?|ones?)\s+that\s+starts?\s+(?:with\s+)?[“"]`),
		regexp.MustCompile(`\b[Rr]ows?\b:?\s+[“"]`),
	}
}

// oldRowRefs returns a problem for each old form of a reference in the places
// that the checks of the IDs read (refForms). The dated records and the design
// page, which quote the old form, are not read.
func oldRowRefs(fsys fs.FS) []string {
	forms := oldRowForms()
	return readRefFiles(fsys, func(name, text string, _ []*regexp.Regexp) []string {
		var problems []string
		for _, re := range forms {
			for _, loc := range re.FindAllStringIndex(text, -1) {
				line := 1 + strings.Count(text[:loc[0]], "\n")
				problems = append(problems, fmt.Sprintf("%s:%d: %q is the old form of a reference: use the ID",
					name, line, text[loc[0]:loc[1]]))
			}
		}
		return problems
	})
}

// TestNoRowReferences checks which places refuse the old forms of a reference (C31).
func TestNoRowReferences(t *testing.T) {
	t.Parallel()
	const (
		lesson  = ".agent-team/feedback/lessons/I-1.md"
		persona = ".agent-team/personas/lead-trial.yaml"
		page    = "docs/80-development/50-process-feedback.md"
		adr     = "docs/90-decisions/0045-x.md"
		plan    = "docs/80-development/plans/p-plan.md"
		starts  = `the row that starts "Put three decisions"`
		quoted  = `waits on the backlog row "Add a guard"`
	)
	tests := []struct {
		name string
		path string
		text string
		want bool // whether the old form is refused
	}{
		{name: "a lesson, row that starts", path: lesson, text: starts, want: true},
		{name: "a lesson, row and a quote", path: lesson, text: quoted, want: true},
		{name: "a persona, row that starts", path: persona, text: starts, want: true},
		{name: "a persona, row and a quote", path: persona, text: quoted, want: true},
		{name: "a docs page, row that starts", path: page, text: starts, want: true},
		{name: "a docs page, row and a quote", path: page, text: quoted, want: true},
		{name: "an ADR, row that starts", path: adr, text: starts},
		{name: "an ADR, row and a quote", path: adr, text: quoted},
		{name: "a plan, row that starts", path: plan, text: starts},
		{name: "the design page, row that starts", path: backlogDesign, text: starts},
		{name: "the design page, row and a quote", path: backlogDesign, text: quoted},
		{name: "a typographic quote", path: page, text: "the row “Put three decisions”", want: true},
		{name: "the plural and a quote", path: page, text: `see the rows "Add a guard" and "Fix a gap"`, want: true},
		{name: "a colon and a quote", path: page, text: `Related rows: "Add a guard"`, want: true},
		{name: "the one that starts", path: page, text: `the one that starts "Add a guard"`, want: true},
		{name: "rows that start and a quote", path: page, text: `the rows that start "Add a guard"`, want: true},
		{name: "ones that start with a quote", path: page, text: `the ones that start with "Add a guard"`, want: true},
		{name: "a capital, that starts, a quote", path: page, text: `Row that starts "Add a guard"`, want: true},
		{name: "the one that starts, plain", path: page, text: "The first brief is the one that starts the work."},
		{name: "rows that start, plain English", path: page, text: "The rows that start the table are headings."},
		{name: "ones that start, plain English", path: page, text: "Take the ones that start with the word Add."},
		{name: "a capital row that starts, plain English", path: page, text: "Row that starts the line wraps."},
		{name: "a capital letter, a colon and a quote", path: page, text: `Rows: "Add a guard"`, want: true},
		{name: "a phrase that wraps over two lines", path: page, text: "the row that\nstarts \"x\"", want: true},
		{name: "the word row with no quote", path: page, text: "a backlog row of the old table"},
		{name: "a session file", path: ".agent-team/sessions/s1/notes.md", text: starts},
	}
	compared := testutil.CountCases(t, 26)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			fsys := fstest.MapFS{tt.path: &fstest.MapFile{Data: []byte(tt.text + "\n")}}
			got := strings.Join(oldRowRefs(fsys), "\n")
			if tt.want && !strings.Contains(got, tt.path+":") {
				t.Errorf("oldRowRefs = %q, want a problem in %s", got, tt.path)
			}
			if !tt.want && got != "" {
				t.Errorf("oldRowRefs = %q, want none", got)
			}
		})
	}
}

// TestNoRowReferencesOnDisk checks that this repository has no old form of a
// reference in the places that section 4 of the design reads.
func TestNoRowReferencesOnDisk(t *testing.T) {
	t.Parallel()
	for _, p := range oldRowRefs(os.DirFS(repoDir())) {
		t.Error(p)
	}
}
