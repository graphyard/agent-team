// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/testutil"
)

// systemPath is a PATH with the programs of the system, on Linux and macOS.
const systemPath = "/usr/bin:/bin"

// hookSend is the name of the send-message hook in newRefusingHook.
const hookSend = "send-message"

// hookProcess returns the command that runs script with python3 -I.
func hookProcess(t *testing.T, script string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), python(t), "-I", script) //nolint:gosec // G204: python3 on the test hook
	cmd.Env = env()
	return cmd
}

// refusalReason runs the guard with stdin and returns the reason of its
// decision.
func refusalReason(t *testing.T, g guardHook, stdin string) string {
	t.Helper()
	cmd := hookProcess(t, g.script)
	cmd.Stdin = strings.NewReader(stdin)
	return runHook(t, cmd, stdin)["permissionDecisionReason"]
}

// shellCommand returns the command of a hook run with sh -c and the PATH path.
func shellCommand(t *testing.T, command, path string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "sh", "-c", command) //nolint:gosec // G204: the hook command
	cmd.Env = append(env(), "PATH="+path)
	return cmd
}

// fakePython returns a folder with a python3 that exits 0 and prints nothing.
func fakePython(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	fake := []byte("#!/bin/sh\nexit 0\n")
	err := os.WriteFile(filepath.Join(dir, "python3"), fake, 0o700) //nolint:gosec // G306: a program
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// refusingHook is one of the two generated hooks of the developer: its command,
// its script and a call that it refuses, with the rule of the log line.
type refusingHook struct {
	guardHook

	stdin, rule string
}

// failure says that the hook could not run.
func (h refusingHook) failure() string {
	if h.rule == ruleDestructive {
		return "the guard could not run"
	}
	return "the send-message hook could not run"
}

// message is the line of standard error that says that the hook could not run.
func (h refusingHook) message() string {
	return developer + ": " + h.failure() + "\n"
}

// runLine is the line of the refusal log for a hook that could not run, with no time.
func (h refusingHook) runLine() string {
	return `{"time": "", "member": "` + developer + `", "tool": "", "rule": "run", "reason": "` +
		h.failure() + `", "input": ""}` + "\n"
}

// scriptRun is the part of the command of h that runs its script.
func (h guardHook) scriptRun() string {
	return "command -p python3 -I '" + h.script + "'"
}

// checkOneLine checks that stderr, which the run name wrote, holds line one time.
func checkOneLine(t *testing.T, name, stderr, line string) {
	t.Helper()
	if n := strings.Count(stderr, line); n != 1 {
		t.Errorf("%s: %d lines %q, want 1\n%s", name, n, line, stderr)
	}
}

// newRefusingHook builds the hook name, keyGuard or hookSend.
func newRefusingHook(t *testing.T, f *guardFixture, name string) refusingHook {
	t.Helper()
	out, err := guardMap(f, memberDev)
	if err != nil {
		t.Fatal(err)
	}
	if name == keyGuard {
		stdin := hookInput(t, guardBash, f.worktree, commandInput("rm -rf x"))
		return refusingHook{writeGuardHook(t, out.Settings, guardBash, out.Guard), stdin, ruleDestructive}
	}
	stdin := sendInput(`"t-other-RUN"`, `"t-other-RUN"`)
	return refusingHook{writeGuardHook(t, out.Settings, toolSend, out.Hook), stdin, "recipient"}
}

// fault is a way in which a hook does not run as built.
type fault struct {
	name string
	// make returns the run of h with the fault.
	make func(t *testing.T, h refusingHook) *exec.Cmd
	// status is the exit status of the run; 0 means that the hook denies.
	status int
	// late is true when the time limit ends the run. The guard then denies, whatever status is.
	late bool
}

// brokenScript returns the run of h with a script that holds content in place
// of its own.
func brokenScript(t *testing.T, h refusingHook, content string) *exec.Cmd {
	t.Helper()
	script := filepath.Join(t.TempDir(), "broken.py")
	if content != "" {
		writeFile(t, script, content)
	}
	return shellCommand(t, strings.ReplaceAll(h.command, h.script, script), systemPath)
}

// limitedScript returns the script of h with a time limit of the given seconds.
func limitedScript(t *testing.T, h refusingHook, seconds int) string {
	t.Helper()
	data, err := os.ReadFile(h.script)
	if err != nil {
		t.Fatal(err)
	}
	return string(withTimeLimit(t, data, seconds))
}

// slowScript returns the run of h with a time limit of 1 second in its script.
func slowScript(t *testing.T, h refusingHook) *exec.Cmd {
	t.Helper()
	return brokenScript(t, h, limitedScript(t, h, 1))
}

// TestTimeLimitOfHooks checks the time limit of each generated hook, because the
// other tests run a copy with another limit. The limit must be below the timeout of
// the settings entry, so that the log gets its line. So must the last end of the
// guard, at most 5 seconds behind its time limit.
func TestTimeLimitOfHooks(t *testing.T) {
	t.Parallel()
	out, err := guardMap(newGuardFixture(t), memberDev)
	if err != nil {
		t.Fatal(err)
	}
	for name, script := range map[string][]byte{keyGuard: out.Guard, hookSend: out.Hook} {
		limits := timeLimit.FindAllSubmatch(script, -1)
		if len(limits) != 1 || string(limits[0][1]) != strconv.Itoa(productLimit) {
			t.Errorf("%s sets the time limits %q, want one of %d seconds", name, limits, productLimit)
		}
	}
	last := regexp.MustCompile(`(?m)^LAST_END = TIME_LIMIT \+ ([1-5])$`).FindAllSubmatch(out.Guard, -1)
	if len(last) != 1 {
		t.Fatalf("the guard sets the last ends %q, want one of 1 to 5 seconds behind its time limit", last)
	}
	behind, err := strconv.Atoi(string(last[0][1]))
	if err != nil {
		t.Fatal(err)
	}
	entries := readSettings(t, out.Settings).Hooks[eventPreTool]
	if len(entries) != 2 {
		t.Errorf("the settings have %d hooks, want 2", len(entries))
	}
	for _, entry := range entries {
		if timeout, ok := entry.Hooks[0]["timeout"].(float64); !ok || float64(productLimit+behind) >= timeout {
			t.Errorf("the hook for %s has the timeout %v, want more than %d seconds",
				entry.Matcher, entry.Hooks[0]["timeout"], productLimit+behind)
		}
	}
}

// TestTimeLimitOfTests checks that each helper that writes a hook script for a run
// gives it more time than the product, whose limit a busy machine reaches. The driver
// of the batch run says which limit it sets. A new helper needs a case here.
func TestTimeLimitOfTests(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	guard := newGuardHook(t, f, memberDev)
	compared := testutil.CountCases(t, 4)
	for name, script := range map[string]string{
		"the guard":                    guard.script,
		"send-message of the settings": newRefusingHook(t, f.fresh(t), hookSend).script,
		"send-message alone":           writeHook(t, developer, []string{leadName}),
		"send-message in a quoted dir": quotedHook(t, t.TempDir()).script,
	} {
		data, err := os.ReadFile(script) //nolint:gosec // G304: a script of the test
		if err != nil {
			t.Fatal(err)
		}
		limit := timeLimit.FindSubmatch(data)
		if len(limit) != 2 {
			t.Fatalf("%s: no time limit in %s", name, script)
		}
		seconds, err := strconv.Atoi(string(limit[1]))
		if err != nil {
			t.Fatal(err)
		}
		if seconds <= productLimit {
			t.Errorf("%s runs with a limit of %d seconds, want more than %d", name, seconds, productLimit)
		}
		compared()
	}
	results := runBatch(t, guard.script, []string{hookInput(t, guardBash, f.worktree, commandInput(gitStatus))})
	if len(results) != 1 || results[0].Limit <= productLimit {
		t.Fatalf("the batch run gives %+v, want one call with more than %d seconds", results, productLimit)
	}
	_, err := results[0].decision()
	if err != nil {
		t.Error(err)
	}
}

func faults() []fault {
	return []fault{
		{"missing script", func(t *testing.T, h refusingHook) *exec.Cmd {
			t.Helper()
			return brokenScript(t, h, "")
		}, 2, false},
		{"crashing script", func(t *testing.T, h refusingHook) *exec.Cmd {
			t.Helper()
			return brokenScript(t, h, "raise RuntimeError\n")
		}, 2, false},
		{"missing python3", func(t *testing.T, h refusingHook) *exec.Cmd {
			t.Helper()
			command := replaceOnce(t, h.command, "command -p python3 ", "command -p python3-missing ")
			return shellCommand(t, command, systemPath)
		}, 2, false},
		{"another python3 first on the PATH", func(t *testing.T, h refusingHook) *exec.Cmd {
			t.Helper()
			return shellCommand(t, h.command, fakePython(t)+":"+systemPath)
		}, 0, false},
		{"a script that runs past its time limit", slowScript, 2, true},
		{"a script that a signal ends", func(t *testing.T, h refusingHook) *exec.Cmd {
			t.Helper()
			return brokenScript(t, h, "import os, signal\nos.kill(os.getpid(), signal.SIGKILL)\n")
		}, 2, false},
	}
}

// TestHooksFailClosed runs the settings command of each generated hook with sh
// -c when the script or python3 cannot run, when a signal ends the script, when
// it runs too long, and with a python3 first on the PATH that decides nothing.
// Each run stops the call, with a log that it can write and with one that it
// cannot write. A missing script stops the call too when the disk is full, when
// the file size limit is 0 and when date is missing. The errors of the log, of
// mkdir and of date do not reach standard error.
func TestHooksFailClosed(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 24)
	for _, hook := range []string{keyGuard, hookSend} {
		for _, fa := range faults() {
			for _, writable := range []bool{true, false} {
				name := hook + ", " + fa.name
				if !writable {
					name += ", unwritable log"
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					defer compared()
					own := f.fresh(t)
					h := newRefusingHook(t, own, hook)
					log := filepath.Join(own.state, "refusals-developer.log")
					if !writable {
						writeFile(t, own.state, "") // a file where the folder of the log goes
						log = ""
					}
					checkFault(t, h, fa, log, own.state)
				})
			}
		}
	}
	checkMissingScript(t, f)
}

