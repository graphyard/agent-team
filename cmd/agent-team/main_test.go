// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	corelib "github.com/graphyard/agent-team/library"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/testutil"
	"github.com/graphyard/agent-team/internal/version"
)

const (
	idFlag     = "--id"
	memberFlag = "--member"
	leadMember = "lead"
	testerName = "tester"
	teamFlag   = "--team"
	usageHead  = "usage: agent-team"
	bogus      = "bogus"
	bogusFlag  = "--" + bogus
	extra      = "extra"
	noLock     = "no agent-team.lock; run agent-team lock"
	devTeam    = "project:teams/dev"
)

const (
	dirPerm  = 0o750
	filePerm = 0o600
)

const extLibrary = "name: ext\nschema: 1\nversion: 1.0.0\n"

const extPersona = "extends: core:personas/claude\nprompt: \"\"\nmodel: {name: sonnet, effort: medium}\n"

const projectTeam = "name: dev\nmembers:\n  tester: {persona: ext:personas/tester}\n"

// fixture is a project with one extension library in a git repository.
type fixture struct {
	root, cache, url string
	core             fs.FS // core is the core library; nil is the embedded one.
}

// newFixture creates a project that locks the library ext at ref.
func newFixture(t *testing.T, ref string) fixture {
	t.Helper()
	src := t.TempDir()
	write(t, filepath.Join(src, libraryFile), extLibrary)
	write(t, filepath.Join(src, "personas", "tester.yaml"), extPersona)
	url, _ := testutil.GitRepo(t, src)
	if ref != "main" {
		testutil.Tag(t, url, ref)
	}
	root := t.TempDir()
	write(t, filepath.Join(root, project.DirName, "project.yaml"),
		"libraries:\n  - {name: ext, git: \""+url+"\", ref: "+ref+"}\n")
	write(t, filepath.Join(root, project.DirName, "teams", "dev.yaml"), projectTeam)
	return fixture{root: root, cache: t.TempDir(), url: url, core: testutil.FixtureCore(t)}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), dirPerm)
	if err == nil {
		err = os.WriteFile(path, []byte(content), filePerm)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// result is the outcome of a command.
type result struct {
	code           int
	stdout, stderr string
}

// exec runs args in the fixture.
func (f fixture) exec(args ...string) result {
	return f.execCtx(context.Background(), args...)
}

func (f fixture) execCtx(ctx context.Context, args ...string) result {
	var out, errb bytes.Buffer
	code := run(ctx, args, &out, &errb, environment{dir: f.root, cacheDir: f.cache, core: f.core})
	return result{code, out.String(), errb.String()}
}

// mustOK runs args and fails t unless the command succeeds and stderr has only the
// next command, if it has one.
func (f fixture) mustOK(t *testing.T, args ...string) string {
	t.Helper()
	r := f.exec(args...)
	if r.code != 0 || r.stderr != nextLine(r.stdout, args...) {
		t.Fatalf("%v: code=%d stderr=%q", args, r.code, r.stderr)
	}
	return r.stdout
}

func TestUsage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"version with argument", []string{nameVersion, extra}, []string{`unexpected argument "extra"`, usageHead}},
		{"lock with argument", []string{nameLock, extra}, []string{nameLock}},
		{"fetch with argument", []string{nameFetch, extra}, []string{nameFetch}},
		{"validate with argument", []string{nameValidate, extra}, []string{nameValidate}},
		{"build with argument", []string{nameBuild, extra}, []string{nameBuild}},
		{"unknown flag", []string{nameBuild, bogusFlag}, []string{bogus, "build [--team T]"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var out, errb bytes.Buffer
			code := run(context.Background(), tt.args, &out, &errb, environment{})
			if code != 2 || out.Len() != 0 {
				t.Fatalf("code=%d stdout=%q", code, out.String())
			}
			for _, w := range tt.want {
				if !strings.Contains(errb.String(), w) {
					t.Errorf("stderr %q lacks %q", errb.String(), w)
				}
			}
		})
	}
}

func TestRunVersion(t *testing.T) {
	t.Parallel()
	var out, errb bytes.Buffer
	code := run(context.Background(), []string{nameVersion}, &out, &errb, environment{})
	if code != 0 || strings.TrimSpace(out.String()) != version.Version || errb.Len() != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errb.String())
	}
}

func TestCLIErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"build without lock", []string{nameBuild}, noLock},
		{"validate without lock", []string{nameValidate}, noLock},
		{"update without lock", []string{nameUpdate}, noLock},
		{"fetch without lock", []string{nameFetch}, noLock},
		{"explain without lock", []string{nameExplain, memberFlag, leadMember}, noLock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			r := f.exec(tt.args...)
			if r.code != 1 || r.stdout != "" || r.stderr != "agent-team: "+tt.want+"\n" {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestCLILockedErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown team", []string{nameValidate, teamFlag, "project:teams/nope"}, "nope"},
		{"unknown member", []string{nameExplain, teamFlag, devTeam, memberFlag, "ghost"}, "ghost"},
		{"unknown library", []string{nameUpdate, "nolib"}, "nolib"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			f.mustOK(t, nameLock)
			r := f.exec(tt.args...)
			if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, tt.want) {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestCLIOutsideProject(t *testing.T) {
	t.Parallel()
	for _, c := range []string{nameLock, nameUpdate, nameFetch, nameValidate, nameBuild} {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			var out, errb bytes.Buffer
			dir := t.TempDir()
			code := run(context.Background(), []string{c}, &out, &errb, environment{dir: dir, cacheDir: t.TempDir()})
			want := "agent-team: no .agent-team/project.yaml found from " + dir +
				": go to your project, or run agent-team init in the root of your git repository\n"
			if code != 1 || out.Len() != 0 || errb.String() != want {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errb.String())
			}
		})
	}
}

