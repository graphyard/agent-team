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

	"github.com/graphyard/agent-team/internal/testutil"
)

// systemPath is a PATH with the programs of the system, on Linux and macOS.
const systemPath = "/usr/bin:/bin"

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

// newRefusingHook builds the hook name, "guard" or "send-message".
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
// the settings entry, which does not stop the call. So must the last end of the guard,
// at most 5 seconds behind its time limit.
func TestTimeLimitOfHooks(t *testing.T) {
	t.Parallel()
	out, err := guardMap(newGuardFixture(t), memberDev)
	if err != nil {
		t.Fatal(err)
	}
	for name, script := range map[string][]byte{keyGuard: out.Guard, "send-message": out.Hook} {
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
		"send-message of the settings": newRefusingHook(t, f.fresh(t), "send-message").script,
		"send-message alone":           writeHook(t, developer, []string{leadName}),
		"send-message in a quoted dir": quotedHook(t).script,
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
			const python = "command -p python3 "
			if !strings.HasPrefix(h.command, python) {
				t.Fatalf("command %q does not start with %q", h.command, python)
			}
			return shellCommand(t, strings.Replace(h.command, python, "command -p python3-missing ", 1), systemPath)
		}, 2, false},
		{"another python3 first on the PATH", func(t *testing.T, h refusingHook) *exec.Cmd {
			t.Helper()
			return shellCommand(t, h.command, fakePython(t)+":"+systemPath)
		}, 0, false},
		{"a script that runs past its time limit", slowScript, 2, true},
	}
}

// TestHooksFailClosed runs the settings command of each generated hook with sh
// -c when the script or python3 cannot run, when it runs too long, and with a
// python3 first on the PATH that decides nothing. Each run stops the call, with
// a log that it can write and with one that it cannot write.
func TestHooksFailClosed(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 20)
	for _, hook := range []string{keyGuard, "send-message"} {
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
					checkFault(t, h, fa, log)
				})
			}
		}
	}
}

// checkFault runs h with the fault fa. It checks the log at log, when the run
// can write one.
func checkFault(t *testing.T, h refusingHook, fa fault, log string) {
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
		expectExit(t, cmd, h.stdin, fa.status)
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

// expectExit runs cmd with stdin and checks its exit status. A hook with a
// time limit gets no end of its input, so that it waits.
func expectExit(t *testing.T, cmd *exec.Cmd, stdin string, status int) {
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

// TestGuardLogInputs checks what the log keeps as the input of a refused call
// of a file tool and of a SendMessage call, and that a reason holds no value
// that the log masks.
func TestGuardLogInputs(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newRefusingHook(t, f, keyGuard)
	send := newRefusingHook(t, f, "send-message")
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
