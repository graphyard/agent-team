// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package claude maps a resolved team member to Claude Code input: the
// argument list, settings, MCP configuration, system prompt, environment
// and plugin folders.
package claude

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/graphyard/agent-team/internal/resolve"
)

// bitSize is the float width that budget values format with.
const bitSize = 64

// The tools that the build denies by name: SendMessage for a member without
// recipients, and ListAgents, one of the tools of outsideTools, for each
// member.
const (
	toolListAgents  = "ListAgents"
	toolSendMessage = "SendMessage"
)

// Output is the Claude Code input of one member. Effective records the
// capabilities, tool rules, env and MCP servers of the member for
// manifest.json and explain. Args excludes the program name. Plugins maps
// the slash path of each plugin copy, relative to the machine folder
// machines/<machine>, to its source folder: plugins/<library>/<path>, where
// <path> is the path of the source folder in its library without a leading
// "plugins/". The members of one machine share these copies. Hook is the
// content of claude/hooks/send-message.py, the PreToolUse hook that limits
// the recipients of SendMessage; it is nil for a member that cannot send
// messages. Guard is the content of claude/hooks/guard.py, the PreToolUse
// hook that refuses the slips of a member. An Output is safe for concurrent
// reads.
type Output struct {
	Effective    Effective
	Args         []string
	Env          map[string]string
	Settings     []byte
	MCP          []byte
	SystemPrompt []byte
	Plugins      map[string]string
	Hook         []byte
	Guard        []byte
}

// Effective is the configuration that a member gets from its persona, its
// capabilities and the messages key of its team, as [Map] passes it to
// Claude Code. The zero value is a member without tool rules, env or MCP
// servers. An Effective is safe for concurrent reads.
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
	// ProtocolRoles holds the roles of the member, as "<protocol>#<role>",
	// sorted and without repeats; it is empty, not nil, when the member has
	// none.
	ProtocolRoles []string `json:"protocol_roles" yaml:"protocol_roles"`
}

// Tools holds the allow and deny rules of a member: the persona rules and
// the capability rules, with the deny list changed for the messages key of
// the team as [Map] describes, sorted, without repeats. The zero value has
// no rules. A Tools is safe for concurrent reads.
type Tools struct {
	Allow []string `json:"allow" yaml:"allow"`
	Deny  []string `json:"deny"  yaml:"deny"`
}

// Paths holds the folders that [Map] writes into the Args, the deny rules
// and the hooks of a member. Each is absolute, or empty when it is not known;
// agent-team explain passes the placeholder "{{session.dir}}" as
// SessionDir. The zero value has no folder. A Paths is safe for concurrent reads.
type Paths struct {
	// SessionDir is the session folder. An empty SessionDir gives the rule
	// Edit(//**) to a member with recipients, which denies each edit.
	SessionDir string
	// MemberDir is the member folder in SessionDir,
	// machines/<machine>/<member>. The Args name files below it; an empty
	// MemberDir gives relative paths.
	MemberDir string
	// Root is the project root. An empty Root gives no settings rule for
	// it.
	Root string
	// WorkRoot is the work root of the team ([resolve.WorkRoot]). An empty
	// WorkRoot gives no settings rule for its worktrees.
	WorkRoot string
	// StateDir is the folder of the logs and records of the hooks of the
	// team, .agent-team/state/<team>. An empty StateDir gives hooks with no
	// log and no record.
	StateDir string
}

