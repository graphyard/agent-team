// Copyright 2027 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

// noProcess is the line of bash that leaves its shell no free process.
const noProcess = "ulimit -u 1; "

// bashName is the name of bash on the PATH.
const bashName = "bash"

// hookShell is a shell that a test runs the command of a hook with.
type hookShell struct {
	name string
	argv []string
	// processes is the option of ulimit in this shell for the number of processes.
	processes string
	// bash is true for a shell that reads SHELLOPTS of the environment.
	bash bool
}

// hookShells returns dash, bash and bash --posix.
func hookShells(t *testing.T) []hookShell {
	t.Helper()
	path := func(name string) string {
		found, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	dash, bash := path("dash"), path(bashName)
	return []hookShell{
		{"dash", []string{dash}, "-p", false},
		{"bash", []string{bash}, "-u", true},
		{"bash --posix", []string{bash, "--posix"}, "-u", true},
	}
}

// run returns the command that runs text with sh.
func (sh hookShell) run(ctx context.Context, text string) *exec.Cmd {
	args := slices.Concat(sh.argv[1:], []string{"-c", text})
	return exec.CommandContext(ctx, sh.argv[0], args...) //nolint:gosec // G204: a shell on a command of the test
}

// startedRun is a run that goes on, with what it writes to standard error.
type startedRun struct {
	name   string
	cmd    *exec.Cmd
	stderr *bytes.Buffer
}

// startLimited starts text with sh, behind limit: a bash runs limit in its own
// process and then becomes the shell. The run has one minute.
func startLimited(t *testing.T, name string, sh hookShell, limit, text string, extra ...string) startedRun {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	args := slices.Concat([]string{"-c", limit + `exec "$@"`, bashName}, sh.argv, []string{"-c", text})
	cmd := exec.CommandContext(ctx, bashName, args...) //nolint:gosec // G204: a shell on a command of the test
	cmd.Env = append(env(extra...), "PATH="+systemPath)
	cmd.Dir = t.TempDir()
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	err := cmd.Start()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	// A test that ends early leaves no run behind. A second Wait only returns an error.
	t.Cleanup(func() {
		cancel()
		_ = cmd.Wait() //nolint:errcheck // the check of the run reads the exit status.
	})
	return startedRun{name, cmd, stderr}
}

// blockedRun is a run of the command of a hook with no free process.
type blockedRun struct {
	startedRun

	// message is the line that says that the hook could not run, and line is the
	// line of the log. line is empty for a hook with no log.
	message, log, line string
	// afterPython is true when the processes run out after python3 failed.
	afterPython bool
}

// blockedCase is a case of a run of the command of a hook with no free process.
type blockedCase struct {
	hook string
	// after is true when the processes run out after python3 failed.
	logged, after bool
	// env is added to the environment of the run.
	env []string
}

// blockedCases returns the cases of the shell sh.
func blockedCases(sh hookShell) []blockedCase {
	var cases []blockedCase
	for _, hook := range []string{keyGuard, hookSend} {
		for _, logged := range []bool{true, false} {
			for _, after := range []bool{false, true} {
				cases = append(cases, blockedCase{hook, logged, after, nil})
			}
		}
	}
	// bash reads SHELLOPTS of the environment, and dash does not.
	if sh.bash {
		for _, after := range []bool{false, true} {
			cases = append(cases, blockedCase{keyGuard, true, after, []string{"SHELLOPTS=nounset"}})
		}
	}
	return cases
}

// startBlocked starts the run of the case c with the shell sh.
func startBlocked(t *testing.T, f *guardFixture, sh hookShell, c blockedCase) *blockedRun {
	t.Helper()
	own := f.fresh(t)
	log, label := "", sh.name+", "+c.hook+", no log"
	if c.logged {
		mkdirs(t, own.state)
		log, label = filepath.Join(own.state, "refusals-developer.log"), sh.name+", "+c.hook+", log"
	} else {
		own.state = ""
	}
	h := newRefusingHook(t, own, c.hook)
	text, limit := h.command, noProcess
	if c.after {
		label += ", after python3"
		writeFile(t, h.script, "raise RuntimeError\n")
		python := h.scriptRun()
		text = replaceOnce(t, text, python, "{ "+python+" || { ulimit "+sh.processes+" 1; false; }; }")
		limit = ""
	} else {
		label += ", at the start"
	}
	if len(c.env) > 0 {
		label += ", " + strings.Join(c.env, " ")
	}
	r := &blockedRun{
		startedRun:  startLimited(t, label, sh, limit, text, c.env...),
		message:     h.message(),
		log:         log,
		afterPython: c.after,
	}
	if c.logged {
		r.line = h.runLine()
	}
	return r
}

// check waits for the run, and checks that it blocked the call with no free process.
func (r *blockedRun) check(t *testing.T) {
	t.Helper()
	_ = r.cmd.Wait() //nolint:errcheck // the exit status is checked.
	stderr := r.stderr.String()
	if got := r.cmd.ProcessState.ExitCode(); got != 2 {
		t.Errorf("%s: exit status %d, want 2\n%s", r.name, got, stderr)
	}
	checkOneLine(t, r.name, stderr, r.message)
	// The run reached its state: a python3 that ran and failed, or a start that
	// the shell could not make.
	if ran := strings.Contains(stderr, "RuntimeError"); ran != r.afterPython {
		t.Errorf("%s: python3 ran: %v, want %v\n%s", r.name, ran, r.afterPython, stderr)
	}
	if !r.afterPython && failedStart(r.stderr.Bytes()) == "" {
		t.Errorf("%s: no start failed\n%s", r.name, stderr)
	}
	if r.log != "" {
		checkLog(t, r.name, r.log, r.line)
	}
	// A log with no folder of its own would be in the folder of the run.
	written, err := os.ReadDir(r.cmd.Dir)
	if err != nil || len(written) != 0 {
		t.Errorf("%s: the folder of the run holds %v, %v, want no file", r.name, written, err)
	}
}

// control is a run of ls that shows whether a shell can start a process.
type control struct {
	startedRun

	fails bool
}

// startControls starts the three controls of the shell sh.
func startControls(t *testing.T, sh hookShell) []control {
	t.Helper()
	// "exit $?" keeps bash from a start of ls in its own place, which needs no new
	// process.
	const list = "command -p ls /; exit $?"
	cases := []struct {
		name, limit, text string
		fails             bool
	}{
		{"no limit", "", list, false},
		{"the limit at the start", noProcess, list, true},
		{"the limit in the text", "", "ulimit " + sh.processes + " 1; " + list, true},
	}
	controls := make([]control, 0, len(cases))
	for _, c := range cases {
		run := startLimited(t, sh.name+", control with "+c.name, sh, c.limit, c.text)
		controls = append(controls, control{run, c.fails})
	}
	return controls
}

// check waits for the control, and checks whether its start of ls failed.
func (c control) check(t *testing.T) {
	t.Helper()
	_ = c.cmd.Wait() //nolint:errcheck // the exit status is checked.
	status := c.cmd.ProcessState.ExitCode()
	if (status != 0) != c.fails || (failedStart(c.stderr.Bytes()) != "") != c.fails {
		t.Errorf("%s: exit status %d, want a failed start: %v\n%s", c.name, status, c.fails, c.stderr)
	}
}

// TestHooksBlockWithNoProcess runs the command of each generated hook when no
// process is free, at the start and after python3 failed. Each run exits 2 and prints
// one time that the hook could not run. A run with a log writes one line with no
// time, and a run with no log writes no file. bash 5.3 waits 15 seconds for a
// process that it cannot start, so all runs start at the same time. Two controls for
// each shell show that it can start no process.
func TestHooksBlockWithNoProcess(t *testing.T) {
	t.Parallel()
	skipRoot(t)
	f := newGuardFixture(t)
	shells := hookShells(t)
	controls := make([]control, 0, 3*len(shells))
	var runs []*blockedRun
	for _, sh := range shells {
		controls = append(controls, startControls(t, sh)...)
		for _, c := range blockedCases(sh) {
			runs = append(runs, startBlocked(t, f, sh, c))
		}
	}
	compared := testutil.CountCases(t, 9)
	for _, c := range controls {
		c.check(t)
		compared()
	}
	checked := testutil.CountCases(t, 28)
	for _, r := range runs {
		r.check(t)
		checked()
	}
}

// TestHooksEndBySignal sends TERM from the script of the guard to its shell, in
// bash. The shell ends by the signal, prints one time that the guard could not run,
// and writes one line with no time.
func TestHooksEndBySignal(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 2)
	for _, sh := range hookShells(t) {
		// dash does not run the trap when a signal ends it.
		if !sh.bash {
			continue
		}
		t.Run(sh.name, func(t *testing.T) {
			t.Parallel()
			own := f.fresh(t)
			h := newRefusingHook(t, own, keyGuard)
			mkdirs(t, own.state)
			// python3 ends with 0 after the signal is at the shell.
			writeFile(t, h.script, "import os, signal\nos.kill(os.getppid(), signal.SIGTERM)\n")
			run := startLimited(t, sh.name, sh, "", h.command)
			_ = run.cmd.Wait() //nolint:errcheck // the end by the signal is checked.
			needStarts(t, run.stderr.Bytes())
			status, ok := run.cmd.ProcessState.Sys().(syscall.WaitStatus)
			if !ok || !status.Signaled() || status.Signal() != syscall.SIGTERM {
				t.Errorf("%s: %s, want an end by TERM\n%s", sh.name, run.cmd.ProcessState, run.stderr)
			}
			checkOneLine(t, sh.name, run.stderr.String(), h.message())
			checkLog(t, sh.name, filepath.Join(own.state, "refusals-developer.log"), h.runLine())
			compared()
		})
	}
}
