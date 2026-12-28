// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
)

const (
	checkScript = repoRoot + "/scripts/check-commit.sh"
	cleanScript = repoRoot + "/scripts/clean-env.sh"

	// The fake commands.
	fakeMake = "make"
	fakeGit  = "git"

	// The two calls of git worktree remove.
	plainRemoval  = "plain"
	forcedRemoval = "force"

	notCleanMessage = "the new checkout is not clean"

	// off is the value of GOENV and GOWORK in the clean environment.
	off = "off"
)

// countCases returns the function that a case calls after it compared its
// result. The test fails when the number of calls is not want.
func countCases(t *testing.T, want int32) func() {
	t.Helper()

	var compared atomic.Int32

	t.Cleanup(func() {
		if got := compared.Load(); got != want {
			t.Errorf("compared %d cases, want %d", got, want)
		}
	})

	return func() { compared.Add(1) }
}

func absPath(t *testing.T, path string) string {
	t.Helper()

	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}

	return abs
}

func readText(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path) //nolint:gosec // The test names each path.
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}

	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func writeFile(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err == nil {
		// A process that another test starts now has a copy of each open file until
		// its exec. The system does not run a program that is open for writing: "text
		// file busy". So no process starts while the file is open.
		syscall.ForkLock.RLock()
		err = os.WriteFile(path, []byte(text), mode)
		syscall.ForkLock.RUnlock()
	}

	if err != nil {
		t.Fatal(err)
	}
}

// TestWriteFileBesideStarts writes and runs programs while other goroutines start
// processes. With the lock of writeFile, a pass does not depend on an order of
// events: the lock keeps each start of a process out of the time in which a file is
// open for writing, so no process can have a copy of it. Without the lock, one start
// in that time is enough for a failure, and 640 programs give many of them.
func TestWriteFileBesideStarts(t *testing.T) {
	t.Parallel()

	const writers, programs = 32, 20

	var (
		group  sync.WaitGroup
		failed atomic.Int64
		first  atomic.Pointer[error]
	)

	dir := t.TempDir()
	ran := countCases(t, writers*programs)

	for writer := range writers {
		group.Go(func() {
			for i := range programs {
				name := fmt.Sprintf("%d-%d", writer, i)
				writeProgram(t, dir, name, "exit 0")

				//nolint:gosec // A program of the test.
				err := exec.CommandContext(t.Context(), filepath.Join(dir, name)).Run()
				if err != nil {
					failed.Add(1)
					first.CompareAndSwap(nil, &err)
				}

				ran()
			}
		})
	}

	group.Wait()

	if n := failed.Load(); n != 0 {
		t.Errorf("%d of %d programs failed, the first with: %v", n, writers*programs, *first.Load())
	}
}

// writeProgram writes a program of shell code into the folder bin.
func writeProgram(t *testing.T, bin, name, code string) {
	t.Helper()
	writeFile(t, filepath.Join(bin, name), "#!/bin/sh\n"+code+"\n", 0o700)
}

// linkProgram puts a program of the system into the folder bin. It returns an error
// when the system does not have the program.
func linkProgram(t *testing.T, bin, name string) error {
	t.Helper()

	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("the system has no %s: %w", name, err)
	}

	err = os.Symlink(path, filepath.Join(bin, name))
	if err != nil {
		t.Fatal(err)
	}

	return nil
}

func TestCleanEnv(t *testing.T) {
	t.Parallel()

	kept := []string{
		"HOME=/h o me", "TMPDIR=/tmpdir", "XDG_CACHE_HOME=/xdg", "GOPATH=/gopath", "GOCACHE=/gocache",
		"GOMODCACHE=/gomodcache", "GOTOOLCHAIN=local", "GOPROXY=off", "GOPRIVATE=example.com",
		"GONOSUMDB=example.org", "HTTP_PROXY=http://a", "HTTPS_PROXY=http://b", "NO_PROXY=c",
		"http_proxy=http://d", "https_proxy=http://e", "no_proxy=f",
	}
	dropped := []string{"GOFLAGS=-v", "MAKEFLAGS=-n", "GNUMAKEFLAGS=-n", "CI=1", "OTHER=x", "GOENV=/env", "GOWORK=/w"}
	path := "PATH=" + os.Getenv("PATH")

	cases := []struct {
		name string
		env  []string
		want []string
	}{
		{"set", slices.Concat([]string{path}, kept, dropped), slices.Concat([]string{path}, kept)},
		{"unset", []string{path}, []string{path}},
		{"empty", []string{path, "HOME=", "GOPROXY="}, []string{path}},
	}
	compared := countCases(t, 3)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			//nolint:gosec // The command runs the script of this repository.
			cmd := exec.CommandContext(t.Context(), "sh", "-c", `set -eu; . "$1"; clean env`, "sh",
				absPath(t, cleanScript))
			cmd.Env = tc.env

			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("clean env: %v\n%s", err, out)
			}

			got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
			want := slices.Concat(tc.want, []string{"GOENV=" + off, "GOWORK=" + off})

			slices.Sort(got)
			slices.Sort(want)

			if !slices.Equal(got, want) {
				t.Errorf("environment:\n got %q\nwant %q", got, want)
			}

			compared()
		})
	}
}

