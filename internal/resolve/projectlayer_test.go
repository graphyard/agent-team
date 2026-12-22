// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// projectTeam is the team file of the project layer of this repository.
const projectTeam = "teams/default.yaml"

// The persona files of the project layer that patch a member, and the name of
// the second developer.
const (
	leadTrialFile = "personas/lead-trial.yaml"
	developerFile = "personas/developer-done.yaml"
	stewardFile   = "personas/process-steward.yaml"
	reviewerFile  = "personas/reviewer-trial.yaml"
	developer2    = "developer-2"
)

// buildProjectLayer builds the core default team with the project layer of this
// repository, whose team file patches it. It returns the files of the layer too.
func buildProjectLayer(t *testing.T) (map[string]string, *resolve.Team) {
	t.Helper()

	files := layerFiles(t)

	team, err := os.ReadFile(filepath.Join(layerDir(), projectTeam))
	if err != nil {
		t.Fatal(err)
	}

	files[projectTeam] = string(team)

	return files, build(t, newFixture(t, files), defaultTeam, "")
}

// TestTrialRulesNameHeadings checks that each section that the trial rules of
// the lead name by its heading is in the prompt of the lead of this repository.
func TestTrialRulesNameHeadings(t *testing.T) {
	t.Parallel()

	files, team := buildProjectLayer(t)
	trial := words(files[leadTrialFile])
	prompt := member(t, team, lead).Prompt
	compared := testutil.CountCases(t, 3)

	for _, name := range []string{"Briefs and reports", "Review round", "Push and merge"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if !strings.Contains(trial, `"`+name+`"`) {
				t.Errorf("the trial rules of the lead do not name %q", name)
			}

			if got := strings.Count(prompt, "\n### "+name+"\n"); got != 1 {
				t.Errorf("the prompt of the lead has the heading %q %d times, want 1", name, got)
			}
		})
	}
}

// TestTrialRulesNameCoreSections checks that each phrase of the trial rules of
// the lead that names steps of a core section or of the process page is there
// as often as it should be, and that each step number that it names is the step
// that it means (TestTrialRulesNameHeadings checks the headings that they name).
func TestTrialRulesNameCoreSections(t *testing.T) {
	t.Parallel()

	files, team := buildProjectLayer(t)
	trial := words(files[leadTrialFile])
	named := namedStepRules(t, member(t, team, lead).Prompt)

	// A step number that no phrase of named holds is one that nothing checks.
	const wantNamed = 5
	if got := regexp.MustCompile(`(?i)\bsteps? \d`).FindAllString(trial, -1); len(got) != wantNamed {
		t.Errorf("the trial rules of the lead name steps %d times (%q), want %d", len(got), got, wantNamed)
	}

	comparedSteps := testutil.CountCases(t, 5)
	comparedPhrases := testutil.CountCases(t, 4)

	for _, r := range named {
		t.Run(r.phrase+"/times", func(t *testing.T) {
			t.Parallel()
			defer comparedPhrases()

			if got := strings.Count(trial, r.phrase); got != r.times {
				t.Errorf("the trial rules of the lead have %q %d times, want %d", r.phrase, got, r.times)
			}
		})

		for n, has := range r.steps {
			t.Run(r.phrase+"/"+strconv.Itoa(n), func(t *testing.T) {
				t.Parallel()
				defer comparedSteps()

				if got := words(step(t, r.list, n)); !strings.Contains(got, has) {
					t.Errorf("step %d is %q, want the words %q", n, got, has)
				}
			})
		}
	}
}

// namedStepRule is a phrase of the trial rules of the lead that names steps of
// another text.
type namedStepRule struct {
	phrase string         // words of the trial rules that name steps
	times  int            // how often the trial rules have the phrase
	list   string         // the text whose numbered list has the steps
	steps  map[int]string // each step number and words of that step
}

