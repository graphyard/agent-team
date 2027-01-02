// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/resolve"
)

const (
	keyAllow  = "allow"
	keyModel  = "model"
	keyName   = "name"
	keyMode   = "permission_mode"
	keyDirs   = "add_dirs"
	toolRead  = "Read"
	toolFetch = "WebFetch"
	toolAgent = "Agent"
	dir       = "/t/machines/local/dev"
	// sessionDir is the session folder of dir.
	sessionDir = "/t"
	memberID   = "dev"
	modelOpus  = "opus"
	keyEffort  = "effort"
	keyMName   = "model.name"
	keyMEff    = "model.effort"
	effHigh    = "high"
	changed    = "changed"
	envShared  = "SHARED"
	capPath    = "/s/cap"
	srvGraph   = "graph"
	argServe   = "serve"
	graphDir   = "/s/g"
	persona    = "persona"
	envUpdate  = "DISABLE_AUTOUPDATER"
	envMemory  = "CLAUDE_CODE_DISABLE_AUTO_MEMORY"
	envGitN    = "GIT_CONFIG_COUNT"
	envGitKey  = "GIT_CONFIG_KEY_0"
	envGitVal  = "GIT_CONFIG_VALUE_0"
	envGitArg  = "GIT_CONFIG_PARAMETERS"
	envPrune   = "PRUNE"
	pluginDir  = "--plugin-dir"
	session    = "t-dev-a1b2c3"
)

func full() *resolve.Member {
	return &resolve.Member{
		Name:        memberID,
		SessionName: session,
		Prompt:      "be good\n",
		Persona: map[string]any{
			"provider": "claude",
			keyModel:   map[string]any{keyName: modelOpus, keyEffort: effHigh, "fallback": "sonnet"},
			keyMode:    "acceptEdits",
			"tools": map[string]any{
				keyAllow: []any{toolRead, "Bash(git:*)"},
				"deny":   []any{toolFetch},
			},
			keyDirs:      []any{"/a", "/b"},
			"budget_usd": 2.5,
			envProgram:   map[string]any{"FOO": "bar"},
		},
		Plugins: []resolve.Plugin{
			{Library: "lib", Path: "plugins/zeta", Abs: "/lib/zeta"},
			{Library: "lib", Path: "plugins/alpha", Abs: "/lib/alpha"},
		},
	}
}

func TestArgsFullPersona(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(full(), claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"--name", session, "--model", modelOpus, "--effort", effHigh,
		"--fallback-model", "sonnet", "--permission-mode", "acceptEdits",
		"--setting-sources", "project,local",
		"--settings", dir + "/claude/settings.json",
		"--strict-mcp-config",
		"--mcp-config", dir + "/claude/mcp.json",
		"--system-prompt-file", dir + "/claude/system-prompt.md",
		"--allowed-tools", "Bash(git:*),Read",
		"--disallowed-tools", strings.Join(outside(toolSend, toolFetch), ","),
		pluginDir, "/t/machines/local/plugins/lib/alpha",
		pluginDir, "/t/machines/local/plugins/lib/zeta",
		"--max-budget-usd", "2.5",
	}
	if !slices.Equal(out.Args, want) {
		t.Errorf("args\n got %q\nwant %q", out.Args, want)
	}
	if out.Plugins["plugins/lib/alpha"] != "/lib/alpha" || out.Plugins["plugins/lib/zeta"] != "/lib/zeta" ||
		len(out.Plugins) != 2 {
		t.Errorf("plugins = %v", out.Plugins)
	}
	if string(out.SystemPrompt) != "be good\n" {
		t.Errorf("prompt = %q", out.SystemPrompt)
	}
	if out.Env["FOO"] != "bar" {
		t.Errorf("env = %v", out.Env)
	}
}

