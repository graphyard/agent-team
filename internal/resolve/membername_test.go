// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// testerMember is the YAML of a member on the fixture persona tester.
const testerMember = "{persona: \"ext:personas/tester\"}"

// devFix1 is a member name that ends in "-fix-" and digits.
const devFix1 = "developer-fix-1"

// memberNameTeam returns the source of the team t with the members of the
// given names.
func memberNameTeam(names ...string) string {
	lines := make([]string, len(names))
	for i, name := range names {
		lines[i] = "  " + name + ": " + testerMember + "\n"
	}
	return "name: t\nmembers:\n" + strings.Join(lines, "")
}

// membersLayer returns the source of a layer of the team t that sets the
// members map to the YAML flow body.
func membersLayer(body string) string {
	return "patches: " + teamT + "\nmembers: {" + body + "}\n"
}

// memberNameMessage returns the wanted message of a MemberNameError.
func memberNameMessage(name string) string {
	return "member " + name + `: the name ends in "-fix-" and digits, so brief-` + name +
		".md is also a round file of the form brief-<member>-fix-<n>.md"
}

// memberNameCase is a case of TestTeamMemberNameRoundFile.
type memberNameCase struct {
	name    string
	team    []string // the member names of the team file
	patch   string   // the members map of a project patch, as a YAML flow body; "" for none
	session string   // the members map of the session file, as a YAML flow body; "" for none
	bad     string   // the refused name; "" when the team is valid
}

// memberNameCases returns the cases of TestTeamMemberNameRoundFile.
func memberNameCases() []memberNameCase {
	return []memberNameCase{
		{name: "round 1", team: []string{devFix1}, bad: devFix1},
		{name: "two digits", team: []string{"developer-fix-12"}, bad: "developer-fix-12"},
		{name: "leading zero", team: []string{"developer-fix-01"}, bad: "developer-fix-01"},
		{name: "two suffixes", team: []string{"a-fix-1-fix-2"}, bad: "a-fix-1-fix-2"},
		{
			name: "a patch adds the name", team: []string{lead},
			patch: "developer-fix-3: " + testerMember, bad: "developer-fix-3",
		},
		{
			name: "the session file adds the name", team: []string{lead},
			session: "tester-fix-2: " + testerMember, bad: "tester-fix-2",
		},
		{name: "the first bad name by name order", team: []string{"b-fix-1", "a-fix-2"}, bad: "a-fix-2"},
		{name: "a patch removes the name", team: []string{lead, devFix1}, patch: devFix1 + ": null"},
		{name: "no digits", team: []string{"developer-fix"}},
		{name: "a hyphen after fix", team: []string{"developer-fix-"}},
		{name: "a letter after the digits", team: []string{"developer-fix-1a"}},
		{name: "a word after the digits", team: []string{"developer-fix-1-x"}},
		{name: "no hyphen before the digits", team: []string{"developer-fix1"}},
		{name: "another word than fix", team: []string{"developer-fixed-1"}},
		{name: "no word before fix", team: []string{"fix-1"}},
		{name: "only digits after a hyphen", team: []string{"developer-1"}},
	}
}

// TestTeamMemberNameRoundFile checks that a team with a member name that
// ends in "-fix-" and digits returns a MemberNameError, and that a name that
// only looks like it is valid. The check reads the merged team, so a name
// that a patch or the session file adds is refused, and a name that a patch
// removes is not.
func TestTeamMemberNameRoundFile(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 16)
	for _, tt := range memberNameCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			files := map[string]string{teamTFile: memberNameTeam(tt.team...)}
			if tt.patch != "" {
				files[teamPatchFile] = membersLayer(tt.patch)
			}
			sessionSrc := ""
			if tt.session != "" {
				sessionSrc = "members: {" + tt.session + "}\n"
			}
			_, err := newFixture(t, files).env.Team(teamT, session(t, sessionSrc), vars())
			checkMemberNameError(t, err, tt.bad)
		})
	}
}

// checkMemberNameError checks that err is a MemberNameError for the name
// bad, or, when bad is empty, that err is not one.
func checkMemberNameError(t *testing.T, err error, bad string) {
	t.Helper()
	if bad == "" {
		if errors.Is(err, resolve.ErrMemberName) {
			t.Fatalf("err = %v, want no MemberNameError", err)
		}
		return
	}
	if !errors.Is(err, resolve.ErrMemberName) {
		t.Fatalf("err = %v, want ErrMemberName", err)
	}
	var me *resolve.MemberNameError
	if !errors.As(err, &me) || me.Name != bad {
		t.Fatalf("err = %#v, want a MemberNameError with Name %q", err, bad)
	}
	if want := memberNameMessage(bad); err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

// A valid team with a name that only looks like a round file name resolves.
func TestTeamMemberNameValid(t *testing.T) {
	t.Parallel()
	team, err := newFixture(t, map[string]string{teamTFile: memberNameTeam("fix-1")}).env.Team(teamT, "", vars())
	if err != nil {
		t.Fatal(err)
	}
	if len(team.Members) != 1 || team.Members[0].Name != "fix-1" {
		t.Errorf("Members = %v, want the one member fix-1", team.Members)
	}
}

// The Error method of MemberNameError accepts a nil receiver and a zero
// value.
func TestMemberNameErrorNil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  *resolve.MemberNameError
		want string
	}{
		{caseNil, nil, "member name is a round file name"},
		{caseZero, &resolve.MemberNameError{}, memberNameMessage("")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
			if !errors.Is(tt.err, resolve.ErrMemberName) {
				t.Errorf("%#v does not match ErrMemberName", tt.err)
			}
		})
	}
}