// fullDisk is a file that takes no byte, as a file on a full disk does.
const fullDisk = "/dev/full"

// checkMissingScript runs each hook with a missing script: with a log that takes no
// line, and with no date.
func checkMissingScript(t *testing.T, f *guardFixture) {
	t.Helper()
	_, noFullDisk := os.Stat(fullDisk)
	cases := int32(6)
	if noFullDisk != nil {
		cases = 4 // The two cases of the full disk skip.
	}
	compared := testutil.CountCases(t, cases)
	for _, hook := range []string{keyGuard, hookSend} {
		t.Run(hook+", missing script, full disk", func(t *testing.T) {
			t.Parallel()
			if noFullDisk != nil {
				t.Skipf("no %s here, so the test cannot make the disk full: %v", fullDisk, noFullDisk)
			}
			checkFullDisk(t, f.fresh(t), hook)
			compared()
		})
		t.Run(hook+", missing script, file size limit 0", func(t *testing.T) {
			t.Parallel()
			checkFileSizeLimit(t, f.fresh(t), hook)
			compared()
		})
		t.Run(hook+", missing script, no date", func(t *testing.T) {
			t.Parallel()
			checkNoDate(t, f.fresh(t), hook)
			compared()
		})
	}
}

// checkBlockedOutput checks the standard error of a run of h that exits 2: it holds
// the message of h one time, and no error of the log or of mkdir. state is the
// folder of the log.
func checkBlockedOutput(t *testing.T, stderr string, h refusingHook, state string) {
	t.Helper()
	checkOneLine(t, t.Name(), stderr, h.message())
	// The mkdir of some systems prints no path, so its name is checked too.
	if strings.Contains(stderr, state) || strings.Contains(stderr, "mkdir") {
		t.Errorf("standard error has an error of the log or of mkdir:\n%s", stderr)
	}
}

