// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// contractRule is one rule of the brief with report, of the review round, of the
// merge verdict, of the design of a task or of the exception of the red run
// rule, or a rule beside them that a member reads with them.
type contractRule struct {
	// row is the row of the table of the rules in the plan of the protocols
	// (section 8). Row 31 is not in that table: it is the sentence of the
	// design quality standard about protocols (section 11, step 8). Row 32 is
	// the protocol red-run-exception. Rows 33 to 39 are the merge gate: the
	// findings register, the P2 findings, the verdict, a tested fix, the limit,
	// the IDs with the later rounds, and the order in which a reviewer reads. Rows
	// 40 to 46 are the design of a task: the edge cases with the risks and the
	// batch of questions, the questions after it, the plan review, the risks for a
	// reviewer, the questions for a plan, the fix of each case of the same kind,
	// and the follow-up items.
	row int
	// text is a sentence of the rule, more than one, or a part of one, with
	// single spaces.
	text string
	// members are those that have the text one time in their prompt. No
	// other member has it.
	members []string
}

// contractRules returns the rules and the members of the core default team that
// read each one. Each sentence of the five protocols is in a row in full, so that
// no condition of it can go: TestContractRulesCoverProtocols.
func contractRules() []contractRule {
	return slices.Concat(memberRules(), briefRules(), loopRules(), landingRules(), reviewerRules(),
		exceptionRules(), besideRules(), registerRules(), p2Rules(), mergeVerdictRules(), findingRules(),
		taskStartRules(), planReviewRules(), planReviewerRules(), sameKindRules())
}

// memberRules returns the rules of the brief and the report that a member
// follows.
func memberRules() []contractRule {
	all, d := coreMembers(), []string{developer}
	return []contractRule{
		{1, "If you are not the lead, do these steps:", all},
		{1, "Read your first brief, `brief-<member>.md`, in `briefs/` of the task folder. " +
			"Then read each round file `brief-<member>-fix-<n>.md` there, " +
			"from the lowest `<n>` to the highest.", all},
		{1, "`<member>` is your member name. Where the files differ, the newest round wins.", all},
		{1, "A round that contradicts an owner decision of an earlier round is an open question: " +
			"report it, do not act on it.", all},
		{2, "Work only in the task folder and in the worktrees that your brief names.", all},
		{3, "Write your report as `report-<member>.md` in `outputs/` of the same task folder, from `" +
			templatesDir +
			"report.md`.", all},
		{3, "A reviewer writes `review-<member>.md` instead of a report, from `" + templatesDir + "review.md`, " +
			"and the adversarial reviewer writes `verdict-<n>-<member>.md`, from `" +
			templatesDir + "verdict.md`.", all},
		{4, "The field lines at the top of your output file are its first round.", all},
		{4, roundRule, all},
		{5, "You write the code for the tasks that the lead gives you.", d},
		{6, "You commit your work on `task/<task id>` in your worktree. Each brief for you says so.", d},
		{6, "A member that is not on the `developer` persona commits only when its brief says so.", all},
		{6, "A member other than the lead must never push.", all},
	}
}

