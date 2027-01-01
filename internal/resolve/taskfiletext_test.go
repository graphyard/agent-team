// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// The folder of the template copies in the prompts of the tests: the session
// of vars() and the machine local.
const (
	templatesDir   = "/sessions/s1/machines/local/task-templates/"
	allowTaskCheck = "Bash(agent-team task check:*)"
	allowStatus    = "Bash(agent-team status:*)"
)

// templateNames returns the names of the 10 core task file templates.
func templateNames() []string {
	return []string{
		"task-brief", "change-brief", "review-brief", "verdict-brief", "report", "review", "verdict", "status", "log",
		"findings",
	}
}

// fullPrompt returns the merged prompt of the member name of the core default
// team, in one line of words.
func fullPrompt(t *testing.T, name string) string {
	t.Helper()
	return words(personaPrompt(t, member(t, build(t, newFixture(t, nil), defaultTeam, ""), name)))
}

// TestLeadPromptTemplates checks A14 and A25: the lead prompt names each of the
// 10 templates of a team with no architect once, names the command, and has the
// rules for status.md and log.md.
func TestLeadPromptTemplates(t *testing.T) {
	t.Parallel()
	prompt := fullPrompt(t, lead)
	compared := testutil.CountCases(t, 10)
	for _, name := range templateNames() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := strings.Count(prompt, templatesDir+name+".md"); got != 1 {
				t.Errorf("lead prompt names the template %s %d times, want 1", name, got)
			}
		})
	}
	for _, s := range []string{
		"Write `task-brief.md` once for the task",
		"Before you hand a brief to its member, run `agent-team task check` on it",
		"Run `agent-team task check` on each report, review and verdict",
		"Rewrite `status.md` after each hand-off.",
		"Copy each ruling of a report into `log.md`.",
		"Name the file that you hand over:",
		"When `agent-team` is missing, or does not know `task check`,",
		"tell the user, and do not report the check as passed.",
		"For a verdict, that round file has the next `VERDICT NUMBER`.",
		"read `status.md` for the current state and `log.md` for the history.",
		"In an older folder that has `log.md` and no `status.md`, continue from the last entry of `log.md`, " +
			"then write `status.md`.",
		"Write your decisions, the rulings of the members and the order of landing in `log.md`, " +
			"and the current state in `status.md`.",
		"`" + templatesDir + "change-brief.md` for a member that changes files",
		"Then do \"Edge cases, risks and questions\". Then write the first brief of each member, " +
			"as \"Briefs and reports\" and \"Plan review\" say.",
	} {
		if got := strings.Count(prompt, s); got != 1 {
			t.Errorf("lead prompt has %q %d times, want 1", s, got)
		}
	}
	if strings.Contains(prompt, "last status entry") {
		t.Error("lead prompt reads the state from the log")
	}
}

// TestLeadAllowsTaskCheck checks A14 and ruling R-6: the lead alone has the
// allow rule for agent-team task check.
func TestLeadAllowsTaskCheck(t *testing.T) {
	t.Parallel()
	checkOnlyLeadAllows(t, allowTaskCheck, func(*testing.T, *resolve.Member, bool) {})
}

// TestOnlyLeadRunsStatus checks that in the core team the lead alone has the
// allow rule for agent-team status and the persona key with which the guard
// passes it.
func TestOnlyLeadRunsStatus(t *testing.T) {
	t.Parallel()
	checkOnlyLeadAllows(t, allowStatus, func(t *testing.T, m *resolve.Member, isLead bool) {
		t.Helper()
		guard := sub(t, m.Persona, "guard")
		if got := fmt.Sprint(guard["status"]) == "true"; got != isLead {
			t.Errorf("guard = %v, status is true: %t, want %t", guard, got, isLead)
		}
	})
}

