// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/schema"
)

// MCPServer is an MCP server that a capability defines. The zero value is a
// server without a command. An MCPServer is safe for concurrent reads.
type MCPServer struct {
	// Command is the program that starts the server, with each variable
	// filled in.
	Command string `json:"command" yaml:"command"`
	// Args holds the arguments of Command, with each variable filled in; nil
	// when the capability gives none.
	Args []string `json:"args,omitempty" yaml:"args,omitempty"`
	// Env holds the variables of the server process, with each variable
	// filled in; nil when the capability gives none.
	Env map[string]string `json:"env,omitempty" yaml:"env,omitempty"`
	// AlwaysLoad is true when Claude Code loads the tools of the server at
	// the start instead of deferring them behind its tool search.
	//nolint:tagliatelle // Claude Code's mcp.json names the key alwaysLoad.
	AlwaysLoad bool `json:"alwaysLoad,omitempty" yaml:"always_load,omitempty"`
}

// equal reports whether s and o have the same settings. A nil list or map
// equals an empty one.
func (s MCPServer) equal(o MCPServer) bool {
	return s.Command == o.Command && slices.Equal(s.Args, o.Args) && maps.Equal(s.Env, o.Env) &&
		s.AlwaysLoad == o.AlwaysLoad
}

// Plugin is a plugin folder that a capability gives. For a source:<name>
// plugin, Library is "source", Path is the source name and Abs is the folder
// of the source in the cache. The zero value is a folder without a library.
// A Plugin is safe for concurrent reads.
type Plugin struct {
	// Library is the name of the library that holds the folder.
	Library string
	// Path is the slash path of the folder relative to the library root.
	Path string
	// Abs is the absolute path of the folder.
	Abs string
}

// ErrUnknownCoreTool matches the [*UnknownCoreToolError] for a core_tools
// key that is not a core tool.
var ErrUnknownCoreTool = errors.New("unknown core tool")

// UnknownCoreToolError reports a core_tools key of a persona that the core
// library does not list as a core tool. It matches [ErrUnknownCoreTool].
// A *UnknownCoreToolError is safe for concurrent reads.
type UnknownCoreToolError struct {
	Name string // Name is the key as written.
}

// Error returns "unknown core tool <name>".
func (e *UnknownCoreToolError) Error() string { return "unknown core tool " + e.Name }

// Unwrap returns [ErrUnknownCoreTool].
func (*UnknownCoreToolError) Unwrap() error { return ErrUnknownCoreTool }

// keyCoreTools is the persona key that turns core tools off and on.
const keyCoreTools = "core_tools"

// capRef is one capability of a member: its name as the member lists it,
// its file and library, and whether it is a core tool.
type capRef struct {
	name string
	abs  string
	lib  *library.Library
	core bool
}

// coreLib is the name of the core library.
const coreLib = "core"

// sourceLib is the library name of a source:<name> plugin.
const sourceLib = "source"

// corePrefix starts the name of a core tool in a capability list.
const corePrefix = coreLib + ":"

