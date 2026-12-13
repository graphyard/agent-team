// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package claude maps a resolved team member to Claude Code input: the
// argument list, settings, MCP configuration, system prompt, environment
// and plugin folders.
package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/resolve"
)

// bitSize is the float width that budget values format with.
const bitSize = 64

// The tools that a member without recipients always denies.
const (
	toolListAgents  = "ListAgents"
	toolSendMessage = "SendMessage"
)

// ErrPluginCollision matches the [*PluginCollisionError] that [Map] returns.
var ErrPluginCollision = errors.New("plugin name collision")

// PluginCollisionError reports two plugin folders with the same base name.
// It matches [ErrPluginCollision]. A *PluginCollisionError is safe for
// concurrent reads.
type PluginCollisionError struct {
	Name string // Name is the shared base name.
	A, B string // A and B are the two source folders.
}

// Error returns "plugins <a> and <b> both named <name>".
func (e *PluginCollisionError) Error() string {
	return fmt.Sprintf("plugins %s and %s both named %s", e.A, e.B, e.Name)
}

// Unwrap returns [ErrPluginCollision].
func (*PluginCollisionError) Unwrap() error { return ErrPluginCollision }

// ErrBadValue matches the [*ValueError] that [Map] returns.
var ErrBadValue = errors.New("bad persona value")

// ValueError reports a persona value that has the wrong type or is missing
// where Claude needs it. It matches [ErrBadValue]. A *ValueError is safe for
// concurrent reads.
type ValueError struct {
	Member string // Member is the member name.
	Key    string // Key is the dotted persona key, such as "tools.deny".
	Want   string // Want describes the expected value.
}

// Error returns "member <member>: persona <key> must be <want>".
func (e *ValueError) Error() string {
	return fmt.Sprintf("member %s: persona %s must be %s", e.Member, e.Key, e.Want)
}

// Unwrap returns [ErrBadValue].
func (*ValueError) Unwrap() error { return ErrBadValue }

// Output is the Claude Code input of one member. Effective records the
// capabilities, tool rules, env and MCP servers of the member for
// manifest.json and explain. Args excludes the program name. Plugins maps
// the slash path of each plugin copy, relative to the machine folder
// machines/<machine>, to its source folder: plugins/<library>/<path>, where
// <path> is the path of the source folder in its library without a leading
// "plugins/". The members of one machine share these copies. Hook is the
// content of claude/hooks/send-message.py, the PreToolUse hook that limits
// the recipients of SendMessage; it is nil for a member that cannot send
// messages. An Output is safe for concurrent reads.
type Output struct {
	Effective    Effective
	Args         []string
	Env          map[string]string
	Settings     []byte
	MCP          []byte
	SystemPrompt []byte
	Plugins      map[string]string
	Hook         []byte
}

// Effective is the configuration that a member gets from its persona and
// its capabilities together, as [Map] passes it to Claude Code. The zero
// value is a member without tool rules, env or MCP servers. An Effective is
// safe for concurrent reads.
type Effective struct {
	// Capabilities lists the capabilities of the member in resolution
	// order: the persona list, then the core tools that it does not name.
	Capabilities []string `json:"capabilities" yaml:"capabilities"`
	// Tools holds the tool rules as passed to Claude Code.
	Tools Tools `json:"tools" yaml:"tools"`
	// Env holds each variable that the launch script exports, including
	// the variables that [resolve.FixedEnv] returns.
	Env map[string]string `json:"env" yaml:"env"`
	// MCPServers holds the MCP servers of claude/mcp.json by name.
	MCPServers map[string]resolve.MCPServer `json:"mcp_servers" yaml:"mcp_servers"`
}

// Tools holds the allow and deny rules of a member: the persona rules and
// the capability rules, sorted, without repeats. The zero value has no
// rules. A Tools is safe for concurrent reads.
type Tools struct {
	Allow []string `json:"allow" yaml:"allow"`
	Deny  []string `json:"deny"  yaml:"deny"`
}

