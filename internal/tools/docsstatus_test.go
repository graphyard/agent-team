// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import "testing"

// TestStatusExempt checks which pages need no status line: the item files of the
// backlog, with the files in done/ and closed/, as well as ADRs, plans,
// research notes and README pages, and the files outside docs/. The backlog
// index and the other pages of the development section need one.
func TestStatusExempt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rel  string
		want bool
	}{
		{"a live item", backlogDir + "/B-1.md", true},
		{"a done item", backlogDir + "/done/B-2.md", true},
		{"a closed item", backlogDir + "/closed/B-3.md", true},
		{"the backlog index", "docs/80-development/40-backlog.md", false},
		{"the design page of the backlog", "docs/80-development/60-backlog-and-indexes.md", false},
		{"a page whose name starts like the folder", "docs/80-development/backlog-notes.md", false},
		{"an ADR", decisionsDir + "/0045-x.md", true},
		{"a plan", plansDir + "/2026-12-21-x-plan.md", true},
		{"a research note", researchDir + "/x.md", true},
		{"a README page", "docs/80-development/README.md", true},
		{"a file outside docs", ".claude/rules/docs.md", true},
		{"a design page", "docs/20-config-generator.md", false},
	}
	compared := countCases(t, 12)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if got := statusExempt(tt.rel); got != tt.want {
				t.Errorf("statusExempt(%q) = %v, want %v", tt.rel, got, tt.want)
			}
		})
	}
}
