// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

const (
	lintBinary = "../../bin/agent-team-lint"

	// lintLimit is the time for the wait for another golangci-lint run and the
	// run of the test together. A plain go test ends the package after 10
	// minutes, with no word on the lock.
	lintLimit = 5 * time.Minute
)

var errLintLimit = errors.New("the linter did not end")

// lintReport is the part of the golangci-lint JSON output that the test reads.
type lintReport struct {
	Issues []lintIssue `json:"Issues"` //nolint:tagliatelle // golangci-lint writes this key in PascalCase.
}

type lintIssue struct {
	FromLinter string `json:"FromLinter"` //nolint:tagliatelle // golangci-lint writes this key in PascalCase.
}

// lintViolations runs the linter on testdata/violations and returns its report.
// The error has the error output of the linter. env is added to the environment.
func lintViolations(t *testing.T, limit time.Duration, env ...string) ([]byte, error) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()

	// make test builds the lint binary first.
	//nolint:gosec // The binary is the fixed path of the lint build.
	cmd := exec.CommandContext(ctx, requireBinary(t, lintBinary), "run",
		"--config", "../../.golangci.yml",
		"--issues-exit-code", "0",
		"--output.json.path", "stdout",
		"--output.text.path", "stderr",
		"--show-stats=false",
		"./testdata/violations/...")
	cmd.Env = append(os.Environ(), env...)
	// A child of the linter can hold the output open after the limit.
	cmd.WaitDelay = time.Second

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	out, err := cmd.Output()

	switch {
	case ctx.Err() != nil:
		return nil, fmt.Errorf("%w in %v. Another golangci-lint run can hold the lock: see %s\n%s",
			errLintLimit, limit, waitHelp, stderr.String())
	case err != nil:
		return nil, fmt.Errorf("run the linter: %w\n%s%s", err, out, stderr.String())
	default:
		return out, nil
	}
}

func TestLintConfigCatchesSeededViolations(t *testing.T) {
	t.Parallel()

	out, err := lintViolations(t, lintLimit)
	if err != nil {
		t.Fatal(err)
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
