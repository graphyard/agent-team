// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
)

const (
	teCommit = "747b8016538c13da7ba9d455b89e5e6595bf5294"
	peURL    = "https://github.com/b1rdmania/claude-plain-english-skill.git"
	cgURL    = "https://github.com/colbymchenry/codegraph"
	v061     = "v0.6.1"
	v167     = "v1.6.7"
	patchRel = "patches/te/a.patch"
	srcName  = "x"
	pluginD  = "plugin"
	licFile  = "LICENSE"
)

// parse validates a library document and parses its sources.
func parse(t *testing.T, y string) (map[string]sources.Spec, error) {
	t.Helper()
	var doc struct {
		Sources map[string]any `yaml:"sources"`
	}
	err := yaml.Unmarshal([]byte(y), &doc)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	err = yaml.Unmarshal([]byte(y), &raw)
	if err != nil {
		t.Fatal(err)
	}
	err = schema.Validate(schema.Library, "library.yaml", raw)
	if err != nil {
		return nil, err
	}
	return sources.ParseSpecs(doc.Sources)
}

const coreSources = `name: core
schema: 2
sources:
  plain-english:
    git: ` + peURL + `
    min: v0.6.1
    tested: v0.6.1
    exclude: [.github/]
  tokeneconomizer:
    git: https://github.com/microsoft/TokenEconomizer.git
    track: branch
    tested: ` + teCommit + `
    path: plugin
    add: [LICENSE]
    exclude: [slash-commands/toolprune.md, slash-commands/untool.md]
    patches: [patches/tokeneconomizer/toolprune-off.patch]
  codegraph:
    release: ` + cgURL + `
    track: releases
    min: v1.6.7
    tested: v1.6.7
    assets:
      linux/amd64: codegraph-linux-x64.tar.gz
      linux/arm64: codegraph-linux-arm64.tar.gz
      darwin/amd64: codegraph-darwin-x64.tar.gz
      darwin/arm64: codegraph-darwin-arm64.tar.gz
    checksums: SHA256SUMS
    strip: 1
`

func coreWant() map[string]sources.Spec {
	return map[string]sources.Spec{
		"plain-english": {
			Name: "plain-english", Kind: sources.KindGit, URL: peURL, Track: sources.TrackReleases,
			Min: v061, Tested: v061, Exclude: []string{".github/"},
		},
		"tokeneconomizer": {
			Name: "tokeneconomizer", Kind: sources.KindGit, URL: "https://github.com/microsoft/TokenEconomizer.git",
			Track: sources.TrackBranch, Tested: teCommit, Path: pluginD, Add: []string{licFile},
			Exclude: []string{"slash-commands/toolprune.md", "slash-commands/untool.md"},
			Patches: []string{"patches/tokeneconomizer/toolprune-off.patch"},
		},
		"codegraph": {
			Name: "codegraph", Kind: sources.KindRelease, URL: cgURL, Track: sources.TrackReleases,
			Min: v167, Tested: v167, Checksums: "SHA256SUMS", Strip: 1,
			Assets: map[string]string{
				"linux/amd64": "codegraph-linux-x64.tar.gz", "linux/arm64": "codegraph-linux-arm64.tar.gz",
				"darwin/amd64": "codegraph-darwin-x64.tar.gz", "darwin/arm64": "codegraph-darwin-arm64.tar.gz",
			},
		},
	}
}

