// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// taskStartRules returns the rules of the lead for the start of a task and for
// the questions after the batch.
func taskStartRules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{40, "Do these steps in this order at the start of each task, before you decide its design and before " +
			"the first brief of a member that changes files:", l},
		{40, "List the edge cases of the task in `log.md`: odd input, the states of a file (missing, read-only, " +
			"a link, a folder), the platforms, the users (for example root), and how other tools treat the same " +
			"input.", l},
		{40, "Do not wait for a review to find them. Give the list in the first brief of each member that " +
			"changes files.", l},
		{40, "Name the 2 or 3 top risks of the task in `log.md`.", l},
		{40, "Give them in the field `MEMBER GOAL` of the brief of the plan review, and of the brief of the " +
			"first review of the change.", l},
		{40, risksInVerdict, l},
		{40, "Ask the user, in one batch, each question of the edge cases and of the open points of the design " +
			"that needs a decision of the user.", l},
		{40, "Write each answer in `log.md`. If there is no such question, go on.", l},
		{41, "After the batch, decide each open point and each edge case yourself.", l},
		{41, "This holds also for the question of a report that is `needs-decision`, and for each owner " +
			"question that a review or a verdict asks.", l},
		{41, "Write each decision in `log.md` as a lead ruling, with its reason and its cost if it is wrong.", l},
		{41, "Ask the user at once only when one of these is true:", l},
		{41, "The decision changes the safety or the scope of the task, or an earlier decision of the user.", l},
		{41, "Only the user can give the input.", l},
		{41, "Another rule tells you to ask the user.", l},
	}
}

// Sentences of the plan review. Each one is for some teams only.
const (
	risksInVerdict = "In a team with no reviewer, the first verdict on the change takes the place of that review."
	planVerdict    = "With an adversarial reviewer, ask for one plan review, in a single round."
	planRound      = "With a reviewer and no adversarial reviewer, ask for a round for the plan, with " +
		"`REVIEW SCOPE: the plan` in its brief."
	planNoReview = "With no reviewer and no adversarial reviewer, the plan has no review."
)

// What the rules for the VERDICT of a plan review tell the lead to do.
const (
	planStart = "Tell the author in a round file to start the change, and to fix first each P2 finding that " +
		"you do not defer."
	planNextRound = "Send the findings to the author in a round file. The author fixes the plan and writes no " +
		"code. Then ask for the next round for the plan."
	planFixAndStart = "Send the findings, and each unchecked item that asks for a change of the plan, to the " +
		"author in a round file. The author fixes the plan and then starts the change. Ask for no second plan " +
		"review."
)

// planReviewRules returns the rules of the lead for the review of a plan.
func planReviewRules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{42, "You decide if a task needs a written plan. A small task needs none, and a task with no plan has " +
			"no plan review.", l},
		{42, "Each plan gets its review before any code:", l},
		{42, planVerdict, l},
		{42, "Write its brief from the template of a verdict brief, with `REVIEW SCOPE: the plan` and the next " +
			"`VERDICT NUMBER`.", l},
		{42, "Name the plan, what the design says about it, the decisions of the user and the top risks.", l},
		{42, "\"Merge verdict\" says which files the member may not get, and what a fresh context is: both hold " +
			"here too.", l},
		{42, planRound, l},
		{42, "Name there also the decisions of the user and the top risks.", l},
		{42, "\"Review round\" says how you count these rounds, and what you do at their limit.", l},
		{42, planNoReview, l},
		{42, "Put the findings of a plan review in `findings.md`. These are the rules for its `VERDICT`:", l},
		{42, "`merge`, `approve` or `approve-with-nits` (plan): " + planStart, l},
		{42, "`changes-requested` (plan): " + planNextRound, l},
		{42, "`no merge` (plan): " + planFixAndStart, l},
		{42, "The first review of the change checks these fixes: give the IDs in its `OPEN FINDINGS`.", l},
		{42, "In a team with no reviewer, the first verdict on the change checks them, as \"Merge verdict\" " +
			"says.", l},
		{42, "A plan review does not change the count of the `no merge` verdicts.", l},
		{42, "It is never the verdict or the review that a landing needs.", l},
		{42, "A round file after it is not the one fix round that \"P2 findings\" allows in a team with no " +
			"adversarial reviewer.", l},
	}
}

// planReviewerRules returns the rules of a reviewer and of the adversarial
// reviewer for the top risks and for the review of a plan.
func planReviewerRules() []contractRule {
	r, a := []string{reviewer}, []string{adversarial}
	ra := []string{reviewer, adversarial}
	return []contractRule{
		{43, "If your brief names the top risks of the task, probe them first, before the rest of the review.", r},
		{43, "When you attack the work, start with the top risks that your brief names.", a},
		{44, "When your brief says `REVIEW SCOPE: the plan`, you review a plan before any code.", ra},
		{44, "Break the design, do not proofread it. After the risks, ask these questions:", ra},
		{44, "**The scope boundary.** Where does the change stop, and what is explicitly out?", ra},
		{44, "**A different place.** Does it work from a fresh checkout, from a subfolder and on each platform " +
			"that the project supports?", ra},
		{44, "**Empty or malformed input.** What does an empty line or section do, or a form with two " +
			"readings?", ra},
		{44, "**Real data.** Does each new check pass on the repository as it is today, not only on the " +
			"fixtures?", ra},
		{44, "**What it breaks.** Which rule, test or prompt that exists does it contradict?", ra},
		{44, "**The procedure to its end.** Does each new or changed procedure run to its end, with each step " +
			"in the state that the step before it leaves, and also when there is nothing to do?", ra},
		{44, "In each finding, name the risk or the question that found it.", ra},
		{44, "For a plan, write `merge` when it has no P0 and no P1 finding.", a},
		{44, "A plan has no changed behavior yet, so a probe of a claim of the plan against the repository is " +
			"the probe that a `merge` needs.", a},
	}
}