// checkOnlyLeadAllows checks that in the core team only the lead has the allow
// rule rule, one time, and calls more for each member.
func checkOnlyLeadAllows(t *testing.T, rule string, more func(t *testing.T, m *resolve.Member, isLead bool)) {
	t.Helper()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	compared := testutil.CountCases(t, 4)
	for _, m := range team.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			want := 0
			if m.Name == lead {
				want = 1
			}
			got := 0
			for _, r := range effective(t, sub(t, m.Persona, "tools")[keyAllow], m.Allow) {
				if r == rule {
					got++
				}
			}
			if got != want {
				t.Errorf("%s has the rule %s %d times, want %d", m.Name, rule, got, want)
			}
			more(t, m, m.Name == lead)
		})
	}
}

// TestLeadRoutesVerdicts checks A31: the lead prompt has one rule for each of
// the 9 values of VERDICT, with its next step, and for the values of a plan
// review, whose steps differ.
func TestLeadRoutesVerdicts(t *testing.T) {
	t.Parallel()
	prompt := fullPrompt(t, lead)
	rows := []struct{ value, next string }{
		{"`done` (report)", "Compare the evidence of each `DONE WHEN` item"},
		{"`blocked` (report or review)", "Read `OPEN`"},
		{"`needs-decision` (report)", "Answer the question in the next round file"},
		{"`failed` (report)", "write a new round file that changes the approach or the scope"},
		{"`approve` (review)", "Rewrite `status.md`; go on to the landing check"},
		{"`approve-with-nits` (review)", "Do what \"P2 findings\" says"},
		{"`changes-requested` (review)", "Write a fix round file for the author of the change with the findings"},
		{"`merge` (verdict)", "The lead still lands only when the user asks"},
		{"`no merge` (verdict)", "Then ask for a new verdict on the whole task branch"},
		{"`merge`, `approve` or `approve-with-nits` (plan)", planStart},
		{"`changes-requested` (plan)", planNextRound},
		{"`no merge` (plan)", planFixAndStart},
	}
	compared := testutil.CountCases(t, 12)
	for _, r := range rows {
		t.Run(r.value, func(t *testing.T) {
			t.Parallel()
			defer compared()
			rule := "- " + r.value + ":"
			if got := strings.Count(prompt, rule); got != 1 {
				t.Fatalf("lead prompt has %q %d times, want 1", rule, got)
			}
			_, rest, _ := strings.Cut(prompt, rule)
			rest, _, _ = strings.Cut(rest, " - `")
			if !strings.Contains(rest, r.next) {
				t.Errorf("the rule of %s lacks %q: %q", r.value, r.next, rest)
			}
		})
	}
}

// doneChecks returns the ten checks of the definition of done, as the marks
// that start each of them in the fragment.
func doneChecks() []string {
	return []string{
		"1. **Requirements.**", "2. **Mutants.**", "3. **Loops in tests.**", "4. **Another tool decides.**",
		"5. **Docs agree.**", "6. **Same kind.**", "7. **Checks and simplify.**", "8. **Commit messages.**",
		"9. **Design quality.**", "10. **Red run.**",
	}
}

// check returns the text of check n (from 1) of the fragment text.
func check(t *testing.T, text string, n int) string {
	t.Helper()
	marks := doneChecks()
	start := strings.Index(text, marks[n-1])
	if start < 0 {
		t.Fatalf("no check %d in %q", n, text)
	}
	end := len(text)
	if n < len(marks) {
		end = strings.Index(text, marks[n])
	}
	if end < start {
		t.Fatalf("check %d is not before check %d", n, n+1)
	}
	return text[start:end]
}

