// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// batchProgram gives each hook input of its standard input to main of the guard
// script at its first argument, in one python3 process, and prints a JSON list
// with the output and the error of each call, the number of times that the call
// listed a folder, and the number of characters of the paths that it built with
// os.path.join. It is a driver of the tests: the guard script does not know it,
// and the hook runs one call in one process.
//
// A call must not see another one, so each call starts with the state that a
// new process has: the record of a lone cd is dropped, the results that the script
// keeps for one call are forgotten, the standard input and
// the standard output are new, and the time limit starts again. The signal of
// the limit raises an error here, so that one call that does not end fails its
// case and not the others. Any error of main, also SystemExit, is the error of
// the case, as a nonzero exit of the process is for a hook. The alarm that the
// script sets when it loads is off (see loadGuard), and each call sets it again.
// The constants of
// the script (MEMBER, SESSION, STATE) and the environment do not change between
// calls, as they do not between two processes of one fixture.
const batchProgram = loadGuard + `import contextlib, io, os, time
inputs = json.load(sys.stdin)


def too_slow(signum, frame):
    raise TimeoutError("the guard ran past its time limit")


def note_list(event, args):
    if event in ("os.scandir", "os.listdir"):
        listed.append(event)


def note_join(*parts):
    path = join(*parts)
    built.append(len(path))
    return path


join = os.path.join
listed, built = [], []
caches = [value for value in vars(guard).values() if hasattr(value, "cache_clear")]
os.path.join = note_join
sys.addaudithook(note_list)
signal.signal(signal.SIGALRM, too_slow)
results = []
for text in inputs:
    guard.drop(guard.record_path())
    for kept in caches:
        kept.cache_clear()
    listed.clear()
    built.clear()
    sys.stdin, out, error = io.StringIO(text), io.StringIO(), ""
    signal.alarm(guard.TIME_LIMIT)
    limit = signal.getitimer(signal.ITIMER_REAL)[0]
    start = time.process_time()
    try:
        with contextlib.redirect_stdout(out):
            guard.main()
    except BaseException as exc:
        error = repr(exc)
    results.append({"stdout": out.getvalue(), "error": error, "lists": len(listed), "built": sum(built),
                    "limit": limit, "cpu": time.process_time() - start})
sys.stdin = sys.__stdin__
print(json.dumps(results))
`

// batchResult is what batchProgram returns for one call: what main printed, the
// error that it raised, how many times it listed a folder, how many characters
// the paths have that it built, the seconds that the call had at its start, and
// the seconds of a processor that it used.
type batchResult struct {
	Stdout string  `json:"stdout"`
	Error  string  `json:"error"`
	Lists  int     `json:"lists"`
	Built  int     `json:"built"`
	Limit  float64 `json:"limit"`
	CPU    float64 `json:"cpu"`
}

// runBatch runs the guard script with each of inputs in one process and returns
// one result for each of them. extraEnv is as in env.
func runBatch(t *testing.T, script string, inputs []string, extraEnv ...string) []batchResult {
	t.Helper()
	data, err := json.Marshal(inputs)
	if err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: python3 on the test hook
	cmd := exec.CommandContext(t.Context(), python(t), "-I", "-c", batchProgram, script)
	var stderr bytes.Buffer
	cmd.Env, cmd.Stdin, cmd.Stderr = env(extraEnv...), bytes.NewReader(data), &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("batch run of %s: %v\n%s", script, err, stderr.String())
	}
	var results []batchResult
	err = json.Unmarshal(out, &results)
	if err != nil {
		t.Fatalf("batch run of %s printed %q: %v", script, out, err)
	}
	return results
}

var errGuardStopped = errors.New("the guard stopped")

// decision returns the decision of the call of result, as decide does for a
// process, or the error of the call. A call that is too slow for a team is an error.
func (r batchResult) decision() (string, error) {
	return r.decisionWithin(productLimit)
}

// decisionWithin is decision with a limit on the seconds of a processor.
func (r batchResult) decisionWithin(limit float64) (string, error) {
	if r.Error != "" {
		return "", fmt.Errorf("%w with %s", errGuardStopped, r.Error)
	}
	err := inTime(r.CPU, limit)
	if err != nil {
		return "", err
	}
	return decisionOf([]byte(r.Stdout))
}

// fakeGuard is a guard script of a few lines for the tests of the driver. A
// call says what to do in its field "what"; the "mark" calls leave a mark in
// the record file, which the driver must drop before each call.
const fakeGuard = `import json, os, sys, time
TIME_LIMIT = 1
MARK = os.path.join(os.path.dirname(__file__), "mark")
DENY = {"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny",
                               "permissionDecisionReason": "shell: x"}}


def record_path():
    return MARK


def drop(path):
    if os.path.exists(path):
        os.unlink(path)


def main():
    what = json.load(sys.stdin)["what"]
    if what == "mark":
        open(MARK, "w").close()
    elif what == "marked" and os.path.exists(MARK):
        print(json.dumps(DENY))
    elif what == "deny":
        print(json.dumps(DENY))
    elif what == "raise":
        raise KeyError("boom")
    elif what == "exit":
        sys.exit(0)
    elif what == "text":
        print("not json")
    elif what == "two":
        print(json.dumps(DENY) + "\n" + json.dumps(DENY))
    elif what == "event":
        print(json.dumps({"hookSpecificOutput": {"hookEventName": "Other", "permissionDecision": "deny"}}))
    elif what == "allow":
        print(json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "allow"}}))
    elif what == "hang":
        while True:
            pass
    elif what == "work":
        end = time.process_time() + 0.4
        while time.process_time() < end:
            pass
    elif what == "wait":
        time.sleep(0.4)
`