func TestArgsMinimalPersona(t *testing.T) {
	t.Parallel()
	m := &resolve.Member{Name: memberID, SessionName: session, Persona: map[string]any{
		"model":           map[string]any{"name": modelOpus, keyEffort: "low"},
		"permission_mode": "manual",
	}}
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"--name", session, "--model", modelOpus, "--effort", "low", "--permission-mode", "manual",
		"--setting-sources", "project,local",
		"--settings", dir + "/claude/settings.json",
		"--strict-mcp-config",
		"--mcp-config", dir + "/claude/mcp.json",
		"--system-prompt-file", dir + "/claude/system-prompt.md",
		"--disallowed-tools", strings.Join(outside(toolSend), ","),
	}
	if !slices.Equal(out.Args, want) {
		t.Errorf("args\n got %q\nwant %q", out.Args, want)
	}
	wantSettings := "{\n" + isolationSettings + guardHooks +
		"  \"permissions\": {\n    \"allow\": [],\n    \"defaultMode\": \"manual\",\n" +
		"    " + denyJSON(outside(toolSend)) + "\n  },\n" + lastSettings + "}\n"
	if string(out.Settings) != wantSettings {
		t.Errorf("settings = %q", out.Settings)
	}
}

// TestEmptyAddDirsGiveNoKey checks that an empty or null add_dirs list
// gives no additionalDirectories key in settings.json and no --add-dir.
func TestEmptyAddDirsGiveNoKey(t *testing.T) {
	t.Parallel()
	for name, dirs := range map[string]any{"empty": []any{}, "null": nil} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := full()
			m.Persona[keyDirs] = dirs
			out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(out.Settings), "additionalDirectories") {
				t.Errorf("settings = %s", out.Settings)
			}
			if slices.Contains(out.Args, "--add-dir") {
				t.Errorf("args = %q", out.Args)
			}
		})
	}
}

// TestAddDirsKeepOrderAndRepeats checks that additionalDirectories holds
// the add_dirs folders as the persona gives them: not sorted, and with
// repeats kept, also next to each other.
func TestAddDirsKeepOrderAndRepeats(t *testing.T) {
	t.Parallel()
	m := full()
	m.Persona[keyDirs] = []any{"/b", "/b", "/a"}
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var s map[string]json.RawMessage
	err = json.Unmarshal(out.Settings, &s)
	if err != nil {
		t.Fatal(err)
	}
	var perms map[string]any
	err = json.Unmarshal(s["permissions"], &perms)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := perms["additionalDirectories"].([]any)
	if want := []any{"/b", "/b", "/a"}; !ok || !slices.Equal(got, want) {
		t.Errorf("additionalDirectories = %v, want %v", got, want)
	}
}

// isolationSettings is the part of each settings.json that turns off auto
// memory and sets each Claude Code built-in plugin on or off, but the two
// guards that an organization controls.
const isolationSettings = `  "autoMemoryEnabled": false,
  "enabledPlugins": {
    "cc-plugin-agents-md@builtin": true,
    "cc-plugin-btw@builtin": false,
    "cc-plugin-buddy@builtin": false,
    "cc-plugin-diff@builtin": false,
    "cc-plugin-easel@builtin": false,
    "cc-plugin-example-prompts@builtin": false,
    "cc-plugin-flag-gate@builtin": true,
    "cc-plugin-flag@builtin": false,
    "cc-plugin-keep-awake@builtin": false,
    "cc-plugin-mermaid@builtin": false,
    "cc-plugin-mods-guide@builtin": false,
    "cc-plugin-plan@builtin": false,
    "cc-plugin-plugin-authoring@builtin": false,
    "cc-plugin-privacy@builtin": true,
    "cc-plugin-promos@builtin": false,
    "cc-plugin-responsive-mode@builtin": false,
    "cc-plugin-telemetry@builtin": false,
    "cc-plugin-terminal-progress@builtin": false,
    "cc-plugin-tips@builtin": false,
    "cc-plugin-title-mark@builtin": false,
    "cc-plugin-verbs@builtin": false,
    "cc-plugin-you-should-know@builtin": false,
    "claude-platform@builtin": false
  },
`

// guardHooks is the hooks key of each settings.json of the member session
// with no recipients and no state folder: the guard.
const guardHooks = `  "hooks": {
    "PreToolUse": [
      {
        "hooks": [
          {
            "command": "trap 'echo '\\''t-dev-a1b2c3: the guard could not run'\\'' \u003e\u00262; exit 2' EXIT; ` +
	`command -p python3 -I '/t/machines/local/dev/claude/hooks/guard.py' \u0026\u0026 trap - EXIT",
            "onFailure": "block",
            "timeout": 30,
            "type": "command"
          }
        ],
        "matcher": "Bash|Monitor|Read|Grep|Edit|Write|NotebookEdit"
      }
    ]
  },
`