// namedStepRules returns the phrases of the trial rules of the lead that name
// steps, with the steps that they mean in prompt, the prompt of the lead, and in
// the process page.
func namedStepRules(t *testing.T, prompt string) []namedStepRule {
	t.Helper()

	// after returns the text of the prompt after mark, which holds a list.
	after := func(mark string) string {
		_, list, _ := strings.Cut(prompt, mark)
		return list
	}

	return []namedStepRule{
		{
			"win over steps 3 and 4 above", 1, after("Do these steps for each task:"),
			map[int]string{3: "Check the output files of the members", 4: "Land the work only when the user asks."},
		},
		{
			"cleanup step 5", 2, after("\n### Cleanup\n"),
			map[int]string{5: "run `rm -f` on each file"},
		},
		{
			`step 2 of "Push and merge"`, 1, after("\n### Push and merge\n"),
			map[int]string{2: "`git push <remote> task/<task id>:<default branch>`"},
		},
		{
			"section 8.2 step 4 of `docs/80-development/50-process-feedback.md`", 1,
			designSection(t, "docs/80-development/50-process-feedback.md", "\n### 8.2 ", "\n### 8.3 "),
			map[int]string{4: "The steward adds a backlog row"},
		},
	}
}

// personalSettings is the rule of fragments/personal-settings.md.
const personalSettings = "Before the steps of a probe that changes the personal settings of the user, " +
	"write a warning: each running session that reads these settings sees the change. " +
	"Name these sessions, and ask the user to close them first. Say how the settings come back."

// The rules that each member of the team has. The fragment control-runs.md has
// the first two. The third is in probe-environment.md, which the persona files
// of the developers and of the reviewers include.
const (
	triedOn = "Tried on (trial `L-20261219-29bbac`): before a design rule, a ruling or an owner option " +
		"that has cases goes out, its writer runs it on real input and adds one line, " +
		"`Tried on: <input, command, result>`. The line says which files or cases the writer used, " +
		"the exact command or reader that it ran on them, and what came out."
	loadAndCount = "Trial `L-20261221-f6fb41`: write the load (`/proc/loadavg`) next to each timing that you report. " +
		"Trial `L-20261221-edd576`: run the tests of `internal/tools` with `-count=1`, " +
		"so that the Go test cache cannot give an old result."
	probeRules = "Trial `L-20261221-c9bf40`: a probe never writes the session environment to a file. " +
		"Use `env -i`, or name the variables. " +
		"Trial `L-20261221-200dfb`: run a generated script only from a scratch folder, " +
		"never with a task worktree as the current folder."
)

// projectMarks returns, for each member, the words that its prompt has one
// time each.
func projectMarks() map[string][]string {
	// shared are the marks that each member that has a project prompt has.
	shared := []string{personalSettings, triedOn, loadAndCount}
	developerMarks := slices.Concat([]string{
		"10. **Red run.**", "- Check 5, docs agree. Lesson `I-98`:", "- Check 6, same kind. Trial `I-100`:",
		"`sh scripts/same-kind.sh '<pattern>'`",
		"- Check 7, checks and simplify. The linter is `make lint` and the full checks are `make check`.",
		"`sh scripts/check-messages.sh <remote>/<default branch>`",
		probeRules,
	}, shared)

	return map[string][]string{
		developer:  developerMarks,
		developer2: developerMarks,
		reviewer: slices.Concat([]string{
			"Write each new round of your output file as a new level-2 section",
			"Review rounds: give each finding the ID",
			probeRules,
		}, shared),
		adversarial: slices.Concat([]string{probeRules}, shared),
		lead:        slices.Concat(leadMarks(), shared),
		stewardName: stewardMarks(),
	}
}

// rule26 is the whole of rule 26 of the lead. It names item d of rule 13 as the
// one home of the steps of the commit check, and links to section 6.3 of the
// process page for the reason, so it copies none of them.
// TestLeadRule26IsItsMark compares the rule with this text for equality.
const rule26 = "26. Lint of a steward tip (trial `I-55`). When the process steward reports a commit that changes " +
	"a Markdown file outside `.agent-team/feedback/lessons/`, run the commit check of item d of rule 13 " +
	"on that tip before you write the next brief. That check runs `make mdlint` in a fresh checkout " +
	"of the commit, never in the task worktree. " +
	"Run the check only after item a of rule 13 is true for that commit. " +
	"The reason is in section 6.3 of `docs/80-development/50-process-feedback.md`."

