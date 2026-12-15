// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"strings"
	"testing"
)

// TestTestRunsFunctionCoverage checks that make test measures each package
// through the tests of all packages, turns that profile into a function
// report, and runs the function coverage check on it with the allow list, and
// that git ignores the two files that the run writes.
func TestTestRunsFunctionCoverage(t *testing.T) {
	t.Parallel()

	makeText := readText(t, makefile)
	ignored := readText(t, repoRoot+"/.gitignore")

	checks := []struct{ text, want string }{
		{makeText, "-coverpkg=./... -coverprofile=coverage-funcs.out"},
		{makeText, "go tool cover -func=coverage-funcs.out -o coverage-funcs.txt"},
		{makeText, "-funcs ../../coverage-funcs.txt \\\n\t\t-allow ../../.coverage-funcs.json"},
		{ignored, "\ncoverage-funcs.out\n"},
		{ignored, "\ncoverage-funcs.txt\n"},
	}
	compared := countCases(t, 5)

	for _, c := range checks {
		compared()

		if !strings.Contains(c.text, c.want) {
			t.Errorf("the Makefile or .gitignore has no %q", c.want)
		}
	}
}