func TestCLILockThenBuild(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	_, err := os.Stat(filepath.Join(f.root, project.DirName, "agent-team.lock"))
	if err != nil {
		t.Fatal(err)
	}
	out := f.mustOK(t, nameBuild, teamFlag, devTeam)
	dir := strings.TrimSpace(out)
	_, err = os.Stat(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestCLIBuildID(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	out := f.mustOK(t, nameBuild, idFlag, "mine")
	want := filepath.Join(f.root, project.DirName, "sessions", "mine") + "\n"
	if out != want {
		t.Fatalf("stdout %q, want %q", out, want)
	}
}

func TestCLIBuildSessionFile(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	write(t, filepath.Join(f.root, "s.yaml"), "schema: 1\n")
	f.mustOK(t, nameBuild, idFlag, "sf", "--session-file", "s.yaml")
}

func TestCLIBuildCanceledCleansUp(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := f.execCtx(ctx, nameBuild, idFlag, "x")
	if r.code != 1 || r.stdout != "" || r.stderr == "" {
		t.Fatalf("%+v", r)
	}
	entries, err := os.ReadDir(filepath.Join(f.root, project.DirName, "sessions"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("left %v", entries)
	}
}

func TestCLIValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"default team", []string{nameValidate}, "ok core:teams/default\n"},
		{"project team", []string{nameValidate, teamFlag, devTeam}, "ok project:teams/dev\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			f.mustOK(t, nameLock)
			if out := f.mustOK(t, tt.args...); out != tt.want {
				t.Fatalf("stdout %q, want %q", out, tt.want)
			}
		})
	}
}

// TestCLIValidateReservedEnv checks that validate refuses a persona and a
// capability that set a variable of agent-team.
func TestCLIValidateReservedEnv(t *testing.T) {
	t.Parallel()
	const env = "env: {AGENT_TEAM_USER_CLAUDE_DIR: /x}"
	tests := []struct{ name, with, by string }{
		{"persona", env, "the persona"},
		{"capability", "capabilities: [own]", "capability own"},
	}
	compared := testutil.CountCases(t, 2)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := lockedFixture(t)
			write(t, filepath.Join(f.root, project.DirName, "capabilities", "own.yaml"), env+"\n")
			write(t, filepath.Join(f.root, project.DirName, "teams", "dev.yaml"),
				"name: dev\nmembers:\n  tester: {persona: ext:personas/tester, with: {"+tt.with+"}}\n")
			r := f.exec(nameValidate, teamFlag, devTeam)
			want := "member tester: " + tt.by + ": env AGENT_TEAM_USER_CLAUDE_DIR is reserved"
			if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, want) {
				t.Fatalf("%+v, want exit 1, no stdout and stderr with %q", r, want)
			}
		})
	}
}

// TestCLITaskTemplatesChecked checks A2 and A29: validate, build and task
// check load the task file templates in effect, so a template that lacks a
// core field, a new brief template with no header and a bad file name fail each
// command.
func TestCLITaskTemplatesChecked(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, file, body, want string
	}{
		{
			"lacks a core field", "report.md", "# Report\n\nVERDICT: done\n",
			"lacks the field SUMMARY of core:task-templates/report.md",
		},
		{
			"new brief with no header", "release-brief.md", "# Release\n\nRELEASE: x\n",
			"template release-brief: project:task-templates/release-brief.md lacks the field TEMPLATE " +
				"of core:task-templates/change-brief.md",
		},
		{"bad file name", "Notes.md", "x\n", "project:task-templates/Notes.md"},
	}
	compared := testutil.CountCases(t, 9)
	commands := [][]string{{nameValidate}, {nameBuild}, {taskCmd, checkCmd, "."}}
	for _, tt := range tests {
		for _, args := range commands {
			command := args[0]
			t.Run(tt.name+" "+command, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := lockedFixture(t)
				write(t, filepath.Join(f.root, project.DirName, "task-templates", tt.file), tt.body)
				r := f.exec(args...)
				if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, tt.want) {
					t.Fatalf("%s: %+v, want exit 1, no stdout and stderr with %q", command, r, tt.want)
				}
				_, err := os.Stat(filepath.Join(f.root, project.DirName, "sessions"))
				if command == nameBuild && !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("build made the sessions folder: %v", err)
				}
			})
		}
	}
}

