// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// oldBrief is a brief from before the templates: it has no TEMPLATE field.
const oldBrief = "# Brief\n\nDo the thing.\n"

// fixture is a task folder with one defect and the problems that it must give.
type fixture struct {
	name string
	in   files
	want []string
}

// briefFixtures are the folders that change the first brief of the developer.
func briefFixtures(t *testing.T) []fixture {
	t.Helper()
	g, b := goodFolder(t), brief(t, tChangeBrief, memberDev)
	placeholder := value(t, tChangeBrief, "SCOPE")
	unknownTmpl := one(fileBriefDev, "unknown-template")
	return []fixture{
		{"a correct folder", g, nil},
		{"a field missing", g.dev(b.without(t, "LEAD")), one(fileBriefDev, kMissing)},
		{"an unknown field", g.dev(b.plus("NOTE", "x")), one(fileBriefDev, "unknown-field")},
		{"fields in another order", g.dev(b.swap(t, "SCOPE", "OUT OF SCOPE")), one(fileBriefDev, "field-order")},
		{"a field twice", g.dev(b.plus("SCOPE", "again")), one(fileBriefDev, "field-order")},
		{"an empty field", g.dev(b.with(t, "SCOPE", "")), one(fileBriefDev, "empty-field")},
		{"the placeholder", g.dev(b.with(t, "SCOPE", placeholder)), one(fileBriefDev, "unfilled-field")},
		{"a template that does not exist", g.dev(b.with(t, "TEMPLATE", "nonexistent-brief")), unknownTmpl},
		{"the task brief as a template", g.dev(b.with(t, "TEMPLATE", tTaskBrief)), unknownTmpl},
		{"a TASK ID that is not the folder name", g.dev(b.with(t, fTaskID, "other")), one(fileBriefDev, kBadValue)},
		{"a template that is not a brief", g.dev(b.with(t, "TEMPLATE", tReport)), unknownTmpl},
		{
			"a heading before the header", g.with(fileBriefDev, "# Brief\n\n## Overview\n\ntext\n\n"+b.text("")),
			one(fileBriefDev, kHeading),
		},
	}
}

// outputFixtures are the folders that change an output file.
func outputFixtures(t *testing.T) []fixture {
	t.Helper()
	g, rp, rv := goodFolder(t), output(t, tReport), output(t, tReview)
	blocked := rp.with(t, "VERDICT", vBlocked).with(t, fDoneWhen, unmetItems)
	wrongVerdict := output(t, tVerdict).with(t, "VERDICT", vApprove)
	badVerdict := one(fileVerdictAdv, kBadValue)
	notMet := rp.with(t, fDoneWhen, unmetItems)
	return []fixture{
		{"a VERDICT outside the set", g.report(rp.with(t, "VERDICT", "finished")), one(fileReportDev, kBadValue)},
		{"a VERDICT in another case", g.report(rp.with(t, "VERDICT", "Done")), one(fileReportDev, kBadValue)},
		{"a review VERDICT in a report", g.report(rp.with(t, "VERDICT", vApprove)), one(fileReportDev, kBadValue)},
		{"a report VERDICT in a review", g.review(rv.with(t, "VERDICT", doneValue)), one(fileReviewRev, kBadValue)},
		{"a review VERDICT in a verdict", g.with(fileVerdictAdv, wrongVerdict.text("V")), badVerdict},
		{"FINDINGS of another form", g.review(rv.with(t, "FINDINGS", "P0 0 P1 0 P2 0")), one(fileReviewRev, kBadValue)},
		{"a COMMIT that is not a full id", g.review(rv.with(t, fCommit, "abc123")), one(fileReviewRev, kBadValue)},
		{"a condition not met in a done report", g.report(notMet), one(fileReportDev, kDoneWhen)},
		{
			"a VERDICT that does not fit the counts", g.review(rv.with(t, "FINDINGS", "P0 0, P1 1, P2 0")),
			one(fileReviewRev, "verdict-fit"),
		},
		{"blocked with no open question", g.report(blocked), one(fileReportDev, "open-fit")},
	}
}