// checkDoneFragment checks the head of the fragment and that checks 7 and 10
// link their steps of the coding workflow and state no rule of them.
func checkDoneFragment(t *testing.T) {
	t.Helper()
	text := words(fragment(t, doneFragment))
	if !strings.HasPrefix(text, "## Definition of done") ||
		!strings.Contains(text, "a table with one row for each of the 10 checks") ||
		!strings.Contains(text, "goes in the field `DONE WHEN` of your report, not in the table") {
		t.Errorf("the fragment lacks its head: %q", text)
	}
	c7, c10 := check(t, text, 7), check(t, text, 10)
	if !strings.Contains(c7, "steps 3 and 4 of the coding workflow") {
		t.Errorf("check 7 does not link steps 3 and 4: %q", c7)
	}
	const evidence = "each quoted run and each line with a reason"
	if !strings.Contains(c10, "the red run rule") || !strings.Contains(c10, evidence) {
		t.Errorf("check 10 does not name the red run rule or ask for the reason line: %q", c10)
	}
	for _, rule := range append(redRunCases(), orderRules()...) {
		if strings.Contains(c7, rule) || strings.Contains(c10, rule) {
			t.Errorf("check 7 or 10 states the rule %q", rule)
		}
	}
}

// TestDefinitionOfDone checks A15: the developer prompt has the 10 checks once
// each, in order; only the developer includes the fragment; checks 7 and 10
// name the steps and the rule that they ask evidence for, and hold no text of
// them.
func TestDefinitionOfDone(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	prompt := words(personaPrompt(t, member(t, team, developer)))
	checkInOrder(t, prompt, 10, doneChecks())
	for _, c := range doneChecks() {
		if got := strings.Count(prompt, c); got != 1 {
			t.Errorf("developer prompt has %q %d times, want 1", c, got)
		}
	}
	for _, name := range []string{lead, reviewer, adversarial} {
		if strings.Contains(words(personaPrompt(t, member(t, team, name))), "## Definition of done") {
			t.Errorf("the prompt of %s has the definition of done", name)
		}
	}
	checkDoneFragment(t)
}

// redRunCase is one case of the red run rule: the mark that starts it and the
// words that it holds.
type redRunCase struct {
	mark  string
	holds []string
}

// redRunTable returns the eight cases of the red run rule in their order
// (C10). Each case says what the report holds.
func redRunTable() []redRunCase {
	return []redRunCase{
		{"A change of docs only,", []string{
			"also of the rules files of a repository: no red run.",
			"A prompt or a template that the repository builds or ships is not docs, nor is another file that " +
				"its program reads.",
			"for example `docs only`.",
		}},
		{"A typo, a rewording with the same meaning, or a comment,", []string{
			"when it renames nothing and changes nothing of what the code or a member does, or of what a " +
				"check accepts: no red run.",
			"For this case, none of these is such a change: other words in a message that no program parses, " +
				"a file that a tool writes again, such as a golden file, and a test that holds the old words, or " +
				"a number from them, and gets the new ones.",
			"for example `same-meaning reword`.",
		}},
		{"A file that a tool makes from another part of the change or from the tests,", []string{
			"such as generated code, a golden file or a coverage baseline: no run of its own.",
			"for example `generated`.",
			"A golden file that is written again after the code is not the failing test of the change.",
			"A lock file that takes a new version is not this case.",
		}},
		{"A change of tests only,", []string{
			"the report quotes a run of each case that is new or checks something new, against code that the " +
				"case must reject (a mutant).",
			"for example `tests tidied`.",
			"It also gives the reason for each case that the change removes, turns off or makes accept more.",
			"A test that checks the repository itself, so the docs, the file names, the comments or the form " +
				"of the code, and not what the program does or ships, is not this case when it is new or what " +
				"it accepts changes.",
		}},
		{"A new version of a dependency or a tool to fix a fault that a check shows:", []string{
			"the report quotes that check, for example a vulnerability scan, before and after the change.",
		}},
		{"A change that no test can run,", []string{
			"and a change of behavior for which no test can fail on the old code,",
			"the report quotes a run that shows the old and the new behavior, or says why no run is possible, " +
				"and the lead approves it.",
			"the report also says why no test can fail. A test that is only hard to write makes neither kind.",
		}},
		{"A refactoring (the code changes, its behavior does not),", []string{
			"each other new version that changes no behavior and is not to fix a fault: a test covers it, " +
				"and the report quotes its passing run before and after the change.",
			"When no test covers it, add one before the change and see it pass.",
			"For code that nothing uses, that test covers the code around it: add no test for the removed code.",
		}},
		{"Each other change,", []string{
			"the test comes first, and no code of the change is written before its failing test.",
			"Change a test to expect the new behavior, or add one (for a prompt, a golden test or a text test).",
			"For a test that checks the repository itself, first add a case that it decides wrongly today; " +
				"for a new one, run it on a text that it must refuse.",
			"A test that does not compile is not the failing test: you can first add an empty declaration, " +
				"with no behavior, so that it compiles. The failing test is the run that fails on its result.",
			"Code written before its failing test, also to explore, is removed and written again.",
			"The report quotes the failing run and the passing run.",
		}},
	}
}