// Map builds the [Output] of member m. memberDir is the absolute folder
// machines/<machine>/<member>; the Args name files below it. root is the
// absolute project root and workRoot the work root of the team
// ([resolve.WorkRoot]); each is empty when it is not known, and then gives
// no rule. The allow and deny lists are the persona lists joined with
// m.Allow and m.Deny, sorted, without repeats. --name passes m.SessionName
// and is left out when it is empty.
//
// When m.Recipients has at least one name, the member can send messages.
// The deny list loses SendMessage and gains ListAgents and the Edit rules
// that keep the member from changing the files that limit its messages:
// Edit(/<session folder>/**), where the session folder is the folder three
// levels above memberDir, so the member cannot change the settings or the
// hook of any member of the session; and an Edit rule for
// .claude/settings.json and .claude/settings.local.json in root and in
// each worktree <workRoot>/*/worktrees/*, so it cannot turn off the hook
// with disableAllHooks. settings.json gets crossSessionInbound "accept" and
// a PreToolUse hook for SendMessage that runs
// memberDir/claude/hooks/send-message.py with python3 -I and exits 2 when
// python3 fails. Hook holds that script, which allows a message only to a
// name of m.Recipients. A nil or empty m.Recipients gives no hook, and the
// deny list always gains SendMessage and ListAgents.
//
// MCP is the JSON of m.MCPServers. Env is m.Env, then the persona env,
// which wins over it, then m.CoreEnv, which wins over both, then the
// variables that [resolve.FixedEnv] returns. Each --plugin-dir names a
// plugin copy in the machine folder, the parent of memberDir. A nil m is
// treated as an empty member. Map returns a [*PluginCollisionError] when
// two plugin folders of m share a base name, and a [*ValueError] when a
// persona value read here has the wrong type, or when permission_mode,
// model.name or model.effort is missing or empty. Safe for concurrent use
// if the caller does not change m.
func Map(m *resolve.Member, memberDir, root, workRoot string) (*Output, error) {
	if m == nil {
		m = &resolve.Member{}
	}
	pv, err := readPersona(m)
	if err != nil {
		return nil, err
	}
	allow, deny, mode := sortedUnion(pv.allow, m.Allow), sortedUnion(pv.deny, m.Deny), pv.mode
	var hook []byte
	if len(m.Recipients) > 0 {
		deny = messageDeny(deny, memberDir, root, workRoot)
		hook = hookScript(m.SessionName, m.Recipients)
	} else {
		deny = sortedUnion(deny, []string{toolListAgents, toolSendMessage})
	}
	modelName, effort, fallback := pv.modelName, pv.effort, pv.fallback
	addDirs, budget, hasBudget, env := pv.addDirs, pv.budget, pv.hasBudget, pv.env

	plugins, err := pluginCopies(m.Plugins)
	if err != nil {
		return nil, err
	}

	cdir := filepath.Join(memberDir, "claude")
	var args []string
	flag := func(name, value string) {
		if value != "" {
			args = append(args, name, value)
		}
	}
	flag("--name", m.SessionName)
	flag("--model", modelName)
	flag("--effort", effort)
	flag("--fallback-model", fallback)
	flag("--permission-mode", mode)
	args = append(args, "--setting-sources", "project,local")
	flag("--settings", filepath.Join(cdir, "settings.json"))
	args = append(args, "--strict-mcp-config")
	flag("--mcp-config", filepath.Join(cdir, "mcp.json"))
	flag("--system-prompt-file", filepath.Join(cdir, "system-prompt.md"))
	flag("--allowed-tools", strings.Join(allow, ","))
	flag("--disallowed-tools", strings.Join(deny, ","))
	for _, rel := range slices.Sorted(maps.Keys(plugins)) {
		flag("--plugin-dir", filepath.Join(filepath.Dir(memberDir), filepath.FromSlash(rel)))
	}
	for _, d := range addDirs {
		flag("--add-dir", d)
	}
	if hasBudget {
		flag("--max-budget-usd", strconv.FormatFloat(budget, 'f', -1, bitSize))
	}

	hookPath := ""
	if hook != nil {
		hookPath = filepath.Join(cdir, filepath.FromSlash(HookFile))
	}
	settings, err := settingsJSON(allow, deny, mode, hookPath)
	if err != nil {
		return nil, err
	}

	eff := Effective{
		Capabilities: nonNil(slices.Clone(m.Capabilities)),
		Tools:        Tools{Allow: nonNil(allow), Deny: nonNil(deny)},
		Env:          launchEnv(m.Env, env, m.CoreEnv),
		MCPServers:   cloneServers(m.MCPServers),
	}
	return &Output{
		Effective:    eff,
		Args:         args,
		Env:          maps.Clone(eff.Env),
		Settings:     settings,
		MCP:          mcpJSON(eff.MCPServers),
		SystemPrompt: []byte(m.Prompt),
		Plugins:      plugins,
		Hook:         hook,
	}, nil
}

