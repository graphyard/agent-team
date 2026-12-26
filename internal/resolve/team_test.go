// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
	"github.com/graphyard/agent-team/internal/version"
)

// The names of the nil and zero cases of the tests of the Error methods.
const (
	caseNil  = "nil"
	caseZero = "zero"
)

func extDir(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("testdata", libExt))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func memberNames(team *resolve.Team) []string {
	out := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		out = append(out, m.Name)
	}
	return out
}

func TestSessionRemovesAndAddsMembers(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		files   map[string]string
		session string
		members []string
		check   func(t *testing.T, team *resolve.Team)
	}{
		{
			name:    "remove and add",
			session: "members:\n  reviewer: null\n  tester: {persona: \"ext:personas/tester\"}\n",
			members: []string{adversarial, developer, lead, "tester"},
			check: func(t *testing.T, team *resolve.Team) {
				t.Helper()
				got := personaPrompt(t, member(t, team, "tester"))
				if !strings.HasSuffix(got, "You test the work of default.\n") {
					t.Errorf("tester Prompt = %q", got)
				}
			},
		},
		{
			name: "null forgets earlier with layers",
			files: map[string]string{
				"teams/a.yaml": "patches: core:teams/default\nmembers:\n  reviewer:\n    with: {budget_usd: 2}\n",
				"teams/b.yaml": "patches: core:teams/default\nmembers:\n  reviewer: null\n",
			},
			session: "members:\n  reviewer: {persona: core:personas/reviewer}\n",
			members: []string{adversarial, developer, lead, reviewer},
			check: func(t *testing.T, team *resolve.Team) {
				t.Helper()
				if v, ok := member(t, team, reviewer).Persona["budget_usd"]; ok {
					t.Errorf("budget_usd = %v, want the with layer forgotten", v)
				}
			},
		},
		{
			name: "patches apply in file-name order",
			files: map[string]string{
				"teams/a.yaml": "patches: core:teams/default\nmembers:\n  reviewer: null\n",
				"teams/b.yaml": "patches: core:teams/default\nmembers:\n  reviewer: {persona: core:personas/lead}\n",
			},
			members: []string{adversarial, developer, lead, reviewer},
			check: func(t *testing.T, team *resolve.Team) {
				t.Helper()
				if got := member(t, team, reviewer).PersonaRef; got != "core:personas/lead" {
					t.Errorf("reviewer persona = %s", got)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files)
			team := build(t, f, "", tt.session)
			if got := memberNames(team); !reflect.DeepEqual(got, tt.members) {
				t.Fatalf("members = %v, want %v", got, tt.members)
			}
			tt.check(t, team)
		})
	}
}

func TestTeamErrors(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "none.yaml")
	tests := []struct {
		name, ref string
		files     map[string]string
		session   string // session file content
		file      string // session file path, instead of session
		want      string
	}{
		{name: "missing team", ref: "core:teams/none", want: `no team "core:teams/none". Teams: ` + defaultTeam},
		{
			name: "missing persona", session: "members:\n  x: {persona: \"core:personas/none\"}\n",
			want: "member x: core:personas/none not found",
		},
		{
			name: "member without persona", session: "members:\n  x: {with: {budget_usd: 1}}\n",
			want: "core:teams/default: /members/x",
		},
		{name: "bad session key", session: "shade: blue\n", want: "shade"},
		{name: "missing session file", file: missing, want: missing},
		{
			name:  "patch target missing",
			files: map[string]string{patchFile: "patches: core:personas/none\n"},
			want:  patchRef + ": patches: core:personas/none not found",
		},
		{
			name:  "team patch target missing",
			files: map[string]string{teamPatchFile: "patches: core:teams/none\n"},
			want:  "project:teams/p.yaml: patches: core:teams/none not found",
		},
		{
			name:  "persona patch targets a team",
			files: map[string]string{patchFile: "patches: core:teams/default\nbudget_usd: 1\n"},
			want:  patchRef + ": patches core:teams/default, which is not a persona",
		},
		{
			name:  "team patch targets a persona",
			files: map[string]string{teamPatchFile: "patches: core:personas/base\nherdr: null\n"},
			want:  "project:teams/p.yaml: patches core:personas/base, which is not a team",
		},
		{
			name: "patch file is not a team", ref: "project:teams/p",
			files: map[string]string{teamPatchFile: "patches: " + defaultTeam + "\n"},
			want:  `no team "project:teams/p". Teams: ` + defaultTeam,
		},
		{name: "bad include", session: with("{prompt: \"{{include \\\"./none.md\\\"}}\"}"), want: "./none.md"},
		{name: "bad yaml", files: map[string]string{patchFile: "patches: [\n"}, want: patchRef},
		{name: "bad ref", session: "members:\n  x: {persona: \"core:../x\"}\n", want: "core:../x"},
		{name: "bad team ref", ref: "core:/x", want: "core:/x"},
		{
			name: "bad extends", session: "members:\n  x: {persona: y}\n",
			files: map[string]string{"personas/y.yaml": "extends: \"core:\"\n"},
			want:  "project:personas/y.yaml",
		},
		{
			name: "bad patches", files: map[string]string{patchFile: "patches: \"core:\"\n"},
			want: patchRef,
		},
		{
			name: "new schema", ref: teamT,
			files: map[string]string{
				teamTFile: "schema: 99\nname: t\nmembers:\n  lead: {persona: core:personas/lead}\n",
			},
			want: "uses schema 99",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files)
			sf := tt.file
			if sf == "" {
				sf = session(t, tt.session)
			}
			_, err := f.env.Team(tt.ref, sf, vars())
			checkErr(t, err, tt.want)
		})
	}
}

