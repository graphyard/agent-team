// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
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

// Plugin is a plugin folder that a capability gives. The zero value is a
// folder without a library. A Plugin is safe for concurrent reads.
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

// capabilityNames returns the capabilities of persona: its capabilities
// list as written, then "core:<name>" for each core tool of the core
// library in s that the core_tools map of persona does not set to false
// and that the list does not name already. A core_tools key that is not a core tool returns an
// [*UnknownCoreToolError].
func capabilityNames(persona map[string]any, s *library.Set) ([]string, error) {
	tools := coreTools(s)
	settings := asMap(persona[keyCoreTools])
	for _, k := range slices.Sorted(maps.Keys(settings)) {
		if !slices.Contains(tools, k) {
			return nil, &UnknownCoreToolError{Name: k}
		}
	}
	names := stringList(persona["capabilities"])
	for _, t := range tools {
		on, ok := settings[t].(bool)
		if ok && !on || slices.Contains(names, corePrefix+t) {
			continue
		}
		names = append(names, corePrefix+t)
	}
	return names, nil
}

// corePrefix starts the name of a core tool in a capability list.
const corePrefix = "core:"

// coreTools returns the core tools of the core library in s; nil when s
// has no core library.
func coreTools(s *library.Set) []string {
	lib, err := s.Get("core")
	if err != nil {
		return nil
	}
	return lib.CoreTools
}

// isCoreTool reports whether the capability name, as capabilityNames gives
// it, is one of the core tools tools.
func isCoreTool(name string, tools []string) bool {
	t, ok := strings.CutPrefix(name, corePrefix)
	return ok && slices.Contains(tools, t)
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

// ErrReservedEnv matches the [*ReservedEnvError] for a capability env that
// sets a variable that the build fixes.
var ErrReservedEnv = errors.New("reserved env variable")

// ReservedEnvError reports a capability env that sets DISABLE_AUTOUPDATER or
// CLAUDE_CODE_DISABLE_AUTO_MEMORY. It matches [ErrReservedEnv].
// A *ReservedEnvError is safe for concurrent reads.
type ReservedEnvError struct {
	Capability string // Capability is the capability name as written.
	Name       string // Name is the variable name.
}

// Error returns "capability <capability>: env <name> is reserved".
func (e *ReservedEnvError) Error() string {
	return "capability " + e.Capability + ": env " + e.Name + " is reserved"
}

// Unwrap returns [ErrReservedEnv].
func (*ReservedEnvError) Unwrap() error { return ErrReservedEnv }

// reservedEnv returns the launch variables that the build fixes (design
// section 9.1).
func reservedEnv() []string {
	return []string{"DISABLE_AUTOUPDATER", "CLAUDE_CODE_DISABLE_AUTO_MEMORY"}
}

// The capability keys that do not depend on the provider.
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
	coreTools  []string          // core tools of the core library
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

// capabilities resolves the capabilities of m, as capabilityNames gives
// them, for provider and fills in its capability names, plugin folders, MCP
// servers, env, tool rules and sources. re and vars fill in the variables
// of the env and MCP server values. It checks the tool rules of each
// capability against the servers of all of them.
func (r *resolver) capabilities(m *Member, provider string, re *regexp.Regexp, vars map[string]string) error {
	names, err := capabilityNames(m.Persona, r.env.Libs)
	if err != nil {
		return err
	}
	m.Capabilities = names
	cs := &capSet{
		m: m, serverFrom: map[string]string{}, envFrom: map[string]string{},
		env: map[string]string{}, coreKeys: map[string]bool{}, coreTools: coreTools(r.env.Libs),
	}
	var files []*layerFile
	for _, name := range names {
		abs, lib, err := r.capability(name)
		if err != nil {
			return err
		}
		f, err := r.read(abs, lib, schema.Capability)
		if err != nil {
			return err
		}
		m.Sources = append(m.Sources, f.src)
		err = r.plugins(m, name, f, provider)
		if err != nil {
			return err
		}
		err = cs.add(name, f, re, vars)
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

// add adds the MCP servers, env and tool rules of capability file f, called
// name as written. re and vars fill in the variables of the env and MCP
// server values.
func (cs *capSet) add(name string, f *layerFile, re *regexp.Regexp, vars map[string]string) error {
	raw := map[string]any{keyMCPServers: f.doc[keyMCPServers], keyEnv: f.doc[keyEnv]}
	rendered, err := renderValue(re, raw, vars)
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
	if isCoreTool(name, cs.coreTools) {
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
// defines MCP servers, env or tools.
func (r *resolver) plugins(m *Member, name string, f *layerFile, provider string) error {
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
	for _, k := range slices.Sorted(maps.Keys(env)) {
		v := asString(env[k])
		if slices.Contains(reservedEnv(), k) {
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
