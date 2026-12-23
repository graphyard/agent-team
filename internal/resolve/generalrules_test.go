// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// claudeSentences returns the sentences of the core persona claude that hold
// the Claude Code behavior and the file writes rule (ADR 0034).
func claudeSentences() []string {
	return []string{
		"resets the shell to the start folder.",
		"moves the shell, and each later command runs there.",
		"have an allow rule only in their plain form, in the current folder.",
		"Git with the `-C` option and a command that joins `cd` and git with `&&` match no allow rule, " +
			"so in the `manual` permission mode each of them asks the user.",
		"Write a file with the `Write` or `Edit` tool.",
		"Never write a file with a heredoc or with `sed -i` in a Bash command.",
		"write a script with `Write` in your scratchpad, then run it as one Bash command.",
		"The script replaces exact old text, and exits with an error when an old text is missing.",
		"Name the script in your output file (report, review, verdict or log).",
		"The rule covers each file of a worktree, of the task folder and of a scratch copy of the repository, " +
			"and each script that you run.",
		"A command may write its own output into a file of your scratchpad (for example `> out.txt`), " +
			"or into a file of your own folder in `outputs/` of the task folder " +
			"(`data-<member>/`, or `probes-<member>/` for the adversarial reviewer), " +
			"and may change that output file.",
	}
}

// TestBaseHasNoMovedClaudeRule checks that the text of the core base persona,
// with its fragments, does not hold the sentences that moved into the persona
// claude (ADR 0034). Base keeps two Claude Code texts by owner decision: the
// rule that a cd is a tool call of its own, and /simplify as an example.
func TestBaseHasNoMovedClaudeRule(t *testing.T) {
	t.Parallel()
	base := words(withFragments(t, personaText(t, basePersona)))
	if !strings.Contains(base, "## Git workflow") {
		t.Fatalf("base text %q has no git workflow, so the test reads no fragment", base)
	}
	// The last two are the wording of the git workflow before the sentences
	// moved.
	banned := append(claudeSentences(), "run without a question", "Each such command asks the user.")
	compared := testutil.CountCases(t, 13)
	for _, text := range banned {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if strings.Contains(base, text) {
				t.Errorf("base has %q", text)
			}
		})
	}
}

// TestGeneralRulesReachEachMember checks that each core member gets each rule
// of the operating rules and the git workflow that holds for every member, and
// each Claude Code rule, one time, and no reference to a step that only one
// persona has.
func TestGeneralRulesReachEachMember(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, withAdversarial)
	// The number of times that each prompt has the text.
	rules := map[string]int{
		"run `cd '<folder>'` as a tool call of its own":      1,
		"Never send a plain `cd` inside a compound command.": 1,
		"give the exact command that you ran and its result": 1,
		"**Avoid hotspot files.**":                           1,
		"They override rules 9 to 11, not 1 to 8.":           1,
		"Use no process words":                               1,
		"step 4 of the coding workflow":                      0,
		"## Claude Code behavior":                            1,
		"## File writes":                                     1,
		"Use the `plain-english:simple-english` skill":       1,
		// Text of claude that was dropped or replaced (ADR 0034).
		"each git command of the lead in another repository":               0,
		"Name the script in your report.":                                  0,
		"A file in a scratch copy of the repository follows the same rule": 0,
	}
	for _, text := range claudeSentences() {
		rules[text] = 1
	}
	if len(rules) != 24 {
		t.Fatalf("the test checks %d rules, want 24", len(rules))
	}
	compared := testutil.CountCases(t, 4)
	for _, name := range []string{lead, developer, reviewer, adversarial} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			prompt := words(personaPrompt(t, member(t, team, name)))
			for text, want := range rules {
				if got := strings.Count(prompt, text); got != want {
					t.Errorf("prompt of %s has %q %d times, want %d", name, text, got, want)
				}
			}
		})
	}
}
