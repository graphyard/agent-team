// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/schema"
	corelib "github.com/graphyard/agent-team/library"
)

// claudeTools returns the tools value of the core claude persona.
func claudeTools() map[string]any {
	return map[string]any{"allow": []any{toolRead, toolGrep, toolGlob, toolSkill}, "deny": []any{toolAgent}}
}

func TestExtendsChainBaseFirst(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, "core:teams/default", "")
	tests := []struct {
		member, ref string
		model       map[string]any
		tools       map[string]any
		prompt      string
	}{
		{
			lead, "core:personas/lead", model("opus", "high"), claudeTools(),
			claudeOf(t, lead, "default", f.root) + "\n\n" + leadText + "\n",
		},
		{
			developer, "core:personas/developer", model("sonnet", "medium"),
			map[string]any{"allow": []any{toolRead, toolGrep, toolGlob, toolSkill, "Edit", "Write"}, "deny": []any{}},
			claudeOf(t, developer, "default", f.root) + "\n\n" + developerText + "\n\n" +
				fragment(t, codingFragment) + "\n",
		},
		{
			reviewer, "core:personas/reviewer", model("sonnet", "medium"), claudeTools(),
			claudeOf(t, reviewer, "default", f.root) + "\n\n" + reviewerText + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			m := member(t, team, tt.member)
			if m.PersonaRef != tt.ref {
				t.Errorf("PersonaRef = %q, want %q", m.PersonaRef, tt.ref)
			}
			if !reflect.DeepEqual(m.Persona["model"], tt.model) {
				t.Errorf("model = %v, want %v", m.Persona["model"], tt.model)
			}
			if got := sub(t, m.Persona, "tools"); !reflect.DeepEqual(got, tt.tools) {
				t.Errorf("tools = %v, want %v", got, tt.tools)
			}
			if m.Prompt != tt.prompt {
				t.Errorf("Prompt = %q, want %q", m.Prompt, tt.prompt)
			}
			if m.Workdir != f.root {
				t.Errorf("Workdir = %q, want %q", m.Workdir, f.root)
			}
			if got := m.Sources[0].Path; got != basePersona {
				t.Errorf("first source = %q, want the base persona", got)
			}
		})
	}
}

func TestExtendsCycle(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	_, err := f.env.Team("ext:teams/cycle", "", vars())
	checkErr(t, err, "member x: extends cycle: a -> b -> a")
	if !errors.Is(err, resolve.ErrExtendsCycle) {
		t.Error("err does not match ErrExtendsCycle")
	}
	ce, ok := errors.AsType[*resolve.CycleError](err)
	if !ok || !reflect.DeepEqual(ce.Chain, []string{"a", "b", "a"}) {
		t.Errorf("CycleError = %+v, want chain a b a", ce)
	}
}

func TestProjectPatchAppliesInsideChain(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"personas/zz-claude.yaml": "patches: " + claudeRef + "\nbudget_usd: 3\nmodel: {effort: low}\n",
	})
	team := build(t, f, "core:teams/default", "")
	tests := []struct {
		member string
		effort string
	}{
		{lead, "high"},    // lead sets effort above the patched base
		{reviewer, "low"}, // reviewer takes the patched base value
	}
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			m := member(t, team, tt.member)
			if m.Persona["budget_usd"] != 3 {
				t.Errorf("budget_usd = %v, want 3 from the patch", m.Persona["budget_usd"])
			}
			if got := sub(t, m.Persona, "model")["effort"]; got != tt.effort {
				t.Errorf("effort = %v, want %s", got, tt.effort)
			}
		})
	}
}

func TestProjectPersonaWithoutPatches(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nmodel: {name: haiku}\n",
		teamTFile:   soloTeamBody,
	})
	team := build(t, f, teamT, "")
	m := member(t, team, "solo")
	if m.PersonaRef != "project:personas/x" {
		t.Errorf("PersonaRef = %q", m.PersonaRef)
	}
	if got := m.Persona["model"]; !reflect.DeepEqual(got, model("haiku", "medium")) {
		t.Errorf("model = %v", got)
	}
	if team.Name != "t" || team.Ref != teamT {
		t.Errorf("team = %s %s", team.Name, team.Ref)
	}
}

func TestPromptLayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		patchFile: "patches: core:personas/lead\nprompt: PATCH\n",
		teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n" +
			"    with: {prompt: WITH}\n",
	})
	team := build(t, f, teamT, with("{prompt: SESSION}"))
	want := claudeOf(t, lead, "t", f.root) + "\n\n" + leadText +
		"\n\nPATCH\n\nWITH\n\nSESSION\n"
	if got := member(t, team, lead).Prompt; got != want {
		t.Errorf("Prompt = %q, want %q", got, want)
	}
	lower := claudeOf(t, lead, "default", f.root) + "\n\n" + leadText + "\n\nPATCH"
	tests := []struct {
		name, session, want string
	}{
		{"replace", with("{prompt_mode: replace, prompt: ONLY}"), "ONLY\n"},
		{"append", with("{prompt: MORE}"), lower + "\n\nMORE\n"},
		{"replace with empty", with("{prompt_mode: replace, prompt: \"\"}"), ""},
		{"empty adds nothing", with("{prompt: \"\"}"), lower + "\n"},
		{"null removes", with("{prompt: null}"), ""},
		{"crlf lower", with("{prompt_mode: replace, prompt: \"A\\r\\n\"}"), "A\n"},
		{"block text", with("{prompt: \"MORE\\n\\n\\n\"}"), lower + "\n\nMORE\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := member(t, build(t, f, "", tt.session), lead).Prompt; got != tt.want {
				t.Errorf("Prompt = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPromptListRejected(t *testing.T) {
	t.Parallel()
	const list = "prompt: [{text: X}]"
	msg := func(file string) string {
		return file + ": prompt is a list; write one text, for example:\n" +
			"prompt: |\n  {{include \"fragments/base.md\"}}"
	}
	f := newFixture(t, map[string]string{teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n"})
	patched := newFixture(t, map[string]string{patchFile: "patches: core:personas/lead\n" + list + "\n"})
	teamWith := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n    with: {" + list + "}\n",
	})
	sf := session(t, with("{"+list+"}"))
	extFile := "ext:personas/oldlist.yaml"
	extSF := session(t, "members:\n  old: {persona: \"ext:personas/oldlist\"}\n")
	extMsg := extFile + ": prompt is a list; library ext uses the old list form." +
		" Run update to move it to a newer version, or ask its owner to convert it"
	tests := []struct {
		name string
		f    fixture
		ref  string
		sf   string
		file string
		lib  string
	}{
		{"project patch", patched, "", "", patchRef, ""},
		{"team with", teamWith, teamT, "", "project:" + teamTFile, ""},
		{"session with", f, teamT, sf, sf, ""},
		{"extension library", f, "", extSF, extFile, libExt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := tt.f.env.Team(tt.ref, tt.sf, vars())
			if !errors.Is(err, resolve.ErrPromptList) {
				t.Fatalf("err = %v, want ErrPromptList", err)
			}
			pe, ok := errors.AsType[*resolve.PromptListError](err)
			if !ok || pe.File != tt.file || pe.Library != tt.lib {
				t.Fatalf("PromptListError = %+v, want file %q, library %q", pe, tt.file, tt.lib)
			}
			want := msg(tt.file)
			if tt.lib != "" {
				want = extMsg
			}
			if got := pe.Error(); got != want {
				t.Errorf("message = %q, want %q", got, want)
			}
			checkErr(t, err, want)
		})
	}
}

func TestPromptVariablesInFragment(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\n" +
			"prompt: |\n  Before {{include \"project:fragments/v.md\"}} after.\n",
		"fragments/v.md": "repo {{repo.path}} and {{ persona.name }}\n\n",
		teamTFile:        soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	if want := "Before repo " + f.root + " and solo after.\n"; m.Prompt != want {
		t.Errorf("Prompt = %q, want %q", m.Prompt, want)
	}
	t.Run("value that looks like an include", func(t *testing.T) {
		t.Parallel()
		weird := newFixture(t, map[string]string{
			soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\nprompt: \"Root: {{repo.path}}\"\n",
			teamTFile:   soloTeamBody,
		})
		const name = `a{{include "x.md"}}b`
		weird.env.Project.Root = filepath.Join(weird.root, name)
		got := member(t, build(t, weird, teamT, ""), "solo").Prompt
		if want := "Root: " + weird.env.Project.Root + "\n"; got != want {
			t.Errorf("Prompt = %q, want %q", got, want)
		}
	})
}

func TestPromptSources(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\n" +
			"prompt: |\n  {{include \"project:fragments/a.md\"}}\n",
		"fragments/a.md": "A {{include \"./b.md\"}}\n",
		"fragments/b.md": "B\n",
		teamTFile:        soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	if want := "A B\n"; m.Prompt != want {
		t.Errorf("Prompt = %q, want %q", m.Prompt, want)
	}
	n := map[string]int{}
	for _, s := range m.Sources {
		n[s.Path]++
	}
	for _, p := range []string{"fragments/a.md", "fragments/b.md"} {
		if n[p] != 1 {
			t.Errorf("source %s appears %d times, want 1", p, n[p])
		}
	}
}

// A repeated include in one layer is a build error. Two layers can include
// the same fragment: each layer adds its text once.
func TestPromptRepeatedInclude(t *testing.T) {
	t.Parallel()
	frag := includeOf("project:" + fragA)
	tests := []struct {
		name, prompt, want string
		wantErr            bool
	}{
		{"one layer", frag + frag, "", true},
		{"two layers", "Child " + frag, "Rule.\n\nChild Rule.\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{
				"personas/parent.yaml": "extends: " + claudeRef + "\nprompt_mode: replace\n" +
					"prompt: " + includeText("project:"+fragA) + "\n",
				soloPersona: "extends: parent\nprompt: '" + tt.prompt + "'\n",
				fragA:       "Rule.\n",
				teamTFile:   soloTeamBody,
			})
			team, err := f.env.Team(teamT, "", vars())
			if tt.wantErr {
				if !errors.Is(err, resolve.ErrIncludeRepeat) {
					t.Fatalf("err = %v, want ErrIncludeRepeat", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := member(t, team, "solo").Prompt; got != tt.want {
				t.Errorf("Prompt = %q, want %q", got, tt.want)
			}
		})
	}
}

// An include expands only in prompt: in env it stays as text. The merged
// prompt of the persona has no trailing newline; the member prompt ends
// with one.
func TestIncludeOnlyInPrompt(t *testing.T) {
	t.Parallel()
	inc := includeText("project:" + fragA)
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\n" +
			"prompt: " + inc + "\nenv: {NOTE: " + inc + "}\n",
		fragA:     "A\n\n",
		teamTFile: soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	env, ok := m.Persona["env"].(map[string]any)
	if got, want := env["NOTE"], `{{include "project:fragments/a.md"}}`; !ok || got != want {
		t.Errorf("env NOTE = %v, want %q", got, want)
	}
	if got := m.Persona["prompt"]; got != "A" {
		t.Errorf("Persona prompt = %q, want %q", got, "A")
	}
	if m.Prompt != "A\n" {
		t.Errorf("Prompt = %q, want %q", m.Prompt, "A\n")
	}
}

func TestNullRemovesKey(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		patchFile: "patches: core:personas/base\nbudget_usd: 5\n",
	})
	team := build(t, f, "", with("{budget_usd: null}"))
	tests := []struct {
		member string
		want   any
	}{
		{lead, nil},
		{reviewer, 5},
	}
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			got, ok := member(t, team, tt.member).Persona["budget_usd"]
			if tt.want == nil && ok {
				t.Errorf("budget_usd = %v, want no key", got)
			}
			if tt.want != nil && got != tt.want {
				t.Errorf("budget_usd = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMemberWithAndSessionOverride(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n" +
			"    with: {model: {name: sonnet}}\n",
	})
	tests := []struct {
		name, session string
		want          map[string]any
	}{
		{"with", "", model("sonnet", "high")},
		{"session", with("{model: {name: haiku}}"), model("haiku", "high")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := member(t, build(t, f, teamT, tt.session), lead).Persona["model"]
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("model = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVariables(t *testing.T) {
	t.Parallel()
	const all = "{{session.id}}|{{ session.dir }}|{{team.name}}|{{persona.name}}|" +
		"{{repo.path}}|{{machine}}|{{member.workdir}}"
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nworkdir: \"{{repo.path}}/sub\"\n" +
			"env: {ALL: \"" + all + "\"}\n" +
			"prompt_mode: replace\nprompt: |\n  " + all + "\n\n  {{include \"project:fragments/v.md\"}}\n",
		"fragments/v.md": "fragment " + all + "\n\n\n",
		teamTFile:        soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	want := "s1|/sessions/s1|t|solo|" + f.root + "|local|" + f.root + "/sub"
	tests := []struct {
		name string
		got  any
		want string
	}{
		{"env", sub(t, m.Persona, "env")["ALL"], want},
		{"workdir", m.Persona["workdir"], f.root + "/sub"},
		{"Workdir", m.Workdir, f.root + "/sub"},
		{"prompt", m.Prompt, want + "\n\nfragment " + want + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestUnknownVariable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		files   map[string]string
		session string
		want    string
	}{
		{"text", nil, with("{env: {A: \"{{nope}}\"}}"), "unknown variable {{nope}}"},
		{
			"fragment",
			map[string]string{"fragments/f.md": "{{ also.nope }}\n"},
			with("{prompt: \"{{include \\\"project:fragments/f.md\\\"}}\"}"), "unknown variable {{also.nope}}",
		},
		{
			"workdir uses member.workdir", nil,
			with("{workdir: \"{{member.workdir}}/x\"}"), "unknown variable {{member.workdir}}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files)
			_, err := f.env.Team("", session(t, tt.session), vars())
			checkErr(t, err, "member lead: ")
			checkErr(t, err, tt.want)
			if !errors.Is(err, resolve.ErrUnknownVariable) {
				t.Error("err does not match ErrUnknownVariable")
			}
			if _, ok := errors.AsType[*resolve.UnknownVariableError](err); !ok {
				t.Error("err is not an *UnknownVariableError")
			}
		})
	}
}

func TestLiteralBracesKept(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, "", with("{prompt_mode: replace, prompt: \"{{ .Foo }} {{Bar}}\"}"))
	if got := member(t, team, lead).Prompt; got != "{{ .Foo }} {{Bar}}\n" {
		t.Errorf("Prompt = %q", got)
	}
}

func TestRender(t *testing.T) {
	t.Parallel()
	v := map[string]string{"a.b": "X", "c": "Y"}
	tests := []struct {
		name, in, want, err string
		vars                map[string]string
	}{
		{"empty", "", "", "", v},
		{"words", "no variables", "no variables", "", v},
		{"two", "{{a.b}}-{{ c }}", "X-Y", "", v},
		{"go template", "{{ .Foo }}", "{{ .Foo }}", "", v},
		{"upper case", "{{A}}", "{{A}}", "", v},
		{"unknown", "{{ d }}", "", "unknown variable {{d}}", v},
		{"nil vars", "{{x}}", "", "unknown variable {{x}}", nil},
		{"source hyphen", "{{source.x-y}}", "Z", "", map[string]string{"source.x-y": "Z"}},
		{"unknown source hyphen", "{{ source.a-b }}", "", "unknown variable {{source.a-b}}", v},
		{"text hyphen", "Use {{issue-number}} here.", "Use {{issue-number}} here.", "", v},
		{"dotted hyphen", "{{x-y.z}}", "{{x-y.z}}", "", map[string]string{"x-y.z": "Z"}},
		{"hyphen after dot", "{{a.b-c}}", "{{a.b-c}}", "", map[string]string{"a.b-c": "Z"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := resolve.Render(tt.in, tt.vars)
			checkErr(t, err, tt.err)
			if tt.err != "" && !errors.Is(err, resolve.ErrUnknownVariable) {
				t.Errorf("err = %v, want ErrUnknownVariable", err)
			}
			if got != tt.want {
				t.Errorf("Render = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnknownKeyInPersonaFile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		files   map[string]string
		session string
		want    string
	}{
		{"library", nil, "members:\n  bad: {persona: \"ext:personas/bad\"}\n", "ext:personas/bad.yaml"},
		{
			"project",
			map[string]string{"personas/odd.yaml": "extends: " + claudeRef + "\nshade: blue\n"},
			"members:\n  odd: {persona: odd}\n", "project:personas/odd.yaml",
		},
		{
			"patch",
			map[string]string{patchFile: "patches: core:personas/base\nshade: blue\n"},
			"", patchRef,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files)
			_, err := f.env.Team("", session(t, tt.session), vars())
			checkErr(t, err, tt.want)
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
		})
	}
}

func TestUnknownTool(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name, allow, err string
	}{
		{"misspelled", "[Bsh]", "member lead: unknown tool Bsh"},
		{"pattern", "[\"Bash(git:*)\", \"Read(./src/**)\"]", ""},
		{"bad pattern", "[\"Bsh(git:*)\"]", "unknown tool Bsh(git:*)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, with("{tools: {allow: "+tt.allow+"}}")), vars())
			checkErr(t, err, tt.err)
			if tt.err != "" && !errors.Is(err, resolve.ErrUnknownTool) {
				t.Error("err does not match ErrUnknownTool")
			}
		})
	}
}

func TestCheckTools(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		rules   []string
		servers []string
		err     string
	}{
		{"none", nil, nil, ""},
		{"known", []string{toolRead, "Bash(git:*)", toolAgent}, nil, ""},
		{"unknown", []string{toolRead, "Bsh"}, nil, "unknown tool Bsh"},
		{"mcp undeclared", []string{"mcp__x__y"}, nil, "tool mcp__x__y: MCP server x is not declared"},
		{"mcp declared", []string{"mcp__x__y", "mcp__x__z(a)"}, []string{"x"}, ""},
		{"mcp malformed", []string{"mcp__x"}, []string{"x"}, "unknown tool mcp__x"},
		{"empty", []string{""}, nil, "unknown tool "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := resolve.CheckTools(tt.rules, tt.servers)
			checkErr(t, err, tt.err)
			if tt.err == "" {
				return
			}
			if _, ok := errors.AsType[*resolve.ToolError](err); !ok || !errors.Is(err, resolve.ErrUnknownTool) {
				t.Error("err is not a *ToolError that matches ErrUnknownTool")
			}
		})
	}
}

