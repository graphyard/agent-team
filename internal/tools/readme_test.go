// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"encoding/json"
	"regexp"
	"slices"
	"testing"
)

// teamKill matches a line of the stop step of the README.
var teamKill = regexp.MustCompile(`(?m)^\s*team kill (\S+)\s*$`)

// namesLoop matches the head of the loop that reads the member names from
// members.json: "for <var> in $(jq -r '.members[].name' ...); do".
var namesLoop = regexp.MustCompile(`(?m)^\s*for \w+ in \$\(jq -r '\.members\[\]\.name' [^)]*\); do$`)

// builtMember and builtMembers are the parts of members.json that the README
// test reads.
type builtMember struct {
	Name string `json:"name"`
}

type builtMembers struct {
	Members []builtMember `json:"members"`
}

// stopsEveryMember reports whether the stop step of readme kills each member
// of members: it has a line "team kill <name>" for each member and for no
// other name, or its only such line kills a shell variable and the README
// has the loop over the member names of members.json.
func stopsEveryMember(readme string, members []string) bool {
	kills := teamKill.FindAllStringSubmatch(readme, -1)
	if len(kills) == 0 {
		return false
	}

	var names []string

	for _, k := range kills {
		if k[1][0] == '$' || k[1][0] == '"' {
			return len(kills) == 1 && namesLoop.MatchString(readme)
		}

		names = append(names, k[1])
	}

	slices.Sort(names)

	want := slices.Sorted(slices.Values(members))

	return slices.Equal(names, want)
}

func TestStopsEveryMember(t *testing.T) {
	t.Parallel()

	members := []string{"lead", "developer", "reviewer", "adversarial-reviewer"}
	tests := []struct {
		name, readme string
		want         bool
	}{
		{"a line for each member", "team kill lead\nteam kill developer\nteam kill reviewer\n" +
			"team kill adversarial-reviewer\n", true},
		{"a member missing", "team kill lead\nteam kill developer\nteam kill reviewer\n", false},
		{"a name that is no member", "team kill lead\nteam kill developer\nteam kill reviewer\n" +
			"team kill adversarial-reviewer\nteam kill tester\n", false},
		{
			"a loop over the names of members.json",
			"for n in $(jq -r '.members[].name' m.json); do\n   team kill \"$n\"\ndone\n", true,
		},
		{
			"a loop that does not read the names",
			"for n in $(jq -r '.members[].args' m.json); do\n   team kill \"$n\"\ndone\n", false,
		},
		{"the names are read elsewhere", "jq -r '.members[].name' m.json\nteam kill \"$n\"\n", false},
		{"no kill", "team server stop\n", false},
	}
	compared := countCases(t, 7)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if got := stopsEveryMember(tt.readme, members); got != tt.want {
				t.Errorf("stopsEveryMember = %v, want %v", got, tt.want)
			}
		})
	}
}

// goldenMembers is the members.json of the golden session of the core team.
const goldenMembers = repoRoot + "/internal/session/testdata/golden/core-only/herdr/members.json"

// TestReadmeStopsTheDefaultTeam checks that the stop step of the README kills
// each member of the core team default.
func TestReadmeStopsTheDefaultTeam(t *testing.T) {
	t.Parallel()

	// The golden session of the core team is written by the build, so its
	// members.json is the one that a user of the README reads.
	var built builtMembers

	err := json.Unmarshal([]byte(readText(t, goldenMembers)), &built)
	if err != nil {
		t.Fatal(err)
	}

	members := make([]string, 0, len(built.Members))

	for _, m := range built.Members {
		members = append(members, m.Name)
	}

	if len(members) == 0 {
		t.Fatal("members.json has no member")
	}

	if !stopsEveryMember(readText(t, repoRoot+"/"+readmeName), members) {
		t.Errorf("the stop step of README.md does not kill each member of the default team %q", members)
	}
}
