// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
)

// Names that the core tool tests repeat.
const (
	coreTeam  = "project:teams/t"
	capPlain  = "core:plain"
	capFacts  = "core:facts"
	capGraph  = "core:graph"
	capOwn    = "x"
	envPrune  = "FACTS_PRUNE"
	toolsOff  = "core_tools: {graph: false}\n"
	coreFiles = "testdata/core"
	offFile   = "personas/off.yaml"
	capXFile  = "capabilities/x.yaml"
	valOff    = "off"
	factsFile = "capabilities/facts.yaml"
)

// coreFixture is a project whose core library is the test core library in
// testdata/core, which lists the core tools plain, facts and graph.
func coreFixture(t *testing.T, files map[string]string) fixture {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, project.DirName)
	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]string{
		capXFile: "env: {OWN: \"1\"}\n",
		patchFile: "extends: core:personas/base\ncapabilities: [x]\n" +
			"env: {FACTS_PRUNE: \"on\", OWN: \"2\"}\n",
		teamTFile: "name: t\nmembers:\n  lead: {persona: p}\n",
	}
	maps.Copy(all, files)
	for name, content := range all {
		writeFile(t, filepath.Join(dir, name), content)
	}
	core, err := library.Load(coreFiles)
	if err != nil {
		t.Fatal(err)
	}
	set, err := library.NewSet(core, &library.Library{Name: libProject, Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	p := &project.Project{Root: root, Dir: dir}
	env := resolve.NewEnv(p, &project.Lock{}, set)
	env.DataDir = tempDataDir(t)
	return fixture{env: env, root: root, dir: dir}
}

// coreToolCase is a team build and the capabilities that member lead gets.
type coreToolCase struct {
	name    string
	files   map[string]string
	session string
	want    []string
}

// coreToolCases are the cases of TestCoreToolsAlwaysOn.
func coreToolCases() []coreToolCase {
	all := []string{capOwn, capPlain, capFacts, capGraph}
	return []coreToolCase{
		{name: "after the persona capabilities", want: all},
		{
			name:    "a with: list keeps them",
			session: "members:\n  lead:\n    with: {capabilities: [x]}\n",
			want:    all,
		},
		{
			name:  "a patch turns one off",
			files: map[string]string{offFile: "patches: core:personas/base\n" + toolsOff},
			want:  []string{capOwn, capPlain, capFacts},
		},
		{
			name:    "a persona that names a core tool gets it once",
			session: "members:\n  lead:\n    with: {capabilities: [x, \"core:facts\"]}\n",
			want:    []string{capOwn, capFacts, capPlain, capGraph},
		},
		{
			name:    "a bare name of a core tool file gets it once, as a core tool",
			session: "members:\n  lead:\n    with: {capabilities: [facts, x]}\n",
			want:    []string{capFacts, capOwn, capPlain, capGraph},
		},
		{
			name:    "the opt-out removes a bare listing",
			session: "members:\n  lead:\n    with: {capabilities: [x, facts], core_tools: {facts: false}}\n",
			want:    []string{capOwn, capPlain, capGraph},
		},
		{
			name:    "the opt-out removes a qualified listing",
			session: "members:\n  lead:\n    with: {capabilities: [\"core:facts\"], core_tools: {facts: false}}\n",
			want:    []string{capPlain, capGraph},
		},
		{
			name:    "a project capability with a core tool name is not the core tool",
			files:   map[string]string{factsFile: "env: {OTHER: \"1\"}\n"},
			session: "members:\n  lead:\n    with: {capabilities: [facts]}\n",
			want:    []string{"facts", capPlain, capFacts, capGraph},
		},
		{
			name:    "a session file turns one off",
			session: "members:\n  lead:\n    with: {" + "core_tools: {graph: false, facts: false}}\n",
			want:    []string{capOwn, capPlain},
		},
		{
			name:    "a later layer turns it on again",
			files:   map[string]string{offFile: "patches: core:personas/base\n" + toolsOff},
			session: "members:\n  lead:\n    with: {core_tools: {graph: true}}\n",
			want:    all,
		},
		{
			name:    "null removes the opt-out",
			files:   map[string]string{offFile: "patches: core:personas/base\n" + toolsOff},
			session: "members:\n  lead:\n    with: {core_tools: {graph: null}}\n",
			want:    all,
		},
	}
}

func TestCoreToolsAlwaysOn(t *testing.T) {
	t.Parallel()
	for _, tt := range coreToolCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := coreFixture(t, tt.files)
			team := build(t, f, coreTeam, tt.session)
			m := member(t, team, lead)
			if !slices.Equal(m.Capabilities, tt.want) {
				t.Errorf("Capabilities = %v, want %v", m.Capabilities, tt.want)
			}
			_, coreVar := m.CoreEnv[envPrune]
			if _, capVar := m.Env[envPrune]; capVar || coreVar != slices.Contains(tt.want, capFacts) {
				t.Errorf("Env = %v, CoreEnv = %v; want %s only from core:facts", m.Env, m.CoreEnv, envPrune)
			}
			_, hasGraph := m.MCPServers["graph"]
			if hasGraph != slices.Contains(tt.want, capGraph) {
				t.Errorf("MCPServers = %v, want graph: %v", m.MCPServers, !hasGraph)
			}
		})
	}
}

