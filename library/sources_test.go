// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package corelib_test //nolint:revive // the import name corelib is part of the interface

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	corelib "github.com/graphyard/agent-team/library"
)

const (
	sourcesFile = "plugins/SOURCES.md"
	fence       = "```"
)

// errSources is the error of readSources.
var errSources = errors.New("bad plugin sources")

// filesRow is the row of a plugin table that gives the file count.
var filesRow = regexp.MustCompile(`^\| Files \| (\d+) \|$`)

// readSources returns the file list of each plugin that the SOURCES.md
// text records: a "## <name>" heading, a "| Files | <count> |" row and a
// fenced text block with one path for each line. It returns an error that
// matches errSources when a plugin has no count, no list or a count that
// is not the length of its list, or when a name repeats.
func readSources(text string) (map[string][]string, error) {
	files := map[string][]string{}
	counts := map[string]int{}
	name, inList := "", false
	for line := range strings.SplitSeq(text, "\n") {
		switch {
		case inList && line == fence:
			inList = false
		case inList:
			files[name] = append(files[name], line)
		case strings.HasPrefix(line, "## "):
			name = strings.TrimPrefix(line, "## ")
			if _, dup := counts[name]; dup {
				return nil, fmt.Errorf("%w: %s repeats", errSources, name)
			}
			counts[name] = -1
		case name != "" && line == fence+"text":
			inList = true
			files[name] = []string{}
		case name != "" && filesRow.MatchString(line):
			n, err := strconv.Atoi(filesRow.FindStringSubmatch(line)[1])
			if err != nil {
				return nil, fmt.Errorf("%w: %s: %w", errSources, name, err)
			}
			counts[name] = n
		default:
		}
	}
	err := checkCounts(counts, files)
	if err != nil {
		return nil, err
	}
	return files, nil
}

// checkCounts returns an error that matches errSources unless each plugin
// of counts has a file list in files of that length.
func checkCounts(counts map[string]int, files map[string][]string) error {
	for n, c := range counts {
		list, ok := files[n]
		if !ok || c != len(list) {
			return fmt.Errorf("%w: %s has count %d and %d listed files", errSources, n, c, len(list))
		}
	}
	return nil
}

func TestReadSources(t *testing.T) {
	t.Parallel()
	const one = "## a\n\n| Files | 2 |\n\n```text\nx\ny/z\n```\n"
	tests := []struct {
		name, text string
		want       map[string][]string
	}{
		{"one", one, map[string][]string{"a": {"x", "y/z"}}},
		{"two", one + "## b\n| Files | 1 |\n```text\n.w\n```\n", map[string][]string{"a": {"x", "y/z"}, "b": {".w"}}},
		{"none", "# Title\n", map[string][]string{}},
		{"count too high", "## a\n| Files | 3 |\n```text\nx\n```\n", nil},
		{"count too low", "## a\n| Files | 0 |\n```text\nx\n```\n", nil},
		{"no count", "## a\n```text\nx\n```\n", nil},
		{"no list", "## a\n| Files | 1 |\n", nil},
		{"repeated", one + one, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := readSources(tt.text)
			if tt.want == nil {
				if !errors.Is(err, errSources) {
					t.Fatalf("err = %v, want errSources", err)
				}
				return
			}
			if err != nil || !maps.EqualFunc(got, tt.want, slices.Equal) {
				t.Fatalf("readSources = %v, %v; want %v", got, err, tt.want)
			}
		})
	}
}

// embeddedFiles returns the slash path of each file below the folder dir of
// the embedded core, relative to dir, sorted.
func embeddedFiles(t *testing.T, dir string) []string {
	t.Helper()
	sub, err := fs.Sub(corelib.FS, dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	err = fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

// TestPluginSources checks that SOURCES.md records each embedded plugin
// folder and no other, and that the file list of each is the list of its
// embedded files.
func TestPluginSources(t *testing.T) {
	t.Parallel()
	text, err := os.ReadFile(sourcesFile)
	if err != nil {
		t.Fatal(err)
	}
	sources, err := readSources(string(text))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(corelib.FS, "plugins")
	if err != nil {
		t.Fatal(err)
	}
	embedded := make([]string, 0, len(entries))
	for _, e := range entries {
		embedded = append(embedded, e.Name())
	}
	recorded := slices.Sorted(maps.Keys(sources))
	if len(embedded) == 0 || !slices.Equal(embedded, recorded) {
		t.Fatalf("embedded plugins %v, SOURCES.md records %v", embedded, recorded)
	}
	for _, name := range embedded {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := embeddedFiles(t, "plugins/"+name)
			want := slices.Sorted(slices.Values(sources[name]))
			if len(files) == 0 || !slices.Equal(files, want) {
				t.Errorf("embedded files\n%v\ndiffer from SOURCES.md\n%v", files, want)
			}
		})
	}
}

// TestPluginBytesNotConverted checks that git converts no line ending in
// any embedded plugin file: each has the attribute text unset, so that
// core.autocrlf or a renormalize keeps the upstream bytes and the core
// hash. It needs git on PATH.
func TestPluginBytesNotConverted(t *testing.T) {
	t.Parallel()
	files := embeddedFiles(t, "plugins")
	if len(files) == 0 {
		t.Fatal("no embedded plugin file")
	}
	cmd := exec.CommandContext(t.Context(), "git", "check-attr", "--stdin", "text")
	cmd.Stdin = strings.NewReader("plugins/" + strings.Join(files, "\nplugins/") + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git check-attr: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != len(files) {
		t.Fatalf("git check-attr gave %d lines for %d files", len(lines), len(files))
	}
	for _, l := range lines {
		if !strings.HasSuffix(l, ": text: unset") {
			t.Errorf("%s; want text unset", l)
		}
	}
}
