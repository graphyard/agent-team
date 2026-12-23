// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// roundSection returns a round section of an output file: a level 2 heading and
// the fields of the round.
func roundSection(title string, f fields) string { return "## " + title + "\n\n" + f.text("") + "\n" }

// TestCheckOutputRounds checks C37 and C44: the newest round of an output file
// is checked, and an earlier round is not.
func TestCheckOutputRounds(t *testing.T) {
	t.Parallel()
	good := goodFolder(t)
	ok := output(t, tReport)
	bad := ok.with(t, "VERDICT", "bogus")
	top, rule, title := ok.text("Report"), "\n## Rulings\n\ntext\n", "# Report\n\n"
	wrong := one(fileReportDev, kBadValue)
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"two rounds, the newest right", title + roundSection("Round 1", bad) + roundSection("Round 2", ok), nil},
		{"two rounds, the newest wrong", title + roundSection("Round 1", ok) + roundSection("Round 2", bad), wrong},
		{"blank lines after the round heading", "# Report\n\n## Round 2\n\n\n\n" + ok.text(""), nil},
		{"rulings and process notes after the header", top + rule + "\n## Process notes\n\ntext\n", nil},
		{"a NOTE line in a value", ok.plus("NOTE", "x").text("Report"), one(fileReportDev, "unknown-field")},
		{"header at the top, then a later round", top + "\n" + roundSection("Round 2", ok), nil},
		{
			"header at the top, a wrong round 2, a right round 3",
			top + "\n" + roundSection("Round 2", bad) + roundSection("Round 3", ok), nil,
		},
		{
			"a round that holds only text, then a round",
			"# Report\n\n## Round 1\n\nOnly text.\n\n" + roundSection("Round 2", ok), nil,
		},
		{
			"a sentence before the fields of a round", "# Report\n\n## Round 1\n\nA sentence.\n\n" + ok.text(""),
			one(fileReportDev, kHeading),
		},
		{"a round, then rulings", "# Report\n\n" + roundSection("Round 1", ok) + rule, nil},
		{"the header wrong, a later round right", bad.text("Report") + "\n" + roundSection("Round 2", ok), nil},
		{"the header right, a later round wrong", top + "\n" + roundSection("Round 2", bad), wrong},
	}
	compared := testutil.CountCases(t, 12)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantKinds(t, run(t, good.with(fileReportDev, c.text)), c.want...)
		})
	}
}

// roundCase is a task folder with round files and the problems that it must give.
type roundCase struct {
	name string
	in   files
	want []string
	msg  string // text that the message of a problem must hold
}

// reviewRound is round file n of the reviewer, which builds on its first brief.
func reviewRound(t *testing.T, n int) fields {
	t.Helper()
	return brief(t, tReviewBrief, memberReviewer).with(t, "ROUND", "Review round "+strconv.Itoa(n)).
		with(t, "BUILDS ON", fileBriefRev)
}

// verdictRound is the first round file of the adversarial reviewer, for verdict
// number, which builds on the file builds. Its ROUND has the number of the verdict.
func verdictRound(t *testing.T, builds, number string) fields {
	t.Helper()
	return brief(t, tVerdictBrief, memberAdversary).with(t, "ROUND", "Verdict "+number).
		with(t, "BUILDS ON", builds).with(t, "VERDICT NUMBER", number)
}