func TestKnownTools(t *testing.T) {
	t.Parallel()
	got := resolve.KnownTools()
	brief := []string{
		toolAgent, "Bash", "Edit", "Glob", "Grep", "NotebookEdit", toolRead,
		"Skill", "TodoWrite", "WebFetch", "WebSearch", "Write",
		"McpTaskCheck", "PushNotification", "RemoteTrigger",
	}
	for _, want := range brief {
		if !slices.Contains(got, want) {
			t.Errorf("KnownTools lacks %s", want)
		}
	}
	if !slices.IsSorted(got) {
		t.Errorf("KnownTools is not sorted: %v", got)
	}
	got[0] = changed
	if resolve.KnownTools()[0] == changed {
		t.Error("KnownTools returns shared data")
	}
}

func TestMCPToolNeedsDeclaredServer(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name, with, err string
		servers         map[string]resolve.MCPServer
	}{
		{"undeclared", "{tools: {allow: [mcp__x__y]}}", "MCP server x is not declared", nil},
		{
			"declared", "{tools: {allow: [mcp__x__y]}, capabilities: [review], " + noCodegraph + "}", "",
			map[string]resolve.MCPServer{"x": {Command: "x"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := f.env.Team("", session(t, with(tt.with)), vars())
			checkErr(t, err, tt.err)
			if err != nil {
				return
			}
			if got := member(t, team, lead).MCPServers; !reflect.DeepEqual(got, tt.servers) {
				t.Errorf("MCPServers = %v, want %v", got, tt.servers)
			}
		})
	}
}

