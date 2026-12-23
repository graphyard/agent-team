// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The files that the tests of the rules of a task read, by their path below the
// root of the repository.
const (
	qualityRulesFile = ".claude/rules/quality.md"
	docsRulesFile    = ".claude/rules/docs.md"
	attackListPath   = ".agent-team/feedback/plan-attack-list.md"
)

// pageText is a sentence or a table row that a part of a page holds.
type pageText struct {
	name       string
	page       string
	start, end string // the part of the page is from start to end
	want       string
}

// ruleSection returns a pageText in the section "The rules of a task", the one
// home of the rules of GV-15 and GV-17.
func ruleSection(name, want string) pageText {
	return pageText{name, processFeedbackPage, "\n## 13. The rules of a task", "\n## 14. ", want}
}

// ruleIntro returns the sentence of the first part of the section, before 13.1,
// which the prompts of the developer and the process steward point to.
func ruleIntro(name, want string) pageText {
	return pageText{name, processFeedbackPage, "\n## 13. The rules of a task", "\n### 13.1 ", want}
}

// approvalsText returns a pageText in section 9, the one home of which change
// of a backlog item needs the owner.
func approvalsText(name, want string) pageText {
	return pageText{name, processFeedbackPage, "\n## 9. Approvals", "\n## 10. ", want}
}

// closesText returns a pageText in the paragraph "What a task closes", the one
// home of which file the closes check reads.
func closesText(name, want string) pageText {
	return pageText{name, processFeedbackPage, "**What a task closes.**", "**Each improve step.**", want}
}

// smallFindingText returns a pageText in the paragraph "Small review
// findings", the one home of where a small finding that the lead defers goes.
func smallFindingText(name, want string) pageText {
	return pageText{name, processFeedbackPage, "**Small review findings.**", "**What a task closes.**", want}
}

// checkPageTexts checks that each text is in its part of its page exactly one
// time, and that it compared want texts.
func checkPageTexts(t *testing.T, texts []pageText, want int32) {
	t.Helper()

	compared := testutil.CountCases(t, want)

	for _, tt := range texts {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			part := words(designSection(t, tt.page, tt.start, tt.end))
			if got := strings.Count(part, tt.want); got != 1 {
				t.Errorf("%s from %q has %q %d times, want 1", tt.page, tt.start, tt.want, got)
			}
		})
	}
}

// TestRulesOfATask checks that the section "The rules of a task" of the process
// page holds each sentence of the decided rules: the six rules of GV-15 (13.1
// to 13.6), the two-task rule of GV-17 (13.7) and the rule of GV-18.
func TestRulesOfATask(t *testing.T) {
	t.Parallel()

	checkPageTexts(t, slices.Concat(oneToThreeRules(), fourToSixRules(), twoTaskRules()), 86)
}

