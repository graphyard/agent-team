// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package integration_test runs a generated team member on a private herdr
// core and checks that a generated Claude persona is isolated from the
// personal Claude setup of the user. The tests that run hc and claude build
// only with the live tag. The checks in this file build without it, so that
// each check has tests that make test runs.
package integration_test

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	pollEvery  = 250 * time.Millisecond
	hcSession  = "HC_SESSION"
	testPrefix = "at-test-"
	// livePrefix starts the names of the cores of the tests of start and stop.
	livePrefix = "at-tmp-"
	// corePrefix is the prefix of the core names of these tests. hc machine add
	// takes a session name of at most 32 characters, and the ID of a session of
	// liveTeamID has 23.
	corePrefix  = livePrefix + "s-"
	liveTeamID  = "it"
	machineName = "plain"
	modeManual  = "manual"
	modeAlias   = "default"
	mcpPrefix   = "mcp__"
	// probeMode is the mode of the probe persona; Claude reports it as is.
	probeMode = "plan"
	// probePlugin is the plugin of the probe persona's capability.
	probePlugin = "probe"
	envPath     = "PATH=/bin"
	caseEmpty   = "empty"
	toolRead    = "Read"
	skillDebug  = "debug"
	// sourceDynamic is the source of an MCP server from --mcp-config.
	sourceDynamic   = "dynamic"
	statusConnected = "connected"
	// pathBuiltin is the path of a built-in plugin in the Claude init message.
	pathBuiltin = "builtin"
	codegraph   = "codegraph"
)

// Errors of the checks.
var (
	errUnsafeHCEnv = errors.New("unsafe hc environment")
	errMode        = errors.New("wrong permission mode")
	errTools       = errors.New("unexpected tools")
	errPlugins     = errors.New("unexpected plugins")
	errMemory      = errors.New("auto memory is on")
	errSkills      = errors.New("unexpected skills")
	errMCP         = errors.New("unexpected MCP servers")
	errTE          = errors.New("tokeneconomizer did not work")
	errCodegraph   = errors.New("codegraph does not run from the cache")
	errClaudeMD    = errors.New("unexpected CLAUDE.md files")
	errMemberEnded = errors.New("member ended before it started")
	errDialog      = errors.New("member shows a dialog")
)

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

// coreName returns the name of the core that a live test gives the session dir.
func coreName(dir string) string { return corePrefix + filepath.Base(dir) }

// viewName returns a new name for the core that has a link to another one.
func viewName(t *testing.T) string {
	t.Helper()
	return livePrefix + "view-" + randomHex(t, 4)
}

// waitNone calls look until it returns no process or an error, for limit at most.
// It returns the last answer of look.
func waitNone(limit time.Duration, look func() ([]int, error)) ([]int, error) {
	deadline := time.Now().Add(limit)
	for {
		pids, err := look()
		if err != nil || len(pids) == 0 || !time.Now().Before(deadline) {
			return pids, err
		}
		time.Sleep(pollEvery)
	}
}

// childEnv returns base without the variables that tie a child to a herdr
// core, to the XDG folders, to the calling Claude session or to a git
// repository of the caller, with extra appended. It drops every HC_* variable,
// and every GIT_ variable, so that a git command below hc or claude does not
// take a repository of the caller. CLAUDE_CONFIG_DIR stays: it names the
// personal setup that the isolation test must keep out.
// The cost: the probe does not see Claude or git variables that the user sets
// on purpose, while a real launch gets those that agent-team start hands over.
func childEnv(base []string, extra ...string) []string {
	var env []string
	for _, kv := range testutil.WithoutGitVars(base) {
		k, _, _ := strings.Cut(kv, "=")
		drop := strings.HasPrefix(k, "HC_") || k == "XDG_CONFIG_HOME" || k == "XDG_STATE_HOME" ||
			k == "AI_AGENT" || (strings.HasPrefix(k, "CLAUDE") && k != "CLAUDE_CONFIG_DIR")
		if !drop {
			env = append(env, kv)
		}
	}
	return append(env, extra...)
}