func TestPatchKind(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, file, content string
		want                resolve.PatchKindError
	}{
		{
			"persona patch targets a team", patchFile, "patches: " + defaultTeam + "\n",
			resolve.PatchKindError{File: patchRef, Target: defaultTeam, Kind: "persona"},
		},
		{
			"team patch targets a persona", teamPatchFile, "patches: core:personas/base\n",
			resolve.PatchKindError{File: "project:teams/p.yaml", Target: "core:personas/base", Kind: "team"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{tt.file: tt.content})
			_, err := f.env.Team("", "", vars())
			if !errors.Is(err, resolve.ErrPatchKind) {
				t.Fatalf("err = %v, want ErrPatchKind", err)
			}
			pe, ok := errors.AsType[*resolve.PatchKindError](err)
			if !ok || *pe != tt.want {
				t.Errorf("PatchKindError = %+v, want %+v", pe, tt.want)
			}
		})
	}
}

func TestTeamPatch(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamPatchFile: "patches: core:teams/default\nherdr: {wait_timeout: 30}\n",
	})
	team := build(t, f, defaultTeam, "")
	want := map[string]any{"shell": []any{"/bin/bash"}, "wait_timeout": 30}
	if !reflect.DeepEqual(team.Herdr, want) {
		t.Errorf("Herdr = %v, want %v", team.Herdr, want)
	}
	if team.Machine != "local" || team.Name != "default" {
		t.Errorf("Machine, Name = %q, %q", team.Machine, team.Name)
	}
	paths := make([]string, 0, len(team.Sources))
	for _, s := range team.Sources {
		paths = append(paths, s.Library+":"+s.Path)
	}
	if !reflect.DeepEqual(paths, []string{"core:teams/default.yaml", "project:teams/p.yaml"}) {
		t.Errorf("team sources = %v", paths)
	}
}

func TestDefaultTeam(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{teamTFile: "name: t\nmembers:\n  solo: {persona: \"ext:personas/tester\"}\n"})
	tests := []struct {
		name, def, want string
	}{
		{"core default", "", defaultTeam},
		{"project default", "t", teamT},
		{"qualified default", pairTeam, pairTeam},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := *f.env.Project
			p.DefaultTeam = tt.def
			env := resolve.NewEnv(&p, f.env.Lock, f.env.Libs)
			env.Sources = f.env.Sources
			env.DataDir = f.env.DataDir
			team, err := env.Team("", "", vars())
			if err != nil {
				t.Fatal(err)
			}
			if team.Ref != tt.want {
				t.Errorf("Ref = %q, want %q", team.Ref, tt.want)
			}
		})
	}
}

func TestSourcesWithSessionInProjectRoot(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		patchFile:     "patches: core:personas/base\nprompt: " + includeText(extraFragment) + "\n",
		extraFragment: "Extra.\n",
	})
	sf := filepath.Join(f.root, "focus.yaml")
	writeFile(t, sf, with("{prompt: "+includeText("./notes.md")+"}"))
	writeFile(t, filepath.Join(f.root, "notes.md"), "Notes.\n")
	team, err := f.env.Team("", sf, vars())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range member(t, team, lead).Sources {
		got[s.Abs] = s.Library + ":" + s.Path
	}
	tests := []struct{ abs, want string }{
		{sf, ":focus.yaml"},
		{filepath.Join(f.root, "notes.md"), ":notes.md"},
		{filepath.Join(f.dir, extraFragment), "project:" + extraFragment},
		{filepath.Join(f.dir, "personas", "p.yaml"), "project:" + patchFile},
	}
	for _, tt := range tests {
		t.Run(filepath.Base(tt.abs), func(t *testing.T) {
			t.Parallel()
			if got[tt.abs] != tt.want {
				t.Errorf("source = %q, want %q", got[tt.abs], tt.want)
			}
		})
	}
}

