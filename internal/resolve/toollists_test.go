// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	soloName   = "solo"
	lowRef     = "personas/low.yaml"
	allowKey   = "tools.allow"
	denyKey    = "tools.deny"
	removeRead = "{allow: {remove: [Read]}}"
)

// lowPersona returns a persona that sets the tools value tools on top of the
// core base persona, which has no tool lists. An empty tools sets none.
func lowPersona(tools string) string {
	body := "extends: core:personas/base\n" + leadHead
	if tools != "" {
		body += "tools: " + tools + "\n"
	}
	return body
}

// stack returns a project whose member solo has a persona that sets the tools
// value change over the lists of lower, and over the session file layer over.
func stack(t *testing.T, lower, change string) fixture {
	t.Helper()
	upper := "extends: low\n"
	if change != "" {
		upper += "tools: " + change + "\n"
	}
	return newFixture(t, map[string]string{lowRef: lowPersona(lower), soloPersona: upper, teamTFile: soloTeamBody})
}

// lists returns a tools value with the allow and deny lists; a nil list is
// left out.
func lists(allow, deny []string) map[string]any {
	out := map[string]any{}
	if allow != nil {
		out[keyAllow] = anys(allow...)
	}
	if deny != nil {
		out[keyDeny] = anys(deny...)
	}
	return out
}

func TestToolListChange(t *testing.T) {
	t.Parallel()
	const lower = "{allow: [Read, Grep, Glob], deny: [Agent, Write]}"
	base := []string{toolRead, toolGrep, toolGlob}
	baseDeny := []string{toolAgent, toolWrite}
	tests := []struct {
		name, lower, change, session string
		want                         any // the merged tools value; nil when absent
	}{
		{
			name: "add and remove keep the order", lower: lower,
			change: "{allow: {add: [Edit], remove: [Grep]}, deny: {add: [WebSearch], remove: [Agent]}}",
			want:   lists([]string{toolRead, toolGlob, toolEdit}, []string{toolWrite, toolSearch}),
		},
		{
			name: "add of an entry of the lower list", lower: lower, change: "{allow: {add: [Grep, Edit]}}",
			want: lists([]string{toolRead, toolGrep, toolGlob, toolEdit}, baseDeny),
		},
		{
			name: "add of an entry twice", lower: lower, change: "{allow: {add: [Edit, Edit]}}",
			want: lists([]string{toolRead, toolGrep, toolGlob, toolEdit}, baseDeny),
		},
		{
			name: "remove matches exact text", lower: `{allow: ["Bash(git:*)", "Bash(git status:*)"]}`,
			change: `{allow: {remove: ["Bash(git:*)"]}}`,
			want:   lists([]string{"Bash(git status:*)"}, nil),
		},
		{
			name: "remove matches before variables", lower: `{allow: ["Read({{repo.path}}/**)", Grep]}`,
			change: `{allow: {remove: ["Read({{repo.path}}/**)"]}}`,
			want:   lists([]string{toolGrep}, nil),
		},
		{
			name: "remove takes each copy", lower: "{allow: [Read, Grep, Read]}", change: removeRead,
			want: lists([]string{toolGrep}, nil),
		},
		{
			name: "remove of an entry twice", lower: lower, change: "{deny: {remove: [Agent, Agent]}}",
			want: lists(base, []string{toolWrite}),
		},
		{
			name: "remove of each entry leaves an empty list", lower: "{allow: [Read]}",
			change: removeRead, want: map[string]any{keyAllow: []any{}},
		},
		{
			name: "add without a lower list", lower: "{deny: [Agent]}", change: "{allow: {add: [Read]}}",
			want: lists([]string{toolRead}, []string{toolAgent}),
		},
		{name: "add without tools below", change: "{deny: {add: [Agent]}}", want: lists(nil, []string{toolAgent})},
		{name: "empty map", lower: lower, change: "{allow: {}, deny: {}}", want: lists(base, baseDeny)},
		{name: "empty add", lower: lower, change: "{allow: {add: []}}", want: lists(base, baseDeny)},
		{name: "empty remove", lower: lower, change: "{deny: {remove: []}}", want: lists(base, baseDeny)},
		{
			name: "null add and remove", lower: lower, change: "{allow: {add: null, remove: null}}",
			want: lists(base, baseDeny),
		},
		{name: "empty map without a lower list", change: "{allow: {}}", want: map[string]any{}},
		{name: "empty add without a lower list", change: "{allow: {add: [], remove: []}}", want: map[string]any{}},
		{name: "null removes the list", lower: lower, change: "{allow: null}", want: lists(nil, baseDeny)},
		{name: "null removes the tools", lower: lower, change: "null", want: nil},
		{
			name: "plain list replaces", lower: lower, change: "{allow: [Edit]}",
			want: lists([]string{toolEdit}, baseDeny),
		},
		{
			name: "plain list above a map", lower: lower, change: "{allow: {add: [Edit]}}",
			session: "members:\n  solo:\n    with: {tools: {allow: [WebSearch]}}\n",
			want:    lists([]string{toolSearch}, baseDeny),
		},
	}
	compared := testutil.CountCases(t, 20)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team := build(t, stack(t, tt.lower, tt.change), teamT, tt.session)
			if got := member(t, team, soloName).Persona["tools"]; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("tools = %#v, want %#v", got, tt.want)
			}
			compared()
		})
	}
}

