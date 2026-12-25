// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	corelib "github.com/graphyard/agent-team/library"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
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
		if want := "library ext: only the built-in library can declare sources"; err.Error() != want {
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
	if len(r) != len(want.Sources) || len(r) == 0 || err != nil {
		t.Fatalf("core recipes = %v, %v; want one for each of %d sources", r, err, len(want.Sources))
	}
}

// The names of the core sources.
const (
	srcPlainEnglish = "plain-english"
	srcTE           = "tokeneconomizer"
	srcCodegraph    = "codegraph"
	srcSuperpowers  = "superpowers"
)

// TestCoreSources checks the sources that the embedded core declares, and
// that each core tool capability takes its tool from its source.
func TestCoreSources(t *testing.T) {
	t.Parallel()
	l, err := library.Core(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]sources.Spec{
		srcPlainEnglish: {
			Name: srcPlainEnglish, Kind: sources.KindGit, Track: sources.TrackReleases,
			URL: "https://github.com/b1rdmania/claude-plain-english-skill.git",
			Min: "v0.6.1", Tested: "v0.6.1", Exclude: []string{".github/"},
		},
		srcTE: {
			Name: srcTE, Kind: sources.KindGit, Track: sources.TrackBranch,
			URL:    "https://github.com/microsoft/TokenEconomizer.git",
			Tested: "747b8016538c13da7ba9d455b89e5e6595bf5294", Path: "plugin", Add: []string{"LICENSE"},
			Exclude: []string{"slash-commands/toolprune.md", "slash-commands/untool.md"},
			Patches: []string{"patches/tokeneconomizer/toolprune-off.patch"},
		},
		srcCodegraph: {
			Name: srcCodegraph, Kind: sources.KindRelease, Track: sources.TrackReleases,
			URL: "https://github.com/colbymchenry/codegraph", Min: "v1.6.7", Tested: "v1.6.7",
			Assets: map[string]string{
				"linux/amd64":  "codegraph-linux-x64.tar.gz",
				"linux/arm64":  "codegraph-linux-arm64.tar.gz",
				"darwin/amd64": "codegraph-darwin-x64.tar.gz",
				"darwin/arm64": "codegraph-darwin-arm64.tar.gz",
			},
			Checksums: "SHA256SUMS", Strip: 1,
		},
		srcSuperpowers: {
			Name: srcSuperpowers, Kind: sources.KindGit, Track: sources.TrackReleases,
			URL: "https://github.com/obra/superpowers.git",
			Min: "v7.1.0", Tested: "v7.1.0", Path: ".claude-plugin",
			Add: []string{
				".claude-plugin/plugin.json", "LICENSE", "skills/systematic-debugging",
				"skills/test-driven-development", "skills/verification-before-completion",
			},
		},
	}
	if !reflect.DeepEqual(l.Sources, want) {
		t.Errorf("core sources\n%+v\nwant\n%+v", l.Sources, want)
	}
	_, err = os.Stat(filepath.Join(l.Root, "patches", "tokeneconomizer", "toolprune-off.patch"))
	if err != nil {
		t.Errorf("patch file: %v", err)
	}
	_, err = fs.Stat(corelib.FS, "plugins")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("embedded core holds plugins/: %v", err)
	}
	tests := []struct{ name, file, want string }{
		{"plain-english plugin", srcPlainEnglish, "claude:\n  plugins: [source:plain-english]\n"},
		{"tokeneconomizer plugin", srcTE, "claude:\n  plugins: [source:tokeneconomizer]\n"},
		{"codegraph command", srcCodegraph, "    command: \"{{source.codegraph}}/bin/codegraph\"\n"},
		{"codegraph env", srcCodegraph, "env:\n  CODEGRAPH_NO_UPDATE_CHECK: \"1\"\n  CODEGRAPH_TELEMETRY: \"0\"\n"},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			data, err := fs.ReadFile(corelib.FS, "capabilities/"+tt.file+".yaml")
			if err != nil || !strings.Contains(string(data), tt.want) {
				t.Errorf("capabilities/%s.yaml: %v; want it to hold\n%s\ngot\n%s", tt.file, err, tt.want, data)
			}
		})
	}
}

// TestReadmeNamesTestedCodegraph checks that the codegraph item of the
// prerequisites in README.md names the version that the embedded core was
// tested with.
func TestReadmeNamesTestedCodegraph(t *testing.T) {
	t.Parallel()
	l, err := library.Core(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, found := strings.Cut(string(data), "\n- `codegraph`, ")
	if !found {
		t.Fatal("README.md has no prerequisite item for codegraph")
	}
	// The item ends at the next item, or at the end of the list.
	item, _, _ := strings.Cut(rest, "\n- ")
	item, _, _ = strings.Cut(item, "\n\n")
	tested := l.Sources[srcCodegraph].Tested
	if !strings.Contains(item, "`"+tested+"`") {
		t.Errorf("the codegraph item of README.md does not name the tested version %q:\n%s", tested, item)
	}
}

// TestUnknownSource checks the error for a source that a library does not declare.
func TestUnknownSource(t *testing.T) {
	t.Parallel()
	declares := &library.Library{Sources: map[string]sources.Spec{"b": {}, "a": {}}}
	compared := testutil.CountCases(t, 2)
	for want, l := range map[string]*library.Library{"a, b": declares, "none": nil} {
		compared()
		err := l.UnknownSource("x")
		if !errors.Is(err, sources.ErrUnknownSource) || err.Error() != "unknown source x. Sources: "+want {
			t.Errorf("%v, want the sources %s", err, want)
		}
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
