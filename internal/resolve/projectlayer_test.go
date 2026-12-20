// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
// repository, and that each step number that they name is the step that they
// mean.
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

	// after returns the text of the prompt after mark, which holds a list.
	after := func(mark string) string {
		_, list, _ := strings.Cut(prompt, mark)
		return list
	}
	named := []struct {
		phrase string         // words of the trial rules that name steps
		times  int            // how often the trial rules have the phrase
		list   string         // the text whose numbered list has the steps
		steps  map[int]string // each step number and words of that step
	}{
		{
			"win over steps 3 and 4 above", 1, after("Do these steps for each task:"),
			map[int]string{3: "Check the output files of the members", 4: "Land the work only when the user asks."},
		},
		{
			"cleanup step 5", 2, after("\n### Cleanup\n"),
			map[int]string{5: "run `rm -f` on each file"},
		},
		{
			`step 2 of "Push and merge"`, 1, after("\n### Push and merge\n"),
			map[int]string{2: "`git push <remote> task/<task id>:<default branch>`"},
		},
		{
			"section 8.2 step 4 of `docs/80-development/50-process-feedback.md`", 1,
			designSection(t, "docs/80-development/50-process-feedback.md", "\n### 8.2 ", "\n### 8.3 "),
			map[int]string{4: "The steward adds a backlog row"},
		},
	}

	// A step number that no phrase of named holds is one that nothing checks.
	const wantNamed = 5
	if got := regexp.MustCompile(`(?i)\bsteps? \d`).FindAllString(trial, -1); len(got) != wantNamed {
		t.Errorf("the trial rules of the lead name steps %d times (%q), want %d", len(got), got, wantNamed)
	}

	comparedSteps := testutil.CountCases(t, 5)

	for _, r := range named {
		if got := strings.Count(trial, r.phrase); got != r.times {
			t.Errorf("the trial rules of the lead have %q %d times, want %d", r.phrase, got, r.times)
		}

		for n, has := range r.steps {
			t.Run(r.phrase+"/"+strconv.Itoa(n), func(t *testing.T) {
				t.Parallel()
				defer comparedSteps()

				if got := words(step(t, r.list, n)); !strings.Contains(got, has) {
					t.Errorf("step %d is %q, want the words %q", n, got, has)
				}
			})
		}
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
		"10. **Red run.**", "- Check 5, docs agree. Lesson `I-98`:", "- Check 6, same kind. Trial `I-100`:",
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