// denyJSON returns the deny key of the permissions of settings.json with rules.
func denyJSON(rules []string) string {
	return "\"deny\": [\n      \"" + strings.Join(rules, "\",\n      \"") + "\"\n    ]"
}

// lastSettings is the last three keys of each settings.json: the option of a
// built-in plugin, the animations that are off, and the skill that is off.
const lastSettings = `  "pluginConfigs": {
    "cc-plugin-agents-md@builtin": {
      "options": {
        "instructionFiles": "claude-md-or-agents-md"
      }
    }
  },
  "prefersReducedMotion": true,
  "skillOverrides": {
    "auto-mode-setup": "off"
  }
`

func TestSettingsJSON(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(full(), claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n" + isolationSettings + guardHooks + `  "permissions": {
    "additionalDirectories": [
      "/a",
      "/b"
    ],
    "allow": [
      "Bash(git:*)",
      "Read"
    ],
    "defaultMode": "acceptEdits",
    ` + denyJSON(outside(toolSend, toolFetch)) + `
  },
` + lastSettings + `}
`
	if string(out.Settings) != want {
		t.Errorf("settings = %q", out.Settings)
	}
}

func TestCapabilityOutputs(t *testing.T) {
	t.Parallel()
	m := full()
	m.Persona["env"] = map[string]any{"MINE": "p", envShared: persona}
	m.MCPServers = testServers()
	m.Env = map[string]string{envShared: "capability", "CAP": capPath}
	m.Allow = []string{"mcp__graph__explore", toolRead}
	m.Deny = []string{toolAgent}
	m.Capabilities = []string{"graph", "core:facts"}
	m.ProtocolRoles = []string{roleLead}
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	const wantMCP = `{"mcpServers":{"alpha":{"command":"alpha"},` +
		`"graph":{"command":"graph","args":["serve","--mcp"],"env":{"G":"/s/g"},"alwaysLoad":true}}}` + "\n"
	if string(out.MCP) != wantMCP {
		t.Errorf("mcp\n got %s\nwant %s", out.MCP, wantMCP)
	}
	wantEnv := map[string]string{
		"MINE": "p", envShared: persona, "CAP": capPath,
		envUpdate: "1", envMemory: "1",
		envGitN: "1", envGitKey: "safe.bareRepository", envGitVal: "explicit", envGitArg: "",
	}
	if !maps.Equal(out.Env, wantEnv) {
		t.Errorf("env = %v, want %v", out.Env, wantEnv)
	}
	i := slices.Index(out.Args, "--allowed-tools")
	if i < 0 || out.Args[i+1] != "Bash(git:*),Read,mcp__graph__explore" ||
		out.Args[i+3] != strings.Join(outside(toolAgent, toolSend, toolFetch), ",") {
		t.Errorf("args = %q", out.Args)
	}
	if !strings.Contains(string(out.Settings), denyJSON(outside(toolAgent, toolSend, toolFetch))) {
		t.Errorf("settings = %s", out.Settings)
	}
	wantEff := claude.Effective{
		Capabilities: []string{"graph", "core:facts"},
		Tools: claude.Tools{
			Allow: []string{"Bash(git:*)", toolRead, "mcp__graph__explore"},
			Deny:  outside(toolAgent, toolSend, toolFetch),
		},
		Env:        wantEnv,
		MCPServers: testServers(),

		ProtocolRoles: []string{roleLead},
	}
	if !reflect.DeepEqual(out.Effective, wantEff) {
		t.Errorf("effective\n got %+v\nwant %+v", out.Effective, wantEff)
	}
	m.Env["CAP"] = changed
	m.MCPServers[srvGraph].Args[0] = changed
	m.MCPServers[srvGraph].Env["G"] = changed
	m.Capabilities[0] = changed
	m.ProtocolRoles[0] = changed
	if out.Effective.ProtocolRoles[0] != roleLead {
		t.Error("effective roles share the member list")
	}
	if out.Effective.Capabilities[0] != srvGraph {
		t.Error("effective capabilities share the member list")
	}
	if out.Env["CAP"] != capPath || out.Effective.Env["CAP"] != capPath {
		t.Error("output env shares the member env")
	}
	if g := out.Effective.MCPServers[srvGraph]; g.Args[0] != argServe || g.Env["G"] != graphDir {
		t.Errorf("effective MCP servers share the member servers: %+v", g)
	}
}

// roleLead is a role of a member.
const roleLead = "x#lead"

// testServers returns two MCP servers, one with each setting.
func testServers() map[string]resolve.MCPServer {
	return map[string]resolve.MCPServer{
		srvGraph: {
			Command: srvGraph, Args: []string{argServe, "--mcp"}, Env: map[string]string{"G": graphDir},
			AlwaysLoad: true,
		},
		"alpha": {Command: "alpha"},
	}
}

func TestEffectiveEmpty(t *testing.T) {
	t.Parallel()
	m := full()
	m.Persona = map[string]any{keyModel: full().Persona[keyModel], keyMode: "plan"}
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(out.Effective)
	if err != nil {
		t.Fatal(err)
	}
	deny, err := json.Marshal(outside(toolSend))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"capabilities":[],"tools":{"allow":[],"deny":` + string(deny) + `},` +
		`"env":{"CLAUDE_CODE_DISABLE_AUTO_MEMORY":"1",` +
		`"DISABLE_AUTOUPDATER":"1","GIT_CONFIG_COUNT":"1","GIT_CONFIG_KEY_0":"safe.bareRepository",` +
		`"GIT_CONFIG_PARAMETERS":"","GIT_CONFIG_VALUE_0":"explicit"},"mcp_servers":{},"protocol_roles":[]}`
	if string(got) != want {
		t.Errorf("effective = %s, want %s", got, want)
	}
}