// oneToThreeRules returns the sentences of the rule of GV-18 and of parts 1 to
// 3 of the section.
func oneToThreeRules() []pageText {
	return []pageText{
		ruleIntro("pointers", "A prompt points to a part of this section and does not restate it "+
			"(lesson `L-20261222-42cd50`)."),
		ruleIntro("later rules", "The same holds for a rule that a later change writes: it has one home, "+
			"and a prompt points to it."),

		ruleSection("13.1 who", "**Who and when:** the lead, at the start of a task and when the task would grow."),
		ruleSection("13.1 lesson", "**Lesson:** `L-20261222-1dfef5`."),
		ruleSection("13.1 one", "Each task has one deliverable."),
		ruleSection("13.1 rider", "A rider, which is other work that comes up, becomes its own next task."),
		ruleSection("13.1 split", "A task that grows past one deliverable is split, not widened."),

		ruleSection("13.2 who", "**Who and when:** the writer of a plan, before any review of the plan."),
		ruleSection("13.2 lesson", "**Lesson:** `L-20261222-391d23`."),
		ruleSection("13.2 no script", "The plan passes a self-check before any review, "+
			"and the self-check is a checklist and not a script (GV-16):"),
		ruleSection("13.2 home", "- each rule has one home;"),
		ruleSection("13.2 test", "- each task has a criterion and a test that fails first;"),
		ruleSection("13.2 count", "- each count is computed, not typed;"),
		ruleSection("13.2 files", "- each changed file and its dependents are listed."),
		ruleSection("13.2 result", "The writer gives the result as the section `## Self-check` of the plan, "+
			"with the evidence of each item."),
		ruleSection("13.2 reviewer", "The reviewer gets the self-check with the plan and reads it."),

		ruleSection("13.3 who", "**Who and when:** the lead, the developer and the reviewers, "+
			"in each review round and verdict."),
		ruleSection("13.3 lesson", "**Lesson:** `L-20261222-8dc3c8`."),
		ruleSection("13.3 round", "Only a P0 or P1 finding forces another review round."),
		ruleSection("13.3 no rank", "A finding with no rank counts as P1, as the core protocol `review-round` says."),
		ruleSection("13.3 same round", "The developer fixes the P2 and lower findings in the same round, "+
			"with a test where one fits, and there is no scoped re-review only for P2 findings."),
		ruleSection("13.3 only P2", "A review with only P2 findings gets a fix round and no further review round."),
		ruleSection("13.3 no merge", "After a `no merge` verdict, the developer fixes its P2 findings "+
			"in the same round as the P0 and P1 findings."),
		ruleSection("13.3 verdict", "The final verdict verifies the P2 fixes."),
		ruleSection("13.3 verdict brief", "The brief of that verdict lists each fixed P2 finding as a statement "+
			"to check: the place, what must be true now and its test, "+
			"with no finding ID, no reviewer and no conclusion."),
		ruleSection("13.3 defer", "The lead may defer a P2 finding with a backlog item, as a lead ruling, "+
			"and lists it for the owner at the verdict."),
		ruleSection("13.3 go", "The go of the owner to land approves the list."),
		ruleSection("13.3 all rows", "That list has all P2 rows of `findings.md` at one time, "+
			"the deferred ones as proposed backlog items."),
		ruleSection("13.3 verdict P2", "This is also the way for a P2 finding of a `merge` verdict of the "+
			"whole task branch, because its fix would need a new verdict."),
		ruleSection("13.3 late item", "A backlog item that comes up after the `merge` verdict of the whole "+
			"task branch, such as the item of a P2 finding of that verdict, does not go on the task branch, "+
			"because a commit there would need a new verdict."),
		ruleSection("13.3 next task", "It goes in the first commit of the next task of the same run."),
		ruleSection("13.3 no next task", "When no next task starts in the run, it goes in a backlog-only task "+
			"before the run ends."),
		ruleSection("13.3 late row", "Until then a row in `findings.md` holds it, and the lead adds that row "+
			"also for a gap that is no finding."),
		ruleSection("13.3 earlier items", "Each earlier item of a task goes on the task branch."),
		ruleSection("13.3 waive", "Only the owner waives a finding, "+
			"and nobody but the owner defers a P0 or P1 finding."),
		ruleSection("13.3 no ask", "The lead does not ask the user to fix or defer a P2 finding during a task."),
		ruleSection("13.3 own task", "Rule 15 of the lead says which fix goes to a task of its own (lesson `I-18`)."),
	}
}

