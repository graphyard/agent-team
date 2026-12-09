// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/resolve"
)

const (
	dir       = "/t/machines/local/dev"
	memberID  = "dev"
	modelOpus = "opus"
)

func full() *resolve.Member {
	return &resolve.Member{
		Name:   memberID,
		Prompt: "be good\n",
		Persona: map[string]any{
			"provider":        "claude",
			"model":           map[string]any{"name": modelOpus, "effort": "high", "fallback": "sonnet"},
			"permission_mode": "acceptEdits",
			"tools": map[string]any{
				"allow": []any{"Read", "Bash(git:*)"},
				"deny":  []any{"WebFetch"},
			},
			"add_dirs":   []any{"/a", "/b"},
			"budget_usd": 2.5,
			"env":        map[string]any{"FOO": "bar"},
		},
		Plugins: []string{"/lib/zeta", "/lib/alpha"},
	}
}

func TestArgsFullPersona(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(full(), dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"--name", memberID, "--model", modelOpus, "--effort", "high",
		"--fallback-model", "sonnet", "--permission-mode", "acceptEdits",
		"--setting-sources", "project,local",
		"--settings", dir + "/claude/settings.json",
		"--strict-mcp-config",
		"--mcp-config", dir + "/claude/mcp.json",
		"--system-prompt-file", dir + "/claude/system-prompt.md",
		"--allowed-tools", "Read,Bash(git:*)",
		"--disallowed-tools", "WebFetch",
		"--plugin-dir", dir + "/claude/plugins/alpha",
		"--plugin-dir", dir + "/claude/plugins/zeta",
		"--add-dir", "/a", "--add-dir", "/b",
		"--max-budget-usd", "2.5",
	}
	if !slices.Equal(out.Args, want) {
		t.Errorf("args\n got %q\nwant %q", out.Args, want)
	}
	if out.Plugins["alpha"] != "/lib/alpha" || out.Plugins["zeta"] != "/lib/zeta" || len(out.Plugins) != 2 {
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
	m := &resolve.Member{Name: memberID, Persona: map[string]any{
		"model":           map[string]any{"name": modelOpus},
		"permission_mode": "default",
	}}
	out, err := claude.Map(m, dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"--name", memberID, "--model", modelOpus, "--permission-mode", "default",
		"--setting-sources", "project,local",
		"--settings", dir + "/claude/settings.json",
		"--strict-mcp-config",
		"--mcp-config", dir + "/claude/mcp.json",
		"--system-prompt-file", dir + "/claude/system-prompt.md",
	}
	if !slices.Equal(out.Args, want) {
		t.Errorf("args\n got %q\nwant %q", out.Args, want)
	}
	const wantSettings = "{\n  \"permissions\": {\n    \"allow\": [],\n    \"defaultMode\": \"default\",\n" +
		"    \"deny\": []\n  }\n}\n"
	if string(out.Settings) != wantSettings {
		t.Errorf("settings = %q", out.Settings)
	}
}

func TestSettingsJSON(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(full(), dir)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "permissions": {
    "allow": [
      "Read",
      "Bash(git:*)"
    ],
    "defaultMode": "acceptEdits",
    "deny": [
      "WebFetch"
    ]
  }
}
`
	if string(out.Settings) != want {
		t.Errorf("settings = %q", out.Settings)
	}
}

func TestMCPEmpty(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(full(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if string(out.MCP) != "{\"mcpServers\":{}}\n" {
		t.Errorf("mcp = %q", out.MCP)
	}
}

func TestEnvAutoupdaterForced(t *testing.T) {
	t.Parallel()
	m := full()
	m.Persona["env"] = map[string]any{"DISABLE_AUTOUPDATER": "0", "X": "y"}
	out, err := claude.Map(m, dir)
	if err != nil {
		t.Fatal(err)
	}
	if out.Env["DISABLE_AUTOUPDATER"] != "1" || out.Env["X"] != "y" {
		t.Errorf("env = %v", out.Env)
	}
	m.Persona["env"] = nil
	out, err = claude.Map(m, dir)
	if err != nil {
		t.Fatal(err)
	}
	if out.Env["DISABLE_AUTOUPDATER"] != "1" {
		t.Errorf("env = %v", out.Env)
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
			out, err := claude.Map(m, dir)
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
	m.Plugins = []string{"/x/p", "/y/p"}
	_, err := claude.Map(m, dir)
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
