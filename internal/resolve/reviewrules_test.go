// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	corelib "github.com/graphyard/agent-team/library"
)

// The texts that mark each review rule in a prompt. Each rule has one home
// in the core library, and a member that has the rule has its text once.
const (
	markRubric   = "**P0 Blocker.**"
	markScaffold = "Test scaffolding:"
	markQuality  = "Design quality. Keep the code base"
	markRounds   = "Review rounds:"
	markChecks   = "Attack checklist."
	markGate     = "verdict `merge` that names this commit"
)

// TestReviewRulesHaveOneHome checks that each core member that has a review
// rule has the text of the rule once, from its one fragment or persona, and
// that no other member has it.
func TestReviewRulesHaveOneHome(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	marks := []string{markRubric, markScaffold, markQuality, markRounds, markChecks, markGate}
	// The number of times that the prompt of each member has each mark, in
	// the order of marks.
	want := map[string][]int{
		lead:        {0, 0, 0, 0, 0, 1},
		developer:   {0, 0, 1, 0, 0, 0},
		reviewer:    {1, 1, 1, 1, 0, 0},
		adversarial: {1, 1, 1, 0, 1, 0},
	}
	compared := countCases(t, 4)
	for name, counts := range want {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			prompt := words(personaPrompt(t, member(t, team, name)))
			for i, mark := range marks {
				if got := strings.Count(prompt, mark); got != counts[i] {
					t.Errorf("prompt of %s has %q %d times, want %d", name, mark, got, counts[i])
				}
			}
		})
	}
}

// TestAdversarialReviewerRules checks the rules that make the verdict of the
// core adversarial reviewer one that a read alone cannot give.
func TestAdversarialReviewerRules(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	prompt := words(personaPrompt(t, member(t, team, adversarial)))
	contains := []string{
		"1. **Requirements.**", "2. **Facts.**", "3. **Compare.**", "4. **Judge.**", "5. **Findings.**",
		"6. **Verdict.**", "- **Code.**", "- **Tests.**", "- **Designs.**", "- **Docs.**",
		"Report at most five P2 findings in a verdict.", "Group the P2 findings of one cause in one finding.",
		"Do not write `merge` after a read alone.", "list it under \"Not checked\"",
		"Owner questions, Checked, Not checked, Verdict.",
		"`verdict-<n>-adversarial-reviewer.md`", "`probes-adversarial-reviewer/`",
		"names no requirement or fact",
		"Do not read them.", "Do not commit.", "`log.md`", "other notes of the lead", "earlier verdicts",
	}
	for _, s := range contains {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt of the adversarial reviewer has no %q", s)
		}
	}
	// The lead rule names the persona, so that a team without it keeps the
	// review as its only gate.
	leadPrompt := words(personaPrompt(t, member(t, team, lead)))
	for _, s := range []string{
		"If the team has a member on the `adversarial-reviewer` persona,",
		"land only after a verdict `merge` that names this commit.",
		"A team without such a member has the review as its only gate.",
	} {
		if !strings.Contains(leadPrompt, s) {
			t.Errorf("prompt of the lead has no %q", s)
		}
	}
}

// TestReviewerRoundsNeedNoLeadRule checks that the round 2 rule of the core
// reviewer does not depend on a list in its brief, which no core rule asks the
// lead to write, and that the rule of the tip and the scope of a round has one
// home, the review section of the git workflow.
func TestReviewerRoundsNeedNoLeadRule(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	prompt := words(personaPrompt(t, member(t, team, reviewer)))
	if strings.Contains(prompt, "your brief lists the open finding IDs") {
		t.Error("the round 2 rule of the reviewer depends on a list in its brief")
	}
	rule := "check the fix of each open finding of your earlier rounds, and of each ID that your brief lists"
	if !strings.Contains(prompt, rule) {
		t.Errorf("prompt of the reviewer has no %q", rule)
	}
	const tipRule = "full commit id of the tip that"
	if got := strings.Count(prompt, tipRule); got != 1 {
		t.Errorf("prompt of the reviewer has the tip rule %d times, want 1", got)
	}
}

// TestCorePromptsNeedNothingOfOthers checks that no core prompt names a file or
// a rule of another member that no core rule asks for: a findings register of
// the lead or a backlog of the repository.
func TestCorePromptsNeedNothingOfOthers(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	banned := []string{"`findings.md`", "backlog row"}
	compared := countCases(t, 4)
	for _, name := range []string{lead, developer, reviewer, adversarial} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			prompt := words(personaPrompt(t, member(t, team, name)))
			for _, b := range banned {
				if strings.Contains(prompt, b) {
					t.Errorf("prompt of %s names %q, which no core rule asks for", name, b)
				}
			}
		})
	}
}

// projectText matches text that belongs to the project layer of this
// repository, not to the core library: a register row (I-<n>), the word
// trial, and a path in .agent-team/.
var projectText = regexp.MustCompile(registerRef.String() + `|(?i:\btrial\b)|\.agent-team/`)

func TestProjectTextPattern(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text string
		want bool
	}{
		{"register row `I-89`", true},
		{"Trial, register row", true},
		{"a trial rule", true},
		{"see .agent-team/personas/lead-trial.yaml", true},
		{"AI-3 and I-x and a trialing run", false},
		{"the personas folder", false},
	}
	compared := countCases(t, 6)
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := projectText.MatchString(tt.text); got != tt.want {
				t.Errorf("projectText matches %q = %t, want %t", tt.text, got, tt.want)
			}
		})
	}
}

// TestCoreTextHasNoProjectText checks that no persona, fragment or team file
// of the core library names a register row, a trial or a file of the project
// layer, so that a user of agent-team does not read a rule of this repository.
func TestCoreTextHasNoProjectText(t *testing.T) {
	t.Parallel()
	// personas: adversarial-reviewer, base, claude, developer, lead and
	// reviewer. fragments: claude-coding, codegraph, design-quality,
	// git-workflow, operating-rules, review-rubric and work-folder. teams:
	// default.
	const wantFiles = 6 + 7 + 1
	checked := 0
	for _, pattern := range []string{personaGlob, fragmentGlob, teamGlob} {
		names, err := fs.Glob(corelib.FS, pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			b, err := fs.ReadFile(corelib.FS, name)
			if err != nil {
				t.Fatal(err)
			}
			checked++
			if loc := projectText.FindString(string(b)); loc != "" {
				t.Errorf("core file %s has the project text %q", name, loc)
			}
		}
	}
	if checked != wantFiles {
		t.Errorf("checked %d core files, want %d", checked, wantFiles)
	}
}
