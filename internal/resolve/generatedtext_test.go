// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"maps"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The phrases that mark the branches of the section Hand-offs.
const (
	branchNoMessages = "Members do not send messages."
	branchAlone      = "Your team has no other member."
	branchHub        = "The members of your team are"
	branchMember     = "Your team hands work over through"
)

// generatedCase is a team of TestGeneratedTextIsGeneral.
type generatedCase struct {
	name, ref string
	files     map[string]string
	// kinds counts the texts of the team by the extension of their file.
	kinds map[string]int
	// branches counts the prompts of the team by the branch of their section
	// Hand-offs.
	branches map[string]int
}

// generatedCases returns teams that cover each branch of the section
// Hand-offs, with members on core personas.
func generatedCases() []generatedCase {
	return []generatedCase{
		{
			name: "messages", ref: defaultTeam,
			kinds:    map[string]int{extMarkdown: 3, ".py": 3},
			branches: map[string]int{branchHub: 1, branchMember: 2},
		},
		{
			name: "messages off", ref: defaultTeam,
			files:    map[string]string{teamPatchFile: "patches: core:teams/default\nmessages: null\n"},
			kinds:    map[string]int{extMarkdown: 3},
			branches: map[string]int{branchNoMessages: 3},
		},
		{
			name: "lone member", ref: teamT,
			files: map[string]string{
				teamTFile: "name: t\nmembers:\n  lead: {persona: \"core:personas/lead\"}\nmessages: {hub: lead}\n",
			},
			kinds:    map[string]int{extMarkdown: 1},
			branches: map[string]int{branchAlone: 1},
		},
	}
}

// generatedTexts returns the text that agent-team writes for each member of
// team: the prompt, and the send-message hook of a member with recipients,
// which holds its reasons. The project root and the data folder of f are data,
// not text of agent-team, so their paths are replaced.
func generatedTexts(t *testing.T, f fixture, team *resolve.Team) fstest.MapFS {
	t.Helper()
	paths := strings.NewReplacer(f.root, "/project", f.env.DataDir, "/data")
	texts := fstest.MapFS{}
	for _, m := range team.Members {
		texts[m.Name+"/system-prompt.md"] = &fstest.MapFile{Data: []byte(paths.Replace(m.Prompt))}
		out, err := claude.Map(m, claude.Paths{SessionDir: "/session", MemberDir: "/session/" + m.Name})
		if err != nil {
			t.Fatal(err)
		}
		if out.Hook != nil {
			texts[m.Name+"/send-message.py"] = &fstest.MapFile{Data: out.Hook}
		}
	}
	return texts
}

// handoffsBranches counts the members of team by the branch of their section
// Hand-offs.
func handoffsBranches(t *testing.T, team *resolve.Team) map[string]int {
	t.Helper()
	branches := map[string]int{}
	for _, m := range team.Members {
		section := handoffsSection(t, m)
		for _, b := range []string{branchNoMessages, branchAlone, branchHub, branchMember} {
			if strings.Contains(section, b) {
				branches[b]++
			}
		}
	}
	return branches
}

// TestGeneratedTextIsGeneral checks that the text that agent-team writes for
// a member names no path, tool or convention of this repository, with the deny
// list of TestCoreLibraryIsGeneral (docs/20-config-generator.md, section 7.8).
func TestGeneratedTextIsGeneral(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	for _, tt := range generatedCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := newFixture(t, tt.files)
			team := build(t, f, tt.ref, "")
			if branches := handoffsBranches(t, team); !maps.Equal(branches, tt.branches) {
				t.Errorf("prompts by branch %v, want %v", branches, tt.branches)
			}
			deny := generalDeny()
			scan, err := scanGeneral(generatedTexts(t, f, team), deny, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkScanned(t, scan, deny, tt.kinds)
		})
	}
}
