// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package integration_test runs a generated team member on a private herdr
// core and checks that a generated Claude persona is isolated from the
// personal Claude setup of the user. The tests that run hc and claude build
// only with the live tag. The checks in this file build without it, so that
// each check has tests that make test runs.
package integration_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	hcSession  = "HC_SESSION"
	testPrefix = "at-test-"
	modeManual = "manual"
	modeAlias  = "default"
	mcpPrefix  = "mcp__"
	// probeMode is the mode of the probe persona; Claude reports it as is.
	probeMode = "plan"
	// probePlugin is the plugin of the probe persona's capability.
	probePlugin = "probe"
	envPath     = "PATH=/bin"
	caseEmpty   = "empty"
	toolRead    = "Read"
	skillDebug  = "debug"
)

// Errors of the checks.
var (
	errUnsafeHCEnv = errors.New("unsafe hc environment")
	errMode        = errors.New("wrong permission mode")
	errTools       = errors.New("unexpected tools")
	errPlugins     = errors.New("unexpected plugins")
	errMemory      = errors.New("auto memory is on")
	errSkills      = errors.New("unexpected skills")
)

// childEnv returns base without the variables that tie a child to a herdr
// core, to the XDG folders or to the calling Claude session, with extra
// appended. It drops every HC_* variable. CLAUDE_CONFIG_DIR stays: it names
// the personal setup that the isolation test must keep out. The cost: the
// probe does not see Claude variables that the user sets on purpose, while a
// real launch inherits the environment of the core.
func childEnv(base []string, extra ...string) []string {
	var env []string
	for _, kv := range base {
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
// HC_SESSION to a name that starts with "at-test-" and sets no other HC_*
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
	if !strings.HasPrefix(name, testPrefix) || name == testPrefix {
		return fmt.Errorf("%w: %s=%q", errUnsafeHCEnv, hcSession, name)
	}
	return nil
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

// checkPlugins returns an error that matches errPlugins unless the paths of
// loaded are exactly want, in any order. An empty want is an error, so that
// the check always compares a plugin.
func checkPlugins(loaded []plugin, want []string) error {
	if len(want) == 0 {
		return fmt.Errorf("%w: no expected plugin to compare", errPlugins)
	}
	got := make([]string, 0, len(loaded))
	names := make([]string, 0, len(loaded))
	for _, p := range loaded {
		got = append(got, p.Path)
		names = append(names, p.Name)
	}
	w := slices.Sorted(slices.Values(want))
	slices.Sort(got)
	if !slices.Equal(got, w) {
		return fmt.Errorf("%w: loaded %v at %v, want only %v", errPlugins, names, got, w)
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

// userSkills returns the names of the folders in <configDir>/skills, the
// user skills of Claude Code. A missing folder gives none.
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
		if e.IsDir() {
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

func TestChildEnv(t *testing.T) {
	t.Parallel()
	base := []string{
		envPath, "HC_SESSION=default", "HC_SOCKET=/s", "HC_TERMINAL_SOCKET=/t", "HC_TERMINAL_ID=t3",
		"XDG_CONFIG_HOME=/c", "XDG_STATE_HOME=/s", "AI_AGENT=x", "CLAUDECODE=1", "CLAUDE_CODE_X=1",
		"CLAUDE_CONFIG_DIR=/cfg",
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
	const own = "/s/claude/plugins/probe"
	cases := []struct {
		name   string
		loaded []plugin
		want   []string
		ok     bool
	}{
		{"exact", []plugin{{probePlugin, own}}, []string{own}, true},
		{"no expected plugin", nil, nil, false},
		{"missing", nil, []string{own}, false},
		{"built-in extra", []plugin{{probePlugin, own}, {"cc-plugin-verbs", "builtin"}}, []string{own}, false},
		{"other path", []plugin{{probePlugin, "/home/u/plugins/probe"}}, []string{own}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := checkPlugins(c.loaded, c.want)
			if c.ok != (err == nil) || (err != nil && !errors.Is(err, errPlugins)) {
				t.Errorf("checkPlugins = %v, want ok %v", err, c.ok)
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
	for _, d := range []string{"skills/a", "skills/b"} {
		err = os.MkdirAll(filepath.Join(dir, d), 0o750)
		if err != nil {
			t.Fatal(err)
		}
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