// redRunCases returns the marks of the cases of the red run rule.
func redRunCases() []string {
	cases := redRunTable()
	out := make([]string, 0, len(cases))
	for _, c := range cases {
		out = append(out, c.mark)
	}
	return out
}

// caseBody returns the text of case i of cases in text: from its mark to the
// mark of the next case. It fails the test when the next case is not after it.
func caseBody(t *testing.T, text string, cases []redRunCase, i int) string {
	t.Helper()
	_, body, _ := strings.Cut(text, cases[i].mark)
	if i+1 == len(cases) {
		return body
	}
	body, _, found := strings.Cut(body, cases[i+1].mark)
	if !found {
		t.Fatalf("the case %q is not before the case %q", cases[i].mark, cases[i+1].mark)
	}
	return body
}

// orderRules returns the marks of the order of the checks (A30), in steps 3
// and 4 of the coding workflow.
func orderRules() []string {
	return []string{
		"Run the linter of the repository and fix each issue.",
		"Then run `/simplify`, and apply its fixes.",
		"Only then run the full checks of the repository",
		"In a fix round, run `/simplify` on the diff of the fix only.",
		"A diff under 100 lines, or a diff with no code, is reviewed inline",
		"For a task with several commits, one run over the branch before you report is enough.",
		"An edit that the linter or `/simplify` asked for needs only a passing run of the full checks.",
	}
}

// step returns the text of step n of the first numbered list of text, from its
// number to the number of the next step.
func step(t *testing.T, text string, n int) string {
	t.Helper()
	start := strings.Index(text, strconv.Itoa(n)+". ")
	if start < 0 {
		t.Fatalf("no step %d in %q", n, text)
	}
	if end := strings.Index(text, strconv.Itoa(n+1)+". "); end > start {
		return text[start:end]
	}
	return text[start:]
}

// TestCodingWorkflowRedRun checks C10 and C11: step 1 includes the fragment of
// the red run rule, and the fragment has the eight cases in their order, once
// each, with what each one holds. Steps 1 and 2 ask for a run before the
// change only when the case does.
func TestCodingWorkflowRedRun(t *testing.T) {
	t.Parallel()
	coding := words(fragment(t, codingFragment))
	one := step(t, coding, 1)
	lead := "1. Follow the red run rule for the change, and give in your report what it asks for. " +
		"When it asks for a run before the change, do that run before you change the code, and quote the " +
		"command and its output. The rule: " + includeOf(redRunFragment)
	if !strings.HasPrefix(one, lead) {
		t.Errorf("step 1 is %q, want the start %q", one, lead)
	}
	two := "2. Make the change. When step 1 did a run, do it again after the change: a test or a check " +
		"must then pass."
	if got := strings.TrimSpace(step(t, coding, 2)); got != two {
		t.Errorf("step 2 is %q, want %q", got, two)
	}
	text := words(fragment(t, redRunFragment))
	intro := "Each part of a change gets one case: the first of these cases that fits it. " +
		"One commit can hold several parts, such as code and docs, or a prompt and its golden files. " +
		"The tests of a change of behavior, of a refactoring or of a rewording are part of that change. - "
	if !strings.HasPrefix(text, intro) {
		t.Errorf("the fragment starts %.300q, want %q", text, intro)
	}
	cases := redRunTable()
	compared := testutil.CountCases(t, 8)
	for i, c := range cases {
		t.Run(c.mark, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := strings.Count(text, c.mark); got != 1 {
				t.Fatalf("the fragment has %q %d times, want 1", c.mark, got)
			}
			if strings.Contains(coding, c.mark) {
				t.Errorf("the coding workflow states the case %q itself", c.mark)
			}
			body := caseBody(t, text, cases, i)
			for _, s := range c.holds {
				if !strings.Contains(body, s) {
					t.Errorf("the case %q lacks %q", c.mark, s)
				}
			}
		})
	}
}

