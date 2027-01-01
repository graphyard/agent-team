// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	// tooLong is the reason of a call that the guard cannot judge in its time limit.
	tooLong = "parse: the guard cannot read this command: it takes too long to judge. Write it in a simpler form"
	// ruleRun is the rule of the line that the settings command logs for a hook that gives no answer.
	ruleRun = "run"
)

// The code that the tests put into a copy of the guard, because no call that we know is so slow. pySpin is a loop of
// Python, pyGone is one in a __del__, and cSpin is one long call of C. Each one ends after some time, so that a guard
// with no stop fails its test and does not hang.
const (
	pySpin = "late = time.monotonic() + 20\nwhile time.monotonic() < late:\n    pass\n"
	pyGone = `class Gone:
    def __del__(self):
        late = time.monotonic() + 20
        while time.monotonic() < late:
            pass
Gone()
`
	cSpin = "sum(itertools.repeat(0, 10 ** 10))\n"
)

// slowPlace is a place in the guard where a test puts slow code: behind the text after, with the indent of the next
// line.
type slowPlace struct{ after, indent, code string }

// whileJudging returns the place at the start of the judgment of a shell command.
func whileJudging(code string) slowPlace {
	return slowPlace{"    record = read_record() if keeps else None\n", "    ", code}
}

// withSlow returns script with the code of p.
func (p slowPlace) withSlow(t *testing.T, script string) string {
	t.Helper()
	code := ""
	for line := range strings.Lines(p.code) {
		code += p.indent + line
	}
	return replaceOnce(t, script, p.after, p.after+code)
}

// timedRun is what one run of the guard gives: its output, its exit status, its time and the lines of its log.
type timedRun struct {
	stdout string
	status int
	took   time.Duration
	log    []refusal
}

// runSlow runs the settings command of the guard for the shell command call, with a copy of the script that has a time
// limit of the given seconds and the slow code of p. With no code, the copy has only the limit.
func runSlow(t *testing.T, f *guardFixture, p slowPlace, seconds int, call string) timedRun {
	t.Helper()
	own := f.fresh(t)
	h := newRefusingHook(t, own, keyGuard)
	script := limitedScript(t, h, seconds)
	if p.code != "" {
		script = p.withSlow(t, script)
	}
	cmd := brokenScript(t, h, script)
	cmd.Stdin = strings.NewReader(hookInput(t, guardBash, f.worktree, commandInput(call)))
	start := time.Now()
	stdout, err := startedOutput(t, cmd)
	found := timedRun{stdout: string(stdout), took: time.Since(start)}
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	found.status = cmd.ProcessState.ExitCode()
	log := filepath.Join(own.state, "refusals-developer.log")
	_, err = os.Stat(log)
	if err == nil {
		found.log = readRefusals(t, log)
	}
	return found
}

// checkReason checks that r is one refusal with reason, in the output and in the log. The line of the log has the tool
// and the call.
func (r timedRun) checkReason(t *testing.T, reason, tool, call string) {
	t.Helper()
	rule, _, _ := strings.Cut(reason, ":")
	if r.status != 0 {
		t.Fatalf("the exit status is %d and the output %q, want 0 with a decision", r.status, r.stdout)
	}
	// Two decisions, or a part of one, are no JSON value.
	if got := hookOutput(t, "", []byte(r.stdout)); got["permissionDecision"] != deny ||
		got["permissionDecisionReason"] != reason {
		t.Errorf("the decision is %v, want deny with %q", got, reason)
	}
	if len(r.log) != 1 || r.log[0].Rule != rule || r.log[0].Reason != reason ||
		r.log[0].Tool != tool || r.log[0].Input != call {
		t.Errorf("the log is %+v, want one line with %q for %q and %q", r.log, reason, tool, call)
	}
}

