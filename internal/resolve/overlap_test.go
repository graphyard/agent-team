// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
)

// The members of the overlap cases.
const (
	adversarial    = "adversarial-reviewer"
	adversarialRef = "project:personas/adversarial-reviewer"
)

// soloPatch is a persona that allows one Edit rule.
func soloPatch(rule string) string {
	return "extends: core:personas/claude\ntools:\n  allow:\n    - \"Edit(" + rule + ")\"\n"
}

// overlapCase is one team of TestTeamFileOverlap.
type overlapCase struct {
	name string
	// rule is the Edit pattern of the persona x.
	rule string
	// members maps each member to its persona.
	members map[string]string
	// member and other are the two members of the error, "" for none.
	member, other string
	// file is the end of the file of the error.
	file string
}

func overlapCases() []overlapCase {
	const work = "/{{team.work_dir}}/*/"
	return []overlapCase{
		{
			name:    "one name ends the other",
			members: map[string]string{reviewer: adversarialRef, adversarial: adversarialRef},
			member:  reviewer, other: adversarial, file: "/*/verdict-1-adversarial-reviewer.md",
		},
		{
			name:    "a verdict rule and a member without verdicts",
			members: map[string]string{reviewer: adversarialRef, "x-reviewer": "core:personas/developer"},
		},
		{
			name:    "the report of a member",
			rule:    work + "*-{{persona.name}}.md",
			members: map[string]string{"a": "x", "b-a": claudeRef},
			member:  "a", other: "b-a", file: "/*/brief-b-a.md",
		},
		{
			name:    "a rule at any depth",
			rule:    "*{{ persona.name }}.md",
			members: map[string]string{"a": "x", "ba": claudeRef},
			member:  "a", other: "ba", file: "/*/brief-ba.md",
		},
		{
			name:    "a character class",
			rule:    "**/repor[t]-?{{persona.name}}.md",
			members: map[string]string{"a": "x", "ba": claudeRef},
			member:  "a", other: "ba", file: "/*/report-ba.md",
		},
		{
			name:    "a probes folder of another member",
			rule:    "**/*-{{persona.name}}.md",
			members: map[string]string{"a": "x", "c": adversarialRef},
			member:  "a", other: "c", file: "/*/probes-c/**/*",
		},
		{
			name:    "a rule that names no member",
			rule:    work + "*.md",
			members: map[string]string{"a": "x", "b": "x"},
		},
		{
			name:    "a rule outside the work folder",
			rule:    "~/notes/*{{persona.name}}.md",
			members: map[string]string{"a": "x", "ba": claudeRef},
		},
		{
			name:    "names that do not overlap",
			rule:    work + "verdict-*-{{persona.name}}.md",
			members: map[string]string{"a": "x", "a-2": "x"},
		},
	}
}

// TestTeamFileOverlap checks that a team is refused when an allow rule that
// names its own member also matches a task file of another member.
func TestTeamFileOverlap(t *testing.T) {
	t.Parallel()
	for _, tt := range overlapCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := overlapTeam(t, &tt)
			if tt.member != "" {
				checkOverlapError(t, &tt, err)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(team.Members) != len(tt.members) {
				t.Errorf("%d members, want %d", len(team.Members), len(tt.members))
			}
		})
	}
}

// overlapTeam resolves the team of tt.
func overlapTeam(t *testing.T, tt *overlapCase) (*resolve.Team, error) {
	t.Helper()
	files := layerFiles(t)
	if tt.rule != "" {
		files[soloPersona] = soloPatch(tt.rule)
	}
	lines := make([]string, 0, len(tt.members))
	for name, ref := range tt.members {
		lines = append(lines, "  "+name+": {persona: "+ref+"}")
	}
	files[teamTFile] = "name: t\nmembers:\n" + strings.Join(lines, "\n") + "\n"
	return newFixture(t, files).env.Team(teamT, "", vars())
}

// checkOverlapError checks that err is the error of tt.
func checkOverlapError(t *testing.T, tt *overlapCase, err error) {
	t.Helper()
	var overlap *resolve.FileOverlapError
	if !errors.Is(err, resolve.ErrFileOverlap) || !errors.As(err, &overlap) {
		t.Fatalf("err = %v, want a *FileOverlapError", err)
	}
	if overlap.Member != tt.member || overlap.Other != tt.other || !strings.HasSuffix(overlap.File, tt.file) {
		t.Errorf("overlap = %+v, want %s on %s of %s", *overlap, tt.member, tt.file, tt.other)
	}
	want := "members " + tt.member + " and " + tt.other + ": the allow rule \"" + overlap.Rule +
		"\" of " + tt.member + " also matches " + overlap.File + ", a task file of " + tt.other +
		", so " + tt.member + " can change it without a question; rename one of the two members"
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

// TestRepositoryTeamHasNoFileOverlap resolves the default team of this
// repository, alone and with a second member on each project persona.
func TestRepositoryTeamHasNoFileOverlap(t *testing.T) {
	t.Parallel()
	files := layerFiles(t)
	teams := os.DirFS(filepath.Join("..", "..", ".agent-team"))
	body, err := fs.ReadFile(teams, defaultFile)
	if err != nil {
		t.Fatal(err)
	}
	files[defaultFile] = string(body)
	const second = "members:\n" +
		"  developer-2: {persona: core:personas/developer}\n" +
		"  reviewer-2: {persona: core:personas/reviewer}\n" +
		"  adversarial-reviewer-2: {persona: project:personas/adversarial-reviewer}\n" +
		"  process-steward-2: {persona: project:personas/process-steward}\n"
	for _, tt := range []struct {
		name, session string
		members       int
	}{{"default", "", 5}, {"second members", second, 9}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team := build(t, newFixture(t, maps.Clone(files)), defaultTeam, tt.session)
			if len(team.Members) != tt.members {
				t.Errorf("%d members, want %d", len(team.Members), tt.members)
			}
		})
	}
}