// checkFullDisk runs the hook name with a missing script and a log on a full disk.
func checkFullDisk(t *testing.T, f *guardFixture, name string) {
	t.Helper()
	h := newRefusingHook(t, f, name)
	log := filepath.Join(f.state, "refusals-developer.log")
	makeLinks(t, f.state, map[string]string{filepath.Base(log): fullDisk})
	checkBlockedOutput(t, expectExit(t, brokenScript(t, h, ""), h.stdin, 2), h, f.state)
	// The log is still the link alone. A read of the file behind it has no end.
	target, err := os.Readlink(log)
	if err != nil || target != fullDisk {
		t.Errorf("log links to %q, %v, want %q", target, err, fullDisk)
	}
	files, err := os.ReadDir(f.state)
	if err != nil || len(files) != 1 {
		t.Errorf("the folder of the log holds %v, %v, want the log alone", files, err)
	}
}

// checkFileSizeLimit runs the hook name with a missing script and a file size limit of 0.
func checkFileSizeLimit(t *testing.T, f *guardFixture, name string) {
	t.Helper()
	h := newRefusingHook(t, f, name)
	h.command = "ulimit -f 0; " + h.command
	checkBlockedOutput(t, expectExit(t, brokenScript(t, h, ""), h.stdin, 2), h, f.state)
	data, err := os.ReadFile(filepath.Join(f.state, "refusals-developer.log"))
	if len(data) != 0 || err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Errorf("log = %q, %v, want no line", data, err)
	}
}

