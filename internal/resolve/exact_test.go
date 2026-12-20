// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The folders of a library that the tests name.
const (
	dirPersonas = "personas"
	dirTeams    = "teams"
)

// otherCase makes env act as a disk that ignores case for each path of paths.
// The key of a path is the name of its library, and the path is relative to the
// root of that library.
func otherCase(t *testing.T, env *resolve.Env, paths map[string][]string) {
	t.Helper()
	var aliases []string
	for name, rel := range paths {
		lib, err := env.Libs.Get(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range rel {
			aliases = append(aliases, filepath.Join(lib.Root, filepath.FromSlash(p)))
		}
	}
	env.Libs = env.Libs.WithReadDir(testutil.IgnoreCase(t, aliases...))
}

// TestTeamsExactFolder checks that Teams lists no file of a folder Teams on a
// disk that ignores case: the folder of the teams is teams.
func TestTeamsExactFolder(t *testing.T) {
	t.Parallel()
	env := templateEnv(t, libFiles{"Teams/own.yaml": "name: own\nmembers: {}\n"},
		libFiles{"Teams/x.yaml": "name: x\nmembers: {}\n"}, nil)
	otherCase(t, env, map[string][]string{libProject: {dirTeams}, libOne: {dirTeams}})
	got := env.Teams()
	if !slices.Contains(got, defaultTeam) || slices.ContainsFunc(got, func(ref string) bool {
		return !strings.HasPrefix(ref, "core:")
	}) {
		t.Fatalf("Teams() = %v, want only the core teams", got)
	}
}

// TestPatchFoldersExact checks that a project patch in a folder Personas or
// Teams does not apply on a disk that ignores case, and that the same patch in
// personas and teams applies.
func TestPatchFoldersExact(t *testing.T) {
	t.Parallel()
	const (
		personaPatch = "patches: core:personas/developer\nprompt: |\n  PATCH MARK\n"
		teamPatch    = "patches: core:teams/default\nmembers:\n  extra: {persona: core:personas/developer}\n"
	)
	cases := []struct {
		name            string
		personas, teams string
		applied         bool
	}{
		{"same case", dirPersonas, dirTeams, true},
		{"other case", "Personas", "Teams", false},
	}
	compared := testutil.CountCases(t, 2)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			own := libFiles{tc.personas + "/p.yaml": personaPatch, tc.teams + "/t.yaml": teamPatch}
			env := templateEnv(t, own, nil, nil)
			env.DataDir = tempDataDir(t)
			env.Sources = testSources()
			if !tc.applied {
				otherCase(t, env, map[string][]string{libProject: {dirPersonas, dirTeams}})
			}
			got, err := team(t, env, "")
			if err != nil {
				t.Fatal(err)
			}
			extra := slices.ContainsFunc(got.Members, func(m *resolve.Member) bool { return m.Name == "extra" })
			mark := strings.Contains(member(t, got, mDev).Prompt, "PATCH MARK")
			if extra != tc.applied || mark != tc.applied {
				t.Errorf("team patch applied %v, persona patch applied %v; want %v", extra, mark, tc.applied)
			}
		})
	}
}

// TestReferenceExactFolder checks that a reference into a folder Personas is
// not found on a disk that ignores case.
func TestReferenceExactFolder(t *testing.T) {
	t.Parallel()
	env := templateEnv(t, libFiles{"Personas/solo.yaml": "extends: core:personas/developer\n"}, nil, nil)
	env.DataDir = tempDataDir(t)
	env.Sources = testSources()
	otherCase(t, env, map[string][]string{libProject: {dirPersonas}})
	_, err := team(t, env, "name: t\nmembers:\n  solo: {persona: project:personas/solo}\n")
	checkErr(t, err, "member solo: project:personas/solo not found")
}

// TestProtocolsExactFolder checks that a library whose folder is Protocols has
// no protocols on a disk that ignores case: its file names are not checked, a
// Protocols that is a link to nothing is not an error, and its protocol file is
// no part of a protocol.
func TestProtocolsExactFolder(t *testing.T) {
	t.Parallel()
	other := protocolFile("roles: {ops: {}}", "## ops\nO\n")
	cases := []struct {
		name string
		c    teamCase
		link bool // Protocols of ext1 is a link to nothing
	}{
		{name: "file name", c: teamCase{ext1: libFiles{"Protocols/Bad_Name.md": "x"}}},
		{name: "link to nothing", c: teamCase{ext1: libFiles{"keep.txt": ""}}, link: true},
		{name: "merge", c: teamCase{
			own: fileX(twoRoles()), ext1: libFiles{"Protocols/x.md": other},
			includes: map[string][]string{mDev: {xPath + "#developer"}, mLead: {xPath + "#lead"}},
		}},
	}
	compared := testutil.CountCases(t, 3)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			env := tc.c.env(t)
			if tc.link {
				link(t, "nowhere", filepath.Join(filepath.Dir(env.Project.Dir), libOne, "Protocols"))
			}
			otherCase(t, env, map[string][]string{libOne: {"protocols"}})
			got, err := team(t, env, "")
			if err != nil {
				t.Fatal(err)
			}
			ofOne := func(s resolve.Source) bool { return s.Library == libOne }
			if len(got.Sources) == 0 || slices.ContainsFunc(got.Sources, ofOne) {
				t.Errorf("sources = %+v; want sources, and none of %s", got.Sources, libOne)
			}
		})
	}
}

// TestTaskTemplatesExactFolder checks that a folder Task-Templates gives no
// task file templates on a disk that ignores case.
func TestTaskTemplatesExactFolder(t *testing.T) {
	t.Parallel()
	env := templateEnv(t, libFiles{"Task-Templates/extra.md": "x\n"},
		libFiles{"Task-Templates/Bad_Name.md": "x\n"}, nil)
	folder := []string{resolve.TaskTemplateFolder}
	otherCase(t, env, map[string][]string{libProject: folder, libOne: folder})
	list, err := resolve.TaskTemplates(env)
	if err != nil {
		t.Fatal(err)
	}
	ofOther := func(tt resolve.TaskTemplate) bool { return tt.Library != libCore }
	if len(list) == 0 || slices.ContainsFunc(list, ofOther) {
		t.Errorf("templates = %v, want only those of the core", list)
	}
}