func TestSourcesListed(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		patchFile:     "patches: core:personas/base\nprompt: " + includeText(extraFragment) + "\n",
		extraFragment: "Extra.\n",
	})
	sf := session(t, with("{capabilities: [review], prompt: "+includeText("./focus.md")+"}"))
	writeFile(t, filepath.Join(filepath.Dir(sf), "focus.md"), "Focus.\n")
	team, err := f.env.Team("", sf, vars())
	if err != nil {
		t.Fatal(err)
	}
	m := member(t, team, lead)
	type src struct{ lib, path, version string }
	want := []src{
		{libCore, basePersona, version.Version},
		{libProject, patchFile, ""},
		{libCore, claudePersona, version.Version},
		{libCore, "personas/lead.yaml", version.Version},
		{libCore, "teams/default.yaml", version.Version},
		{"", "session.yaml", ""},
		{libCore, rulesFragment, version.Version},
		{libCore, workFragment, version.Version},
		{libCore, briefProtocol, version.Version},
		{libCore, gitFragment, version.Version},
		{libCore, searchFragment, version.Version},
		{libProject, extraFragment, ""},
		{libCore, designProtocol, version.Version},
		{libCore, reviewProtocol, version.Version},
		{libCore, verdictProtocol, version.Version},
		{libCore, exceptionProtocol, version.Version},
		{libCore, cleanupFragment, version.Version},
		{libCore, skillsFragment, version.Version},
		{"", "focus.md", ""},
		{libExt, "capabilities/review.yaml", extCommit},
		{libCore, "capabilities/plain-english.yaml", version.Version},
		{libCore, "capabilities/tokeneconomizer.yaml", version.Version},
		{libCore, "capabilities/codegraph.yaml", version.Version},
	}
	got := make([]src, 0, len(m.Sources))
	for _, s := range m.Sources {
		got = append(got, src{s.Library, s.Path, s.Version})
		data, err := os.ReadFile(s.Abs)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if s.SHA256 != hex.EncodeToString(sum[:]) {
			t.Errorf("%s: SHA256 = %s", s.Abs, s.SHA256)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Sources =\n%v\nwant\n%v", got, want)
	}
	if n := len(team.Sources); n != 2 || team.Sources[1].Abs != sf {
		t.Errorf("team Sources = %+v, want the team file and the session file", team.Sources)
	}
}

func TestTeamsListsBuildableTeams(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamTFile:     "name: t\nmembers:\n  solo: {persona: \"ext:personas/tester\"}\n",
		teamPatchFile: "patches: " + defaultTeam + "\n",
		"teams/x.txt": "not a team\n",
	})
	want := []string{defaultTeam, "ext:teams/cycle", pairTeam, teamT}
	if got := f.env.Teams(); !reflect.DeepEqual(got, want) {
		t.Errorf("Teams = %v, want %v", got, want)
	}
}

func TestResultIsNotShared(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	a := build(t, f, "", "")
	sub(t, member(t, a, lead).Persona, "model")["name"] = changed
	a.Herdr["shell"] = changed
	b := build(t, f, "", "")
	if sub(t, member(t, b, lead).Persona, "model")["name"] != "opus" || b.Herdr["shell"] == changed {
		t.Error("a second Team call sees a change to the first result")
	}
}

// TestTeamFor checks that TeamFor asks one time for the variables, with the name of
// the team, and gives them to each member.
func TestTeamFor(t *testing.T) {
	t.Parallel()
	env := newFixture(t, map[string]string{
		"teams/two.yaml":  "name: named\nmembers: {a: {persona: p}, b: {persona: p}}\n",
		"personas/p.yaml": "extends: core:personas/claude\nworkdir: \"/{{session.id}}\"\n",
	}).env
	var asked []string
	give := func(name string) (resolve.Vars, error) {
		asked = append(asked, name)
		return resolve.Vars{SessionID: "id of " + name}, nil
	}
	team, err := env.TeamFor("two", "", give)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(asked, []string{"named"}) || len(team.Members) != 2 {
		t.Errorf("TeamFor asked for %q, and the team has %d members", asked, len(team.Members))
	}
	for _, m := range team.Members {
		if m.Workdir != "/id of named" {
			t.Errorf("the working folder of %s is %q", m.Name, m.Workdir)
		}
	}
	_, err = env.TeamFor("two", "", func(string) (resolve.Vars, error) { return resolve.Vars{}, fs.ErrExist })
	if !errors.Is(err, fs.ErrExist) || err.Error() != fs.ErrExist.Error() {
		t.Errorf("err = %v, want %v", err, fs.ErrExist)
	}
	_, err = env.TeamFor("two", "", nil)
	if !errors.Is(err, resolve.ErrNilArgument) {
		t.Errorf("err = %v, want ErrNilArgument", err)
	}
}

