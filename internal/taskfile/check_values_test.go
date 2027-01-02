// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// withBriefField returns the folder with a field of the developer brief changed.
func withBriefField(t *testing.T, name, value string) files {
	t.Helper()
	return goodFolder(t).dev(brief(t, tChangeBrief, memberDev).with(t, name, value))
}

// TestCheckDoneWhenItems checks A12 and C6: the form of the DONE WHEN items of
// a brief. The 8 bad items give one problem each; the serves clauses are in
// TestCheckServes.
func TestCheckDoneWhenItems(t *testing.T) {
	t.Parallel()
	bad := []struct{ name, value string }{
		{"no kind", "- D1 serves T1: x"},
		{"an unknown kind", "- D1 [other] serves T1: x"},
		{"an empty text", "- D1 [command] serves T1:"},
		{"D0", "- D0 [command] serves T1: x"},
		{"D01", "- D01 [command] serves T1: x"},
		{"D-1", "- D-1 [command] serves T1: x"},
		{"an ID that overflows", "- D99999999999999999999 [command] serves T1: x"},
		{"an ID twice", "- D1 [command] serves T1: x\n- D1 [file] serves T1: y"},
	}
	const wantBad = 8
	if len(bad) != wantBad {
		t.Fatalf("%d bad cases, want %d", len(bad), wantBad)
	}
	for _, c := range bad {
		t.Run("bad: "+c.name, func(t *testing.T) {
			t.Parallel()
			wantOf(t, run(t, withBriefField(t, fDoneWhen, c.value)), fileBriefDev, kDoneWhen)
		})
	}
	good := []string{
		validItems,
		"- D1 [command] serves T1: run it\n  and read the output",
		"- D1 [command] serves T1: run it\n\tand read the output",
		"- D1 [commit] serves gates: a commit",
		"- D1 [file] serves T1: x\n- D2 [file] serves T2: y\n- D10 [command] serves T1: z",
	}
	const wantGood = 5
	if len(good) != wantGood {
		t.Fatalf("%d good cases, want %d", len(good), wantGood)
	}
	for i, v := range good {
		t.Run("good "+strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			wantOf(t, run(t, withBriefField(t, fDoneWhen, v)), fileBriefDev)
		})
	}
}

// TestCheckServes checks C30: the serves clause of an item names IDs of the
// task brief, or the word gates alone.
func TestCheckServes(t *testing.T) {
	t.Parallel()
	const second = "\n- D2 [file] serves T1: x"
	refused := []struct{ name, value string }{
		{"no serves clause", "- D1 [command]: run it" + second},
		{"an ID that the task brief lacks", "- D1 [command] serves T9: run it" + second},
		{"serves with no ID", "- D1 [command] serves : run it" + second},
		{"gates with an ID", "- D1 [command] serves gates, T1: run it" + second},
	}
	const wantRefused = 4
	if len(refused) != wantRefused {
		t.Fatalf("%d refused cases, want %d", len(refused), wantRefused)
	}
	for _, c := range refused {
		t.Run("refused: "+c.name, func(t *testing.T) {
			t.Parallel()
			wantOf(t, run(t, withBriefField(t, fDoneWhen, c.value)), fileBriefDev, kDoneWhen)
		})
	}
	passes := []string{
		"- D1 [command] serves T1,T2: run it" + second,
		"- D1 [command] serves T1, T2: run it" + second,
		"- D1 [command] serves gates: run it" + second,
	}
	const wantPasses = 3
	if len(passes) != wantPasses {
		t.Fatalf("%d passing cases, want %d", len(passes), wantPasses)
	}
	for _, v := range passes {
		t.Run("passes: "+strings.Fields(v)[3], func(t *testing.T) {
			t.Parallel()
			wantOf(t, run(t, withBriefField(t, fDoneWhen, v)), fileBriefDev)
		})
	}
	t.Run("no task brief to name an ID in", func(t *testing.T) {
		t.Parallel()
		in := withBriefField(t, fDoneWhen, "- D1 [command] serves T9: run it"+second).without(fileTaskBrief)
		wantOf(t, run(t, in), fileBriefDev)
	})
}

