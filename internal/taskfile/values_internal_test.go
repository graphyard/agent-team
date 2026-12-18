// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	corelib "github.com/graphyard/agent-team/library"
)

// TestVerdictValuesMatchTemplates checks that the VERDICT values that the code
// accepts are the ones that each output template lists: 4 for a report, 4 for a
// review and 2 for a verdict (the table in section 5.1 of the team workflow
// design).
func TestVerdictValuesMatchTemplates(t *testing.T) {
	t.Parallel()
	cases := []struct {
		template string
		kind     fileKind
		count    int
	}{
		{templateReport, kindReport, 4},
		{templateReview, kindReview, 4},
		{templateVerdict, kindVerdict, 2},
	}
	const wantCases = 3
	if len(cases) != wantCases {
		t.Fatalf("%d cases, want %d", len(cases), wantCases)
	}
	for _, c := range cases {
		t.Run(c.template, func(t *testing.T) {
			t.Parallel()
			data, err := fs.ReadFile(corelib.FS, "task-templates/"+c.template+".md")
			if err != nil {
				t.Fatal(err)
			}
			v, ok := fieldValue(HeaderFields(data), fieldVerdict)
			if !ok {
				t.Fatalf("template %s has no VERDICT field", c.template)
			}
			var listed []string
			for w := range strings.SplitSeq(strings.Trim(v, "<>"), "|") {
				listed = append(listed, strings.TrimSpace(w))
			}
			got := verdictValues(c.kind)
			if len(got) != c.count || len(listed) != c.count {
				t.Errorf("%s: code %d, template %d, want %d", c.template, len(got), len(listed), c.count)
			}
			if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(listed))) {
				t.Errorf("%s: code accepts %q, the template lists %q", c.template, got, listed)
			}
		})
	}
}

// TestVerdictValuesOtherKinds checks that a file kind with no VERDICT has no values.
func TestVerdictValuesOtherKinds(t *testing.T) {
	t.Parallel()
	for _, k := range []fileKind{0, kindTaskBrief, kindBrief} {
		if got := verdictValues(k); got != nil {
			t.Errorf("verdictValues(%d) = %q, want none", k, got)
		}
	}
}

// TestFitProblem checks the counts that each VERDICT needs. The checks through
// files are in TestVerdictFit; this one shows the boundary of each rule.
func TestFitProblem(t *testing.T) {
	t.Parallel()
	cases := []struct {
		verdict   string
		c         counts
		unchecked int
		fits      bool
	}{
		{verdictApprove, counts{0, 0, 0}, 0, true},
		{verdictApprove, counts{0, 0, 1}, 0, false},
		{verdictNits, counts{0, 0, 9}, 0, true},
		{verdictNits, counts{0, 1, 0}, 0, false},
		{verdictNits, counts{1, 0, 0}, 0, false},
		{verdictChanges, counts{1, 0, 0}, 0, true},
		{verdictChanges, counts{0, 1, 0}, 0, true},
		{verdictChanges, counts{0, 0, 3}, 0, false},
		{verdictBlocked, counts{0, 0, 0}, 0, true},
		{verdictBlocked, counts{2, 2, 2}, 0, true},
		{verdictMerge, counts{0, 0, 3}, 0, true},
		{verdictMerge, counts{1, 0, 0}, 0, false},
		{verdictMerge, counts{0, 1, 0}, 0, false},
		{verdictNoMerge, counts{0, 0, 0}, 0, false},
		{verdictNoMerge, counts{0, 0, 0}, 1, true},
		{verdictNoMerge, counts{0, 1, 0}, 0, true},
		{verdictNoMerge, counts{1, 0, 0}, 0, true},
	}
	const wantCases = 17
	if len(cases) != wantCases {
		t.Fatalf("%d cases, want %d", len(cases), wantCases)
	}
	for _, c := range cases {
		if fits := fitProblem(c.verdict, c.c, c.unchecked) == ""; fits != c.fits {
			t.Errorf("fitProblem(%q, %v, %d) fits = %t, want %t", c.verdict, c.c, c.unchecked, fits, c.fits)
		}
	}
}

// TestProblemKinds checks the 16 kinds: each has a token in kebab case, and a
// value that is not a kind reads "unknown".
func TestProblemKinds(t *testing.T) {
	t.Parallel()
	const wantKinds = 16
	seen := map[string]bool{}
	for k := FileName; k <= HeadingBeforeHeader; k++ {
		name := k.String()
		if name == "unknown" || strings.ToLower(name) != name || strings.ContainsAny(name, " _") || seen[name] {
			t.Errorf("kind %d has the token %q", k, name)
		}
		seen[name] = true
	}
	if len(seen) != wantKinds || int(HeadingBeforeHeader) != wantKinds {
		t.Errorf("%d kinds, last is %d, want %d", len(seen), HeadingBeforeHeader, wantKinds)
	}
	for _, k := range []ProblemKind{0, -1, HeadingBeforeHeader + 1} {
		if got := k.String(); got != "unknown" {
			t.Errorf("ProblemKind(%d).String() = %q, want unknown", k, got)
		}
	}
}

// TestProblemAndNoteStrings checks the text of a problem and of a note.
func TestProblemAndNoteStrings(t *testing.T) {
	t.Parallel()
	p := Problem{File: "report-x.md", Kind: MissingField, Message: "lacks the field OPEN"}
	if got, want := p.String(), "report-x.md: missing-field: lacks the field OPEN"; got != want {
		t.Errorf("Problem.String() = %q, want %q", got, want)
	}
	n := Note{File: "brief-x.md", Message: "not checked"}
	if got, want := n.String(), "brief-x.md: note: not checked"; got != want {
		t.Errorf("Note.String() = %q, want %q", got, want)
	}
}
