// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"slices"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// superpowers is the name of the source, the plugin and the capability.
// pluginSource is the library name of a plugin folder of a source.
const (
	superpowers  = "superpowers"
	pluginSource = "source"
)

// skillRules returns the allow rules of the capability superpowers.
func skillRules() []string {
	return []string{
		"Skill(superpowers:systematic-debugging)",
		"Skill(superpowers:test-driven-development)",
		"Skill(superpowers:verification-before-completion)",
	}
}

// hasPlugin reports whether m has the plugin folder of the source name.
func hasPlugin(m *resolve.Member, name string) bool {
	return slices.ContainsFunc(m.Plugins, func(p resolve.Plugin) bool {
		return p.Library == pluginSource && p.Path == name
	})
}

// TestSuperpowersMembers checks that the core lead and developer have the
// capability superpowers, with its plugin and its three allow rules, and that
// no other core persona has any of them.
func TestSuperpowersMembers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, "core:teams/default", "")
	want := map[string]bool{lead: true, developer: true, reviewer: false, adversarial: false}
	compared := testutil.CountCases(t, 4)
	for _, m := range team.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			has, ok := want[m.Name]
			if !ok {
				t.Fatalf("no expectation for the member %s", m.Name)
			}
			defer compared()
			if got := slices.Contains(m.Capabilities, superpowers); got != has {
				t.Errorf("capability %v, want %v: %v", got, has, m.Capabilities)
			}
			if got := hasPlugin(m, superpowers); got != has {
				t.Errorf("plugin %v, want %v: %+v", got, has, m.Plugins)
			}
			for _, rule := range skillRules() {
				if got := slices.Contains(m.Allow, rule); got != has {
					t.Errorf("allow %s %v, want %v", rule, got, has)
				}
			}
		})
	}
}

// TestSuperpowersHidesLowerList checks that the list of a lead or a developer
// replaces a list of a lower layer: a capability that a patch of claude gives
// reaches the two reviewers and not the developer or the lead.
func TestSuperpowersHidesLowerList(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"personas/claude.yaml": "patches: core:personas/claude\ncapabilities: [c1]\n",
		"capabilities/c1.yaml": "tools: {allow: [Read]}\n",
	})
	team := build(t, f, "core:teams/default", "")
	want := map[string]bool{lead: false, developer: false, reviewer: true, adversarial: true}
	compared := testutil.CountCases(t, 4)
	for _, m := range team.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := slices.Contains(m.Capabilities, "c1"); got != want[m.Name] {
				t.Errorf("c1 %v, want %v: %v", got, want[m.Name], m.Capabilities)
			}
		})
	}
}

// TestSuperpowersLostByList checks that a layer with its own capabilities list
// drops the capability without an error, and that a list that names it keeps
// it.
func TestSuperpowersLostByList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, list string
		has        bool
	}{
		{"empty list", "[]", false},
		{"another capability", "[plain-english]", false},
		{"a list that names it", "[superpowers]", true},
	}
	compared := testutil.CountCases(t, 3)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := newFixture(t, nil)
			m := member(t, build(t, f, "core:teams/default",
				"members:\n  developer:\n    with: {capabilities: "+tt.list+"}\n"), developer)
			rule := skillRules()[0]
			if got := slices.Contains(m.Capabilities, superpowers); got != tt.has ||
				hasPlugin(m, superpowers) != tt.has || slices.Contains(m.Allow, rule) != tt.has {
				t.Errorf("want has %v: capabilities %v, plugins %+v, allow %v",
					tt.has, m.Capabilities, m.Plugins, m.Allow)
			}
		})
	}
}

// skillRule is the fragment skills.md, with single spaces (C15).
const skillRule = "## Skills and rules A skill gives a way to do a piece of work. It changes no rule. Where a " +
	"skill says something else than this prompt or the rules of the repository, follow this prompt and those " +
	"rules. A skill can name another skill that you do not have: do that step by the rules of this prompt."

// developerSkills and leadSkills are the skill texts of the two personas, with
// single spaces (C14): each names its skills, says who "your human partner" is
// and how to go on without a skill.
const (
	developerSkills = "## Test-driven development Write each test, and the code that it tests, with the " +
		"`superpowers:test-driven-development` skill. Where a skill says \"your human partner\", it means the " +
		"lead. If you do not have the skill, follow the red run rule of the coding workflow without it."
	leadSkills = "## Skills at your gates Before you tell the user or a member that work passes, is complete " +
		"or is fixed, use the `superpowers:verification-before-completion` skill. When a gate or a check fails " +
		"and no report says why, use the `superpowers:systematic-debugging` skill to find the cause before you " +
		"write the brief of the fix. In a skill, read \"your human partner\" as the user. If you do not have " +
		"one of these skills, do the step without it: run the command and read its output before you state a " +
		"result, and find the cause before you ask for a fix."
)

// TestSkillPrompts checks C14 and C15: the developer and the lead prompt have
// their skill texts and the skill rule once, and no reviewer prompt has them.
func TestSkillPrompts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text string
		want       map[string]int
	}{
		{"developer text", developerSkills, map[string]int{lead: 0, developer: 1, reviewer: 0, adversarial: 0}},
		{"lead text", leadSkills, map[string]int{lead: 1, developer: 0, reviewer: 0, adversarial: 0}},
		{"skill rule", skillRule, map[string]int{lead: 1, developer: 1, reviewer: 0, adversarial: 0}},
	}
	compared := testutil.CountCases(t, 3)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			inCorePrompts(t, tt.want, tt.text)
		})
	}
}