// roundCases are the folders of TestCheckRounds.
func roundCases(t *testing.T) []roundCase {
	t.Helper()
	g := goodFolder(t)
	const fix2, fix3 = "brief-developer-fix-2.md", "brief-developer-fix-3.md"
	const fix13 = "brief-developer-fix-13.md"
	const fixRev1, fixRev2 = "brief-reviewer-fix-1.md", "brief-reviewer-fix-2.md"
	r1, b := round(t, 1, fileBriefDev), brief(t, tChangeBrief, memberDev)
	text2 := round(t, 2, fileRoundOneDev).text("Brief")
	noFirst := g.without(fileBriefDev).with(fileRoundOneDev, round(t, 1, fileTaskBrief).text("Brief"))
	noFirst2 := g.without(fileBriefDev).with(fix2, round(t, 2, fileTaskBrief).text("B")).
		with(fix3, round(t, 3, fix2).text("B"))
	inRound := func(f fields) files { return g.with(fileRoundOneDev, f.text("B")) }
	badRound, badFirst := one(fileRoundOneDev, kBadValue), one(fileBriefDev, kBadValue)
	const verdict3 = "verdict-3-adversarial-reviewer.md"
	v3, badVerdict := verdictRound(t, fileBriefAdv, "3"), one(fileBriefAdvFix, kBadValue)
	verdictFix := func(f fields) files { return g.with(fileBriefAdvFix, f.text("Brief")) }
	return []roundCase{
		{"a correct round file", inRound(r1), nil, ""},
		{"ROUND names another number", inRound(r1.with(t, "ROUND", "Fix round 2")), badRound, ""},
		{"no ROUND in a round file", inRound(r1.without(t, "ROUND")), one(fileRoundOneDev, kMissing), ""},
		{"ROUND says first brief", inRound(r1.with(t, "ROUND", "first brief")), badRound, ""},
		{"BUILDS ON a file that does not exist", inRound(r1.with(t, "BUILDS ON", "brief-ghost.md")), badRound, ""},
		{"BUILDS ON none in a round file", inRound(r1.with(t, "BUILDS ON", noneValue)), badRound, ""},
		{"BUILDS ON the round file itself", inRound(r1.with(t, "BUILDS ON", fileRoundOneDev)), badRound, ""},
		{"BUILDS ON a later round", inRound(r1.with(t, "BUILDS ON", fix2)).with(fix2, text2), badRound, ""},
		{"BUILDS ON a later round of another member", inRound(r1.with(t, "BUILDS ON", fixRev2)).
			with(fixRev1, reviewRound(t, 1).text("B")).with(fixRev2, reviewRound(t, 2).text("B")), nil, ""},
		{"BUILDS ON a verdict file with a higher number", g.with(verdict3, output(t, tVerdict).text("V")).
			with(fileBriefAdvFix, verdictRound(t, verdict3, "3").text("Brief")), nil, ""},
		{"BUILDS ON a file in a folder", g.with("sub/brief-x.md", "x").with(fileRoundOneDev,
			r1.with(t, "BUILDS ON", "sub/brief-x.md").text("B")), badRound, ""},
		{"a first brief that builds on a file", g.dev(b.with(t, "BUILDS ON", fileReportDev)), badFirst, ""},
		{"a first brief with a round ROUND", g.dev(b.with(t, "ROUND", "Fix round 1")), badFirst, ""},
		{
			"rounds 1 and 3", inRound(r1).with(fix3, round(t, 3, fileRoundOneDev).text("B")),
			one(fix3, "round-gap"), "missing: 2;",
		},
		{"round 3 only", g.with(fix3, round(t, 3, fileBriefDev).text("B")), one(fix3, "round-gap"), "missing: 1, 2;"},
		{
			"a message lists at most 10 missing numbers", g.with(fix13, round(t, 13, fileBriefDev).text("B")),
			one(fix13, "round-gap"), "missing: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10;",
		},
		{"rounds 1 to 3", inRound(r1).with(fix2, text2).with(fix3, round(t, 3, fix2).text("B")), nil, ""},
		{"rounds 1 and 2, no first brief", noFirst.with(fix2, text2), one(fileRoundOneDev, "no-first-brief"), ""},
		{
			"rounds 2 and 3, no first brief", noFirst2,
			[]string{fix2 + ": no-first-brief", fix2 + ": round-gap"},
			"missing: 1;",
		},
		{"a second verdict number", g.with(verdict3, output(t, tVerdict).text("V")).
			with(fileBriefAdvFix, verdictRound(t, fileBriefAdv, "3").text("Brief")), nil, ""},
		{
			"a verdict round with the number of its file", verdictFix(v3.with(t, "ROUND", "Verdict 1")), badVerdict,
			`ROUND is "Verdict 1", but VERDICT NUMBER is 3: write Verdict 3`,
		},
		{
			"a verdict round with the words of a fix round", verdictFix(v3.with(t, "ROUND", "Fix round 3")), badVerdict,
			`ROUND is "Fix round 3", but VERDICT NUMBER is 3: write Verdict 3`,
		},
		{
			"a VERDICT NUMBER that is no number", verdictFix(v3.with(t, "VERDICT NUMBER", "three")), badVerdict,
			`VERDICT NUMBER is "three"`,
		},
		{"a first verdict brief with a later number", g.without(fileVerdictAdv).with(fileBriefAdv,
			brief(t, tVerdictBrief, memberAdversary).with(t, "VERDICT NUMBER", "2").text("Brief")), nil, ""},
	}
}

