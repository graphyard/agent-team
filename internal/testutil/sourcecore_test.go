// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/testutil"
)

// addSources calls AddSources with a recorder in a new goroutine, so that a
// Fatalf ends only that goroutine.
func addSources(core fstest.MapFS, block string) *recorder {
	r := &recorder{}
	done := make(chan struct{})

	go func() {
		defer close(done)

		testutil.AddSources(r, core, block)
	}()

	<-done

	return r
}

// sourceOrder returns the names of the sources of the library.yaml data, in
// order.
func sourceOrder(t *testing.T, data []byte) []string {
	t.Helper()

	var doc struct {
		Sources yaml.Node `yaml:"sources"`
	}

	err := yaml.Unmarshal(data, &doc)
	if err != nil {
		t.Fatal(err)
	}

	var order []string
	for i := 0; i < len(doc.Sources.Content); i += 2 {
		order = append(order, doc.Sources.Content[i].Value)
	}

	return order
}

// checkLibrary compares the library.yaml data with want, and checks that its
// sources are a, b and c in this order.
func checkLibrary(t *testing.T, data []byte, want map[string]any) {
	t.Helper()

	var got map[string]any

	err := yaml.Unmarshal(data, &got)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("library.yaml = %v, want %v", got, want)
	}

	order := sourceOrder(t, data)
	if strings.Join(order, ",") != "a,b,c" {
		t.Errorf("source order = %q, want a, b, c", order)
	}
}

func TestAddSources(t *testing.T) {
	t.Parallel()

	const (
		lib    = "library.yaml"
		gitKey = "git"
		after  = "name: core\nsources:\n  a: {git: old}\n  b: {git: b}\ncore_tools: [a, b]\n"
	)

	tests := []struct {
		name, data, block string
		want              map[string]any // nil: a Fatalf is expected
	}{
		{
			name: "key after sources", data: after, block: "a: {git: new}\nc: {git: c}\n",
			want: map[string]any{
				"name":       "core",
				"core_tools": []any{"a", "b"},
				"sources": map[string]any{
					"a": map[string]any{gitKey: "new"},
					"b": map[string]any{gitKey: "b"},
					"c": map[string]any{gitKey: "c"},
				},
			},
		},
		{name: "no sources", data: "name: core\n", block: "a: {git: a}\n"},
		{name: "block not a mapping", data: after, block: "- a\n"},
		{name: "bad yaml", data: after, block: "a: [\n"},
		{name: "no library.yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			core := fstest.MapFS{}
			if tt.data != "" {
				core[lib] = &fstest.MapFile{Data: []byte(tt.data)}
			}

			r := addSources(core, tt.block)
			if (tt.want == nil) != (len(r.fatals) == 1) || len(r.fatals) > 1 {
				t.Fatalf("fatals = %q, want a fatal: %v", r.fatals, tt.want == nil)
			}

			if tt.want == nil {
				return
			}

			checkLibrary(t, core[lib].Data, tt.want)
		})
	}
}