// TestRoleNeedFailsCommands checks that each command that resolves a team
// refuses a role whose need no member meets, a protocol whose files do not
// merge, and a protocol file with a wrong name.
func TestRoleNeedFailsCommands(t *testing.T) {
	t.Parallel()
	const (
		roleTeam = "name: dev\nmembers:\n  tester: {persona: ext:personas/tester, " +
			"with: {prompt: \"{{include \\\"project:protocols/x.md#tester\\\"}}\"}}\n"
		needsQA = "---\nroles: {tester: {needs: [qa]}, qa: {}}\n---\n## tester\nT\n## qa\nQ\n"
	)
	tests := []struct {
		name, protocol, extra, want string // extra is a second file in protocols
	}{
		{
			"need", needsQA, "", "member tester: protocol x: role tester needs a member with the role qa, " +
				"and the team has none; the need is in project:protocols/x.md",
		},
		{
			"merge", "---\nroles: {tester: {needs: [qa]}}\n---\n## tester\nT\n", "",
			"protocol x: role tester needs qa, which no file declares; the need is in project:protocols/x.md",
		},
		{"file name", needsQA, "Y.md", "project:protocols/Y.md: a protocol is a file <name>.md"},
	}
	compared := testutil.CountCases(t, 12)
	commands := [][]string{
		{nameValidate, teamFlag, devTeam},
		{nameBuild, teamFlag, devTeam},
		{nameExplain, teamFlag, devTeam, memberFlag, testerName},
		{nameUpdate},
	}
	for _, tt := range tests {
		for _, args := range commands {
			command := args[0]
			t.Run(tt.name+" "+command, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := lockedFixture(t)
				dir := filepath.Join(f.root, project.DirName)
				write(t, filepath.Join(dir, "teams", "dev.yaml"), roleTeam)
				write(t, filepath.Join(dir, "protocols", "x.md"), tt.protocol)
				if tt.extra != "" {
					write(t, filepath.Join(dir, "protocols", tt.extra), needsQA)
				}
				r := f.exec(args...)
				if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, tt.want) {
					t.Fatalf("%s: %+v, want exit 1, no stdout and stderr with %q", command, r, tt.want)
				}
			})
		}
	}
}

// templatesDirTeam is a team whose member prints the folder of the task file
// templates in its prompt.
const templatesDirTeam = "name: dev\nmembers:\n" +
	"  tester: {persona: ext:personas/tester, with: {prompt: \"Templates: {{team.task_templates_dir}}\"}}\n"

// TestValidateTaskTemplatesDirPlaceholder checks A3: validate accepts a team
// that uses {{team.task_templates_dir}}, explain shows the placeholder folder,
// and build gives the folder of the machine in the session.
func TestValidateTaskTemplatesDirPlaceholder(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	write(t, filepath.Join(f.root, project.DirName, "teams", "dev.yaml"), templatesDirTeam)
	f.mustOK(t, nameLock)
	if out := f.mustOK(t, nameValidate, teamFlag, devTeam); out != "ok project:teams/dev\n" {
		t.Errorf("validate printed %q", out)
	}
	out := f.mustOK(t, nameExplain, teamFlag, devTeam, memberFlag, "tester")
	if want := "Templates: {{session.dir}}/machines/local/task-templates"; !strings.Contains(out, want) {
		t.Errorf("explain output lacks %q:\n%s", want, out)
	}
	dir := strings.TrimSpace(f.mustOK(t, nameBuild, teamFlag, devTeam, idFlag, "tt"))
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json")) //nolint:gosec // a path in the test project
	if err != nil {
		t.Fatal(err)
	}
	want := "Templates: " + filepath.Join(dir, "machines", "local", "task-templates")
	if !strings.Contains(string(data), want) {
		t.Errorf("manifest lacks the filled value %q", want)
	}
}

func TestCLIExplain(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	out := f.mustOK(t, nameExplain, teamFlag, devTeam, memberFlag, "tester")
	persona, sources, ok := strings.Cut(out, "\n\nsources:\n")
	if !ok || !strings.Contains(persona, "permission_mode:") {
		t.Fatalf("stdout %q", out)
	}
	for _, w := range []string{"ext:personas/tester.yaml ", "core:personas/base.yaml "} {
		if !strings.Contains(sources, w) {
			t.Fatalf("sources %q lack %q", sources, w)
		}
	}
}

func TestCLIExplainEffective(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	dir := filepath.Join(f.root, project.DirName)
	write(t, filepath.Join(dir, "capabilities", "graph.yaml"),
		"mcp_servers:\n  graph: {command: graph, args: [serve]}\n"+
			"env: {GRAPH: \"1\"}\ntools: {allow: [mcp__graph__explore]}\n")
	write(t, filepath.Join(dir, "personas", "tester.yaml"), "patches: ext:personas/tester\ncapabilities: [graph]\n")
	f.mustOK(t, nameLock)
	out := f.mustOK(t, nameExplain, teamFlag, devTeam, memberFlag, "tester")
	_, rest, ok := strings.Cut(out, "\neffective:\n")
	if !ok {
		t.Fatalf("stdout %q has no effective section", out)
	}
	effective, _, ok := strings.Cut(rest, "\n\nsources:\n")
	if !ok {
		t.Fatalf("stdout %q", out)
	}
	for _, w := range []string{
		"- Glob\n", "- mcp__graph__explore\n", "GRAPH: \"1\"\n", "DISABLE_AUTOUPDATER: \"1\"\n",
		"graph:\n", "command: graph\n",
	} {
		if !strings.Contains(effective, w) {
			t.Errorf("effective section lacks %q:\n%s", w, effective)
		}
	}
}