// fourToSixRules returns the sentences of parts 4 to 6 of the section.
func fourToSixRules() []pageText {
	return []pageText{
		ruleSection("13.4 who", "**Who and when:** the lead at the start of a task, and the first reviewer."),
		ruleSection("13.4 lesson", "**Lesson:** `L-20261222-547345`."),
		ruleSection("13.4 name", "At the start of a task, the lead names the top 2 or 3 risks of the task in "+
			"`log.md`, in the brief of the plan review and in the brief of the first review."),
		ruleSection("13.4 first", "The first review probes these risks first, before the rest."),

		ruleSection("13.5 who", "**Who and when:** the lead, from before the design to the verdict."),
		ruleSection("13.5 lesson", "**Lesson:** `L-20261222-70fa32`."),
		ruleSection("13.5 batch", "Owner decisions come in one batch before the design, "+
			"from the open questions of the design and from the edge cases that the lead lists then."),
		ruleSection("13.5 rulings", "After that, the lead decides the edge cases, logs each as a lead ruling "+
			"in `log.md`, and lists them all for the owner at the verdict."),
		ruleSection("13.5 during", "During a task, the lead asks the owner only for a safety change "+
			"or a scope change."),
		ruleSection("13.5 question", "An owner question of a report (`needs-decision`), of a review or of a "+
			"verdict is an edge case of this rule: the lead decides it as a lead ruling, and asks the owner at "+
			"once only for a safety change or a scope change."),
		ruleSection("13.5 core report", "This rule wins over the line `needs-decision` of the core protocol "+
			"`brief-report`."),
		ruleSection("13.5 quality batch", "The line \"Find the open questions. Ask the owner. Do not choose "+
			"for the owner.\" of section 1 of `.claude/rules/quality.md` asks for this one batch."),
		ruleSection("13.5 later question", "An open question that comes up after the batch, also before the "+
			"code of a plan task or of a fix, is an edge case, so the lead decides it."),
		ruleSection("13.5 core answer", "The answer of the owner to the list, in which the owner can change a "+
			"ruling before the landing, answers each such question, as the core protocol `review-round` asks."),
		ruleSection("13.5 stops", "This rule is about the open points of the design and the edge cases, "+
			"so the stops that another decided rule names stay, for example a round or verdict limit, "+
			"a new P1 of the same kind, a refused push or check, a git command that a rule tells the lead "+
			"to ask about, the restart of a member and the go to land."),
		ruleSection("13.5 user input", "An input that only the user can give is such a stop too: `blocked` "+
			"with a missing access, or a probe that members may not run."),
		ruleSection("13.5 repo approval", "An approval of the owner that a file of `.claude/rules/` asks for "+
			"while the code is written is such a stop too, but the approval to defer a P2 finding is not one "+
			"(section 13.3)."),
		ruleSection("13.5 design difference", "A case that the design does not decide is an edge case, and a "+
			"significant difference from what the design decides is a change of the scope, which goes to the owner."),
		ruleSection("13.5 step not done", "A plan step that is not done is in the list at the verdict with its "+
			"reason, and the go of the owner to land approves it, but when the step changes the scope of the task, "+
			"for example because a `DONE WHEN` item of the task is not met, the lead asks the owner at once."),

		ruleSection("13.6 who", "**Who and when:** the lead, after the self-check of the plan and before any code."),
		ruleSection("13.6 lesson", "**Lesson:** `L-20261222-8105ce`."),
		ruleSection("13.6 one", "Each plan gets one fresh adversarial review, a single round."),
		ruleSection("13.6 restart", "The lead restarts the adversarial reviewer fresh for it, as for a verdict "+
			"(trials `I-92` and `I-76`)."),
		ruleSection("13.6 reads", "It reads the plan with its self-check, the design pages, the design records, "+
			"the owner decisions and the named risks, and, as for a verdict, no review, `findings.md` "+
			"or `log.md`."),
		ruleSection("13.6 template", "Its brief is from the template `verdict-brief`, and its output file "+
			"is `verdict-<n>-<member>.md`."),
		ruleSection("13.6 scope field", "The brief and the output file both have the field "+
			"`REVIEW SCOPE: the plan`."),
		ruleSection("13.6 job", "Its job is to break the design, not to proofread it: first the risks of "+
			"section 13.4, then the questions of `.agent-team/feedback/plan-attack-list.md`, "+
			"which it reads in its worktree."),
		ruleSection("13.6 names", "Each finding names the risk or the question that found it."),
		ruleSection("13.6 bookkeeping", "Bookkeeping stays in the self-check and with the ordinary reviewer."),
		ruleSection("13.6 merge", "`merge` says that the plan has no open P0 or P1 finding."),
		ruleSection("13.6 merge probe", "A plan has no changed behavior yet, so a probe of a claim of the "+
			"plan against the repository is the probe that a `merge` needs."),
		ruleSection("13.6 after merge", "After `merge`, the developer starts the change."),
		ruleSection("13.6 step 3", "The lines `merge` and `no merge` of step 3 of the lead are for a verdict "+
			"on the code and do not apply to a plan review."),
		ruleSection("13.6 no merge", "After `no merge`, the developer fixes the plan, no second plan review "+
			"runs, and the first code review checks these fixes."),
		ruleSection("13.6 limit", "The plan review does not count for the limit of whole-branch verdicts "+
			"and is never the verdict of the landing."),
		ruleSection("13.6 no plan", "A task with no plan, such as an improve step, a backlog-only task or "+
			"a light check, has no plan review."),
		ruleSection("13.6 list", "The attack list grows only from a finding that escaped a plan review, "+
			"and the improve step prunes a question that has stopped catching anything."),
		ruleSection("13.6 steward", "The process steward proposes each change of the list in the batch "+
			"and makes it after the user approves it."),
	}
}