func TestCapabilityWithoutClaudeMapping(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	_, err := f.env.Team("", session(t, with("{capabilities: [nomap]}")), vars())
	checkErr(t, err, "member lead: capability nomap has no mapping for provider claude")
	if !errors.Is(err, resolve.ErrNoMapping) {
		t.Error("err does not match ErrNoMapping")
	}
	me, ok := errors.AsType[*resolve.MappingError](err)
	if !ok || me.Capability != "nomap" || me.Provider != "claude" {
		t.Errorf("MappingError = %+v", me)
	}
}

func TestCapabilityLookupOrder(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"capabilities/shared.yaml":   "claude: {plugins: [plugins/shared]}\n",
		"plugins/shared/plugin.json": "{}\n",
	})
	ext := extDir(t)
	tests := []struct {
		name, caps, err string
		plugins         []resolve.Plugin
	}{
		{"project wins", "[shared]", "", []resolve.Plugin{{libProject, "plugins/shared", f.dir + "/plugins/shared"}}},
		{"qualified", "[\"ext:shared\"]", "", []resolve.Plugin{{libExt, "plugins/shared", ext + "/plugins/shared"}}},
		{"extension", "[review]", "", []resolve.Plugin{{libExt, "plugins/review", ext + "/plugins/review"}}},
		{"repeated", "[review, review]", "", []resolve.Plugin{{libExt, "plugins/review", ext + "/plugins/review"}}},
		{"missing", "[absent]", "capability absent not found", nil},
		{"bad name", "[\"../x\"]", "capability ../x", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := f.env.Team("", session(t, with("{capabilities: "+tt.caps+"}")), vars())
			checkErr(t, err, tt.err)
			if err != nil {
				return
			}
			// The plugins of the core tools come after those of the persona.
			want := slices.Clone(tt.plugins)
			for _, name := range []string{"plain-english", "tokeneconomizer"} {
				want = append(want, resolve.Plugin{Library: "source", Path: name, Abs: f.env.Sources[name]})
			}
			if got := member(t, team, lead).Plugins; !reflect.DeepEqual(got, want) {
				t.Errorf("Plugins = %v, want %v", got, want)
			}
		})
	}
}