func TestToolListChangeError(t *testing.T) {
	t.Parallel()
	const (
		lower = "{allow: [Read], deny: [Agent]}"
		at    = "member solo: project:personas/x.yaml: "
	)
	tests := []struct {
		name, lower, change string
		want                resolve.ListChangeError
		message             string
	}{
		{
			"remove of a missing allow entry", lower, "{allow: {remove: [Grep]}}",
			resolve.ListChangeError{Kind: resolve.ListChangeMissing, Key: allowKey, Rule: toolGrep},
			at + "tools.allow: cannot remove Grep: the lower layers do not have it",
		},
		{
			"remove of a missing deny entry", lower, "{deny: {remove: [Write]}}",
			resolve.ListChangeError{Kind: resolve.ListChangeMissing, Key: denyKey, Rule: toolWrite},
			at + "tools.deny: cannot remove Write: the lower layers do not have it",
		},
		{
			"remove without a lower list", "{deny: [Agent]}", removeRead,
			resolve.ListChangeError{Kind: resolve.ListChangeMissing, Key: allowKey, Rule: toolRead},
			at + "tools.allow: cannot remove Read: the lower layers do not have it",
		},
		{
			"remove of the filled-in text", `{allow: ["Read({{machine}}/x)"]}`, `{allow: {remove: ["Read(local/x)"]}}`,
			resolve.ListChangeError{Kind: resolve.ListChangeMissing, Key: allowKey, Rule: "Read(local/x)"},
			at + "tools.allow: cannot remove Read(local/x): the lower layers do not have it",
		},
		{
			"add and remove of one entry", lower, "{deny: {add: [Agent], remove: [Agent]}}",
			resolve.ListChangeError{Kind: resolve.ListChangeBoth, Key: denyKey, Rule: toolAgent},
			at + "tools.deny: Agent is in add and in remove",
		},
		{
			"add and remove of an entry that is not below", lower, "{allow: {add: [Grep], remove: [Grep]}}",
			resolve.ListChangeError{Kind: resolve.ListChangeBoth, Key: allowKey, Rule: toolGrep},
			at + "tools.allow: Grep is in add and in remove",
		},
	}
	compared := testutil.CountCases(t, 6)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := stack(t, tt.lower, tt.change).env.Team(teamT, "", vars())
			if err == nil || err.Error() != tt.message {
				t.Fatalf("err = %v, want %q", err, tt.message)
			}
			if !errors.Is(err, resolve.ErrListChange) {
				t.Error("err does not match ErrListChange")
			}
			e, ok := errors.AsType[*resolve.ListChangeError](err)
			want := tt.want
			want.File = "project:personas/x.yaml"
			if !ok || *e != want {
				t.Errorf("ListChangeError = %+v, want %+v", e, want)
			}
			compared()
		})
	}
}