// Map builds the [Output] of member m with the folders p. The allow and
// deny lists are the persona lists joined with m.Allow and m.Deny, sorted,
// without repeats. --name passes m.SessionName and is left out when it is
// empty.
//
// Each member gets the guard: settings.json gets a PreToolUse hook for
// Bash, Monitor, Edit, Write and NotebookEdit, and Guard holds its script.
// The persona key guard.git gives the member a git class, "worktree" or
// "coordinator"; a member without it has no git rules. The deny list of each
// member gains ListAgents and the other tools that act outside the team, and
// no persona rule removes them.
//
// Each hook runs with the python3 of the default PATH of the system. It exits
// 2 when its script does not run, so that Claude Code blocks the call, and it
// adds each refusal to <p.StateDir>/refusals-<m.Name>.log. An empty
// p.StateDir gives no log.
//
// When [resolve.Member.HasRecipients] reports true for m, the member can
// send messages. The deny list loses SendMessage and gains the Edit rules
// that keep the member from changing the files that limit its messages:
// Edit(/<p.SessionDir>/**), so the member cannot change the settings or a
// hook of any member of the session; and an Edit rule for
// .claude/settings.json and .claude/settings.local.json in p.Root and in
// each worktree <p.WorkRoot>/*/worktrees/*, so it cannot turn off the hooks
// with disableAllHooks. settings.json gets crossSessionInbound "accept" and
// a PreToolUse hook for SendMessage that runs
// <p.MemberDir>/claude/hooks/send-message.py. Hook holds that script, which
// allows a message only to a name of m.Recipients. A nil or empty
// m.Recipients gives no such hook, and the deny list gains SendMessage.
//
// MCP is the JSON of m.MCPServers. Env is m.Env, then the persona env,
// which wins over it, then m.CoreEnv, which wins over both, then the
// variables that [resolve.FixedEnv] returns. Each --plugin-dir names a
// plugin copy in the machine folder, the parent of p.MemberDir. A nil m is
// treated as an empty member. Map returns a [*PluginCollisionError] when
// two plugin folders of m share a base name, and a [*ValueError] when a
// persona value read here has the wrong type, or when permission_mode,
// model.name or model.effort is missing or empty. Safe for concurrent use
// if the caller does not change m.
func Map(m *resolve.Member, p Paths) (*Output, error) { //nolint:gocritic // hugeParam: callers give a value
	if m == nil {
		m = &resolve.Member{}
	}
	pv, err := readPersona(m)
	if err != nil {
		return nil, err
	}
	allow, deny, mode := sortedUnion(pv.allow, m.Allow), slices.Concat(pv.deny, m.Deny), pv.mode
	cdir := filepath.Join(p.MemberDir, "claude")
	if m.HasRecipients() {
		deny = slices.DeleteFunc(deny, func(tool string) bool { return tool == toolSendMessage })
		deny = append(deny, messageRules(&p)...)
	} else {
		deny = append(deny, toolSendMessage)
	}
	deny = sortedUnion(deny, outsideTools())
	hooks := memberHooks(m, &p, pv)
	modelName, effort, fallback := pv.modelName, pv.effort, pv.fallback
	addDirs, budget, hasBudget, env := pv.addDirs, pv.budget, pv.hasBudget, pv.env

	plugins, err := pluginCopies(m.Plugins)
	if err != nil {
		return nil, err
	}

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
		flag("--plugin-dir", filepath.Join(filepath.Dir(p.MemberDir), filepath.FromSlash(rel)))
	}
	if hasBudget {
		flag("--max-budget-usd", strconv.FormatFloat(budget, 'f', -1, bitSize))
	}

	settings, err := settingsJSON(allow, deny, addDirs, mode, hooks)
	if err != nil {
		return nil, err
	}

	eff := Effective{
		Capabilities: nonNil(slices.Clone(m.Capabilities)),
		Tools:        Tools{Allow: nonNil(allow), Deny: nonNil(deny)},
		Env:          launchEnv(m.Env, env, m.CoreEnv),
		MCPServers:   cloneServers(m.MCPServers),

		ProtocolRoles: nonNil(slices.Clone(m.ProtocolRoles)),
	}
	return &Output{
		Effective:    eff,
		Args:         args,
		Env:          maps.Clone(eff.Env),
		Settings:     settings,
		MCP:          mcpJSON(eff.MCPServers),
		SystemPrompt: []byte(m.Prompt),
		Plugins:      plugins,
		Hook:         hooks.send,
		Guard:        hooks.guard,
	}, nil
}