// TestRedRunRuleInPrompts checks T-52: the merged prompt of each member that
// makes or ranks a change holds each case of the red run rule once.
func TestRedRunRuleInPrompts(t *testing.T) {
	t.Parallel()
	inCorePrompts(t, map[string]int{lead: 0, developer: 1, reviewer: 1, adversarial: 1}, redRunCases()...)
}

// inCorePrompts checks that the prompt of each of the 4 core members holds
// each text the number of times that want gives for the member.
func inCorePrompts(t *testing.T, want map[string]int, texts ...string) {
	t.Helper()
	prompts := corePrompts(t)
	compared := testutil.CountCases(t, 4)
	for name, n := range want {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			for _, s := range texts {
				if got := strings.Count(prompts[name], s); got != n {
					t.Errorf("prompt of %s has %q %d times, want %d", name, s, got, n)
				}
			}
		})
	}
}

// corePrompts returns the prompt of each of the 4 core members, with single
// spaces.
func corePrompts(t *testing.T) map[string]string {
	t.Helper()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	prompts := map[string]string{}
	for _, name := range coreMembers() {
		prompts[name] = words(personaPrompt(t, member(t, team, name)))
	}
	return prompts
}

// checkInOrder checks that text has each of the phrases, in their order, and that
// there are count phrases.
func checkInOrder(t *testing.T, text string, count int32, phrases []string) {
	t.Helper()
	compared := testutil.CountCases(t, count)
	last := -1
	for _, s := range phrases {
		compared()
		at := strings.Index(text, s)
		if at <= last {
			t.Errorf("%q is missing or out of order in %q", s, text)
		}
		last = max(last, at)
	}
}

// coreMembers are the members of the core default team.
func coreMembers() []string { return []string{lead, developer, reviewer, adversarial} }

// onceEach wants a text once in the prompt of each core member.
func onceEach() map[string]int {
	return map[string]int{lead: 1, developer: 1, reviewer: 1, adversarial: 1}
}

// TestCodingWorkflowCheckOrder checks A30 and T-37: steps 3 and 4 give the
// order of the checks: the linter, then simplify, then the full checks.
func TestCodingWorkflowCheckOrder(t *testing.T) {
	t.Parallel()
	text := words(fragment(t, codingFragment))
	three, four := step(t, text, 3), step(t, text, 4)
	both := three + " " + four
	rules := orderRules()
	checkInOrder(t, both, 3, rules[:3])
	compared := testutil.CountCases(t, 4)
	for _, s := range rules[3:] {
		t.Run(s, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := strings.Count(both, s); got != 1 {
				t.Errorf("steps 3 and 4 have %q %d times, want 1", s, got)
			}
		})
	}
}

// TestCodingRulesOnce checks A30: the prompt of the developer holds the text
// of each case of the red run rule and each rule of the order once, and the
// fragment of the definition of done names the rule and links steps 3 and 4.
func TestCodingRulesOnce(t *testing.T) {
	t.Parallel()
	prompt := fullPrompt(t, developer)
	rules := append(redRunCases(), orderRules()...)
	const wantRules = 15
	if len(rules) != wantRules {
		t.Fatalf("%d rules, want %d", len(rules), wantRules)
	}
	for _, r := range rules {
		if got := strings.Count(prompt, r); got != 1 {
			t.Errorf("developer prompt has %q %d times, want 1", r, got)
		}
	}
	done := words(fragment(t, doneFragment))
	for _, s := range []string{"the red run rule", "steps 3 and 4 of the coding workflow"} {
		if !strings.Contains(done, s) {
			t.Errorf("the definition of done lacks the link %q", s)
		}
	}
}