// TestCheckTaskBrief checks C29 and A25: the task brief, and the problem of a
// task folder that has briefs from the templates and no task brief.
func TestCheckTaskBrief(t *testing.T) {
	t.Parallel()
	tb := taskBrief(t)
	only := func(f fields) files { return files{fileTaskBrief: f.text("Task brief")} }
	placeholder := value(t, tTaskBrief, "GOAL")
	cases := []struct {
		name string
		in   files
		want []string
	}{
		{"the task brief only", only(tb), nil},
		{"a templated brief, no task brief", goodFolder(t).without(fileTaskBrief), one(fileTaskBrief, "no-task-brief")},
		{"an older brief and no task brief", files{fileBriefDev: oldBrief}, nil},
		{"STOP AT missing", only(tb.without(t, "STOP AT")), one(fileTaskBrief, kMissing)},
		{"T0", only(tb.with(t, fDoneWhen, "- T0: x")), one(fileTaskBrief, kDoneWhen)},
		{"T01", only(tb.with(t, fDoneWhen, "- T01: x")), one(fileTaskBrief, kDoneWhen)},
		{"T1 twice", only(tb.with(t, fDoneWhen, "- T1: x\n- T1: y")), one(fileTaskBrief, kDoneWhen)},
		{"an item that is not in the form", only(tb.with(t, fDoneWhen, "- T1 x")), one(fileTaskBrief, kDoneWhen)},
		{"an item with no condition", only(tb.with(t, fDoneWhen, "- T1:")), one(fileTaskBrief, kDoneWhen)},
		{"a TASK ID that is not the folder name", only(tb.with(t, fTaskID, "other")), one(fileTaskBrief, kBadValue)},
		{"a field with the placeholder", only(tb.with(t, "GOAL", placeholder)), one(fileTaskBrief, "unfilled-field")},
		{"CONTEXT none", only(tb.with(t, "CONTEXT", noneValue)), nil},
	}
	compared := testutil.CountCases(t, 12)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantKinds(t, run(t, c.in), c.want...)
		})
	}
}

// noneWords returns each word that says "nothing".
func noneWords() []string { return []string{noneValue, "n/a", "na", "-", "nothing", "no"} }

// TestCheckDependents checks C28 and A13: DEPENDENTS is not only a word for
// none. 27 values are refused and 8 pass.
func TestCheckDependents(t *testing.T) {
	t.Parallel()
	words := noneWords()
	refused := append(slices.Clone(words), "NONE", "None.", "  n/a  ", "none: none",
		"- none", "* none", "12. None.", "- -", "- none:", "- none: none", "none:\n- none",
		"`none`", "- **None**.", "`none.`", "` none\t`")
	for _, w := range words {
		refused = append(refused, w+":")
	}
	const wantRefused = 27
	if len(refused) != wantRefused {
		t.Fatalf("%d refused values, want %d", len(refused), wantRefused)
	}
	for _, v := range refused {
		t.Run("refused: "+v, func(t *testing.T) {
			t.Parallel()
			wantOf(t, run(t, withBriefField(t, "DEPENDENTS", v)), fileBriefDev, "empty-field")
		})
	}
	passes := []string{
		"none: no name is added", "- none: no name is added", "no callers in the repo", "nonexistent", "nap",
		// A value of two list items is not one word for none (T-65).
		"- none\n- the callers", "- the callers\n- none", "- none\n- none",
	}
	const wantPasses = 8
	if len(passes) != wantPasses {
		t.Fatalf("%d passing values, want %d", len(passes), wantPasses)
	}
	for _, v := range passes {
		t.Run("passes: "+v, func(t *testing.T) {
			t.Parallel()
			wantOf(t, run(t, withBriefField(t, "DEPENDENTS", v)), fileBriefDev)
		})
	}
	t.Run("another field may be none", func(t *testing.T) {
		t.Parallel()
		wantOf(t, run(t, withBriefField(t, "OWNER DECISIONS", noneValue)), fileBriefDev)
	})
}

// verdictCase is an output file with a VERDICT and the counts of FINDINGS, and
// whether the VERDICT fits them.
type verdictCase struct {
	name, tmpl, verdict, findings, body string
	fits                                bool
}

