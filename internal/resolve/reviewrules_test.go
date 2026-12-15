// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	corelib "github.com/graphyard/agent-team/library"
)

// The texts that mark each review rule in a prompt. Each rule has one home
// in the core library, and a member that has the rule has its text once. The
// review round protocol and the verdict gate are not in the core: markRounds
// and markGate count 0 everywhere.
const (
	markRubric   = "**P0 Blocker.**"
	markScaffold = "Test scaffolding:"
	markQuality  = "Design quality. Keep the code base"
	markRounds   = "Review rounds:"
	markChecks   = "Attack checklist."
	markGate     = "verdict `merge` that names this commit"
	markTip      = "full commit id of the tip that"
)

// TestReviewRulesHaveOneHome checks that each core member that has a review
// rule has the text of the rule once, from its one fragment or persona, and
// that no other member has it. The adversarial reviewer is a member of the
// team here, because the core default team has none.
func TestReviewRulesHaveOneHome(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	marks := []string{markRubric, markScaffold, markQuality, markRounds, markChecks, markGate, markTip}
	// The number of times that the prompt of each member has each mark, in
	// the order of marks.
	want := map[string][]int{
		lead:        {0, 0, 0, 0, 0, 0, 1},
		developer:   {0, 0, 1, 0, 0, 0, 1},
		reviewer:    {1, 1, 1, 0, 0, 0, 1},
		adversarial: {1, 1, 1, 0, 1, 0, 1},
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

// TestDefaultTeamHasNoVerdictGate checks that the core default team has no
// adversarial reviewer and that the core lead has no verdict gate: the
// persona is in the library for a team that has its own lead rules.
func TestDefaultTeamHasNoVerdictGate(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	names := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		names = append(names, m.Name)
	}
	if want := []string{developer, lead, reviewer}; !slices.Equal(names, want) {
		t.Errorf("members of the core default team = %v, want %v", names, want)
	}
	prompt := words(personaPrompt(t, member(t, team, lead)))
	// The hand-offs and the work folder name the verdict file, because the
	// persona is in the library. Only the gate rule of the lead is banned
	// (markGate counts the rest in TestReviewRulesHaveOneHome).
	for _, s := range []string{"`adversarial-reviewer` persona", "A team without such a member"} {
		if strings.Contains(prompt, s) {
			t.Errorf("prompt of the core lead has %q, which only a team with its own lead rules reads", s)
		}
	}
}

// TestAdversarialReviewerRules checks the rules that make the verdict of the
// core adversarial reviewer one that a read alone cannot give.
func TestAdversarialReviewerRules(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	prompt := words(personaPrompt(t, member(t, team, adversarial)))
	contains := []string{
		"1. **Requirements.**", "2. **Facts.**", "3. **Compare.**", "4. **Judge.**", "5. **Findings.**",
		"6. **Verdict.**", "- **Code.**", "- **Tests.**", "- **Designs.**", "- **Docs.**",
		"Report at most five P2 findings in a verdict.", "Group the P2 findings of one cause in one finding.",
		"Do not write `merge` after a read alone.", "list it under \"Not checked\"",
		"Owner questions, Checked, Not checked, Verdict.",
		"`verdict-<n>-adversarial-reviewer.md`", "`probes-adversarial-reviewer/`",
		"names no requirement or fact",
		"write `no merge`, and under \"Not checked\" name the probe that you need",
		"Do not read them.", "Do not commit.", "`log.md`", "other notes of the lead", "earlier verdicts",
		// The persona judges from the files alone, with no restart of its process.
		"Judge each verdict from the files alone. Do not use an earlier verdict, also one in your own context.",
		// The brief items that the persona reads, and what it does when one is missing.
		"Your brief names the worktree, the commits, the design pages, the plan, " +
			"the design records (for example ADRs), the decisions of the owner and the verdict number `<n>`.",
		"If it does not give an item, write \"not given\" for it under \"Not checked\" in the verdict",
	}
	for _, s := range contains {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt of the adversarial reviewer has no %q", s)
		}
	}
}

// TestCorePromptsNeedNothingOfOthers checks that no core prompt names a file or
// a rule of another member that no core rule asks for (a findings register of
// the lead, a backlog of the repository), or a convention of one project (the
// Go standard library, the package map, the ADRs), or a gate without a rank
// ("open defect": the gate is "open P0 or P1 finding"). The core serves any
// project, and a rule may name such a convention only as an example.
func TestCorePromptsNeedNothingOfOthers(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	banned := []string{
		"`findings.md`", "backlog row", "open defect", "ask for what you need",
		"the Go standard library", "the package map", "the ADRs", "no ADR",
	}
	compared := countCases(t, 4)
	for _, name := range []string{lead, developer, reviewer, adversarial} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			prompt := words(personaPrompt(t, member(t, team, name)))
			for _, b := range banned {
				if strings.Contains(prompt, b) {
					t.Errorf("prompt of %s names %q, which no core rule makes or only this project has", name, b)
				}
			}
		})
	}
}

// TestReviewRulePairs checks each pair of a reader and a writer in the core
// prompts. A rule of one member reads a file, a state or a word that a rule
// of another member makes, and both phrases must be in the prompt of their
// member. The test pins the pairs that the audit of this change found. It
// does not find a new pair.
func TestReviewRulePairs(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	tests := []struct {
		what, reader, read, writer, write string
	}{
		{
			"open P0 or P1 finding", lead, "no review may have an open P0 or P1 finding",
			reviewer, "Only P0 and P1 findings stop the merge.",
		},
		{
			"open P2 finding", lead, "each open P2 finding as a proposed follow-up task",
			reviewer, "Give a proposed follow-up task.",
		},
		{
			"commit of a review", lead, "must name this commit as reviewed",
			reviewer, "with the full commit id of the tip that it reviewed",
		},
		{
			"review file", lead, "`review-<member>.md`, has an open P0 or P1 finding",
			reviewer, "Write your findings in `review-reviewer.md`",
		},
		{
			"owner question", lead, "each owner question of a review",
			reviewer, "is a question for the owner, not a finding",
		},
		{
			"brief of a review", lead, "send a brief for such a review first",
			reviewer, "Read your brief, `brief-<member>.md`",
		},
		{
			"brief of a fix", lead, "write a new brief",
			developer, "Read your brief, `brief-<member>.md`",
		},
		{
			"commit of a developer", lead, "tell it to commit its work on `task/<task id>`",
			developer, "Each brief for such a member says so",
		},
	}
	compared := countCases(t, 8)
	for _, tt := range tests {
		t.Run(tt.what, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := words(personaPrompt(t, member(t, team, tt.reader))); !strings.Contains(got, tt.read) {
				t.Errorf("prompt of %s has no %q, which it reads from %s", tt.reader, tt.read, tt.writer)
			}
			if got := words(personaPrompt(t, member(t, team, tt.writer))); !strings.Contains(got, tt.write) {
				t.Errorf("prompt of %s has no %q, which %s reads", tt.writer, tt.write, tt.reader)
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
