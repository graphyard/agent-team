// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// TestCoreProtocols checks the protocols of the core library: the roles and
// needs of each one, a section for each role, needs that name a role of the
// same file, and sections that name no persona and no step of a persona, so
// that a persona of a project can take a role.
func TestCoreProtocols(t *testing.T) {
	t.Parallel()
	needsLead := []string{mLead}
	want := map[string]coreProtocol{
		"protocols/brief-report.md": {
			roles: map[string][]string{mLead: nil, "member": nil, mDev: needsLead, adversarial: needsLead},
		},
		"protocols/review-round.md": {
			roles:  map[string][]string{mLead: nil, mReview: needsLead},
			limits: map[string]int{"plan_rounds": 3, "code_rounds": 3},
		},
	}
	files, err := fs.Glob(corelib.FS, "protocols/*")
	if err != nil {
		t.Fatal(err)
	}
	if names := slices.Sorted(maps.Keys(want)); !slices.Equal(files, names) {
		t.Fatalf("the core protocols = %v, want %v", files, names)
	}
	compared := testutil.CountCases(t, 2)
	for file, protocol := range want {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkCoreProtocol(t, file, protocol)
		})
	}
}

// coreProtocol is the header that a protocol of the core library declares.
type coreProtocol struct {
	roles  map[string][]string
	limits map[string]int
}

// TestCoreRoundLimits checks that the prompt of the lead holds the limits of
// the review rounds, and that a file of the project changes one of them.
func TestCoreRoundLimits(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"core-limits", nil, "has 3 rounds for the plan, or 3 rounds for the code,"},
		{
			"project-limit",
			map[string]string{"protocols/review-round.md": "---\nlimits: {code_rounds: 5}\n---\n"},
			"has 3 rounds for the plan, or 5 rounds for the code,",
		},
	}
	compared := testutil.CountCases(t, 2)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			team := build(t, newFixture(t, tc.files), defaultTeam, "")
			if got := words(personaPrompt(t, member(t, team, lead))); !strings.Contains(got, tc.want) {
				t.Errorf("the prompt of the lead lacks %q", tc.want)
			}
		})
	}
}

// personaStep finds a step of a persona or the name of one in a section.
var personaStep = regexp.MustCompile("(?i)\\bsteps? \\d|`[a-z][a-z0-9-]*` persona")

// checkCoreProtocol checks that the core protocol file declares the roles of
// want with their needs and its limits, that each role has a section, that each
// need names a role of the file and that no section names a persona or a step.
func checkCoreProtocol(t *testing.T, file string, want coreProtocol) {
	t.Helper()
	data, err := fs.ReadFile(corelib.FS, file)
	if err != nil {
		t.Fatal(err)
	}
	needs, err := resolve.ProtocolRoles(string(data), file)
	if err != nil {
		t.Fatal(err)
	}
	sections, err := resolve.ProtocolSections(string(data), file)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.EqualFunc(needs, want.roles, slices.Equal) {
		t.Errorf("roles = %v, want %v", needs, want.roles)
	}
	limits, err := resolve.ProtocolLimits(string(data), file)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(limits, want.limits) {
		t.Errorf("limits = %v, want %v", limits, want.limits)
	}
	for role, needed := range needs {
		if sections[role] == "" {
			t.Errorf("role %s has no section", role)
		}
		for _, need := range needed {
			if _, ok := needs[need]; !ok {
				t.Errorf("role %s needs %s, which the file does not declare", role, need)
			}
		}
	}
	for role, text := range sections {
		if got := personaStep.FindString(text); got != "" {
			t.Errorf("section %s names %q: a section names no persona and no step of one", role, got)
		}
	}
}

// TestCoreTeamNeeds shows what the needs of the core protocols ask of a team:
// each role that needs a lead fails the build of a team with no member that
// takes the role lead.
func TestCoreTeamNeeds(t *testing.T) {
	t.Parallel()
	noLead := "messages: null\nmembers:\n  lead: null\n"
	needs := func(member, protocol string) string {
		return "member " + member + ": protocol " + protocol + ": role " + member +
			" needs a member with the role lead, and the team has none; the need is in core:protocols/" +
			protocol + ".md"
	}
	cases := []struct {
		name, session string
		want          error
		text          string
	}{
		{name: "default-team"},
		{name: "no-reviewer", session: "members:\n  reviewer: null\n"},
		{name: "no-lead", session: "members:\n  lead: null\n", want: resolve.ErrHub},
		{
			name: "no-lead-no-messages", session: noLead,
			want: resolve.ErrRoleNeed, text: needs(developer, "brief-report"),
		},
		{
			name: "only-a-developer", session: noLead + "  reviewer: null\n",
			want: resolve.ErrRoleNeed, text: needs(developer, "brief-report"),
		},
		{
			name: "only-an-adversarial-reviewer",
			session: noLead + "  reviewer: null\n  developer: null\n" +
				"  adversarial-reviewer: {persona: core:personas/adversarial-reviewer}\n",
			want: resolve.ErrRoleNeed, text: needs(adversarial, "brief-report"),
		},
		{
			name: "only-a-reviewer", session: noLead + "  developer: null\n",
			want: resolve.ErrRoleNeed, text: needs(reviewer, "review-round"),
		},
	}
	compared := testutil.CountCases(t, 8)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			_, err := newFixture(t, nil).env.Team(defaultTeam, session(t, tc.session), vars())
			if !errors.Is(err, tc.want) {
				t.Fatalf("error %v, want %v", err, tc.want)
			}
			if tc.text != "" && err.Error() != tc.text {
				t.Errorf("error %q, want %q", err, tc.text)
			}
		})
	}
	// A member with the role member only, which needs no other role.
	t.Run("claude-alone", func(t *testing.T) {
		t.Parallel()
		defer compared()
		f := newFixture(t, map[string]string{
			soloPersona: "extends: core:personas/claude\n", teamTFile: soloTeamBody,
		})
		build(t, f, teamT, "")
	})
}
