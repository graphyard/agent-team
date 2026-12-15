// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

var registerRef = regexp.MustCompile(`\bI-\d+\b`)

// registerStatuses reads the Status column of each row of the improvements
// register of this repository.
func registerStatuses(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(layerDir(), "feedback", "improvements.md"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	col := -1
	for line := range strings.SplitSeq(string(b), "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		if strings.TrimSpace(cells[1]) == "ID" {
			col = slices.IndexFunc(cells, func(c string) bool { return strings.TrimSpace(c) == "Status" })
			continue
		}
		if col < 0 || col >= len(cells) || !registerRef.MatchString(strings.TrimSpace(cells[1])) {
			continue
		}
		out[strings.TrimSpace(cells[1])] = strings.Trim(strings.TrimSpace(cells[col]), "`")
	}
	if len(out) == 0 {
		t.Fatal("read no register row")
	}
	return out
}

// layerRefs returns each register ID that a file of the project layer
// names, by file. It skips feedback/, which holds the register and the run
// records, and sessions/ and state/, which a build writes.
func layerRefs(layer fs.FS) (map[string][]string, error) {
	out := map[string][]string{}
	err := fs.WalkDir(layer, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name == "feedback" || name == "sessions" || name == "state" {
				return fs.SkipDir
			}
			return nil
		}
		b, err := fs.ReadFile(layer, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if ids := registerRef.FindAllString(string(b), -1); len(ids) > 0 {
			out[name] = ids
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk the project layer: %w", err)
	}
	return out, nil
}

// TestLayerRefsSkipsRecordsAndBuilds checks that layerRefs reads the
// prompt files and skips feedback/, sessions/ and state/.
func TestLayerRefsSkipsRecordsAndBuilds(t *testing.T) {
	t.Parallel()
	layer := fstest.MapFS{
		personaFile:                   {Data: []byte("rule of I-1 and I-2")},
		"fragments/refs.md":           {Data: []byte("I-4; AI-3 is a word")},
		"personas/state/y.yaml":       {Data: []byte("I-5")},
		"feedback/improvements.md":    {Data: []byte("I-9")},
		"sessions/s/system-prompt.md": {Data: []byte("I-9")},
		"state/x":                     {Data: []byte("I-9")},
	}
	got, err := layerRefs(layer)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		personaFile:             {"I-1", "I-2"},
		"fragments/refs.md":     {"I-4"},
		"personas/state/y.yaml": {"I-5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("layerRefs = %v, want %v", got, want)
	}
}

// TestRegisterReferencesAreLive checks that each register ID that a file of
// the project layer names (layerRefs) has a live status. So a retired rule
// cannot stay in a prompt.
func TestRegisterReferencesAreLive(t *testing.T) {
	t.Parallel()
	status := registerStatuses(t)
	refs, err := layerRefs(os.DirFS(layerDir()))
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) == 0 {
		t.Error("read no register reference")
	}
	live := []string{"trial", "adopted", "core candidate"}
	for name, ids := range refs {
		for _, id := range ids {
			s, ok := status[id]
			if !ok {
				t.Errorf("%s names %s, which the register does not have", name, id)
			} else if !slices.Contains(live, s) {
				t.Errorf("%s names %s, whose status is %q, want one of %q", name, id, s, live)
			}
		}
	}
}