// checkNoDate runs the hook name with a missing script and a date that is not
// there: the log gets its line, with no time.
func checkNoDate(t *testing.T, f *guardFixture, name string) {
	t.Helper()
	h := newRefusingHook(t, f, name)
	h.command = replaceOnce(t, h.command, "command -p date ", "command -p date-missing ")
	stderr := expectExit(t, brokenScript(t, h, ""), h.stdin, 2)
	checkBlockedOutput(t, stderr, h, f.state)
	if strings.Contains(stderr, "date-missing") {
		t.Errorf("standard error has the error of date:\n%s", stderr)
	}
	checkLog(t, t.Name(), filepath.Join(f.state, "refusals-developer.log"), h.runLine())
}

// checkLog checks that the log at path, which the run name wrote, holds line and no
// more.
func checkLog(t *testing.T, name, path, line string) {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G304: a log of the test
	if string(data) != line {
		t.Errorf("%s: log = %q, %v, want %q", name, data, err, line)
	}
}

// checkFault runs h with the fault fa. It checks the log at log, when the run
// can write one.
func checkFault(t *testing.T, h refusingHook, fa fault, log, state string) {
	t.Helper()
	cmd := fa.make(t, h)
	rule := h.rule
	switch {
	case fa.late && h.rule == ruleDestructive:
		rule = ruleParse
		checkLateGuard(t, cmd, h.stdin)
	case fa.status == 0:
		if got := runHook(t, cmd, h.stdin); got["permissionDecision"] != deny {
			t.Errorf("decision = %v, want deny", got)
		}
	default:
		rule = ruleRun
		checkBlockedOutput(t, expectExit(t, cmd, h.stdin, fa.status), h, state)
	}
	if log == "" {
		return
	}
	lines := readRefusals(t, log)
	if len(lines) != 1 || lines[0].Rule != rule || lines[0].Member != "t-developer-RUN" ||
		lines[0].Time == "" || lines[0].Reason == "" {
		t.Errorf("log = %+v, want one line of rule %s", lines, rule)
	}
	info, err := os.Stat(log)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("log: %v, %v; want mode 0600", info, err)
	}
}

// checkLateGuard runs cmd, a run of the guard that waits for the end of its input, and checks the refusal at its time
// limit.
func checkLateGuard(t *testing.T, cmd *exec.Cmd, stdin string) {
	t.Helper()
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	expectExit(t, cmd, stdin, 0)
	if got := hookOutput(t, stdin, stdout.Bytes()); got["permissionDecision"] != deny ||
		!strings.HasPrefix(got["permissionDecisionReason"], tooLong) {
		t.Errorf("decision = %v, want deny with %q", got, tooLong)
	}
}

// expectExit runs cmd with stdin, checks its exit status and returns what it
// writes to standard error. A hook with a time limit gets no end of its input, so
// that it waits.
func expectExit(t *testing.T, cmd *exec.Cmd, stdin string, status int) string {
	t.Helper()
	open, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Start()
	if err != nil {
		t.Fatal(err)
	}
	// The end of the input ends a hook that does not end itself, so that the
	// test fails and does not hang.
	hang := time.AfterFunc(time.Minute, func() { _ = open.Close() }) //nolint:errcheck // the exit status is checked.
	defer hang.Stop()
	// A script that does not run reads no input, so the write can fail.
	_, err = io.WriteString(open, stdin)
	if err != nil {
		t.Logf("write the input: %v", err)
	}
	err = cmd.Wait()
	needStarts(t, stderr.Bytes())
	_, exited := errors.AsType[*exec.ExitError](err)
	if err != nil && !exited || cmd.ProcessState.ExitCode() != status {
		t.Errorf("command %q: err = %v, want exit status %d\n%s", cmd.Args, err, status, stderr.String())
	}
	return stderr.String()
}

// readRefusals returns the lines of the refusal log at path.
func readRefusals(t *testing.T, path string) []refusal {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G304: the log of the test
	if err != nil {
		t.Fatal(err)
	}
	var out []refusal
	for line := range strings.Lines(string(data)) {
		var r refusal
		err = json.Unmarshal([]byte(line), &r)
		if err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		out = append(out, r)
	}
	return out
}

// hookAnswer is what a run of a hook gives: its exit status and what it writes.
type hookAnswer struct {
	status         int
	stdout, stderr string
}