func TestCoreToolPluginAndServer(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, nil)
	m := member(t, build(t, f, coreTeam, ""), lead)
	abs, err := filepath.Abs(filepath.Join(coreFiles, "plugins", "plain"))
	if err != nil {
		t.Fatal(err)
	}
	want := []resolve.Plugin{{Library: libCore, Path: "plugins/plain", Abs: abs}}
	if !reflect.DeepEqual(m.Plugins, want) {
		t.Errorf("Plugins = %+v, want %+v", m.Plugins, want)
	}
	graph := resolve.MCPServer{Command: srvGraph, Args: []string{argServe}, AlwaysLoad: true}
	if !reflect.DeepEqual(m.MCPServers, map[string]resolve.MCPServer{"graph": graph}) {
		t.Errorf("MCPServers = %+v", m.MCPServers)
	}
	if !slices.Equal(m.Allow, []string{toolExplore}) {
		t.Errorf("Allow = %v", m.Allow)
	}
}

func TestCoreToolEnv(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, nil)
	m := member(t, build(t, f, coreTeam, ""), lead)
	state := filepath.Join(f.dir, "state", "t")
	wantCore := map[string]string{"FACTS_HOME": state + "/facts", envPrune: valOff}
	if !reflect.DeepEqual(m.CoreEnv, wantCore) {
		t.Errorf("CoreEnv = %v, want %v", m.CoreEnv, wantCore)
	}
	if !reflect.DeepEqual(m.Env, map[string]string{"OWN": "1"}) {
		t.Errorf("Env = %v, want only the variable of capability x", m.Env)
	}
	if got := sub(t, m.Persona, "env")[envPrune]; got != "on" {
		t.Errorf("persona env %s = %v, want the persona value on", envPrune, got)
	}
}

func TestBareCoreToolEnvWins(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, nil)
	m := member(t, build(t, f, coreTeam, "members:\n  lead:\n    with: {capabilities: [facts]}\n"), lead)
	if m.CoreEnv[envPrune] != valOff {
		t.Errorf("CoreEnv = %v, want %s=%s", m.CoreEnv, envPrune, valOff)
	}
	if _, ok := m.Env[envPrune]; ok {
		t.Errorf("Env = %v, want no core tool variable", m.Env)
	}
	facts := slices.DeleteFunc(slices.Clone(m.Sources), func(s resolve.Source) bool { return s.Path != factsFile })
	if n := len(facts); n != 1 {
		t.Errorf("the core file facts.yaml is a source %d times, want 1", n)
	}
}

func TestCoreToolEnvConflict(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{capXFile: "env: {FACTS_PRUNE: \"on\"}\n"})
	_, err := f.env.Team(coreTeam, "", vars())
	checkErr(t, err, "member lead: capabilities x and core:facts set env FACTS_PRUNE differently")
	if !errors.Is(err, resolve.ErrConflict) {
		t.Error("err does not match ErrConflict")
	}
}

func TestCoreToolSameEnvValue(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{capXFile: "env: {FACTS_PRUNE: \"off\"}\n"})
	m := member(t, build(t, f, coreTeam, ""), lead)
	if m.CoreEnv[envPrune] != valOff || len(m.Env) != 0 {
		t.Errorf("Env = %v, CoreEnv = %v; want the shared variable in CoreEnv only", m.Env, m.CoreEnv)
	}
}