// roundRule is the member rule for the rounds of an output file (A32).
const roundRule = "Write each new round of your output file as a new level-2 section that starts with its own " +
	"field lines. Do not change an earlier round."

// TestRoundRuleOnce checks A32 and R3-1: the prompt of each of the 4 core
// members holds the round rule once, and the persona files of the reviewers do
// not state it.
func TestRoundRuleOnce(t *testing.T) {
	t.Parallel()
	inCorePrompts(t, onceEach(), roundRule)
	for _, file := range []string{"personas/reviewer.yaml", "personas/adversarial-reviewer.yaml"} {
		if strings.Contains(words(personaText(t, file)), "level-2 section") {
			t.Errorf("%s states the round rule", file)
		}
	}
}

// quotedRule is the member rule for quoted output in a task file.
const quotedRule = "Put quoted output, such as the output of a command, in a fenced block (indented in a " +
	"list item), so that no line of it is read as a field line or a heading line."

// TestQuotedOutputRuleOnce checks that the prompt of each of the 4 core members
// holds the rule for quoted output once.
func TestQuotedOutputRuleOnce(t *testing.T) {
	t.Parallel()
	inCorePrompts(t, onceEach(), quotedRule)
}

// The sentences of the rubric that rank the red run (C12).
const (
	rubricP1 = "Red run: the rule below gives each part of a change one case, and each case says what the " +
		"report holds. A change is P1 when its report lacks a run that its case asks for and gives no reason " +
		"that the case allows in its place, when code of a change whose case asks for a failing test was " +
		"written before that test, or when its case asks for the approval of the lead and it has none. " +
		"A commit with the test and without the code, at which the test fails, shows the failing run too."
	rubricP2 = "A change that lacks a reason line that its case asks for is P2."
)

// TestRubricRedRun checks C12: each of the two texts is once in the prompt
// of each reviewer, and in no other prompt; the rubric includes the rule and
// states no case of it itself.
func TestRubricRedRun(t *testing.T) {
	t.Parallel()
	inCorePrompts(t, map[string]int{lead: 0, developer: 0, reviewer: 1, adversarial: 1}, rubricP1, rubricP2)
	rubric := words(fragment(t, "fragments/review-rubric.md"))
	if !strings.Contains(rubric, includeOf(redRunFragment)) {
		t.Errorf("the rubric does not include the red run rule: %q", rubric)
	}
	for _, c := range redRunCases() {
		if strings.Contains(rubric, c) {
			t.Errorf("the rubric states the case %q", c)
		}
	}
}

// templatePath finds the names in {{team.task_templates_dir}}/<name>.md.
var templatePath = regexp.MustCompile(`\{\{team\.task_templates_dir\}\}/([a-z-]+)\.md`)

// TestPromptTemplateNamesExist checks C23: each template that a core persona,
// fragment or protocol names is a core template, and the core text names each
// template.
func TestPromptTemplateNamesExist(t *testing.T) {
	t.Parallel()
	// The design is the template of a team with an architect.
	names := append(templateNames(), "design")
	seen := map[string]bool{}
	files := 0
	for _, glob := range []string{"personas/*.yaml", "fragments/*.md", "protocols/*.md"} {
		paths, err := fs.Glob(corelib.FS, glob)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			b, err := fs.ReadFile(corelib.FS, p)
			if err != nil {
				t.Fatal(err)
			}
			files++
			for _, m := range templatePath.FindAllStringSubmatch(string(b), -1) {
				seen[m[1]] = true
				if !slices.Contains(names, m[1]) {
					t.Errorf("%s names the template %s, which the core lacks", p, m[1])
				}
			}
		}
	}
	const wantFiles = 29
	if files != wantFiles {
		t.Errorf("read %d files, want %d", files, wantFiles)
	}
	for _, name := range names {
		if !seen[name] {
			t.Errorf("no core persona, fragment or protocol names the template %s", name)
		}
	}
}