// TestCheckRounds checks C4 and C5: the fields of a round file, and the
// missing first brief and gap in the round numbers.
func TestCheckRounds(t *testing.T) {
	t.Parallel()
	cases := roundCases(t)
	compared := testutil.CountCases(t, 24)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in)
			wantKinds(t, r, c.want...)
			if !strings.Contains(messages(r), c.msg) {
				t.Errorf("problems %q lack %q", messages(r), c.msg)
			}
		})
	}
}

// TestCheckSkipsOlderFiles checks T-24, T-26 and T-34, C36 and C39 to C41: a
// brief with no TEMPLATE field, and the output file of its member, are skipped
// with a note and counted; the file name and the rounds are still checked.
func TestCheckSkipsOlderFiles(t *testing.T) {
	t.Parallel()
	const steward = "brief-process-steward"
	round1 := round(t, 1, fileBriefDev).text("Brief")
	report := output(t, tReport).text("Report")
	tb := taskBrief(t)
	cases := []struct {
		name        string
		in          files
		want        []string
		notes, seen int
	}{
		{
			"a brief and a report from before the templates",
			files{fileBriefDev: oldBrief, fileReportDev: "# Report\n\ntext\n"},
			nil, 2, 2,
		},
		{
			"a report with no brief",
			files{"report-ghost.md": "# Report\n\ntext\n"},
			one("report-ghost.md", "no-brief"), 0, 1,
		},
		{
			"an old first brief, a templated round and report, no task brief",
			files{fileBriefDev: oldBrief, fileRoundOneDev: round1, fileReportDev: report},
			one(fileTaskBrief, "no-task-brief"), 1, 3,
		},
		{"the same with a task brief", files{
			fileTaskBrief: tb.text("Task brief"), fileBriefDev: oldBrief,
			fileRoundOneDev: round1, fileReportDev: report,
		}, nil, 1, 4},
		{"an archived folder with a gap", files{
			steward + ".md": oldBrief, steward + "-fix-3.md": oldBrief, steward + "-fix-4.md": oldBrief,
		}, one(steward+"-fix-3.md", "round-gap"), 3, 3},
		{
			"an old brief and a task brief that lacks a field",
			files{fileBriefDev: oldBrief, fileTaskBrief: tb.without(t, "STOP AT").text("Task brief")},
			one(fileTaskBrief, kMissing), 1, 2,
		},
		{"the files of an older task folder", files{
			fileBriefDev: oldBrief, fileBriefRev: oldBrief, fileBriefAdv: oldBrief, fileReportDev: oldBrief,
			fileReviewRev: oldBrief, fileVerdictAdv: oldBrief, fileLog: "# Log\n",
			"status.md": "# Status\n\nOPEN FINDINGS: none\n",
		}, nil, 6, 8},
	}
	compared := testutil.CountCases(t, 7)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in)
			wantKinds(t, r, c.want...)
			if len(r.Notes) != c.notes || r.Checked != c.seen {
				t.Errorf("notes %v, checked %d; want %d notes and %d files", r.Notes, r.Checked, c.notes, c.seen)
			}
		})
	}
}
