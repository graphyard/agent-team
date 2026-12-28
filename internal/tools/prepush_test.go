// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	// liveCall is the call of the hook that runs the two live git tests of the guard.
	liveCall = `go test -tags live -count=1 -timeout 30m -v -run ^TestLiveGuardGit(Commands|Forms)$ ./internal/claude`

	// liveOutput is the code of the fake go for a run in which the two tests pass.
	liveOutput = `printf -- '--- PASS: TestLiveGuardGit%s (0.01s)\n' Commands Forms`

	origin     = "origin"
	mainBranch = "main"
)

// onLiveRun is the code of the fake go that runs code for the live tests, and not for
// the go env of the hook.
func onLiveRun(code string) string {
	return `[ "$target" = env ] || { ` + code + `; }`
}

// newPushFixture is a hook fixture with a remote that has its main branch and the
// branch old.
func newPushFixture(t *testing.T) *fixture {
	t.Helper()

	f := newHookFixture(t)

	err := os.Chmod(filepath.Join(f.repo, ".githooks", "pre-push"), 0o700) //nolint:gosec // git runs the hook.
	if err != nil {
		t.Fatal(err)
	}

	f.script = filepath.Join(f.root, "push")
	writeFile(t, f.script, "exec git push \"$@\"\n", 0o600)
	f.fake(t, "go", onLiveRun(liveOutput))

	remote := filepath.Join(f.root, "remote.git")
	f.git(t, "init", "-q", "--bare", "-b", mainBranch, remote)
	f.git(t, "remote", "add", origin, remote)
	f.git(t, "push", "-q", "-u", origin, mainBranch, "main:old")

	return f
}

// commitFile commits a new file at path in the fixture repository.
func (f *fixture) commitFile(t *testing.T, path string) {
	t.Helper()
	writeFile(t, filepath.Join(f.repo, path), "new\n", 0o600)
	f.git(t, "add", ".")
	f.git(t, "commit", "-q", "-m", "add "+path)
}

// hideChanges gives the repository settings of a user with which a plain git diff
// --quiet finds no change.
func (f *fixture) hideChanges(t *testing.T) {
	t.Helper()
	f.git(t, "config", "diff.external", "true")
	f.git(t, "config", "diff.trustExitCode", "true")
}

// checkRuns returns the calls of make test and of the live tests in the run.
func (f *fixture) checkRuns(t *testing.T) []string {
	t.Helper()

	return slices.DeleteFunc(calls(readRecords(t, f.calls)), func(call string) bool {
		return call != liveCall && !strings.HasSuffix(call, " test")
	})
}

type pushCase struct {
	name string
	// make changes the repository, and returns the arguments of git push.
	make func(t *testing.T, f *fixture) []string
	// live is the call of the live tests, or empty.
	live string
}

const guardFile = "internal/claude/testdata/new"

func pushCases() []pushCase {
	return []pushCase{
		{"the guard changes", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, guardFile)

			return []string{origin, mainBranch}
		}, liveCall},
		{"the guard changes before the last commit", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, guardFile)
			f.commitFile(t, "other")

			return []string{origin, mainBranch}
		}, liveCall},
		{"the guard changes and the user has a diff program", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, guardFile)
			f.hideChanges(t)

			return []string{origin, mainBranch}
		}, liveCall},
		{"another file changes", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, "internal/claude2/file")

			return []string{origin, mainBranch}
		}, ""},
		{"a new branch", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, "other")

			return []string{origin, "main:new"}
		}, liveCall},
		{"a commit of the remote that the clone does not have", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, "other")

			clone := filepath.Join(f.root, "clone")
			f.git(t, "clone", "-q", filepath.Join(f.root, "remote.git"), clone)
			f.git(t, "-C", clone, "commit", "-q", "--allow-empty", "-m", "unknown")
			f.git(t, "-C", clone, "push", "-q", origin, mainBranch)

			return []string{"--force", origin, mainBranch}
		}, liveCall},
		{"only a deletion", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, guardFile)

			return []string{origin, ":old"}
		}, ""},
		{"the second ref changes the guard", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, "other")
			f.git(t, "branch", "first")
			f.commitFile(t, guardFile)

			return []string{origin, "first:main", "main:old"}
		}, liveCall},
		{"a deletion and a change of the guard", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.commitFile(t, guardFile)

			return []string{origin, ":old", mainBranch}
		}, liveCall},
	}
}

// TestPrePushHookRunsLiveGuardTests pushes with git, so git writes the input of the
// hook.
func TestPrePushHookRunsLiveGuardTests(t *testing.T) {
	t.Parallel()

	compared := countCases(t, 9)

	for _, tc := range pushCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			f := newPushFixture(t)

			got := f.check(t, f.repo, tc.make(t, f)...)
			if got.status != 0 {
				t.Fatalf("exit %d:\n%s", got.status, got.out)
			}

			f.assertLive(t, tc.live)
		})
	}
}