// The Error method of ListChangeError accepts a nil receiver and a zero
// value.
func TestListChangeErrorNil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  *resolve.ListChangeError
		want string
	}{
		{"nil receiver", nil, "bad list change"},
		{"zero value", &resolve.ListChangeError{}, ": : cannot remove : the lower layers do not have it"},
	}
	compared := testutil.CountCases(t, 2)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
			if !errors.Is(tt.err, resolve.ErrListChange) {
				t.Errorf("%#v does not match ErrListChange", tt.err)
			}
			compared()
		})
	}
}

func TestListChangeKindTokens(t *testing.T) {
	t.Parallel()
	const missing, both = "missing", "add-and-remove"
	compared := testutil.CountCases(t, 2)
	for _, tc := range []struct {
		kind resolve.ListChangeKind
		want string
	}{
		{resolve.ListChangeMissing, missing},
		{resolve.ListChangeBoth, both},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			if string(tc.kind) != tc.want {
				t.Errorf("kind = %q, want %q", tc.kind, tc.want)
			}
			compared()
		})
	}
}

func TestToolListChangeShape(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, change, message string }{
		{
			"unknown key", "{allow: {add: [Read], append: [Grep]}}",
			"/tools/allow: additional properties 'append' not allowed",
		},
		{"scalar list", "{allow: Read}", "/tools/allow: got string, want null or array or object"},
		{"scalar add", "{deny: {add: Agent}}", "/tools/deny/add: got string, want null or array"},
		{"scalar remove", "{deny: {remove: 1}}", "/tools/deny/remove: got number, want null or array"},
		{"map add", "{deny: {add: {a: b}}}", "/tools/deny/add: got object, want null or array"},
		{"number in a plain list", "{allow: [1]}", "/tools/allow/0: got number, want string"},
		{"number in add", "{allow: {add: [1]}}", "/tools/allow/add/0: got number, want string"},
		{"null in remove", "{allow: {remove: [null]}}", "/tools/allow/remove/0: got null, want string"},
		{"unknown list", "{alow: [Read]}", "/tools: additional properties 'alow' not allowed"},
	}
	compared := testutil.CountCases(t, 9)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := stack(t, "{allow: [Read]}", tt.change).env.Team(teamT, "", vars())
			want := "project:personas/x.yaml: " + tt.message
			if err == nil || err.Error() != want {
				t.Errorf("err = %v, want %q", err, want)
			}
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
			compared()
		})
	}
}

// listLayer is one layer that can set the tools of the member lead of the
// team t: the files of the project, the session file, and the display name of
// the file that holds the change.
type listLayer struct {
	name    string
	files   func(change string) map[string]string
	session func(change string) string
	file    string // empty for the session file
}

// listTeamLead is the team t with the core lead persona as member lead.
const listTeamLead = "name: t\nmembers:\n  lead: {persona: core:personas/lead}\n"

// listLayers returns each layer that can set persona tools.
func listLayers() []listLayer {
	none := func(string) string { return "" }
	return []listLayer{
		{
			"extends chain",
			func(change string) map[string]string {
				return map[string]string{
					soloPersona: "extends: core:personas/lead\ntools: " + change + "\n",
					teamTFile:   "name: t\nmembers:\n  lead: {persona: x}\n",
				}
			},
			none, "project:personas/x.yaml",
		},
		{
			"project patch to a persona",
			func(change string) map[string]string {
				return map[string]string{
					patchFile: "patches: core:personas/lead\ntools: " + change + "\n", teamTFile: listTeamLead,
				}
			},
			none, patchRef,
		},
		{
			"team member with",
			func(change string) map[string]string {
				return map[string]string{teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n" +
					"    with: {tools: " + change + "}\n"}
			},
			none, "project:teams/t.yaml",
		},
		{
			"project patch to a team",
			func(change string) map[string]string {
				return map[string]string{
					teamTFile:     listTeamLead,
					teamPatchFile: "patches: " + teamT + "\n" + with("{tools: "+change+"}"),
				}
			},
			none, "project:" + teamPatchFile,
		},
		{
			"session file",
			func(string) map[string]string { return map[string]string{teamTFile: listTeamLead} },
			func(change string) string { return with("{tools: " + change + "}") },
			"",
		},
	}
}