func TestNilAndZero(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name string
		env  *resolve.Env
	}{
		{"nil env", nil},
		{"zero env", &resolve.Env{}},
		{"no libs", resolve.NewEnv(f.env.Project, nil, nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := tt.env.Team("", "", vars())
			if !errors.Is(err, resolve.ErrNilArgument) {
				t.Errorf("Team err = %v, want ErrNilArgument", err)
			}
			if got := tt.env.Teams(); got != nil {
				t.Errorf("Teams = %v, want nil", got)
			}
		})
	}
	_, err := resolve.Open(context.Background(), nil, nil, cacheOpts(t, t.TempDir()))
	if !errors.Is(err, resolve.ErrNilArgument) {
		t.Errorf("Open err = %v, want ErrNilArgument", err)
	}
}

func TestOpen(t *testing.T) {
	t.Parallel()
	url, commit := testutil.GitRepo(t, filepath.Join("testdata", libExt))
	o := cacheOpts(t, t.TempDir())
	hash, err := library.HashOf(o.Core)
	if err != nil {
		t.Fatal(err)
	}
	// The sources part of the lock comes from a lock of the fixture core.
	res, err := locking.Lock(t.Context(), &project.Project{Root: t.TempDir()}, nil, o)
	if err != nil {
		t.Fatal(err)
	}
	core := project.CoreLock{Version: version.Version, ContentHash: hash}
	locked := []project.LockedLib{{Name: libExt, Git: url, Ref: "main", Kind: "branch", Commit: commit}}
	tests := []struct {
		name string
		lock *project.Lock
		err  error
	}{
		{"locked", &project.Lock{Core: core, Libraries: locked, Sources: res.Lock.Sources}, nil},
		{"stale", &project.Lock{Core: core}, project.ErrStaleLock},
		{
			"core changed",
			&project.Lock{Core: project.CoreLock{Version: "0.0.0", ContentHash: "sha256:00"}, Libraries: locked},
			project.ErrCoreChanged,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			dir := filepath.Join(root, project.DirName)
			writeFile(t, filepath.Join(dir, "personas", "own.yaml"), "extends: \"ext:personas/tester\"\n")
			p := &project.Project{
				Root: root, Dir: dir,
				Libraries: []project.LibSpec{{Name: libExt, Git: url, Ref: "main"}},
			}
			env, err := resolve.Open(context.Background(), p, tt.lock, o)
			if tt.err != nil {
				if !errors.Is(err, tt.err) {
					t.Fatalf("err = %v, want %v", err, tt.err)
				}
				return
			}
			checkOpened(t, env, commit)
		})
	}
}

// checkOpened checks an environment that Open returned for the ext fixture
// at commit.
func checkOpened(t *testing.T, env *resolve.Env, commit string) {
	t.Helper()
	if env == nil {
		t.Fatal("Open returned no environment")
	}
	if got := env.Libs.Names(); !reflect.DeepEqual(got, []string{libCore, libExt, libProject}) {
		t.Errorf("libraries = %v", got)
	}
	team, err := env.Team(pairTeam, session(t, "members:\n  own: {persona: own}\n"), vars())
	if err != nil {
		t.Fatal(err)
	}
	if got := memberNames(team); !reflect.DeepEqual(got, []string{lead, "own", "tester"}) {
		t.Errorf("members = %v", got)
	}
	if v := member(t, team, "tester").Sources[2]; v.Library != libExt || v.Version != commit {
		t.Errorf("tester source = %+v, want ext at %s", v, commit)
	}
}

// cacheOpts returns the options with the cache folder in cache and the core
// of [testutil.FixtureCore], whose sources are local.
func cacheOpts(tb testing.TB, cache string) locking.Options {
	tb.Helper()
	return locking.Options{Core: testutil.FixtureCore(tb), Fetcher: sources.Fetcher{CacheDir: cache}}
}

func TestTeamWorkRootVariable(t *testing.T) {
	t.Parallel()
	f := coreFixture(t, map[string]string{
		patchFile: "extends: core:personas/base\nadd_dirs: [\"{{team.work_dir}}\"]\n" +
			"tools:\n  allow: [\"Edit(/{{team.work_dir}}/*/*.md)\"]\nprompt: \"W: {{team.work_dir}}\"\n",
	})
	f.env.DataDir = "/d/agent-team"
	team := build(t, f, coreTeam, "")
	want := resolve.WorkRoot("/d/agent-team", f.root, "t")
	if team.WorkRoot != want {
		t.Errorf("WorkRoot = %q, want %q", team.WorkRoot, want)
	}
	m := member(t, team, lead)
	if got := m.Persona["add_dirs"]; !reflect.DeepEqual(got, []any{want}) {
		t.Errorf("add_dirs = %v, want [%s]", got, want)
	}
	rule := "Edit(/" + want + "/*/*.md)"
	tools, ok := m.Persona["tools"].(map[string]any)
	if !ok {
		t.Fatalf("tools = %v", m.Persona["tools"])
	}
	if got := tools["allow"]; !reflect.DeepEqual(got, []any{rule}) {
		t.Errorf("tools.allow = %v, want [%s]", got, rule)
	}
	if personaPrompt(t, m) != "W: "+want+"\n" {
		t.Errorf("Prompt = %q", personaPrompt(t, m))
	}
	f.env.DataDir = ""
	_, err := f.env.Team(coreTeam, "", vars())
	checkErr(t, err, "team.work_dir")
	if !errors.Is(err, resolve.ErrUnknownVariable) {
		t.Errorf("err = %v, want ErrUnknownVariable", err)
	}
}

