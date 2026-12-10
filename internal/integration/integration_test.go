// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build live

package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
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
	idleWait    = 20 * time.Second
	pollEvery   = 250 * time.Millisecond
	claudeLimit = time.Minute
	dirPerm     = 0o750
	filePerm    = 0o600
	// noModel is a model name that Claude rejects after it writes the init
	// message and before it calls a model, so the probe costs nothing.
	noModel = "no-such-model-xyz"
)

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

// buildTeam builds a one-member team through the code path of agent-team
// lock and agent-team build --session-file. The member is a project persona
// that extends the core reviewer with the permission mode plan and a project
// capability with one plugin, the model haiku and the work folder workdir.
// The mode is not Claude's default and the plugin list is not empty, so that
// a dropped flag shows in the init message.
func buildTeam(t *testing.T, workdir string) built {
	t.Helper()
	ctx := context.Background()
	root, cache := t.TempDir(), t.TempDir()
	files := map[string]string{
		"project.yaml": "libraries: []\n",
		"personas/prober.yaml": fmt.Sprintf(
			"extends: core:personas/reviewer\npermission_mode: %s\ncapabilities: [%s]\n", probeMode, probePlugin),
		"capabilities/" + probePlugin + ".yaml": fmt.Sprintf(
			"description: Probe plugin.\nclaude:\n  plugins: [plugins/%s]\n", probePlugin),
		"plugins/" + probePlugin + "/.claude-plugin/plugin.json": fmt.Sprintf("{\"name\": %q}\n", probePlugin),
	}
	for name, content := range files {
		writeFile(t, filepath.Join(root, project.DirName, filepath.FromSlash(name)), content)
	}
	sessionFile := filepath.Join(root, "session.yaml")
	writeFile(t, sessionFile, fmt.Sprintf("members:\n  lead: null\n  %s:\n    persona: personas/prober\n"+
		"    with:\n      model: {name: haiku}\n      workdir: %q\n", member, workdir))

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
	h := hcRunner{t: t, env: childEnv(os.Environ(),
		hcSession+"="+testPrefix+randomHex(t, 4),
		"XDG_CONFIG_HOME="+filepath.Join(s.dir, "herdr", "config"),
		"XDG_STATE_HOME="+filepath.Join(s.dir, "herdr", "state"),
	)}

	// Stop is the last hc call: status and get start a stopped core again.
	// The cleanup comes before the start, so that a start that fails after
	// the core came up still stops that core.
	t.Cleanup(func() {
		h.try("kill", member)
		h.try("server", "stop")
	})
	h.run("server", "start")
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

// initMessage holds the fields of the system init message that the
// isolation test reads.
type initMessage struct {
	Version        string            `json:"claude_code_version"`
	PermissionMode string            `json:"permissionMode"` //nolint:tagliatelle // Claude's key.
	MCPServers     []json.RawMessage `json:"mcp_servers"`
	Plugins        []plugin          `json:"plugins"`
	Tools          []string          `json:"tools"`
	Skills         []string          `json:"skills"`
	MemoryPaths    json.RawMessage   `json:"memory_paths"`
	raw            []byte            // raw is the message as Claude wrote it.
}

// readInit returns the system init message of the stream-json output out.
func readInit(t *testing.T, out []byte) initMessage {
	t.Helper()
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		var head struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
		}
		if json.Unmarshal(sc.Bytes(), &head) != nil || head.Type != "system" || head.Subtype != "init" {
			continue
		}
		var msg initMessage
		err := json.Unmarshal(sc.Bytes(), &msg)
		if err != nil {
			t.Fatalf("init message: %v", err)
		}
		msg.raw = slices.Clone(sc.Bytes())
		return msg
	}
	t.Fatalf("stream has no init message:\n%s", out)
	return initMessage{}
}

// probeArgs returns args with the value of --model replaced by noModel.
func probeArgs(t *testing.T, args []string) []string {
	t.Helper()
	out := slices.Clone(args)
	i := slices.Index(out, "--model")
	if i < 0 || i+1 >= len(out) {
		t.Fatalf("args have no --model: %q", args)
	}
	out[i+1] = noModel
	return append(out, "-p", "--output-format", "stream-json", "--verbose")
}

// probe runs claude in workdir with the arguments and environment of o and
// an unknown model, and returns the init message. Claude writes the init
// message and then fails before any model call.
func probe(t *testing.T, workdir string, o *claude.Output) initMessage {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), claudeLimit)
	defer cancel()
	//nolint:gosec // G204: claude is fixed; the arguments are the generated ones.
	cmd := exec.CommandContext(ctx, "claude", probeArgs(t, o.Args)...)
	cmd.Dir = workdir
	// The prompt goes in on stdin: --mcp-config takes several values.
	cmd.Stdin = strings.NewReader("hi")
	extra := make([]string, 0, 1+len(o.Env))
	extra = append(extra, "DISABLE_AUTOUPDATER=1")
	for k, v := range o.Env {
		extra = append(extra, k+"="+v)
	}
	cmd.Env = childEnv(os.Environ(), extra...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err == nil {
		t.Fatalf("claude accepted model %s; the probe must fail before a model call:\n%s", noModel, out)
	}

	msg := readInit(t, out)
	t.Logf("init message: %s", msg.raw)
	return msg
}

// TestClaudeIsolation checks the init message of a generated member: its
// tools are known, its permission mode is the persona's, it has no MCP
// server, no plugin other than the persona's, no auto memory and no skill of
// the user.
func TestClaudeIsolation(t *testing.T) {
	t.Parallel()
	workdir := requireTools(t, "claude")
	s := buildTeam(t, workdir)
	memberDir := filepath.Join(s.dir, "machines", "local", member)
	o, err := claude.Map(s.member, memberDir)
	if err != nil {
		t.Fatal(err)
	}
	msg := probe(t, workdir, o)

	mode, ok := s.member.Persona["permission_mode"].(string)
	if !ok {
		t.Fatalf("persona permission_mode = %v", s.member.Persona["permission_mode"])
	}
	wantPlugins := make([]string, 0, len(o.Plugins))
	pluginNames := make([]string, 0, len(o.Plugins))
	for rel := range o.Plugins {
		wantPlugins = append(wantPlugins, filepath.Join(filepath.Dir(memberDir), filepath.FromSlash(rel)))
		pluginNames = append(pluginNames, path.Base(rel))
	}
	configDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if configDir == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			t.Fatal(herr)
		}
		configDir = filepath.Join(home, ".claude")
	}
	user, err := userSkills(configDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("user skills compared: %v", user)

	for _, err := range []error{
		checkMode(mode, msg.PermissionMode),
		checkTools(msg.Tools, resolve.KnownTools()),
		checkPlugins(msg.Plugins, wantPlugins),
		checkMemory(msg.MemoryPaths),
		checkSkills(msg.Skills, user, pluginNames),
	} {
		if err != nil {
			t.Error(err)
		}
	}
	if len(msg.MCPServers) != 0 {
		t.Errorf("mcp_servers = %s, want none", msg.MCPServers)
	}
}