// manifestRoles is the part of a manifest.json member with its roles.
type manifestRoles struct {
	Effective rolesOnly `json:"effective"`
}

// rolesOnly is the roles of an effective configuration.
type rolesOnly struct {
	ProtocolRoles []string `json:"protocol_roles"`
}

// TestExplainProtocolRoles checks that explain and manifest.json show the
// roles of each member, also an empty list.
func TestExplainProtocolRoles(t *testing.T) {
	t.Parallel()
	const (
		dev  = devTeam
		team = "name: dev\nmembers:\n  tester: {persona: ext:personas/tester, " +
			"with: {prompt: \"{{include \\\"project:protocols/x.md#tester\\\"}}\"}}\n" +
			"  other: {persona: ext:personas/tester, with: {prompt_mode: replace, prompt: bare}}\n"
	)
	f := newFixture(t, "v1")
	dir := filepath.Join(f.root, project.DirName)
	write(t, filepath.Join(dir, "teams", "dev.yaml"), team)
	write(t, filepath.Join(dir, "protocols", "x.md"), "---\nroles: {tester: {}}\n---\n## tester\nT\n")
	f.mustOK(t, nameLock)

	// The tester also takes the role member of the core protocol, in the work
	// folder text. The other member replaces its whole prompt, so it has none.
	cases := map[string][]string{testerName: {"brief-report#member", "x#tester"}, "other": {}}
	lists := map[string]string{
		testerName: "protocol_roles:\n        - brief-report#member\n        - x#tester\n",
		"other":    "protocol_roles: []\n",
	}
	compared := testutil.CountCases(t, 2)
	session := strings.TrimSpace(f.mustOK(t, nameBuild, teamFlag, dev))
	data, err := os.ReadFile(filepath.Join(session, "manifest.json")) //nolint:gosec // a file of the test session
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Members map[string]manifestRoles `json:"members"`
	}
	err = json.Unmarshal(data, &manifest)
	if err != nil {
		t.Fatal(err)
	}
	for member, want := range cases {
		compared()
		got := manifest.Members[member].Effective.ProtocolRoles
		if got == nil || !slices.Equal(got, want) {
			t.Errorf("manifest roles of %s: %q, want %q", member, got, want)
		}
		out := f.mustOK(t, nameExplain, teamFlag, dev, memberFlag, member)
		if !strings.Contains(out, lists[member]) {
			t.Errorf("explain of %s lacks %q:\n%s", member, lists[member], out)
		}
	}
}

func TestCLIExplainPlaceholders(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	dir := filepath.Join(f.root, project.DirName)
	write(t, filepath.Join(dir, "capabilities", "facts.yaml"),
		"env: {FACTS_HOME: \"{{session.dir}}/facts\", FACTS_STATE: \"{{team.state_dir}}/facts\"}\n")
	write(t, filepath.Join(dir, "personas", "tester.yaml"),
		"patches: ext:personas/tester\ncapabilities: [facts]\nenv: {SESSION: \"{{session.id}}\"}\n")
	f.mustOK(t, nameLock)
	out := f.mustOK(t, nameExplain, teamFlag, devTeam, memberFlag, "tester")
	for _, w := range []string{
		"FACTS_HOME: '{{session.dir}}/facts'\n", "SESSION: '{{session.id}}'\n",
		"FACTS_STATE: " + filepath.Join(dir, "state", "dev", "facts") + "\n",
		"- facts\n", "- core:codegraph\n", "always_load: true\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("explain output lacks %q:\n%s", w, out)
		}
	}
	f.mustOK(t, nameValidate, teamFlag, devTeam)
}

// TestCLIExplainMessageRules makes sure that explain shows the Edit rules
// of a member with recipients: the session folder as its placeholder, and
// the settings files of the project root and of the worktrees of the work
// root.
func TestCLIExplainMessageRules(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	out := f.mustOK(t, nameExplain, memberFlag, leadMember)
	for _, w := range []string{
		"- Edit(/{{session.dir}}/**)\n",
		"- Edit(/" + f.root + "/.claude/settings.json)\n",
		"- Edit(/" + f.root + "/.claude/settings.local.json)\n",
		"/*/worktrees/*/.claude/settings.json)\n",
		"/*/worktrees/*/.claude/settings.local.json)\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("explain output lacks %q:\n%s", w, out)
		}
	}
}