func TestMCPEmpty(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(full(), claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if string(out.MCP) != "{\"mcpServers\":{}}\n" {
		t.Errorf("mcp = %q", out.MCP)
	}
}

func TestCoreEnvWins(t *testing.T) {
	t.Parallel()
	m := full()
	m.Persona["env"] = map[string]any{envShared: persona, envPrune: "on", envUpdate: "0"}
	m.Env = map[string]string{envShared: "capability"}
	m.CoreEnv = map[string]string{envPrune: "off", "HOME_DIR": "/state"}
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		envShared: persona, envPrune: "off", "HOME_DIR": "/state",
		envUpdate: "1", envMemory: "1",
		envGitN: "1", envGitKey: "safe.bareRepository", envGitVal: "explicit", envGitArg: "",
	}
	if !maps.Equal(out.Env, want) || !maps.Equal(out.Effective.Env, want) {
		t.Errorf("env = %v, effective env = %v, want %v", out.Env, out.Effective.Env, want)
	}
}

func TestPluginFolders(t *testing.T) {
	t.Parallel()
	m := full()
	m.Plugins = []resolve.Plugin{
		{Library: "core", Path: "plugins/te", Abs: "/c/plugins/te"},
		{Library: "project", Path: "plugins/one/p", Abs: "/p/plugins/one/p"},
		{Library: "ext", Path: "tools/q", Abs: "/e/tools/q"},
	}
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"plugins/core/te": "/c/plugins/te", "plugins/project/one/p": "/p/plugins/one/p",
		"plugins/ext/tools/q": "/e/tools/q",
	}
	if !maps.Equal(out.Plugins, want) {
		t.Errorf("plugins = %v, want %v", out.Plugins, want)
	}
	var dirs []string
	for i, a := range out.Args {
		if a == pluginDir {
			dirs = append(dirs, out.Args[i+1])
		}
	}
	wantDirs := []string{
		"/t/machines/local/plugins/core/te", "/t/machines/local/plugins/ext/tools/q",
		"/t/machines/local/plugins/project/one/p",
	}
	if !slices.Equal(dirs, wantDirs) {
		t.Errorf("plugin dirs = %q, want %q", dirs, wantDirs)
	}
}

func TestEnvForced(t *testing.T) {
	t.Parallel()
	for _, key := range []string{envUpdate, envMemory} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			m := full()
			m.Persona["env"] = map[string]any{key: "0", "X": "y"}
			out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			if out.Env[key] != "1" || out.Env["X"] != "y" {
				t.Errorf("env = %v", out.Env)
			}
			m.Persona["env"] = nil
			out, err = claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			if out.Env[key] != "1" {
				t.Errorf("env = %v", out.Env)
			}
		})
	}
}