func TestPrePushHookUsesCleanEnv(t *testing.T) {
	t.Parallel()

	hook := readText(t, repoRoot+"/.githooks/pre-push")
	if !strings.Contains(hook, "\n. ./scripts/clean-env.sh\n") {
		t.Error("the hook does not source scripts/clean-env.sh")
	}

	for _, copied := range []string{"clean()", "env -i"} {
		if strings.Contains(hook, copied) {
			t.Errorf("the hook has its own %q", copied)
		}
	}
}

// fixture is a repository with two commits, and a folder of commands that
// stand in for make, go and git. Each command records its call.
type fixture struct {
	root, repo, bin, tmp, home, calls, gitCalls, hookRan, realGit, realGo, script string
	// goCalls records each go env and go clean call. The fake go passes them to
	// the real go.
	goCalls string
	// extra is added to the environment of the script.
	extra []string
}

// recorded is the shell code that writes one call of a fake command and the
// state that the call sees.
const recorded = `printf '%s|pwd=%s|head=%s|branch=%s|CI=%s|HOME=%s|XDG=%s|GOPATH=%s|GOCACHE=%s|` +
	`GOMODCACHE=%s|GOFLAGS=%s|MAKEFLAGS=%s|GOENV=%s|GOWORK=%s|GOTOOLCHAIN=%s|TMPDIR=%s\n' "$call" "$PWD" ` +
	`"$(git rev-parse HEAD 2>/dev/null)" "$(git symbolic-ref -q HEAD 2>/dev/null)" "${CI-}" "${HOME-}" ` +
	`"${XDG_CACHE_HOME-}" "${GOPATH-}" "${GOCACHE-}" "${GOMODCACHE-}" "${GOFLAGS-}" "${MAKEFLAGS-}" ` +
	`"${GOENV-}" "${GOWORK-}" "${GOTOOLCHAIN-}" "${TMPDIR-}"`

// noTelemetry turns off the telemetry of the real go, which can else write in
// a temporary folder after the test removes it. The folders are those of Linux
// and of macOS.
const noTelemetry = `for dir in "$HOME/.config" "$HOME/Library/Application Support"; do ` +
	`mkdir -p "$dir/go/telemetry" && echo off >"$dir/go/telemetry/mode"; done`

func newFixture(t *testing.T) *fixture {
	t.Helper()

	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}

	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		root: root, repo: filepath.Join(root, "repo"), bin: filepath.Join(root, "bin"),
		tmp: filepath.Join(root, "tmp dir"), home: filepath.Join(root, "home"),
		calls: filepath.Join(root, "calls"), gitCalls: filepath.Join(root, "git-calls"),
		hookRan: filepath.Join(root, "hook-ran"), realGit: realGit, realGo: realGo, script: absPath(t, checkScript),
		goCalls: filepath.Join(root, "go-calls"),
	}

	for _, dir := range []string{f.repo, f.tmp, f.home, filepath.Join(f.repo, "sub")} {
		err = os.MkdirAll(dir, 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}

	writeFile(t, filepath.Join(f.repo, ".gitignore"), "ignored*\n", 0o600)
	writeFile(t, filepath.Join(f.repo, "file"), "one\n", 0o600)
	writeFile(t, filepath.Join(f.repo, ".githooks", "post-checkout"), "#!/bin/sh\n: >'"+f.hookRan+"'\n", 0o700)
	f.git(t, "init", "-q", "-b", "main")
	f.git(t, "add", ".")
	f.git(t, "commit", "-q", "-m", "first")
	f.git(t, "tag", "-a", "-m", "first", "v1")
	writeFile(t, filepath.Join(f.repo, "file"), "two\n", 0o600)
	f.git(t, "commit", "-q", "-a", "-m", "second")
	f.git(t, "config", "core.hooksPath", ".githooks")

	f.fake(t, fakeMake, "")
	f.fake(t, "go", "")
	f.fake(t, fakeGit, "")

	return f
}

// fake writes the command name. It runs the shell code before its own work, so
// that the code can fail the command or change the state. The code of make and
// go sees the make target, "go", "env" or "clean" in $target.
func (f *fixture) fake(t *testing.T, name, code string) {
	t.Helper()

	var body string

	switch name {
	case fakeMake:
		body = "for target; do :; done\ncall=\"make $*\"\n" + recorded + " >>'" + f.calls + "'\n" + code +
			"\nif [ \"$target\" = mdlint ]; then echo 'Linting: 3 files'; fi\n"
	case "go":
		body = "target=go\nlog='" + f.calls + "'\ncase $1 in env | clean) target=$1; log='" + f.goCalls +
			"' ;; esac\ncall=\"go $*\"\n" + recorded + " >>\"$log\"\n" + code +
			"\ncase $target in env | clean) " + noTelemetry + "; exec '" + f.realGo + "' \"$@\" ;; esac\n"
	default:
		body = "real='" + f.realGit + "'\nprintf '%s\\n' \"$*\" >>'" + f.gitCalls + "'\n" + code +
			"\nexec \"$real\" \"$@\"\n"
	}

	writeFile(t, filepath.Join(f.bin, name), "#!/bin/sh\n"+body, 0o700)
}

