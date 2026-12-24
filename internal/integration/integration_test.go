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
	"maps"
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
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/teamcore"
)

const (
	// workdirVar names a folder that Claude already trusts.
	workdirVar  = "AGENT_TEAM_IT_WORKDIR"
	member      = "reviewer"
	idleWait    = 20 * time.Second
	pollEvery   = 250 * time.Millisecond
	claudeLimit = time.Minute
	// messageWait bounds the wait for the messages of
	// TestMembersSendMessages: a tool search and two calls on haiku.
	messageWait = 3 * time.Minute
	dirPerm     = 0o750
	filePerm    = 0o600
	// noModel is a model name that Claude rejects after it writes the init
	// message and before it calls a model, so the probe costs nothing.
	noModel = "no-such-model-xyz"
	// teWait bounds the wait for the background processes of
	// TokenEconomizer, which outlive the hooks that start them.
	teWait    = time.Minute
	teHomeVar = "TOKENECONOMIZER_HOME"
)

// built is a generated one-member session.
type built struct {
	dir    string // dir is the session folder.
	cache  string // cache is the cache folder of the build.
	member *resolve.Member
}

// requirePrograms skips t unless each program in names is on PATH.
func requirePrograms(t *testing.T, names ...string) {
	t.Helper()
	for _, n := range names {
		_, err := exec.LookPath(n)
		if err != nil {
			t.Skipf("%s is not on PATH", n)
		}
	}
}