// briefRules returns the rules of the lead for a brief and an output file.
func briefRules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{7, "Write a first brief for each member as `briefs/brief-<member>.md` of the task folder, " +
			"from the template of its kind: `" +
			templatesDir + "change-brief.md` for a member that changes files, `" + templatesDir +
			"review-brief.md` for a reviewer and `" + templatesDir +
			"verdict-brief.md` for the adversarial reviewer.", l},
		{7, "Fill each field. Give the goal, the acceptance criteria, the limits and the paths of the worktrees.", l},
		{7, "In each brief for a member that changes files, tell it to commit its work on `task/<task id>`.", l},
		{7, "Write each later round for a member (a fix round, a review round or a verdict) as a new file " +
			"`briefs/brief-<member>-fix-<n>.md`.", l},
		{7, "`<n>` starts at 1 for each member and counts the later rounds of that member of all kinds.", l},
		{7, "The verdict number `<n>` of `verdict-<n>-<member>.md` is a separate count, not the round number.", l},
		{7, "Never add a round to a brief that exists: a member can miss a section that you add to a file " +
			"that it already read.", l},
		{7, "The round file names the brief that it builds on. Write it from the template of the same kind.", l},
		{7, "Its field `ROUND` names its kind of round: `Fix round <n>` or `Review round <n>`, with the number of " +
			"the file name, or `Verdict <n>`, with the `VERDICT NUMBER` of the brief.", l},
		{8, "Before you hand a brief to its member, run `agent-team task check` on it, and fix each problem " +
			"that it prints.", l},
		// The path of the work folder stands between these two parts.
		{8, "The command is `agent-team task check '", l},
		{8, "/<task id>' <file>...`.", l},
		{8, "Name the file that you hand over: with no file, it checks each task file of the folder, and an " +
			"older output file can fail until its member writes the new round.", l},
		{8, "Rewrite `status.md` after each hand-off.", l},
		{8, "The command must be on your `PATH`, in a version that has `task check`.", l},
		{8, "When `agent-team` is missing, or does not know `task check`, tell the user, and do not report " +
			"the check as passed.", l},
		{8, "Hand each brief to its member, for example `developer` or `reviewer`, as the section Hand-offs says.", l},
		{8, "Each hand-off message, also for a first brief, names the full path of the file that it hands " +
			"over, also a round file, and the start tip of the round: the output of " +
			"`git rev-parse task/<task id>`, one for each repository of the task.", l},
		{9, "Run `agent-team task check` on each report, review and verdict that a member hands over.", l},
		{9, "A file with a problem goes back to its member in a new round file. For a verdict, that round " +
			"file has the next `VERDICT NUMBER`.", l},
		{9, "Read a file that passes, and compare it with its brief.", l},
		{9, "Copy each ruling of a report into `log.md`.", l},
		{9, "If a report does not meet its brief, write a new round file of the brief.", l},
		{9, "Then follow the rule of the `VERDICT` of the file.", l},
		{11, "For a report, and for a review that is `blocked`:", l},
		{11, "`done` (report): Compare the evidence of each `DONE WHEN` item, run the gates of the task, " +
			"rewrite `status.md`, and give the work to the next member or reviewer.", l},
		{11, "`blocked` (report or review): Read `OPEN`, give the member the missing input in a new round " +
			"file, or ask the user when only the user can give it.", l},
		{11, "`needs-decision` (report): Answer the question in the next round file. When the brief, the plan " +
			"and the earlier owner decisions do not answer it, follow \"Questions after the batch\".", l},
		{11, "`failed` (report): Read `EVIDENCE`, write a new round file that changes the approach or the " +
			"scope, and tell the user when the same task fails twice.", l},
	}
}

// loopRules returns the rules of the lead for the review rounds and their
// limit.
func loopRules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{10, "If a review, `review-<member>.md`, has an open P0 or P1 finding, write a new round file " +
			"(see \"Briefs and reports\").", l},
		{10, "Do this until no review has an open P0 or P1 finding, or the limit on the review rounds stops it.", l},
		{10, "In each fix round file and each later review brief, give the IDs of the findings in " +
			"`OPEN FINDINGS`.", l},
		{12, "These are the rules for the other values of the `VERDICT` of a review of the change. " +
			"For a review of a plan, \"Plan review\" has them:", l},
		{12, "`approve` (review): Rewrite `status.md`; go on to the landing check.", l},
		{12, "`approve-with-nits` (review): Do what \"P2 findings\" says. Then go on to the landing check.", l},
		{12, "`changes-requested` (review): Write a fix round file for the author of the change with the " +
			"findings, then ask for a new review round, unless the limit on the review rounds stops it: then " +
			"take the open findings to the user.", l},
		{30, "Count the review rounds of each reviewer in a task.", l},
		{30, "Each round of a review file is one round, also a scoped one.", l},
		{30, "A round is a round for the plan when what it reviews is only the plan and the design, such as " +
			"design pages and design records (for example ADRs). Each other round is a round for the code.", l},
		{30, "When a reviewer has 3 rounds for the plan, or 3 rounds for the code, and a P0 or P1 finding of " +
			"the task is still open, also one of another reviewer, do not start another round of that reviewer: " +
			"take the open findings to the user.", l},
		{30, "Go on only when the user allows more.", l},
	}
}