func TestTeamWorkRootBadChar(t *testing.T) {
	t.Parallel()
	for _, c := range []string{"*", "?", "[", "]", "\\", ",", "'"} {
		t.Run(c, func(t *testing.T) {
			t.Parallel()
			f := coreFixture(t, nil)
			f.env.DataDir = "/d/a" + c + "b/agent-team"
			_, err := f.env.Team(coreTeam, "", vars())
			if !errors.Is(err, resolve.ErrWorkRootChar) {
				t.Fatalf("err = %v, want ErrWorkRootChar", err)
			}
			var we *resolve.WorkRootCharError
			if !errors.As(err, &we) || we.Dir != f.env.DataDir || we.Char != rune(c[0]) {
				t.Fatalf("err = %#v, want a WorkRootCharError for %q", err, c)
			}
			want := fmt.Sprintf("data folder %s has the character %q, which a tool rule cannot hold: "+
				`set XDG_DATA_HOME to a folder with none of * ? [ ] \ , '`, f.env.DataDir, c)
			if err.Error() != want {
				t.Errorf("err = %q, want %q", err, want)
			}
		})
	}
}

// TestTeamRootBadChar checks that a team refuses a project root with a
// character that a tool rule cannot hold when a member has recipients or a
// tool rule that holds the root (the core developer denies the main
// checkout), and that a team with neither accepts it. Each team accepts a ","
// and a "'", which the data folder cannot hold: a comma inside Edit(...)
// stays one rule (Claude Code 2.1.346).
func TestTeamRootBadChar(t *testing.T) {
	t.Parallel()
	hubAlone := "name: t\nmessages: {hub: lead}\nmembers:\n  lead: {persona: \"ext:personas/tester\"}\n"
	teams := map[string]string{
		"with hub":         messagesTeam("messages: {hub: lead}\n"),
		"without messages": messagesTeam(""),
		"hub alone":        hubAlone,
		"core developer": "name: t\nmembers:\n  developer: {persona: \"core:personas/developer\"}\n" +
			"  lead: {persona: \"core:personas/lead\"}\n",
	}
	refuses := map[string]bool{"with hub": true, "core developer": true}
	compared := testutil.CountCases(t, 28)
	for _, c := range []string{"*", "?", "[", "]", "\\", ",", "'"} {
		for name, body := range teams {
			// The name holds the code of c, not c, which would go into the
			// temporary data folder of the test.
			t.Run(fmt.Sprintf("%s %U", name, rune(c[0])), func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := newFixture(t, map[string]string{teamTFile: body})
				f.env.Project.Root = "/p/a" + c + "b"
				_, err := f.env.Team(teamT, "", vars())
				if !refuses[name] || c == "," || c == "'" {
					if err != nil {
						t.Fatalf("err = %v, want none", err)
					}
					return
				}
				checkRootCharError(t, err, f.env.Project.Root, rune(c[0]))
			})
		}
	}
}

// TestTeamWorkRootInRoot checks that a team refuses a work root below the
// project root when a member has a tool rule that holds the project root (the
// core developer denies the main checkout, so the rule would deny the work
// folder), and accepts it for a member with no such rule, for a work root
// outside the project root, for a root that only shares a name prefix with
// the work root. A rule holds the root also when it is an allow rule, when it
// comes from a capability (a capability rule is not filled in, so it names the
// literal root), and when it names a path that starts with the root text.
func TestTeamWorkRootInRoot(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 8)
	for _, tt := range workRootCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := newFixture(t, map[string]string{teamTFile: tt.body})
			if tt.extra != nil {
				for name, content := range tt.extra(f.root) {
					writeFile(t, filepath.Join(f.dir, name), content)
				}
			}
			f.env.DataDir = tt.dataDir(f.root, f.env.DataDir)
			team, err := f.env.Team(teamT, "", vars())
			if tt.rule == nil {
				if err != nil {
					t.Fatalf("err = %v, want none", err)
				}
				return
			}
			if team != nil || !errors.Is(err, resolve.ErrWorkRootInRoot) {
				t.Fatalf("team, err = %v, %v; want no team and ErrWorkRootInRoot", team, err)
			}
			checkWorkRootInRootError(t, err, resolve.WorkRoot(f.env.DataDir, f.root, "t"), f.root, tt)
		})
	}
}

