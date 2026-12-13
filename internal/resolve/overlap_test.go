// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"cmp"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
)

// The members of the overlap cases.
const (
	adversarial    = "adversarial-reviewer"
	adversarialRef = "project:personas/adversarial-reviewer"
	// dashed is a name that ends with "-a", the name of another member.
	dashed      = "b-a"
	dashedBrief = "/*/brief-" + dashed + ".md"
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
	// homeDir and dataDir replace testHome and testData when they are not "".
	homeDir, dataDir string
}

// The home folder of the overlap cases, and the data folder in it.
const (
	testHome = "/home/u"
	testData = testHome + "/.local/share/agent-team"
)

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
			members: map[string]string{"a": "x", dashed: claudeRef},
			member:  "a", other: dashed, file: dashedBrief,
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

// homeOverlapCases are the teams with a rule in the home folder, and with a
// rule of the project, which the check does not read.
func homeOverlapCases() []overlapCase {
	return []overlapCase{
		{
			name:    "a home rule at any depth",
			rule:    "~/**/verdict-*-{{persona.name}}.md",
			members: map[string]string{reviewer: "x", adversarial: "x"},
			member:  reviewer, other: adversarial, file: "/**/verdict-1-adversarial-reviewer.md",
		},
		{
			name:    "a home rule with the path of the work folder",
			rule:    "~/.local/share/agent-team/work/**/verdict-*-{{persona.name}}.md",
			members: map[string]string{reviewer: "x", adversarial: "x"},
			member:  reviewer, other: adversarial, file: "/work/**/verdict-1-adversarial-reviewer.md",
		},
		{
			name:    "a home rule that reaches a brief",
			rule:    "~/**/*-{{persona.name}}.md",
			members: map[string]string{"a": "x", dashed: claudeRef},
			member:  "a", other: dashed, file: dashedBrief,
		},
		{
			name:    "a home rule with a wildcard above the work folder",
			rule:    "~/.local/*/agent-team/work/*/*/*/*-{{persona.name}}.md",
			members: map[string]string{"a": "x", dashed: claudeRef},
			member:  "a", other: dashed, file: dashedBrief,
		},
		{
			name:    "a home rule and a work folder outside the home folder",
			rule:    "~/**/*-{{persona.name}}.md",
			members: map[string]string{"a": "x", dashed: claudeRef},
			dataDir: "/srv/data/agent-team",
		},
		{
			name:    "a home rule and a home folder that is not absolute",
			rule:    "~/**/verdict-*-{{persona.name}}.md",
			members: map[string]string{reviewer: "x", adversarial: "x"},
			homeDir: "u",
		},
		{
			name:    "a rule of the project",
			rule:    "/**/*-{{persona.name}}.md",
			members: map[string]string{"a": "x", dashed: claudeRef},
		},
	}
}

// TestTeamFileOverlap checks that a team is refused when an allow rule that
// names its own member also matches a task file of another member.
func TestTeamFileOverlap(t *testing.T) {
	t.Parallel()
	for _, tt := range append(overlapCases(), homeOverlapCases()...) {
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
	f := newFixture(t, files)
	f.env.HomeDir = cmp.Or(tt.homeDir, testHome)
	f.env.DataDir = cmp.Or(tt.dataDir, testData)
	return f.env.Team(teamT, "", vars())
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
	defaults := []string{lead, "developer", reviewer, adversarial, "process-steward"}
	added := []string{"developer-2", "reviewer-2", "adversarial-reviewer-2", "process-steward-2"}
	for _, tt := range []struct {
		name, session string
		members       []string
		compared      int
	}{{"default", "", defaults, 5}, {"second members", second, slices.Concat(defaults, added), 9}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team := build(t, newFixture(t, maps.Clone(files)), defaultTeam, tt.session)
			// The team file of the repository may have more members.
			compared := 0
			for _, name := range tt.members {
				member(t, team, name)
				compared++
			}
			if compared == 0 || compared != tt.compared {
				t.Errorf("compared %d members, want %d", compared, tt.compared)
			}
		})
	}
}