// landingRules returns the rules of the landing check.
func landingRules() []contractRule {
	all, l := coreMembers(), []string{lead}
	return []contractRule{
		{14, "The members of your team decide which check a landing needs. The section Hand-offs lists them.", l},
		{14, "If it has no list, or a name does not show what the member does, ask the user before the first " +
			"brief, and write the answer in `log.md`.", l},
		{14, "With an adversarial reviewer, a landing needs a `merge` verdict whose scope is the whole task " +
			"branch (see \"Merge verdict\").", l},
		{14, "With a reviewer and no adversarial reviewer, a landing needs a review whose scope is the whole " +
			"task branch, in a `review-<member>.md`, with no P0 or P1 finding.", l},
		{14, "With no reviewer and no adversarial reviewer, tell the user that no member checked the work, and " +
			"list each finding that is not verified. Land only when the user then says so.", l},
		{14, "With a reviewer or an adversarial reviewer, do the check in each repository of the task: in the " +
			"main checkout of that repository, run `git rev-parse task/<task id>`.", l},
		{14, "The verdict or the review must name this commit id as reviewed.", l},
		{14, "A verdict or a review of a slice, or another partial one, does not count for this commit id.", l},
		{14, "A new commit or a rebase after it changes the commit id.", l},
		{14, "If no verdict or review of the whole task branch names the commit id, ask for a new one first.", l},
		{14, "No P0 or P1 finding may be open, and each P2 finding is verified, deferred or waived.", l},
		{14, "The lead lands a task only when the user asks, and only after the landing check.", all},
		{15, "In each team, update `findings.md` and `status.md` before you land.", l},
		// The path of the work folder stands between these two parts.
		{15, "If the task has a `findings.md`, a review or a verdict, run `agent-team task check --landing '", l},
		{15, "/<task id>'`. It prints each finding that is still `open` or `fix claimed`, and each `verified` one " +
			"whose evidence names no review and no verdict.", l},
		{15, corrects, l},
		{15, givesLines, l},
		{15, "Then give the user the list of all P2 findings with their states, with " +
			"each deferred one as a proposed follow-up task, and the list of your lead rulings, with each owner " +
			"question of a review or a verdict.", l},
		{15, "The user can change a ruling before the landing.", l},
		{15, leftToUser, l},
		{15, "When the user then tells you to land, that also approves both lists.", l},
	}
}

// reviewerRules returns the rules of a reviewer and of the adversarial
// reviewer.
func reviewerRules() []contractRule {
	r, a := []string{reviewer}, []string{adversarial}
	ra := []string{reviewer, adversarial}
	return []contractRule{
		{16, "Write there also your verdict and the commits that you reviewed, with the full commit id of the " +
			"tip that you reviewed (`git rev-parse task/<task id>`).", r},
		{16, "Next to that id, write the scope of the review: the plan, the whole task branch, or which commits or " +
			"finding IDs.", r},
		{16, "Each review round states its own tip and scope.", r},
		{17, "Write your findings in `outputs/review-reviewer.md` of the task folder.", r},
		{18, "Your brief names the worktree, the commits, the design pages, the plan, the design records (for " +
			"example ADRs), the decisions of the owner and the verdict number `<n>`.", a},
		{18, "If it does not give an item, write \"not given\" for it under \"Not checked\" in the verdict, " +
			"and do not guess it.", a},
		{19, "Write the verdict as `outputs/verdict-<n>-adversarial-reviewer.md` of the task folder.", a},
		{19, "Do not write `report-<member>.md`.", a},
		{19, "Put each probe in `outputs/probes-adversarial-reviewer/` of the task folder, " +
			"not in a worktree.", a},
		{19, "Write each field line and each section of the verdict template, in its order.", a},
		{19, "When you run `agent-team task check`, name your verdict file: a check of the whole folder also " +
			"reads files that you may not read.", a},
		{20, "Only P0 and P1 findings stop the merge.", ra},
		{20, "is a question for the owner, not a finding.", ra},
	}
}