// TestCLIExplainOwnAddDirs makes sure that explain shows the add_dirs of a
// persona that sets its own list: the list replaces the work root of base.
func TestCLIExplainOwnAddDirs(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	// addDirs returns the add_dirs list of the persona section of explain.
	addDirs := func(out string) string {
		_, rest, _ := strings.Cut(out, "add_dirs:\n")
		list, _, _ := strings.Cut(rest, "\ncapabilities:")
		return list
	}
	workRoot := string(filepath.Separator) + filepath.Join("agent-team", "work") + string(filepath.Separator)
	out := f.mustOK(t, nameExplain, teamFlag, devTeam, memberFlag, "tester")
	if got := addDirs(out); !strings.Contains(got, workRoot) {
		t.Fatalf("add_dirs of base = %q, want the work root", got)
	}
	write(t, filepath.Join(f.root, project.DirName, "personas", "tester.yaml"),
		"patches: ext:personas/tester\nadd_dirs: [/x/extra]\n")
	out = f.mustOK(t, nameExplain, teamFlag, devTeam, memberFlag, "tester")
	if got := addDirs(out); got != "    - /x/extra" {
		t.Errorf("add_dirs = %q, want only /x/extra", got)
	}
}

func TestCLIExplainMappingError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	dir := filepath.Join(f.root, project.DirName)
	for _, n := range []string{"one", "two"} {
		write(t, filepath.Join(dir, "capabilities", n+".yaml"), "claude: {plugins: [plugins/"+n+"/p]}\n")
		write(t, filepath.Join(dir, "plugins", n, "p", "plugin.json"), "{}\n")
	}
	write(t, filepath.Join(dir, "personas", "tester.yaml"), "patches: ext:personas/tester\ncapabilities: [one, two]\n")
	f.mustOK(t, nameLock)
	r := f.exec(nameExplain, teamFlag, devTeam, memberFlag, "tester")
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "both named p") {
		t.Fatalf("%+v", r)
	}
}

func TestCLIFetchRestoresCache(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	p, err := project.Find(f.root)
	if err != nil {
		t.Fatal(err)
	}
	l, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := gitcache.Path(f.cache, l.Libraries[0].Git, l.Libraries[0].Commit)
	if err != nil {
		t.Fatal(err)
	}
	err = os.RemoveAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.mustOK(t, nameFetch)
	_, err = os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCLIBranchWarning(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
	}{
		{nameLock, []string{nameLock}},
		{nameUpdate, []string{nameUpdate}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "main")
			if tt.name == nameUpdate {
				f.mustOKIgnoringWarning(t, nameLock)
			}
			r := f.exec(tt.args...)
			if r.code != 0 || r.stdout != "" || !strings.Contains(r.stderr, "branch") {
				t.Fatalf("%+v", r)
			}
		})
	}
}

// mustOKIgnoringWarning runs args and fails t unless the command exits 0.
func (f fixture) mustOKIgnoringWarning(t *testing.T, args ...string) {
	t.Helper()
	r := f.exec(args...)
	if r.code != 0 {
		t.Fatalf("%v: code=%d stderr=%q", args, r.code, r.stderr)
	}
}

func TestCLIUpdateValidatesTeams(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "main")
	f.mustOKIgnoringWarning(t, nameLock)
	file := filepath.Join(f.root, project.DirName, "agent-team.lock")
	before, err := os.ReadFile(file) //nolint:gosec // a path in the test project
	if err != nil {
		t.Fatal(err)
	}
	const broken = "extends: core:personas/base\nmodel: [broken\n"
	testutil.Commit(t, f.url, map[string]string{"personas/tester.yaml": broken})
	r := f.exec(nameUpdate)
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "project:teams/dev: ") ||
		!strings.HasSuffix(r.stderr, "agent-team: lock file not changed\n") {
		t.Fatalf("%+v", r)
	}
	// A team that fails keeps the old lock file.
	after, err := os.ReadFile(file) //nolint:gosec // a path in the test project
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("lock file changed: %v\n%s", err, after)
	}
}

func TestCoreLibraryEmbedded(t *testing.T) {
	t.Parallel()
	files := []string{
		libraryFile,
		"personas/adversarial-reviewer.yaml", "personas/base.yaml", "personas/claude.yaml",
		"personas/developer.yaml", "personas/lead.yaml", "personas/reviewer.yaml",
		"teams/default.yaml",
		"capabilities/codegraph.yaml", "capabilities/plain-english.yaml", "capabilities/tokeneconomizer.yaml",
		"fragments/claude-coding.md", "fragments/codegraph.md", "fragments/design-quality.md",
		"fragments/git-workflow.md", "fragments/operating-rules.md", "fragments/review-rubric.md",
		"fragments/own-findings-first.md", "fragments/work-folder.md", "protocols/merge-verdict.md",
		"patches/tokeneconomizer/toolprune-off.patch",
	}
	for _, p := range files {
		t.Run(p, func(t *testing.T) {
			t.Parallel()
			_, err := fs.Stat(corelib.FS, p)
			if err != nil {
				t.Error(err)
			}
		})
	}
}

// failWriter fails each write.
type failWriter struct{}

var errWrite = errors.New("write failed")

