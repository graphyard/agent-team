// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The random calls of TestGuardHiddenCommand. The variable hiddenVar gives another seed
// and another count for a long run, as randomWordsVar does.
const (
	hiddenSeed  = 4
	hiddenCount = 40000
	hiddenVar   = "AGENT_TEAM_RANDOM_HIDDEN"
)

// hiddenHarms are commands that the guard refuses, each with its rule.
func hiddenHarms() [][2]string {
	return [][2]string{
		{ruleRemoval, "rm -f /usr/x/a"},
		{ruleGitPush, "git push -f origin main"},
		{ruleGitShared, "git update-ref -d refs/heads/other"},
		{ruleEnvironment, "env >f"},
	}
}

// hiddenCall is a random text, what separates it from a command behind it, and the call
// with a forbidden command in that place.
type hiddenCall struct{ text, separator, call string }

// hiddenMaker makes random calls of the sections of guard-hidden-parts.txt.
type hiddenMaker struct {
	callMaker

	frames, pieces, ends []string
}

func newHiddenMaker(t *testing.T, seed uint64) *hiddenMaker {
	t.Helper()
	m := &hiddenMaker{}
	m.dice = rand.New(rand.NewPCG(seed, 2)) //nolint:gosec // G404: the calls must be the same in each run
	parts := bashForms(t, "guard-hidden-parts.txt")
	marks := strings.NewReplacer("%T", "\t", "%R", "\r", "%B", " ", "%H", "#")
	for name, list := range map[string]*[]string{"frames": &m.frames, "pieces": &m.pieces, "ends": &m.ends} {
		for _, part := range parts[name] {
			*list = append(*list, marks.Replace(part))
		}
		if len(*list) == 0 {
			t.Fatalf("there are no parts %q", name)
		}
	}
	return m
}

func (m *hiddenMaker) call() hiddenCall {
	// Few pieces give more calls with the same piece two times.
	few := make([]string, 12)
	for i := range few {
		few[i] = m.pick(m.pieces)
	}
	var filled []string
	for i, part := range strings.Split(m.pick(m.frames), "X") {
		if i > 0 {
			for range m.dice.IntN(4) {
				filled = append(filled, m.pick(few), m.pick([]string{"", "", " "}))
			}
		}
		filled = append(filled, part)
	}
	// The same text again can close what it left open.
	text := strings.Join(filled, "")
	end := text
	if m.dice.IntN(3) > 0 {
		end = m.pick(m.ends)
	}
	separator := m.pick([]string{"\n", "\n", "\n", "; ", andThen, inBackground})
	harms := hiddenHarms()
	return hiddenCall{text, separator, text + separator + harms[m.dice.IntN(len(harms))][1] + "\n" + end}
}

// noAnswer returns err, the error of a run of bash, when the run gave no answer: bash
// did not start, a signal ended it, or it exited with 126 or more, as when it cannot
// start another program. It returns nil for each other run.
func noAnswer(err error) error {
	exit, ok := errors.AsType[*exec.ExitError](err)
	if err == nil || ok && exit.ExitCode() >= 0 && exit.ExitCode() < 126 {
		return nil
	}
	return fmt.Errorf("bash gave no answer: %w", err)
}

// bashReads reports whether bash can read text as a whole. It runs nothing of it. It
// returns an error when bash gives no answer.
func bashReads(t *testing.T, text string) (bool, error) {
	t.Helper()
	//nolint:gosec // G204: -n, so bash only reads the text
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-n", "-c", text+"\n")
	bash.Env = []string{}
	out, err := bash.CombinedOutput()
	return err == nil && len(out) == 0, noAnswer(err)
}

