// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"reflect"
	"testing"
)

// TestChangeToolListsKeepsItsInputs makes sure that a change of the tool
// lists changes only the layer map, not a map or a list that the decoded file
// or the lower persona holds.
func TestChangeToolListsKeepsItsInputs(t *testing.T) {
	t.Parallel()
	const allow = "allow"
	build := func() (map[string]any, map[string]any) {
		return map[string]any{keyTools: map[string]any{allow: []any{"Read", "Grep", "Glob"}}},
			map[string]any{keyTools: map[string]any{allow: map[string]any{
				"add": []any{"Edit"}, "remove": []any{"Read"},
			}}}
	}
	lower, doc := build()
	wantLower, wantDoc := build()
	layer := map[string]any{keyTools: doc[keyTools]}
	err := changeToolLists(lower, layer, "f")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(lower, wantLower) || !reflect.DeepEqual(doc, wantDoc) {
		t.Errorf("inputs changed: lower=%v doc=%v", lower, doc)
	}
	want := map[string]any{allow: []any{"Grep", "Glob", "Edit"}}
	if !reflect.DeepEqual(layer[keyTools], want) {
		t.Errorf("tools = %v, want %v", layer[keyTools], want)
	}
}
