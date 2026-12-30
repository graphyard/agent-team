// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// Names that the capability tests repeat.
const (
	// noCodegraph turns off the core tool codegraph, so that a test sees
	// only the outputs of its own capabilities.
	noCodegraph = "core_tools: {codegraph: false}"
	srvGraph    = "graph"
	argServe    = "serve"
	toolExplore = "mcp__graph__explore"
	toolBash    = "Bash"
	toolFetch   = "WebFetch"
)

// capFiles are project capabilities with MCP servers, env and tools.
func capFiles() map[string]string {
	return map[string]string{
		"capabilities/graph.yaml": `description: Code search.
mcp_servers:
  graph:
    command: graph
    args: [serve, "--state={{session.dir}}/graph"]
    env: {GRAPH_HOME: "{{session.dir}}/home"}
tools:
  allow: [mcp__graph__explore, Read]
  deny: [WebFetch]
`,
		"capabilities/graph-again.yaml": `mcp_servers:
  graph:
    command: graph
    args: [serve, "--state={{session.dir}}/graph"]
    env: {GRAPH_HOME: "{{session.dir}}/home"}
`,
		"capabilities/graph-other.yaml": "mcp_servers:\n  graph: {command: other}\n",
		"capabilities/facts.yaml": `env:
  FACTS_HOME: "{{session.dir}}/facts"
  FACTS_PRUNE: "off"
tools:
  allow: [Bash]
`,
		"capabilities/facts-on.yaml":   "env: {FACTS_PRUNE: \"on\"}\n",
		"capabilities/updater.yaml":    "env: {DISABLE_AUTOUPDATER: \"0\"}\n",
		"capabilities/memory.yaml":     "env: {CLAUDE_CODE_DISABLE_AUTO_MEMORY: \"0\"}\n",
		"capabilities/adddir.yaml":     "env: {CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD: \"0\"}\n",
		"capabilities/gitcount.yaml":   "env: {GIT_CONFIG_COUNT: \"0\"}\n",
		"capabilities/gitbare.yaml":    "env: {GIT_CONFIG_VALUE_0: all}\n",
		"capabilities/gitparams.yaml":  "env: {GIT_CONFIG_PARAMETERS: \"'safe.bareRepository'='all'\"}\n",
		"capabilities/bad-var.yaml":    "env: {X: \"{{nope}}\"}\n",
		"capabilities/bad-tool.yaml":   "tools: {allow: [mcp__absent__y]}\n",
		"capabilities/plain-env.yaml":  "env: {PLAIN: \"1\"}\n",
		"capabilities/uses-graph.yaml": "tools: {deny: [mcp__graph__explore]}\n",
	}
}

func TestCapabilityFormat(t *testing.T) {
	t.Parallel()
	f := newFixture(t, capFiles())
	graph := resolve.MCPServer{
		Command: srvGraph,
		Args:    []string{argServe, "--state=/sessions/s1/graph"},
		Env:     map[string]string{"GRAPH_HOME": "/sessions/s1/home"},
	}
	tests := []struct {
		name, caps  string
		servers     map[string]resolve.MCPServer
		env         map[string]string
		allow, deny []string
	}{
		{
			name: "servers env tools", caps: "[graph, facts]",
			servers: map[string]resolve.MCPServer{srvGraph: graph},
			env:     map[string]string{"FACTS_HOME": "/sessions/s1/facts", "FACTS_PRUNE": valOff},
			allow:   []string{toolBash, toolRead, toolExplore},
			deny:    []string{toolFetch},
		},
		{
			name: "same server twice", caps: "[graph, graph-again]",
			servers: map[string]resolve.MCPServer{srvGraph: graph},
			allow:   []string{toolRead, toolExplore},
			deny:    []string{toolFetch},
		},
		{name: "mapping not needed", caps: "[plain-env]", env: map[string]string{"PLAIN": "1"}},
		{
			// The build no longer fixes this variable: add_dirs go to
			// additionalDirectories, which loads no CLAUDE.md (ADR 0016).
			name: "add-dir variable not reserved", caps: "[adddir]",
			env: map[string]string{"CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD": "0"},
		},
		{name: "none", caps: "[]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := f.env.Team("", session(t, with("{capabilities: "+tt.caps+", "+noCodegraph+"}")), vars())
			if err != nil {
				t.Fatal(err)
			}
			m := member(t, team, lead)
			if !reflect.DeepEqual(m.MCPServers, tt.servers) {
				t.Errorf("MCPServers = %#v, want %#v", m.MCPServers, tt.servers)
			}
			if !reflect.DeepEqual(m.Env, tt.env) {
				t.Errorf("Env = %v, want %v", m.Env, tt.env)
			}
			if !slices.Equal(m.Allow, tt.allow) || !slices.Equal(m.Deny, tt.deny) {
				t.Errorf("Allow = %v, Deny = %v, want %v and %v", m.Allow, m.Deny, tt.allow, tt.deny)
			}
		})
	}
}

func TestCapabilityConflict(t *testing.T) {
	t.Parallel()
	f := newFixture(t, capFiles())
	tests := []struct {
		name, caps, msg string
		kind            resolve.ConflictKind
		key             string
	}{
		{
			"server", "[graph, graph-other]",
			"member lead: capabilities graph and graph-other define MCP server graph differently",
			resolve.ConflictMCPServer, srvGraph,
		},
		{
			"env variable", "[facts, facts-on]",
			"member lead: capabilities facts and facts-on set env FACTS_PRUNE differently",
			resolve.ConflictEnv, "FACTS_PRUNE",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, with("{capabilities: "+tt.caps+"}")), vars())
			if err == nil || err.Error() != tt.msg {
				t.Fatalf("err = %v, want %q", err, tt.msg)
			}
			if !errors.Is(err, resolve.ErrConflict) {
				t.Error("err does not match ErrConflict")
			}
			ce, ok := errors.AsType[*resolve.ConflictError](err)
			if !ok || ce.Kind != tt.kind || ce.Name != tt.key || ce.First == "" || ce.Second == "" {
				t.Errorf("ConflictError = %+v", ce)
			}
		})
	}
}

