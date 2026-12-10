// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
)

func TestSourcesOnlyInCore(t *testing.T) {
	t.Parallel()
	const decl = "sources:\n  x:\n    git: g\n    tested: v1.0.0\n"

	t.Run("core", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		write(t, filepath.Join(root, "library.yaml"), "name: core\nschema: 2\n"+decl)
		l, err := library.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		want := sources.Spec{Name: "x", Kind: sources.KindGit, URL: "g", Track: sources.TrackReleases, Tested: "v1.0.0"}
		if len(l.Sources) != 1 || l.Sources["x"].URL != want.URL || l.Sources["x"].Tested != want.Tested {
			t.Errorf("got %+v", l.Sources)
		}
	})

	t.Run("none", func(t *testing.T) {
		t.Parallel()
		if l := mkLib(t, "core"); l.Sources != nil {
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
		if !errors.Is(err, schema.ErrInvalid) {
			t.Fatalf("got %v", err)
		}
	})
}