func TestUnknownCoreTool(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, nil)
	_, err := f.env.Team(coreTeam, session(t, "members:\n  lead:\n    with: {core_tools: {nope: false}}\n"), vars())
	checkErr(t, err, "member lead: unknown core tool nope")
	if !errors.Is(err, resolve.ErrUnknownCoreTool) {
		t.Error("err does not match ErrUnknownCoreTool")
	}
	ue, ok := errors.AsType[*resolve.UnknownCoreToolError](err)
	if !ok || ue.Name != "nope" || ue.Error() != "unknown core tool nope" {
		t.Errorf("UnknownCoreToolError = %+v", ue)
	}
}

func TestCoreToolsBadValue(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, nil)
	_, err := f.env.Team(coreTeam, session(t, "members:\n  lead:\n    with: {core_tools: {graph: off}}\n"), vars())
	checkErr(t, err, "core_tools")
}

func TestTeamStateDir(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{
		patchFile: "extends: core:personas/base\nprompt: \"State: {{team.state_dir}}\"\n",
	})
	m := member(t, build(t, f, coreTeam, ""), lead)
	want := "State: " + filepath.Join(f.root, project.DirName, "state", "t") + "\n"
	if personaPrompt(t, m) != want {
		t.Errorf("Prompt = %q, want %q", personaPrompt(t, m), want)
	}
}

func TestPlaceholderVars(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{
		patchFile: "extends: core:personas/base\n" +
			"prompt: \"{{session.id}} in {{ session.dir }}\"\nworkdir: \"{{session.dir}}/w\"\n",
	})
	team, err := f.env.Team(coreTeam, "", resolve.PlaceholderVars())
	if err != nil {
		t.Fatal(err)
	}
	m := member(t, team, lead)
	if personaPrompt(t, m) != "{{session.id}} in {{session.dir}}\n" || m.Workdir != "{{session.dir}}/w" {
		t.Errorf("Prompt = %q, Workdir = %q; want the literal placeholders", personaPrompt(t, m), m.Workdir)
	}
}

// templatesDirPrompt is a persona patch that prints the folder of the task file
// templates.
const templatesDirPrompt = "extends: core:personas/base\nprompt: \"Templates: {{team.task_templates_dir}}\"\n"

// TestTeamTaskTemplatesDir checks A3: {{team.task_templates_dir}} is the
// folder task-templates of the machine of the team in the session folder, the
// same for each member of the team. The schema allows only the machine local.
func TestTeamTaskTemplatesDir(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{
		patchFile: templatesDirPrompt,
		teamTFile: "name: t\nmembers:\n  lead: {persona: p}\n  second: {persona: p}\n",
	})
	team := build(t, f, coreTeam, "")
	const wantMembers = 2
	if len(team.Members) != wantMembers {
		t.Fatalf("%d members, want %d", len(team.Members), wantMembers)
	}
	const want = "Templates: /sessions/s1/machines/local/task-templates\n"
	for _, m := range team.Members {
		if got := personaPrompt(t, m); got != want {
			t.Errorf("member %s: prompt %q, want %q", m.Name, got, want)
		}
	}
}

// TestExplainTaskTemplatesDirPlaceholder checks A3 and C24: with the
// placeholder variables of explain and validate, the folder is shown as
// {{session.dir}}/machines/<machine>/task-templates.
func TestExplainTaskTemplatesDirPlaceholder(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{patchFile: templatesDirPrompt})
	team, err := f.env.Team(coreTeam, "", resolve.PlaceholderVars())
	if err != nil {
		t.Fatal(err)
	}
	const want = "Templates: {{session.dir}}/machines/local/task-templates\n"
	if got := personaPrompt(t, member(t, team, lead)); got != want {
		t.Errorf("prompt = %q, want %q", got, want)
	}
}

func TestCoreToolWithoutFile(t *testing.T) {
	t.Parallel()
	core := t.TempDir()
	writeFile(t, filepath.Join(core, "library.yaml"), "name: core\nschema: 1\ncore_tools: [missing]\n")
	writeFile(t, filepath.Join(core, "personas", "base.yaml"),
		"provider: claude\nmodel: {name: sonnet, effort: medium}\npermission_mode: manual\n")
	lib, err := library.Load(core)
	if err != nil {
		t.Fatal(err)
	}
	f := coreFixture(t, nil)
	set, err := library.NewSet(lib, &library.Library{Name: libProject, Root: f.dir})
	if err != nil {
		t.Fatal(err)
	}
	env := resolve.NewEnv(f.env.Project, f.env.Lock, set)
	_, err = env.Team(coreTeam, session(t, "members:\n  lead:\n    with: {capabilities: []}\n"), vars())
	checkErr(t, err, "member lead: capability core:missing not found")
}
