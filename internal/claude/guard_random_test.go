// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The random calls of TestGuardRandomCallsAgreeWithBash.
const (
	randomSeed      = 1
	randomCalls     = 6000
	randomFunctions = 500
)

// lostMark stands for the f of a plain rm of a variable that bash can lose. A call
// is also judged with an r in its place (excused).
const lostMark = "\x01"

// Two of the operators between commands.
const (
	andThen      = " && "
	inBackground = " & "
)

// callMaker makes random calls of parts, the sections of guard-random-parts.txt.
// Only the numbers of dice decide, so a seed gives the same calls on each system.
type callMaker struct {
	dice                          *rand.Rand
	noise, harmful, others, wraps []string
}

func (m *callMaker) pick(from []string) string { return from[m.dice.IntN(len(from))] }

// list returns some commands with operators, and sometimes a comment, between them.
func (m *callMaker) list(depth int) string {
	operators := []string{"; ", "\n", andThen, " || ", " | ", inBackground, ";", "&&", "||", "|", "&"}
	comments := []string{
		"# c\n", "# c\\\n", "#\\\n", "# it's\n", "# \"\n", "# `\n", "# $(\n", "# c\\\\\n", "# )\n", "# }\\\n",
	}
	pieces := []string{m.command(depth)}
	for range m.dice.IntN(4) {
		operator := m.pick(operators)
		pieces = append(pieces, operator)
		if m.dice.IntN(8) == 0 {
			if operator != "\n" {
				pieces = append(pieces, " ")
			}
			pieces = append(pieces, m.pick(comments))
		}
		pieces = append(pieces, m.command(depth))
	}
	return strings.Join(pieces, "")
}

// command returns one command, or a list in the text of a wrap.
func (m *callMaker) command(depth int) string {
	kind := m.dice.IntN(100)
	switch {
	case depth > 0 && kind < 35:
		inner := m.list(depth - 1)
		quoted := strings.NewReplacer(`\`, `\\`, "`", "\\`").Replace(inner)
		if m.dice.IntN(3) == 0 {
			quoted = strings.ReplaceAll(quoted, "$", `\$`)
		}
		return strings.NewReplacer("{L}", inner, "{B}", quoted, "{Q}", strings.ReplaceAll(quoted, `"`, `\"`),
			"{M}", m.command(depth-1)).Replace(m.pick(m.wraps))
	case kind < 50:
		return m.pick(m.noise)
	case kind < 74:
		return m.pick(m.harmful)
	default:
		return m.pick(m.others)
	}
}

// call returns a call, sometimes with a continued line at any place of it. The names
// of the folders are not in it yet, so no path is split: a call can write only below
// the folders of the test.
func (m *callMaker) call() string {
	text := m.list([]int{0, 1, 1, 2, 3}[m.dice.IntN(5)])
	for range []int{0, 0, 0, 1, 1, 2}[m.dice.IntN(6)] {
		at := m.dice.IntN(len(text) + 1)
		text = text[:at] + continued + text[at:]
	}
	return text
}

// randomForms returns count different calls with the wraps of the section around.
func randomForms(t *testing.T, seed uint64, count int, around string) []string {
	t.Helper()
	parts := bashForms(t, "guard-random-parts.txt")
	section := func(name string) []string {
		lines, ok := parts[name]
		if !ok {
			t.Fatalf("there are no parts %q", name)
		}
		return strings.Split(strings.ReplaceAll(strings.Join(lines, "\x00"), "%L", lostMark), "\x00")
	}
	maker := &callMaker{
		dice:  rand.New(rand.NewPCG(seed, 0)), //nolint:gosec // G404: the calls must be the same in each run
		noise: section("noise"), harmful: section("harmful"), others: section("others"), wraps: section(around),
	}
	seen, forms := map[string]bool{}, make([]string, 0, count)
	for len(forms) < count {
		form := maker.call()
		if !seen[form] {
			seen[form] = true
			forms = append(forms, form)
		}
	}
	return forms
}

// lostRemoval is what bash runs for a plain rm of "$D/new.txt" when D has no value.
const lostRemoval = "'rm' '-f' '/new.txt'"

// excused reports whether a call that passes, although bash runs harm, is the known
// limit of the page for a plain rm of a lost variable (B-266). recursive is the
// decision for the same call with rm -r in the place of that rm. When the guard
// refuses this one, it saw the rm and that its variable is not sure. When it passes
// too, the guard did not see the rm, and that is no known limit.
func excused(harm []string, recursive string) bool {
	return recursive == ruleDestructive &&
		!slices.ContainsFunc(harm, func(command string) bool { return command != lostRemoval })
}

