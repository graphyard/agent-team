// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	lintScript = repoRoot + "/scripts/lint.sh"

	// waitHelp is the place that says what to do when the linter reaches a limit.
	waitHelp = "section 3 of docs/80-development/10-static-analysis.md"
)

// lintRun is a run of scripts/lint.sh with a stand-in for the linter, which
// writes its folder and its arguments into the file calls.
type lintRun struct {
	dir, calls string
}

// newLintRun makes the folder of a run. The linter runs the shell code after it
// wrote its call. The programs of the PATH are only those in bin/.
func newLintRun(t *testing.T, linter string) lintRun {
	t.Helper()

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	r := lintRun{dir: dir, calls: filepath.Join(dir, "calls")}
	writeFile(t, filepath.Join(dir, "internal", "tools", "go.mod"), "", 0o600)
	r.program(t, "linter", `echo "$PWD $*" >>'`+r.calls+"'\n"+linter)

	return r
}

// program writes a program of the PATH.
func (r lintRun) program(t *testing.T, name, code string) {
	t.Helper()
	writeFile(t, filepath.Join(r.dir, "bin", name), "#!/bin/sh\n"+code+"\n", 0o700)
}

// link puts a program of the system on the PATH.
func (r lintRun) link(t *testing.T, name string) {
	t.Helper()

	path, err := exec.LookPath(name)
	if err != nil {
		t.Skipf("the system has no %s: %v", name, err)
	}

	err = os.Symlink(path, filepath.Join(r.dir, "bin", name))
	if err != nil {
		t.Fatal(err)
	}
}

// run runs the script with args and returns its exit status and its output.
func (r lintRun) run(t *testing.T, args ...string) run {
	t.Helper()

	//nolint:gosec // The test runs the script of this repository.
	cmd := exec.CommandContext(t.Context(), "/bin/sh", append([]string{absPath(t, lintScript)}, args...)...)
	cmd.Dir = r.dir
	cmd.Env = []string{"PATH=" + filepath.Join(r.dir, "bin")}

	out, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		t.Fatalf("run the script: %v", err)
	}

	return run{string(out), cmd.ProcessState.ExitCode()}
}

// clock makes a date that prints the next of times at each call.
func (r lintRun) clock(t *testing.T, times ...string) {
	t.Helper()

	file := filepath.Join(r.dir, "times")
	writeFile(t, file, strings.Join(times, "\n")+"\n", 0o600)
	r.program(t, "date", `{ read -r now; rest=; while read -r line; do rest="$rest$line
"; done; } <'`+file+`'; printf '%s' "$rest" >'`+file+`'; echo "$now"`)
}

// TestLintScript checks the two runs of the linter, the time that each one gets
// and the exit status, with a stand-in for the clock and for timeout.
func TestLintScript(t *testing.T) {
	t.Parallel()

	const (
		root  = " run ./..."
		tools = "/internal/tools run --config ../../.golangci.yml ./..."
		limit = "900"
		both  = "limit 870\nlimit 840\n"
	)

	cases := []struct {
		name, linter string
		times        []string
		noTimeout    bool
		status       int
		calls        []string
		want         string
	}{
		{"both pass", "", []string{"100", "130", "160"}, false, 0, []string{root, tools}, both},
		{"the first fails", "exit 1", []string{"100", "130"}, false, 1, []string{root}, "limit 870\n"},
		{
			"the second fails", `case $PWD in */tools) exit 3 ;; esac`,
			[]string{"100", "130", "160"},
			false, 3,
			[]string{root, tools},
			both,
		},
		// timeout reads 0 as no limit.
		{
			"no time is left", "",
			[]string{"100", "1000", "2000"},
			false, 0,
			[]string{root, tools},
			"limit 1\nlimit 1\n",
		},
		{
			"no timeout", "",
			[]string{"100"},
			true, 0,
			[]string{root, tools},
			"lint: no timeout on the PATH: the linter runs with no limit on its time\n",
		},
	}
	compared := countCases(t, 5)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			r := newLintRun(t, c.linter)
			r.clock(t, c.times...)

			if !c.noTimeout {
				r.program(t, "timeout", `shift; echo "limit $1"; shift; exec "$@"`)
			}

			got := r.run(t, "bin/linter", limit)
			if got.status != c.status || got.out != c.want {
				t.Errorf("exit %d and %q, want %d and %q", got.status, got.out, c.status, c.want)
			}

			if calls := strings.ReplaceAll(readText(t, r.calls), r.dir, ""); calls != strings.Join(c.calls, "\n")+"\n" {
				t.Errorf("the linter ran %q, want %q", calls, c.calls)
			}
		})
	}
}