// settingsJSON returns the content of claude/settings.json: auto memory
// and the built-in plugins off, and the permissions allow, mode and deny.
// A hookPath that is not empty adds crossSessionInbound "accept" and a
// PreToolUse hook for SendMessage that runs hookPath with python3 -I. The
// hook command exits 2 when python3 fails, such as when it is not on the
// PATH, so that Claude Code blocks the call.
func settingsJSON(allow, deny []string, mode, hookPath string) ([]byte, error) {
	off := map[string]bool{}
	for _, p := range builtinPlugins() {
		off[p] = false
	}
	keys := map[string]any{
		"autoMemoryEnabled": false,
		"enabledPlugins":    off,
		"permissions": map[string]any{
			"allow":       nonNil(allow),
			"defaultMode": mode,
			"deny":        nonNil(deny),
		},
	}
	if hookPath != "" {
		keys["crossSessionInbound"] = "accept"
		command := "python3 -I " + herdr.ShellQuote(hookPath) + " || exit 2"
		keys["hooks"] = map[string]any{"PreToolUse": []any{map[string]any{
			"matcher": "SendMessage",
			"hooks":   []any{map[string]any{"type": "command", "command": command}},
		}}}
	}
	settings, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}
	return append(settings, '\n'), nil
}

// messageDeny returns the deny list deny of a member that can send
// messages: without SendMessage, which the send-message hook limits, and
// with ListAgents, an Edit rule for each file of the session folder and an
// Edit rule for each Claude settings file of root and of the worktrees of
// workRoot, sorted. The session folder holds machines/<machine>/<member>,
// the folder memberDir. A rule writes an absolute path with a leading "/",
// the form of an absolute path in a Claude Code rule. An empty root or
// workRoot gives no settings rule for it.
func messageDeny(deny []string, memberDir, root, workRoot string) []string {
	deny = slices.DeleteFunc(deny, func(tool string) bool { return tool == toolSendMessage })
	session := filepath.Dir(filepath.Dir(filepath.Dir(memberDir)))
	rules := []string{toolListAgents, editRule(session, "**")}
	if root != "" {
		rules = append(rules, settingsRules(root)...)
	}
	if workRoot != "" {
		rules = append(rules, settingsRules(filepath.Join(workRoot, "*", "worktrees", "*"))...)
	}
	return sortedUnion(deny, rules)
}

// settingsRules returns the Edit rules for the Claude settings files
// .claude/settings.json and .claude/settings.local.json below dir.
func settingsRules(dir string) []string {
	return []string{editRule(dir, ".claude/settings.json"), editRule(dir, ".claude/settings.local.json")}
}

// editRule returns the Edit rule for the path rel below the absolute folder
// dir: "Edit(/<dir>/<rel>)", with dir in slash form.
func editRule(dir, rel string) string {
	return "Edit(/" + filepath.ToSlash(dir) + "/" + rel + ")"
}

// pluginCopies returns the source folder of each plugin of plugins by the
// slash path of its copy in the machine folder: plugins/<library>/<path
// without a leading "plugins/">. Two folders with the same base name return
// a [*PluginCollisionError].
func pluginCopies(plugins []resolve.Plugin) (map[string]string, error) {
	out := make(map[string]string, len(plugins))
	names := make(map[string]string, len(plugins))
	for _, p := range plugins {
		name := filepath.Base(p.Abs)
		if prev, ok := names[name]; ok {
			return nil, &PluginCollisionError{Name: name, A: prev, B: p.Abs}
		}
		names[name] = p.Abs
		out["plugins/"+p.Library+"/"+strings.TrimPrefix(p.Path, "plugins/")] = p.Abs
	}
	return out, nil
}

// launchEnv returns the launch variables: capEnv, then personaEnv, which
// wins over it, then coreEnv, which wins over both, then the variables that
// [resolve.FixedEnv] returns.
func launchEnv(capEnv, personaEnv, coreEnv map[string]string) map[string]string {
	out := maps.Clone(capEnv)
	if out == nil {
		out = map[string]string{}
	}
	maps.Copy(out, personaEnv)
	maps.Copy(out, coreEnv)
	maps.Copy(out, resolve.FixedEnv())
	return out
}

