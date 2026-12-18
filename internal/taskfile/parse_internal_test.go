// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"slices"
	"strings"
	"testing"
)

// Field names that the tests use.
const (
	fVerdict  = "VERDICT"
	fSummary  = "SUMMARY"
	fEvidence = "EVIDENCE"
	fFile     = "FILE"
	fGoal     = "GOAL"
	fScope    = "SCOPE"
	fDoneWhen = "DONE WHEN"
)

// fieldNV is the name and the value of a field, for a short table.
type fieldNV struct{ name, value string }

// nv returns the name and value of each field of fs.
func nv(fs []Field) []fieldNV {
	out := make([]fieldNV, len(fs))
	for i, f := range fs {
		out[i] = fieldNV{f.Name, f.Value}
	}
	return out
}

// TestParseFields checks the inputs of corner case C19: the 11 inputs.
func TestParseFields(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want []fieldNV
	}{
		{"crlf", "VERDICT: done\r\nSUMMARY: x\r\n", []fieldNV{{fVerdict, "done"}, {fSummary, "x"}}},
		{"bom", "\ufeffVERDICT: done", []fieldNV{{fVerdict, "done"}}},
		{"lower case name", "verdict: done\nSUMMARY: a\nverdict: b", []fieldNV{{fSummary, "a\nverdict: b"}}},
		{
			"field in a fence", "EVIDENCE: a\n```\nNOTE: x\n```\nFILE: f",
			[]fieldNV{{fEvidence, "a\n```\nNOTE: x\n```"}, {fFile, "f"}},
		},
		{"repeated field", "SCOPE: a\nSCOPE: b", []fieldNV{{fScope, "a"}, {fScope, "b"}}},
		{"heading after the last field", "NEXT: n\n## Rulings\ntext", []fieldNV{{"NEXT", "n"}}},
		{"NOTE line in a value", "EVIDENCE: e\nNOTE: x", []fieldNV{{fEvidence, "e"}, {"NOTE", "x"}}},
		{
			"fenced heading in EVIDENCE", "EVIDENCE: e\n```\n# comment\n```\nFILE: f",
			[]fieldNV{{fEvidence, "e\n```\n# comment\n```"}, {fFile, "f"}},
		},
		{
			"fenced heading in a DONE WHEN item",
			"DONE WHEN:\n- D1 [command] serves gates: run\n~~~\n# comment\n~~~\nREPORT: r",
			[]fieldNV{{fDoneWhen, "- D1 [command] serves gates: run\n~~~\n# comment\n~~~"}, {"REPORT", "r"}},
		},
		{
			"hash number in a value", "GOAL: g\n#123 is an issue\nSCOPE: s",
			[]fieldNV{{fGoal, "g\n#123 is an issue"}, {fScope, "s"}},
		},
		{
			"seven hashes and a blank", "GOAL: g\n####### x\n\nSCOPE: s",
			[]fieldNV{{fGoal, "g\n####### x"}, {fScope, "s"}},
		},
	}
	const wantCases = 11
	if len(cases) != wantCases {
		t.Fatalf("%d cases, want %d", len(cases), wantCases)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := nv(ParseFields([]byte(c.in)))
			if !slices.Equal(got, c.want) {
				t.Errorf("ParseFields(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// TestParseFieldsEdges checks the line numbers, the empty input, the colon rule
// and a file that is not UTF-8.
func TestParseFieldsEdges(t *testing.T) {
	t.Parallel()
	if got := ParseFields(nil); got != nil {
		t.Errorf("ParseFields(nil) = %v, want nil", got)
	}
	if got := ParseFields([]byte{}); got != nil {
		t.Errorf("ParseFields(empty) = %v, want nil", got)
	}
	got := ParseFields([]byte("# Title\n\nGOAL: g\nmore\nDONE WHEN: x\nURL: http://x\nHTTP://y\nD1: z"))
	want := []Field{{fGoal, "g\nmore", 3}, {fDoneWhen, "x", 5}, {"URL", "http://x\nHTTP://y\nD1: z", 6}}
	if !slices.Equal(got, want) {
		t.Errorf("fields = %v, want %v", got, want)
	}
	bad := ParseFields([]byte("GOAL: \xff\xfe\nSCOPE: \xc3(\n"))
	if len(bad) != 2 || bad[0].Name != fGoal || bad[1].Name != fScope {
		t.Errorf("a file that is not UTF-8: fields = %v, want GOAL and SCOPE", bad)
	}
	long := ParseFields([]byte(strings.Repeat("X", 5000) + ": v"))
	if len(long) != 1 || long[0].Value != "v" {
		t.Errorf("a long name: fields = %v", long)
	}
}

// describe renders the shape of a file: the header at the top, each round
// section with its fields, and the stray heading line.
func describe(sh shape) string {
	var parts []string
	for _, u := range sh.rounds {
		var names []string
		for _, f := range u.fields {
			names = append(names, f.Name)
		}
		label := "top"
		if u.heading != nil {
			label = "round[" + u.heading.text + "]"
		}
		parts = append(parts, label+":"+strings.Join(names, ","))
	}
	if sh.stray != nil {
		parts = append(parts, "stray="+sh.stray.text)
	}
	if len(parts) == 0 {
		return noRound
	}
	return strings.Join(parts, " ")
}

// Shapes that the tests compare.
const (
	noRound = "none"
	topOnly = "top:VERDICT"
	aRound  = "round[Round 2]:VERDICT"
)

// TestShape checks the header at the top, the round sections and the stray
// heading line (T-25, T-36, T-41, T-45, T-46): the cases of C42 and C44.
func TestShape(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, want string }{
		{"title, fields", "# Title\nVERDICT: a\nSUMMARY: b", "top:VERDICT,SUMMARY"},
		{"title, text, fields", "# Title\n\nsentence\nVERDICT: a", topOnly},
		{"fields only", "VERDICT: a", topOnly},
		{"title, round section", "# Title\n## Round 1\nVERDICT: a", "round[Round 1]:VERDICT"},
		{"title, overview, fields", "# Title\n## Overview\nparagraph\nVERDICT: a", "stray=Overview"},
		{"two titles", "# Title\n# Second title\nVERDICT: a", "stray=Second title"},
		{
			"header, then a round", "VERDICT: a\n## Round 2\nVERDICT: b\nSUMMARY: c",
			"top:VERDICT round[Round 2]:VERDICT,SUMMARY",
		},
		{"a round of text, then a round", "## Round 1\nsentence\nVERDICT: a\n## Round 2\nVERDICT: b", aRound},
		{"blank lines after the heading", "## Round 1\n\n\nVERDICT: a", "round[Round 1]:VERDICT"},
		{
			"level 2 between two fields", "VERDICT: a\nSUMMARY: b\n## Notes\nEVIDENCE: e",
			"top:VERDICT,SUMMARY round[Notes]:EVIDENCE",
		},
		{"level 3 between two fields", "VERDICT: a\n### Notes\nEVIDENCE: e", topOnly},
		{"sections of the body", "VERDICT: a\n## Rulings\ntext\n## Process notes\ntext", topOnly},
		{"title and text", "# Title\n\ntext only", noRound},
		{"empty", "", noRound},
		{"a fence is text", "## Round 1\n```\nVERDICT: a\n```\nVERDICT: b", "stray=Round 1"},
	}
	const wantCases = 15
	if len(cases) != wantCases {
		t.Fatalf("%d cases, want %d", len(cases), wantCases)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := describe(scan([]byte(c.in)).shape()); got != c.want {
				t.Errorf("shape of %q = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// TestHeaderFields checks the header of a file with a title (C42, T-36): the
// field lines at the top, after the title and before the next heading line.
func TestHeaderFields(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"fields only", "VERDICT: a\nSUMMARY: b\n", []string{fVerdict, fSummary}},
		{
			"title, fields, sections", "# Report\n\nVERDICT: a\nSUMMARY: b\n\n## Rulings\n\nNEXT: n\n",
			[]string{fVerdict, fSummary},
		},
		{"a heading between two fields", "VERDICT: a\n## Notes\nSUMMARY: b\n", []string{fVerdict}},
		{"a second title", "# T\n# U\nVERDICT: a\n", nil},
		{"no field", "# T\ntext\n", nil},
		{"a round section only", "# T\n## Round 1\nVERDICT: a\n", nil},
	}
	const wantCases = 6
	if len(cases) != wantCases {
		t.Fatalf("%d cases, want %d", len(cases), wantCases)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, f := range HeaderFields([]byte(c.in)) {
				got = append(got, f.Name)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("HeaderFields(%q) names = %v, want %v", c.in, got, c.want)
			}
		})
	}
}
