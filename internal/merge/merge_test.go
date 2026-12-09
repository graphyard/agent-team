// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package merge_test

import (
	"reflect"
	"testing"

	"github.com/graphyard/agent-team/internal/merge"
)

type m = map[string]any

type mergeCase struct {
	name       string
	lower      m
	higher     m
	appendKeys []string
	want       m
}

const (
	keyPrompt = "prompt"
	keyModel  = "model"
	keyName   = "name"
	keyTools  = "tools"
	keyAllow  = "allow"
)

func mergeCases() []mergeCase {
	return []mergeCase{
		{
			"maps merge key by key",
			m{keyModel: m{keyName: "a", "effort": "high"}},
			m{keyModel: m{keyName: "b"}},
			nil,
			m{keyModel: m{keyName: "b", "effort": "high"}},
		},
		{"scalar higher wins", m{"a": 1, "b": "x"}, m{"a": 2}, nil, m{"a": 2, "b": "x"}},
		{"scalar replaces map", m{"a": m{"x": 1}}, m{"a": 5}, nil, m{"a": 5}},
		{"map replaces scalar", m{"a": 5}, m{"a": m{"x": nil, "y": 1}}, nil, m{"a": m{"y": 1}}},
		{
			"lists replace",
			m{keyTools: m{keyAllow: []any{"a", "b"}}},
			m{keyTools: m{keyAllow: []any{"c"}}},
			nil,
			m{keyTools: m{keyAllow: []any{"c"}}},
		},
		{
			"append key concatenates",
			m{keyPrompt: []any{"a"}},
			m{keyPrompt: []any{"b"}},
			[]string{keyPrompt},
			m{keyPrompt: []any{"a", "b"}},
		},
		{
			"append key with one side missing",
			m{},
			m{keyPrompt: []any{"b"}},
			[]string{keyPrompt},
			m{keyPrompt: []any{"b"}},
		},
		{
			"append key with a non-list side replaces",
			m{keyPrompt: "a"},
			m{keyPrompt: []any{"b"}},
			[]string{keyPrompt},
			m{keyPrompt: []any{"b"}},
		},
		{
			"nested append key replaces",
			m{"x": m{keyPrompt: []any{"a"}}},
			m{"x": m{keyPrompt: []any{"b"}}},
			[]string{keyPrompt},
			m{"x": m{keyPrompt: []any{"b"}}},
		},
		{
			"null deletes at any depth",
			m{"a": 1, "m": m{"x": 1, "y": 2}},
			m{"a": nil, "m": m{"x": nil}},
			nil,
			m{"m": m{"y": 2}},
		},
		{
			"null deletes append key",
			m{keyPrompt: []any{"a"}},
			m{keyPrompt: nil},
			[]string{keyPrompt},
			m{},
		},
		{
			"nulls dropped from new values",
			m{},
			m{"m": m{"x": nil, "y": 1}},
			nil,
			m{"m": m{"y": 1}},
		},
		{
			"nulls dropped inside new lists of maps",
			m{},
			m{"l": []any{m{"x": nil, "y": 1}}},
			nil,
			m{"l": []any{m{"y": 1}}},
		},
		{"nil inputs", nil, nil, nil, m{}},
	}
}

func TestMerge(t *testing.T) {
	t.Parallel()
	for _, tc := range mergeCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := merge.Merge(tc.lower, tc.higher, tc.appendKeys...)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Merge = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestInputsUnchanged(t *testing.T) {
	t.Parallel()
	build := func() (m, m) {
		return m{"p": []any{"a"}, "m": m{"x": 1, "l": []any{m{"k": 1}}}, "gone": 1},
			m{"p": []any{"b"}, "m": m{"x": nil, "z": []any{"q"}}, "gone": nil, "new": m{"n": []any{1}}}
	}
	lower, higher := build()
	wantLower, wantHigher := build()
	got := merge.Merge(lower, higher, "p")
	if !reflect.DeepEqual(lower, wantLower) || !reflect.DeepEqual(higher, wantHigher) {
		t.Fatalf("inputs changed: lower=%#v higher=%#v", lower, higher)
	}

	// Changing the result must not change the inputs.
	mutate(t, got)
	if !reflect.DeepEqual(lower, wantLower) || !reflect.DeepEqual(higher, wantHigher) {
		t.Fatalf("inputs alias the result: lower=%#v higher=%#v", lower, higher)
	}
}

func mutate(t *testing.T, got m) {
	t.Helper()
	mm := asMap(t, got["m"])
	nw := asMap(t, got["new"])
	asMap(t, asList(t, mm["l"])[0])["k"] = 99
	asList(t, mm["z"])[0] = "changed"
	asList(t, nw["n"])[0] = 99
	asList(t, got["p"])[0] = "changed"
}

func asMap(t *testing.T, v any) m {
	t.Helper()
	out, ok := v.(m)
	if !ok {
		t.Fatalf("want map, got %#v", v)
	}
	return out
}

func asList(t *testing.T, v any) []any {
	t.Helper()
	out, ok := v.([]any)
	if !ok || len(out) == 0 {
		t.Fatalf("want non-empty list, got %#v", v)
	}
	return out
}
