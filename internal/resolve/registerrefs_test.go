// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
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

// TestRegisterReferencesAreLive checks that each register ID that a file of
// the project layer names, outside feedback/ (which holds the register and
// the run records), has a live status. So a retired rule cannot stay in a
// prompt.
func TestRegisterReferencesAreLive(t *testing.T) {
	t.Parallel()
	status := registerStatuses(t)
	refs := 0
	layer := os.DirFS(layerDir())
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
		for _, id := range registerRef.FindAllString(string(b), -1) {
			refs++
			s, ok := status[id]
			if !ok {
				t.Errorf("%s names %s, which the register does not have", name, id)
				continue
			}
			// Only these statuses let the rule of a row stay in the layer.
			if !slices.Contains([]string{"trial", "adopted", "core candidate"}, s) {
				t.Errorf("%s names %s, whose status is %q", name, id, s)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if refs == 0 {
		t.Error("read no register reference")
	}
}