// reviewCases are the cases of TestVerdictFit for a review.
func reviewCases() []verdictCase {
	const (
		oneP2 = "P0 0, P1 0, P2 1"
		oneP1 = "P0 0, P1 1, P2 0"
		oneP0 = "P0 1, P1 0, P2 0"
		wide  = "P0 5, P1 5, P2 5"
	)
	return []verdictCase{
		{"approve, all 0", tReview, vApprove, zeroCounts, "", true},
		{"approve with P2 1", tReview, vApprove, oneP2, "", false},
		{"approve-with-nits with P2 3", tReview, vNits, "P0 0, P1 0, P2 3", "", true},
		{"approve-with-nits with P1 1", tReview, vNits, oneP1, "", false},
		{"changes-requested with 0, 0", tReview, vChanges, zeroCounts, "", false},
		{"changes-requested with P0 1", tReview, vChanges, oneP0, "", true},
		{"changes-requested with P1 1", tReview, vChanges, oneP1, "", true},
		{"blocked with 0", tReview, vBlocked, zeroCounts, "", true},
		{"blocked with many", tReview, vBlocked, wide, "", true},
		{"merge, all 0", tVerdict, vMerge, zeroCounts, "", true},
		{"merge with P1 1", tVerdict, vMerge, oneP1, "", false},
		{"merge with P0 1", tVerdict, vMerge, oneP0, "", false},
		{"merge with P2 1", tVerdict, vMerge, oneP2, "", true},
	}
}

// noMergeCases are the cases of TestVerdictFit for the verdict no merge.
func noMergeCases() []verdictCase {
	const section = "\n## Not checked\n\n"
	no := func(name, findings, body string, fits bool) verdictCase {
		return verdictCase{name, tVerdict, vNoMerge, findings, body, fits}
	}
	return []verdictCase{
		no("no merge, 0, 0, no section", zeroCounts, "", false),
		no("no merge with P1 1", "P0 0, P1 1, P2 0", "", true),
		no("no merge with P0 1", "P0 1, P1 0, P2 0", "", true),
		no("no merge, an empty section", zeroCounts, section, false),
		no("no merge, the item none", zeroCounts, section+"- none\n", false),
		no("no merge, the item n/a", zeroCounts, section+"- n/a\n", false),
		no("no merge, the item none in backticks", zeroCounts, section+"- `none`\n", false),
		no("no merge, the section in a fence", zeroCounts, "\n## Body\n\n```\n## Not checked\n\n- x\n```\n", false),
		no("no merge, level 3 heading", zeroCounts, "\n### Not checked\n\n- x\n", false),
		no("no merge, lower case heading", zeroCounts, "\n## not checked\n\n- x\n", false),
		no("no merge, an item after a later heading", zeroCounts, section+"## Verdict\n\n- x\n", false),
		no("no merge, an item after a level 1 heading", zeroCounts, section+"# Notes\n\n- x\n", false),
		no("no merge, an item with -", zeroCounts, section+"- the probe\n", true),
		no("no merge, an item with *", zeroCounts, section+"* the probe\n", true),
		no("no merge, an item with 1.", zeroCounts, section+"1. the probe\n", true),
		no("no merge, an item under a level 3 heading", zeroCounts, section+"### Sub\n\n- x\n", true),
	}
}

// TestVerdictFit checks C31 and C35: the VERDICT of a review or a verdict fits
// the counts of FINDINGS.
func TestVerdictFit(t *testing.T) {
	t.Parallel()
	cases := slices.Concat(reviewCases(), noMergeCases())
	compared := testutil.CountCases(t, 29)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			file := map[string]string{tReview: fileReviewRev, tVerdict: fileVerdictAdv}[c.tmpl]
			out := output(t, c.tmpl).with(t, "VERDICT", c.verdict).with(t, "FINDINGS", c.findings)
			r := run(t, goodFolder(t).with(file, out.text("Output")+c.body))
			if c.fits {
				wantOf(t, r, file)
			} else {
				wantOf(t, r, file, "verdict-fit")
			}
		})
	}
}

// TestVerdictFitSkippedForBadVerdict checks that a VERDICT outside the set of its
// file gets bad-value alone: its counts are not read against another kind's rule.
func TestVerdictFitSkippedForBadVerdict(t *testing.T) {
	t.Parallel()
	vd := output(t, tVerdict).with(t, "VERDICT", vApprove).with(t, "FINDINGS", "P0 1, P1 0, P2 0")
	r := run(t, goodFolder(t).with(fileVerdictAdv, vd.text("Verdict")))
	wantOf(t, r, fileVerdictAdv, kBadValue)
}

