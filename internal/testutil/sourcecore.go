// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	corelib "github.com/graphyard/agent-team/library"
)

const (
	// plainPerm is the mode of a file of [TarGz] that is not a script.
	plainPerm = 0o644
	// libraryFile is the file of a library that declares its sources.
	libraryFile = "library.yaml"
	// fixtureTag is the tag of each fixture source.
	fixtureTag = "v1.0.0"
)

// SourcePlatforms lists the platforms that the release source of
// [SourceCore] has an archive for.
func SourcePlatforms() []string {
	return []string{"darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64"}
}

// SourceCore returns a small core library with three sources and one team:
//
//   - tool: a git source at tag v1.0.0 (tested v1.0.0) with the files
//     plugin.json and bin/tool;
//   - rel: a release source at v1.0.0 (tested v1.0.0) whose archive holds
//     bin/rel, for each platform of [SourcePlatforms];
//   - spare-x: the same repository as tool, which no capability uses.
//
// The team core:teams/default has the member lead with the persona
// personas/lead. Its capabilities are tool, which gives the plugin
// source:tool, and rel, which defines the MCP server rel with the command
// {{source.rel}}/bin/rel. extra adds or replaces files of the core. The
// release server closes when the test ends. It fails tb on an error.
func SourceCore(tb testing.TB, extra map[string]string) fstest.MapFS {
	tb.Helper()

	toolURL := GitSource(tb, map[string]string{
		"plugin.json": "{\"name\": \"tool\"}\n",
		"bin/tool":    "#!/bin/sh\necho tool\n",
	}, fixtureTag)

	archive := TarGz(tb, map[string]string{"bin/rel": "#!/bin/sh\necho rel\n"})
	assets := map[string][]byte{}

	var decl strings.Builder

	for _, plat := range SourcePlatforms() {
		name := "rel-" + strings.ReplaceAll(plat, "/", "-") + ".tar.gz"
		assets[name] = archive
		fmt.Fprintf(&decl, "      %s: %s\n", plat, name)
	}

	srv := ReleaseServer(tb, map[string]map[string][]byte{fixtureTag: assets})

	core := fstest.MapFS{}
	files := map[string]string{
		libraryFile: "name: core\nschema: 2\nsources:\n" +
			"  tool:\n    git: " + toolURL + "\n    tested: v1.0.0\n" +
			"  spare-x:\n    git: " + toolURL + "\n    tested: v1.0.0\n" +
			"  rel:\n    release: " + srv + "\n    tested: v1.0.0\n    checksums: SHA256SUMS\n" +
			"    assets:\n" + decl.String(),
		"teams/default.yaml": "name: default\nmembers:\n  lead: {persona: personas/lead}\n",
		"personas/lead.yaml": "model: {name: sonnet, effort: medium}\npermission_mode: manual\n" +
			"capabilities: [tool, rel]\n",
		"capabilities/tool.yaml": "description: A plugin from a git source.\nclaude:\n  plugins: [source:tool]\n",
		"capabilities/rel.yaml": "description: An MCP server from a release source.\nmcp_servers:\n" +
			"  rel:\n    command: \"{{source.rel}}/bin/rel\"\n    args: [serve]\n",
	}
	maps.Copy(files, extra)

	for name, content := range files {
		core[name] = &fstest.MapFile{Data: []byte(content)}
	}

	return core
}

// TarGz returns a .tar.gz archive with files, a map from slash path to
// content, in path order. A content that starts with "#!" gets the mode 0755,
// each other file 0644. The archive has no times, so the same files give the
// same bytes. It fails tb on an error.
func TarGz(tb testing.TB, files map[string]string) []byte {
	tb.Helper()

	var buf bytes.Buffer

	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	var err error

	for _, name := range slices.Sorted(maps.Keys(files)) {
		mode := int64(plainPerm)
		if strings.HasPrefix(files[name], scriptPrefix) {
			mode = scriptPerm
		}

		err = tw.WriteHeader(&tar.Header{
			Name: name, Mode: mode, Size: int64(len(files[name])), Typeflag: tar.TypeReg,
		})
		if err == nil {
			_, err = tw.Write([]byte(files[name]))
		}

		if err != nil {
			break
		}
	}

	err = errors.Join(err, tw.Close(), gz.Close())
	if err != nil {
		tb.Fatalf(failFormat, err)
	}

	return buf.Bytes()
}