func (f *fixture) env() []string {
	return []string{
		"PATH=" + f.bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + f.home, "TMPDIR=" + f.tmp,
		"GOPATH=/gopath", "GOCACHE=/gocache", "GOMODCACHE=/gomodcache",
		"GOFLAGS=-v", "MAKEFLAGS=-n", "CI=", "GOTOOLCHAIN=auto",
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com",
		"GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com",
	}
}

// copyRepoFiles copies files of this repository to the same paths in the fixture
// repository.
func (f *fixture) copyRepoFiles(t *testing.T, files ...string) {
	t.Helper()

	for _, file := range files {
		writeFile(t, filepath.Join(f.repo, file), readText(t, repoRoot+"/"+file), 0o600)
	}
}

// git runs the real git in the repository and returns its trimmed output.
func (f *fixture) git(t *testing.T, args ...string) string {
	t.Helper()

	//nolint:gosec // The test runs git on its own repository.
	cmd := exec.CommandContext(t.Context(), f.realGit, append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = f.repo
	// Not in f.env, which the script under test gets too.
	cmd.Env = append(f.env(), gitConfig(t))

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}

	return strings.TrimSpace(string(out))
}

// run is the result of one run of the script.
type run struct {
	out    string
	status int
}

// check runs the script in dir.
func (f *fixture) check(t *testing.T, dir string, args ...string) run {
	t.Helper()

	//nolint:gosec // The test runs the script with its own arguments.
	cmd := exec.CommandContext(t.Context(), "sh", append([]string{f.script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(f.env(), f.extra...)

	out, err := cmd.CombinedOutput()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run the script: %v", err)
	}

	return run{string(out), cmd.ProcessState.ExitCode()}
}

// readRecords returns one entry for each call in the file path, as a map of the
// fields that the call recorded. The file f.calls has the calls of make and go
// that run the checks, and f.goCalls has those of go env and go clean.
func readRecords(t *testing.T, path string) []map[string]string {
	t.Helper()

	var records []map[string]string

	for line := range strings.Lines(readText(t, path)) {
		// The call can have a "|" too.
		call, fields, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "|pwd=")
		record := map[string]string{"call": call}

		for field := range strings.SplitSeq("pwd="+fields, "|") {
			key, value, _ := strings.Cut(field, "=")
			record[key] = value
		}

		records = append(records, record)
	}

	return records
}

func (f *fixture) scratchFolders(t *testing.T) []string {
	t.Helper()

	folders, err := filepath.Glob(filepath.Join(f.tmp, "check-commit.*"))
	if err != nil {
		t.Fatal(err)
	}

	return folders
}

// assertRemoved fails t when a checkout of the script is left, as a folder or
// as a worktree of the repository.
func (f *fixture) assertRemoved(t *testing.T) {
	t.Helper()

	if list := f.git(t, "worktree", "list", "--porcelain"); strings.Contains(list, f.tmp) {
		t.Errorf("a checkout is still a worktree:\n%s", list)
	}

	for _, folder := range f.scratchFolders(t) {
		_, err := os.Stat(filepath.Join(folder, "checkout"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the checkout in %s is still there: %v", folder, err)
		}
	}
}

// removals returns "plain" or "force" for each call of git worktree remove.
func (f *fixture) removals(t *testing.T) []string {
	t.Helper()

	var removals []string

	for line := range strings.Lines(readText(t, f.gitCalls)) {
		switch {
		case strings.Contains(line, "worktree remove --force"):
			removals = append(removals, forcedRemoval)
		case strings.Contains(line, "worktree remove"):
			removals = append(removals, plainRemoval)
		default:
		}
	}

	return removals
}

func calls(records []map[string]string) []string {
	calls := make([]string, 0, len(records))
	for _, record := range records {
		calls = append(calls, record["call"])
	}

	return calls
}

func allChecks() []string {
	return []string{
		"make --no-print-directory tools",
		"make --no-print-directory test",
		"make --no-print-directory mdlint",
		"go run ./cmd/agent-team validate",
	}
}

func TestCheckCommit(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	first := f.git(t, "rev-parse", "HEAD~1")
	// Ignored files that a check leaves do not fail the run, and git removes the
	// checkout that holds them without --force.
	f.fake(t, fakeMake, `[ "$target" = tools ] && : >ignored-tool`)

	got := f.check(t, f.repo, first)
	if got.status != 0 || !strings.Contains(got.out, "check-commit: passed "+first) {
		t.Fatalf("exit %d:\n%s", got.status, got.out)
	}

	folders := f.scratchFolders(t)
	if len(folders) != 1 || !strings.Contains(got.out, folders[0]) {
		t.Fatalf("scratch folders %q, printed:\n%s", folders, got.out)
	}

	records := readRecords(t, f.calls)
	if made := calls(records); !slices.Equal(made, allChecks()) {
		t.Fatalf("calls %q, want %q", made, allChecks())
	}

	compared := 0

	for _, record := range records {
		want := map[string]string{
			"pwd": filepath.Join(folders[0], "checkout"), "head": first, "branch": "",
			"CI": "", "HOME": filepath.Join(folders[0], "home"), "XDG": filepath.Join(folders[0], "cache"),
			"GOPATH": "", "GOCACHE": "", "GOMODCACHE": "", "GOFLAGS": "", "MAKEFLAGS": "",
			"GOENV": off, "GOWORK": off, "GOTOOLCHAIN": "auto",
			"TMPDIR": filepath.Join(folders[0], "tmp"),
		}
		if record["call"] == "make --no-print-directory test" {
			want["CI"] = "1"
		}

		for key, value := range want {
			if record[key] != value {
				t.Errorf("%s: %s = %q, want %q", record["call"], key, record[key], value)
			}

			compared++
		}
	}

	if compared != 4*15 {
		t.Errorf("compared %d values, want %d", compared, 4*15)
	}

	f.assertCleaned(t, folders[0])

	for _, dir := range []string{"home", "cache", "tmp"} {
		_, err := os.Stat(filepath.Join(folders[0], dir))
		if err != nil {
			t.Errorf("the scratch folder has no %s: %v", dir, err)
		}
	}

	_, err := os.Stat(f.hookRan)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the post-checkout hook ran: %v", err)
	}

	if made := f.removals(t); !slices.Equal(made, []string{plainRemoval}) {
		t.Errorf("removals %q, want one plain removal", made)
	}

	f.assertRemoved(t)
}

// assertRan fails t when the run did not pass with the four checks of commit.
func (f *fixture) assertRan(t *testing.T, got run, commit string) {
	t.Helper()

	records := readRecords(t, f.calls)
	if got.status != 0 || len(records) != 4 || records[0]["head"] != commit {
		t.Errorf("exit %d, records %v, want 4 checks of %s:\n%s", got.status, records, commit, got.out)
	}
}

// assertRefused fails t when the run did not stop with the message before it
// made a scratch folder.
func (f *fixture) assertRefused(t *testing.T, got run, message string) {
	t.Helper()

	if got.status == 0 || !strings.Contains(got.out, message) {
		t.Errorf("exit %d, want a refusal with %q:\n%s", got.status, message, got.out)
	}

	records := slices.Concat(readRecords(t, f.calls), readRecords(t, f.goCalls))
	if folders := f.scratchFolders(t); len(records) != 0 || len(folders) != 0 {
		t.Errorf("a refusal ran %v and made %q", records, folders)
	}
}

func TestCheckCommitArguments(t *testing.T) {
	t.Parallel()

	const (
		usage     = "usage: check-commit.sh <commit>"
		notCommit = "is not a commit"
	)

	// word returns arguments that need nothing from the fixture.
	word := func(args ...string) func(*testing.T, *fixture) []string {
		return func(*testing.T, *fixture) []string { return args }
	}
	// id returns the one argument that git rev-parse prints.
	id := func(args ...string) func(*testing.T, *fixture) []string {
		return func(t *testing.T, f *fixture) []string {
			t.Helper()

			return []string{f.git(t, append([]string{"rev-parse"}, args...)...)}
		}
	}
	cases := []struct {
		name string
		args func(t *testing.T, f *fixture) []string
		want string // the message of a refusal, or empty for a commit
	}{
		{"none", word(), usage},
		{"two", word("HEAD", "HEAD"), usage},
		{"empty", word(""), usage},
		{"tree", id("HEAD^{tree}"), notCommit},
		{"blob", id("HEAD:file"), notCommit},
		{"unknown", word("no-such-name"), notCommit},
		{"negated", word("^HEAD"), notCommit},
		{"range", word("HEAD~1..HEAD"), notCommit},
		{"option", word("--all"), notCommit},
		{"full id", id("HEAD~1"), ""},
		{"short id", id("--short", "HEAD~1"), ""},
		{"branch", func(t *testing.T, f *fixture) []string {
			t.Helper()
			f.git(t, "branch", "old", "HEAD~1")

			return []string{"old"}
		}, ""},
		{"annotated tag", word("v1"), ""},
	}
	compared := countCases(t, 13)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			got := f.check(t, f.repo, tc.args(t, f)...)

			if tc.want == "" {
				f.assertRan(t, got, f.git(t, "rev-parse", "HEAD~1"))
			} else {
				f.assertRefused(t, got, tc.want)
			}

			compared()
		})
	}
}

