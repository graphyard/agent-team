// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
)

func TestSourcesOnlyInCore(t *testing.T) {
	t.Parallel()
	const decl = "sources:\n  x:\n    git: g\n    tested: v1.0.0\n"

	t.Run(coreLib, func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		write(t, filepath.Join(root, "library.yaml"), "name: core\nschema: 2\n"+decl)
		l, err := library.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		want := sources.Spec{Name: "x", Kind: sources.KindGit, URL: "g", Track: sources.TrackReleases, Tested: "v1.0.0"}
		if !reflect.DeepEqual(l.Sources, map[string]sources.Spec{"x": want}) {
			t.Errorf("got %+v, want %+v", l.Sources, want)
		}
	})

	t.Run("none", func(t *testing.T) {
		t.Parallel()
		if l := mkLib(t, coreLib); l.Sources != nil {
			t.Errorf("got %v", l.Sources)
		}
	})

	t.Run("extension", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		write(t, filepath.Join(root, "library.yaml"), "name: ext\nschema: 2\n"+decl)
		_, err := library.Load(root)
		var serr *library.SourcesNotCoreError
		if !errors.Is(err, library.ErrSourcesNotCore) || !errors.As(err, &serr) || serr.Library != "ext" {
			t.Fatalf("got %v", err)
		}
		var nilErr *library.SourcesNotCoreError
		if nilErr.Error() != library.ErrSourcesNotCore.Error() {
			t.Errorf("nil receiver: %q", nilErr.Error())
		}
		if want := "library ext: only the core library can declare sources"; err.Error() != want {
			t.Errorf("message %q, want %q", err, want)
		}
	})

	t.Run("tested below min", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		write(t, filepath.Join(root, "library.yaml"),
			"name: core\nschema: 2\nsources:\n  x:\n    git: g\n    min: v2.0.0\n    tested: v1.0.0\n")
		_, err := library.Load(root)
		var verr *schema.ValidationError
		if !errors.Is(err, schema.ErrInvalid) || !errors.As(err, &verr) {
			t.Fatalf("got %v", err)
		}
		want := filepath.Join(root, "library.yaml") + ": /sources/x/tested: tested v1.0.0 is below min v2.0.0"
		if err.Error() != want {
			t.Errorf("message %q, want %q", err, want)
		}
	})
}

func TestCoreFromFS(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"library.yaml": {Data: []byte("name: core\nschema: 2\n" +
			"sources:\n  x:\n    git: g\n    tested: v1.0.0\n    patches: [p.patch]\n")},
		"p.patch": {Data: []byte("one\n")},
	}
	cache := t.TempDir()
	l, err := library.CoreFrom(fsys, cache)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := library.HashOf(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if l.Name != coreLib || l.ContentHash != hash || !strings.HasPrefix(l.Root, filepath.Join(cache, "core")) {
		t.Fatalf("lib = %+v", l)
	}
	recipes, err := l.Recipes()
	if err != nil {
		t.Fatal(err)
	}
	want, err := l.Sources["x"].DeclHash(l.Root)
	if err != nil || len(recipes) != 1 || recipes["x"] != want {
		t.Fatalf("recipes = %v, want x: %s (%v)", recipes, want, err)
	}

	// A changed patch file gives another folder and another recipe.
	fsys["p.patch"] = &fstest.MapFile{Data: []byte("two\n")}
	l2, err := library.CoreFrom(fsys, cache)
	if err != nil {
		t.Fatal(err)
	}
	recipes2, err := l2.Recipes()
	if err != nil || l2.Root == l.Root || recipes2["x"] == recipes["x"] {
		t.Fatalf("root %s, recipes %v, %v", l2.Root, recipes2, err)
	}
}

func TestCoreFromNil(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	got, err := library.CoreFrom(nil, cache)
	if err != nil {
		t.Fatal(err)
	}
	want, err := library.Core(cache)
	if err != nil || got.Root != want.Root || got.ContentHash != want.ContentHash {
		t.Fatalf("got %+v, want %+v (%v)", got, want, err)
	}
	h, err := library.HashOf(nil)
	if err != nil || h != want.ContentHash {
		t.Fatalf("HashOf(nil) = %q, %v", h, err)
	}
	var nilLib *library.Library
	r, err := nilLib.Recipes()
	if len(r) != 0 || err != nil {
		t.Fatalf("nil Recipes = %v, %v", r, err)
	}
	r, err = want.Recipes()
	if len(r) != 0 || err != nil {
		t.Fatalf("core without sources: %v, %v", r, err)
	}
}

func TestRecipesPatchError(t *testing.T) {
	t.Parallel()
	l := &library.Library{Root: t.TempDir(), Sources: map[string]sources.Spec{
		"x": {Name: "x", Patches: []string{"missing.patch"}},
	}}
	_, err := l.Recipes()
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v", err)
	}
}
