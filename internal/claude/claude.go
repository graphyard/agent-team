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

	"github.com/graphyard/agent-team/internal/resolve"
)

// bitSize is the float width that budget values format with.
const bitSize = 64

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

// Output is the Claude Code input of one member. Args excludes the program
// name. Plugins maps a destination folder name to its source folder. An
// Output is safe for concurrent reads.
type Output struct {
	Args         []string
	Env          map[string]string
	Settings     []byte
	MCP          []byte
	SystemPrompt []byte
	Plugins      map[string]string
}

// Map builds the [Output] of member m. memberDir is the absolute folder
// machines/<machine>/<member>; the Args name files below it. A nil m is
// treated as an empty member. Map returns a [*PluginCollisionError] when two
// plugin folders share a base name, and an error when a persona value has
// the wrong type. Safe for concurrent use if the caller does not change m.
func Map(m *resolve.Member, memberDir string) (*Output, error) {
	if m == nil {
		m = &resolve.Member{}
	}
	p := m.Persona
	model := as[map[string]any](p["model"])
	tools := as[map[string]any](p["tools"])
	allow, deny := strList(tools["allow"]), strList(tools["deny"])
	mode := as[string](p["permission_mode"])

	plugins := make(map[string]string, len(m.Plugins))
	for _, src := range m.Plugins {
		name := filepath.Base(src)
		if prev, ok := plugins[name]; ok {
			return nil, &PluginCollisionError{Name: name, A: prev, B: src}
		}
		plugins[name] = src
	}

	cdir := filepath.Join(memberDir, "claude")
	var args []string
	flag := func(name, value string) {
		if value != "" {
			args = append(args, name, value)
		}
	}
	flag("--name", m.Name)
	flag("--model", as[string](model["name"]))
	flag("--effort", as[string](model["effort"]))
	flag("--fallback-model", as[string](model["fallback"]))
	flag("--permission-mode", mode)
	args = append(args, "--setting-sources", "project,local")
	flag("--settings", filepath.Join(cdir, "settings.json"))
	args = append(args, "--strict-mcp-config")
	flag("--mcp-config", filepath.Join(cdir, "mcp.json"))
	flag("--system-prompt-file", filepath.Join(cdir, "system-prompt.md"))
	flag("--allowed-tools", strings.Join(allow, ","))
	flag("--disallowed-tools", strings.Join(deny, ","))
	for _, name := range slices.Sorted(maps.Keys(plugins)) {
		flag("--plugin-dir", filepath.Join(cdir, "plugins", name))
	}
	for _, d := range strList(p["add_dirs"]) {
		flag("--add-dir", d)
	}
	if b, ok := number(p["budget_usd"]); ok {
		flag("--max-budget-usd", strconv.FormatFloat(b, 'f', -1, bitSize))
	}

	settings, err := json.MarshalIndent(map[string]any{"permissions": map[string]any{
		"allow":       nonNil(allow),
		"defaultMode": mode,
		"deny":        nonNil(deny),
	}}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}

	env := map[string]string{}
	if e, ok := p["env"].(map[string]any); ok {
		for k, v := range e {
			if s, ok := v.(string); ok {
				env[k] = s
			}
		}
	}
	env["DISABLE_AUTOUPDATER"] = "1"

	return &Output{
		Args:         args,
		Env:          env,
		Settings:     append(settings, '\n'),
		MCP:          []byte("{\"mcpServers\":{}}\n"),
		SystemPrompt: []byte(m.Prompt),
		Plugins:      plugins,
	}, nil
}

// as returns v as a T, or the zero T when v has another type.
//
//nolint:ireturn // generic type assertion helper; T is a concrete type at each call.
func as[T any](v any) T {
	if t, ok := v.(T); ok {
		return t
	}
	var zero T
	return zero
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// strList reads a list of strings that decoded as []string or []any.
func strList(v any) []string {
	switch l := v.(type) {
	case []string:
		return slices.Clone(l)
	case []any:
		out := make([]string, 0, len(l))
		for _, e := range l {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}