// leadMarks returns the marks of the lead.
func leadMarks() []string {
	return []string{
		"23. Dependents of a brief", "`agent-team explain --member <member>`",
		"passes the \"General core\" check",
		// Rules 25 and 26.
		"25. Cost and timing of a brief (trial `L-20261221-5b1b61`). A brief that adds a generated test, " +
			"a mutant run or a probe over many cases has a `DONE WHEN` item for its run time and its CPU time " +
			"at a load below 20, with one process for all cases.",
		rule26,
		// Items b and f of rule 13.
		"b. Each change matches an item that the user approved, or is a record of the steward " +
			"that section 9 of `docs/80-development/50-process-feedback.md` lists, " +
			"or is the text of the hand-off that you gave (rule 14).",
		"f. For a branch of the steward, item 6 of section 9 of " +
			"`docs/80-development/50-process-feedback.md` holds.",
		// Rules 14, 16, 17 and 24.
		"At the end of a run, give the text of the new hand-off to the writer of the branch, " +
			"who commits it one time",
		"Log each question that you bring to the user on a line of its own, with its time and the stage",
		"these kinds, of their measures and of the exceptions.",
		"Section 6.1 of `docs/80-development/50-process-feedback.md` says when a step is due " +
			"and how you start it. " +
			"After each landing, write in `log.md` how many tasks landed since the last step. " +
			"When the steward asks for the correct tag of a process note, ask the member that wrote the note. " +
			"After a step that changes a prompt, ask the user to restart the team between two tasks.",
		// Rules 1 to 12, 15 and 18 to 22.
		"1. Keep `findings.md` in the task folder: one row per finding, never deleted.",
		"Only a reviewer verifies. Only the user defers or waives. You record each change.",
		"Each fix brief and each later review brief names the open IDs.",
		"4. Review rounds: their limit is in \"Review round\" above.",
		"Do not give it a review, `findings.md`, `log.md` or your conclusions.",
		"At most 2 whole-branch verdicts, unless the user allows more.",
		"Land only after a `merge` verdict whose scope is the whole task branch",
		"Then run `cmp` on each listed file and its copy, and write the result in `log.md`.",
		"Do not wait for a review to find them.",
		"Each fix brief says: fix the finding and every case of the same kind in code, comments, docs and tests",
		"the fix brief tells the developer to apply it as written.",
		"rank later findings about tests or docs only as P2",
		"state the cost: the new criteria, a new design or ADR, and the new code and tests.",
		"Offer only the options that they allow, or name the conflict in the option.",
		"and then `make tools`, each as a tool call of its own.",
		"push from the task worktree, not from the main checkout",
		"You are the one writer of rows in `docs/80-development/40-backlog.md`.",
		"Do not backport any of the trial mechanism to the core.",
	}
}

// stewardMarks returns the marks of the process steward.
func stewardMarks() []string {
	return []string{
		// The text before the steps.
		"In a short improve step after every two or three landed tasks, you collect the feedback",
		"names the tasks of the step, in the order of their landings",
		"unless your brief names the file (section 6.2 of " +
			"`docs/80-development/50-process-feedback.md`).",
		"Section 8 of `docs/80-development/50-process-feedback.md` is the one home of the format, " +
			"the status values and each counting rule: notes, tally, merges and expiry. " +
			"Read it before you count.",
		// Steps 1 to 8.
		"5. Commit the lesson files. They are records, so they need no approval.",
		"Then read `log.md` for slips and lesson IDs that no process note names.",
		"Count each note and each slip as section 8 says. " +
			"If a lesson covers a note with the tag `new`, ask the lead for the correct tags, " +
			"in one message for all such notes. This step is your brief to send it.",
		"Put a single note in the list of your report, which takes over the list of the last report. " +
			"For a second note of the same mistake, make a new lesson file with the status `proposed`.",
		"Quote the archive only for a trial that the task used. Then look for the lessons and single notes " +
			"that expire, and for the `planned` lessons whose row or task closed.",
		"write a recommendation in its `Measure` line: " +
			"backport, adopt for the project only, continue the trial, or retire.",
		"with the parts that section 6.2 names. " +
			"One part is the table of what waits for each task or backlog row. Another part is the batch " +
			"for the user, as section 8.3 says: at most 5 new changes, grouped by theme, " +
			"in dialogs of at most 4 questions.",
		"- a backport: add a row to `docs/80-development/40-backlog.md` and set the lesson to " +
			"`core candidate`; - another change that waits for a task: add a row there, " +
			"or use one that exists, and set the lesson to `planned`;",
		"8. Tell the lead, in the message with the path of your report, that the branch is ready for its check. " +
			"Section 9 of `docs/80-development/50-process-feedback.md` says which check it gets.",
		// The text after the steps.
		"no `Status` or `Home` of a lesson, except for a retired lesson whose mistake comes back (section 8).",
		"often a project file cannot fix it. The lesson is `planned`.",
	}
}