// twoTaskRules returns the sentences of part 7 of the section (GV-17).
func twoTaskRules() []pageText {
	return []pageText{
		ruleSection("13.7 who", "**Who and when:** the lead, before it starts a second task and until both land."),
		ruleSection("13.7 lesson", "**Lesson:** `L-20261222-7b19cd`."),
		ruleSection("13.7 two", "One lead may run two tasks at the same time when their files do not overlap."),
		ruleSection("13.7 own", "Each task has its own worktree, task folder, status file, log, findings and "+
			"reviewer slot (`reviewer` and `reviewer-2`; a fresh adversarial reviewer for each verdict)."),
		ruleSection("13.7 one verdict", "The team has one adversarial reviewer, so the plan reviews and "+
			"verdicts of the two tasks run one at a time."),
		ruleSection("13.7 lists", "Before the lead starts the second task, it lists in `log.md` the files "+
			"that each task will change and confirms that the two lists do not overlap, except for small "+
			"shared lines that the second one to land rebases."),
		ruleSection("13.7 examples", "Examples of small shared lines are the two generated indexes, a row that "+
			"each task adds to an index page, and a count in a test."),
		ruleSection("13.7 overlap", "If the second task cannot rebase such a line without a decision on its "+
			"content, the files overlap."),
		ruleSection("13.7 late overlap", "If the lists start to overlap after the second task started, "+
			"one of the two tasks waits until the other lands."),
		ruleSection("13.7 landing", "Landing stays one at a time, fast-forward only: the second task rebases "+
			"on the first and runs its checks again before its verdict."),
		ruleSection("13.7 dialogs", "Owner dialogs name their task."),
	}
}

// TestRuleHomeTexts checks the sentences of the home of each older rule that a
// prompt points to in place of its own copy: which change of a backlog item needs
// the approval of the owner (section 9 of the process page), and, in section 6.4,
// what a task closes, with the file that the closes check reads, and where a
// small review finding goes.
func TestRuleHomeTexts(t *testing.T) {
	t.Parallel()

	checkPageTexts(t, []pageText{
		approvalsText("record new item", "a new backlog item, and, for an item that has `P2` or `P3`, "+
			"its sort into `P2` or `P3` and a change of its kind (not to `decision`) or target"),
		approvalsText("record new source", "a new source of an item, also of one that has `P0` or `P1`: "+
			"a change of its `Source` and `Seen`;"),
		approvalsText("record expiry", "the close of a P3 item that expired after the owner saw it in the list "+
			"of the step before;"),
		approvalsText("owner", "Each other change of a backlog item by the steward needs the approval of the owner, "+
			"for example an item set to `P0`, `P1` or `decision`, a change of an item that has `P0` or `P1`, "+
			"and the close of an item as `merged` or `obsolete`."),
		approvalsText("done item", "A `done` item is closed by the task that did the work."),
		closesText("task brief", "For a task that is not an improve step, the file that the closes check reads "+
			"is its `task-brief.md`."),
		closesText("round brief", "For an improve step, the file is the round brief that brings "+
			"the approved decisions to the steward."),
		closesText("first brief", "A step with no decision round has no such brief, and the file is the first "+
			"brief of the steward, `briefs/brief-process-steward.md`"),
		closesText("corrected line", "The lead then writes a round brief with the corrected line, "+
			"and the check reads that brief."),
		closesText("command", "`sh '<scratch>/scripts/check-closes.sh' origin/main '<task folder>/<brief>'` "+
			"at the root of the worktree, where `<brief>` is the path of the file of this paragraph "+
			"below the task folder."),
		closesText("line", "The `task-brief.md` of a task has a line of its own, after the field `CONSTRAINTS`, "+
			"that starts with `Closes:` and holds the IDs `B-<number>` with a comma and a space between them "+
			"(`Closes: B-014, B-021`), or the word `none`."),
		closesText("member brief", "Each brief that the lead writes for a member repeats the IDs that the "+
			"member's work closes."),
		closesText("known at start", "the closes of such a step are known at its start, from the list that "+
			"the owner saw one step before (the expiry below)."),
		closesText("new source", "When a listed item gets a new source after that first brief was written, "+
			"the line `Closes:` of that brief names an item that the branch does not close, and the script "+
			"exits 1."),
		closesText("copy", "In the landing check the lead runs the copy of the script in `origin/main`, as the "+
			"light check does (item 4 of [section 9](#9-approvals-and-the-light-check)), so that the author of "+
			"a branch cannot change the check of its own closes:"),
		closesText("no script", "When `origin/main` has no such script yet, it runs the copy of the branch."),
		closesText("light check", "The light check runs the script too "+
			"([section 9](#9-approvals-and-the-light-check), item 7)."),
		closesText("exit", "The script must exit 0: the items that the branch closes are exactly the IDs of the "+
			"line ([backlog design](60-backlog-and-indexes.md#7-the-checks) gives the contract)."),
		closesText("in part", "An item that the work closes only in part stays live, with its `What` and "+
			"`Done when` narrowed."),
		smallFindingText("no item", "It does not get an item of its own."),
		smallFindingText("batch item", "The lead adds it, as one list item with its source, to the batch item "+
			"of its area:"),
		smallFindingText("own item", "A deferred P2 finding that is not small gets its own item."),
	}, 22)
}

