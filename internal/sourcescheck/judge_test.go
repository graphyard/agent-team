// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build sourcescheck

package sourcescheck_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	judged = "developer" // judged is the member of the test.
	// redirect is the text that the fake claude writes for a stuck turn.
	redirect = "Try another file."
	wordOf   = "made-up-word" // wordOf stands in place of a token.
)

// TestJudgeWithRealHook checks that the judge of the loop guard answers in a
// member, with the real hooks of TokenEconomizer, the launch script of a build and
// the real agent-team. The program claude is a fake, which needs a token for a
// model call and gives none to a hook, as the real one does. It also compares
// the call of the plugin with the one form that the stand-in accepts, because the
// stand-in refuses each other one.
//
//nolint:tparallel // The newest run comes after the tested run; see bothVersions.
func TestJudgeWithRealHook(t *testing.T) {
	t.Parallel()
	program := filepath.Join(t.TempDir(), "agent-team")
	//nolint:gosec // G204: a build of this repository.
	out, err := exec.CommandContext(t.Context(), "go", "build", "-o", program, "../../cmd/agent-team").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	bothVersions(t, map[string][]checkFunc{tokenEconomizer: {
		func(t *testing.T, _ *library.Library, dir string, _ sources.Resolved) error {
			t.Helper()
			return checkJudge(t, dir, program)
		},
	}})
}

// checkJudge runs a member whose turn is stuck, with the hooks of the
// TokenEconomizer copy plugin, and looks at what the job of the plugin stored.
func checkJudge(t *testing.T, plugin, program string) error {
	t.Helper()
	root, home := t.TempDir(), t.TempDir()
	dir := buildSession(t, root)
	member := filepath.Join(dir, "machines", "local", judged)
	hookFiles(t, home, root)
	err := os.Symlink(plugin, filepath.Join(home, "plugin"))
	if err != nil {
		t.Fatal(err)
	}
	env, err := toolEnv(testutil.Testdata(t), home)
	if err != nil {
		return err
	}
	env = slices.Concat(env, []string{"CLAUDE_CODE_OAUTH_TOKEN=" + wordOf, session.ProgramVar + "=" + program})
	env = append(env, session.MemberEnv(env, nil))
	//nolint:gosec // G204: the launch script of the build.
	cmd := exec.CommandContext(t.Context(), "sh", filepath.Join(member, "launch"))
	cmd.Dir, cmd.Env = root, env
	out, err := cmd.CombinedOutput()
	log := func() string { return readText(t, filepath.Join(member, "judge", "log")) }
	serviceEnds(t, log)
	if err != nil {
		return fmt.Errorf("the member: %w\n%s", err, out)
	}
	err = stored(t, filepath.Join(root, project.DirName, "state", "default", tokenEconomizer), home)
	if err != nil {
		return fmt.Errorf("%w\nlog of the judge:\n%s", err, log())
	}
	return nil
}

