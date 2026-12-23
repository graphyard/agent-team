// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The texts that mark each review rule in a prompt. Each rule has one home
// in the core library, and a member that has the rule has its text once. The
// rule that each round of an output file is a new section is core text of the
// role member of the protocol brief-report (TestRoundRuleOnce).
const (
	markRubric   = "**P0 Blocker.**"
	markScaffold = "Test scaffolding:"
	markQuality  = "Design quality. Keep the code base"
	markRounds   = "check each finding that your brief gives in `OPEN FINDINGS`"
	markChecks   = "Attack checklist."
	markGate     = "a landing needs a `merge` verdict"
	markTip      = "full commit id of the tip that"
)

// TestReviewRulesHaveOneHome checks that each core member that has a review
// rule has the text of the rule once, from its one home, and that no other
// member has it.
func TestReviewRulesHaveOneHome(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	marks := []string{markRubric, markScaffold, markQuality, markRounds, markChecks, markGate, markTip}
	// The number of times that the prompt of each member has each mark, in
	// the order of marks.
	want := map[string][]int{
		lead:        {0, 0, 0, 0, 0, 1, 0},
		developer:   {0, 0, 1, 0, 0, 0, 0},
		reviewer:    {1, 1, 1, 1, 0, 0, 1},
		adversarial: {1, 1, 1, 0, 1, 0, 0},
	}
	compared := testutil.CountCases(t, 4)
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
		"Write each field line and each section of the verdict template, in its order.",
		"`outputs/verdict-<n>-adversarial-reviewer.md`", "`outputs/probes-adversarial-reviewer/`",
		"names no requirement or fact",
		"write `no merge`, and under \"Not checked\" name the probe that you need",
		"Do not read them.", "Do not commit.", "`log.md`", "other notes of the lead", "earlier verdicts, `findings.md`",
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
// a rule of another member that no core rule asks for (a backlog of the
// repository), or a gate without a rank ("open defect": the gate is "open P0 or
// P1 finding"). The conventions of one project are in the deny list of
// TestCoreLibraryIsGeneral.
func TestCorePromptsNeedNothingOfOthers(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	banned := []string{
		"backlog row", "open defect", "ask for what you need",
	}
	compared := testutil.CountCases(t, 4)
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