// checkWorkRootInRootError checks that err is a [*resolve.WorkRootInRootError]
// for the work root, the project root and the member and rule of the row tt,
// with its message.
func checkWorkRootInRootError(t *testing.T, err error, workRoot, root string, tt workRootCase) {
	t.Helper()
	var we *resolve.WorkRootInRootError
	rule := tt.rule(root)
	if !errors.As(err, &we) || we.WorkRoot != workRoot || we.Root != root ||
		we.Member != tt.member || we.Rule != rule {
		t.Fatalf("err = %#v, want a WorkRootInRootError for %s and %s", err, tt.member, rule)
	}
	want := fmt.Sprintf("work root %s is inside project root %s, and rule %s of member %s "+
		"holds the project root", workRoot, root, rule, tt.member)
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

// workRootCase is a row of TestTeamWorkRootInRoot. dataDir gives the data
// folder from the project root and the data folder of the fixture, which is
// outside the root. The names have no comma: they go into the temporary
// folder of the test. extra gives files that the row adds to the project
// layer once the fixture knows its root. A row that wants an error has a rule
// and names the member and the rule that the error names.
type workRootCase struct {
	name, body string
	extra      func(root string) map[string]string
	dataDir    func(root, outside string) string
	member     string
	rule       func(root string) string
}

// workRootCases returns the rows of TestTeamWorkRootInRoot.
func workRootCases() []workRootCase {
	const (
		leadTeam      = "name: t\nmembers:\n  lead: {persona: \"core:personas/lead\"}\n"
		developerTeam = leadTeam + "  developer: {persona: \"core:personas/developer\"}\n"
		memberTeam    = "name: t\nmembers:\n  m: {persona: pm}\n"
		memberName    = "m"
		extendsClaude = "extends: core:personas/claude\n"
	)
	below := func(r, _ string) string { return r + "/data" }
	// The rule of the member persona pm, and the files that a row adds to the
	// project layer after the fixture knows its root.
	personaRule := func(list, rule string) func(string) map[string]string {
		return func(string) map[string]string {
			return map[string]string{
				"personas/pm.yaml": extendsClaude + "tools:\n  " + list + ":\n    add: [\"" + rule + "\"]\n",
			}
		}
	}
	capabilityRule := func(root string) map[string]string {
		return map[string]string{
			"personas/pm.yaml":      extendsClaude + "capabilities: [lit]\n",
			"capabilities/lit.yaml": "description: root\ntools:\n  deny: [\"Edit(/" + root + "/x/**)\"]\n",
		}
	}
	return []workRootCase{
		{
			name: "developer: work root below the root", body: developerTeam, dataDir: below, member: "developer",
			rule: func(r string) string { return "Edit(/" + r + "/**)" },
		},
		{
			name: "developer: work root outside the root", body: developerTeam,
			dataDir: func(_, o string) string { return o },
		},
		{name: "lead: work root below the root", body: leadTeam, dataDir: below},
		{name: "member without a root rule", body: messagesTeam(""), dataDir: below},
		{
			name: "developer: root is a name prefix", body: developerTeam,
			dataDir: func(r, _ string) string { return r + "x/data" },
		},
		{
			name: "allow rule", body: memberTeam, extra: personaRule("allow", "Edit(/{{repo.path}}/notes/**)"),
			dataDir: below, member: memberName, rule: func(r string) string { return "Edit(/" + r + "/notes/**)" },
		},
		{
			name: "capability rule with the literal root", body: memberTeam, extra: capabilityRule, dataDir: below,
			member: memberName, rule: func(r string) string { return "Edit(/" + r + "/x/**)" },
		},
		{
			name: "rule of a path that starts with the root text", body: memberTeam,
			extra: personaRule("deny", "Edit(/{{repo.path}}x/**)"), dataDir: below, member: memberName,
			rule: func(r string) string { return "Edit(/" + r + "x/**)" },
		},
	}
}

// The Error method of WorkRootInRootError accepts a nil receiver and a zero
// value.
func TestWorkRootInRootErrorNil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  *resolve.WorkRootInRootError
		want string
	}{
		{caseNil, nil, "work root inside the project root"},
		{
			caseZero, &resolve.WorkRootInRootError{},
			"work root  is inside project root , and rule  of member  holds the project root",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
			if !errors.Is(tt.err, resolve.ErrWorkRootInRoot) {
				t.Errorf("%#v does not match ErrWorkRootInRoot", tt.err)
			}
		})
	}
}