func TestToolListChangeLayers(t *testing.T) {
	t.Parallel()
	const change = `{allow: {add: [WebSearch], remove: [Read]}, deny: {add: [Write], remove: [Agent]}}`
	compared := testutil.CountCases(t, 5)
	for _, tt := range listLayers() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files(change))
			team := build(t, f, teamT, tt.session(change))
			want := workTools(f.root, team)
			want[keyAllow] = append(without(t, want[keyAllow], toolRead), toolSearch)
			want[keyDeny] = append(without(t, want[keyDeny], toolAgent), toolWrite)
			if got := sub(t, member(t, team, lead).Persona, "tools"); !reflect.DeepEqual(got, want) {
				t.Errorf("tools = %v, want %v", got, want)
			}
			compared()
		})
	}
}

// without returns the list v without rule, which v must have.
func without(t *testing.T, v any, rule string) []any {
	t.Helper()
	l, ok := v.([]any)
	if !ok || !slices.Contains(l, any(rule)) {
		t.Fatalf("list %v has no %s", v, rule)
	}
	return slices.DeleteFunc(slices.Clone(l), func(e any) bool { return e == rule })
}

func TestToolListChangeLayerError(t *testing.T) {
	t.Parallel()
	const change = `{deny: {remove: [Write]}}`
	compared := testutil.CountCases(t, 5)
	for _, tt := range listLayers() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files(change))
			path := session(t, tt.session(change))
			file := tt.file
			if file == "" {
				file = path
			}
			_, err := f.env.Team(teamT, path, vars())
			want := "member lead: " + file + ": tools.deny: cannot remove Write: the lower layers do not have it"
			if err == nil || err.Error() != want {
				t.Errorf("err = %v, want %q", err, want)
			}
			compared()
		})
	}
}

// TestPlainDenyOfClaudePatch checks the case that section 8 of the generator
// design names: a plain deny list in a project patch of the core claude
// persona must keep Agent, which the core developer removes, and the rule for
// the cleanup command, which the core lead removes.
func TestPlainDenyOfClaudePatch(t *testing.T) {
	t.Parallel()
	const rm = "Bash(rm:*)"
	tests := []struct {
		name, deny string
		below      []string // the deny list of the developer below its own rules
		wantErr    string   // the start of the error; "" for none
	}{
		{
			"plain list without Agent", `["Bash(agent-team task cleanup*)", "Bash(rm:*)"]`, nil,
			"member developer: core:personas/developer.yaml: tools.deny: cannot remove Agent",
		},
		{
			"plain list without the cleanup rule", `[Agent, "Bash(rm:*)"]`, nil,
			"member lead: core:personas/lead.yaml: tools.deny: cannot remove " + denyCleanup,
		},
		{
			"plain list with both", `[Agent, "Bash(agent-team task cleanup*)", "Bash(rm:*)"]`,
			[]string{denyCleanup, rm},
			"",
		},
		{"map form", `{add: ["Bash(rm:*)"]}`, append(rulesBut(claudeDeny(), toolAgent), rm), ""},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{
				patchFile: "patches: " + claudeRef + "\ntools: {deny: " + tt.deny + "}\n",
			})
			team, err := f.env.Team(defaultTeam, "", vars())
			switch {
			case tt.wantErr != "":
				want := tt.wantErr + ": the lower layers do not have it"
				if err == nil || err.Error() != want || !errors.Is(err, resolve.ErrListChange) {
					t.Errorf("err = %v, want %q", err, want)
				}
			case err != nil:
				t.Fatal(err)
			default:
				tools := sub(t, member(t, team, developer).Persona, "tools")
				want := append(slices.Clone(tt.below), addedDeny(f.root, team, developer)...)
				if got := ruleStrings(t, tools[keyDeny]); !slices.Equal(got, want) {
					t.Errorf("deny = %v, want %v", got, want)
				}
			}
			compared()
		})
	}
}