func TestSourcesFormat(t *testing.T) {
	t.Parallel()

	t.Run("core declarations", func(t *testing.T) {
		t.Parallel()
		got, err := parse(t, coreSources)
		if err != nil {
			t.Fatal(err)
		}
		want := coreWant()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v\nwant %+v", got, want)
		}
	})

	t.Run("no sources", func(t *testing.T) {
		t.Parallel()
		got, err := sources.ParseSpecs(nil)
		if err != nil || got != nil {
			t.Errorf("got %v, %v", got, err)
		}
	})

	assets := "    assets: {linux/amd64: a.tar.gz}\n"
	rel := assets + "    checksums: SHA256SUMS\n"
	head := "name: core\nschema: 2\nsources:\n  " + srcName + ":\n"
	failures := []struct{ name, body string }{
		{"git and release", "    git: g\n    release: r\n    tested: v1.0.0\n" + assets},
		{"neither", "    tested: v1.0.0\n"},
		{"min with branch", "    git: g\n    track: branch\n    min: v1.0.0\n    tested: " + teCommit + "\n"},
		{"unknown track", "    git: g\n    track: nightly\n    tested: v1.0.0\n"},
		{"assets on git", "    git: g\n    tested: v1.0.0\n" + assets},
		{"patches on release", "    release: r\n    tested: v1.0.0\n    patches: [a.patch]\n" + rel},
		{"negative strip", "    release: r\n    tested: v1.0.0\n    strip: -1\n" + rel},
		{"release without assets", "    release: r\n    tested: v1.0.0\n"},
		{"no tested", "    git: g\n"},
		{"branch tested is a tag", "    git: g\n    track: branch\n    tested: v1.0.0\n"},
		{"release on a branch", "    release: r\n    track: branch\n    tested: " + teCommit + "\n" + rel},
		{"release without checksums", "    release: r\n    tested: v1.0.0\n" + assets},
		{"unknown platform", "    release: r\n    tested: v1.0.0\n    assets: {windows/amd64: a.tar.gz}\n"},
	}
	for _, c := range failures {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := parse(t, head+c.body)
			var verr *schema.ValidationError
			if !errors.Is(err, schema.ErrInvalid) || !errors.As(err, &verr) {
				t.Errorf("got %v, want a validation error", err)
			}
		})
	}
}

func TestSourcesFormatRules(t *testing.T) {
	t.Parallel()
	head := "name: core\nschema: 2\nsources:\n  " + srcName + ":\n"
	t.Run("schema 1", func(t *testing.T) {
		t.Parallel()
		_, err := parse(t, "name: core\nschema: 1\nsources:\n  x:\n    git: g\n    tested: v1.0.0\n")
		if !errors.Is(err, schema.ErrInvalid) {
			t.Errorf("got %v", err)
		}
	})

	t.Run("bad name", func(t *testing.T) {
		t.Parallel()
		_, err := parse(t, "name: core\nschema: 2\nsources:\n  Bad_Name:\n    git: g\n    tested: v1.0.0\n")
		if !errors.Is(err, schema.ErrInvalid) {
			t.Errorf("got %v", err)
		}
	})

	t.Run("tested below min", func(t *testing.T) {
		t.Parallel()
		for _, decl := range []string{"min: v1.2.0\n    tested: v1.1.0", "min: 1.2.0\n    tested: 1.1.0"} {
			_, err := parse(t, head+"    git: g\n    "+decl+"\n")
			var verr *schema.ValidationError
			if !errors.Is(err, schema.ErrInvalid) || !errors.As(err, &verr) || verr.Path != "/x/tested" {
				t.Errorf("%s: got %v", decl, err)
			}
		}
	})
}

