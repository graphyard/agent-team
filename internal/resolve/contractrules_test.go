// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// contractRule is one rule of the brief with report or of the review round,
// or a rule beside them that a member reads with them.
type contractRule struct {
	// row is the row of the table of the rules in the plan of the protocols
	// (section 8). Row 31 is not in that table: it is the sentence of the
	// design quality standard about protocols (section 11, step 8).
	row int
	// text is a sentence of the rule, or a part of one, with single spaces.
	text string
	// members are those that have the text one time in their prompt. No
	// other member has it.
	members []string
}

// contractRules returns the rules and the members of the core default team,
// with the adversarial reviewer, that read each one.
func contractRules() []contractRule {
	all := []string{lead, developer, reviewer, adversarial}
	l, d, r, a := []string{lead}, []string{developer}, []string{reviewer}, []string{adversarial}
	ra := []string{reviewer, adversarial}
	return []contractRule{
		{1, "Read your first brief, `brief-<member>.md`, in the task folder. Then read each round file " +
			"`brief-<member>-fix-<n>.md`, from the lowest `<n>` to the highest.", all},
		{1, "A round that contradicts an owner decision of an earlier round is an open question: " +
			"report it, do not act on it.", all},
		{2, "Work only in the task folder and in the worktrees that your brief names.", all},
		{3, "Write your report as `report-<member>.md` in the same task folder", all},
		{3, "adversarial reviewer writes `verdict-<n>-<member>.md`, from", all},
		{4, roundRule, all},
		{5, "You write the code for the tasks that the lead gives you.", d},
		{6, "You commit your work on `task/<task id>` in your worktree. Each brief for you says so.", d},
		{6, "A member that is not on the `developer` persona commits only when its brief says so.", all},
		{6, "A member other than the lead must never push.", all},
		{7, "Write a first brief for each member as `brief-<member>.md`, from the template of its kind:", l},
		{7, "Write each later round for a member (a fix round, a review round or a verdict) as a new file " +
			"`brief-<member>-fix-<n>.md`.", l},
		{7, "The round file names the brief that it builds on.", l},
		{7, "tell it to commit its work on `task/<task id>`.", l},
		{8, "Before you hand a brief to its member, run `agent-team task check` on it", l},
		{8, "as the section Hand-offs says.", l},
		{9, "A file with a problem goes back to its member in a new round file.", l},
		{9, "Copy each ruling of a report into `log.md`.", l},
		{9, "If a report does not meet its brief, write a new round file of the brief.", l},
		{10, "If a review, `review-<member>.md`, has an open P0 or P1 finding, write a new round file", l},
		{10, "Do this until no review has an open P0 or P1 finding", l},
		{10, "A defect that a review gives no rank counts as P1.", l},
		{11, "`done` (report): Compare the evidence of each `DONE WHEN` item", l},
		{11, "`blocked` (report or review): Read `OPEN`", l},
		{11, "`needs-decision` (report): Answer the question in the next round file", l},
		{11, "`failed` (report): Read `EVIDENCE`", l},
		{12, "`approve` (review): Rewrite `status.md`", l},
		{12, "`approve-with-nits` (review): As `approve`", l},
		{12, "`changes-requested` (review): Write a fix round file for the author of the change", l},
		{12, "unless the limit on the review rounds stops it: then take the open findings to the user.", l},
		{13, "`merge` (verdict): Rewrite `status.md`", l},
		{13, "`no merge` (verdict): Write a fix round file with the findings", l},
		// The check had two copies, of the lead and of the git workflow, and
		// now has one.
		{14, "A review whose scope is the whole task branch must name this commit as reviewed", nil},
		{14, "Before you land, do the landing check in each repository of the task: in the main checkout of " +
			"that repository, run `git rev-parse task/<task id>`.", l},
		{14, "If no review of the whole task branch names it, give a reviewer a new brief for such a review " +
			"first.", l},
		{14, "A review whose scope is the whole task branch, in a `review-<member>.md`, must name this commit " +
			"id as reviewed, and no review may have an open P0 or P1 finding.", l},
		{14, "The lead lands a task only when the user asks, and only after the landing check of the review " +
			"round.", all},
		{15, "give the user each open P2 finding as a proposed follow-up task", l},
		{15, "each owner question of a review, and land only after the user answers each owner question.", l},
		{16, "with the full commit id of the tip that you reviewed", r},
		{16, "Each review round states its own tip and scope.", r},
		{17, "Write your findings in `review-reviewer.md` in the task folder.", r},
		{18, "Your brief names the worktree, the commits, the design pages, the plan,", a},
		{18, "write \"not given\" for it under \"Not checked\" in the verdict", a},
		{19, "Write the verdict in the task folder as `verdict-<n>-adversarial-reviewer.md`.", a},
		{19, "Write each field line and each section of the verdict template, in its order.", a},
		{20, "Only P0 and P1 findings stop the merge.", ra},
		{20, "Give a proposed follow-up task.", ra},
		{20, "is a question for the owner, not a finding.", ra},
		{21, "Write each file from the template of its kind: keep each field line, in its order, " +
			"and fill each value.", all},
		{22, "The lead writes the briefs, `task-brief.md`, `status.md` and `log.md`, and has no brief.", all},
		{23, "A brief from the lead that tells a member to commit on `task/<task id>` is the request of the " +
			"user to commit there.", all},
		{24, "Write the path of each worktree in the brief.", all},
		// Row 2 is the one copy of the rule that this sentence had too.
		{25, "Members other than the lead work only in the worktrees of their brief.", nil},
		{25, "Members other than the lead do not write in the main checkout of a repository.", all},
		{26, "A brief does not set commit trailers or attribution lines.", all},
		{26, "quote their output in your report.", all},
		{27, "In your report, write a table with one row for each of the 10 checks.", d},
		{28, "Name the script in your output file (report, review, verdict or log).", all},
		{29, "Do not commit.", a},
		{29, "Do not change the files in a worktree.", ra},
		{30, "When a reviewer has 3 rounds for the plan, or 3 rounds for the code,", l},
		{30, "do not start another round of that reviewer: take the open findings to the user. Go on only when " +
			"the user allows more.", l},
		{31, "A contract between members has one home, its protocol.", []string{developer, reviewer, adversarial}},
	}
}

// TestContractRules checks that each rule of the two contracts is in the prompt
// of each member that reads it, one time, and in the prompt of no other member.
// The adversarial reviewer is a member of the team here, because the core
// default team has none.
func TestContractRules(t *testing.T) {
	t.Parallel()
	prompts := corePrompts(t)
	// Each rule is checked in each of the 4 prompts.
	if len(prompts) != 4 {
		t.Fatalf("read %d prompts, want 4", len(prompts))
	}
	rules := contractRules()
	rows := map[int]bool{}
	for _, rule := range rules {
		rows[rule.row] = true
	}
	// Each row has at least one sentence.
	if len(rows) != 31 {
		t.Errorf("the rules cover %d rows, want 31", len(rows))
	}
	compared := testutil.CountCases(t, 64)
	for i, rule := range rules {
		t.Run(strconv.Itoa(rule.row)+"/"+strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			defer compared()
			for name, prompt := range prompts {
				want := 0
				if slices.Contains(rule.members, name) {
					want = 1
				}
				if got := strings.Count(prompt, rule.text); got != want {
					t.Errorf("row %d: the prompt of %s has %q %d times, want %d", rule.row, name, rule.text, got, want)
				}
			}
		})
	}
}
