// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The file of the fit check of the architect, and a DONE WHEN with one
// condition and its met item.
const (
	fileReviewArch = "review-architect.md"
	fitItems       = "- D1 [command] serves T1: run the searches"
	fitMet         = "- D1: met: the searches ran"
)

// briefTo is a brief of the architect whose output file is file.
func briefTo(t *testing.T, file, doneWhen string) fields {
	t.Helper()
	return brief(t, tReviewBrief, memberArch).with(t, "FILE TO WRITE", file).with(t, fDoneWhen, doneWhen)
}

// later is a second brief of the architect, a round of the fit check.
func later(t *testing.T, file string) string {
	t.Helper()
	return briefTo(t, file, fitItems).with(t, "ROUND", "Review round 1").with(t, "BUILDS ON", fileBriefArch).
		text("Brief")
}

// TestOutputBriefByFile checks which brief an output file answers when a member
// has briefs for two files: the newest one whose FILE TO WRITE does not name
// another task file, and else the newest one.
func TestOutputBriefByFile(t *testing.T) {
	t.Parallel()
	const second = "brief-architect-fix-1.md"
	// folder is a task folder with the two briefs of the architect and its two
	// output files; the design answers D1 and D2, and the fit check D1.
	folder := func(first, next string) files {
		in := files{
			fileTaskBrief: taskBrief(t).text("Task brief"),
			fileBriefArch: briefTo(t, first, validItems).text("Brief"),
			second:        next,
			fileDesign:    design(t).text("Design"),
		}
		return in.with(fileReviewArch, output(t, tReview).with(t, fDoneWhen, fitMet).text("Review"))
	}
	// against is the problem of a design that is checked against the second brief.
	against := []string{fileDesign + ": done-when: D2 is not a condition of " + second}
	tests := []struct {
		name string
		in   files
		want []string
	}{
		{"a fit check after the design", folder(fileDesign, later(t, fileReviewArch)), nil},
		{
			"a name in backticks",
			folder(fileDesign, later(t, "`"+fileReviewArch+"`.")), nil,
		},
		{"a brief that names no file", folder(fileDesign, later(t, "the design, as before")), against},
		{
			// Each brief names another file, so the design answers the newest one.
			"no brief for the design", folder(fileReviewArch, later(t, fileReportDev)),
			slices.Concat(against, []string{
				fileReviewArch + ": done-when: lacks D2 of " + fileBriefArch,
			}),
		},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, tt.in)
			if got := lines(r); !slices.Equal(got, slices.Sorted(slices.Values(tt.want))) || r.Checked != 5 {
				t.Errorf("checked %d, problems %q; want 5 and %q", r.Checked, got, tt.want)
			}
		})
	}
}
