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
}

// equal reports whether s and o have the same settings. A nil list or map
// equals an empty one.
func (s MCPServer) equal(o MCPServer) bool {
	return s.Command == o.Command && slices.Equal(s.Args, o.Args) && maps.Equal(s.Env, o.Env)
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
}

// capabilities resolves the capabilities of m for provider and fills in its
// plugin folders, MCP servers, env, tool rules and sources. re and vars fill
// in the variables of the env and MCP server values. It checks the tool
// rules of each capability against the servers of all of them.
func (r *resolver) capabilities(
	m *Member, names []any, provider string, re *regexp.Regexp, vars map[string]string,
) error {
	cs := &capSet{m: m, serverFrom: map[string]string{}, envFrom: map[string]string{}}
	var files []*layerFile
	for _, n := range names {
		name := asString(n)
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
		raw := map[string]any{keyMCPServers: f.doc[keyMCPServers], keyEnv: f.doc[keyEnv]}
		rendered, err := renderValue(re, raw, vars)
		if err != nil {
			return fmt.Errorf(errWrap, f.display, err)
		}
		err = cs.addServers(name, asMap(asMap(rendered)[keyMCPServers]))
		if err != nil {
			return err
		}
		err = cs.addEnv(name, asMap(asMap(rendered)[keyEnv]))
		if err != nil {
			return err
		}
		tools := asMap(f.doc[keyTools])
		m.Allow = append(m.Allow, stringList(tools["allow"])...)
		m.Deny = append(m.Deny, stringList(tools["deny"])...)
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
	slices.Sort(m.Allow)
	m.Allow = slices.Compact(m.Allow)
	slices.Sort(m.Deny)
	m.Deny = slices.Compact(m.Deny)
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
		if !slices.Contains(m.Plugins, dir) {
			m.Plugins = append(m.Plugins, dir)
		}
	}
	return nil
}

// addServers adds the rendered MCP servers of capability name. A server
// name that an earlier capability defined differently fails.
func (cs *capSet) addServers(name string, servers map[string]any) error {
	for _, sname := range slices.Sorted(maps.Keys(servers)) {
		def := asMap(servers[sname])
		s := MCPServer{Command: asString(def["command"]), Args: stringList(def["args"]), Env: stringMap(def["env"])}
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
		if prev, ok := cs.m.Env[k]; ok {
			if prev != v {
				return &ConflictError{Kind: ConflictEnv, Name: k, First: cs.envFrom[k], Second: name}
			}
			continue
		}
		if cs.m.Env == nil {
			cs.m.Env = map[string]string{}
		}
		cs.m.Env[k], cs.envFrom[k] = v, name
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