// TestCheckRepeatedField checks that a field line that repeats the field before
// it is a field-order problem that names the repeat.
func TestCheckRepeatedField(t *testing.T) {
	t.Parallel()
	b := brief(t, tChangeBrief, memberDev)
	i := b.index(t, "SCOPE")
	twice := append(slices.Clone(b[:i+1]), b[i:]...)
	r := run(t, goodFolder(t).dev(twice))
	wantOf(t, r, fileBriefDev, "field-order")
	if len(r.Problems) != 1 {
		return
	}
	if msg := r.Problems[0].Message; !strings.Contains(msg, "SCOPE more than once") {
		t.Errorf("message %q does not name the repeated field", msg)
	}
}

// TestDoneWhenTable checks C7 and C8: the DONE WHEN of an output file has one
// item for each ID of the newest brief, and VERDICT done needs each met.
func TestDoneWhenTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, verdict, open, items string
		want                       []string
	}{
		{"each met, done", doneValue, noneValue, metItems, nil},
		{"one not met, done", doneValue, noneValue, unmetItems, []string{kDoneWhen}},
		{"one not met, blocked", vBlocked, "a question", unmetItems, nil},
		{"one not met, needs-decision", vNeeds, "a question", unmetItems, nil},
		{"one not met, failed", vFailed, noneValue, unmetItems, nil},
		{"an ID that the brief lacks", doneValue, noneValue, metItems + "\n- D3: met: z", []string{kDoneWhen}},
		{"an ID that is missing", doneValue, noneValue, "- D1: met: x", []string{kDoneWhen}},
		{"an ID twice", doneValue, noneValue, metItems + "\n- D1: met: z", []string{kDoneWhen}},
		{"text that is not an item", doneValue, noneValue, metItems + "\nsome text", []string{kDoneWhen}},
		{"met with no evidence", doneValue, noneValue, "- D1: met:\n- D2: met: y", []string{kDoneWhen}},
		{"not met with no reason", vFailed, noneValue, "- D1: met: x\n- D2: not met:", []string{kDoneWhen}},
		{"no item", doneValue, noneValue, "-", []string{kDoneWhen}},
	}
	compared := testutil.CountCases(t, 12)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			rp := output(t, tReport).with(t, "VERDICT", c.verdict).with(t, "OPEN", c.open).with(t, fDoneWhen, c.items)
			wantOf(t, run(t, goodFolder(t).report(rp)), fileReportDev, c.want...)
		})
	}
}

// TestCheckCommit checks that COMMIT has a full commit id: 40 or 64 hex digits
// as one word.
func TestCheckCommit(t *testing.T) {
	t.Parallel()
	h40 := someCommit
	cases := []struct {
		name, value string
		fits        bool
	}{
		{"40 digits", h40, true},
		{"64 digits", h40 + h40[:24], true},
		{"39 digits", h40[:39], false},
		{"41 digits", h40 + "a", false},
		{"upper case digits", strings.ToUpper(h40), false},
		{"an id in a sentence", "the commit " + h40 + " on the branch", true},
		{"a short id", "abc123", false},
	}
	compared := testutil.CountCases(t, 7)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, goodFolder(t).review(output(t, tReview).with(t, fCommit, c.value)))
			if c.fits {
				wantOf(t, r, fileReviewRev)
			} else {
				wantOf(t, r, fileReviewRev, kBadValue)
			}
		})
	}
}

// TestOpenFit checks C12: a report that is blocked or needs a decision has an
// open question.
func TestOpenFit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, verdict, open string
		fits                bool
	}{
		{"blocked, none", vBlocked, noneValue, false},
		{"blocked, none as a list item", vBlocked, "- none", false},
		{"needs-decision, None.", vNeeds, "None.", false},
		{"blocked, none in backticks", vBlocked, "`none`", false},
		{"blocked, a question", vBlocked, "which file?", true},
		{"failed, none", vFailed, noneValue, true},
		{"needs-decision, a question", vNeeds, "Which?", true},
	}
	compared := testutil.CountCases(t, 7)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			rp := output(t, tReport).with(t, "VERDICT", c.verdict).with(t, "OPEN", c.open)
			r := run(t, goodFolder(t).report(rp.with(t, fDoneWhen, unmetItems)))
			if c.fits {
				wantOf(t, r, fileReportDev)
			} else {
				wantOf(t, r, fileReportDev, "open-fit")
			}
		})
	}
}