// TestProjectPatchesBuild checks A22: the project layer of this repository
// (its personas, fragments and team) builds on the core library, the developer
// has the core definition of done once and only the project parts of it in its
// patch, the reviewer has the round rule of the core once and its own finding
// IDs, and the lead has the guidance for DEPENDENTS. The other marks pin the
// words of the project rules that say what a member does.
func TestProjectPatchesBuild(t *testing.T) {
	t.Parallel()

	_, built := buildProjectLayer(t)

	const wantMembers = 6
	if len(built.Members) != wantMembers {
		t.Fatalf("the team has %d members, want %d", len(built.Members), wantMembers)
	}

	marks := projectMarks()
	compared := testutil.CountCases(t, wantMembers)
	// Each mark counts, so a member name with no match cannot hide its marks.
	comparedMarks := testutil.CountCases(t, 77)

	for _, m := range built.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			prompt := words(m.Prompt)
			if strings.Contains(prompt, "{{") {
				t.Errorf("the prompt of %s has an unexpanded variable", m.Name)
			}

			for _, s := range marks[m.Name] {
				if got := strings.Count(prompt, s); got != 1 {
					t.Errorf("the prompt of %s has %q %d times, want 1", m.Name, s, got)
				}

				comparedMarks()
			}
		})
	}

	if strings.Contains(words(member(t, built, developer).Prompt), "Definition of done (trial)") {
		t.Error("the developer prompt has the trial text of the definition of done")
	}
}

// numberedRules returns the text of each numbered rule, step or check at the top
// level of the prompt of a persona file, with each run of white space as one
// space. A top level item starts in the first column of the prompt with `<n>. `
// or `- Check <n>, `. It goes on until the next line that is not blank and not
// indented. So a numbered list inside a rule is part of that rule, and text with
// no number is no rule.
func numberedRules(t *testing.T, persona string) []string {
	t.Helper()

	// ruleStart is the first line of a top level rule, step or check.
	ruleStart := regexp.MustCompile(`^(?:\d+\.|- Check \d+,) `)

	var (
		rules []string
		item  string // the lines of the rule that is open, or "" when none is
	)

	flush := func() {
		if item != "" {
			rules = append(rules, words(item))
			item = ""
		}
	}

	for line := range strings.Lines(parsePersona(t, []byte(persona)).Prompt) {
		switch {
		case ruleStart.MatchString(line):
			flush()

			item = line
		case item != "" && (strings.HasPrefix(line, " ") || strings.TrimSpace(line) == ""):
			item += line
		default:
			flush()
		}
	}

	flush()

	return rules
}

func TestNumberedRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, persona string
		want          []string
	}{
		{
			"rules, a check, a nested list and a paragraph",
			"patches: core:personas/lead\nprompt: |\n" +
				"  Intro words.\n\n" +
				"  1. First rule\n     goes on here.\n     Nested:\n        1. a nested step\n" +
				"  2. Second rule.\n\n" +
				"  - Check 5, docs agree. A check.\n    More of the check.\n" +
				"  - Plain bullet.\n\n" +
				"  {{include \"fragments/x.md\"}}\n\n" +
				"  3. Third rule after a paragraph.\n",
			[]string{
				"1. First rule goes on here. Nested: 1. a nested step",
				"2. Second rule.",
				"- Check 5, docs agree. A check. More of the check.",
				"3. Third rule after a paragraph.",
			},
		},
		{"a numbered line with more indent", "prompt: |\n  Intro.\n    1. Too deep.\n", nil},
		{"a number with no dot", "prompt: |\n  1 Not a rule.\n  A. Not a rule.\n", nil},
		{"no prompt", "patches: core:personas/lead\n", nil},
		{
			"a paragraph break inside a rule",
			"prompt: |\n  1. A rule\n\n     with a second paragraph.\n\n  Text of no rule.\n",
			[]string{"1. A rule with a second paragraph."},
		},
	}

	compared := testutil.CountCases(t, 5)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if got := numberedRules(t, tt.persona); !slices.Equal(got, tt.want) {
				t.Errorf("numberedRules = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestProjectRulesHaveMarks checks that each numbered rule, step or check of a
// persona file of the project layer has a mark in projectMarks(), for each
// member that has the file (owner decision O4, 2026-12-20). Text with no number,
// such as a fragment, is not covered.
func TestProjectRulesHaveMarks(t *testing.T) {
	t.Parallel()

	// members are the members whose prompt has each persona file.
	members := map[string][]string{
		leadTrialFile:    {lead},
		developerFile:    {developer, developer2},
		stewardFile:      {stewardName},
		reviewerFile:     {reviewer},
		adversarialTrial: {adversarial},
	}

	check := ruleProblems(t, layerFiles(t), members, projectMarks())
	for _, p := range check.problems {
		t.Error(p)
	}

	// The lead has 26 rules, the process steward 8 steps and the developer 4 checks.
	const want = 38
	if check.rules != want {
		t.Errorf("compared %d numbered rules, want %d", check.rules, want)
	}
}

// ruleCheck is the result of ruleProblems.
type ruleCheck struct {
	problems []string // each rule or file that fails the check
	rules    int      // the number of numbered rules that it compared
}

// ruleProblems returns a problem for each numbered rule of a persona file in
// files that has no mark in marks for a member in members[file], and for each
// persona file with numbered rules and no member. A file outside personas/ is
// not a persona file.
func ruleProblems(t *testing.T, files map[string]string, members, marks map[string][]string) ruleCheck {
	t.Helper()

	var check ruleCheck

	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !strings.HasPrefix(name, "personas/") {
			continue
		}

		found := numberedRules(t, files[name])
		if len(found) > 0 && len(members[name]) == 0 {
			check.problems = append(check.problems,
				fmt.Sprintf("%s has %d numbered rules and no member", name, len(found)))
		}

		for _, rule := range found {
			for _, who := range members[name] {
				if !hasMark(marks[who], rule) {
					check.problems = append(check.problems,
						fmt.Sprintf("%s: no mark of %s in the rule %q", name, who, rule[:min(len(rule), 60)]))
				}
			}

			check.rules++
		}
	}

	return check
}

// hasMark reports whether a mark is in rule.
func hasMark(marks []string, rule string) bool {
	return slices.ContainsFunc(marks, func(mark string) bool { return strings.Contains(rule, mark) })
}

func TestRuleProblems(t *testing.T) {
	t.Parallel()

	const (
		first   = "First rule"
		two     = "prompt: |\n  1. First rule.\n  2. Second rule.\n"
		persona = "personas/a.yaml"
	)

	tests := []struct {
		name         string
		files        map[string]string
		members      map[string][]string
		marks        map[string][]string
		wantProblems []string
		wantRules    int
	}{
		{
			"each rule has a mark",
			map[string]string{persona: two},
			map[string][]string{persona: {"m"}},
			map[string][]string{"m": {"1. First", "Second rule"}},
			nil, 2,
		},
		{
			"a rule with no mark",
			map[string]string{persona: two},
			map[string][]string{persona: {"m"}},
			map[string][]string{"m": {first}},
			[]string{"personas/a.yaml: no mark of m in the rule \"2. Second rule.\""},
			2,
		},
		{
			"a mark of another member",
			map[string]string{persona: two},
			map[string][]string{persona: {"m", "n"}},
			map[string][]string{"m": {first, "Second rule"}, "n": {first}},
			[]string{"personas/a.yaml: no mark of n in the rule \"2. Second rule.\""},
			2,
		},
		{
			"a rule and no member",
			map[string]string{persona: two},
			nil, nil,
			[]string{"personas/a.yaml has 2 numbered rules and no member"},
			2,
		},
		{
			"numbered text outside personas",
			map[string]string{"fragments/a.md": "prompt: |\n  1. Not a rule of a persona.\n"},
			nil, nil, nil, 0,
		},
		{"a persona with no numbered rule", map[string]string{persona: "prompt: |\n  Words.\n"}, nil, nil, nil, 0},
	}

	compared := testutil.CountCases(t, 6)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			got := ruleProblems(t, tt.files, tt.members, tt.marks)
			if got.rules != tt.wantRules {
				t.Errorf("compared %d rules, want %d", got.rules, tt.wantRules)
			}

			if !slices.Equal(got.problems, tt.wantProblems) {
				t.Errorf("problems = %q, want %q", got.problems, tt.wantProblems)
			}
		})
	}
}