// outsideTools returns the tools that each member is denied: they act outside
// the team, send data out of the machine or outlive the run.
func outsideTools() []string {
	return []string{
		"Artifact", "ArtifactCheck", "ArtifactComments", "ArtifactData", "CronCreate", "CronDelete", "CronList",
		"DesignSync", toolListAgents, "PushNotification", "RemoteTrigger", "SavePlugin", "SendToProject",
		"SendToProjectContext", "mcp__claude-in-chrome",
	}
}

// preToolUse is one PreToolUse hook of settings.json: the tools that it
// matches and its command.
type preToolUse struct{ matcher, command string }

// hookSet holds the hooks of one member: the entries of settings.json and the
// scripts that they run. send is nil for a member that cannot send messages.
type hookSet struct {
	entries     []preToolUse
	guard, send []byte
}

// memberHooks returns the hooks of member m with the folders p and the persona
// values v: the guard, and the SendMessage hook when m has recipients.
func memberHooks(m *resolve.Member, p *Paths, v *persona) hookSet {
	cdir := filepath.Join(p.MemberDir, "claude")
	log := ""
	if p.StateDir != "" {
		log = filepath.Join(p.StateDir, "refusals-"+m.Name+".log")
	}
	entry := func(matcher, hook, file string) preToolUse {
		script := filepath.Join(cdir, filepath.FromSlash(file))
		return preToolUse{matcher, hookCommand(m.SessionName, hook, script, log)}
	}
	set := hookSet{entries: []preToolUse{entry(guardMatcher, "guard", GuardFile)}, guard: guardScript(m, p, v, log)}
	if m.HasRecipients() {
		set.entries = append(set.entries, entry(toolSendMessage, "send-message hook", HookFile))
		set.send = hookScript(m.SessionName, log, m.Recipients)
	}
	return set
}

// settingsJSON returns the content of claude/settings.json: auto memory
// off, each built-in plugin on or off but the two guards that an organization
// controls, the option of one of them, the skill auto-mode-setup off, so that
// its popup does not take the input of a member (ADR 0053), the animations
// off, so that hc accepts a message to a new member (ADR 0056), and the
// permissions allow, mode and deny.
// The add_dirs folders go to permissions.additionalDirectories, in their
// order, when there is at least one: Claude Code then gives the member
// these folders without the trust prompt that --add-dir asks at each
// launch.
// The PreToolUse entries of hooks come in their order, each with the timeout
// hookTimeout and with onFailure "block", so that Claude Code blocks the call
// when a hook fails. A SendMessage hook adds crossSessionInbound "accept".
func settingsJSON(allow, deny, addDirs []string, mode string, hooks hookSet) ([]byte, error) {
	permissions := map[string]any{
		"allow":       nonNil(allow),
		"defaultMode": mode,
		"deny":        nonNil(deny),
	}
	if len(addDirs) > 0 {
		permissions["additionalDirectories"] = addDirs
	}
	keys := map[string]any{
		"autoMemoryEnabled":    false,
		"enabledPlugins":       builtinPlugins(),
		"permissions":          permissions,
		"pluginConfigs":        pluginConfigs(),
		"prefersReducedMotion": true,
		"skillOverrides":       map[string]string{"auto-mode-setup": "off"},
	}
	if hooks.send != nil {
		keys["crossSessionInbound"] = "accept"
	}
	entries := make([]any, 0, len(hooks.entries))
	for _, h := range hooks.entries {
		hook := map[string]any{
			"type": "command", "command": h.command, "timeout": hookTimeout, "onFailure": "block",
		}
		entries = append(entries, map[string]any{"matcher": h.matcher, "hooks": []any{hook}})
	}
	keys["hooks"] = map[string]any{"PreToolUse": entries}
	settings, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}
	return append(settings, '\n'), nil
}

