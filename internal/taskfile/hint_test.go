// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestCheckQuotedOutputHints checks that the message of a problem that quoted
// output causes names the cause, and that another problem has no such hint.
func TestCheckQuotedOutputHints(t *testing.T) {
	t.Parallel()
	g, rp := goodFolder(t), output(t, tReport)
	evidence := func(v string) string { return rp.with(t, "EVIDENCE", v).text("Report") }
	const fence, hint = "a fenced block", "heading line"
	cut := "is read as a heading line, so the field"
	fenced := g.dev(brief(t, tChangeBrief, memberDev).with(t, fDoneWhen, validItems+"\n```\nout\n```"))
	// The section after round 2 ends the newest round, so that the hint looks at
	// the fields after it and not at those of round 1.
	older := "# Report\n\n" + roundSection("Round 1", rp) + roundSection("Round 2", rp.without(t, "FILE")) +
		"## Rulings\n\nnone\n"
	cases := []struct {
		name      string
		in        files
		want      []string
		lacks     []string
		wantKinds []string
	}{
		{
			"a heading line in quoted output", g.with(fileReportDev, evidence("ran it\n# comment\nok")),
			[]string{`"comment", is read as a heading line`, cut, fence},
			nil,
			slices.Repeat(one(fileReportDev, kMissing), 5),
		},
		{
			"a capital word and a colon in quoted output", g.with(fileReportDev, evidence("ran it\nFAIL: x")),
			[]string{`a line that starts with "FAIL:" is read as a field line`, fence},
			nil,
			one(fileReportDev, "unknown-field"),
		},
		{
			"a fenced block that is not indented in an item", fenced,
			[]string{"indent each further line of an item, a fenced block too"},
			nil,
			one(fileBriefDev, kDoneWhen),
		},
		{
			"a missing field with no heading line", g.report(rp.without(t, "FILE")),
			nil,
			[]string{hint},
			one(fileReportDev, kMissing),
		},
		{
			"a missing field in a file with a later section",
			g.with(fileReportDev, rp.without(t, "FILE").text("Report")+"\n## Rulings\n\nnone\n"),
			nil,
			[]string{hint},
			one(fileReportDev, kMissing),
		},
		{
			"a field that only an older round has", g.with(fileReportDev, older),
			nil,
			[]string{hint},
			one(fileReportDev, kMissing),
		},
	}
	compared := testutil.CountCases(t, 6)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in)
			wantKinds(t, r, c.wantKinds...)
			got := messages(r)
			for _, s := range c.want {
				if !strings.Contains(got, s) {
					t.Errorf("messages %q lack %q", got, s)
				}
			}
			for _, s := range c.lacks {
				if strings.Contains(got, s) {
					t.Errorf("messages %q have %q", got, s)
				}
			}
		})
	}
}