// answerOf runs text with sh and stdin, and returns what the run gives.
func answerOf(t *testing.T, sh hookShell, text, stdin string) hookAnswer {
	t.Helper()
	cmd := sh.run(t.Context(), text)
	cmd.Env = append(env(), "PATH="+systemPath)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	needStarts(t, stderr.Bytes())
	if err != nil && !isExit(err) {
		t.Fatal(err)
	}
	return hookAnswer{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

// TestHookCommandKeepsTheAnswer compares the status and the output of the command
// with those of its script, when the script decides.
func TestHookCommandKeepsTheAnswer(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	lead := `"` + leadName + `"`
	cases := []struct{ name, hook, stdin, want string }{
		{"a call that passes", keyGuard, hookInput(t, guardBash, f.worktree, commandInput("ls")), pass},
		{
			"a call that the guard refuses", keyGuard,
			hookInput(t, guardBash, f.worktree, commandInput("rm -rf x")), deny,
		},
		{"a message that is allowed", hookSend, sendInput(lead, lead), allow},
	}
	compared := testutil.CountCases(t, 9)
	for _, sh := range hookShells(t) {
		for _, c := range cases {
			t.Run(sh.name+", "+c.name, func(t *testing.T) {
				t.Parallel()
				h := newRefusingHook(t, f.fresh(t), c.hook)
				got := answerOf(t, sh, h.command, c.stdin)
				script := answerOf(t, sh, h.scriptRun(), c.stdin)
				if got != script {
					t.Errorf("the command gives %+v, its script gives %+v", got, script)
				}
				// The decision, so that two runs that decide nothing do not pass.
				decision := pass
				if got.stdout != "" {
					decision = hookOutput(t, c.stdin, []byte(got.stdout))["permissionDecision"]
				}
				if got.status != 0 || decision != c.want {
					t.Errorf("status %d, decision %q, want 0 and %q\n%s", got.status, decision, c.want, got.stderr)
				}
				compared()
			})
		}
	}
}

// TestHookEntriesBlockOnFailure checks that each hook of the settings tells Claude
// Code to block the call when the hook fails.
func TestHookEntriesBlockOnFailure(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(hookMember(), claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	compared := testutil.CountCases(t, 2)
	for _, entry := range readSettings(t, out.Settings).Hooks[eventPreTool] {
		if len(entry.Hooks) == 0 {
			t.Errorf("the entry for %s has no hook", entry.Matcher)
		}
		for _, h := range entry.Hooks {
			if h["onFailure"] != "block" {
				t.Errorf("the hook for %s has onFailure %v, want block", entry.Matcher, h["onFailure"])
			}
		}
		compared()
	}
}

// TestGuardLogInputs checks what the log keeps as the input of a refused call
// of a file tool and of a SendMessage call, and that a reason holds no value
// that the log masks.
func TestGuardLogInputs(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newRefusingHook(t, f, keyGuard)
	send := newRefusingHook(t, f, hookSend)
	protected := f.state + "/refusals-developer.log"
	file := hookInput(t, guardWrite, f.worktree, map[string]string{keyFilePath: protected})
	if got := runGuard(t, g.guardHook, file); got != ruleProtected {
		t.Fatalf("decision = %q, want protected", got)
	}
	cmd := hookProcess(t, send.script)
	if got := runHook(t, cmd, send.stdin); got["permissionDecision"] != deny {
		t.Fatalf("decision = %v, want deny", got)
	}
	// A name that is not text is not logged.
	number := hookProcess(t, send.script)
	if got := runHook(t, number, sendInput("3", `"t-other-RUN"`)); got["permissionDecision"] != deny {
		t.Fatalf("decision = %v, want deny", got)
	}
	command := `A='plain value' B="plainvalue" rm -rf x 1C=plainvalue`
	secret := hookInput(t, guardBash, f.worktree, commandInput(command))
	reason := refusalReason(t, g.guardHook, secret)
	show := "cat '" + filepath.Join(f.task, "log.md") + "'"
	hint := refusalReason(t, g.guardHook, hookInput(t, guardBash, f.worktree, commandInput(show)))
	if hint != ruleTaskRead+": Read task files with the Read tool, one file per call." {
		t.Errorf("reason of a shown task file = %q", hint)
	}
	lines := readRefusals(t, protected)
	got := make([]string, 0, len(lines))
	for _, r := range lines {
		got = append(got, r.Tool+" "+r.Rule+" "+r.Input)
	}
	want := []string{
		"Write protected " + protected[:min(len(protected), refusalInput)],
		"SendMessage recipient t-other-RUN",
		"SendMessage recipient ",
		"Bash destructive A=*** B=*** rm -rf x 1C=***",
		"Bash " + ruleTaskRead + " " + show[:min(len(show), refusalInput)],
	}
	if !slices.Equal(got, want) {
		t.Errorf("log = %q, want %q", got, want)
	}
	if strings.Contains(reason, "plain value") || strings.Contains(reason, "plainvalue") {
		t.Errorf("reason = %q holds a masked value", reason)
	}
}