// TestRulePointers checks that each other place that states one of the rules of
// a task points to its home.
func TestRulePointers(t *testing.T) {
	t.Parallel()

	page := func(name, start, end, want string) pageText {
		return pageText{name, processFeedbackPage, start, end, want}
	}

	checkPageTexts(t, []pageText{
		page("sort", "**Each improve step.**", "**The expiry of a P3 item.**",
			"[Section 9](#9-approvals-and-the-light-check) says which of these changes are records "+
				"and which wait for the owner."),
		page("owner list", "**Each improve step.**", "**The expiry of a P3 item.**",
			"each change that needs the approval of the owner "+
				"([section 9](#9-approvals-and-the-light-check))."),
		page("new source step", "**Each improve step.**", "**The expiry of a P3 item.**",
			"It also writes each new source of an item: a change of its `Source` and `Seen`."),
		page("owner list schedule", "**Each improve step.**", "**The expiry of a P3 item.**",
			"- each item with `Priority` `P0` or `P1` and a status other than `planned` (no schedule), "+
				"with its age and what it waits for;"),
		page("owner list decision", "**Each improve step.**", "**The expiry of a P3 item.**",
			"- each item whose status or kind is `decision`;"),
		page("expiry record", "**The expiry of a P3 item.**", "\n## 7. ",
			"This is a record ([section 9](#9-approvals-and-the-light-check))."),
		page("batch", "\n### 8.3 ", "\n## 9. ",
			"the changes of the backlog items that need its approval "+
				"([section 9](#9-approvals-and-the-light-check))"),
		approvalsText("light check brief",
			"The brief is the file that [section 6.4](#64-the-backlog-in-the-work-of-the-team) names "+
				"in \"What a task closes\"."),
		approvalsText("light check list",
			"Each change of a persona, fragment, team, attack list, backlog item, `Status` or `Home` is a record"),
		approvalsText("no list change",
			"The steward changes no persona, fragment or team in `.agent-team/`, no question of the attack list,"),
		smallFindingText("small findings", "A P2 finding that the lead defers "+
			"([section 13.3](#133-p2-findings)) and whose fix is a few lines in one file, "+
			"with no decision of the owner, is a small finding."),
		page("team", "\n## 4. ", "\n### 4.1 ",
			"[Section 13.7](#137-two-tasks-at-one-time) gives the rule for two tasks."),
		page("reviewers of two tasks", "\n## 4. ", "\n### 4.1 ",
			"They share the one adversarial reviewer, whose briefs wait in a queue, "+
				"and use `reviewer` and `reviewer-2`."),
		page("report measures", "\n### 6.2 ", "\n### 6.3 ", "the measures of section 7.1,"),
		{
			"closes design", backlogDesign, "**The landing check of closed items.**", "It exits 1",
			"[section 6.4 of the process page](50-process-feedback.md#64-the-backlog-in-the-work-of-the-team), " +
				"\"What a task closes\", says which file that is, and which copy of the script the lead runs.",
		},
		{
			"quality batch line", qualityRulesFile, "\n## 1. Before you write code", "\n## 2. ",
			"- Find the open questions. Ask the owner. Do not choose for the owner.",
		},
		{
			"quality rules", qualityRulesFile, "\n## 5. Fixes", "\n## 6. ",
			"After the fixes of the P0 and P1 findings, a scoped re-review examines each of them. " +
				"The final verdict verifies the P2 fixes, and no scoped re-review runs only for P2 findings " +
				"([The rules of a task](../../docs/80-development/50-process-feedback.md#133-p2-findings)).",
		},
		{
			"quality fix test", qualityRulesFile, "\n## 5. Fixes", "\n## 6. ",
			"For each P0 and P1 finding, write a failing test before the fix. Keep the test in the suite. " +
				"For a P2 finding, follow [section 13.3 of the process page]" +
				"(../../docs/80-development/50-process-feedback.md#133-p2-findings).",
		},
		{
			"docs rules", docsRulesFile, "\n## Layout", "\n## Status line",
			"An item that comes up after the `merge` verdict of the whole task branch goes where " +
				"[section 13.3 of the process page]" +
				"(../../docs/80-development/50-process-feedback.md#133-p2-findings) says.",
		},
	}, 19)
}

