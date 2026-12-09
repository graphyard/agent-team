// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

const lintBinary = "../../bin/agent-team-lint"

// lintReport is the part of the golangci-lint JSON output that the test reads.
type lintReport struct {
	Issues []lintIssue `json:"Issues"` //nolint:tagliatelle // golangci-lint writes this key in PascalCase.
}

type lintIssue struct {
	FromLinter string `json:"FromLinter"` //nolint:tagliatelle // golangci-lint writes this key in PascalCase.
}

func TestLintConfigCatchesSeededViolations(t *testing.T) {
	t.Parallel()

	// make test builds the lint binary first. A run outside make may skip, but
	// CI must never skip this test silently.
	_, err := os.Stat(lintBinary)
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("lint binary missing in CI: %v", err)
		}

		t.Skip("run 'make tools' first")
	}

	cmd := exec.CommandContext(t.Context(), lintBinary, "run",
		"--config", "../../.golangci.yml",
		"--issues-exit-code", "0",
		"--output.json.path", "stdout",
		"--output.text.path", "stderr",
		"--show-stats=false",
		"./testdata/violations/...")

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("lint run failed: %v\n%s", err, out)
	}

	var report lintReport

	err = json.Unmarshal(out, &report)
	if err != nil {
		t.Fatalf("decode lint output: %v\n%s", err, out)
	}

	reported := make(map[string]bool, len(report.Issues))
	for _, issue := range report.Issues {
		reported[issue.FromLinter] = true
	}

	for _, linter := range []string{
		"nilaway",
		"goheader",
		"errcheck",
		"gochecknoglobals",
		"gochecknoinits",
		"forcetypeassert",
		"depguard",
		"gochecksumtype",
		"revive",
		"ireturn",
	} {
		if !reported[linter] {
			t.Errorf("linter %q reported no finding in testdata/violations", linter)
		}
	}
}
