// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// The folder of the template copies in the prompts of the tests: the session
// of vars() and the machine local.
const (
	templatesDir   = "/sessions/s1/machines/local/task-templates/"
	allowTaskCheck = "Bash(agent-team task check:*)"
)

// templateNames returns the names of the 9 core task file templates.
func templateNames() []string {
	return []string{
		"task-brief", "change-brief", "review-brief", "verdict-brief", "report", "review", "verdict", "status", "log",
	}
}

// fullPrompt returns the merged prompt of the member name of the core default
// team, with the adversarial reviewer, in one line of words.
func fullPrompt(t *testing.T, name string) string {
	t.Helper()
	return words(personaPrompt(t, member(t, build(t, newFixture(t, nil), defaultTeam, withAdversarial), name)))
}

// TestLeadPromptTemplates checks A14 and A25: the lead prompt names each of the
// 9 templates once, names the command, and has the rules for status.md and
// log.md.
func TestLeadPromptTemplates(t *testing.T) {
	t.Parallel()
	prompt := fullPrompt(t, lead)
	compared := testutil.CountCases(t, 9)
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
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	want := map[string]int{lead: 1, developer: 0, reviewer: 0, adversarial: 0}
	compared := testutil.CountCases(t, 4)
	for name, n := range want {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := 0
			m := member(t, team, name)
			for _, rule := range effective(t, sub(t, m.Persona, "tools")[keyAllow], m.Allow) {
				if rule == allowTaskCheck {
					got++
				}
			}
			if got != n {
				t.Errorf("%s has the rule %s %d times, want %d", name, allowTaskCheck, got, n)
			}
		})
	}
}

// TestLeadRoutesVerdicts checks A31: the lead prompt has one rule for each of
// the 9 values of VERDICT, with its next step.
func TestLeadRoutesVerdicts(t *testing.T) {
	t.Parallel()
	prompt := fullPrompt(t, lead)
	rows := []struct{ value, next string }{
		{"`done` (report)", "Compare the evidence of each `DONE WHEN` item"},
		{"`blocked` (report or review)", "Read `OPEN`"},
		{"`needs-decision` (report)", "Answer the question in the next round file"},
		{"`failed` (report)", "write a new round file that changes the approach or the scope"},
		{"`approve` (review)", "Rewrite `status.md`; go on to the landing check"},
		{"`approve-with-nits` (review)", "give each P2 finding to the user as a follow-up task"},
		{"`changes-requested` (review)", "Write a fix round file for the author of the change with the findings"},
		{"`merge` (verdict)", "The lead still lands only when the user asks"},
		{"`no merge` (verdict)", "ask for a new verdict from a new process"},
	}
	compared := testutil.CountCases(t, 9)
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
	if !strings.Contains(c10, "the red run rule") || !strings.Contains(c10, "the line with the reason") {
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
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	prompt := words(personaPrompt(t, member(t, team, developer)))
	last := -1
	for i, c := range doneChecks() {
		if got := strings.Count(prompt, c); got != 1 {
			t.Errorf("developer prompt has %q %d times, want 1", c, got)
		}
		at := strings.Index(prompt, c)
		if at <= last {
			t.Errorf("check %d is not after check %d", i+1, i)
		}
		last = at
	}
	for _, name := range []string{lead, reviewer, adversarial} {
		if strings.Contains(words(personaPrompt(t, member(t, team, name))), "## Definition of done") {
			t.Errorf("the prompt of %s has the definition of done", name)
		}
	}
	checkDoneFragment(t)
}

// redRunCases returns the marks of the four cases of the red run rule (A17).
func redRunCases() []string {
	return []string{
		"A change that a test covers:",
		"Each change of behavior that no test covers",
		"A change of docs only:",
		"A change that does not change behavior",
	}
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

// TestCodingWorkflowRedRun checks A17 and C33: step 1 includes the fragment of
// the red run rule, and the fragment has the four cases, once each. The text of
// steps 1 and 2 asks for a test only when the rule does.
func TestCodingWorkflowRedRun(t *testing.T) {
	t.Parallel()
	coding := words(fragment(t, codingFragment))
	one := step(t, coding, 1)
	lead := "1. Follow the red run rule for the change, and give in your report what it asks for. " +
		"When it asks for a test, do the red run before you change the code, and quote the test command " +
		"and its failing output. The rule: " + includeOf(redRunFragment)
	if !strings.HasPrefix(one, lead) {
		t.Errorf("step 1 is %q, want the start %q", one, lead)
	}
	two := "2. Make the change. When step 1 ran a test, the change must make it pass: run the test again."
	if got := strings.TrimSpace(step(t, coding, 2)); got != two {
		t.Errorf("step 2 is %q, want %q", got, two)
	}
	text := words(fragment(t, redRunFragment))
	compared := testutil.CountCases(t, 4)
	for _, c := range redRunCases() {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := strings.Count(text, c); got != 1 {
				t.Errorf("the fragment has %q %d times, want 1", c, got)
			}
			if strings.Contains(coding, c) {
				t.Errorf("the coding workflow states the case %q itself", c)
			}
		})
	}
	for _, s := range []string{
		"`docs only`", "`same-meaning reword`",
		"When no test can run the change",
		"the report quotes a run that shows the old and the new behavior, or says why no run is possible.",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("the fragment lacks %q", s)
		}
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
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	prompts := map[string]string{}
	for _, name := range coreMembers() {
		prompts[name] = words(personaPrompt(t, member(t, team, name)))
	}
	return prompts
}

// coreMembers are the members of the core default team with the adversarial
// reviewer.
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
	last := -1
	for _, s := range rules[:3] {
		at := strings.Index(both, s)
		if at < 0 || at <= last {
			t.Errorf("%q is missing or out of order in steps 3 and 4: %q", s, both)
		}
		last = at
	}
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
	const wantRules = 11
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

// The two sentences of the rubric that rank the red run (A16).
const (
	rubricP1 = "a change that needs a red run by the rule below is P1 when its report has no run " +
		"and no reason that the rule allows."
	rubricP2 = "A change that needs none by that rule, and has no line in the report with its reason, is P2."
)

// TestRubricRedRun checks A16: each of the two sentences is once in the prompt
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
				if !slices.Contains(templateNames(), m[1]) {
					t.Errorf("%s names the template %s, which the core lacks", p, m[1])
				}
			}
		}
	}
	const wantFiles = 19
	if files != wantFiles {
		t.Errorf("read %d files, want %d", files, wantFiles)
	}
	for _, name := range templateNames() {
		if !seen[name] {
			t.Errorf("no core persona, fragment or protocol names the template %s", name)
		}
	}
}
