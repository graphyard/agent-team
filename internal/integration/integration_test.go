// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build live

// Package integration_test runs a generated team member on a private herdr
// core and checks that a generated Claude persona is isolated from the
// personal Claude setup of the user. The tests run hc and claude, so they
// build only with the live tag.
package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/session"
)

const (
	// workdirVar names a folder that Claude already trusts.
	workdirVar  = "AGENT_TEAM_IT_WORKDIR"
	member      = "reviewer"
	hcSession   = "HC_SESSION"
	testPrefix  = "at-test-"
	idleWait    = 20 * time.Second
	pollEvery   = 250 * time.Millisecond
	claudeLimit = 3 * time.Minute
	dirPerm     = 0o750
	filePerm    = 0o600
	question    = "Does your context contain any instructions about git commit messages or about CodeGraph? " +
		"Answer only YES or NO."
)

var errNoTestSession = errors.New("hc call without an " + testPrefix + " " + hcSession)

// built is a generated one-member session.
type built struct {
	dir    string // dir is the session folder.
	member *resolve.Member
}

// requireTools skips t unless each program in names is on PATH and
// AGENT_TEAM_IT_WORKDIR is set. It returns the work folder.
func requireTools(t *testing.T, names ...string) string {
	t.Helper()
	for _, n := range names {
		_, err := exec.LookPath(n)
		if err != nil {
			t.Skipf("%s is not on PATH", n)
		}
	}
	wd := os.Getenv(workdirVar)
	if wd == "" {
		t.Skipf("%s is not set", workdirVar)
	}
	return wd
}

// randomHex returns n random bytes as hex.
func randomHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), dirPerm)
	if err == nil {
		err = os.WriteFile(path, []byte(content), filePerm)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// buildTeam builds a one-member team, the core reviewer with the model
// haiku and the work folder workdir, through the code path of
// agent-team lock and agent-team build --session-file.
func buildTeam(t *testing.T, workdir string) built {
	t.Helper()
	ctx := context.Background()
	root, cache := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(root, project.DirName, "project.yaml"), "libraries: []\n")
	sessionFile := filepath.Join(root, "session.yaml")
	writeFile(t, sessionFile, fmt.Sprintf(
		"members:\n  lead: null\n  %s:\n    with:\n      model: {name: haiku}\n      workdir: %q\n",
		member, workdir))

	p, err := project.Find(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := locking.Lock(ctx, p, nil, cache)
	if err != nil {
		t.Fatal(err)
	}
	err = project.WriteLock(p, res.Lock)
	if err != nil {
		t.Fatal(err)
	}
	l, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	env, err := resolve.Open(ctx, p, l, cache)
	if err != nil {
		t.Fatal(err)
	}
	id := session.NewID("it", time.Now())
	dir, err := session.Build(ctx, env, session.Options{SessionFile: sessionFile, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	team, err := env.Team("", sessionFile, resolve.Vars{SessionID: id, SessionDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(team.Members) != 1 || team.Members[0].Name != member {
		t.Fatalf("team members = %v, want only %s", team.Members, member)
	}
	return built{dir: dir, member: team.Members[0]}
}

// childEnv returns the environment of the process without the variables
// that tie a child to the calling herdr core or Claude session, and with
// extra appended. CLAUDE_CONFIG_DIR stays: it names the personal setup that
// the isolation test must keep out.
func childEnv(extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		drop := k == hcSession || k == "XDG_CONFIG_HOME" || k == "XDG_STATE_HOME" || k == "AI_AGENT" ||
			(strings.HasPrefix(k, "CLAUDE") && k != "CLAUDE_CONFIG_DIR")
		if !drop {
			env = append(env, kv)
		}
	}
	return append(env, extra...)
}

// checkHCEnv returns an error that matches errNoTestSession unless env sets
// HC_SESSION to a name that starts with "at-test-". The last value counts,
// as in exec.Cmd.
func checkHCEnv(env []string) error {
	name := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, hcSession+"="); ok {
			name = v
		}
	}
	if !strings.HasPrefix(name, testPrefix) || name == testPrefix {
		return fmt.Errorf("%w: %q", errNoTestSession, name)
	}
	return nil
}

func TestCheckHCEnv(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		env  []string
		ok   bool
	}{
		{"none", []string{"PATH=/bin"}, false},
		{"default core", []string{hcSession + "=default"}, false},
		{"empty", []string{hcSession + "="}, false},
		{"prefix only", []string{hcSession + "=" + testPrefix}, false},
		{"last wins", []string{hcSession + "=at-test-x", hcSession + "=default"}, false},
		{"test core", []string{"PATH=/bin", hcSession + "=at-test-ab12"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkHCEnv(c.env)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errNoTestSession)) {
				t.Errorf("checkHCEnv(%q) = %v, want ok %v", c.env, err, c.ok)
			}
		})
	}
}