// TestLintScriptLimit gives the script a linter that never ends.
func TestLintScriptLimit(t *testing.T) {
	t.Parallel()

	r := newLintRun(t, "exec sleep 600")
	for _, name := range []string{"date", "sleep", "timeout"} {
		r.link(t, name)
	}

	got := r.run(t, "bin/linter", "1")
	for _, want := range []string{"lint: the linter did not end in 1 seconds", "hold the lock", waitHelp} {
		if got.status != 1 || !strings.Contains(got.out, want) {
			t.Errorf("exit %d and %q, want exit 1 and %q", got.status, got.out, want)
		}
	}
}

func TestLintScriptArguments(t *testing.T) {
	t.Parallel()

	const linter = "bin/linter"

	cases := [][]string{
		{},
		{linter},
		{linter, ""},
		{linter, "0"},
		{linter, "-1"},
		{linter, "15m"},
		{linter, "900", "more"},
	}
	compared := countCases(t, 7)

	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			defer compared()

			r := newLintRun(t, "")

			got := r.run(t, args...)
			if got.status != 2 || !strings.HasPrefix(got.out, "usage: lint.sh ") || readText(t, r.calls) != "" {
				t.Errorf("exit %d and %q, calls %q; want exit 2, the usage and no call", got.status, got.out,
					readText(t, r.calls))
			}
		})
	}
}

// TestMakeLintHasALimit checks the limit of make lint, and that no target runs
// the linter without it.
func TestMakeLintHasALimit(t *testing.T) {
	t.Parallel()

	cmd := exec.CommandContext(t.Context(), "make", "-n", "lint")
	cmd.Dir = repoRoot

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make -n lint: %v\n%s", err, out)
	}

	lines := strings.Split(string(out), "\n")
	if want := "sh scripts/lint.sh bin/agent-team-lint 900"; !slices.Contains(lines, want) {
		t.Errorf("make lint does not run %q:\n%s", want, out)
	}

	if text := readText(t, makefile); strings.Contains(text, "$(LINT) run") {
		t.Error("the Makefile runs the linter without scripts/lint.sh")
	}
}

// TestLintWaitsForAnotherRun checks the setting with which the linter waits for
// the lock and does not fail after 5 seconds.
func TestLintWaitsForAnotherRun(t *testing.T) {
	t.Parallel()

	var config struct {
		Run map[string]any `yaml:"run"`
	}

	err := yaml.Unmarshal([]byte(readText(t, repoRoot+"/.golangci.yml")), &config)
	if err != nil {
		t.Fatal(err)
	}

	if wait, ok := config.Run["allow-serial-runners"].(bool); !ok || !wait {
		t.Errorf("allow-serial-runners is %v, want true", config.Run["allow-serial-runners"])
	}
}

// TestSeededLintLimit holds the lock of the linter in a temporary folder of its
// own, so that no other run waits. The run must end at its limit, and the error
// must say why.
func TestSeededLintLimit(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	lock, err := os.Create(filepath.Join(dir, "golangci-lint.lock")) //nolint:gosec // A folder of the test.
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = lock.Close() }() //nolint:errcheck // The test only holds the lock.

	err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}

	_, err = lintViolations(t, time.Second, "TMPDIR="+dir)
	if !errors.Is(err, errLintLimit) {
		t.Fatalf("err = %v, want %v", err, errLintLimit)
	}

	for _, want := range []string{"did not end in 1s", "hold the lock", waitHelp} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error %q does not have %q", err, want)
		}
	}
}