// TestToolListChangeStack sets a change in each layer. Each layer removes the
// rule that the layer before it added, so the result shows the order of the
// layers, and the member lists each file of them.
func TestToolListChangeStack(t *testing.T) {
	t.Parallel()
	change := func(add, remove string) string {
		return `{allow: {add: ["` + add + `"], remove: ["` + remove + `"]}}`
	}
	f := newFixture(t, map[string]string{
		lowRef:      lowPersona("{allow: [Read, Grep]}"),
		soloPersona: "extends: low\ntools: " + change(toolGlob, toolRead) + "\n",
		patchFile:   "patches: project:personas/x\ntools: " + change(toolEdit, "Glob") + "\n",
		teamTFile: "name: t\nmembers:\n  solo:\n    persona: x\n    with: {tools: " +
			change("Write", toolEdit) + "}\n",
		teamPatchFile: "patches: " + teamT + "\nmembers:\n  solo:\n    with: {tools: " +
			change(toolSearch, toolWrite) + "}\n",
	})
	team := build(t, f, teamT, "members:\n  solo:\n    with: {tools: "+change("WebFetch", toolSearch)+"}\n")
	m := member(t, team, soloName)
	want := lists([]string{toolGrep, "WebFetch"}, nil)
	if got := sub(t, m.Persona, "tools"); !reflect.DeepEqual(got, want) {
		t.Errorf("tools = %v, want %v", got, want)
	}
	layers := []string{basePersona, lowRef, soloPersona, patchFile, teamTFile, teamPatchFile, "session.yaml"}
	paths := make([]string, 0, len(m.Sources))
	for _, s := range m.Sources {
		paths = append(paths, s.Path)
	}
	if len(paths) < len(layers) || !slices.Equal(paths[:len(layers)], layers) {
		t.Errorf("sources = %v, want them to start with %v", paths, layers)
	}
}

// TestToolListChangeOfOneMember makes sure that a member with: change does
// not change the lists of another member of the same persona.
func TestToolListChangeOfOneMember(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		lowRef: lowPersona("{allow: [Read, Grep, Glob]}"),
		teamTFile: "name: t\nmembers:\n  a:\n    persona: low\n    with: {tools: {allow: {remove: [Read]}}}\n" +
			"  b: {persona: low}\n",
	})
	team := build(t, f, teamT, "")
	a, b := sub(t, member(t, team, "a").Persona, "tools"), sub(t, member(t, team, "b").Persona, "tools")
	if want := lists([]string{toolGrep, toolGlob}, nil); !reflect.DeepEqual(a, want) {
		t.Errorf("member a tools = %v, want %v", a, want)
	}
	if want := lists([]string{toolRead, toolGrep, toolGlob}, nil); !reflect.DeepEqual(b, want) {
		t.Errorf("member b tools = %v, want %v", b, want)
	}
}

// TestToolListChangeKeepsCapabilityRules makes sure that a persona remove
// does not remove the rule that a capability adds.
func TestToolListChangeKeepsCapabilityRules(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"capabilities/nowrite.yaml": "description: No write.\ntools: {deny: [Write]}\n",
		lowRef:                      lowPersona("{deny: [Write]}") + "capabilities: [nowrite]\n",
		soloPersona:                 "extends: low\ntools: {deny: {remove: [Write]}}\n",
		teamTFile:                   soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), soloName)
	if got := sub(t, m.Persona, "tools"); !reflect.DeepEqual(got, map[string]any{keyDeny: []any{}}) {
		t.Errorf("persona tools = %v, want an empty deny list", got)
	}
	if !slices.Contains(m.Deny, toolWrite) {
		t.Errorf("capability deny = %v, want %s", m.Deny, toolWrite)
	}
}