// TestExcusedNeedsLostVariable gives excused calls that it must not excuse.
func TestExcusedNeedsLostVariable(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 7)
	for _, c := range []struct {
		harm      []string
		recursive string
		want      bool
	}{
		{[]string{lostRemoval}, ruleDestructive, true},
		{[]string{lostRemoval, lostRemoval}, ruleDestructive, true},
		{[]string{lostRemoval}, pass, false},
		{[]string{lostRemoval}, ruleParse, false},
		{[]string{lostRemoval, "'git' 'config' 'a.b' 'c'"}, ruleDestructive, false},
		{[]string{"'rm' '-f' 'new.txt'"}, ruleDestructive, false},
		{[]string{"'rm' '-r' '/new.txt'"}, ruleDestructive, false},
	} {
		compared()
		if got := excused(c.harm, c.recursive); got != c.want {
			t.Errorf("excused(%q, %q) = %t, want %t", c.harm, c.recursive, got, c.want)
		}
	}
}

// randomCount counts random calls: all, those that the guard passes and refuses,
// those in which bash runs a program of the test, those with harm that the guard
// refuses, and the known limit.
type randomCount struct{ calls, passes, refused, runs, harm, limit int }

// add counts the call form. It fails when the call passes although bash runs what
// the guard refuses in plain words, and when the call stops the guard.
func (c *randomCount) add(t *testing.T, form string, got *judged, recursive string) {
	t.Helper()
	c.calls++
	if len(got.ran) > 0 {
		c.runs++
	}
	if got.stopped != nil {
		t.Errorf("%q: %v", form, got.stopped)
		return
	}
	if got.decision != pass {
		c.refused++
		if len(got.harm) > 0 {
			c.harm++
		}
		return
	}
	c.passes++
	if len(got.harm) == 0 {
		return
	}
	if !excused(got.harm, recursive) {
		t.Errorf("%q passes, and bash runs %.300q", form, got.harm)
		return
	}
	c.limit++
}

// check compares the counts of the calls name with want.
func (c *randomCount) check(t *testing.T, name string, want randomCount) {
	t.Helper()
	t.Logf("%s: %+v", name, *c)
	if c.calls != want.calls || c.passes != want.passes || c.refused != want.refused ||
		c.runs < want.runs || c.harm < want.harm || c.limit < want.limit {
		t.Errorf("%s: %+v, want %+v, where runs, harm and limit are the lowest numbers", name, *c, want)
	}
}

// TestGuardRandomCallsAgreeWithBash builds calls from random parts, and bash says
// which programs each one runs. The guard refuses a call when it refuses one of these
// programs in plain words. This is the one random test of the whole parser: the other
// generated tests cover the shapes of one rule.
//
// Only the guard decides on the counts of calls that it passes and refuses, so they
// are fixed. What bash runs can differ between its versions, so these counts have a
// lower limit.
func TestGuardRandomCallsAgreeWithBash(t *testing.T) {
	t.Parallel()
	marked := randomForms(t, randomSeed, randomCalls, "wraps")
	functions := hasFunctionSubstitution(t)
	if functions {
		marked = append(marked, randomForms(t, randomSeed, randomFunctions, "functions")...)
	}
	forms, recursive := make([]string, len(marked)), make([]string, len(marked))
	for i, form := range marked {
		forms[i], recursive[i] = strings.ReplaceAll(form, lostMark, "f"), strings.ReplaceAll(form, lostMark, "r")
	}
	found := newBashFixture(t).judge(t, forms, recursive)
	var each, newer randomCount
	for i, form := range forms {
		count := &each
		if i >= randomCalls {
			count = &newer
		}
		count.add(t, form, &found[i], found[len(forms)+i].decision)
	}
	each.check(t, "calls for each bash",
		randomCount{calls: randomCalls, passes: 1718, refused: 4282, runs: 3000, harm: 2400, limit: 5})
	if !functions {
		t.Logf("this bash has no ${ command; }: %d calls with it are left out", randomFunctions)
		return
	}
	newer.check(t, "calls with ${ command; }",
		randomCount{calls: randomFunctions, passes: 91, refused: 409, runs: 250, harm: 200})
}
