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
		briefProtocol: {
			roles: map[string][]string{mLead: nil, "member": nil, mDev: needsLead},
		},
		reviewProtocol: {
			roles:  map[string][]string{mLead: nil, mReview: needsLead},
			limits: map[string]int{"plan_rounds": 3, "code_rounds": 3},
		},
		verdictProtocol: {
			roles:  map[string][]string{mLead: nil, adversarial: needsLead},
			limits: map[string]int{"no_merge_verdicts": 2},
		},
		designProtocol: {
			roles: map[string][]string{mLead: nil, mReview: needsLead, adversarial: needsLead},
		},
		exceptionProtocol: {
			roles: map[string][]string{mLead: nil, mDev: needsLead, mReview: needsLead},
		},
		"protocols/design-file.md": {
			roles: map[string][]string{mLead: nil, architect: needsLead, mDev: needsLead, adversarial: needsLead},
		},
	}
	files, err := fs.Glob(corelib.FS, "protocols/*")
	if err != nil {
		t.Fatal(err)
	}
	if names := slices.Sorted(maps.Keys(want)); !slices.Equal(files, names) {
		t.Fatalf("the core protocols = %v, want %v", files, names)
	}
	compared := testutil.CountCases(t, 6)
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
// the review rounds and of the verdicts, and that a file of the project changes
// one of them.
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
			map[string]string{reviewProtocol: "---\nlimits: {code_rounds: 5}\n---\n"},
			"has 3 rounds for the plan, or 5 rounds for the code,",
		},
		{"core-verdict-limit", nil, "When the count is 2 or more, ask the user"},
		{
			"project-verdict-limit",
			map[string]string{verdictProtocol: "---\nlimits: {no_merge_verdicts: 4}\n---\n"},
			"When the count is 4 or more, ask the user",
		},
	}
	compared := testutil.CountCases(t, 4)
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

// readProtocol returns the protocol of the core library in file.
func readProtocol(t *testing.T, file string) resolve.ProtocolFile {
	t.Helper()
	data, err := fs.ReadFile(corelib.FS, file)
	if err != nil {
		t.Fatal(err)
	}
	protocol, err := resolve.ReadProtocol(string(data), file)
	if err != nil {
		t.Fatal(err)
	}
	return protocol
}