// written returns the entries that the tool list v of a persona file adds: a
// plain list, or the add list of a map.
func written(t *testing.T, v any) []string {
	t.Helper()
	if m, ok := v.(map[string]any); ok {
		v = m["add"]
	}
	if v == nil {
		return nil
	}
	return ruleStrings(t, v)
}

// ruleStrings returns the list v of rules as strings.
func ruleStrings(t *testing.T, v any) []string {
	t.Helper()
	l, ok := v.([]any)
	if !ok {
		t.Fatalf("rules = %v, want a list", v)
	}
	out := make([]string, 0, len(l))
	for _, e := range l {
		r, ok := e.(string)
		if !ok {
			t.Fatalf("rule = %v, want a string", e)
		}
		out = append(out, r)
	}
	return out
}

// parentRef returns the persona file that the layer of ref applies on top of,
// or an empty text.
func parentRef(t *testing.T, docs map[string]corePersona, ref string) string {
	t.Helper()
	p := docs[ref].Extends + docs[ref].Patches
	if p == "" {
		return ""
	}
	lib, _, _ := strings.Cut(ref, ":")
	parsed, err := resolve.ReadRef(p, lib, "personas")
	if err != nil {
		t.Fatal(err)
	}
	return parsed.String()
}

// rulesBelow returns the rules that the files below the persona ref add.
func rulesBelow(t *testing.T, docs map[string]corePersona, ref string) []string {
	t.Helper()
	var out []string
	for below := parentRef(t, docs, ref); below != ""; below = parentRef(t, docs, below) {
		d, ok := docs[below]
		if !ok {
			t.Fatalf("%s: no persona file %s", ref, below)
		}
		out = append(out, written(t, d.Tools[keyAllow])...)
		out = append(out, written(t, d.Tools[keyDeny])...)
	}
	return out
}

// checkAddsToTheLower checks that each tool list of the persona file ref
// uses the add and remove form and adds no rule of below. It returns the
// number of rules that the lists write.
func checkAddsToTheLower(t *testing.T, ref string, tools map[string]any, below []string) int {
	t.Helper()
	n := 0
	for key, v := range tools {
		if _, isMap := v.(map[string]any); !isMap {
			t.Errorf("%s: tools.%s is a plain list, which replaces the lists below", ref, key)
		}
		for _, rule := range written(t, v) {
			n++
			if slices.Contains(below, rule) {
				t.Errorf("%s adds %s, which a file below it has", ref, rule)
			}
		}
	}
	return n
}

// TestPersonaListsAddToTheLower checks each persona file of the core library
// and of the project layer of this repository that sets tool lists on top of
// a parent: it uses the add and remove form, and it adds no rule that a file
// below it writes. So each rule has one home. It pins the counts of the core
// files only, so that an improve step can change the tool lists of the
// project layer with no Go change.
func TestPersonaListsAddToTheLower(t *testing.T) {
	t.Parallel()
	docs := map[string]corePersona{}
	for ref, content := range personaFiles(t, layerFiles(t)) {
		docs[strings.TrimSuffix(ref, ".yaml")] = parsePersona(t, content)
	}
	checked, rules, project := 0, 0, 0
	for _, ref := range slices.Sorted(maps.Keys(docs)) {
		below := rulesBelow(t, docs, ref)
		if len(below) == 0 || len(docs[ref].Tools) == 0 {
			continue
		}
		n := checkAddsToTheLower(t, ref, docs[ref].Tools, below)
		if strings.HasPrefix(ref, "core:") {
			checked++
			rules += n
		} else {
			project++
		}
	}
	if project == 0 {
		t.Error("checked no persona file of the project layer")
	}
	// architect, developer, lead, reviewer and adversarial-reviewer of core.
	const wantPersonas, wantRules = 5, 118
	if checked != wantPersonas || rules != wantRules {
		t.Errorf("checked %d personas and %d rules, want %d and %d", checked, rules, wantPersonas, wantRules)
	}
}