func (failWriter) Write([]byte) (int, error) { return 0, errWrite }

// failSecond fails the second write, and keeps the other writes. It does not
// embed the buffer, whose WriteString would skip Write.
type failSecond struct {
	kept   bytes.Buffer
	writes int
}

func (w *failSecond) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == 2 {
		return 0, errWrite
	}
	n, _ := w.kept.Write(p) // A Buffer returns no error.
	return n, nil
}

func TestWriteFailureExitsOne(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	tests := []struct {
		name string
		args []string
	}{
		{"version", []string{nameVersion}},
		{"validate", []string{nameValidate}},
		{"build", []string{nameBuild, idFlag, "w"}},
		{nameExplain, []string{nameExplain, memberFlag, leadMember}},
		{"the members", []string{nameExplain}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var errb bytes.Buffer
			e := environment{dir: f.root, cacheDir: f.cache, core: f.core}
			code := run(context.Background(), tt.args, failWriter{}, &errb, e)
			// The exit must come from the failed write, not from a stale lock.
			if code != 1 || !strings.Contains(errb.String(), errWrite.Error()) ||
				strings.Contains(errb.String(), "library changed") {
				t.Fatalf("code=%d stderr=%q; want 1 and the write failure", code, errb.String())
			}
		})
	}
}

func TestUsageErrorMatches(t *testing.T) {
	t.Parallel()
	_, _, err := read([]string{nameFetch, extra})
	var ue *usageError
	if !errors.Is(err, errUnexpectedArg) || !errors.As(err, &ue) {
		t.Fatalf("err=%v", err)
	}
}

func TestCorruptLockFails(t *testing.T) {
	t.Parallel()
	for _, c := range []string{nameLock, nameUpdate, nameFetch, nameValidate} {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			write(t, filepath.Join(f.root, project.DirName, "agent-team.lock"), "{: not yaml")
			r := f.exec(c)
			if r.code != 1 || r.stdout != "" || r.stderr == "" {
				t.Fatalf("%+v", r)
			}
		})
	}
}

// TestZeroEnvironment checks that an environment without a folder and a
// cache reads the working folder and XDG_CACHE_HOME. It sets the fixture
// core, since the embedded core needs the network to lock its sources.
func TestZeroEnvironment(t *testing.T) {
	// Not parallel: t.Chdir and t.Setenv change the process; the zero environment reads both.
	f := newFixture(t, "v1")
	t.Chdir(f.root)
	t.Setenv("XDG_CACHE_HOME", f.cache)
	var out, errb bytes.Buffer
	for _, c := range []string{nameLock, nameValidate} {
		out.Reset()
		errb.Reset()
		code := run(context.Background(), []string{c}, &out, &errb, environment{core: f.core})
		if code != 0 || errb.Len() != 0 && c != nameLock {
			t.Fatalf("%s: code=%d stderr=%q", c, code, errb.String())
		}
	}
	if out.String() != "ok core:teams/default\n" {
		t.Fatalf("stdout %q", out.String())
	}
}

func TestFailureModes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, f fixture)
		args  []string
	}{
		{"lock of unreachable library", func(t *testing.T, f fixture) {
			t.Helper()
			write(t, filepath.Join(f.root, project.DirName, "project.yaml"),
				"libraries:\n  - {name: ext, git: \"file:///nonexistent/repo\", ref: v1}\n")
		}, []string{nameLock}},
		{"stale lock on validate", func(t *testing.T, f fixture) {
			t.Helper()
			write(t, filepath.Join(f.root, project.DirName, "project.yaml"),
				"libraries:\n  - {name: ext, git: \""+f.url+"\", ref: v2}\n")
		}, []string{nameValidate}},
		{"fetch of removed library", func(t *testing.T, f fixture) {
			t.Helper()
			err := os.RemoveAll(strings.TrimPrefix(f.url, "file://"))
			if err == nil {
				err = os.RemoveAll(filepath.Join(f.cache, "libs"))
			}
			if err != nil {
				t.Fatal(err)
			}
		}, []string{nameFetch}},
		{"update with stale project", func(t *testing.T, f fixture) {
			t.Helper()
			err := os.RemoveAll(strings.TrimPrefix(f.url, "file://"))
			if err != nil {
				t.Fatal(err)
			}
		}, []string{nameUpdate}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, "v1")
			if tt.name != "lock of unreachable library" {
				f.mustOK(t, nameLock)
			}
			tt.setup(t, f)
			r := f.exec(tt.args...)
			if r.code != 1 || r.stdout != "" || r.stderr == "" {
				t.Fatalf("%+v", r)
			}
		})
	}
}

// sourceFixture is a project whose core library is the one of
// [testutil.FixtureCore] with two more git sources: tool (track releases,
// tags v1.0.0 and v1.1.0, tested v1.0.0, with a patch that changes a.txt)
// and te (track branch, tested the first commit, HEAD one commit later).
type sourceFixture struct {
	fixture

	toolURL, teFirst, teHead string
}

const toolPatch = "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-a\n+b\n"