// checkHCEnv returns an error that matches errUnsafeHCEnv unless env sets
// HC_SESSION to a name that starts with "at-test-" or "at-tmp-" and sets no other HC_*
// variable, such as HC_SOCKET or HC_TERMINAL_SOCKET, that can choose a core.
// The last HC_SESSION value counts, as in exec.Cmd.
func checkHCEnv(env []string) error {
	name := ""
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		if k == hcSession {
			name = v
		} else if strings.HasPrefix(k, "HC_") {
			return fmt.Errorf("%w: %s is set", errUnsafeHCEnv, k)
		}
	}
	for _, prefix := range []string{testPrefix, livePrefix} {
		if strings.HasPrefix(name, prefix) && name != prefix {
			return nil
		}
	}
	return fmt.Errorf("%w: %s=%q", errUnsafeHCEnv, hcSession, name)
}

// checkMode returns an error that matches errMode unless reported is the
// mode that Claude reports for the persona mode persona. Claude Code reports
// manual as default.
func checkMode(persona, reported string) error {
	want := persona
	if want == modeManual {
		want = modeAlias
	}
	if want == "" || reported != want {
		return fmt.Errorf("%w: reported %q, want %q for persona mode %q", errMode, reported, want, persona)
	}
	return nil
}

// checkTools returns an error that matches errTools when tools is empty or
// holds a name that is neither in known nor an MCP tool "mcp__...".
func checkTools(tools, known []string) error {
	if len(tools) == 0 {
		return fmt.Errorf("%w: no tools to compare", errTools)
	}
	var unknown []string
	for _, tool := range tools {
		if !strings.HasPrefix(tool, mcpPrefix) && !slices.Contains(known, tool) {
			unknown = append(unknown, tool)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%w: not in resolve.KnownTools: %v", errTools, unknown)
	}
	return nil
}

// plugin is a loaded plugin in the Claude init message.
type plugin struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// builtinOn returns the built-in plugins that the settings of a member turn on,
// as the Claude init message gives them (ADR 0041). The list is written here:
// a check against the list of the code under test proves nothing.
func builtinOn() []plugin {
	return []plugin{
		{"cc-plugin-agents-md", pathBuiltin},
		{"cc-plugin-flag-gate", pathBuiltin},
		{"cc-plugin-privacy", pathBuiltin},
	}
}

// checkPlugins returns an error that matches errPlugins unless loaded is
// exactly want, by name and path, in any order. An empty want is an error,
// so that the check always compares a plugin.
func checkPlugins(loaded, want []plugin) error {
	if len(want) == 0 {
		return fmt.Errorf("%w: no expected plugin to compare", errPlugins)
	}
	key := func(p plugin) string { return p.Name + " at " + p.Path }
	got, w := make([]string, 0, len(loaded)), make([]string, 0, len(want))
	for _, p := range loaded {
		got = append(got, key(p))
	}
	for _, p := range want {
		w = append(w, key(p))
	}
	slices.Sort(got)
	slices.Sort(w)
	if !slices.Equal(got, w) {
		return fmt.Errorf("%w: loaded %q, want only %q", errPlugins, got, w)
	}
	return nil
}

// mcpServer is an MCP server in the Claude init message.
type mcpServer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Source string `json:"source"`
}

// checkMCP returns an error that matches errMCP unless the servers of
// loaded are exactly the names want, in any order, and each came from
// --mcp-config (source "dynamic") and is connected. An empty want is an
// error, so that the check always compares a server.
func checkMCP(loaded []mcpServer, want []string) error {
	if len(want) == 0 {
		return fmt.Errorf("%w: no expected server to compare", errMCP)
	}
	names := make([]string, 0, len(loaded))
	var bad []mcpServer
	for _, m := range loaded {
		names = append(names, m.Name)
		if m.Source != sourceDynamic || m.Status != statusConnected {
			bad = append(bad, m)
		}
	}
	slices.Sort(names)
	w := slices.Sorted(slices.Values(want))
	if !slices.Equal(names, w) || len(bad) > 0 {
		return fmt.Errorf("%w: loaded %v, want only %v, each dynamic and connected; not so: %+v",
			errMCP, names, w, bad)
	}
	return nil
}