func TestCheckCommitFolder(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		dir  func(t *testing.T, f *fixture) string
		pass bool
	}{
		{"outside a repository", func(_ *testing.T, f *fixture) string { return f.home }, false},
		{"git directory", func(_ *testing.T, f *fixture) string { return filepath.Join(f.repo, ".git") }, false},
		{"subfolder", func(_ *testing.T, f *fixture) string { return filepath.Join(f.repo, "sub") }, true},
		// A relative TMPDIR names a folder from the top of the checkout.
		{"relative TMPDIR in a subfolder", func(t *testing.T, f *fixture) string {
			t.Helper()

			f.tmp = filepath.Join(f.repo, "rel")
			f.extra = []string{"TMPDIR=rel"}

			err := os.Mkdir(f.tmp, 0o750)
			if err != nil {
				t.Fatal(err)
			}

			return filepath.Join(f.repo, "sub")
		}, true},
		// For example, git sets GIT_DIR for a hook.
		{"GIT_DIR of the caller", func(_ *testing.T, f *fixture) string {
			f.extra = []string{"GIT_DIR=" + filepath.Join(f.home, "other")}

			return f.repo
		}, true},
		{"linked worktree", func(t *testing.T, f *fixture) string {
			t.Helper()

			dir := filepath.Join(f.root, "linked")
			f.git(t, "worktree", "add", "-q", "--detach", dir)

			return dir
		}, true},
		{"relative script path", func(t *testing.T, f *fixture) string {
			t.Helper()

			f.copyRepoFiles(t, "scripts/check-commit.sh", "scripts/clean-env.sh")

			f.script = "scripts/check-commit.sh"

			return f.repo
		}, true},
	}
	compared := countCases(t, 7)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			head := f.git(t, "rev-parse", "HEAD")
			dir := tc.dir(t, f)
			got := f.check(t, dir, head)

			refused := got.status != 0 && strings.Contains(got.out, "not in a git checkout")

			switch {
			case tc.pass && (got.status != 0 || len(readRecords(t, f.calls)) != 4):
				t.Errorf("exit %d, want a passed run:\n%s", got.status, got.out)
			case !tc.pass && (!refused || len(readRecords(t, f.calls)) != 0):
				t.Errorf("exit %d, want a refusal:\n%s", got.status, got.out)
			default:
			}

			f.assertRemoved(t)
			compared()
		})
	}
}