// checkRootCharError checks that err is a [*resolve.RootCharError] for root
// and c that matches [resolve.ErrRootChar], with its message.
func checkRootCharError(t *testing.T, err error, root string, c rune) {
	t.Helper()
	if !errors.Is(err, resolve.ErrRootChar) {
		t.Fatalf("err = %v, want ErrRootChar", err)
	}
	var re *resolve.RootCharError
	if !errors.As(err, &re) || re.Root != root || re.Char != c {
		t.Fatalf("err = %#v, want a RootCharError for %q", err, c)
	}
	want := fmt.Sprintf("project root %s has the character %q, which a tool rule cannot hold: "+
		`rename or move the project, so that its path has none of * ? [ ] \`, root, string(c))
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

// TestMemberHasRecipients checks HasRecipients with a nil member, nil and
// empty recipients, and one recipient.
func TestMemberHasRecipients(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		m    *resolve.Member
		want bool
	}{
		{"nil member", nil, false},
		{"nil recipients", &resolve.Member{}, false},
		{"empty recipients", &resolve.Member{Recipients: []string{}}, false},
		{"one recipient", &resolve.Member{Recipients: []string{"t-lead-RUN"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.m.HasRecipients(); got != tt.want {
				t.Errorf("HasRecipients() = %v, want %v", got, tt.want)
			}
		})
	}
}

// The Error method of RootCharError accepts a nil receiver and a zero
// value.
func TestRootCharErrorNil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  *resolve.RootCharError
		want string
	}{
		{caseNil, nil, "bad character in project root"},
		{
			caseZero, &resolve.RootCharError{},
			`project root  has the character "\x00", which a tool rule cannot hold: ` +
				`rename or move the project, so that its path has none of * ? [ ] \`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
			if !errors.Is(tt.err, resolve.ErrRootChar) {
				t.Errorf("%#v does not match ErrRootChar", tt.err)
			}
		})
	}
}

func TestOpenDataDirError(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	if runtime.GOOS != "linux" {
		t.Skip("an empty HOME is an error on Linux only")
	}
	o := cacheOpts(t, t.TempDir())
	hash, err := library.HashOf(o.Core)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	p := &project.Project{Root: root, Dir: filepath.Join(root, project.DirName)}
	res, err := locking.Lock(t.Context(), p, nil, o)
	if err != nil {
		t.Fatal(err)
	}
	lock := &project.Lock{
		Core:    project.CoreLock{Version: version.Version, ContentHash: hash},
		Sources: res.Lock.Sources,
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "")
	type openFunc func(context.Context, *project.Project, *project.Lock, locking.Options) (*resolve.Env, error)
	for name, open := range map[string]openFunc{"Open": resolve.Open, "OpenNoPrepare": resolve.OpenNoPrepare} {
		env, err := open(t.Context(), p, lock, o)
		if err == nil || !strings.Contains(err.Error(), "find data folder") || env != nil {
			t.Errorf("%s = %v, %v; want a data folder error and no env", name, env, err)
		}
	}
}

// messagesTeam returns the source of the team t with the members lead and
// developer and the extra team lines.
func messagesTeam(extra string) string {
	return "name: t\nmembers:\n" +
		"  lead: {persona: \"ext:personas/tester\"}\n" +
		"  developer: {persona: \"ext:personas/tester\"}\n" + extra
}

func TestTeamMessages(t *testing.T) {
	t.Parallel()
	hubLead := messagesTeam("messages: {hub: lead}\n")
	tests := []struct {
		name  string
		files map[string]string
		hub   string
	}{
		{name: "hub", files: map[string]string{teamTFile: hubLead}, hub: lead},
		{name: "no messages", files: map[string]string{teamTFile: messagesTeam("")}},
		{
			name: "patch turns messages off",
			files: map[string]string{
				teamTFile:     hubLead,
				teamPatchFile: "patches: " + teamT + "\nmessages: null\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := newFixture(t, tt.files).env.Team(teamT, "", vars())
			if err != nil {
				t.Fatal(err)
			}
			if team.Hub != tt.hub {
				t.Errorf("Hub = %q, want %q", team.Hub, tt.hub)
			}
		})
	}
}

// hubErrorCase is a case of TestTeamMessagesHubError.
type hubErrorCase struct {
	name    string
	files   map[string]string
	session string // session file content; "" for none
	hub     string
	file    string // wanted File; "" for the session file
	removed string // wanted Removed; "" when the hub was never a member, sessionLayer for the session file
}

// sessionLayer stands for the session file in the removed field of a
// hubErrorCase, whose path is known only in the test.
const sessionLayer = "(session file)"

// hubMessage returns the wanted message of a HubError with the file, hub
// and removed values.
func hubMessage(file, hub, removed string) string {
	if hub == "" {
		return file + ": messages: no hub"
	}
	want := file + ": messages: hub " + hub + " is not a member"
	if removed != "" {
		want += " (removed by " + removed + ")"
	}
	return want
}

// hubErrorCases returns the cases of TestTeamMessagesHubError.
func hubErrorCases() []hubErrorCase {
	const teamFile, patchFile, nobody = "project:teams/t.yaml", "project:teams/p.yaml", "nobody"
	return []hubErrorCase{
		{
			name: "hub removed",
			files: map[string]string{
				teamTFile:     messagesTeam("messages: {hub: lead}\n"),
				teamPatchFile: "patches: " + teamT + "\nmembers: {lead: null}\n",
			},
			hub: lead, file: teamFile, removed: patchFile,
		},
		{
			name:    "session file removes the hub",
			files:   map[string]string{teamTFile: messagesTeam("messages: {hub: lead}\n")},
			session: "members: {lead: null}\n",
			hub:     lead, file: teamFile, removed: sessionLayer,
		},
		{
			name: "null of a member that never was",
			files: map[string]string{
				teamTFile:     messagesTeam("messages: {hub: nobody}\n"),
				teamPatchFile: "patches: " + teamT + "\nmembers: {nobody: null}\n",
			},
			hub: nobody, file: teamFile,
		},
		{
			name:  "hub not a member",
			files: map[string]string{teamTFile: messagesTeam("messages: {hub: nobody}\n")},
			hub:   nobody, file: teamFile,
		},
		{
			name:  "no hub",
			files: map[string]string{teamTFile: messagesTeam("messages: {}\n")},
			file:  teamFile,
		},
		{
			name: "patch sets the hub",
			files: map[string]string{
				teamTFile:     messagesTeam("messages: {hub: lead}\n"),
				teamPatchFile: "patches: " + teamT + "\nmessages: {hub: nobody}\n",
			},
			hub: nobody, file: patchFile,
		},
		{
			name:    "session file sets the hub",
			files:   map[string]string{teamTFile: messagesTeam("messages: {hub: lead}\n")},
			session: "messages: {hub: nobody}\n",
			hub:     nobody,
		},
		{
			name: "patch without a hub keeps the hub",
			files: map[string]string{
				teamTFile:     messagesTeam("messages: {hub: nobody}\n"),
				teamPatchFile: "patches: " + teamT + "\nmessages: {}\n",
			},
			hub: nobody, file: teamFile,
		},
		{
			name:    "session file without a hub keeps the hub",
			files:   map[string]string{teamTFile: messagesTeam("messages: {hub: nobody}\n")},
			session: "messages: {}\n",
			hub:     nobody, file: teamFile,
		},
		{
			name: "patch sets messages without a hub",
			files: map[string]string{
				teamTFile:     messagesTeam(""),
				teamPatchFile: "patches: " + teamT + "\nmessages: {}\n",
			},
			file: patchFile,
		},
		{
			name: "null then messages without a hub",
			files: map[string]string{
				teamTFile:     messagesTeam("messages: {hub: lead}\n"),
				teamPatchFile: "patches: " + teamT + "\nmessages: null\n",
			},
			session: "messages: {}\n",
		},
	}
}

// TestTeamMessagesHubError checks the HubError of a bad hub. The error
// names the file of the layer that last set the hub: the team file, a
// project patch or the session file. When no layer sets the hub, it names
// the layer that set messages. When a layer removed the hub member, the
// error also names that layer.
func TestTeamMessagesHubError(t *testing.T) {
	t.Parallel()
	for _, tt := range hubErrorCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sessionFile := session(t, tt.session)
			file := tt.file
			if file == "" {
				file = sessionFile
			}
			removed := tt.removed
			if removed == sessionLayer {
				removed = sessionFile
			}
			_, err := newFixture(t, tt.files).env.Team(teamT, sessionFile, vars())
			if !errors.Is(err, resolve.ErrHub) {
				t.Fatalf("err = %v, want ErrHub", err)
			}
			var he *resolve.HubError
			if !errors.As(err, &he) || he.Hub != tt.hub || he.File != file || he.Removed != removed {
				t.Fatalf("err = %#v, want a HubError with File %s, Hub %q and Removed %q", err, file, tt.hub, removed)
			}
			if want := hubMessage(file, tt.hub, removed); err.Error() != want {
				t.Errorf("err = %q, want %q", err, want)
			}
		})
	}
}

// The Error method of HubError accepts a nil receiver and a zero value.
func TestHubErrorNil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  *resolve.HubError
		want string
	}{
		{caseNil, nil, "bad messages hub"},
		{caseZero, &resolve.HubError{}, ": messages: no hub"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
			if !errors.Is(tt.err, resolve.ErrHub) {
				t.Errorf("%#v does not match ErrHub", tt.err)
			}
		})
	}
}

func TestCoreTeamHasHub(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	if team.Hub != lead {
		t.Errorf("Hub = %q, want %q", team.Hub, lead)
	}
}
