// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestParent reads the proc file with the parent of a process.
func TestParent(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 6)
	for name, c := range map[string]struct {
		stat string
		want int
		err  error
	}{
		"a process":                  {"7 (sh) S 5 7 7 0", 5, nil},
		"parentheses in the name":    {"7 (a) S 9 (b)) S 5 7 7 0", 5, nil},
		"no field after the state":   {"7 (sh) S", 0, errNoParent},
		"a parent that is no number": {"7 (sh) S x 7", 0, errNoParent},
		"an empty file":              {"", 0, errNoParent},
		"no file":                    {"", 0, fs.ErrNotExist},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			proc := t.TempDir()
			err := os.Mkdir(filepath.Join(proc, "7"), 0o750)
			if err == nil && !errors.Is(c.err, fs.ErrNotExist) {
				err = os.WriteFile(filepath.Join(proc, "7", "stat"), []byte(c.stat), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := parent(proc, 7)
			if got != c.want || !errors.Is(err, c.err) {
				t.Errorf("parent = %d, %v; want %d, %v", got, err, c.want, c.err)
			}
		})
	}
}
