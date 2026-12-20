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
	team := build(t, f, "core:teams/default", withAdversarial)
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
// reaches the reviewer and not the developer or the lead.
func TestSuperpowersHidesLowerList(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"personas/claude.yaml": "patches: core:personas/claude\ncapabilities: [c1]\n",
		"capabilities/c1.yaml": "tools: {allow: [Read]}\n",
	})
	team := build(t, f, "core:teams/default", "")
	want := map[string]bool{lead: false, developer: false, reviewer: true}
	compared := testutil.CountCases(t, 3)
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