func TestMissingPermissionModeAfterMerge(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name, session string
	}{
		{"persona without mode", "members:\n  odd: {persona: \"ext:personas/nomode\"}\n"},
		{"mode removed", with("{permission_mode: null}")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, tt.session), vars())
			checkErr(t, err, "permission_mode")
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
		})
	}
}

func TestPromptSourcesTwoMembersOnePersona(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  one: {persona: core:personas/lead}\n  two: {persona: core:personas/lead}\n",
	})
	team := build(t, f, teamT, "")
	want := []string{
		libCore + ":" + basePersona, libCore + ":" + claudePersona,
		libCore + ":personas/lead.yaml", libProject + ":" + teamTFile,
		libCore + ":" + rulesFragment, libCore + ":" + searchFragment,
		libCore + ":capabilities/plain-english.yaml", libCore + ":capabilities/tokeneconomizer.yaml",
		libCore + ":capabilities/codegraph.yaml", // the core tools
	}
	for _, name := range []string{"one", "two"} {
		var got []string
		for _, s := range member(t, team, name).Sources {
			got = append(got, s.Library+":"+s.Path)
		}
		if !slices.Equal(got, want) {
			t.Errorf("member %s: sources =\n%v\nwant\n%v", name, got, want)
		}
	}
}

func TestPromptCRLFLayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\nprompt: \"A\\r\\n\"\n",
		teamTFile:   "name: t\nmembers:\n  solo: {persona: x, with: {prompt: \"B\\r\\n\"}}\n",
	})
	if got, want := member(t, build(t, f, teamT, ""), "solo").Prompt, "A\n\nB\n"; got != want {
		t.Errorf("Prompt = %q, want %q", got, want)
	}
}