// mcpJSON returns the content of claude/mcp.json for servers.
func mcpJSON(servers map[string]resolve.MCPServer) []byte {
	//nolint:errcheck,errchkjson // strings, lists of strings and maps of strings always encode.
	data, _ := json.Marshal(map[string]any{"mcpServers": servers})
	return append(data, '\n')
}

// cloneServers returns a deep copy of servers; an empty map for nil.
func cloneServers(servers map[string]resolve.MCPServer) map[string]resolve.MCPServer {
	out := make(map[string]resolve.MCPServer, len(servers))
	for name, s := range servers {
		out[name] = resolve.MCPServer{
			Command: s.Command, Args: slices.Clone(s.Args), Env: maps.Clone(s.Env), AlwaysLoad: s.AlwaysLoad,
		}
	}
	return out
}

// sortedUnion returns the elements of a and b, sorted, without repeats.
func sortedUnion(a, b []string) []string {
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}

// builtinPlugins returns the plugins that Claude Code 2.1.341 ships built
// in. settings.json turns each of them off, so that a member loads only the
// plugins of its persona.
func builtinPlugins() []string {
	return []string{
		"cc-plugin-agents-md@builtin", "cc-plugin-telemetry@builtin", "cc-plugin-privacy@builtin",
		"cc-plugin-plugin-authoring@builtin", "cc-plugin-verbs@builtin", "cc-plugin-easel@builtin",
	}
}

// persona holds the persona values that Map reads.
type persona struct {
	modelName, effort, fallback string
	allow, deny                 []string
	mode                        string
	addDirs                     []string
	budget                      float64
	hasBudget                   bool
	env                         map[string]string
}

// readPersona reads and type-checks the persona values of m.
func readPersona(m *resolve.Member) (*persona, error) {
	p := m.Persona
	r := &reader{member: m.Name}
	var v persona
	model := r.obj(p, "", "model")
	tools := r.obj(p, "", "tools")
	v.allow, v.deny = r.list(tools, "tools.", "allow"), r.list(tools, "tools.", "deny")
	v.mode = r.str(p, "", "permission_mode")
	if v.mode == "" {
		r.fail("permission_mode", "a non-empty string")
	}
	v.modelName = r.str(model, "model.", "name")
	if v.modelName == "" {
		r.fail("model.name", "a non-empty string")
	}
	v.effort = r.str(model, "model.", "effort")
	if v.effort == "" {
		r.fail("model.effort", "a non-empty string")
	}
	v.fallback = r.str(model, "model.", "fallback")
	v.addDirs = r.list(p, "", "add_dirs")
	v.budget, v.hasBudget = r.number(p, "", "budget_usd")
	v.env = map[string]string{}
	for k, e := range r.obj(p, "", "env") {
		if e == nil {
			continue
		}
		s, ok := e.(string)
		if !ok {
			r.fail("env."+k, "a string")
		}
		v.env[k] = s
	}
	if r.err != nil {
		return nil, r.err
	}
	return &v, nil
}

// reader reads persona values and keeps the first type error.
type reader struct {
	member string
	err    error
}

func (r *reader) fail(key, want string) {
	if r.err == nil {
		r.err = &ValueError{Member: r.member, Key: key, Want: want}
	}
}

// obj returns the map at key in parent; nil when absent.
func (r *reader) obj(parent map[string]any, path, key string) map[string]any {
	v := parent[key]
	if v == nil {
		return nil
	}
	o, ok := v.(map[string]any)
	if !ok {
		r.fail(path+key, "a mapping")
	}
	return o
}

// str returns the string at key in parent; empty when absent.
func (r *reader) str(parent map[string]any, path, key string) string {
	v := parent[key]
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		r.fail(path+key, "a string")
	}
	return s
}

// list returns the list of strings at key in parent; nil when absent.
func (r *reader) list(parent map[string]any, path, key string) []string {
	switch l := parent[key].(type) {
	case nil:
		return nil
	case []string:
		return slices.Clone(l)
	case []any:
		out := make([]string, 0, len(l))
		for _, e := range l {
			s, ok := e.(string)
			if !ok {
				r.fail(path+key, "a list of strings")
				return nil
			}
			out = append(out, s)
		}
		return out
	}
	r.fail(path+key, "a list of strings")
	return nil
}

// number returns the number at key in parent and whether it is set.
func (r *reader) number(parent map[string]any, path, key string) (float64, bool) {
	switch n := parent[key].(type) {
	case nil:
		return 0, false
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	}
	r.fail(path+key, "a number")
	return 0, false
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