// sameKindRules returns the rules for a fix round file and for the follow-up
// items that a member reports.
func sameKindRules() []contractRule {
	l, all := []string{lead}, coreMembers()
	return []contractRule{
		{45, "Each fix round file asks for the fix of each finding and of every other case of the same kind, in " +
			"code, comments, docs and tests, and names what to search for.", l},
		{45, "Do not limit a fix to the docs or to the code, unless the user decided that.", l},
		{45, "A round file that brings answers of the user asks the member to write each point with more than " +
			"one reading as an open question in its report, not as a ruling.", l},
		{46, "If you are not the lead and you find a needed follow-up item (a gap, or work for a later task), " +
			"write it in your output file, with its content and its source.", all},
		{46, "Do not add it to a list of open work of the project, for example a backlog page or a tracker: the " +
			"lead records it.", all},
		{46, "A needed follow-up item that a member reports gets such a row too.", l},
	}
}

// planStep is a value of the VERDICT of a plan review, with what the lead does
// next.
type planStep struct{ value, next string }

// planFor returns the sentence of the plan review for a team with the given
// gate, and a step for each value that the member of that review can write.
func planFor(gate string) (string, []planStep) {
	switch gate {
	case gateVerdict:
		return planVerdict, []planStep{{"`merge`", planStart}, {"`no merge`", planFixAndStart}}
	case gateReview:
		return planRound, []planStep{
			{"`approve`", planStart},
			{"`approve-with-nits`", planStart},
			{"`changes-requested`", planNextRound},
			{"`blocked`", "Read `OPEN`, give the member the missing input in a new round file"},
		}
	default:
		return planNoReview, nil
	}
}

// planRules returns the rules of the prompt of the lead for value in a review of
// a plan, each as one line. A review that is blocked has the same rule as a
// blocked report.
func planRules(prompt, value string) []string {
	var out []string
	for item := range strings.SplitSeq(prompt, "\n- ") {
		item, _, _ = strings.Cut(item, "\n\n")
		item = words(item)
		head, _, isRule := strings.Cut(item, " (plan):")
		if !isRule {
			head, _, isRule = strings.Cut(item, " (report or review):")
		}
		if isRule && strings.Contains(head, value) {
			out = append(out, item)
		}
	}
	return out
}

// TestPlanReviewInEachTeam checks the plan review of each team: the prompt of
// the lead has the sentence for the members of the team, and one rule, with its
// next step, for each value that the member of the review can write. No value of
// a plan leads to the landing check.
func TestPlanReviewInEachTeam(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 8)
	pairs := testutil.CountCases(t, 16)
	for _, tt := range landingCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			team := build(t, newFixture(t, tt.files), defaultTeam, tt.session)
			if got := memberNames(team); !slices.Equal(got, tt.members) {
				t.Fatalf("members = %v, want %v", got, tt.members)
			}
			prompt := personaPrompt(t, member(t, team, lead))
			sentence, steps := planFor(tt.gate)
			checkCount(t, words(prompt), sentence, 1)
			for _, step := range steps {
				pairs()
				rules := planRules(prompt, step.value)
				if len(rules) != 1 {
					t.Errorf("%d rules for the value %s of a plan, want 1: %q", len(rules), step.value, rules)
					continue
				}
				checkCount(t, rules[0], step.next, 1)
				checkCount(t, rules[0], "anding check", 0)
			}
		})
	}
}

// stopForKind finds a stop at a new finding of the same kind, or a fixed limit
// of the review rounds of a slice. Both are rules of this repository only.
const stopForKind = `(?i)new P1 (?:finding )?of the same kind|same kind as an earlier|systematic fix`

// TestCoreHasNoStopForKind checks that the core library does not tell the lead
// to stop at a finding of the same kind: a project adds such a stop itself, as
// rule 6 of the lead of this repository does.
func TestCoreHasNoStopForKind(t *testing.T) {
	t.Parallel()
	deny := []denyTerm{{stopForKind, "a stop at a finding of the same kind"}}
	scan, err := scanGeneral(corelib.FS, deny, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.problems) > 0 || scan.compared == 0 {
		t.Errorf("compared %d files, problems %v", scan.compared, scan.problems)
	}
	// The same search finds the rule of this repository.
	rule := words(layerFiles(t)[leadTrialFile])
	if !strings.Contains(rule, "a new P1 of the same kind as an earlier one") {
		t.Error("the project layer lacks the stop at a new P1 of the same kind")
	}
}
