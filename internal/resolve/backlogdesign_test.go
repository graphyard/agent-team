// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// backlogDesign is the design page of the item files and the indexes.
const backlogDesign = "docs/80-development/60-backlog-and-indexes.md"

// designTable returns the rows of the first table after the first line of page
// that starts with marker. A row is its cells, with no space at an end and no
// code mark. It returns nil when the page has no such line or no table after it.
func designTable(page, marker string) [][]string {
	lines := strings.Split(page, "\n")
	start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, marker) })
	if start < 0 {
		return nil
	}
	var rows [][]string
	inTable := false
	for _, line := range lines[start+1:] {
		isRow := strings.HasPrefix(line, "|")
		switch {
		case isRow:
			inTable = true
			cells := strings.Split(strings.Trim(line, "|"), "|")
			for i := range cells {
				cells[i] = strings.Trim(strings.TrimSpace(cells[i]), "`")
			}
			rows = append(rows, cells)
		case inTable:
			// The first two rows are the header and the delimiter.
			return rows[min(2, len(rows)):]
		default:
		}
	}
	return nil
}

// designPage reads the design page of this repository.
func designPage(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoDir(), backlogDesign))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// firstColumn returns the first cell of each row.
func firstColumn(rows [][]string) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r[0])
	}
	return out
}

// TestBacklogDesignValues checks that the tables of section 3.3 of the design
// name exactly the values that the checks accept: the page and the code cannot
// differ (C10).
func TestBacklogDesignValues(t *testing.T) {
	t.Parallel()
	page := designPage(t)
	statusFolders := itemStatusFolders()
	statuses := make([]string, 0, len(statusFolders))
	for s := range statusFolders {
		statuses = append(statuses, s)
	}
	tests := []struct {
		label string
		count int
		code  []string
	}{
		{"**Kind.**", 8, itemKinds()},
		{"**Priority.**", 4, itemPriorities()},
		{"**Status.**", 7, statuses},
		{"**Target.**", 28, itemTargets()},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			t.Parallel()
			defer compared()
			rows := designTable(page, tt.label)
			doc := firstColumn(rows)
			if len(doc) != tt.count || len(tt.code) != tt.count {
				t.Errorf("the page has %d values and the code %d, want %d", len(doc), len(tt.code), tt.count)
			}
			if a, b := slices.Sorted(slices.Values(doc)), slices.Sorted(slices.Values(tt.code)); !slices.Equal(a, b) {
				t.Errorf("the page has %q, the code has %q", a, b)
			}
		})
	}
	t.Run("the folder of each status", func(t *testing.T) {
		t.Parallel()
		rows := designTable(page, "**Status.**")
		got := map[string]string{}
		for _, r := range rows {
			folder := strings.TrimSuffix(r[1], "/")
			if folder == "live" {
				folder = ""
			}
			got[r[0]] = folder
		}
		if len(got) != 7 || !mapsEqual(got, statusFolders) {
			t.Errorf("the page maps %v, the code maps %v", got, statusFolders)
		}
	})
}

// mapsEqual reports whether a and b hold the same keys and values.
func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// TestBacklogGitHubMapping checks that the table of section 5 of the design has
// one row for each field of an item file, and no row for anything else: each
// item maps one to one to a GitHub issue (C17).
func TestBacklogGitHubMapping(t *testing.T) {
	t.Parallel()
	rows := designTable(designPage(t), "## 5. The mapping")
	// The rows that are no field are the title and the three sections.
	parts := []string{"# B-014: <title>", "The three sections"}
	var named []string
	for _, r := range rows {
		if slices.Contains(parts, r[0]) {
			continue
		}
		named = append(named, strings.Split(r[0], "`, `")...)
	}
	fields := itemFields()
	if len(rows) != 9 || len(fields) != 8 {
		t.Errorf("the table has %d rows and the code %d fields, want 9 and 8", len(rows), len(fields))
	}
	for _, f := range fields {
		if !slices.Contains(named, f) {
			t.Errorf("the field %s of the code has no row in the table", f)
		}
	}
	for _, n := range named {
		if !slices.Contains(fields, n) {
			t.Errorf("the row %q of the table is no field of the code", n)
		}
	}
	if !slices.Contains(firstColumn(rows), "Recurring") {
		t.Error("the table has no row for Recurring")
	}
}