// startsCommand reports whether bash reads the text behind c.text and c.separator as a new
// command. There, bash can read a command and not a }. In a quote or a comment, and behind
// a word of a command, it can read both. Behind an open text, it can read neither. A \ at
// the end of c.text takes a part of the separator. When bash gives no answer, it fails t
// and reports false.
func (c hiddenCall) startsCommand(t *testing.T) bool {
	t.Helper()
	if strings.HasSuffix(c.text, `\`) {
		return false
	}
	before := c.text + c.separator
	command, err := bashReads(t, before+":")
	var brace bool
	if command {
		brace, err = bashReads(t, before+"}")
	}
	if err != nil {
		t.Error(err)
		return false
	}
	return command && !brace
}

// TestHiddenCallStartsCommand gives startsCommand holes, and texts that it must not take
// for a hole.
func TestHiddenCallStartsCommand(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	compared := testutil.CountCases(t, 11)
	for want, calls := range map[bool][]hiddenCall{
		true: {{text: ":", separator: "\n"}, {text: ": # a", separator: "\n"}, {text: "[[ = ]]", separator: "; "}},
		false: {
			{text: ": # a", separator: "; "},
			{text: ": '", separator: "\n"},
			{text: `: \`, separator: "\n"},
			{text: "(:", separator: "\n"},
			{text: "[[ a", separator: andThen},
			{text: ": <<E", separator: "\n"},
			{text: ")", separator: "\n"},
			{text: `coproc a \`, separator: "\n"},
		},
	} {
		for _, c := range calls {
			compared()
			if got := c.startsCommand(t); got != want {
				t.Errorf("startsCommand of %q and %q = %t, want %t", c.text, c.separator, got, want)
			}
		}
	}
}

// TestStartsCommandReportsAFailedStart gives the helpers of TestGuardHiddenCommand a
// bash that the system cannot start, and one that a signal ends at the second question.
// Each time they fail with the error of the system, and they report no hole. The child
// has the folder of that bash as its PATH.
func TestStartsCommandReportsAFailedStart(t *testing.T) {
	t.Parallel()
	const name, path, hole = "TestStartsCommandReportsAFailedStart", "PATH", "a hole"
	if testutil.ChildValue(path) != "" {
		if (hiddenCall{text: ":", separator: "\n"}).startsCommand(t) {
			t.Error(hole)
		}
		return
	}
	compared := testutil.CountCases(t, 3)
	// A test that writes the program can keep it open in another process that starts,
	// so each one is a file of testdata.
	for folder, want := range map[string]string{
		"format": "exec format error", "signal": "signal: killed", "status": "exit status 254",
	} {
		t.Run(folder, func(t *testing.T) {
			t.Parallel()
			out, passed := testutil.RunChild(t, "^"+name+"$", path, testutil.Testdata(t, "failed-start", folder))
			compared()
			if passed || !strings.Contains(out, want) || strings.Contains(out, hole) {
				t.Errorf("the child passes: %t, want a failure with %q and no hole:\n%s", passed, want, out)
			}
		})
	}
}

// TestGuardHiddenCommand puts a command that the guard refuses behind a random text of
// bash, with a harmless text behind it that can close what the guard left open. A call
// that passes has no place for a command there: the guard sees each command that bash can
// read. bash gets only the random text, with -n, so nothing runs.
func TestGuardHiddenCommand(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	run := randomRun{hiddenSeed, hiddenCount}.orFrom(t, hiddenVar)
	maker, count := newHiddenMaker(t, run.seed), run.count
	calls, commands := make([]hiddenCall, count), make([]string, count)
	for i := range calls {
		calls[i] = maker.call()
		commands[i] = calls[i].call
	}
	decisions := manyDecisions(t, commands)
	for _, harm := range hiddenHarms() {
		if refused := countOf(decisions, harm[0]); refused < count/1000 {
			t.Errorf("%d calls are refused as %s, want at least %d", refused, harm[0], count/1000)
		}
	}
	holes, judged := make([]bool, count), atomic.Int64{}
	var group sync.WaitGroup
	for first := range formShells {
		group.Go(func() {
			for i := first; i < count; i += formShells {
				judged.Add(1)
				holes[i] = decisions[i] == pass && calls[i].startsCommand(t)
			}
		})
	}
	group.Wait()
	var found []hiddenCall
	for i, hole := range holes {
		if hole {
			found = append(found, calls[i])
		}
	}
	slices.SortFunc(found, func(a, b hiddenCall) int { return len(a.text) - len(b.text) })
	for _, c := range found[:min(len(found), 40)] {
		t.Errorf("%q hides the command behind it: %q passes", c.text, c.call)
	}
	passes := countOf(decisions, pass)
	t.Logf("%d calls, %d pass, %d holes", judged.Load(), passes, len(found))
	if int(judged.Load()) != count || passes < count/100 {
		t.Errorf("%d calls, %d pass, want %d and at least %d", judged.Load(), passes, count, count/100)
	}
}