// buildSession builds the default team of the fixture core in a new project at
// root, and returns the session folder.
func buildSession(t *testing.T, root string) string {
	t.Helper()
	file := filepath.Join(root, project.DirName, "project.yaml")
	err := os.MkdirAll(filepath.Dir(file), 0o750)
	if err == nil {
		err = os.WriteFile(file, []byte("libraries: []\n"), 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Find(root)
	if err != nil {
		t.Fatal(err)
	}
	o := locking.Options{Core: testutil.FixtureCore(t), Fetcher: sources.Fetcher{CacheDir: t.TempDir()}}
	res, err := locking.Lock(t.Context(), p, nil, o)
	if err != nil {
		t.Fatal(err)
	}
	e, err := resolve.Open(t.Context(), p, res.Lock, o)
	if err != nil {
		t.Fatal(err)
	}
	e.DataDir = t.TempDir()
	dir, err := session.Build(t.Context(), e, session.Options{ID: "judge"})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// hookFiles writes the inputs of the hooks of a stuck turn into home, in the order
// of their names: the start, a prompt, and one test that fails ten times.
// envelope.json has five green turns, before which the plugin asks no judge.
func hookFiles(t *testing.T, home, repo string) {
	t.Helper()
	payload := func(event, more string) string {
		return fmt.Sprintf(`{"hook_event_name":%q,"session_id":"s-1","cwd":%q,"permission_mode":"auto",%s}`,
			event, repo, more)
	}
	files := map[string]string{
		"envelope.json":   `{"level":"default","resolved_turns":[10,10,10,10,10],"resolved_snaps":[]}`,
		"hooks/00-start":  payload("SessionStart", `"source":"startup"`),
		"hooks/01-prompt": payload("UserPromptSubmit", `"prompt":"fix the test"`),
	}
	for i := range 10 {
		files[fmt.Sprintf("hooks/%02d-fails", i+2)] = payload("PostToolUseFailure", `"tool_name":"Bash",`+
			`"tool_input":{"command":"pytest tests/test_x.py"},`+
			`"error":"Exit code 1\nFAILED tests/test_x.py::test_a - AssertionError: assert 1 == 2"`)
	}
	err := os.Mkdir(filepath.Join(home, "hooks"), 0o700)
	for name, text := range files {
		if err == nil {
			err = os.WriteFile(filepath.Join(home, name), []byte(text), 0o600)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

// verdict is what the job of the plugin stores.
type verdict struct {
	Stuck    bool   `json:"stuck"`
	Redirect string `json:"_nudge"` //nolint:tagliatelle // The name is that of the plugin.
}

// stored checks the state teHome of the plugin and what the fake wrote into home.
func stored(t *testing.T, teHome, home string) error {
	t.Helper()
	errs := []error{notWritten(teHome, "hosts/claude/sidecall.json", "errors.log")}
	found, err := filepath.Glob(filepath.Join(teHome, "repos", "*", "claude", "judge", "*.result.json"))
	if err != nil || len(found) != 1 {
		//nolint:errorlint // err can be nil
		errs = append(errs, fmt.Errorf("%w: results %v, %v; want one", errCheck, found, err))
		return errors.Join(errs...)
	}
	var result struct {
		Verdict verdict `json:"verdict"`
	}
	text := readText(t, found[0])
	err = json.Unmarshal([]byte(text), &result)
	if err != nil || !result.Verdict.Stuck || result.Verdict.Redirect != redirect {
		//nolint:errorlint // err can be nil
		errs = append(errs, fmt.Errorf("%w: the verdict is %s, %v; want stuck with %q", errCheck, text, err, redirect))
	}
	if calls := readText(t, filepath.Join(home, "calls")); calls != "with a token\nwith a token\n" {
		errs = append(errs, fmt.Errorf("%w: the real calls were %q, want two with a token", errCheck, calls))
	}
	if out := readText(t, filepath.Join(home, "hooks.out")); !strings.Contains(out, redirect) {
		errs = append(errs, fmt.Errorf("%w: no hook gave the redirect: %s", errCheck, out))
	}
	if names := readText(t, filepath.Join(home, "hooks.names")); names != "" {
		errs = append(errs, fmt.Errorf("%w: a hook has the variable %s", errCheck, names))
	}
	return errors.Join(errs...)
}

// serviceEnds waits for the end of the service that log names, and kills it when it
// does not end. With no service it returns.
func serviceEnds(t *testing.T, log func() string) {
	t.Helper()
	_, rest, ok := strings.Cut(log(), "the judge is on: PID ")
	if !ok {
		return
	}
	line, _, _ := strings.Cut(rest, "\n")
	pid, err := strconv.Atoi(line)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for syscall.Kill(pid, 0) == nil {
		if ctx.Err() != nil {
			t.Errorf("the service %d stayed", pid)
			_ = syscall.Kill(pid, syscall.SIGKILL) //nolint:errcheck // It can be gone now.
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// readText returns the text of file, or "" when it is not there.
func readText(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file) //nolint:gosec // G304: a test folder.
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return string(data)
}