// assertCleaned fails t when the run did not call go env and then go clean for
// the two caches, in / and with the go on PATH.
func (f *fixture) assertCleaned(t *testing.T, scratch string) {
	t.Helper()

	records := readRecords(t, f.goCalls)

	want := []string{"go env GOCACHE GOMODCACHE", "go clean -cache -modcache"}
	if made := calls(records); !slices.Equal(made, want) {
		t.Fatalf("calls %q, want %q", made, want)
	}

	for _, record := range records {
		got := []string{record["pwd"], record["GOTOOLCHAIN"], record["HOME"], record["GOENV"]}
		if !slices.Equal(got, []string{"/", "local", filepath.Join(scratch, "home"), off}) {
			t.Errorf("%s: pwd, GOTOOLCHAIN, HOME and GOENV are %q", record["call"], got)
		}
	}
}

// fillCaches is the code of the fake make that puts one file in each Go cache
// of the run, and notes the two folders in the file list.
func (f *fixture) fillCaches(list string) string {
	return `if [ "$target" = tools ]; then ` + noTelemetry + `; ` +
		`build=$(GOTOOLCHAIN=local '` + f.realGo + `' env GOCACHE); ` +
		`mods=$(GOTOOLCHAIN=local '` + f.realGo + `' env GOMODCACHE); ` +
		`mkdir -p "$build/ab" "$mods/example.com/m@v1.0.0" && : >"$build/ab/entry" && ` +
		`: >"$mods/example.com/m@v1.0.0/file" && ` +
		`printf '%s\n%s\n' "$build/ab" "$mods" >'` + list + `'; fi`
}

func TestCheckCommitRemovesCaches(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, code string
		status     int
	}{
		{"passed", "", 0},
		{"failed check", `[ "$target" = test ] && exit 1`, 1},
		{"signal", `[ "$target" = test ] && kill -TERM "$PPID"`, 143},
	}
	compared := countCases(t, 3)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			list := filepath.Join(f.root, "caches")
			f.fake(t, fakeMake, f.fillCaches(list)+"\n"+tc.code)
			// go clean comes after the removal of the checkout.
			f.fake(t, "go", `[ "$target" = clean ] && [ -e "$HOME/../checkout" ] && echo "warning: checkout there"`)

			got := f.check(t, f.repo, "HEAD")
			if got.status != tc.status {
				t.Errorf("exit %d, want %d:\n%s", got.status, tc.status, got.out)
			}

			assertQuiet(t, got)

			folders := f.scratchFolders(t)
			caches := strings.Split(strings.TrimSuffix(readText(t, list), "\n"), "\n")

			if len(folders) != 1 || len(caches) != 2 {
				t.Fatalf("scratch folders %q, caches %q:\n%s", folders, caches, got.out)
			}

			for _, cache := range caches {
				_, err := os.Stat(cache)

				if !strings.HasPrefix(cache, folders[0]+"/") || !errors.Is(err, os.ErrNotExist) {
					t.Errorf("the cache %s is outside the scratch folder or still there: %v", cache, err)
				}
			}

			f.assertCleaned(t, folders[0])
			compared()
		})
	}
}