// TestGuardTooLongHasReason checks that a call that the guard cannot judge in its time limit is refused with a reason,
// wherever the guard is at that moment. Two of the places catch a refusal and go on, the one that reads the input
// catches each error, and in the last one Python prints an error and goes on. With no slow code, each call passes.
func TestGuardTooLongHasReason(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 5)
	for name, c := range map[string]struct {
		place        slowPlace
		call, logged string
	}{
		"the judgment of a call": {whileJudging(pySpin), "ls", "ls"},
		"a text with a joined line": {
			slowPlace{
				"        reader = Parser(text, [], itertools.count(1), {})\n        try:\n",
				"            ", pySpin,
			},
			"echo 'ls \\\n x'", "echo 'ls \\\n x'",
		},
		"a text behind an operator": {
			slowPlace{
				"    reader, parts, splits = Parser(text, [], itertools.count(1), {}), [], []\n    try:\n",
				"        ", pySpin,
			},
			"p=${x:-a}; ls $p", "p=***; ls $p",
		},
		"the input":           {slowPlace{"        data = json.load(sys.stdin)\n", "        ", pySpin}, "ls", ""},
		"an object that goes": {whileJudging(pyGone), "ls", "ls"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			quick := runSlow(t, f, slowPlace{}, testLimit, c.call)
			if quick.status != 0 || quick.stdout != "" || len(quick.log) != 0 {
				t.Fatalf("with no slow code, the guard gives %+v, want a call that passes", quick)
			}
			r := runSlow(t, f, c.place, 1, c.call)
			tool := guardBash
			if c.logged == "" {
				tool = "" // The guard has not read the call yet.
			}
			r.checkReason(t, tooLong, tool, c.logged)
			t.Logf("the guard refused after %v", r.took)
		})
	}
}

// TestGuardEndsWithNoAnswer checks that the guard also refuses when it can give no reason at its time limit: in one
// long call of C, where Python runs no handler of a signal, and when it cannot write its output. The settings command
// turns the exit status into a refusal. The end in a call of C comes behind the time limit of 1 second.
func TestGuardEndsWithNoAnswer(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 2)
	for name, c := range map[string]struct {
		code  string
		least time.Duration
	}{
		"one long call of C":          {cSpin, 2 * time.Second},
		"no output that it can write": {"sys.stdout.close()\n" + pySpin, time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := runSlow(t, f, whileJudging(c.code), 1, "ls")
			if r.status != 2 || r.stdout != "" {
				t.Errorf("the exit status is %d and the output %q, want 2 with no output", r.status, r.stdout)
			}
			if len(r.log) == 0 || r.log[len(r.log)-1].Rule != ruleRun {
				t.Errorf("the log is %+v, want a last line of the rule run", r.log)
			}
			if r.took < c.least {
				t.Errorf("the guard ended after %v, so it did not reach its end behind %v", r.took, c.least)
			}
			t.Logf("the guard ended after %v", r.took)
		})
	}
}

// TestGuardAnswersOnce checks that the time limit adds no second answer to a refusal, when it comes while the guard
// writes the first one. The run lasts longer than the limit, so the limit came.
func TestGuardAnswersOnce(t *testing.T) {
	t.Parallel()
	const limit = 2
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 2)
	for name, after := range map[string]string{
		"before the log":    `    of the call masks it first."""` + "\n",
		"behind the output": `"permissionDecisionReason": reason,` + "\n    }}))\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := runSlow(t, f, slowPlace{after, "    ", "time.sleep(3)\n"}, limit, "eval ls")
			if r.took < 3*time.Second {
				t.Fatalf("the run took %v, want more than the limit of %d seconds", r.took, limit)
			}
			first := runSlow(t, f, slowPlace{}, testLimit, "eval ls")
			reason := hookOutput(t, "", []byte(first.stdout))["permissionDecisionReason"]
			if !strings.HasPrefix(reason, ruleShell+": ") {
				t.Fatalf("the reason with no slow code is %q, want one of the rule shell", reason)
			}
			r.checkReason(t, reason, guardBash, "eval ls")
		})
	}
}

// TestGuardTooLongEndsTheProgram checks that the guard judges no more behind its time limit: a call that it also
// refuses for another reason gets one answer. The limit comes in a __del__, where Python prints an error and goes on.
func TestGuardTooLongEndsTheProgram(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	runSlow(t, f, whileJudging(pyGone), 1, "eval ls").checkReason(t, tooLong, guardBash, "eval ls")
}

// TestGuardQuickCallHasOneOutput checks that the time limit adds nothing to a call that the guard judges in time: no
// output for a call that passes, and one decision for a call that it refuses.
func TestGuardQuickCallHasOneOutput(t *testing.T) {
	t.Parallel()
	const limit = 5
	f := newGuardFixture(t)
	passed, refused := runSlow(t, f, slowPlace{}, limit, "ls"), runSlow(t, f, slowPlace{}, limit, "eval ls")
	if passed.status != 0 || passed.stdout != "" || len(passed.log) != 0 {
		t.Errorf("the guard gives %+v for ls, want no output", passed)
	}
	if len(refused.log) != 1 || refused.log[0].Rule != ruleShell {
		t.Fatalf("the log of eval is %+v, want one line of the rule shell", refused.log)
	}
	refused.checkReason(t, refused.log[0].Reason, guardBash, "eval ls")
}
