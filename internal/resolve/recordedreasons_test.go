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

// choiceRanks returns the sentences of the rubric for the design choices, in their
// order.
func choiceRanks() []string {
	return []string{
		"Design choices: before you read the field `DESIGN CHOICES` of a report, list the design choices of the work " +
			"under review yourself, by \"Recorded reasons\" of the design quality standard.",
		"Take them from the diff, or from the plan in a review of a plan.",
		"Then compare your list with the report, and open the place of each reason: " +
			"the command sees only that its file exists.",
		"A choice of the change with no recorded reason is P1, also when the report names a place that gives none.",
		"A choice from before the change with no recorded reason is P2.",
		"A choice is P2 too when its record says that the user was asked for the reason and gave none.",
		"A recorded reason is P2 when the page that describes the thing neither holds it nor links to it.",
		"A choice with a recorded reason that the report leaves out is P2.",
		"An item that names no choice, such as \"all\", leaves out each of its choices.",
	}
}

// TestRubricDesignChoices checks that each reviewer of the core team has each
// sentence of the rubric for the design choices once, and that the rubric does not
// say itself what a design choice is.
func TestRubricDesignChoices(t *testing.T) {
	t.Parallel()
	inCorePrompts(t, map[string]int{lead: 0, developer: 0, reviewer: 1, adversarial: 1}, choiceRanks()...)
	if strings.Contains(words(fragment(t, "fragments/review-rubric.md")), choiceList) {
		t.Errorf("the rubric states %q", choiceList)
	}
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