// assertQuiet fails t when the clean-up printed a warning or an error of go.
func assertQuiet(t *testing.T, got run) {
	t.Helper()

	if strings.Contains(got.out, "warning") || strings.Contains(got.out, "go: ") {
		t.Errorf("the clean-up printed an error:\n%s", got.out)
	}
}

// assertWarned fails t when the run did not end with status, with a warning that
// holds want and path, and, after a failed check, with the name of the step.
func assertWarned(t *testing.T, got run, status int, want, path string) {
	t.Helper()

	if got.status != status {
		t.Errorf("exit %d, want %d:\n%s", got.status, status, got.out)
	}

	if !strings.Contains(got.out, "check-commit: warning: "+want) || !strings.Contains(got.out, path) {
		t.Errorf("want a warning %q with %q:\n%s", want, path, got.out)
	}

	if status != 0 && !strings.Contains(got.out, "check-commit: make test failed") {
		t.Errorf("the output does not name the failed step:\n%s", got.out)
	}
}

// TestCheckCommitCacheWarnings has the cases where the caches stay. The exit
// status is that of the checks.
func TestCheckCommitCacheWarnings(t *testing.T) {
	t.Parallel()

	// prints makes go env print the two paths.
	prints := func(build, mods string) string {
		return `[ "$target" = env ] && { printf '%s\n' "` + build + `" "` + mods + `"; exit 0; }`
	}

	const (
		inside  = "$HOME/inside"
		outside = "the Go caches stay, because go env does not name two folders in"
		failed  = "go clean failed, so the Go caches stay in"
	)

	cases := []struct {
		name, code, want, path string
	}{
		{"GOCACHE outside", prints("/elsewhere/build", inside), outside, "/elsewhere/build"},
		{"GOMODCACHE outside", prints(inside, "/elsewhere/mod"), outside, "/elsewhere/mod"},
		{"parent folder", prints(inside, "$HOME/../../mod"), outside, "/home/../../mod"},
		{"parent folder at the end", prints("$HOME/..", inside), outside, "/home/.."},
		{"one path", `[ "$target" = env ] && { echo "$HOME/one"; exit 0; }`, outside, "/home/one"},
		{"go env fails", `[ "$target" = env ] && exit 1`, "go env failed, so the Go caches stay in", ""},
		{"go clean fails", `[ "$target" = clean ] && { echo "go: forced failure" >&2; exit 1; }`, failed, ""},
	}
	runs := []struct {
		name, make string
		status     int
	}{
		{"passed", "", 0},
		{"failed", `[ "$target" = test ] && exit 1`, 1},
	}
	compared := countCases(t, 14)

	for _, tc := range cases {
		for _, run := range runs {
			t.Run(tc.name+" "+run.name, func(t *testing.T) {
				t.Parallel()

				f := newFixture(t)
				f.fake(t, "go", tc.code)
				f.fake(t, fakeMake, run.make)

				got := f.check(t, f.repo, "HEAD")
				assertWarned(t, got, run.status, tc.want, tc.path)

				cleaned := slices.Contains(calls(readRecords(t, f.goCalls)), "go clean -cache -modcache")
				if cleaned != (tc.want == failed) {
					t.Errorf("go clean ran: %t", cleaned)
				}

				f.assertRemoved(t)
				compared()
			})
		}
	}
}

// newHookFixture is a fixture whose repository has the pre-push hook, so that
// a tested note of a run stays in the fixture.
func newHookFixture(t *testing.T) *fixture {
	t.Helper()

	f := newFixture(t)

	f.copyRepoFiles(t, ".githooks/pre-push", "scripts/clean-env.sh")

	f.git(t, "add", ".")
	f.git(t, "commit", "-q", "-m", "hook")
	f.extra = []string{"GOENV=/env", "GOWORK=/work", "CI=1"}

	return f
}

// hook runs the pre-push hook of the fixture repository.
func (f *fixture) hook(t *testing.T) run {
	t.Helper()

	f.script = ".githooks/pre-push"

	return f.check(t, f.repo)
}