func TestBudgetFormatting(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		in   any
		want string
	}{
		{"int", 5, "5"},
		{"float whole", 5.0, "5"},
		{"float", 2.5, "2.5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := full()
			m.Persona["budget_usd"] = tc.in
			out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			if got := out.Args[len(out.Args)-1]; got != tc.want {
				t.Errorf("budget = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPluginNameCollision(t *testing.T) {
	t.Parallel()
	m := full()
	m.Plugins = []resolve.Plugin{
		{Library: "x", Path: "plugins/p", Abs: "/x/p"},
		{Library: "y", Path: "plugins/p", Abs: "/y/p"},
	}
	_, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if !errors.Is(err, claude.ErrPluginCollision) {
		t.Fatalf("err = %v", err)
	}
	var pe *claude.PluginCollisionError
	if !errors.As(err, &pe) || pe.Name != "p" {
		t.Fatalf("err = %v", err)
	}
	if err.Error() != "plugins /x/p and /y/p both named p" {
		t.Errorf("msg = %q", err.Error())
	}
}

func TestValueErrorMessage(t *testing.T) {
	t.Parallel()
	var err error = &claude.ValueError{Member: "dev", Key: "tools.deny", Want: "a list of strings"}
	if got, want := err.Error(), "member dev: persona tools.deny must be a list of strings"; got != want {
		t.Errorf("msg = %q, want %q", got, want)
	}
	if !errors.Is(err, claude.ErrBadValue) {
		t.Error("the error does not match ErrBadValue")
	}
}

func TestBadValues(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, key string
		val       any
	}{
		{"deny element", "tools.deny", map[string]any{keyAllow: []any{toolRead}, "deny": []any{toolFetch, 3}}},
		{"allow type", "tools.allow", map[string]any{keyAllow: toolRead}},
		{"tools type", "tools", "x"},
		{"model type", "model", 5},
		{"model name", keyMName, map[string]any{keyName: 5}},
		{"model effort", keyMEff, map[string]any{keyName: "o", keyEffort: true}},
		{"model fallback", "model.fallback", map[string]any{keyName: "o", keyEffort: effHigh, "fallback": 1}},
		{keyDirs, keyDirs, []any{"/a", 1}},
		{"budget", "budget_usd", "5"},
		{"env type", "env", []any{"A"}},
		{"env value", "env.A", map[string]any{"A": 1}},
		{"mode type", keyMode, 4},
		{"guard type", keyGuard, "x"},
		{"guard git type", keyGuardGit, map[string]any{keyGit: 1}},
		{"guard git class", keyGuardGit, map[string]any{keyGit: "lead"}},
		{"guard status type", keyGuard + "." + keyStatus, map[string]any{keyStatus: "yes"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := full()
			field := tc.key
			if i := strings.IndexByte(field, '.'); i >= 0 {
				field = field[:i]
			}
			m.Persona[field] = tc.val
			checkBad(t, m, tc.key)
		})
	}
	for _, mode := range []any{nil, ""} {
		m := full()
		m.Persona[keyMode] = mode
		checkBad(t, m, keyMode)
	}
	m := full()
	delete(m.Persona, keyMode)
	checkBad(t, m, keyMode)
	for _, tc := range []struct {
		key   string
		model any
	}{
		{keyMName, nil},
		{keyMName, map[string]any{keyEffort: effHigh}},
		{keyMName, map[string]any{keyName: "", keyEffort: effHigh}},
		{keyMEff, map[string]any{keyName: modelOpus}},
		{keyMEff, map[string]any{keyName: modelOpus, keyEffort: ""}},
	} {
		m := full()
		m.Persona[keyModel] = tc.model
		checkBad(t, m, tc.key)
	}
}

func checkBad(t *testing.T, m *resolve.Member, key string) {
	t.Helper()
	out, err := claude.Map(m, claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if out != nil || !errors.Is(err, claude.ErrBadValue) {
		t.Fatalf("out = %v, err = %v", out, err)
	}
	var ve *claude.ValueError
	if !errors.As(err, &ve) || ve.Key != key || ve.Member != memberID {
		t.Fatalf("err = %v, want key %s", err, key)
	}
}