// TestSlowCalls checks that a call that uses too much time of a processor is an error,
// in the batch run and in a run of one process, and that a call that only waits is not.
// The fake calls work for a short time, so their limit is smaller than productLimit.
func TestSlowCalls(t *testing.T) {
	t.Parallel()
	const small = 0.1
	script := filepath.Join(t.TempDir(), "guard.py")
	writeScript(t, script, []byte(fakeGuard))
	results := runBatch(t, script, []string{`{"what": "work"}`, `{"what": "wait"}`})
	batch := func(r batchResult, limit float64) error {
		_, err := r.decisionWithin(limit)
		return err
	}
	process := func(code string, limit float64) error {
		_, err := hookOutputWithin(shellCommand(t, code, os.Getenv("PATH")), limit)
		return err
	}
	const work = `python3 -I -c 'import time
while time.process_time() < 0.4: pass'`
	_, atLimit := batchResult{CPU: productLimit}.decision()
	compared := testutil.CountCases(t, 7)
	for _, c := range []struct {
		name string
		err  error
		want error
	}{
		{"a batch call that works", batch(results[0], small), errSlow},
		{"the same call with the limit of the product", batch(results[0], productLimit), nil},
		{"a batch call that waits", batch(results[1], small), nil},
		{"a decision at the limit of the product", atLimit, errSlow},
		{"a process that works", process(work, small), errSlow},
		{"the same process with the limit of the product", process(work, productLimit), nil},
		{"a process that waits", process("sleep 0.4", small), nil},
	} {
		compared()
		if !errors.Is(c.err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, c.err, c.want)
		}
	}
}

// TestBatchDriver checks the driver of the batch run with a fake guard: the
// decision of each call, and the error of each kind of call that fails, which
// must not change the next call.
func TestBatchDriver(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	script := filepath.Join(dir, "guard.py")
	err := os.WriteFile(script, []byte(fakeGuard), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		what, want, wantError string
	}{
		{what: "none", want: pass},
		{what: deny, want: ruleShell},
		{what: "none", want: pass},
		{what: "mark", want: pass},
		{what: "marked", want: pass},
		{what: "raise", wantError: "KeyError"},
		{what: "exit", wantError: "SystemExit"},
		{what: "text", wantError: "invalid character"},
		{what: "two", wantError: "after top-level value"},
		{what: "event", wantError: "PreToolUse"},
		{what: "allow", wantError: "must deny"},
		{what: "hang", wantError: "TimeoutError"},
		{what: deny, want: ruleShell},
	}
	inputs := make([]string, len(cases))
	for i, c := range cases {
		inputs[i] = fmt.Sprintf(`{"what": %q}`, c.what)
	}
	results := runBatch(t, script, inputs)
	for i, c := range cases {
		t.Run(fmt.Sprintf("%02d %s", i, c.what), func(t *testing.T) {
			t.Parallel()
			got, err := results[i].decision()
			switch {
			case c.wantError == "" && err != nil:
				t.Errorf("error %v, want decision %q", err, c.want)
			case c.wantError == "" && got != c.want:
				t.Errorf("decision = %q, want %q", got, c.want)
			case c.wantError != "" && (err == nil || !strings.Contains(err.Error(), c.wantError)):
				t.Errorf("decision %q, error %v, want an error with %q", got, err, c.wantError)
			default:
			}
		})
	}
}

// batchSampleStep is a call of TestGuardBatchMatchesHook: the folder of the
// shell and the command, with the placeholders of the fixture.
type batchSampleStep struct{ cwd, command string }

// batchSampleStride is the distance of the generated forms that the sample
// takes, and batchSampleCalls the number of calls that results: the 3 calls of
// the record and a form for each stride of the 6397 forms. At least
// batchSampleDecisions different decisions must be in the sample.
const (
	batchSampleStride    = 97
	batchSampleCalls     = 3 + 66
	batchSampleDecisions = 4
)

// batchSample returns the calls that the batch run and the hook run both
// judge: a lone cd that leaves a record and the command that the record would
// refuse (twice, so that a record that outlives one call shows in the second),
// and every batchSampleStride form of the generated cases.
func batchSample(forms []formCase) []batchSampleStep {
	const stride = batchSampleStride
	steps := []batchSampleStep{{wt, enterInner}, {wt, gitStatus}, {wt, gitStatus}}
	for i := 0; i < len(forms); i += stride {
		steps = append(steps, batchSampleStep{wt, forms[i].form})
	}
	return steps
}

// TestGuardBatchMatchesHook runs a fixed sample of the generated forms and of
// the record of a lone cd with the batch run and with one process for each call
// on the same hook, and compares the decisions. The hook run starts each call
// with no record, as the batch run does.
func TestGuardBatchMatchesHook(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	g := newGuardHook(t, f, memberDev)
	steps := batchSample(generatedForms(t, g))
	inputs := make([]string, len(steps))
	for i, s := range steps {
		inputs[i] = hookInput(t, guardBash, f.expand(s.cwd), commandInput(f.expand(s.command)))
	}
	results := runBatch(t, g.script, inputs)
	compared := testutil.CountCases(t, batchSampleCalls)
	decisions := map[string]bool{}
	for i, s := range steps {
		err := os.Remove(filepath.Join(f.state, recordName))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		want := runGuard(t, g, inputs[i])
		got, err := results[i].decision()
		if err != nil || got != want {
			t.Errorf("call %d %q: batch decision %q (%v), hook decision %q", i, s.command, got, err, want)
		}
		compared()
		decisions[want] = true
	}
	if len(decisions) < batchSampleDecisions {
		t.Errorf("the sample has %d decisions %v, want at least %d", len(decisions), decisions, batchSampleDecisions)
	}
}
