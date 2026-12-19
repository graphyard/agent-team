// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// projectTeam is the team file of the project layer of this repository.
const projectTeam = "teams/default.yaml"

// buildProjectLayer builds the core default team with the project layer of this
// repository, whose team file patches it. It returns the files of the layer too.
func buildProjectLayer(t *testing.T) (map[string]string, *resolve.Team) {
	t.Helper()

	files := layerFiles(t)

	team, err := os.ReadFile(filepath.Join(layerDir(), projectTeam))
	if err != nil {
		t.Fatal(err)
	}

	files[projectTeam] = string(team)

	return files, build(t, newFixture(t, files), defaultTeam, "")
}

// TestTrialRulesNameCoreSections checks that each section that the trial rules
// of the lead name by its heading is in the prompt of the lead of this
// repository.
func TestTrialRulesNameCoreSections(t *testing.T) {
	t.Parallel()

	files, team := buildProjectLayer(t)
	trial := words(files["personas/lead-trial.yaml"])
	prompt := member(t, team, lead).Prompt
	compared := testutil.CountCases(t, 3)

	for _, name := range []string{"Briefs and reports", "Review round", "Push and merge"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if !strings.Contains(trial, `"`+name+`"`) {
				t.Errorf("the trial rules of the lead do not name %q", name)
			}

			if got := strings.Count(prompt, "\n### "+name+"\n"); got != 1 {
				t.Errorf("the prompt of the lead has the heading %q %d times, want 1", name, got)
			}
		})
	}
}

// TestProjectPatchesBuild checks A22: the project layer of this repository
// (its personas, fragments and team) builds on the core library, the developer
// has the core definition of done once and only the project parts of it in its
// patch, the reviewer has the round rule of the core once and its own finding
// IDs, and the lead has the guidance for DEPENDENTS.
func TestProjectPatchesBuild(t *testing.T) {
	t.Parallel()

	_, built := buildProjectLayer(t)

	const wantMembers = 6
	if len(built.Members) != wantMembers {
		t.Fatalf("the team has %d members, want %d", len(built.Members), wantMembers)
	}

	developerMarks := []string{
		"10. **Red run.**", "- Check 5, docs agree. Trial `I-98`:", "- Check 6, same kind. Trial `I-100`:",
		"`sh scripts/same-kind.sh '<pattern>'`", "`sh scripts/check-messages.sh <remote>/<default branch>`",
	}
	marks := map[string][]string{
		developer:     developerMarks,
		"developer-2": developerMarks,
		reviewer: {
			"Write each new round of your output file as a new level-2 section",
			"Review rounds: give each finding the ID",
		},
		lead: {
			"23. Dependents of a brief", "`agent-team explain --member <member>`",
			"passes the \"General core\" check",
		},
	}
	compared := testutil.CountCases(t, wantMembers)

	for _, m := range built.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			prompt := words(m.Prompt)
			if strings.Contains(prompt, "{{") {
				t.Errorf("the prompt of %s has an unexpanded variable", m.Name)
			}

			for _, s := range marks[m.Name] {
				if got := strings.Count(prompt, s); got != 1 {
					t.Errorf("the prompt of %s has %q %d times, want 1", m.Name, s, got)
				}
			}
		})
	}

	if strings.Contains(words(member(t, built, developer).Prompt), "Definition of done (trial)") {
		t.Error("the developer prompt has the trial text of the definition of done")
	}
}