// TestProjectRuleHomes checks that each rule of the project layer that two kinds
// of member share has one home. The two probe rules are in the fragment
// probe-environment.md and in no other file, and the persona files of the
// developers and of the reviewers include that fragment and no other persona
// file does. So the developers get no text of `I-89`, and the lead gets no probe
// rule. Each rule ID, each persona file and each developer is one parallel
// subtest, and the test counts the cases that it compared.
func TestProjectRuleHomes(t *testing.T) {
	t.Parallel()

	files, _ := buildProjectLayer(t)

	const home = "fragments/probe-environment.md"
	if got := words(files[home]); got != probeRules {
		t.Errorf("%s = %q, want %q", home, got, probeRules)
	}

	// 2 rule IDs and 5 persona files.
	compared := testutil.CountCases(t, 7)

	for _, id := range []string{"L-20261221-c9bf40", "L-20261221-200dfb"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			defer compared()

			var in []string
			for name, text := range files {
				if strings.Contains(text, id) {
					in = append(in, name)
				}
			}

			if !slices.Equal(in, []string{home}) {
				t.Errorf("%s is in %q, want only %q", id, in, home)
			}
		})
	}

	include := includeOf(home)
	for name, want := range map[string]int{
		developerFile:    1,
		reviewerFile:     1,
		adversarialTrial: 1,
		leadTrialFile:    0,
		stewardFile:      0,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if got := strings.Count(files[name], include); got != want {
				t.Errorf("%s has %q %d times, want %d", name, include, got, want)
			}
		})
	}
}

// TestDevelopersHaveNoI89 checks that the prompts of the developers have no text
// of the rule `I-89`, which is in probes-no-cleanup.md for the reviewers.
func TestDevelopersHaveNoI89(t *testing.T) {
	t.Parallel()

	_, built := buildProjectLayer(t)

	// i89 is the first words of the rule of probes-no-cleanup.md.
	const i89 = "Probes (trial `I-89`)"

	compared := testutil.CountCases(t, 2)

	for _, name := range []string{developer, developer2} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if strings.Contains(words(member(t, built, name).Prompt), i89) {
				t.Errorf("the prompt of %s has the text of I-89", name)
			}
		})
	}
}

// TestLeadRule26IsItsMark checks that rule 26 of the lead is the text of rule26
// and nothing more. A mark only has to be in a rule, so this check is the one
// that fails when text, such as a copy of the reason of section 6.3 of the
// process page, is added at the end of the rule.
func TestLeadRule26IsItsMark(t *testing.T) {
	t.Parallel()

	var found []string
	for _, rule := range numberedRules(t, layerFiles(t)[leadTrialFile]) {
		if strings.HasPrefix(rule, "26. ") {
			found = append(found, rule)
		}
	}

	if !slices.Equal(found, []string{rule26}) {
		t.Errorf("rule 26 of %s = %q, want %q", leadTrialFile, found, rule26)
	}
}