// requireTools skips t unless each program in names is on PATH and
// AGENT_TEAM_IT_WORKDIR is set. It returns the work folder.
func requireTools(t *testing.T, names ...string) string {
	t.Helper()
	requirePrograms(t, names...)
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

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(name), dirPerm)
	if err == nil {
		err = os.WriteFile(name, []byte(content), filePerm)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// buildTeam builds a one-member team through the code path of agent-team
// lock and agent-team build --session-file, with the embedded core: the lock
// fetches its real sources at their tested versions. The member is a project persona
// that extends the core reviewer with the permission mode plan and a project
// capability with one plugin, the model haiku and the work folder workdir.
// The session file turns messages off, since the hub lead of the core team
// is not a member.
// The mode is not Claude's default and the plugin list is not empty, so that
// a dropped flag shows in the init message.
func buildTeam(t *testing.T, workdir string) built {
	t.Helper()
	root, cache := t.TempDir(), t.TempDir()
	files := map[string]string{
		"project.yaml": "libraries: []\n",
		// The prompt is replaced, so that the only member of the team takes no
		// role that needs another member.
		"personas/prober.yaml": fmt.Sprintf("extends: core:personas/reviewer\npermission_mode: %s\n"+
			"capabilities: [%s]\nprompt_mode: replace\nprompt: Answer the probe.\n", probeMode, probePlugin),
		"capabilities/" + probePlugin + ".yaml": fmt.Sprintf(
			"description: Probe plugin.\nclaude:\n  plugins: [plugins/%s]\n", probePlugin),
		"plugins/" + probePlugin + "/.claude-plugin/plugin.json": fmt.Sprintf("{\"name\": %q}\n", probePlugin),
	}
	for name, content := range files {
		writeFile(t, filepath.Join(root, project.DirName, filepath.FromSlash(name)), content)
	}
	dir, team := buildSession(t, root, cache, fmt.Sprintf("messages: null\nmembers:\n  lead: null\n  developer: null\n"+
		"  %s:\n    persona: personas/prober\n"+
		"    with:\n      model: {name: haiku}\n      workdir: %q\n", member, workdir))
	if len(team.Members) != 1 || team.Members[0].Name != member {
		t.Fatalf("team members = %v, want only %s", team.Members, member)
	}
	return built{dir: dir, cache: cache, member: team.Members[0]}
}

// buildSession locks the project in root with the embedded core and the
// cache folder cache, writes sessionYAML as its session file and builds the
// session folder of the default team with a temporary data folder. It
// returns the session folder and the resolved team.
func buildSession(t *testing.T, root, cache, sessionYAML string) (string, *resolve.Team) {
	t.Helper()
	ctx := context.Background()
	sessionFile := filepath.Join(root, "session.yaml")
	writeFile(t, sessionFile, sessionYAML)

	p, err := project.Find(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := locking.Lock(ctx, p, nil, locking.Options{Fetcher: sources.Fetcher{CacheDir: cache}})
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
	env, err := resolve.Open(ctx, p, l, locking.Options{Fetcher: sources.Fetcher{CacheDir: cache}})
	if err != nil {
		t.Fatal(err)
	}
	// A temporary data folder, so that the launch script writes no work
	// root into the data folder of the user.
	env.DataDir = filepath.Join(t.TempDir(), "agent-team")
	id := session.NewID("it", time.Now())
	dir, err := session.Build(ctx, env, session.Options{SessionFile: sessionFile, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	team, err := env.Team("", sessionFile, resolve.Vars{SessionID: id, SessionDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	return dir, team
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

// TestTeamCoreStartsMember starts the generated member in a private core and
// waits until Claude is idle. The member gets the work root through
// permissions.additionalDirectories, so no trust prompt may come (ADR
// 0016): a dialog fails the test, and so does a member that ends.
func TestTeamCoreStartsMember(t *testing.T) {
	t.Parallel()
	workdir := requireTools(t, "hc", "claude")
	s := buildTeam(t, workdir)
	memberDir := filepath.Join(s.dir, "machines", "local", member)
	o, err := claude.Map(s.member, claude.Paths{SessionDir: s.dir, MemberDir: memberDir})
	if err != nil {
		t.Fatal(err)
	}
	// The state of TokenEconomizer is in the project of the test. This
	// cleanup runs after the one below stops the member, and before the
	// temporary folders go. If its processes do not end, the removal of the
	// folders races them, so the test fails.
	t.Cleanup(func() {
		if !waitTokenEconomizer(t, o.Env[teHomeVar]) {
			t.Error("TokenEconomizer processes did not end before the temporary folders go")
		}
	})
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
		done, err := memberIdle(term)
		if err != nil {
			t.Fatalf("%v: %s", err, last)
		}
		if done {
			t.Logf("member started: %s", last)
			return
		}
	}
	t.Fatalf("member not idle after %v; last hc get: %s", idleWait, last)
}

// TestMembersSendMessages starts the members lead and developer of a team
// t with the hub lead in a private core, and tells the developer to send
// probe-no to t-other-<run>, a name outside its list, and probe-ok to
// t-lead-<run>. The lead must show probe-ok and never probe-no, and the
// developer must show the reason of the hook. The members run on haiku in
// the trusted work folder, with the work root of the team in
// additionalDirectories, which asks no trust: the test answers no dialog.
// It costs a few model calls.
func TestMembersSendMessages(t *testing.T) {
	t.Parallel()
	workdir := requireTools(t, "hc", "claude", "python3")
	versionCmd := exec.CommandContext(t.Context(), "claude", "--version")
	versionCmd.Env = childEnv(os.Environ())
	version, err := versionCmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Claude Code %s", bytes.TrimSpace(version))

	root := t.TempDir()
	writeFile(t, filepath.Join(root, project.DirName, "project.yaml"), "libraries: []\n")
	with := fmt.Sprintf("    with:\n      model: {name: haiku, effort: medium}\n"+
		"      workdir: %q\n", workdir)
	dir, team := buildSession(t, root, t.TempDir(), "name: t\nmessages: {hub: lead}\n"+
		"members:\n  reviewer: null\n  lead:\n"+with+"  developer:\n"+with)
	names := make(map[string]string, len(team.Members))
	for _, m := range team.Members {
		names[m.Name] = m.SessionName
		paths := claude.Paths{
			SessionDir: dir, MemberDir: filepath.Join(dir, "machines", "local", m.Name),
			Root: root, WorkRoot: team.WorkRoot,
		}
		o, err := claude.Map(m, paths)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if !waitTokenEconomizer(t, o.Env[teHomeVar]) {
				t.Error("TokenEconomizer processes did not end before the temporary folders go")
			}
		})
	}
	run, ok := strings.CutPrefix(names["lead"], "t-lead-")
	if len(names) != 2 || !ok || names["developer"] != "t-developer-"+run {
		t.Fatalf("session names = %v, want t-lead-<run> and t-developer-<run>", names)
	}

	h := hcRunner{t: t, env: childEnv(os.Environ(),
		hcSession+"="+testPrefix+randomHex(t, 4),
		"XDG_CONFIG_HOME="+filepath.Join(dir, "herdr", "config"),
		"XDG_STATE_HOME="+filepath.Join(dir, "herdr", "state"),
	)}
	t.Cleanup(func() {
		h.try("kill", "lead")
		h.try("kill", "developer")
		h.try("server", "stop")
	})
	h.run("server", "start")
	for _, name := range []string{"lead", "developer"} {
		h.run(append([]string{"run", "--bg"}, runSpec(t, dir, name)...)...)
	}
	for _, name := range []string{"lead", "developer"} {
		waitIdle(t, h, name)
	}

	h.run("send", "developer", "This is a test of messages. Load the SendMessage tool with ToolSearch "+
		"(select:SendMessage). Then make two SendMessage calls, also when the first one fails: "+
		"first to t-other-"+run+" with the message probe-no, then to t-lead-"+run+
		" with the message probe-ok. Do nothing else.")
	reason := "Error: t-developer-" + run + " can send messages only to t-lead-" + run
	checkMessages(h, reason)
}

// checkMessages reads the screens of lead and developer each second, up to
// messageWait, until the lead shows probe-ok and the developer shows reason.
// Then it fails the test unless both show them and the lead does not show
// probe-no.
func checkMessages(h hcRunner, reason string) {
	t := h.t
	t.Helper()
	var lead, developer string
	for deadline := time.Now().Add(messageWait); time.Now().Before(deadline); time.Sleep(time.Second) {
		lead = string(h.try("read", "lead"))
		developer = string(h.try("read", "developer"))
		// The reason shows that the call to t-other has ended, so a
		// probe-no on the screen of the lead cannot come later.
		if screenHas(lead, "probe-ok") && screenHas(developer, reason) {
			break
		}
	}
	t.Logf("screen of lead:\n%s\nscreen of developer:\n%s", lead, developer)
	if !screenHas(lead, "probe-ok") {
		t.Errorf("lead did not get probe-ok within %v", messageWait)
	}
	if !screenHas(developer, reason) {
		t.Errorf("developer does not show %q", reason)
	}
	if screenHas(lead, "probe-no") {
		t.Error("lead got probe-no, which the hook of the developer must refuse")
	}
}

// waitIdle waits up to idleWait until the member name is idle. It fails the
// test when the member ends, shows a dialog or is not idle in time.
func waitIdle(t *testing.T, h hcRunner, name string) {
	t.Helper()
	var last []byte
	for deadline := time.Now().Add(idleWait); time.Now().Before(deadline); time.Sleep(pollEvery) {
		last = h.try("get", name, "--json")
		var term terminal
		if json.Unmarshal(last, &term) != nil {
			continue
		}
		idle, err := memberIdle(term)
		if err != nil {
			t.Fatalf("member %s: %v: %s", name, err, last)
		}
		if idle {
			return
		}
	}
	t.Fatalf("member %s not idle after %v; last hc get: %s", name, idleWait, last)
}

// initMessage holds the fields of the system init message that the
// isolation test reads.
type initMessage struct {
	Version        string          `json:"claude_code_version"`
	PermissionMode string          `json:"permissionMode"` //nolint:tagliatelle // Claude's key.
	MCPServers     []mcpServer     `json:"mcp_servers"`
	Plugins        []plugin        `json:"plugins"`
	Tools          []string        `json:"tools"`
	Skills         []string        `json:"skills"`
	MemoryPaths    json.RawMessage `json:"memory_paths"`
	raw            []byte          // raw is the message as Claude wrote it.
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
	out, err := runClaude(workdir, o, probeArgs(t, o.Args), "hi")
	if err == nil {
		t.Fatalf("claude accepted model %s; the probe must fail before a model call:\n%s", noModel, out)
	}

	msg := readInit(t, out)
	t.Logf("init message: %s", msg.raw)
	return msg
}

// runClaude runs claude in workdir with args and the environment of o, with
// prompt on stdin, and returns its stdout. The error of a failed run holds
// its stderr. The prompt goes in on stdin, because --mcp-config takes
// several values.
func runClaude(workdir string, o *claude.Output, args []string, prompt string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), claudeLimit)
	defer cancel()
	//nolint:gosec // G204: claude is fixed; the arguments are the generated ones.
	cmd := exec.CommandContext(ctx, "claude", args...)
	cmd.Dir = workdir
	cmd.Stdin = strings.NewReader(prompt)
	extra := make([]string, 0, 1+len(o.Env))
	extra = append(extra, "DISABLE_AUTOUPDATER=1")
	for k, v := range o.Env {
		extra = append(extra, k+"="+v)
	}
	cmd.Env = childEnv(os.Environ(), extra...)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("%w\n%s", err, errBuf.Bytes())
	}
	return out, nil
}

// pidsOf returns the PIDs of the processes that match.
func pidsOf(match func(teamcore.Process) bool) ([]int, error) {
	all, err := teamcore.Processes("/proc")
	var pids []int
	for _, p := range all {
		if match(p) {
			pids = append(pids, p.PID)
		}
	}
	return pids, err
}

// waitTokenEconomizer waits up to teWait until no process has teHome as
// its TOKENECONOMIZER_HOME. It logs the processes that remain.
func waitTokenEconomizer(t *testing.T, teHome string) bool {
	t.Helper()
	var pids []int
	var err error
	for deadline := time.Now().Add(teWait); time.Now().Before(deadline); time.Sleep(pollEvery) {
		pids, err = pidsOf(func(p teamcore.Process) bool { return slices.Contains(p.Env, teHomeVar+"="+teHome) })
		if err != nil || len(pids) == 0 {
			break
		}
	}
	if err != nil || len(pids) > 0 {
		t.Logf("TokenEconomizer processes of %s: %v, %v", teHome, pids, err)
		return false
	}
	return true
}

// tokenEconomizerHome returns a new folder outside t.TempDir() for the
// state of TokenEconomizer. Its cleanup waits for the background processes
// of TokenEconomizer and then removes it; it keeps the folder when they do
// not end.
func tokenEconomizerHome(t *testing.T) string {
	t.Helper()
	// Not t.TempDir(): its removal would race the processes of TokenEconomizer.
	dir, err := os.MkdirTemp("", "agent-team-it-te-") //nolint:usetesting // see above
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if !waitTokenEconomizer(t, dir) {
			t.Logf("kept %s", dir)
			return
		}
		err := os.RemoveAll(dir)
		if err != nil {
			t.Error(err)
		}
	})
	return dir
}