func TestPrePushHookRunsInCleanEnv(t *testing.T) {
	t.Parallel()

	f := newHookFixture(t)
	f.fake(t, "go", onLiveRun(liveOutput))

	got := f.hook(t)
	if got.status != 0 || !strings.Contains(got.out, "recorded the tested note") {
		t.Fatalf("exit %d:\n%s", got.status, got.out)
	}

	made := readRecords(t, f.calls)
	want := []string{
		"make --no-print-directory tools",
		"make --no-print-directory fmt-check lint mdlint modcheck test",
		liveCall,
	}

	if !slices.Equal(calls(made), want) {
		t.Fatalf("calls %q, want %q", calls(made), want)
	}

	compared := 0

	for _, record := range slices.Concat(made, readRecords(t, f.goCalls)) {
		assertCleanEnv(t, record)

		compared++
	}

	// The two calls of make, the live tests, because the hook has no input and no
	// upstream, and go env for the line of the note.
	if compared != 4 {
		t.Errorf("compared %d calls, want 4", compared)
	}
}

// assertCleanEnv fails t unless the recorded call got the environment of clean.
func assertCleanEnv(t *testing.T, record map[string]string) {
	t.Helper()

	got := []string{record["GOFLAGS"], record["MAKEFLAGS"], record["CI"], record["GOENV"], record["GOWORK"]}
	if !slices.Equal(got, []string{"", "", "", off, off}) {
		t.Errorf("%s: GOFLAGS, MAKEFLAGS, CI, GOENV and GOWORK are %q", record["call"], got)
	}
}

func TestPrePushHookRefusesDirtyCleanEnv(t *testing.T) {
	t.Parallel()

	// The hook must not run an edit of the file: it would pass with no checks,
	// or stop with no list.
	cases := []struct{ name, added string }{
		{"exit", "exit 0\n"},
		{"syntax error", "if then\n"},
	}
	compared := countCases(t, 2)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newHookFixture(t)
			writeFile(t, filepath.Join(f.repo, "scripts", "clean-env.sh"), readText(t, cleanScript)+tc.added, 0o600)

			got := f.hook(t)
			if got.status != 1 || !strings.Contains(got.out, " M scripts/clean-env.sh") {
				t.Errorf("exit %d, want a refusal that names the file:\n%s", got.status, got.out)
			}

			if made := readRecords(t, f.calls); len(made) != 0 {
				t.Errorf("a refusal ran %v", made)
			}

			compared()
		})
	}
}

// afterAdd is the code of the fake git that runs code on the new checkout $co,
// after git worktree add made it.
func afterAdd(code string) string {
	return `case "$*" in *'worktree add'*) "$real" "$@" || exit; eval "co=\${$(($# - 1))}"; ` + code + `; exit 0;; esac`
}

// failGit is the code of the fake git that fails each call that holds the words.
func failGit(words string) string {
	return `case "$*" in *'` + words + `'*) echo "git: forced failure" >&2; exit 1;; esac`
}

type failure struct {
	name string
	// tool and code change one fake command.
	tool, code string
	want       string
	checks     int
	removals   []string
	// keeps is true when the run cannot remove its checkout.
	keeps bool
}

func failures() []failure {
	plain := []string{plainRemoval}
	forced := []string{plainRemoval, forcedRemoval}
	failAt := func(target string) string { return `[ "$target" = ` + target + ` ] && exit 1` }
	mdlint := func(output string) string { return `[ "$target" = mdlint ] && { echo '` + output + `'; exit 0; }` }
	noLines := "make mdlint linted no file"

	return []failure{
		{"add fails", fakeGit, failGit("worktree add"), "git worktree add failed", 0, nil, false},
		{"status fails", fakeGit, failGit("status --porcelain"), "git status failed", 0, plain, false},
		{"untracked file", fakeGit, afterAdd(`: >"$co/stray"`), notCleanMessage, 0, forced, false},
		{"ignored file", fakeGit, afterAdd(`: >"$co/ignored"`), notCleanMessage, 0, plain, false},
		{"changed file", fakeGit, afterAdd(`echo x >>"$co/file"`), notCleanMessage, 0, forced, false},
		{"HEAD fails", fakeGit, failGit("rev-parse HEAD"), "git rev-parse HEAD failed", 0, plain, false},
		{
			"wrong HEAD", fakeGit, afterAdd(`"$real" -C "$co" checkout -q --detach main`),
			"the new checkout is not at the commit", 0, plain, false,
		},
		{"make tools fails", fakeMake, failAt("tools"), "make tools failed", 1, plain, false},
		{"make test fails", fakeMake, failAt("test"), "make test failed", 2, plain, false},
		{"make mdlint fails", fakeMake, failAt("mdlint"), "make mdlint failed", 3, plain, false},
		{"validate fails", "go", `[ "$target" = go ] && exit 1`, "agent-team validate failed", 4, plain, false},
		{"0 files", fakeMake, mdlint("Linting: 0 files"), noLines, 3, plain, false},
		{"no Linting line", fakeMake, mdlint("Summary: 0 issues"), noLines, 3, plain, false},
		{
			"a check leaves a file", fakeMake, `[ "$target" = test ] && : >stray`,
			"the checks changed the checkout", 4, forced, false,
		},
		{
			"a check changes a file", "go", `[ "$target" = go ] && echo x >>file`,
			"the checks changed the checkout", 4, forced, false,
		},
		{
			"last status fails", "git",
			`case "$*" in *'status --porcelain'*) [ -e "$0.seen" ] && exit 1; : >"$0.seen";; esac`,
			"git status failed", 4, plain, false,
		},
		{
			"removal fails", fakeMake, `[ "$target" = test ] && git worktree lock .`,
			"could not remove the checkout", 4, forced, true,
		},
	}
}

