// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

func TestLines(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		data string
		want []string
	}{
		{"empty", "", []string{""}},
		{"ends", "a\r\nb\rc\n", []string{"a", "b\rc", ""}},
		{"bom", "\ufeffa\n\ufeffb", []string{"a", "\ufeffb"}},
	}
	compared := testutil.CountCases(t, 3)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			if got := taskfile.Lines([]byte(tc.data)); !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHeadings(t *testing.T) {
	t.Parallel()

	h := func(level, line int, text string) taskfile.Heading {
		return taskfile.Heading{Level: level, Line: line, Text: text}
	}
	cases := []struct {
		name string
		data string
		want []taskfile.Heading
	}{
		{"empty", "", nil},
		{"no-heading", "text\n#no blank\n  # indented\n", nil},
		{
			"levels", "# T\n\n## lead \n### sub\n###### six\n####### seven\n",
			[]taskfile.Heading{h(1, 1, "T"), h(2, 3, "lead"), h(3, 4, "sub"), h(6, 5, "six")},
		},
		{"fenced", "```\n## a\n```\n~~~\n## b\n~~~\n## c\n", []taskfile.Heading{h(2, 7, "c")}},
		{"bom-crlf-tab", "\ufeff# T\r\n##\tlead\r\n", []taskfile.Heading{h(1, 1, "T"), h(2, 2, "lead")}},
		{"field-line", "SCOPE: x\n## lead\n", []taskfile.Heading{h(2, 2, "lead")}},
	}
	compared := testutil.CountCases(t, 6)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			got := taskfile.Headings([]byte(tc.data))
			if !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
	if got := taskfile.Headings(nil); got != nil {
		t.Fatalf("Headings(nil) = %+v", got)
	}
}