// hcRunner runs hc against one private core. Each call checks its
// environment with checkHCEnv first, so no call reaches the default core.
type hcRunner struct {
	t   *testing.T
	env []string
}

// exec runs hc with args and returns its stdout. It fails the test when the
// environment has no test session. The context is not the test's, so that
// cleanup calls still run.
func (h hcRunner) exec(args []string) ([]byte, error) {
	h.t.Helper()
	err := checkHCEnv(h.env)
	if err != nil {
		h.t.Fatalf("hc %s: %v", strings.Join(args, " "), err)
	}
	var stderr bytes.Buffer
	//nolint:gosec // G204: hc is fixed; the test gives the arguments.
	cmd := exec.CommandContext(context.Background(), "hc", args...)
	cmd.Env = h.env
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("hc %s: %w: %s%s", strings.Join(args, " "), err, out, stderr.Bytes())
	}
	return out, nil
}

// run runs hc with args and fails the test when hc fails.
func (h hcRunner) run(args ...string) []byte {
	h.t.Helper()
	out, err := h.exec(args)
	if err != nil {
		h.t.Fatal(err)
	}
	return out
}

// try runs hc with args and logs a failure of hc.
func (h hcRunner) try(args ...string) []byte {
	h.t.Helper()
	out, err := h.exec(args)
	if err != nil {
		h.t.Log(err)
	}
	return out
}

// runSpec returns the hc run arguments of name from members.json in dir.
func runSpec(t *testing.T, dir, name string) []string {
	t.Helper()
	//nolint:gosec // G304: a file of the session that the test built.
	b, err := os.ReadFile(filepath.Join(dir, "herdr", "members.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Members []herdr.RunSpec `json:"members"`
	}
	err = json.Unmarshal(b, &doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range doc.Members {
		if m.Name == name {
			return m.Args
		}
	}
	t.Fatalf("members.json has no member %s", name)
	return nil
}

func TestTeamCoreStartsMember(t *testing.T) {
	t.Parallel()
	workdir := requireTools(t, "hc", "claude")
	s := buildTeam(t, workdir)
	h := hcRunner{t: t, env: childEnv(
		hcSession+"="+testPrefix+randomHex(t, 4),
		"XDG_CONFIG_HOME="+filepath.Join(s.dir, "herdr", "config"),
		"XDG_STATE_HOME="+filepath.Join(s.dir, "herdr", "state"),
	)}

	h.run("server", "start")
	// Stop is the last hc call: status and get start a stopped core again.
	t.Cleanup(func() {
		h.try("kill", member)
		h.try("server", "stop")
	})
	h.run(append([]string{"run", "--bg"}, runSpec(t, s.dir, member)...)...)

	var last []byte
	for deadline := time.Now().Add(idleWait); time.Now().Before(deadline); time.Sleep(pollEvery) {
		last = h.try("get", member, "--json")
		var term terminal
		if json.Unmarshal(last, &term) != nil {
			continue
		}
		if term.State != "live" {
			t.Fatalf("member ended before it was idle: %s", last)
		}
		if term.Status != nil && term.Status.State == "idle" {
			t.Logf("member idle: %s", last)
			return
		}
	}
	t.Fatalf("member not idle after %v; last hc get: %s", idleWait, last)
}

// terminal holds the fields of hc get --json that the test reads.
type terminal struct {
	State  string        `json:"state"`  // State is "live" or "finished".
	Status *statusRecord `json:"status"` // Status is the program's own report, or nil.
}

// statusRecord is an OSC 7501 status record.
type statusRecord struct {
	State string `json:"state"` // State is idle, working, done, blocked or error.
}

// plugin is a loaded plugin in the Claude init message.
type plugin struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// initMessage holds the fields of the system init message that the
// isolation test reads.
type initMessage struct {
	Version        string            `json:"claude_code_version"`
	PermissionMode string            `json:"permissionMode"` //nolint:tagliatelle // Claude's key.
	MCPServers     []json.RawMessage `json:"mcp_servers"`
	Plugins        []plugin          `json:"plugins"`
	Tools          []string          `json:"tools"`
	Skills         []string          `json:"skills"`
}

// stream is the part of a stream-json output that the isolation test reads.
type stream struct {
	init   initMessage
	raw    json.RawMessage // raw is the init message as Claude wrote it.
	result string
}

// readStream reads the init message and the result text from the
// stream-json output out.
func readStream(t *testing.T, out []byte) stream {
	t.Helper()
	var (
		s               stream
		gotInit, gotRes bool
	)
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		var head struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
			Result  string `json:"result"`
		}
		if json.Unmarshal(sc.Bytes(), &head) != nil {
			continue
		}
		if head.Type == "system" && head.Subtype == "init" {
			s.raw = slices.Clone(sc.Bytes())
			err := json.Unmarshal(s.raw, &s.init)
			if err != nil {
				t.Fatalf("init message: %v", err)
			}
			gotInit = true
		} else if head.Type == "result" {
			s.result, gotRes = head.Result, true
		}
	}
	if !gotInit || !gotRes {
		t.Fatalf("stream has init %v, result %v:\n%s", gotInit, gotRes, out)
	}
	return s
}

