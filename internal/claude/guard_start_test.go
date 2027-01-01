// Copyright 2027 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// failedStart returns the first line of out in which a program says that it cannot
// start another one or a thread, or "". bash, git, find, xargs and sort then give the
// text of the system, for no free process or no free memory. dash says "Cannot fork",
// and Python, which runs the guard, says that it cannot start the thread of its
// watchdog.
// A line of bash with "retry" is no failed start: bash tries again, and prints a line
// without it when it gives up.
func failedStart(out []byte) string {
	texts := []string{
		"Resource temporarily unavailable", "Cannot allocate memory", "Cannot fork",
		"unable to start watchdog thread",
	}
	// A search by line: a regular expression is slow on the output of a run with -race.
	for line := range strings.Lines(string(out)) {
		if strings.Contains(line, "fork: retry:") {
			continue
		}
		for _, text := range texts {
			if strings.Contains(line, text) {
				return strings.TrimSuffix(line, "\n")
			}
		}
	}
	return ""
}

// needStarts fails t when out, which holds the errors of a run, says that a program or a
// thread did not start. Such a run does less than it says, and a check reads that as its
// effect.
func needStarts(t *testing.T, out []byte) {
	t.Helper()
	if line := failedStart(out); line != "" {
		t.Fatalf("a program or a thread did not start, so the run did not do all that it should: %s", line)
	}
}

// startedOutput returns what cmd writes to its standard output, and fails t when a
// program of cmd did not start. Its error holds what cmd writes to its standard error.
func startedOutput(t *testing.T, cmd *exec.Cmd) ([]byte, error) {
	t.Helper()
	var errs bytes.Buffer
	cmd.Stderr = &errs
	out, err := cmd.Output()
	needStarts(t, errs.Bytes())
	if err != nil {
		err = fmt.Errorf("%w\n%s", err, errs.String())
	}
	return out, err
}

// TestFailedStart gives failedStart the lines that bash, dash, git, find and Python print
// when a program or a thread cannot start, and lines of a run that goes on.
func TestFailedStart(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 11)
	for line, failed := range map[string]bool{
		// bash tries again after this line, and the try can work.
		"/usr/bin/bash: fork: retry: Resource temporarily unavailable":           false,
		"/usr/bin/bash: fork: Resource temporarily unavailable":                  true,
		"bash: fork: Cannot allocate memory":                                     true,
		"/usr/bin/dash: 1: Cannot fork":                                          true,
		"error: cannot fork() for rm -f x '.': Resource temporarily unavailable": true,
		"find: cannot fork: Resource temporarily unavailable":                    true,
		"fatal: grep: failed to create thread: Resource temporarily unavailable": true,
		"RuntimeError: unable to start watchdog thread":                          true,
		"rm: cannot remove 'x': No such file or directory":                       false,
		"bash: x: command not found":                                             false,
		"bash: line 1: /etc/hostname: Permission denied":                         false,
	} {
		want := ""
		if failed {
			want = line
		}
		compared()
		if got := failedStart([]byte("before\n" + line + "\nafter\n")); got != want {
			t.Errorf("failedStart(%q) = %q, want %q", line, got, want)
		}
	}
}

// TestRunErrorsNameTheCause takes the error of a run that fails from each runner that
// returns one, and of a hook that takes more than its time. Each error holds what the
// run wrote to its standard error, which names the cause.
func TestRunErrorsNameTheCause(t *testing.T) {
	t.Parallel()
	const fails = "echo the cause >&2; exit 2"
	hook := func(command string, limit float64) error {
		_, err := hookOutputWithin(shellCommand(t, command, systemPath), limit)
		return err
	}
	_, started := startedOutput(t, shellCommand(t, fails, systemPath))
	compared := testutil.CountCases(t, 3)
	for name, err := range map[string]error{
		"a hook that fails":    hook(fails, productLimit),
		"a hook past its time": hook("echo the cause >&2", 0),
		"a run of forms":       started,
	} {
		compared()
		if err == nil || !strings.Contains(err.Error(), "the cause") {
			t.Errorf("%s: the error is %v, want one with the standard error of the run", name, err)
		}
	}
}

// startForm returns a form in which find cannot start its program: the limit leaves no
// free process, and find says so. find has its full path, for a runner with no PATH.
func startForm(t *testing.T) string {
	t.Helper()
	find, err := exec.LookPath("find")
	if err != nil {
		t.Fatal(err)
	}
	return "ulimit -u 1; exec " + find + ` . -maxdepth 0 -exec true \;`
}

// skipRoot skips a test that makes a start of a program fail, when the user is root.
func skipRoot(t *testing.T) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("root starts a program past the limit of ulimit -u, so the test cannot make a start fail; " +
			"run it as another user")
	}
}

