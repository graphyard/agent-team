// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestCheckDependentsSearch checks that each search of DEPENDENTS names a place
// that it must find, and that a text that is no search passes.
func TestCheckDependentsSearch(t *testing.T) {
	t.Parallel()
	problem := func(where string) []string {
		return []string{"brief-developer.md: no-control: DEPENDENTS has a search" + where +
			" that names no place that it must find: add \"must find: <place>\" to the item"}
	}
	const good = "- Search: `git grep -n x -- docs`; hits: 2; must find: `docs/a.md:3`"
	cases := []lineCase{
		{"a search with a place", good, nil},
		{"a search with the place on the next line", "- Search: `sh find.sh x`; hits: 2;\n  Must find: docs/a.md", nil},
		{"none and a reason", "none: `git grep x` has no hit", nil},
		{"a pointer to a plan", "section 7 of the plan. Run the searches of 7.1 again.", nil},
		{"a place with its answer", "- `docs/a.md:3`: change\n- `docs/b.md:4`: keep, because it is a record", nil},
		{"a command that is no search", "- `scripts/find.sh` calls `grepper -n`: change", nil},
		{"the label and no place", "- Search: `sh find.sh x`; hits: 2", problem(" in item 1")},
		{"a numbered item", "1. Search: `sh find.sh x`; hits: 2", problem(" in item 1")},
		{"a command and no label", "- the hits of `git grep -n x`", problem(" in item 1")},
		{"the command grep", "- `grep -rn x docs`: 2 hits", problem(" in item 1")},
		{"the command rg", "- `rg x`: 2 hits", problem(" in item 1")},
		{"no list", "the hits of `git grep -n x`", problem("")},
		{"text, then an item", "These depend on it:\n- Search: `sh find.sh x`", problem(" in item 1")},
		{
			"the second and the fourth search", good + "\n- Search: `sh a.sh`\n" + good + "\n- Search: `sh b.sh`",
			problem(" in item 2, 4"),
		},
		{"the place none", "- Search: `sh find.sh x`; hits: 0; must find: none", problem(" in item 1")},
		{
			"a place on the third line",
			"- Search: `git grep -n x`;\n  hits: 2; must find:\n  `docs/a.md:3`", nil,
		},
		{"a line break in the label", "- Search: `sh find.sh x`; hits: 2; must\n  find: `docs/a.md:3`", nil},
		{
			"a nested list, the second search with no place",
			"- The rule:\n  " + good + "\n  - Search: `sh find.sh y`; hits: 0", problem(" in item 3"),
		},
		{
			"the parts of a search in a nested list",
			"- Search: `sh find.sh x`\n  - hits: 2\n  - must find: docs/a.md", nil,
		},
		{
			"the place none, and a reason on the next line",
			"- Search: `sh find.sh x`; hits: 0; must find: none\n  because the rule is new", problem(" in item 1"),
		},
		{
			"the place none with a reason", "- Search: `sh find.sh x`; hits: 0; must find: none, the rule is new",
			problem(" in item 1"),
		},
		{
			"a word for none, and a reason on the next line",
			"- Search: `sh find.sh x`; hits: 0; must find: n/a\n  because the rule is new", problem(" in item 1"),
		},
		{
			"the place none with a reason on the next line",
			"- Search: `sh find.sh x`; must find:\n  none, the rule is new", problem(" in item 1"),
		},
		{"an indented line after a blank line", "- Search: `sh find.sh x`; hits: 2\n\n  must find: docs/a.md", nil},
		{
			"a line with no indent, after an item that follows a blank line",
			"- The rule\n\n- Search: `sh find.sh x`; hits: 2;\nmust find: docs/a.md", nil,
		},
		{
			"a place below another item", "- Search: `sh find.sh x`\n- The rule:\n  - must find: docs/a.md",
			problem(" in item 1"),
		},
		{"a nested item with a tab", "- Search: `sh find.sh x`\n\t- must find: docs/a.md", nil},
		{"the place none on the next line", "- Search: `sh find.sh x`; must find:\n  none", problem(" in item 1")},
		{"an empty place", "- Search: `sh find.sh x`; must find: ; hits: 0", problem(" in item 1")},
	}
	compared := testutil.CountCases(t, 29)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			value := c.text
			if strings.Contains(value, "\n") || strings.HasPrefix(value, "- ") {
				value = "\n" + value
			}
			wantLines(t, run(t, withBriefField(t, fDependents, value), fileBriefDev), c.want)
		})
	}
}

// TestChangeBriefDependents checks what the template change-brief asks for in
// DEPENDENTS and LIMITS.
func TestChangeBriefDependents(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		fDependents: {
			"adds, changes, moves, renames or removes", "each copy of a changed rule", "each other use of a name",
			`with "change" or "keep: <reason>" for each hit`, "One search for one list",
			`"- Search: <command>; hits: <count at the start tip>; must find: <a place that the search must find>"`,
			"Or none: <reason>",
		},
		fLimits: {"for a folder that is out of bounds, the files in it that may still change"},
	}
	compared := testutil.CountCases(t, 8)
	for field, parts := range cases {
		for _, part := range parts {
			compared()
			if got := strings.Count(value(t, tChangeBrief, field), part); got != 1 {
				t.Errorf("%s has %q %d times, want 1", field, part, got)
			}
		}
	}
}