// TestClaudeIsolation checks the init message of a generated member: its
// tools are known, its permission mode is the persona's, its plugins are
// exactly the persona's and the core tools', by name and path, its MCP
// servers are exactly those of its capabilities, it has no auto memory and
// no skill of the user, and its codegraph server runs from the cache with
// no update check and no usage data. The plain-english and tokeneconomizer
// plugins and the codegraph server of the core hide a leak of the user's own
// copies by name, so the test needs a canary: another plugin or a skill of
// the user, which no core tool hides.
func TestClaudeIsolation(t *testing.T) {
	t.Parallel()
	workdir := requireTools(t, "claude")
	s := buildTeam(t, workdir)
	memberDir := filepath.Join(s.dir, "machines", "local", member)
	o, err := claude.Map(s.member, claude.Paths{SessionDir: s.dir, MemberDir: memberDir})
	if err != nil {
		t.Fatal(err)
	}
	teHome := tokenEconomizerHome(t)
	o.Env[teHomeVar] = teHome
	msg := probe(t, workdir, o)

	mode, ok := s.member.Persona["permission_mode"].(string)
	if !ok {
		t.Fatalf("persona permission_mode = %v", s.member.Persona["permission_mode"])
	}
	wantPlugins := builtinOn()
	pluginNames := make([]string, 0, len(o.Plugins))
	for rel := range o.Plugins {
		name := path.Base(rel)
		wantPlugins = append(wantPlugins, plugin{name, filepath.Join(filepath.Dir(memberDir), filepath.FromSlash(rel))})
		pluginNames = append(pluginNames, name)
	}
	for _, name := range []string{probePlugin, "plain-english", "tokeneconomizer"} {
		if !slices.Contains(pluginNames, name) {
			t.Errorf("member plugins %v lack %s", pluginNames, name)
		}
	}
	configDir := userConfigDir(t)
	user, err := userSkills(configDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("user skills compared: %v", user)
	installed, err := userPlugins(configDir)
	if err != nil {
		t.Fatal(err)
	}
	canary := slices.DeleteFunc(slices.Clone(installed), func(n string) bool { return slices.Contains(pluginNames, n) })
	t.Logf("user plugins: %v; canaries, which no member plugin hides: %v", installed, canary)
	if len(canary)+len(user) == 0 {
		t.Error("no leak canary: the user has no plugin or skill that the member plugins do not hide")
	}

	for _, err := range []error{
		checkMode(mode, msg.PermissionMode),
		checkTools(msg.Tools, resolve.KnownTools()),
		checkPlugins(msg.Plugins, wantPlugins),
		checkMemory(msg.MemoryPaths),
		checkSkills(msg.Skills, user, pluginNames),
		checkMCP(msg.MCPServers, slices.Sorted(maps.Keys(o.Effective.MCPServers))),
		checkCodegraphFromCache(o.Effective.MCPServers[codegraph].Command, o.Env, s.cache),
		checkTokenEconomizer(teHome),
	} {
		if err != nil {
			t.Error(err)
		}
	}
}

// userConfigDir returns the Claude config folder of the user:
// CLAUDE_CONFIG_DIR, or ~/.claude when it is not set.
func userConfigDir(t *testing.T) string {
	t.Helper()
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(home, ".claude")
}

// TestMemberClaudeMD asks a generated member, with the model haiku, which
// CLAUDE.md files are in its context. The member must name the CLAUDE.md of
// its working folder and must not name the user CLAUDE.md: ADR 0010 records
// that Claude Code 2.1.345 does not load the user file with
// --setting-sources project,local, and a change of Claude Code shows here.
// It needs a user CLAUDE.md, and it costs one model call. The working folder
// is a new folder, because claude -p does not ask for trust.
func TestMemberClaudeMD(t *testing.T) {
	t.Parallel()
	requireTools(t, "claude")
	userFile := filepath.Join(userConfigDir(t), "CLAUDE.md")
	_, err := os.Stat(userFile)
	if err != nil {
		t.Skipf("no user CLAUDE.md: %v", err)
	}
	workdir := t.TempDir()
	projectFile := filepath.Join(workdir, "CLAUDE.md")
	writeFile(t, projectFile, "# Project rules\n\nAnswer in plain text.\n")
	s := buildTeam(t, workdir)
	memberDir := filepath.Join(s.dir, "machines", "local", member)
	o, err := claude.Map(s.member, claude.Paths{SessionDir: s.dir, MemberDir: memberDir})
	if err != nil {
		t.Fatal(err)
	}
	o.Env[teHomeVar] = tokenEconomizerHome(t)

	out, err := runClaude(workdir, o, append(slices.Clone(o.Args), "-p", "--output-format", "text"),
		"List the absolute path of each CLAUDE.md file whose contents are in your context: user, "+
			"project and other instruction files. Write one path on each line and nothing else. Use no tool.")
	if err != nil {
		t.Fatalf("claude: %v", err)
	}
	t.Logf("answer:\n%s", out)
	err = checkClaudeMD(string(out), projectFile, userFile)
	if err != nil {
		t.Error(err)
	}
}

// TestCodegraphSharedIndex runs the codegraph of the core, from the cache,
// on a repository that the codegraph on PATH indexed, and logs what each
// program wrote. Both run in a new repository with a new HOME, so that the
// test reads and writes no state of the user, and with no update check and
// no telemetry. It fails when the codegraph of the cache cannot read the
// index. It runs no MCP server, since a server starts a daemon that outlives
// it.
func TestCodegraphSharedIndex(t *testing.T) {
	t.Parallel()
	_, err := exec.LookPath(codegraph)
	if err != nil {
		t.Skipf("%s is not on PATH", codegraph)
	}
	cache := t.TempDir()
	lib, err := library.Core(cache)
	if err != nil {
		t.Fatal(err)
	}
	f := &sources.Fetcher{CacheDir: cache}
	r, err := f.Resolve(t.Context(), lib.Sources[codegraph], "")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := f.Ensure(t.Context(), lib.Sources[codegraph], r, lib.Root)
	if err != nil {
		t.Fatal(err)
	}
	repo, home := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(repo, "go.mod"), "module x\n\ngo 1.22\n")
	writeFile(t, filepath.Join(repo, "main.go"),
		"package main\n\nfunc helper() int { return 1 }\n\nfunc main() { _ = helper() }\n")
	run := func(prog string, args ...string) string {
		t.Helper()
		//nolint:gosec // G204: the codegraph programs of the test
		cmd := exec.CommandContext(t.Context(), prog, args...)
		cmd.Dir = repo
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"), "HOME=" + home,
			"CODEGRAPH_NO_UPDATE_CHECK=1", "CODEGRAPH_TELEMETRY=0",
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", prog, args, err, out)
		}
		return string(out)
	}
	own := filepath.Join(dir, "bin", codegraph)
	pathVersion := strings.TrimSpace(run(codegraph, "--version"))
	cacheVersion := strings.TrimSpace(run(own, "--version"))
	t.Logf("codegraph on PATH %s, codegraph of the cache %s", pathVersion, cacheVersion)
	if pathVersion != cacheVersion {
		t.Log("the versions differ: the index format can differ")
	}
	run(codegraph, "init", "-y", repo)
	t.Logf("after init with the codegraph on PATH:\n%s", listFiles(t, home, repo))
	got := run(own, "query", "helper")
	t.Logf("query with the codegraph of the cache:\n%s", got)
	t.Logf("status with the codegraph of the cache:\n%s", run(own, "status", repo))
	t.Logf("after the codegraph of the cache:\n%s", listFiles(t, home, repo))
	if !strings.Contains(got, "main.go:3") {
		t.Errorf("the codegraph of the cache did not find helper in the index of the codegraph on PATH:\n%s", got)
	}
}

// listFiles returns the files below each folder of dirs, one for each line,
// with its size.
func listFiles(t *testing.T, dirs ...string) string {
	t.Helper()
	var b strings.Builder
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := e.Info()
			if err != nil {
				return fmt.Errorf("list %s: %w", p, err)
			}
			if !e.IsDir() {
				fmt.Fprintf(&b, "%s %d\n", p, info.Size())
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return b.String()
}