// startRunners returns each runner of forms by its name: the drivers of runShells, and
// the other functions that run forms. Each one runs form in the folder dir.
func startRunners() map[string]func(t *testing.T, dir, form string) {
	shells := func(driver, file string) func(*testing.T, string, string) {
		return func(t *testing.T, dir, form string) {
			t.Helper()
			path := filepath.Join(dir, file)
			mkdirs(t, filepath.Join(filepath.Dir(path), "run")) // dumpDriver starts in run.
			writeFile(t, path, form+"\n")
			runShells(t, driver, dir, dir)
		}
	}
	return map[string]func(*testing.T, string, string){
		"formsDriver":    shells(formsDriver, formFolder(0)),
		"layoutDriver":   shells(layoutDriver, filepath.Join(formFolder(0), "form")),
		"dumpDriver":     shells(dumpDriver, filepath.Join(formFolder(0), "form")),
		"setDriver":      shells(setDriver, "script.form0"),
		"recorderDriver": shells(recorderDriver, "script.form0"),
		"runBash": func(t *testing.T, dir, form string) {
			t.Helper()
			runBash(t, dir, []string{"PATH=" + os.Getenv("PATH")}, form)
		},
		"gitRun": func(t *testing.T, dir, form string) {
			t.Helper()
			_, err := gitRun(t, dir, dir, "-c", "alias.x=!exec bash -c '"+form+"'", "x")
			t.Log(err)
		},
		"removalArguments": func(t *testing.T, dir, form string) {
			t.Helper()
			removalArguments(t, []string{form}, dir, dir)
		},
		"recWordsOfBash": func(t *testing.T, _, form string) {
			t.Helper()
			recWordsOfBash(t, []string{form})
		},
		"expectExit": func(t *testing.T, _, form string) {
			t.Helper()
			// find exits with 1.
			//nolint:gosec // G204: the form of the test
			expectExit(t, exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", form), "", 1)
		},
		"bashWords": func(t *testing.T, _, form string) {
			t.Helper()
			bashWords(t, form)
		},
		"bashPrints": func(t *testing.T, _, form string) {
			t.Helper()
			bashPrints(t, form)
		},
		"refusedHere": func(t *testing.T, _, form string) {
			t.Helper()
			refusedHere(t, []string{"bash", "--norc", "--noprofile", "-c", form})
		},
		"runSlow": func(t *testing.T, _, form string) {
			t.Helper()
			// The guard runs the form while it judges a call.
			code := fmt.Sprintf("import subprocess; subprocess.run(['bash', '-c', %q])\n", form)
			runSlow(t, newGuardFixture(t), whileJudging(code), testLimit, "ls")
		},
	}
}

// TestRunnersStopAtAFailedStart gives each runner of forms a form in which a program
// cannot start. Each one fails and says so: such a form has no effect to compare. The
// child has the name of the runner.
func TestRunnersStopAtAFailedStart(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const name, variable = "TestRunnersStopAtAFailedStart", "AGENT_TEAM_RUNNER"
	if runner := testutil.ChildValue(variable); runner != "" {
		t.Run(runner, func(t *testing.T) {
			t.Parallel()
			startRunners()[runner](t, t.TempDir(), startForm(t))
		})
		return
	}
	skipRoot(t)
	compared := testutil.CountCases(t, 14)
	for runner := range startRunners() {
		t.Run(runner, func(t *testing.T) {
			t.Parallel()
			testutil.RequireChildFails(t, name, runner, variable, runner,
				"a program or a thread did not start")
			compared()
		})
	}
}

// TestGroupsStopAtAFailedStart gives each group of forms that run as subtests a form in
// which a program cannot start. The group ends its test, so no comparison reads the form
// that did not run as a decision. The child has the name of the group.
func TestGroupsStopAtAFailedStart(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const name, variable = "TestGroupsStopAtAFailedStart", "AGENT_TEAM_GROUP"
	const wentOn = "the test went on after its group"
	groups := map[string]func(*testing.T, []string) []bool{
		"writesProtected": writesProtected,
		"effects": func(t *testing.T, forms []string) []bool {
			t.Helper()
			return newGitTemplate(t).effects(t, forms)
		},
		"dumpsTaken": func(t *testing.T, forms []string) []bool {
			t.Helper()
			return dumpsTaken(t, newTextTop(t), forms)
		},
	}
	if group := testutil.ChildValue(variable); group != "" {
		t.Run(group, func(t *testing.T) {
			t.Parallel()
			groups[group](t, []string{startForm(t)})
			t.Error(wentOn)
		})
		return
	}
	skipRoot(t)
	compared := testutil.CountCases(t, 3)
	for group := range groups {
		t.Run(group, func(t *testing.T) {
			t.Parallel()
			out, passed := testutil.RunChild(t, "^"+name+"$/^"+group+"$", variable, group)
			if passed || !strings.Contains(out, "did not start") || strings.Contains(out, wentOn) {
				t.Errorf("the child passes: %v, want a group that ends its test at a failed start; output:\n%s",
					passed, out)
			}
			compared()
		})
	}
}