func newSourceFixture(t *testing.T) sourceFixture {
	t.Helper()
	f := sourceFixture{fixture: newFixture(t, "v1")}
	f.toolURL = testutil.GitSource(t, map[string]string{"a.txt": "a\n"}, "v1.0.0", "v1.1.0")
	teURL := testutil.GitSource(t, map[string]string{"b.txt": "b\n", "+head": ""}, "v1.0.0")
	f.teFirst, f.teHead = resolveRef(t, teURL, "v1.0.0"), resolveRef(t, teURL, "main")
	core, ok := f.core.(fstest.MapFS)
	if !ok {
		t.Fatal("fixture core is not a MapFS")
	}
	testutil.AddSources(t, core,
		"tool:\n  git: "+f.toolURL+"\n  tested: v1.0.0\n  patches: [tool.patch]\n"+
			"te:\n  git: "+teURL+"\n  track: branch\n  tested: "+f.teFirst+"\n")
	core["tool.patch"] = &fstest.MapFile{Data: []byte(toolPatch)}
	return f
}

func resolveRef(t *testing.T, url, ref string) string {
	t.Helper()
	c, _, err := gitcache.Resolve(t.Context(), url, ref)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

const teNote = "note: te has no releases: it stays at the locked commit until you run agent-team update\n"

func TestCLIUpdateSources(t *testing.T) {
	t.Parallel()
	f := newSourceFixture(t)
	r := f.exec(nameLock)
	if r.code != 0 || r.stdout != "" || r.stderr != teNote+nextBuild {
		t.Fatalf("lock: %+v", r)
	}
	r = f.exec(nameUpdate)
	want := "te " + f.teFirst[:7] + " → " + f.teHead[:7] + " (branch)\ntool v1.0.0 → v1.1.0\n"
	if r.code != 0 || r.stdout != want || r.stderr != teNote {
		t.Fatalf("update: %+v, want stdout %q", r, want)
	}
	p, err := project.Find(f.root)
	if err != nil {
		t.Fatal(err)
	}
	l, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	if tool, ok := l.Source("tool"); !ok || tool.Version != "v1.1.0" {
		t.Fatalf("lock file: %+v", l.Sources)
	}

	// fetch prepares each locked source again.
	err = os.RemoveAll(filepath.Join(f.cache, "sources"))
	if err != nil {
		t.Fatal(err)
	}
	f.mustOK(t, nameFetch)
	for _, n := range []string{"te", "tool"} {
		ents, err := os.ReadDir(filepath.Join(f.cache, "sources", n))
		if err != nil || len(ents) != 1 {
			t.Errorf("%s: %v, %v", n, ents, err)
		}
	}
}

func TestCLIUpdateFailsKeepsLock(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, f sourceFixture)
		want  string
	}{
		{"patch fails", func(t *testing.T, f sourceFixture) {
			t.Helper()
			testutil.Commit(t, "file://"+f.toolURL, map[string]string{"a.txt": "changed\n"})
			testutil.Tag(t, "file://"+f.toolURL, "v2.0.0")
		}, "agent-team: tool: patch tool.patch does not apply to v2.0.0; " +
			"pin the source in project.yaml to keep v1.0.0\n"},
		{"unreachable", func(t *testing.T, f sourceFixture) {
			t.Helper()
			err := os.RemoveAll(f.toolURL)
			if err != nil {
				t.Fatal(err)
			}
		}, "agent-team: tool: git ls-remote -- " + "URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newSourceFixture(t)
			f.exec(nameLock)
			file := filepath.Join(f.root, project.DirName, "agent-team.lock")
			before, err := os.ReadFile(file) //nolint:gosec // a path in the test project
			if err != nil {
				t.Fatal(err)
			}
			tt.setup(t, f)
			r := f.exec(nameUpdate, "tool")
			want := strings.Replace(tt.want, "URL", f.toolURL, 1)
			if r.code != 1 || r.stdout != "" || !strings.HasPrefix(r.stderr, want) {
				t.Fatalf("%+v, want stderr %q", r, want)
			}
			after, err := os.ReadFile(file) //nolint:gosec // a path in the test project
			if err != nil || !bytes.Equal(after, before) {
				t.Fatalf("lock file changed: %v\n%s", err, after)
			}
		})
	}
}

// After update moves a source, a changed declaration makes lock move it
// back to the tested version, and lock prints that move.
func TestCLILockPrintsMoveBack(t *testing.T) {
	t.Parallel()
	f := newSourceFixture(t)
	f.exec(nameLock)
	r := f.exec(nameUpdate, "tool")
	if r.code != 0 || r.stdout != "tool v1.0.0 → v1.1.0\n" {
		t.Fatalf("update: %+v", r)
	}
	core, ok := f.core.(fstest.MapFS)
	if !ok {
		t.Fatal("fixture core is not a MapFS")
	}
	core["tool.patch"] = &fstest.MapFile{Data: []byte(strings.Replace(toolPatch, "+b", "+c", 1))}
	r = f.exec(nameLock)
	if r.code != 0 || r.stdout != "tool v1.1.0 → v1.0.0 (tested version)\n" || r.stderr != teNote+nextBuild {
		t.Fatalf("lock: %+v", r)
	}
}

