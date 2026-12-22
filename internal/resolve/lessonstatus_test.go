// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The Decided lines that a done lesson may have, and one that it may not.
const (
	decidedWasAdopted    = "owner: done, was adopted"
	decidedWasBackported = "owner: done, was backported"
	decidedOnlyDone      = "owner: done"
	decidedWasTrial      = "owner: done, was trial"
	// streak2 is the end of a Tally line with a streak of 2.
	streak2 = ", streak 2"
)

// streakCase is one case of TestParseLessonStreak. want is "" for a text that
// parses. For such a text the streak part must read as streak and hasStreak.
type streakCase struct {
	name, status, decided, tally, want string
	streak                             int
	hasStreak                          bool
}

// streakText returns baseLesson with the status and the Decided line of the
// case, and tally in place of the end of its Tally line.
func streakText(c *streakCase) string {
	text := strings.Replace(baseLesson, statusAndHome,
		c.status+" (project) | Home: .agent-team/fragments/cd-in-sequence.md", 1)
	decided := c.decided
	if decided == "" {
		decided = "owner: backport queued"
	}
	text = strings.Replace(text, "owner: backport queued", decided, 1)
	return strings.Replace(text, broken9, broken9+c.tally, 1)
}

func TestParseLessonStreak(t *testing.T) {
	t.Parallel()
	const wantStreak = "streak"
	tests := []streakCase{
		{name: "streak on trial", status: statusTrial, tally: streak2, want: wantStreak},
		{name: "streak on proposed", status: statusProposed, tally: streak2, want: wantStreak},
		{name: "streak on planned", status: statusPlanned, tally: streak2, want: wantStreak},
		{name: "streak on core candidate", status: statusCandidate, tally: streak2, want: wantStreak},
		{name: "streak on retired", status: statusRetired, tally: streak2, want: wantStreak},
		{name: "streak on adopted", status: statusAdopted, tally: streak2, streak: 2, hasStreak: true},
		{name: "streak on backported", status: statusBackported, tally: streak2, streak: 2, hasStreak: true},
		{
			name: "streak on done", status: statusDone, decided: decidedWasAdopted, tally: ", streak 3",
			streak: 3, hasStreak: true,
		},
		{name: "streak 0 on adopted", status: statusAdopted, tally: ", streak 0", hasStreak: true},
		{name: "streak equal to helped", status: statusAdopted, tally: ", streak 5", streak: 5, hasStreak: true},
		{name: "streak above helped", status: statusAdopted, tally: ", streak 6", want: wantStreak},
		{name: "no streak on adopted", status: statusAdopted},
		{
			name: "streak after notes", status: statusAdopted, tally: ", notes 3, streak 2",
			streak: 2, hasStreak: true,
		},
		{name: "streak before notes", status: statusAdopted, tally: ", streak 2, notes 3", want: wantTally},
		{name: "streak two times", status: statusAdopted, tally: ", streak 1, streak 2", want: wantTally},
		{name: "done was adopted", status: statusDone, decided: decidedWasAdopted},
		{name: "done was backported", status: statusDone, decided: decidedWasBackported},
		{name: "done with no former status", status: statusDone, decided: decidedOnlyDone, want: decidedName},
		{name: "done after a status that is not one", status: statusDone, decided: decidedWasTrial, want: decidedName},
		{name: "done decided none", status: statusDone, decided: noDecision, want: decidedName},
	}
	compared := testutil.CountCases(t, 20)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var got lesson
			problem := parseLesson(streakText(&tt), &got)
			if (tt.want == "") != (problem == "") || !strings.Contains(problem, tt.want) {
				t.Fatalf("parseLesson = %q, want %q", problem, tt.want)
			}
			if tt.want == "" && (got.streak != tt.streak || got.hasStreak != tt.hasStreak) {
				t.Errorf("streak = %d (has %t), want %d (has %t)", got.streak, got.hasStreak, tt.streak, tt.hasStreak)
			}
		})
	}
}