// capabilityList resolves the capabilities of persona: its capabilities
// list in order, then each core tool of the core library that the list
// does not name. A capability whose file is the file of a core tool is that
// core tool, however the list names it; it is named "core:<tool>" and is
// in the result once. A core tool that the core_tools map of persona sets
// to false is left out, also where the list names it. A core_tools key
// that is not a core tool returns an [*UnknownCoreToolError].
func (r *resolver) capabilityList(persona map[string]any) ([]capRef, error) {
	tools := coreTools(r.env.Libs)
	settings := asMap(persona[keyCoreTools])
	for _, k := range slices.Sorted(maps.Keys(settings)) {
		if !slices.Contains(tools, k) {
			return nil, &UnknownCoreToolError{Name: k}
		}
	}
	var out []capRef
	seen := map[string]bool{}
	add := func(name string) error {
		abs, lib, err := r.capability(name)
		if err != nil {
			return err
		}
		t := coreToolOf(lib, abs, tools)
		if t == "" {
			out = append(out, capRef{name: name, abs: abs, lib: lib})
			return nil
		}
		on, ok := settings[t].(bool)
		if seen[t] || ok && !on {
			return nil
		}
		seen[t] = true
		out = append(out, capRef{name: corePrefix + t, abs: abs, lib: lib, core: true})
		return nil
	}
	for _, name := range stringList(persona["capabilities"]) {
		err := add(name)
		if err != nil {
			return nil, err
		}
	}
	for _, t := range tools {
		err := add(corePrefix + t)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// coreTools returns the core tools of the core library in s; nil when s
// has no core library.
func coreTools(s *library.Set) []string {
	lib, err := s.Get(coreLib)
	if err != nil {
		return nil
	}
	return lib.CoreTools
}

// coreToolOf returns the core tool of tools whose file is abs in lib: the
// tool t when lib is the core library and abs is its capabilities/<t>.yaml.
// It returns "" for another file.
func coreToolOf(lib *library.Library, abs string, tools []string) string {
	if lib.Name != coreLib {
		return ""
	}
	for _, t := range tools {
		if abs == filepath.Join(lib.Root, "capabilities", t+".yaml") {
			return t
		}
	}
	return ""
}

// ConflictKind names what two capabilities of a member define differently.
// The zero value is not a valid kind.
type ConflictKind string

// The kinds of a [ConflictError].
const (
	// ConflictMCPServer is an MCP server name with two definitions.
	ConflictMCPServer ConflictKind = "mcp-server"
	// ConflictEnv is an env variable with two values.
	ConflictEnv ConflictKind = "env"
)

// ErrConflict matches the [*ConflictError] for two capabilities of a member
// that define one MCP server or env variable differently.
var ErrConflict = errors.New("capability conflict")

// ConflictError reports two capabilities of a member that define the same
// MCP server name or env variable with different settings. It matches
// [ErrConflict]. A *ConflictError is safe for concurrent reads.
type ConflictError struct {
	Kind   ConflictKind // Kind tells what is defined twice.
	Name   string       // Name is the server name or variable name.
	First  string       // First is the capability, as written, that defined it first.
	Second string       // Second is the capability, as written, that defines it differently.
}

// Error returns "capabilities <first> and <second> define MCP server <name>
// differently", or "capabilities <first> and <second> set env <name>
// differently".
func (e *ConflictError) Error() string {
	what := "define MCP server"
	if e.Kind == ConflictEnv {
		what = "set env"
	}
	return fmt.Sprintf("capabilities %s and %s %s %s differently", e.First, e.Second, what, e.Name)
}

// Unwrap returns [ErrConflict].
func (*ConflictError) Unwrap() error { return ErrConflict }

// ErrReservedEnv matches the [*ReservedEnvError] for the env of a persona or of
// a capability that sets a reserved variable.
var ErrReservedEnv = errors.New("reserved env variable")

// ReservedEnvError reports the env of a persona or of a capability that sets a
// variable that the launch or agent-team start sets, or the env of a
// capability that sets one that the build fixes (see [FixedEnv]). It matches
// [ErrReservedEnv]. A *ReservedEnvError is safe for concurrent reads.
type ReservedEnvError struct {
	Capability string // Capability is the capability name as written, or "" for the persona.
	Name       string // Name is the variable name.
}

// Error returns "capability <capability>: env <name> is reserved", or the same
// for "the persona".
func (e *ReservedEnvError) Error() string {
	by := "the persona"
	if e.Capability != "" {
		by = "capability " + e.Capability
	}
	return by + ": env " + e.Name + " is reserved"
}

// Unwrap returns [ErrReservedEnv].
func (*ReservedEnvError) Unwrap() error { return ErrReservedEnv }

// FixedEnv returns the launch variables that the build fixes, with their
// values (design section 9.1). A capability may not set them, and a value of a
// persona does nothing. Each call
// returns a new map that the caller may change. The GIT_CONFIG variables
// set safe.bareRepository=explicit, so that git does not use a bare
// repository that it finds in a folder (git 2.38 or later).
// GIT_CONFIG_PARAMETERS, the variable of git -c, is empty, because a value
// in it wins over GIT_CONFIG_COUNT.
func FixedEnv() map[string]string {
	const on = "1"
	return map[string]string{
		"DISABLE_AUTOUPDATER":             on,
		"CLAUDE_CODE_DISABLE_AUTO_MEMORY": on,
		"GIT_CONFIG_COUNT":                "1",
		"GIT_CONFIG_KEY_0":                "safe.bareRepository",
		"GIT_CONFIG_VALUE_0":              "explicit",
		"GIT_CONFIG_PARAMETERS":           "",
	}
}

// startEnv reports whether the launch or agent-team start sets the variable name
// to a value of the member or of the session (ADR 0053, ADR 0062). A value in an env
// would do nothing, or take the config, the login or the judge of the member away.
func startEnv(name string) bool {
	return strings.HasPrefix(name, "HC_") || name == "CLAUDE_CONFIG_DIR" || name == "CLAUDE_CODE_OAUTH_TOKEN" ||
		name == "AGENT_TEAM_PROGRAM"
}

// The capability keys that make a capability valid without a mapping for the
// provider of the persona.
const (
	keyMCPServers = "mcp_servers"
	keyEnv        = "env"
	keyTools      = "tools"
)

// capSet collects the capability outputs of one member and the capability
// that gave each MCP server and env variable.
type capSet struct {
	m          *Member
	serverFrom map[string]string
	envFrom    map[string]string
	env        map[string]string // env of all capabilities
	coreKeys   map[string]bool   // env variables that a core tool sets
}

// splitEnv puts each variable of cs.env into the member CoreEnv when a core
// tool sets it, and into the member Env when not.
func (cs *capSet) splitEnv() {
	for k, v := range cs.env {
		target := &cs.m.Env
		if cs.coreKeys[k] {
			target = &cs.m.CoreEnv
		}
		if *target == nil {
			*target = map[string]string{}
		}
		(*target)[k] = v
	}
}

// capabilities resolves the capabilities of m, as capabilityList gives
// them, for provider and fills in its capability names, plugin folders, MCP
// servers, env, tool rules and sources. vs fills in the variables of the env
// and MCP server values; a capability sees only the source variables of its
// own library. It checks the tool rules of each capability against the
// servers of all of them.
func (r *resolver) capabilities(m *Member, provider string, vs *varSet) error {
	for _, k := range slices.Sorted(maps.Keys(asMap(m.Persona[keyEnv]))) {
		if startEnv(k) {
			return &ReservedEnvError{Name: k}
		}
	}
	caps, err := r.capabilityList(m.Persona)
	if err != nil {
		return err
	}
	cs := &capSet{
		m: m, serverFrom: map[string]string{}, envFrom: map[string]string{},
		env: map[string]string{}, coreKeys: map[string]bool{},
	}
	var files []*layerFile
	for _, c := range caps {
		m.Capabilities = append(m.Capabilities, c.name)
		f, err := r.read(c.abs, c.lib, schema.Capability)
		if err != nil {
			return err
		}
		m.Sources = append(m.Sources, f.src)
		err = r.plugins(m, c.name, f, provider, vs.used)
		if err != nil {
			return err
		}
		err = cs.add(c, f, vs.withSources(f.lib))
		if err != nil {
			return err
		}
		files = append(files, f)
	}
	servers := slices.Sorted(maps.Keys(m.MCPServers))
	for _, f := range files {
		tools := asMap(f.doc[keyTools])
		err := CheckTools(slices.Concat(stringList(tools["allow"]), stringList(tools["deny"])), servers)
		if err != nil {
			return fmt.Errorf(errWrap, f.display, err)
		}
	}
	cs.splitEnv()
	slices.Sort(m.Allow)
	m.Allow = slices.Compact(m.Allow)
	slices.Sort(m.Deny)
	m.Deny = slices.Compact(m.Deny)
	return nil
}

// add adds the MCP servers, env and tool rules of the file f of capability
// c. vs fills in the variables of the env and MCP server values.
func (cs *capSet) add(c capRef, f *layerFile, vs *varSet) error {
	name := c.name
	raw := map[string]any{keyMCPServers: f.doc[keyMCPServers], keyEnv: f.doc[keyEnv]}
	rendered, err := renderValue(vs, raw)
	if err != nil {
		return fmt.Errorf(errWrap, f.display, err)
	}
	err = cs.addServers(name, asMap(asMap(rendered)[keyMCPServers]))
	if err != nil {
		return err
	}
	env := asMap(asMap(rendered)[keyEnv])
	err = cs.addEnv(name, env)
	if err != nil {
		return err
	}
	if c.core {
		for k := range env {
			cs.coreKeys[k] = true
		}
	}
	tools := asMap(f.doc[keyTools])
	cs.m.Allow = append(cs.m.Allow, stringList(tools["allow"])...)
	cs.m.Deny = append(cs.m.Deny, stringList(tools["deny"])...)
	return nil
}

// plugins adds the plugin folders of the provider mapping of capability
// file f to m. A capability without a mapping for provider fails, unless it
// defines MCP servers, env or tools. A source:<name> plugin is the cache
// folder of a source of the library of f; it records "source.<name>" in
// used. Another name returns a [*sources.UnknownSourceError], and a
// release source a [*ReleasePluginError].
func (r *resolver) plugins(m *Member, name string, f *layerFile, provider string, used map[string]bool) error {
	mapping, ok := f.doc[provider]
	if !ok {
		for _, key := range []string{keyMCPServers, keyEnv, keyTools} {
			if _, has := f.doc[key]; has {
				return nil
			}
		}
		return &MappingError{Capability: name, Provider: provider}
	}
	for _, p := range asList(asMap(mapping)["plugins"]) {
		if src, ok := strings.CutPrefix(asString(p), sourceLib+":"); ok {
			err := r.sourcePlugin(m, f, src, used)
			if err != nil {
				return err
			}
			continue
		}
		dir, err := library.IncludePath(asString(p), filepath.Dir(f.abs), f.lib, r.env.Libs)
		if err != nil {
			return fmt.Errorf(errWrap, f.display, err)
		}
		if slices.ContainsFunc(m.Plugins, func(p Plugin) bool { return p.Abs == dir }) {
			continue
		}
		lib, rel, ok := r.env.Libs.Attribute(dir)
		if !ok {
			// IncludePath returns only a folder in a library of the set.
			return fmt.Errorf("%s: plugin folder %s %w", f.display, dir, library.ErrNotFound)
		}
		m.Plugins = append(m.Plugins, Plugin{Library: lib.Name, Path: rel, Abs: dir})
	}
	return nil
}

// addServers adds the rendered MCP servers of capability name. A server
// name that an earlier capability defined differently fails.
func (cs *capSet) addServers(name string, servers map[string]any) error {
	for _, sname := range slices.Sorted(maps.Keys(servers)) {
		def := asMap(servers[sname])
		load, ok := def["always_load"].(bool)
		s := MCPServer{
			Command: asString(def["command"]), Args: stringList(def["args"]), Env: stringMap(def["env"]),
			AlwaysLoad: ok && load,
		}
		if prev, ok := cs.m.MCPServers[sname]; ok {
			if !prev.equal(s) {
				return &ConflictError{Kind: ConflictMCPServer, Name: sname, First: cs.serverFrom[sname], Second: name}
			}
			continue
		}
		if cs.m.MCPServers == nil {
			cs.m.MCPServers = map[string]MCPServer{}
		}
		cs.m.MCPServers[sname], cs.serverFrom[sname] = s, name
	}
	return nil
}

// addEnv adds the rendered env of capability name. A reserved variable, or
// a variable that an earlier capability set to another value, fails.
func (cs *capSet) addEnv(name string, env map[string]any) error {
	fixed := FixedEnv()
	for _, k := range slices.Sorted(maps.Keys(env)) {
		v := asString(env[k])
		if _, ok := fixed[k]; ok || startEnv(k) {
			return &ReservedEnvError{Capability: name, Name: k}
		}
		if prev, ok := cs.env[k]; ok {
			if prev != v {
				return &ConflictError{Kind: ConflictEnv, Name: k, First: cs.envFrom[k], Second: name}
			}
			continue
		}
		cs.env[k], cs.envFrom[k] = v, name
	}
	return nil
}

// stringList returns the list v as strings; nil when v is not a list.
func stringList(v any) []string {
	l := asList(v)
	if l == nil {
		return nil
	}
	out := make([]string, len(l))
	for i, e := range l {
		out[i] = asString(e)
	}
	return out
}

// stringMap returns the map v with string values; nil when v is not a map.
func stringMap(v any) map[string]string {
	m := asMap(v)
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, e := range m {
		out[k] = asString(e)
	}
	return out
}