// checkCodegraphFromCache returns an error that matches errCodegraph unless
// command is the program of an unpacked codegraph release in the cache
// folder cache, <cache>/releases/codegraph/<version>-<os>-<arch>/bin/codegraph,
// and env sets CODEGRAPH_NO_UPDATE_CHECK to "1" and CODEGRAPH_TELEMETRY to
// "0".
func checkCodegraphFromCache(command string, env map[string]string, cache string) error {
	rel, err := filepath.Rel(filepath.Join(cache, "releases", codegraph), command)
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if err != nil || len(parts) != 3 || parts[0] == ".." || parts[1] != "bin" || parts[2] != codegraph {
		return fmt.Errorf("%w: command %s is not in %s", errCodegraph, command, cache)
	}
	for _, v := range []struct{ name, want string }{
		{"CODEGRAPH_NO_UPDATE_CHECK", "1"}, {"CODEGRAPH_TELEMETRY", "0"},
	} {
		if got := env[v.name]; got != v.want {
			return fmt.Errorf("%w: %s is %q, want %s", errCodegraph, v.name, got, v.want)
		}
	}
	return nil
}

// checkMemory returns an error that matches errMemory when the memory_paths
// value raw of the init message names a folder. An absent, null or empty
// value means auto memory is off.
func checkMemory(raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var paths map[string]string
	err := json.Unmarshal(raw, &paths)
	if err != nil || len(paths) > 0 {
		return fmt.Errorf("%w: memory_paths %s", errMemory, raw)
	}
	return nil
}

// Values of hc get --json that memberIdle reads.
const (
	stateLive      = "live"
	stateIdle      = "idle"
	stateBlocked   = "blocked"
	stateWorking   = "working"
	stateFinished  = "finished"
	kindQuestion   = "question"
	kindPermission = "permission"
	// trustMsg is the status message of the trust prompt of Claude Code.
	trustMsg = "trust this folder"
)

// terminal holds the fields of hc get --json that the test reads.
type terminal struct {
	State  string        `json:"state"`  // State is "live" or "finished".
	Status *statusRecord `json:"status"` // Status is the program's own report, or nil.
}

// statusRecord is an OSC 7501 status record.
type statusRecord struct {
	State string `json:"state"` // State is idle, working, done, blocked or error.
	Kind  string `json:"kind"`  // Kind is the kind of a blocked state, for example permission.
	Msg   string `json:"msg"`   // Msg is the message of the state.
}

// memberIdle reports whether the member of term is idle. It returns an
// error that matches errMemberEnded when the terminal is not live, and one
// that matches errDialog when the member is blocked: the test answers no
// dialog.
func memberIdle(term terminal) (bool, error) {
	if term.State != stateLive {
		return false, fmt.Errorf("%w: state %q", errMemberEnded, term.State)
	}
	s := term.Status
	if s == nil {
		return false, nil
	}
	if s.State == stateBlocked {
		return false, fmt.Errorf("%w: %s %q", errDialog, s.Kind, s.Msg)
	}
	return s.State == stateIdle, nil
}

// screenHas reports whether screen holds text when both have no white
// space, so that a line that the terminal wraps still matches.
func screenHas(screen, text string) bool {
	return strings.Contains(strings.Join(strings.Fields(screen), ""), strings.Join(strings.Fields(text), ""))
}

// checkClaudeMD returns an error that matches errClaudeMD when the answer of
// a member, one path on each line, does not name the project file or names
// the user file. A line counts when it equals the path after trimming
// spaces and backticks.
func checkClaudeMD(answer, project, user string) error {
	var paths []string
	for line := range strings.Lines(answer) {
		paths = append(paths, strings.Trim(line, " \t\r\n`"))
	}
	if !slices.Contains(paths, project) {
		return fmt.Errorf("%w: %s is not loaded; answer %q", errClaudeMD, project, answer)
	}
	if slices.Contains(paths, user) {
		return fmt.Errorf("%w: the user file %s is loaded; update ADR 0010 and the README", errClaudeMD, user)
	}
	return nil
}

