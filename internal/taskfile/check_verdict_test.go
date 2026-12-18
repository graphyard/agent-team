// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	fileBriefAdvFix = "brief-adversarial-reviewer-fix-1.md"
	fileVerdictTwo  = "verdict-2-adversarial-reviewer.md"
)

// verdictFolder is a task folder with verdict files and the problems that it must
// give. msg is text that the message of the problem or the note must hold.
type verdictFolder struct {
	name  string
	in    files
	want  []string
	notes int
	msg   string
}

// verdictFolders are the folders of TestCheckVerdictBriefs.
func verdictFolders(t *testing.T) []verdictFolder {
	t.Helper()
	g := goodFolder(t)
	const otherBrief, otherMet = "- D3 [file] serves T1: the fix exists", "- D3: met: it exists"
	second := brief(t, tVerdictBrief, memberAdversary).with(t, "ROUND", "Verdict 1").
		with(t, "BUILDS ON", fileBriefAdv).with(t, "VERDICT NUMBER", "2").with(t, fDoneWhen, otherBrief)
	two := g.with(fileBriefAdvFix, second.text("Brief"))
	vd := output(t, tVerdict)
	other := vd.with(t, fDoneWhen, otherMet).text("Verdict")
	const oneText = "verdict-1-adversarial-reviewer.md: done-when"
	old := g.with(fileBriefAdv, oldBrief).with(fileBriefAdvFix, second.text("Brief"))
	return []verdictFolder{
		{"other condition IDs in the second brief", two.with(fileVerdictTwo, other), nil, 0, ""},
		{"two verdict briefs and only verdict 1", two, nil, 0, ""},
		{
			"verdict 2 with the conditions of brief 1", two.with(fileVerdictTwo, vd.text("Verdict")),
			one(fileVerdictTwo, kDoneWhen), 0, "of " + fileBriefAdvFix,
		},
		{
			"verdict 1 with the conditions of brief 2", two.with(fileVerdictAdv, other),
			[]string{oneText},
			0, "of " + fileBriefAdv,
		},
		{
			"the newest of two briefs with one number", two.with(fileBriefAdvFix,
				second.with(t, "VERDICT NUMBER", "1").text("Brief")),
			[]string{oneText},
			0, "of " + fileBriefAdvFix,
		},
		{
			"no brief with the number", two.with("verdict-3-adversarial-reviewer.md", vd.text("Verdict")),
			one("verdict-3-adversarial-reviewer.md", "no-brief"), 0, "VERDICT NUMBER 3",
		},
		{
			"no brief with the number and an older brief with no TEMPLATE",
			old, nil, 2, "VERDICT NUMBER 1",
		},
		{
			"no brief with the number and a newer brief with no TEMPLATE",
			g.with(fileBriefAdvFix, oldBrief).with("verdict-3-adversarial-reviewer.md", vd.text("Verdict")),
			nil, 2, "VERDICT NUMBER 3",
		},
		{
			"a review is compared with the newest brief",
			g.with("brief-reviewer-fix-1.md", brief(t, tReviewBrief, memberReviewer).with(t, "ROUND", "Review round 1").
				with(t, "BUILDS ON", fileBriefRev).with(t, fDoneWhen, otherBrief).text("Brief")),
			one(fileReviewRev, kDoneWhen), 0, "of brief-reviewer-fix-1.md",
		},
	}
}

// TestCheckVerdictBriefs checks that a verdict file is compared with the brief
// whose VERDICT NUMBER is the number of the file, and a review with the newest
// brief.
func TestCheckVerdictBriefs(t *testing.T) {
	t.Parallel()
	cases := verdictFolders(t)
	compared := testutil.CountCases(t, 9)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in)
			wantKinds(t, r, c.want...)
			if len(r.Notes) != c.notes {
				t.Errorf("notes %v, want %d", r.Notes, c.notes)
			}
			if c.msg != "" && !strings.Contains(messages(r), c.msg) {
				t.Errorf("problems and notes %q lack %q", messages(r), c.msg)
			}
		})
	}
}

// messages returns the messages of the problems and the notes of r.
func messages(r *taskfile.Result) string {
	out := make([]string, 0, len(r.Problems)+len(r.Notes))
	for _, p := range r.Problems {
		out = append(out, p.Message)
	}
	for _, n := range r.Notes {
		out = append(out, n.Message)
	}
	return strings.Join(out, "\n")
}