// TestRuleOneHome counts words of rules in the process page, the backlog design
// and the five project prompts. Words that a home says are there one time, and
// TestRuleHomeTexts, TestRulesOfATask and TestRulePointers check that the home
// has them. Words that a prompt once said in place of a pointer are nowhere.
func TestRuleOneHome(t *testing.T) {
	t.Parallel()

	paths := []string{
		processFeedbackPage, backlogDesign, ".agent-team/" + leadTrialFile, ".agent-team/" + stewardFile,
		".agent-team/" + developerFile, ".agent-team/" + reviewerFile, ".agent-team/" + adversarialTrial,
	}

	texts := make([]string, 0, len(paths))

	for _, path := range paths {
		b, err := fs.ReadFile(os.DirFS(repoDir()), path)
		if err != nil {
			t.Fatal(err)
		}

		texts = append(texts, words(string(b)))
	}

	all := strings.Join(texts, "\n")

	// atHome are words that only the home of their rule has.
	atHome := []string{
		"set to `P0`, `P1` or `decision`", "as `merged` or `obsolete`", "no decision round",
		"all P2 rows", "no question of the attack list,", "each item whose status or kind is `decision`",
	}
	// restated are words with which a prompt gave the answer of a rule.
	restated := []string{
		// The developer.
		"do not take it in", "add it to the plan", "fix the P2 and lower findings",
		"points to the one home of a rule",
		// The reviewers.
		"read its self-check", "A P2 finding forces no further round", "probe first the risks",
		"attack first the risks that it names", "check each statement of a fixed P2 finding",
		// The lead.
		"waived (by the owner", "lists the fixed P2 findings", "for the P0 and P1 fixes",
		"and the plan review do not count", "give the user the list of your lead rulings",
		"which is before the design", "at that time, in one batch", "Defer them as section 13.3",
		"a P2 finding is neither", "gets no item of its own", "repeat the IDs in the brief of each member",
		"item that a task causes goes on the task branch", "give the reviewer the self-check",
		"in the first review briefs", "start the plan review", "Name the task in each dialog",
		"with the IDs that the task closes or the word", "run the copy of the script that",
		"has no such script yet, run the copy",
		// The process steward.
		"give each row of its table", "propose each change in your batch", "with the rule in one home",
	}

	compared := testutil.CountCases(t, 37)

	for _, group := range []struct {
		want    int
		phrases []string
	}{{0, restated}, {1, atHome}} {
		for _, phrase := range group.phrases {
			if got := strings.Count(all, phrase); got != group.want {
				t.Errorf("%q is %d times in the files, want %d", phrase, got, group.want)
			}

			compared()
		}
	}
}