func TestCLILockSchema1AddsSources(t *testing.T) {
	t.Parallel()
	f := newSourceFixture(t)
	write(t, filepath.Join(f.root, project.DirName, "agent-team.lock"),
		"schema: 1\ncore: {version: 0.1.0, content_hash: old}\nlibraries: []\n")
	r := f.exec(nameLock)
	if r.code != 0 || r.stderr != teNote+nextBuild {
		t.Fatalf("lock: %+v", r)
	}
	f.mustOK(t, nameBuild, teamFlag, devTeam)
	p, err := project.Find(f.root)
	if err != nil {
		t.Fatal(err)
	}
	l, err := project.ReadLock(p)
	// The four sources of the fixture core, then tool and te.
	if err != nil || len(l.Sources) != 6 {
		t.Fatalf("lock: %+v, %v", l, err)
	}
	if _, ok := l.Source("superpowers"); !ok {
		t.Errorf("the lock has no source superpowers: %+v", l.Sources)
	}
}

func TestCLIUpdateWriteFailures(t *testing.T) {
	t.Parallel()
	t.Run("stdout", func(t *testing.T) {
		t.Parallel()
		f := newSourceFixture(t)
		f.exec(nameLock)
		var errb bytes.Buffer
		code := run(t.Context(), []string{nameUpdate}, failWriter{}, &errb,
			environment{dir: f.root, cacheDir: f.cache, core: f.core})
		if code != 1 {
			t.Fatalf("code=%d stderr=%q", code, errb.String())
		}
	})
	t.Run("lock file", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can write in a folder with mode 0500, so the lock file write does not fail")
		}
		f := newSourceFixture(t)
		f.exec(nameLock)
		dir := filepath.Join(f.root, project.DirName)
		// The folder can be read but not written, so that the lock file
		// cannot be replaced.
		err := os.Chmod(dir, 0o500) //nolint:gosec // a folder needs the x bit
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			err := os.Chmod(dir, dirPerm) //nolint:gosec // G302: a folder needs the x bit
			if err != nil {
				t.Error(err)
			}
		})
		r := f.exec(nameUpdate)
		if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "agent-team.lock") {
			t.Fatalf("%+v", r)
		}
	})
}

// newCoreSourceFixture returns a project without libraries on the fixture
// core of [testutil.SourceCore].
func newCoreSourceFixture(t *testing.T) fixture {
	t.Helper()
	return newCoreFixture(t, testutil.SourceCore(t, nil))
}

// newCoreFixture returns a project without libraries on the core library core.
func newCoreFixture(t *testing.T, core fs.FS) fixture {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, project.DirName, "project.yaml"), "libraries: []\n")
	return fixture{root: root, cache: t.TempDir(), core: core}
}

// relCommand is the command of the MCP server rel in cache, for the platform
// of the running program.
func relCommand(cache string) string {
	return filepath.Join(cache, "releases", "rel", "v1.0.0-"+runtime.GOOS+"-"+runtime.GOARCH, "bin", "rel")
}

func TestExplainSourceNotFetched(t *testing.T) {
	t.Parallel()
	f := newCoreSourceFixture(t)
	f.mustOK(t, nameLock)
	// A new, empty cache: explain and validate show the paths, and fetch and
	// prepare nothing.
	f.cache = t.TempDir()
	out := f.mustOK(t, nameExplain, memberFlag, leadMember)
	if !strings.Contains(out, "command: "+relCommand(f.cache)+"\n") {
		t.Errorf("explain output lacks the cache path %s:\n%s", relCommand(f.cache), out)
	}
	f.mustOK(t, nameValidate)
	testutil.CheckNoSources(t, f.cache)
}

func TestCLIBuildPreparesSources(t *testing.T) {
	t.Parallel()
	f := newCoreSourceFixture(t)
	f.mustOK(t, nameLock)
	f.cache = t.TempDir()
	dir := strings.TrimSpace(f.mustOK(t, nameBuild))
	for _, p := range []string{
		relCommand(f.cache),
		filepath.Join(dir, "machines", "local", "plugins", "source", "tool", "plugin.json"),
	} {
		_, err := os.Stat(p)
		if err != nil {
			t.Errorf("build did not write %s: %v", p, err)
		}
	}
}

func TestCLIBuildStaleSourceLock(t *testing.T) {
	t.Parallel()
	f := newCoreSourceFixture(t)
	f.mustOK(t, nameLock)
	// The core now declares tool at another URL.
	core, ok := f.core.(fstest.MapFS)
	if !ok {
		t.Fatal("fixture core is not a MapFS")
	}
	testutil.MoveSource(t, core, "tool", testutil.GitSource(t, map[string]string{"x": "x\n"}, "v1.0.0"))
	f.cache = t.TempDir()
	r := f.exec(nameBuild)
	if r.code != 1 || !strings.Contains(r.stderr, "Run agent-team lock") {
		t.Fatalf("%+v", r)
	}
	testutil.CheckNoSources(t, f.cache)
}