// assertLive fails t unless the hook ran the tests one time, and then the live tests
// when live is their call. Each run gets the clean environment, and the hook leaves no
// temporary file.
func (f *fixture) assertLive(t *testing.T, live string) {
	t.Helper()

	want := []string{"make --no-print-directory fmt-check lint mdlint modcheck test"}
	if live != "" {
		want = append(want, live)
	}

	if got := f.checkRuns(t); !slices.Equal(got, want) {
		t.Fatalf("runs %q, want %q", got, want)
	}

	for _, record := range readRecords(t, f.calls) {
		assertCleanEnv(t, record)
	}

	left, err := filepath.Glob(filepath.Join(f.tmp, "tmp.*"))
	if err != nil || len(left) != 0 {
		t.Errorf("the hook left the files %q, %v", left, err)
	}
}

// TestPrePushHookWithoutInput runs the hook as make push does, with no remote.
func TestPrePushHookWithoutInput(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, file string
		upstream   bool
		live       string
	}{
		{"the guard changed after the upstream", guardFile, true, liveCall},
		{"another file changed after the upstream", "other", true, ""},
		{"no upstream", "other", false, liveCall},
	}
	compared := countCases(t, 3)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			f := newPushFixture(t)
			f.commitFile(t, tc.file)

			if !tc.upstream {
				f.git(t, "branch", "--unset-upstream")
			}

			got := f.hook(t)
			if got.status != 0 {
				t.Fatalf("exit %d:\n%s", got.status, got.out)
			}

			f.assertLive(t, tc.live)
		})
	}
}

// TestPrePushHookSkipsLiveGuardTests pushes a change of the guard whose commit has a
// matching tested note.
func TestPrePushHookSkipsLiveGuardTests(t *testing.T) {
	t.Parallel()

	f := newPushFixture(t)
	push := f.script
	f.commitFile(t, guardFile)

	if got := f.hook(t); got.status != 0 {
		t.Fatalf("exit %d:\n%s", got.status, got.out)
	}

	f.script = push

	got := f.check(t, f.repo, origin, mainBranch)
	if got.status != 0 || !strings.Contains(got.out, "a tested note matches") {
		t.Fatalf("exit %d:\n%s", got.status, got.out)
	}

	f.assertLive(t, liveCall)
}

// TestPrePushHookStopsBeforeLiveGuardTests checks that the live tests do not run when
// the push already has to stop.
func TestPrePushHookStopsBeforeLiveGuardTests(t *testing.T) {
	t.Parallel()

	const baseline = ".coverage-baseline.json"

	const raise, raised = `[ "$target" != test ] || echo up >>` + baseline, "coverage baseline raised"

	cases := []struct {
		name, code, want string
		hidden           bool
	}{
		{"a check failed", `[ "$target" != test ] || exit 3`, "the checks failed", false},
		{"the coverage went up", raise, raised, false},
		{"the coverage went up and the user has a diff program", raise, raised, true},
	}
	compared := countCases(t, 3)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			f := newPushFixture(t)
			f.fake(t, fakeMake, tc.code)
			f.commitFile(t, baseline)
			f.commitFile(t, guardFile)

			if tc.hidden {
				f.hideChanges(t)
			}

			got := f.check(t, f.repo, origin, mainBranch)
			if got.status == 0 || !strings.Contains(got.out, tc.want) {
				t.Errorf("exit %d, want a stop with %q:\n%s", got.status, tc.want, got.out)
			}

			f.assertLive(t, "")
		})
	}
}

// TestPrePushHookStopsForLiveGuardTests checks that the hook stops the push unless
// the two live tests ran and passed.
func TestPrePushHookStopsForLiveGuardTests(t *testing.T) {
	t.Parallel()

	const one = `echo '--- PASS: TestLiveGuardGitCommands (0.01s)'`

	cases := []struct{ name, code, want string }{
		{"a test fails", liveOutput + `; echo "seeded failure"; exit 1`, "seeded failure"},
		{"one test ran", one, "1 of the 2 live git tests"},
		{"a test was skipped", one + `; echo '--- SKIP: TestLiveGuardGitForms (0.01s)'`, "1 of the 2"},
		{"no test ran", `echo "testing: warning: no tests to run"`, "0 of the 2"},
		{"only cases passed", one + `; echo '    --- PASS: TestLiveGuardGitForms/add (0.01s)'`, "1 of the 2"},
	}
	compared := countCases(t, 5)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			f := newPushFixture(t)
			f.fake(t, "go", onLiveRun(tc.code))
			f.commitFile(t, guardFile)

			before := f.git(t, "ls-remote", origin)

			got := f.check(t, f.repo, origin, mainBranch)
			if got.status == 0 || !strings.Contains(got.out, tc.want) {
				t.Errorf("exit %d, want a stop with %q:\n%s", got.status, tc.want, got.out)
			}

			if after := f.git(t, "ls-remote", origin); after != before {
				t.Errorf("the push changed the remote:\n%s\nbefore:\n%s", after, before)
			}

			log := readText(t, filepath.Join(f.repo, ".git", "pre-push-failed.log"))
			if !strings.Contains(log, tc.want) {
				t.Errorf("the log does not have %q:\n%s", tc.want, log)
			}
		})
	}
}
