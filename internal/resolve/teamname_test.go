// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	// devFile is a team of the project, and samePath a project file with the
	// name of the team of the built-in library.
	devFile  = "teams/dev.yaml"
	samePath = "teams/default.yaml"
	// teamPatch is a project patch of that team, which is no team of its own.
	teamPatch = "patches: core:teams/default\nmembers: {reviewer: null}\n"
)

const extends = "extends: core:personas/claude\n"

// extTeams is an extension library with the teams default and only.
func extTeams(t *testing.T) *library.Library {
	t.Helper()
	return writeLib(t, libExt, map[string]string{
		soloPersona: extends, samePath: soloTeamBody, "teams/only.yaml": soloTeamBody,
	})
}

// namedTeams is a project with the given files and the persona x, the built-in
// library and the extension libraries ext.
func namedTeams(t *testing.T, files map[string]string, ext ...*library.Library) *resolve.Env {
	t.Helper()
	all := map[string]string{soloPersona: extends}
	maps.Copy(all, files)
	f := newFixture(t, all)
	libs := slices.Clone(ext)
	for _, name := range f.env.Libs.Names() {
		if name == libExt {
			continue
		}
		lib, err := f.env.Libs.Get(name)
		if err != nil {
			t.Fatal(err)
		}
		libs = append(libs, lib)
	}
	set, err := library.NewSet(libs...)
	if err != nil {
		t.Fatal(err)
	}
	f.env.Libs = set
	return f.env
}

// Each line is the form of a name, " = ", and the team that it means or the text of
// the error. ALL stands for the list of the teams, and MANY for the two teams with
// one name.
const (
	formsTwoLibraries = ` = core:teams/default
core:default = core:teams/default
dev = project:teams/dev
core:teams/default = core:teams/default
teams/dev = project:teams/dev
core:teams/default.yaml = core:teams/default
project:dev = project:teams/dev
only = ext:teams/only
project:teams/dev = project:teams/dev
ext:only = ext:teams/only
ext:default = ext:teams/default
default = more than one library has the team default: MANY
teams/default = more than one library has the team teams/default: MANY
default.yaml = more than one library has the team default.yaml: MANY
nope = no team "nope". Teams: ALL
core:nope = no team "core:nope". Teams: ALL
none:default = no team "none:default". Teams: ALL
Dev = no team "Dev". Teams: ALL
personas/lead = no team "personas/lead". Teams: ALL
eams/default = no team "eams/default". Teams: ALL
a:b:c = no team "a:b:c". Teams: ALL
../x = reference: invalid library reference: "../x" has a .. element
:x = reference: invalid library reference: ":x" has no library
core: = reference: invalid library reference: "core:" has an empty path
core:personas/lead = core:personas/lead.yaml: /: `
	formsProjectTeam = `default = project:teams/default
teams/default = project:teams/default`
	formsProjectPatch = `default = more than one library has the team default: MANY
project:default = no team "project:default". Teams: ALL`
	formsOneLibrary = `default = core:teams/default
teams/default = core:teams/default
nope = no team "nope". Teams: core:teams/default`
	formsOnePatch = `default = core:teams/default`
)

// TestTeamByName checks which team each form of a name means, or the error.
func TestTeamByName(t *testing.T) {
	t.Parallel()
	ext := []*library.Library{extTeams(t)}
	tests := []struct {
		name  string
		ext   []*library.Library
		files map[string]string
		forms string
	}{
		{"two libraries", ext, map[string]string{devFile: soloTeamBody}, formsTwoLibraries},
		{"a project team of that name", ext, map[string]string{samePath: soloTeamBody}, formsProjectTeam},
		{"a project patch", ext, map[string]string{devFile: soloTeamBody, samePath: teamPatch}, formsProjectPatch},
		{"one library", nil, nil, formsOneLibrary},
		{"one library and a patch", nil, map[string]string{samePath: teamPatch}, formsOnePatch},
	}
	fill := strings.NewReplacer(
		"ALL", "core:teams/default, ext:teams/default, ext:teams/only, project:teams/dev",
		"MANY", "core:teams/default, ext:teams/default. Give the full name")
	compared := testutil.CountCases(t, 33)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := namedTeams(t, tt.files, tt.ext...)
			for line := range strings.SplitSeq(tt.forms, "\n") {
				compared()
				form, want, _ := strings.Cut(line, " = ")
				want = fill.Replace(want)
				team, err := env.Team(form, "", vars())
				got := fmtTeam(team, err)
				// The schema writes the end of the error for a file that is no team.
				if start, ok := strings.CutSuffix(want, "/: "); got != want && (!ok || !strings.HasPrefix(got, start)) {
					t.Errorf("%q gives %s\nwant %s", form, got, want)
				}
			}
		})
	}
}

// fmtTeam returns the reference of team, or the text of err.
func fmtTeam(team *resolve.Team, err error) string {
	if err != nil {
		return err.Error()
	}
	return team.Ref
}

// TestTeamByNameOutside checks that a team file that is a link out of the project is an
// error of its own: the name does not fall back to another library.
func TestTeamByNameOutside(t *testing.T) {
	t.Parallel()
	env := namedTeams(t, map[string]string{devFile: soloTeamBody}, extTeams(t))
	lib, err := env.Libs.Get("project")
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "only.yaml")
	err = os.WriteFile(outside, []byte(soloTeamBody), 0o600)
	if err == nil {
		err = os.Symlink(outside, filepath.Join(lib.Root, "teams", "only.yaml"))
	}
	if err != nil {
		t.Fatal(err)
	}
	_, err = env.Team("only", "", vars())
	if _, ok := errors.AsType[*library.OutsideError](err); !ok {
		t.Errorf("err = %v, want an *OutsideError", err)
	}
}

// TestTeamByNameInProject checks that default_team follows the rule of --team, that
// the patch of the project applies, and the kinds of the two errors.
func TestTeamByNameInProject(t *testing.T) {
	t.Parallel()
	_, name, _ := strings.Cut(defaultTeam, "/")
	env := namedTeams(t, map[string]string{samePath: teamPatch})
	env.Project.DefaultTeam = name
	team, err := env.Team("", "", vars())
	if err != nil {
		t.Fatal(err)
	}
	if got := memberNames(team); team.Ref != defaultTeam || len(got) != 3 {
		t.Errorf("%s has the members %v, want 3 of %s", team.Ref, got, defaultTeam)
	}
	_, err = env.Team("core:missing", "", vars())
	if !errors.Is(err, resolve.ErrNoTeam) {
		t.Errorf("err = %v, want ErrNoTeam", err)
	}
	_, err = namedTeams(t, nil, extTeams(t)).Team(name, "", vars())
	if !errors.Is(err, resolve.ErrManyTeams) {
		t.Errorf("err = %v, want ErrManyTeams", err)
	}
}