// exceptionRules returns the rules of the protocol red-run-exception: the
// approval of the changes that no test can run.
func exceptionRules() []contractRule {
	l, d := []string{lead}, []string{developer}
	ra := []string{reviewer, adversarial}
	return []contractRule{
		{32, "The report of a member that changes files names each change that takes the exception " +
			"\"no test can run\" of the red run rule, with its runs or its reason.", l},
		{32, "When you read that report, approve or refuse each one, before you give the work to another " +
			"member or report the result to the user.", l},
		{32, "Refuse one for which a test can fail on the old code, also a test that is hard to write: " +
			"write a round file that asks for the test.", l},
		{32, "Write each approval in `log.md`.", l},
		{32, "When a member reviews the work, name each approval, with the report that shows it, in the " +
			"brief of the review or the verdict, under `REQUIREMENT SOURCES`.", l},
		{32, "You can approve one before the work, under `LEAD RULINGS` of the brief of the member that " +
			"changes files.", l},
		{32, "Name it for the reviewer in the same way.", l},
		{32, "The red run rule asks for the approval of the lead for some changes.", d},
		{32, "Name each such change in the field `OPEN` of your report, with its runs or its reason, " +
			"also when the lead approved it before the work.", d},
		{32, "Your brief lists each approval of the lead.", ra},
		{32, "A change that needs one by the red run rule, and that your brief does not list, has none.", ra},
	}
}

// besideRules returns the rules that stand beside the contracts.
func besideRules() []contractRule {
	all := coreMembers()
	d, a := []string{developer}, []string{adversarial}
	ra := []string{reviewer, adversarial}
	return []contractRule{
		{21, "Each kind of task file has a template with its field lines, in the folder `" +
			strings.TrimSuffix(templatesDir, "/") + "`.", all},
		{21, "Write each file from the template of its kind: keep each field line, in its order, " +
			"and fill each value.", all},
		{21, "Put quoted output, such as the output of a command, in a fenced block (indented in a list item), " +
			"so that no line of it is read as a field line or a heading line.", all},
		{22, "The lead writes the briefs, `task-brief.md`, `status.md`, `log.md` and `findings.md`, " +
			"and has no brief.", all},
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
		{29, "In a probe, do not run `agent-team task cleanup` on a task folder of the team, and do not remove a " +
			"worktree, a branch or a file of the task with another command.", ra},
		{29, "In a copy of a worktree, make no link from the copy into a worktree.", ra},
		{31, "A contract between members has one home, its protocol.", []string{developer, reviewer, adversarial}},
	}
}

// TestContractRulesCoverProtocols checks that the rows, with those of
// [designRules], hold each part of each role section of the protocols, so that a sentence that a later change adds
// needs a row. Headings are not rules.
func TestContractRulesCoverProtocols(t *testing.T) {
	t.Parallel()

	rules := slices.Concat(contractRules(), designRules())
	heading := regexp.MustCompile(`(?m)^#.*$`)
	compared := testutil.CountCases(t, 17)
	for _, section := range phraseTexts(t, corelib.FS) {
		_, role, ok := strings.Cut(section.name, "#")
		if !ok {
			continue
		}
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			compared()
			// The rows of the path of the work folder leave it out.
			rest := words(strings.NewReplacer(
				"{{team.task_templates_dir}}", strings.TrimSuffix(templatesDir, "/"),
				"{{team.work_dir}}", "",
				"{{persona.name}}", role,
				"{{limit.plan_rounds}}", "3",
				"{{limit.code_rounds}}", "3",
				"{{limit.no_merge_verdicts}}", "2",
			).Replace(heading.ReplaceAllString(withFragments(t, section.text), "")))
			for _, rule := range rules {
				rest = strings.ReplaceAll(rest, rule.text, "|")
			}
			if strings.ContainsFunc(rest, unicode.IsLetter) {
				t.Errorf("no row holds a part of the text: %q", rest)
			}
		})
	}
}

// TestContractRules checks that each rule of the contracts is in the prompt
// of each member that reads it, one time, and in the prompt of no other member.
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
	if len(rows) != 46 {
		t.Errorf("the rules cover %d rows, want 46", len(rows))
	}
	compared := testutil.CountCases(t, 238)
	for i, rule := range rules {
		t.Run(strconv.Itoa(rule.row)+"/"+strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkRuleCounts(t, rule, prompts)
		})
	}
}

// checkRuleCounts checks that the text of rule is one time in the prompt of each
// of its members of prompts, and in no other of them.
func checkRuleCounts(t *testing.T, rule contractRule, prompts map[string]string) {
	t.Helper()
	for name, prompt := range prompts {
		want := 0
		if slices.Contains(rule.members, name) {
			want = 1
		}
		if got := strings.Count(prompt, rule.text); got != want {
			t.Errorf("row %d: the prompt of %s has %q %d times, want %d", rule.row, name, rule.text, got, want)
		}
	}
}