// checkCoreProtocol checks that the core protocol file declares the roles of
// want with their needs and its limits, that each role has a section, that each
// need names a role of the file and that no section names a persona or a step.
func checkCoreProtocol(t *testing.T, file string, want coreProtocol) {
	t.Helper()
	protocol := readProtocol(t, file)
	if !maps.EqualFunc(protocol.Roles, want.roles, slices.Equal) {
		t.Errorf("roles = %v, want %v", protocol.Roles, want.roles)
	}
	if !maps.Equal(protocol.Limits, want.limits) {
		t.Errorf("limits = %v, want %v", protocol.Limits, want.limits)
	}
	for role, needed := range protocol.Roles {
		if protocol.Texts[role] == "" {
			t.Errorf("role %s has no section", role)
		}
		for _, need := range needed {
			if _, ok := protocol.Roles[need]; !ok {
				t.Errorf("role %s needs %s, which the file does not declare", role, need)
			}
		}
	}
	for role, text := range protocol.Texts {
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
	// Each role of a core protocol has the name of its persona, and needs the
	// role lead.
	needs := func(member, protocol string) string {
		return roleNeed(member, protocol, member, mLead)
	}
	cases := []struct {
		name, session string
		want          error
		text          string
	}{
		{name: "default-team"},
		{name: "no-reviewer", session: "members:\n  reviewer: null\n"},
		{name: "no-adversarial-reviewer", session: "members:\n  adversarial-reviewer: null\n"},
		{name: "no-lead", session: "members:\n  lead: null\n", want: resolve.ErrHub},
		{
			name: "no-lead-no-messages", session: noLead,
			want: resolve.ErrRoleNeed, text: needs(adversarial, "merge-verdict"),
		},
		{
			name: "only-a-developer", session: noLead + "  reviewer: null\n  adversarial-reviewer: null\n",
			want: resolve.ErrRoleNeed, text: needs(developer, "brief-report"),
		},
		{
			name:    "only-an-adversarial-reviewer",
			session: noLead + "  reviewer: null\n  developer: null\n",
			want:    resolve.ErrRoleNeed, text: needs(adversarial, "merge-verdict"),
		},
		{
			name: "only-a-reviewer", session: noLead + "  developer: null\n  adversarial-reviewer: null\n",
			want: resolve.ErrRoleNeed, text: needs(reviewer, "red-run-exception"),
		},
	}
	compared := testutil.CountCases(t, 10)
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
	// A member with the developer section of the exception only, so that no
	// other protocol asks for the lead.
	t.Run("only-the-exception-of-a-developer", func(t *testing.T) {
		t.Parallel()
		defer compared()
		f := newFixture(t, map[string]string{
			soloPersona: "extends: core:personas/claude\nprompt: " +
				includeText("core:"+exceptionProtocol+"#developer") + "\n",
			teamTFile: soloTeamBody,
		})
		_, err := f.env.Team(teamT, "", vars())
		want := roleNeed("solo", "red-run-exception", developer, mLead)
		if !errors.Is(err, resolve.ErrRoleNeed) || err.Error() != want {
			t.Errorf("error %v, want %q", err, want)
		}
	})
}

// useOwnLead gives the default team the lead persona soloPersona.
const useOwnLead = "members:\n  lead: {persona: project:personas/x}\n"

// TestCoreNeedsOfProjectPersonas shows what a project with personas of its own
// sees when it gets the protocols merge-verdict (ADR 0049, "Upgrade of a
// project") and task-design (ADR 0050).
func TestCoreNeedsOfProjectPersonas(t *testing.T) {
	t.Parallel()
	// A project whose own lead persona has the roles of the core before the
	// protocol merge-verdict, without and with the two new includes, and one whose
	// own persona takes the role adversarial-reviewer from the protocol that had
	// it.
	ownLead := "extends: core:personas/claude\nprompt: |\n  " + includeOf("core:"+briefProtocol+"#lead") +
		"\n\n  " + includeOf("core:"+reviewProtocol+"#lead") +
		"\n\n  " + includeOf("core:"+exceptionProtocol+"#lead") + "\n"
	withVerdict := ownLead + "\n  " + includeOf("core:"+verdictProtocol+"#lead") + "\n"
	judge := "extends: core:personas/claude\nprompt: |\n  " +
		includeOf("core:"+briefProtocol+"#"+adversarial) + "\n"
	compared := testutil.CountCases(t, 5)
	for _, tc := range []struct{ name, persona, session, text string }{
		{
			"own-lead", ownLead, useOwnLead,
			roleNeed(adversarial, "merge-verdict", adversarial, mLead),
		},
		{
			"own-lead-and-no-verdict", ownLead,
			useOwnLead + "  adversarial-reviewer: null\n",
			roleNeed(mReview, "task-design", mReview, mLead),
		},
		{
			"own-lead-with-the-verdict", withVerdict, useOwnLead,
			roleNeed(adversarial, "task-design", adversarial, mLead),
		},
		{
			"own-lead-with-both", withVerdict + "\n  " + includeOf("core:"+designProtocol+"#lead") + "\n",
			useOwnLead, "",
		},
		{
			"role-that-moved", judge, "members:\n  judge: {persona: project:personas/x}\n",
			"the file has no section for role " + adversarial,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := newFixture(t, map[string]string{soloPersona: tc.persona})
			_, err := f.env.Team(defaultTeam, session(t, tc.session), vars())
			checkErr(t, err, tc.text)
		})
	}
}
