// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// choiceList is the sentence of the rule that says what a design choice is.
const choiceList = "A change that adds, changes, moves or removes one of these is a design choice: a folder or a " +
	"file that the program or a member reads or writes; a setting, a flag, a field, a format, a default or a limit; " +
	"a dependency; a permission or a boundary; a rule for members."

// reasonSentences returns the sentences of the rule for the reason of a design
// choice, in their order.
func reasonSentences() []string {
	return []string{
		"**Recorded reasons.** Each design choice of a change has a recorded reason.",
		choiceList,
		"So is each case where another reasonable way was rejected.",
		"These are no design choice: private code names, tests, and the use of a pattern whose reason is recorded.",
		"A bug fix is no design choice only when it adds, changes, moves or removes none of the things of that list.",
		"The reason says what problem the choice solves, or what fails with the obvious other way.",
		`"The user chose it" alone is no reason.`,
		"If you do not know the reason, ask for it in your report, with the place `open` until you have it.",
		"Do not invent one.",
		"When the user was asked and gave no reason, the record says so, with the date.",
		"The reason stands in a design record (for example an ADR) or a design page, and the page that " +
			"describes the thing links to it.",
		"In a project with neither, it stands in the text that describes the thing, for example a README or a comment.",
		"In a round that writes only a plan, it stands in the plan.",
	}
}

// TestRecordedReasons checks that the developer and both reviewers of the core
// team have each sentence of the rule once, and that the lead has none.
func TestRecordedReasons(t *testing.T) {
	t.Parallel()
	inCorePrompts(t, map[string]int{lead: 0, developer: 1, reviewer: 1, adversarial: 1}, reasonSentences()...)
}

// TestStewardRecordedReasons checks that the process steward of this repository,
// which writes a report and has no design quality standard, has the rule once.
func TestStewardRecordedReasons(t *testing.T) {
	t.Parallel()
	_, team := buildProjectLayer(t)
	prompt := words(personaPrompt(t, member(t, team, stewardName)))
	compared := testutil.CountCases(t, 13)
	for _, s := range reasonSentences() {
		compared()
		if got := strings.Count(prompt, s); got != 1 {
			t.Errorf("the prompt of the process steward has %q %d times, want 1", s, got)
		}
	}
}