// folderFixtures are the folders with a missing file or a wrong set of files.
func folderFixtures(t *testing.T) []fixture {
	t.Helper()
	g := goodFolder(t)
	first := files{
		fileTaskBrief:   taskBrief(t).text("Task brief"),
		fileRoundOneDev: round(t, 1, fileTaskBrief).text("Brief"),
	}
	gap := g.with(fileRoundOneDev, round(t, 1, fileBriefDev).text("Brief")).
		with("brief-developer-fix-3.md", round(t, 3, fileRoundOneDev).text("Brief"))
	return []fixture{
		{"a round file with no first brief", first, one(fileRoundOneDev, "no-first-brief")},
		{"a gap in the round numbers", gap, one("brief-developer-fix-3.md", "round-gap")},
		{
			"an output file with no brief", g.with("report-ghost.md", output(t, tReport).text("R")),
			one("report-ghost.md", "no-brief"),
		},
		{"no task brief", g.without(fileTaskBrief), one(fileTaskBrief, "no-task-brief")},
		{"a file name that is not a task file name", g.with("report.md", "x"), one("report.md", kFileName)},
	}
}

// TestCheckFixtures checks A10 and A11: one fixture for each of the 16 kinds,
// and a folder that passes. Each fixture changes one file of a correct folder.
func TestCheckFixtures(t *testing.T) {
	t.Parallel()
	cases := slices.Concat(briefFixtures(t), outputFixtures(t), folderFixtures(t))
	compared := testutil.CountCases(t, 27)
	seen := map[string]bool{}
	for _, c := range cases {
		for _, w := range c.want {
			_, kind, _ := strings.Cut(w, ": ")
			seen[kind] = true
		}
	}
	if len(seen) != 16 {
		t.Errorf("the fixtures cover %d kinds, want 16: %v", len(seen), seen)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in)
			wantKinds(t, r, c.want...)
			if c.want == nil && (r.Checked != len(c.in) || len(r.Notes) != 0) {
				t.Errorf("checked %d files, %d notes; want %d and none", r.Checked, len(r.Notes), len(c.in))
			}
		})
	}
}

// TestCheckHeader checks C42 and C43: the title line, the heading before the
// header, and a heading line between two fields.
func TestCheckHeader(t *testing.T) {
	t.Parallel()
	report := output(t, tReport)
	const wantFields = 7
	if len(report) != wantFields {
		t.Fatalf("a report has %d fields, want %d", len(report), wantFields)
	}
	head, tail := report[:2].text("Report"), report[2:].text("")
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"title, fields", report.text("Report"), nil},
		{"title, sentence, fields", "# Report\n\nA sentence.\n\n" + report.text(""), nil},
		{"fields only", report.text(""), nil},
		{"title, round section, fields", "# Report\n\n## Round 1\n\n" + report.text(""), nil},
		{
			"title, overview, fields", "# Report\n\n## Overview\n\nA paragraph.\n\n" + report.text(""),
			one(fileReportDev, kHeading),
		},
		{"two titles", "# Report\n\n# Second title\n\n" + report.text(""), one(fileReportDev, kHeading)},
		{"heading with no title", "## Overview\n\ntext\n\n" + report.text(""), one(fileReportDev, kHeading)},
		{"level 2 between two fields", head + "## Notes\n\n" + tail, missing(fileReportDev, 2)},
		{"level 3 between two fields", head + "### Notes\n\n" + tail, missing(fileReportDev, 5)},
		{"a second level 1 between two fields", head + "# Notes\n\n" + tail, missing(fileReportDev, 5)},
		{"a file of 0 bytes", "", missing(fileReportDev, wantFields)},
		{"title and text only", "# Report\n\nNothing else.\n", missing(fileReportDev, wantFields)},
	}
	compared := testutil.CountCases(t, 12)
	good := goodFolder(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantKinds(t, run(t, good.with(fileReportDev, c.text)), c.want...)
		})
	}
}

// TestCheckZeroBytes checks C20: a task brief of 0 bytes lacks its 8 fields,
// and each of the 3 briefs gets the IDs that it lacks. A first brief of 0 bytes
// is skipped with a note, as is the report of its member.
func TestCheckZeroBytes(t *testing.T) {
	t.Parallel()
	r := run(t, goodFolder(t).with(fileTaskBrief, ""))
	wantKinds(t, r, slices.Concat(missing(fileTaskBrief, 8), one(fileBriefDev, kDoneWhen),
		one(fileBriefRev, kDoneWhen), one(fileBriefAdv, kDoneWhen))...)
	r = run(t, goodFolder(t).with(fileBriefDev, ""))
	wantKinds(t, r)
	if len(r.Notes) != 2 || r.Checked != 7 {
		t.Errorf("notes %v, checked %d; want 2 notes (the brief and the report) and 7 files", r.Notes, r.Checked)
	}
}