func TestConflictKindTokens(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		kind resolve.ConflictKind
		want string
	}{
		{resolve.ConflictMCPServer, "mcp-server"},
		{resolve.ConflictEnv, string(resolve.ConflictEnv)},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			if string(tc.kind) != tc.want {
				t.Errorf("kind = %q, want %q", tc.kind, tc.want)
			}
		})
	}
}

func TestCapabilityReservedEnv(t *testing.T) {
	t.Parallel()
	f := newFixture(t, capFiles())
	tests := []struct{ caps, name string }{
		{"updater", "DISABLE_AUTOUPDATER"},
		{"memory", "CLAUDE_CODE_DISABLE_AUTO_MEMORY"},
		{"gitcount", "GIT_CONFIG_COUNT"},
		{"gitbare", "GIT_CONFIG_VALUE_0"},
		{"gitparams", "GIT_CONFIG_PARAMETERS"},
	}
	for _, tt := range tests {
		t.Run(tt.caps, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, with("{capabilities: ["+tt.caps+"]}")), vars())
			want := "member lead: capability " + tt.caps + ": env " + tt.name + " is reserved"
			if err == nil || err.Error() != want {
				t.Fatalf("err = %v, want %q", err, want)
			}
			if !errors.Is(err, resolve.ErrReservedEnv) {
				t.Error("err does not match ErrReservedEnv")
			}
			re, ok := errors.AsType[*resolve.ReservedEnvError](err)
			if !ok || re.Capability != tt.caps || re.Name != tt.name {
				t.Errorf("ReservedEnvError = %+v", re)
			}
		})
	}
}

// TestReservedEnv checks that neither a persona nor a capability can set a
// variable that agent-team keeps for itself, also one that it does not set
// today, and that a name that only starts like one passes.
func TestReservedEnv(t *testing.T) {
	t.Parallel()
	free := []string{"HCX", "AGENT_TEAMX"}
	names := append([]string{
		"HC_X", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_OAUTH_TOKEN", "AGENT_TEAM_PROGRAM",
		"AGENT_TEAM_USER_CLAUDE_DIR", "AGENT_TEAM_MEMBER_ENV", "AGENT_TEAM_NOT_USED",
	}, free...)
	capabilityOf := func(name string) string { return strings.ToLower(strings.ReplaceAll(name, "_", "-")) }
	files := map[string]string{teamTFile: listTeamLead}
	for _, name := range names {
		files["capabilities/"+capabilityOf(name)+".yaml"] = "env: {" + name + ": x}\n"
	}
	f := newFixture(t, files)
	compared := testutil.CountCases(t, 18)
	for _, name := range names {
		capability := capabilityOf(name)
		for by, layer := range map[string]string{
			"the persona":              "{env: {" + name + ": x}}",
			"capability " + capability: "{capabilities: [" + capability + "]}",
		} {
			t.Run(by+" "+name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				_, err := f.env.Team(teamT, session(t, with(layer)), vars())
				if slices.Contains(free, name) {
					if err != nil {
						t.Errorf("err = %v, want none", err)
					}
					return
				}
				want := "member lead: " + by + ": env " + name + " is reserved"
				if err == nil || err.Error() != want || !errors.Is(err, resolve.ErrReservedEnv) {
					t.Errorf("err = %v, want %q", err, want)
				}
			})
		}
	}
}

func TestCapabilityRuleErrors(t *testing.T) {
	t.Parallel()
	f := newFixture(t, capFiles())
	tests := []struct {
		name, with, err string
		is              error
	}{
		{
			"capability rule undeclared", "{capabilities: [bad-tool]}",
			"member lead: project:capabilities/bad-tool.yaml: tool mcp__absent__y: MCP server absent is not declared",
			resolve.ErrUnknownTool,
		},
		{
			"persona rule needs capability", "{tools: {allow: [mcp__graph__explore]}}",
			"MCP server graph is not declared", resolve.ErrUnknownTool,
		},
		{"persona rule with capability", "{tools: {allow: [mcp__graph__explore]}, capabilities: [graph]}", "", nil},
		{"capability rule for a later capability", "{capabilities: [uses-graph, graph]}", "", nil},
		{"unknown variable", "{capabilities: [bad-var]}", "unknown variable {{nope}}", resolve.ErrUnknownVariable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, with(tt.with)), vars())
			checkErr(t, err, tt.err)
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("err = %v, want a match for %v", err, tt.is)
			}
		})
	}
}

func TestCapabilityResultIsCopied(t *testing.T) {
	t.Parallel()
	f := newFixture(t, capFiles())
	ref := with("{capabilities: [graph, facts]}")
	a, err := f.env.Team("", session(t, ref), vars())
	if err != nil {
		t.Fatal(err)
	}
	m := member(t, a, lead)
	m.MCPServers[srvGraph].Args[0] = changed
	m.Env["FACTS_PRUNE"] = changed
	m.Allow[0] = changed
	b, err := f.env.Team("", session(t, ref), vars())
	if err != nil {
		t.Fatal(err)
	}
	n := member(t, b, lead)
	if n.MCPServers[srvGraph].Args[0] != argServe || n.Env["FACTS_PRUNE"] != valOff || n.Allow[0] != toolBash {
		t.Errorf("second team shares data with the first: %+v", n)
	}
}