// TestMeasureRows checks the rows of the measures and of the task files of
// section 7.1 that hold the four measures of GV-15, and that the rows that they
// replace are gone.
func TestMeasureRows(t *testing.T) {
	t.Parallel()

	row := func(name, want string) pageText {
		return pageText{name, processFeedbackPage, "\n### 7.1 Measures", "\n## 8. ", want}
	}

	checkPageTexts(t, []pageText{
		row("rounds", "| Review rounds and verdicts, for each member, with the plan review apart | the review "+
			"rounds, the verdict files and the plan review, from the table of task files below |"),
		row("findings", "| P0, P1 and P2 findings, for each review round and verdict, with the plan review "+
			"apart | `findings.md`: the `Rank` of each row, grouped by the round or verdict that its ID names |"),
		row("dialogs", "| Owner dialogs, and the questions in them, before the first brief and after it | "+
			"the question lines of `log.md`; lines with the same time are one dialog |"),
		row("hours", "| Hours from the start to the landing | `log.md`: from the time of its first entry, "+
			"the task start, to the time of the entry that records the landing push; a wait for the owner "+
			"is inside them |"),
		row("review file", "\"Review rounds\": one for the first round at the top and one for each round section |"),
		row("verdict file", "\"Verdicts\": one for each file, except a plan review, whose field "+
			"`REVIEW SCOPE` is `the plan`: it counts as \"Plan review\" |"),
		row("findings file", "| `findings.md` | top | lead | none | none | P0, P1 and P2 findings |"),
	}, 7)

	section := words(designSection(t, processFeedbackPage, "\n### 7.1 Measures", "\n## 8. "))
	compared := testutil.CountCases(t, 3)

	for _, old := range []string{
		"Owner questions before the first brief and after it", "Time from the first brief to the landing",
		"| P0 and P1 findings, by source",
	} {
		if strings.Contains(section, old) {
			t.Errorf("section 7.1 still has the row %q", old)
		}

		compared()
	}
}

// attackListProblems returns a problem for each fault of the text of the attack
// list. The list is the table below the title: it has a question, each row has an
// ID, a name, a text and the finding that added it, and no two rows have the
// same ID.
func attackListProblems(text string) []string {
	rows := designTable(text, "# ")
	if len(rows) == 0 {
		return []string{"the file has no table with a question below its title"}
	}

	var problems []string

	ids := map[string]bool{}

	for _, cells := range rows {
		if len(cells) != 4 {
			problems = append(problems, fmt.Sprintf("a row has %d cells, not 4: %q", len(cells), cells))
		}

		if slices.Contains(cells, "") {
			problems = append(problems, fmt.Sprintf("a row has an empty cell: %q", cells))
		}

		if ids[cells[0]] {
			problems = append(problems, fmt.Sprintf("the ID %q is used two times", cells[0]))
		}

		ids[cells[0]] = true
	}

	return problems
}

// TestAttackListProblems checks attackListProblems on small texts. Each fault is
// in the second row, so that a check of the first row only is not enough.
func TestAttackListProblems(t *testing.T) {
	t.Parallel()

	const head = "# L\n\n| ID | Name | Question | Added by |\n|---|---|---|---|\n"

	const first = head + "| a | n | q | owner, 2026-12-21 |\n"

	tests := []struct {
		name, text string
		problems   []string
	}{
		{"two questions", first + "| b | n | q | V1-1 |\n\nWords.\n", nil},
		{"no question", head, []string{"the file has no table with a question below its title"}},
		{"empty cell", first + "| b |  | q | x |\n", []string{`a row has an empty cell: ["b" "" "q" "x"]`}},
		{"ID two times", first + "| a | n | q | x |\n", []string{`the ID "a" is used two times`}},
		{"three cells", first + "| b | n | q |\n", []string{`a row has 3 cells, not 4: ["b" "n" "q"]`}},
	}

	compared := testutil.CountCases(t, 5)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if problems := attackListProblems(tt.text); !slices.Equal(problems, tt.problems) {
				t.Errorf("attackListProblems = %q, want %q", problems, tt.problems)
			}
		})
	}
}

// TestPlanAttackList checks the form of the attack list of the plan review. It
// does not check its questions, because the improve step adds and prunes them.
func TestPlanAttackList(t *testing.T) {
	t.Parallel()

	b, err := fs.ReadFile(os.DirFS(repoDir()), attackListPath)
	if err != nil {
		t.Fatal(err)
	}

	for _, p := range attackListProblems(string(b)) {
		t.Errorf("%s: %s", attackListPath, p)
	}
}