// messageRules returns the deny rules that a member that can send messages
// gains besides ListAgents: an Edit rule for each file of the session folder
// p.SessionDir, and an Edit rule for each Claude settings file of p.Root and
// of the worktrees of p.WorkRoot, as [Paths] describes. A rule writes an
// absolute path with a leading "/", the form of an absolute path in a Claude
// Code rule.
func messageRules(p *Paths) []string {
	rules := []string{editRule(p.SessionDir, "**")}
	if p.Root != "" {
		rules = append(rules, settingsRules(p.Root)...)
	}
	if p.WorkRoot != "" {
		rules = append(rules, settingsRules(filepath.Join(p.WorkRoot, "*", "worktrees", "*"))...)
	}
	return rules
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

// builtinPlugins returns the value in enabledPlugins of settings.json of each
// built-in plugin that Claude Code 2.1.351 is known to have: true for
// cc-plugin-agents-md, cc-plugin-flag-gate and cc-plugin-privacy, and false for
// each other one (ADR 0041). It does not name cc-plugin-sec-default@builtin and
// cc-plugin-hipaa-default@builtin, the guards that an organization controls
// (ADR 0038).
func builtinPlugins() map[string]bool {
	return map[string]bool{
		"cc-plugin-agents-md@builtin":         true,
		"cc-plugin-btw@builtin":               false,
		"cc-plugin-buddy@builtin":             false,
		"cc-plugin-diff@builtin":              false,
		"cc-plugin-easel@builtin":             false,
		"cc-plugin-example-prompts@builtin":   false,
		"cc-plugin-flag@builtin":              false,
		"cc-plugin-flag-gate@builtin":         true,
		"cc-plugin-keep-awake@builtin":        false,
		"cc-plugin-mermaid@builtin":           false,
		"cc-plugin-mods-guide@builtin":        false,
		"cc-plugin-plan@builtin":              false,
		"cc-plugin-plugin-authoring@builtin":  false,
		"cc-plugin-privacy@builtin":           true,
		"cc-plugin-promos@builtin":            false,
		"cc-plugin-responsive-mode@builtin":   false,
		"cc-plugin-telemetry@builtin":         false,
		"cc-plugin-terminal-progress@builtin": false,
		"cc-plugin-tips@builtin":              false,
		"cc-plugin-title-mark@builtin":        false,
		"cc-plugin-verbs@builtin":             false,
		"cc-plugin-you-should-know@builtin":   false,
		"claude-platform@builtin":             false,
	}
}

// pluginConfigs returns the value of pluginConfigs in settings.json: which
// instruction files cc-plugin-agents-md lets a member load, CLAUDE.md too. It
// is set to the default, so that the user settings of a person do not change it
// for a member (ADR 0041).
func pluginConfigs() map[string]any {
	return map[string]any{"cc-plugin-agents-md@builtin": map[string]any{
		"options": map[string]any{"instructionFiles": "claude-md-or-agents-md"},
	}}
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
	gitClass                    string
	runsStatus                  bool
}

// readPersona reads and type-checks the persona values of m.
func readPersona(m *resolve.Member) (*persona, error) {
	p := m.Persona
	r := &reader{member: m.Name}
	var v persona
	model := r.obj(p, "model")
	tools := r.obj(p, "tools")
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
	for k, e := range r.obj(p, "env") {
		if e == nil {
			continue
		}
		s, ok := e.(string)
		if !ok {
			r.fail("env."+k, "a string")
		}
		v.env[k] = s
	}
	guard := r.obj(p, "guard")
	v.runsStatus = r.truth(guard, "guard.", "status")
	v.gitClass = r.str(guard, "guard.", "git")
	switch v.gitClass {
	case "", gitWorktree, gitCoordinator:
	default:
		r.fail("guard.git", gitWorktree+" or "+gitCoordinator)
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
func (r *reader) obj(parent map[string]any, key string) map[string]any {
	v := parent[key]
	if v == nil {
		return nil
	}
	o, ok := v.(map[string]any)
	if !ok {
		r.fail(key, "a mapping")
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

// truth returns the boolean at key in parent; false when absent.
func (r *reader) truth(parent map[string]any, path, key string) bool {
	v := parent[key]
	if v == nil {
		return false
	}
	b, ok := v.(bool)
	if !ok {
		r.fail(path+key, "true or false")
	}
	return b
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