// checkSkills returns an error that matches errSkills when skills is empty,
// holds a name in user, or holds a plugin skill "<plugin>:<name>" whose
// plugin is not in plugins.
func checkSkills(skills, user, plugins []string) error {
	if len(skills) == 0 {
		return fmt.Errorf("%w: no skills to compare", errSkills)
	}
	var bad []string
	for _, s := range skills {
		prefix, _, namespaced := strings.Cut(s, ":")
		if slices.Contains(user, s) || (namespaced && !slices.Contains(plugins, prefix)) {
			bad = append(bad, s)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%w: from the user: %v (all: %v)", errSkills, bad, skills)
	}
	return nil
}

// userPlugins returns the names of the plugins that the user installed,
// in <configDir>/plugins/installed_plugins.json, and turned on, in
// enabledPlugins of <configDir>/settings.json, sorted. Only these can leak
// into a session. A missing file gives none.
func userPlugins(configDir string) ([]string, error) {
	var installed struct {
		Plugins map[string]json.RawMessage `json:"plugins"`
	}
	var settings struct {
		EnabledPlugins map[string]bool `json:"enabledPlugins"` //nolint:tagliatelle // Claude's key.
	}
	for _, f := range []struct {
		name string
		doc  any
	}{
		{filepath.Join("plugins", "installed_plugins.json"), &installed},
		{"settings.json", &settings},
	} {
		//nolint:gosec // G703: configDir is the Claude config folder of the user that runs the test.
		data, err := os.ReadFile(filepath.Join(configDir, f.name))
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err == nil {
			err = json.Unmarshal(data, f.doc)
		}
		if err != nil {
			return nil, fmt.Errorf("user plugins: %w", err)
		}
	}
	var names []string
	for id := range installed.Plugins {
		if settings.EnabledPlugins[id] {
			name, _, _ := strings.Cut(id, "@")
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

// checkTokenEconomizer returns an error that matches errTE unless teHome
// holds the state of a repository and no errors.log. A hook that cannot
// import its package also exits 0 and prints {}, so only the state files
// show that it works.
func checkTokenEconomizer(teHome string) error {
	state, err := filepath.Glob(filepath.Join(teHome, "repos", "*", "repo.json"))
	if err != nil || len(state) == 0 {
		return fmt.Errorf("%w: no repos/*/repo.json in %s (%w)", errTE, teHome, err)
	}
	errLog, err := os.ReadFile(filepath.Clean(filepath.Join(teHome, "errors.log")))
	if err == nil {
		return fmt.Errorf("%w: errors.log: %s", errTE, errLog)
	}
	return nil
}

// userSkills returns the names of the folders in <configDir>/skills that
// hold a SKILL.md, the user skills of Claude Code. A missing folder gives
// none.
func userSkills(configDir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(configDir, "skills"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("user skills: %w", err)
	}
	var names []string
	for _, e := range entries {
		_, err := fs.Stat(os.DirFS(filepath.Join(configDir, "skills")), e.Name()+"/SKILL.md")
		if e.IsDir() && err == nil {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func TestCheckHCEnv(t *testing.T) {
	t.Parallel()
	const testCore = hcSession + "=at-test-ab12"
	cases := []struct {
		name string
		env  []string
		ok   bool
	}{
		{"none", []string{envPath}, false},
		{"default core", []string{hcSession + "=default"}, false},
		{caseEmpty, []string{hcSession + "="}, false},
		{"prefix only", []string{hcSession + "=" + testPrefix}, false},
		{"last wins", []string{hcSession + "=at-test-x", hcSession + "=default"}, false},
		{"socket", []string{testCore, "HC_SOCKET=/run/user/1000/herdr-core/default.sock"}, false},
		{"terminal socket", []string{"HC_TERMINAL_SOCKET=/tmp/t.sock", testCore}, false},
		{"terminal id", []string{testCore, "HC_TERMINAL_ID=t3"}, false},
		{"test core", []string{envPath, testCore}, true},
		{"live prefix only", []string{hcSession + "=" + livePrefix}, false},
		{"live core", []string{hcSession + "=" + corePrefix + "x"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkHCEnv(c.env)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errUnsafeHCEnv)) {
				t.Errorf("checkHCEnv(%q) = %v, want ok %v", c.env, err, c.ok)
			}
		})
	}
}

// TestLiveNames checks each name that a live test gives to hc machine add, or to
// a core of such a test, against the form that hc takes.
func TestLiveNames(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	form := regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,31}$`)
	for _, name := range []string{coreName(session.NewID(liveTeamID, time.Now())), viewName(t), machineName} {
		compared()
		if !form.MatchString(name) {
			t.Errorf("hc refuses the name %q: it has %d characters", name, len(name))
		}
	}
}

func TestWaitNone(t *testing.T) {
	t.Parallel()
	const limit = time.Minute
	compared := testutil.CountCases(t, 4)
	for name, c := range map[string]struct {
		ends time.Duration // ends is the time when the process ends.
		err  error
		want []int
		took time.Duration
	}{
		"none":              {0, nil, nil, 0},
		"ends":              {30 * time.Second, nil, nil, 30 * time.Second},
		"never ends":        {time.Hour, nil, []int{7}, limit},
		"a look that fails": {time.Hour, fs.ErrPermission, []int{7}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				begin := time.Now()
				got, err := waitNone(limit, func() ([]int, error) {
					if time.Since(begin) >= c.ends {
						return nil, c.err
					}
					return []int{7}, c.err
				})
				if took := time.Since(begin); !slices.Equal(got, c.want) || !errors.Is(err, c.err) || took != c.took {
					t.Errorf("waitNone = %v, %v after %v, want %v, %v after %v", got, err, took, c.want, c.err, c.took)
				}
			})
		})
	}
}

func TestChildEnv(t *testing.T) {
	t.Parallel()
	base := []string{
		envPath, "HC_SESSION=default", "HC_SOCKET=/s", "HC_TERMINAL_SOCKET=/t", "HC_TERMINAL_ID=t3",
		"XDG_CONFIG_HOME=/c", "XDG_STATE_HOME=/s", "AI_AGENT=x", "CLAUDECODE=1", "CLAUDE_CODE_X=1",
		"CLAUDE_CONFIG_DIR=/cfg", "GIT_DIR=/v/.git", "GIT_CONFIG_COUNT=1",
	}
	got := childEnv(base, hcSession+"=at-test-1")
	want := []string{envPath, "CLAUDE_CONFIG_DIR=/cfg", hcSession + "=at-test-1"}
	if !slices.Equal(got, want) {
		t.Errorf("childEnv = %q, want %q", got, want)
	}
	err := checkHCEnv(got)
	if err != nil {
		t.Errorf("checkHCEnv(childEnv) = %v", err)
	}
}

func TestCheckMode(t *testing.T) {
	t.Parallel()
	cases := []struct {
		persona, reported string
		ok                bool
	}{
		{probeMode, probeMode, true},
		{modeManual, modeAlias, true},
		{probeMode, modeAlias, false},
		{modeManual, modeManual, false},
		{modeManual, probeMode, false},
		{"acceptEdits", modeAlias, false},
		{"", "", false},
	}
	for _, c := range cases {
		t.Run(c.persona+"/"+c.reported, func(t *testing.T) {
			t.Parallel()
			err := checkMode(c.persona, c.reported)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errMode)) {
				t.Errorf("checkMode(%q, %q) = %v, want ok %v", c.persona, c.reported, err, c.ok)
			}
		})
	}
}

func TestCheckTools(t *testing.T) {
	t.Parallel()
	known := []string{toolRead, "Bash"}
	cases := []struct {
		name  string
		tools []string
		ok    bool
	}{
		{"known", []string{toolRead, "Bash"}, true},
		{"mcp tool", []string{toolRead, "mcp__x__y"}, true},
		{caseEmpty, nil, false},
		{"unknown", []string{toolRead, "Nope"}, false},
		{"single underscore", []string{"mcp_x"}, false},
		{"mcp-like name", []string{"mcpTool"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkTools(c.tools, known)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errTools)) {
				t.Errorf("checkTools(%q) = %v, want ok %v", c.tools, err, c.ok)
			}
		})
	}
}

func TestCheckPlugins(t *testing.T) {
	t.Parallel()
	own := plugin{probePlugin, "/s/plugins/project/probe"}
	core := plugin{"tokeneconomizer", "/s/machines/local/plugins/source/tokeneconomizer"}
	member := append([]plugin{own}, builtinOn()...)
	without := func(name string) []plugin {
		return slices.DeleteFunc(slices.Clone(member), func(p plugin) bool { return p.Name == name })
	}
	with := func(name string) []plugin {
		return append(slices.Clone(member), plugin{name, pathBuiltin})
	}
	cases := []struct {
		name         string
		loaded, want []plugin
		ok           bool
	}{
		{"exact", []plugin{own}, []plugin{own}, true},
		{"two in another order", []plugin{core, own}, []plugin{own, core}, true},
		{"no expected plugin", nil, nil, false},
		{"missing", nil, []plugin{own}, false},
		{"one of two missing", []plugin{own}, []plugin{own, core}, false},
		{"built-in extra", []plugin{own, {"cc-plugin-verbs", pathBuiltin}}, []plugin{own}, false},
		{"the built-ins that are on", member, member, true},
		{"no agents-md", without("cc-plugin-agents-md"), member, false},
		{"no flag-gate", without("cc-plugin-flag-gate"), member, false},
		{"no privacy", without("cc-plugin-privacy"), member, false},
		{"flag too", with("cc-plugin-flag"), member, false},
		{"verbs too", with("cc-plugin-verbs"), member, false},
		{"other path", []plugin{{probePlugin, "/home/u/plugins/probe"}}, []plugin{own}, false},
		{"other name", []plugin{{"user-probe", own.Path}}, []plugin{own}, false},
	}
	compared := testutil.CountCases(t, 14)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			err := checkPlugins(c.loaded, c.want)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errPlugins)) {
				t.Errorf("checkPlugins = %v, want ok %v", err, c.ok)
			}
		})
	}
}

func TestCheckMCP(t *testing.T) {
	t.Parallel()
	cg := mcpServer{codegraph, statusConnected, sourceDynamic}
	cases := []struct {
		name   string
		loaded []mcpServer
		want   []string
		ok     bool
	}{
		{"exact", []mcpServer{cg}, []string{codegraph}, true},
		{"no expected server", nil, nil, false},
		{"missing", nil, []string{codegraph}, false},
		{"connector extra", []mcpServer{cg, {"claude.ai Gmail", "needs-auth", "claudeai"}}, []string{codegraph}, false},
		{"user server", []mcpServer{{codegraph, statusConnected, "user"}}, []string{codegraph}, false},
		{"failed", []mcpServer{{codegraph, "failed", sourceDynamic}}, []string{codegraph}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkMCP(c.loaded, c.want)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errMCP)) {
				t.Errorf("checkMCP = %v, want ok %v", err, c.ok)
			}
		})
	}
}

func TestCheckCodegraphFromCache(t *testing.T) {
	t.Parallel()
	const cache = "/c"
	const own = "/c/releases/codegraph/v1.6.7-linux-amd64/bin/codegraph"
	env := func(noUpdateCheck, telemetry string) map[string]string {
		return map[string]string{"CODEGRAPH_NO_UPDATE_CHECK": noUpdateCheck, "CODEGRAPH_TELEMETRY": telemetry}
	}
	good := env("1", "0")
	cases := []struct {
		name, command string
		env           map[string]string
		ok            bool
	}{
		{"cache", own, good, true},
		{"path", codegraph, good, false},
		{"other cache", "/d/releases/codegraph/v1.6.7-linux-amd64/bin/codegraph", good, false},
		{"other program", "/c/releases/codegraph/v1.6.7-linux-amd64/bin/node", good, false},
		{"no update check missing", own, env("", "0"), false},
		{"telemetry missing", own, env("1", ""), false},
		{"telemetry on", own, env("1", "1"), false},
	}
	compared := testutil.CountCases(t, 7)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			err := checkCodegraphFromCache(c.command, c.env, cache)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errCodegraph)) {
				t.Errorf("checkCodegraphFromCache = %v, want ok %v", err, c.ok)
			}
		})
	}
}

// writeFiles writes each file of files (path below dir to content) that
// has content.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for file, content := range files {
		if content == "" {
			continue
		}
		p := filepath.Join(dir, file)
		err := os.MkdirAll(filepath.Dir(p), 0o750)
		if err == nil {
			err = os.WriteFile(p, []byte(content), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUserPlugins(t *testing.T) {
	t.Parallel()
	const installed = `{"version":2,"plugins":{"sp@m1":[],"te@m2":[],"te@m3":[],"off@m1":[]}}`
	cases := []struct {
		name, installed, settings string
		want                      []string
		ok                        bool
	}{
		{
			"installed and on", installed,
			`{"enabledPlugins":{"sp@m1":true,"te@m2":true,"te@m3":true,"off@m1":false}}`,
			[]string{"sp", "te"},
			true,
		},
		{"on but not installed", installed, `{"enabledPlugins":{"gone@m1":true}}`, nil, true},
		{"no enabledPlugins", installed, `{}`, nil, true},
		{"no settings", installed, "", nil, true},
		{"no installed file", "", `{"enabledPlugins":{"sp@m1":true}}`, nil, true},
		{"bad installed file", "{", `{}`, nil, false},
		{"bad settings", installed, "{", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{
				filepath.Join("plugins", "installed_plugins.json"): c.installed, "settings.json": c.settings,
			})
			got, err := userPlugins(dir)
			if c.ok != (err == nil) || !slices.Equal(got, c.want) {
				t.Errorf("userPlugins = %v, %v; want %v, ok %v", got, err, c.want, c.ok)
			}
		})
	}
}

func TestCheckTokenEconomizer(t *testing.T) {
	t.Parallel()
	const repoJSON = "repos/r-1/repo.json"
	cases := []struct {
		name  string
		files []string
		ok    bool
	}{
		{"state", []string{repoJSON, "index.json"}, true},
		{caseEmpty, nil, false},
		{"index only", []string{"index.json"}, false},
		{"errors.log", []string{repoJSON, "errors.log"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for _, f := range c.files {
				p := filepath.Join(dir, filepath.FromSlash(f))
				err := os.MkdirAll(filepath.Dir(p), 0o750)
				if err == nil {
					err = os.WriteFile(p, []byte("{}"), 0o600)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			err := checkTokenEconomizer(dir)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errTE)) {
				t.Errorf("checkTokenEconomizer = %v, want ok %v", err, c.ok)
			}
		})
	}
}

func TestCheckMemory(t *testing.T) {
	t.Parallel()
	cases := []struct {
		raw string
		ok  bool
	}{
		{"", true},
		{"null", true},
		{"{}", true},
		{`{"auto":"/home/u/.claude/projects/x/memory/"}`, false},
		{`"x"`, false},
	}
	for _, c := range cases {
		t.Run(c.raw, func(t *testing.T) {
			t.Parallel()
			err := checkMemory(json.RawMessage(c.raw))
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errMemory)) {
				t.Errorf("checkMemory(%s) = %v, want ok %v", c.raw, err, c.ok)
			}
		})
	}
}

func TestCheckSkills(t *testing.T) {
	t.Parallel()
	user, plugins := []string{"mine"}, []string{probePlugin}
	cases := []struct {
		name   string
		skills []string
		ok     bool
	}{
		{"bundled", []string{skillDebug, "simplify"}, true},
		{"persona plugin", []string{skillDebug, probePlugin + ":check"}, true},
		{caseEmpty, nil, false},
		{"user skill", []string{skillDebug, "mine"}, false},
		{"user plugin", []string{skillDebug, "superpowers:brainstorming"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkSkills(c.skills, user, plugins)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errSkills)) {
				t.Errorf("checkSkills(%q) = %v, want ok %v", c.skills, err, c.ok)
			}
		})
	}
}

func TestUserSkills(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	got, err := userSkills(dir)
	if err != nil || got != nil {
		t.Errorf("missing folder: %v, %v", got, err)
	}
	// synced holds skills one level down, and empty holds none: neither is
	// a skill.
	for _, f := range []string{"skills/a/SKILL.md", "skills/b/SKILL.md", "skills/synced/u1/c/SKILL.md"} {
		p := filepath.Join(dir, filepath.FromSlash(f))
		err = os.MkdirAll(filepath.Dir(p), 0o750)
		if err == nil {
			err = os.WriteFile(p, nil, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	err = os.MkdirAll(filepath.Join(dir, "skills", "empty"), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(filepath.Join(dir, "skills", "file.md"), nil, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	got, err = userSkills(dir)
	if err != nil || !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("userSkills = %v, %v; want [a b]", got, err)
	}
}

func TestCheckClaudeMD(t *testing.T) {
	t.Parallel()
	const project, user = "/p/CLAUDE.md", "/u/CLAUDE.md"
	cases := []struct {
		name, answer string
		ok           bool
	}{
		{"project only", "/p/CLAUDE.md\n", true},
		{"quoted", " `/p/CLAUDE.md` \r\n", true},
		{"both", "/p/CLAUDE.md\n/u/CLAUDE.md\n", false},
		{"user only", "/u/CLAUDE.md", false},
		{caseEmpty, "", false},
		{"prefix only", "/p/CLAUDE.md.bak\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkClaudeMD(c.answer, project, user)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errClaudeMD)) {
				t.Errorf("checkClaudeMD(%q) = %v, want ok %v", c.answer, err, c.ok)
			}
		})
	}
}

func TestMemberIdle(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		term terminal
		idle bool
		err  error
	}{
		{"idle", terminal{State: stateLive, Status: &statusRecord{State: stateIdle}}, true, nil},
		{"no status", terminal{State: stateLive}, false, nil},
		{"working", terminal{State: stateLive, Status: &statusRecord{State: stateWorking}}, false, nil},
		{"trust prompt", terminal{State: stateLive, Status: &statusRecord{
			State: stateBlocked, Kind: kindPermission, Msg: trustMsg,
		}}, false, errDialog},
		{"question", terminal{State: stateLive, Status: &statusRecord{
			State: stateBlocked, Kind: kindQuestion,
		}}, false, errDialog},
		{"finished", terminal{State: stateFinished, Status: &statusRecord{State: stateIdle}}, false, errMemberEnded},
		{caseEmpty, terminal{}, false, errMemberEnded},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			idle, err := memberIdle(c.term)
			if idle != c.idle || (err == nil) != (c.err == nil) || (c.err != nil && !errors.Is(err, c.err)) {
				t.Errorf("memberIdle(%+v) = %v, %v; want %v, %v", c.term, idle, err, c.idle, c.err)
			}
		})
	}
}

func TestScreenHas(t *testing.T) {
	t.Parallel()
	const reason = "t-developer-abc123 can send messages only to t-lead-abc123"
	cases := []struct {
		name   string
		screen string
		want   bool
	}{
		{"one line", "  ⎿  Error: " + reason + "\n", true},
		{"wrapped", "  ⎿  Error: t-developer-abc123 can send messages\n     only to t-lead-abc123\n", true},
		{"other recipient", "  ⎿  Error: t-developer-abc123 can send messages only to t-other-abc123\n", false},
		{"cut", "  ⎿  Error: t-developer-abc123 can send messages only to\n", false},
		{caseEmpty, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := screenHas(c.screen, reason); got != c.want {
				t.Errorf("screenHas(%q) = %v, want %v", c.screen, got, c.want)
			}
		})
	}
}