// TestSourcesFormatPaths gives path and add entries that are not relative
// slash paths inside the repository. Each fails the parse with a validation
// error that names the entry.
func TestSourcesFormatPaths(t *testing.T) {
	t.Parallel()
	head := "name: core\nschema: 2\nsources:\n  " + srcName + ":\n    git: g\n    tested: v1.0.0\n"
	const xPath = "/x/path"
	msg := " is not a relative slash path inside the repository"
	cases := []struct{ name, decl, path, msg string }{
		{"path parent", "path: ../up", xPath, "path ../up" + msg},
		{"path absolute", "path: /etc", xPath, "path /etc" + msg},
		{"path backslash", `path: 'a\b'`, xPath, `path a\b` + msg},
		{"path not clean", "path: a/./b", xPath, "path a/./b" + msg},
		{"add parent", "add: [LICENSE, ../secret]", "/x/add/1", "add ../secret" + msg},
		{"add absolute", "add: [/etc/passwd]", "/x/add/0", "add /etc/passwd" + msg},
		{"add root", "add: [.]", "/x/add/0", "add ." + msg},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := parse(t, head+"    "+c.decl+"\n")
			var verr *schema.ValidationError
			if !errors.Is(err, schema.ErrInvalid) || !errors.As(err, &verr) ||
				verr.Path != c.path || verr.Message != c.msg {
				t.Fatalf("got %v, want %s: %s", err, c.path, c.msg)
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		got, err := parse(t, head+"    path: plugin/sub\n    add: [LICENSE, docs/NOTICE]\n")
		if err != nil || got[srcName].Path != "plugin/sub" || len(got[srcName].Add) != 2 {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
}

func newSpec() sources.Spec {
	return sources.Spec{
		Name: srcName, Kind: sources.KindGit, URL: "u", Track: sources.TrackReleases,
		Min: v061, Tested: v061, Path: pluginD, Add: []string{licFile}, Exclude: []string{"a/"},
		Patches: []string{patchRel},
	}
}

type hashPair struct{ prep, decl string }

func hashes(t *testing.T, s *sources.Spec, root string) hashPair {
	t.Helper()
	prep, err := s.PrepareHash(root)
	if err != nil {
		t.Fatal(err)
	}
	decl, err := s.DeclHash(root)
	if err != nil {
		t.Fatal(err)
	}
	return hashPair{prep, decl}
}

func TestPrepareHashChanges(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	err := os.MkdirAll(filepath.Join(root, "patches", "te"), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	patch := filepath.Join(root, filepath.FromSlash(patchRel))
	err = os.WriteFile(patch, []byte("--- a\n+++ b\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	base := newSpec()
	h0 := hashes(t, &base, root)
	if h1 := hashes(t, &base, root); h0 != h1 {
		t.Fatal("hash is not stable")
	}

	changes := map[string]func(s *sources.Spec){
		"exclude": func(s *sources.Spec) { s.Exclude = []string{"a/", "b"} },
		"path":    func(s *sources.Spec) { s.Path = "other" },
		"add":     func(s *sources.Spec) { s.Add = nil },
		"moved":   func(s *sources.Spec) { s.Path, s.Add = "", []string{"plugin", "LICENSE"} },
	}
	for name, f := range changes {
		s := newSpec()
		f(&s)
		h := hashes(t, &s, root)
		if h.prep == h0.prep || h.decl == h0.decl {
			t.Errorf("%s: hash did not change", name)
		}
	}

	tested := newSpec()
	tested.Tested = "v0.7.0"
	h := hashes(t, &tested, root)
	if h.prep != h0.prep || h.decl == h0.decl {
		t.Error("tested must change DeclHash only")
	}

	err = os.WriteFile(patch, []byte("--- a\n+++ c\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	h = hashes(t, &base, root)
	if h.prep == h0.prep || h.decl == h0.decl {
		t.Error("patch byte change did not change the hash")
	}
}

func TestPrepareHashErrors(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	s := newSpec()
	_, err := s.PrepareHash(root)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing patch: got %v", err)
	}
	for _, p := range []string{"../a.patch", "/etc/passwd", "a/../../b"} {
		s.Patches = []string{p}
		_, err = s.PrepareHash(root)
		var perr *sources.PatchPathError
		if !errors.Is(err, sources.ErrPatchPath) || !errors.As(err, &perr) || perr.Patch != p {
			t.Errorf("%s: got %v", p, err)
		}
		_, err = s.DeclHash(root)
		if !errors.Is(err, sources.ErrPatchPath) {
			t.Errorf("DeclHash %s: got %v", p, err)
		}
	}
	err = &sources.PatchPathError{Source: srcName, Patch: "../a"}
	if want := "x: patch ../a is not a path inside the library"; err.Error() != want {
		t.Errorf("message %q, want %q", err, want)
	}
	var nilErr *sources.PatchPathError
	if nilErr.Error() != sources.ErrPatchPath.Error() {
		t.Errorf("nil receiver: %q", nilErr.Error())
	}
}

func TestParseSpecsFirstError(t *testing.T) {
	t.Parallel()
	doc := map[string]any{}
	for _, n := range []string{"d", "b", "c", "a"} {
		doc[n] = map[string]any{"git": "g", "min": v200, "tested": v100}
	}
	for range 20 {
		_, err := sources.ParseSpecs(doc)
		verr, ok := errors.AsType[*schema.ValidationError](err)
		if !ok || verr.Path != "/a/tested" {
			t.Fatalf("got %v, want the error of source a", err)
		}
	}
}