// MoveSource sets the git URL of the source name in the library.yaml of
// core, a core of [SourceCore], to url. It fails tb when core has no git
// source name.
func MoveSource(tb testing.TB, core fstest.MapFS, name, url string) {
	tb.Helper()

	head := "  " + name + ":\n    git: "

	file := core[libraryFile]
	if file == nil {
		tb.Fatalf("testutil: core has no library.yaml")

		return
	}

	before, rest, ok := strings.Cut(string(file.Data), head)
	if !ok {
		tb.Fatalf("testutil: core has no git source %s", name)
	}

	_, after, _ := strings.Cut(rest, "\n")
	core[libraryFile] = &fstest.MapFile{Data: []byte(before + head + url + "\n" + after)}
}

// CheckNoSources fails tb when the cache folder cache holds a prepared
// source, an unpacked release or a download.
func CheckNoSources(tb testing.TB, cache string) {
	tb.Helper()

	for _, d := range []string{"sources", "releases", "downloads"} {
		_, err := os.Stat(filepath.Join(cache, d))
		if !errors.Is(err, os.ErrNotExist) {
			tb.Errorf("testutil: cache has %s: %v", d, err)
		}
	}
}

// FixtureCore returns the embedded core library with the sources of its
// library.yaml replaced by local fixtures of the same names, so that a test
// can lock and build the core team without the network:
//
//   - plain-english: a git source at tag v1.0.0 with .claude-plugin/plugin.json
//     and the script scripts/check.sh; it leaves out .github/;
//   - tokeneconomizer: a git source at tag v1.0.0 whose folder plugin/ is the
//     tool, with LICENSE added from the root and slash-commands/toolprune.md
//     left out. The real one has track branch; the fixture has track releases,
//     so that a lock prints no warning;
//   - codegraph: a release source at v1.0.0 whose archive holds
//     codegraph/bin/codegraph, with strip 1, for each platform of
//     [SourcePlatforms].
//
// The personas, teams, fragments and capabilities are those of the embedded
// core. The URLs change from run to run, so the content hash of the core
// does too. The release server closes when the test ends. It fails tb on an
// error.
func FixtureCore(tb testing.TB) fstest.MapFS {
	tb.Helper()

	core := fstest.MapFS{}

	err := fs.WalkDir(corelib.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		data, err := fs.ReadFile(corelib.FS, p)
		core[p] = &fstest.MapFile{Data: data}

		return err //nolint:wrapcheck // a test fixture
	})
	if err != nil {
		tb.Fatalf(failFormat, err)
	}

	file := core[libraryFile]
	if file == nil {
		tb.Fatalf("testutil: the core has no %s", libraryFile)

		return nil
	}

	head, _, ok := strings.Cut(string(file.Data), "\nsources:\n")
	if !ok {
		tb.Fatalf("testutil: the core library.yaml has no sources")
	}

	peURL := GitSource(tb, map[string]string{
		".claude-plugin/plugin.json": "{\"name\": \"plain-english\"}\n",
		"scripts/check.sh":           "#!/bin/sh\necho check\n",
		".github/ci.yml":             "on: push\n",
	}, fixtureTag)
	teURL := GitSource(tb, map[string]string{
		"plugin/.claude-plugin/plugin.json":  "{\"name\": \"tokeneconomizer\"}\n",
		"plugin/scripts/te":                  "#!/bin/sh\necho te\n",
		"plugin/slash-commands/toolprune.md": "te toolprune apply\n",
		"LICENSE":                            "MIT\n",
	}, fixtureTag)

	archive := TarGz(tb, map[string]string{"codegraph/bin/codegraph": "#!/bin/sh\necho 1.0.0\n"})
	assets := map[string][]byte{}

	var decl strings.Builder

	for _, plat := range SourcePlatforms() {
		name := "codegraph-" + strings.ReplaceAll(plat, "/", "-") + ".tar.gz"
		assets[name] = archive
		fmt.Fprintf(&decl, "      %s: %s\n", plat, name)
	}

	srv := ReleaseServer(tb, map[string]map[string][]byte{fixtureTag: assets})

	core[libraryFile] = &fstest.MapFile{Data: []byte(head + "\nsources:\n" +
		"  plain-english:\n    git: " + peURL + "\n    tested: v1.0.0\n    exclude: [.github/]\n" +
		"  tokeneconomizer:\n    git: " + teURL + "\n    tested: v1.0.0\n" +
		"    path: plugin\n    add: [LICENSE]\n    exclude: [slash-commands/toolprune.md]\n" +
		"  codegraph:\n    release: " + srv + "\n    tested: v1.0.0\n    checksums: SHA256SUMS\n    strip: 1\n" +
		"    assets:\n" + decl.String())}

	return core
}
