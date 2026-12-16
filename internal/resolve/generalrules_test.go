// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestGeneralRulesReachEachMember checks that each core member gets each rule
// of the operating rules and the git workflow that holds for every member, one
// time, and no reference to a step that only one persona has.
func TestGeneralRulesReachEachMember(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	// The number of times that each prompt has the text.
	rules := []struct {
		text string
		want int
	}{
		{"run `cd '<folder>'` as a tool call of its own", 1},
		{"Never send a plain `cd` inside a compound command.", 1},
		{"give the exact command that you ran and its result", 1},
		{"**Avoid hotspot files.**", 1},
		{"They override rules 9 to 11, not 1 to 8.", 1},
		{"Use no process words", 1},
		{"step 4 of the coding workflow", 0},
	}
	if len(rules) != 7 {
		t.Fatalf("the test checks %d rules, want 7", len(rules))
	}
	compared := testutil.CountCases(t, 4)
	for _, name := range []string{lead, developer, reviewer, adversarial} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			prompt := words(personaPrompt(t, member(t, team, name)))
			for _, r := range rules {
				if got := strings.Count(prompt, r.text); got != r.want {
					t.Errorf("prompt of %s has %q %d times, want %d", name, r.text, got, r.want)
				}
			}
		})
	}
}
