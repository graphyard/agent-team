// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// plainPerm is the mode of a file of [TarGz] that is not a script.
const plainPerm = 0o644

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
	}, "v1.0.0")

	archive := TarGz(tb, map[string]string{"bin/rel": "#!/bin/sh\necho rel\n"})
	assets := map[string][]byte{}

	var decl strings.Builder

	for _, plat := range SourcePlatforms() {
		name := "rel-" + strings.ReplaceAll(plat, "/", "-") + ".tar.gz"
		assets[name] = archive
		fmt.Fprintf(&decl, "      %s: %s\n", plat, name)
	}

	srv := ReleaseServer(tb, map[string]map[string][]byte{"v1.0.0": assets})

	core := fstest.MapFS{}
	files := map[string]string{
		"library.yaml": "name: core\nschema: 2\nsources:\n" +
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

	file := core["library.yaml"]
	if file == nil {
		tb.Fatalf("testutil: core has no library.yaml")

		return
	}

	before, rest, ok := strings.Cut(string(file.Data), head)
	if !ok {
		tb.Fatalf("testutil: core has no git source %s", name)
	}

	_, after, _ := strings.Cut(rest, "\n")
	core["library.yaml"] = &fstest.MapFile{Data: []byte(before + head + url + "\n" + after)}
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