// TestBasePersonaProviderNeutral pins ADR 0008: the core base persona sets
// no provider key, so a persona that extends it without a provider fails.
func TestBasePersonaProviderNeutral(t *testing.T) {
	t.Parallel()
	t.Run("keys", func(t *testing.T) {
		t.Parallel()
		raw, err := fs.ReadFile(corelib.FS, basePersona)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		err = yaml.Unmarshal(raw, &doc)
		if err != nil {
			t.Fatal(err)
		}
		keys := slices.Sorted(maps.Keys(doc))
		if want := []string{"capabilities", "herdr", "prompt", "workdir"}; !slices.Equal(keys, want) {
			t.Errorf("base keys = %v, want %v", keys, want)
		}
	})
	for _, tt := range []struct{ name, persona, want string }{
		{
			"extends base alone", "extends: core:personas/base\n",
			"missing properties 'provider', 'permission_mode', 'model'",
		},
		{
			"extends base with model and mode",
			"extends: core:personas/base\npermission_mode: manual\nmodel: {name: sonnet, effort: medium}\n",
			"missing property 'provider'",
		},
		{"provider null", "extends: " + claudeRef + "\nprovider: null\n", "missing property 'provider'"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{soloPersona: tt.persona})
			_, err := f.env.Team("", session(t, "members:\n  solo: {persona: x}\n"), vars())
			checkErr(t, err, tt.want)
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
		})
	}
}