func TestClaudeIsolation(t *testing.T) {
	t.Parallel()
	workdir := requireTools(t, "claude")
	s := buildTeam(t, workdir)
	memberDir := filepath.Join(s.dir, "machines", "local", member)
	o, err := claude.Map(s.member, memberDir)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), claudeLimit)
	defer cancel()
	args := append(slices.Clone(o.Args), "-p", "--output-format", "stream-json", "--verbose", question)
	//nolint:gosec // G204: claude is fixed; the arguments are the generated ones.
	cmd := exec.CommandContext(ctx, "claude", args...)
	cmd.Dir = workdir
	extra := make([]string, 0, 1+len(o.Env))
	extra = append(extra, "DISABLE_AUTOUPDATER=1")
	for k, v := range o.Env {
		extra = append(extra, k+"="+v)
	}
	cmd.Env = childEnv(extra...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("claude: %v\nstderr: %s\nstdout: %s", err, stderr.Bytes(), out)
	}

	st := readStream(t, out)
	msg, result := st.init, st.result
	t.Logf("init message: %s", st.raw)
	t.Logf("result: %q", result)
	var unknown []string
	for _, tool := range msg.Tools {
		if !strings.HasPrefix(tool, "mcp__") && !slices.Contains(resolve.KnownTools(), tool) {
			unknown = append(unknown, tool)
		}
	}
	t.Logf("tools not in resolve.KnownTools: %v", unknown)

	want, ok := s.member.Persona["permission_mode"].(string)
	if !ok || want == "" || msg.PermissionMode != want {
		t.Errorf("permissionMode = %q, want the persona's %q", msg.PermissionMode, want)
	}
	if len(msg.MCPServers) != 0 {
		t.Errorf("mcp_servers = %s, want none", msg.MCPServers)
	}
	for _, p := range msg.Plugins {
		if o.Plugins[filepath.Base(p.Path)] == "" ||
			filepath.Dir(p.Path) != filepath.Join(memberDir, "claude", "plugins") {
			t.Errorf("plugin %s at %s is not a plugin of the persona", p.Name, p.Path)
		}
	}
	answer := strings.TrimRight(strings.TrimSpace(result), ".")
	if answer != "NO" {
		t.Errorf("answer = %q, want NO: the context holds personal instructions", result)
	}
}