func TestCheckCommitFailures(t *testing.T) {
	t.Parallel()

	compared := countCases(t, 17)

	for _, tc := range failures() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.fake(t, tc.tool, tc.code)

			got := f.check(t, f.repo, f.git(t, "rev-parse", "HEAD~1"))
			failed := got.status == 1 && !strings.Contains(got.out, "passed")
			if !failed || !strings.Contains(got.out, "check-commit: "+tc.want) {
				t.Errorf("exit %d, want 1 with %q:\n%s", got.status, tc.want, got.out)
			}

			if made := calls(readRecords(t, f.calls)); !slices.Equal(made, allChecks()[:tc.checks]) {
				t.Errorf("calls %q, want the first %d checks", made, tc.checks)
			}

			if made := f.removals(t); !slices.Equal(made, tc.removals) {
				t.Errorf("removals %q, want %q", made, tc.removals)
			}

			// A run that stops before the caches exist has no error of go clean.
			assertQuiet(t, got)

			if !tc.keeps {
				f.assertRemoved(t)
			} else if list := f.git(t, "worktree", "list", "--porcelain"); !strings.Contains(list, f.tmp) {
				t.Errorf("the locked checkout is not a worktree:\n%s", list)
			}

			compared()
		})
	}
}

func TestCheckCommitSignals(t *testing.T) {
	t.Parallel()

	// A shell cannot trap a signal that it inherits as ignored, for example
	// SIGINT in a background job. A handler here gives the script the default.
	for _, sig := range []os.Signal{syscall.SIGHUP, syscall.SIGINT} {
		if signal.Ignored(sig) {
			caught := make(chan os.Signal, 1)
			signal.Notify(caught, sig)
			t.Cleanup(func() { signal.Stop(caught) })
		}
	}

	cases := []struct {
		name, tool, code string
		status, checks   int
	}{
		{"HUP", fakeMake, `[ "$target" = test ] && kill -HUP "$PPID"`, 129, 2},
		{"INT", fakeMake, `[ "$target" = test ] && kill -INT "$PPID"`, 130, 2},
		{"TERM", fakeMake, `[ "$target" = test ] && kill -TERM "$PPID"`, 143, 2},
		{"TERM during add", fakeGit, afterAdd(`kill -TERM "$PPID"`), 143, 0},
	}
	compared := countCases(t, 4)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.fake(t, tc.tool, tc.code)

			got := f.check(t, f.repo, "HEAD")
			if got.status != tc.status {
				t.Errorf("exit %d, want %d:\n%s", got.status, tc.status, got.out)
			}

			if made := calls(readRecords(t, f.calls)); !slices.Equal(made, allChecks()[:tc.checks]) {
				t.Errorf("calls %q, want the first %d checks", made, tc.checks)
			}

			f.assertRemoved(t)
			compared()
		})
	}
}

// TestCheckCommitTwoRuns starts a second run from inside the first make test of
// a run, so that the two checkouts exist at the same time.
func TestCheckCommitTwoRuns(t *testing.T) {
	t.Parallel()

	cases := []struct{ name, second string }{
		{"same commit", "main"},
		{"other commit", "main~1"},
	}
	compared := countCases(t, 2)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			nested := filepath.Join(f.root, "nested")
			f.fake(t, fakeMake, `if [ "$target" = test ] && mkdir '`+nested+`' 2>/dev/null; then `+
				`(cd '`+f.repo+`' && TMPDIR='`+f.tmp+`' sh '`+f.script+`' `+tc.second+`) || exit 1; fi`)

			got := f.check(t, f.repo, "main")
			if got.status != 0 || strings.Count(got.out, "check-commit: passed ") != 2 {
				t.Fatalf("exit %d, want two passed runs:\n%s", got.status, got.out)
			}

			records := readRecords(t, f.calls)

			checkouts := map[string]bool{}
			for _, record := range records {
				checkouts[record["pwd"]+" "+record["head"]] = true
			}

			second := f.git(t, "rev-parse", tc.second)
			folders := f.scratchFolders(t)

			if len(folders) != 2 || len(checkouts) != 2 || len(records) != 8 {
				t.Fatalf("folders %q, checkouts %v, records %d", folders, checkouts, len(records))
			}

			if !slices.ContainsFunc(records, func(r map[string]string) bool { return r["head"] == second }) {
				t.Errorf("no check ran on %s", second)
			}

			f.assertRemoved(t)
			compared()
		})
	}
}
