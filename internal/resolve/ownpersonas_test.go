// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

const (
	guidePage = "docs/07-user-guide.md"
	// ownLeadStart is the start of the part of the user guide for a project with its
	// own lead persona. It ends at the next section.
	ownLeadStart = "\nIf your project has its own lead persona"
	ownLeadEnd   = "\n## Project layout"
)

// protocolsWith returns the core protocols, as paths below library/, that have a
// role for which holds is true.
func protocolsWith(t *testing.T, holds func(role string, needs []string) bool) []string {
	t.Helper()
	files, err := fs.Glob(corelib.FS, "protocols/*.md")
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(files, func(file string) bool {
		for role, needs := range readProtocol(t, file).Roles {
			if holds(role, needs) {
				return false
			}
		}
		return true
	})
}

// TestPagesNameRoleSections checks the pages that tell a project which sections a
// persona of its own includes: each page names the section of each core protocol
// that the persona needs.
func TestPagesNameRoleSections(t *testing.T) {
	t.Parallel()
	hasRole := func(want string) func(string, []string) bool {
		return func(role string, _ []string) bool { return role == want }
	}
	asksForLead := func(role string, needs []string) bool {
		return (role == mReview || role == adversarial) && slices.Contains(needs, mLead)
	}
	const (
		design      = "docs/20-config-generator.md"
		designStart = "\nA persona of a project that reviews includes"
		designEnd   = "\n#### A worked example"
	)
	cases := []struct {
		name, page, start, end, section string
		holds                           func(role string, needs []string) bool
		want                            int
	}{
		{"the lead of the guide", guidePage, ownLeadStart, ownLeadEnd, mLead, asksForLead, 4},
		{
			"the reviewer of the guide", guidePage, "\nThe built-in personas include their roles.",
			"\nThe review round has limits", mReview, hasRole(mReview), 3,
		},
		{"the reviewer of the design", design, designStart, designEnd, mReview, hasRole(mReview), 3},
		{
			"the adversarial reviewer of the design", design, designStart, designEnd, adversarial,
			hasRole(adversarial), 2,
		},
	}
	compared := testutil.CountCases(t, 12)
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			part := testutil.PagePart(t, tt.page, tt.start, tt.end)
			files := protocolsWith(t, tt.holds)
			if len(files) != tt.want {
				t.Errorf("%d protocols %v, want %d", len(files), files, tt.want)
			}
			for _, file := range files {
				compared()
				if include := "core:" + file + "#" + tt.section; !strings.Contains(part, include) {
					t.Errorf("%s from %q does not name %s", tt.page, tt.start, include)
				}
			}
		})
	}
}

// TestGuideOwnLeadBuilds checks that the default team builds with a lead persona
// that has the includes of the user guide, and that it needs each one.
func TestGuideOwnLeadBuilds(t *testing.T) {
	t.Parallel()
	part := testutil.PagePart(t, guidePage, ownLeadStart, ownLeadEnd)
	matches, err := resolve.IncludeMatches(part, guidePage)
	if err != nil {
		t.Fatal(err)
	}
	includes := make([]string, len(matches))
	for i, m := range matches {
		includes[i] = includeOf(m.Path)
	}
	teamErr := func(t *testing.T, includes []string) error {
		t.Helper()
		persona := "extends: core:personas/claude\nprompt: |\n  Lead.\n\n  " + strings.Join(includes, "\n\n  ") + "\n"
		f := newFixture(t, map[string]string{soloPersona: persona})
		_, err := f.env.Team(defaultTeam, session(t, useOwnLead), vars())
		return err
	}
	checkErr(t, teamErr(t, includes), "")
	compared := testutil.CountCases(t, 5)
	for i, include := range includes {
		t.Run(include, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkErr(t, teamErr(t, slices.Concat(includes[:i], includes[i+1:])), "needs a member with the role lead")
		})
	}
}
