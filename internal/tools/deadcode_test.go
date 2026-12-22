// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	deadcodeScript = repoRoot + "/scripts/deadcode-check.sh"
	deadcodeBinary = repoRoot + "/bin/deadcode"
	makefile       = repoRoot + "/Makefile"
)

// deadcodeResult is the outcome of one run of scripts/deadcode-check.sh.
type deadcodeResult struct {
	exitCode int
	stderr   string
}

// runDeadcodeCheck runs scripts/deadcode-check.sh in dir with args.
func runDeadcodeCheck(t *testing.T, dir string, args ...string) deadcodeResult {
	t.Helper()

	//nolint:gosec // The arguments are the fixed paths of this test.
	cmd := exec.CommandContext(t.Context(), "sh", append([]string{absPath(t, deadcodeScript)}, args...)...)
	cmd.Dir = dir

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	err := cmd.Run()

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return deadcodeResult{exitCode: exitErr.ExitCode(), stderr: stderr.String()}
	}

	if err != nil {
		t.Fatalf("run the script: %v", err)
	}

	return deadcodeResult{stderr: stderr.String()}
}

// requireDeadcodeBinary returns the path of the deadcode binary that make
// tools builds. A run outside make may skip, but CI must never skip this
// test silently.
func requireDeadcodeBinary(t *testing.T) string {
	t.Helper()

	return requireBinary(t, deadcodeBinary)
}

// requireBinary returns the absolute path of the binary at path, which make
// tools builds. If it is missing, the test fails when CI is set, and skips
// otherwise: CI must never skip a test silently.
func requireBinary(t *testing.T, path string) string {
	t.Helper()

	_, err := os.Stat(path) //nolint:gosec // The test names each path.
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("binary missing in CI: %v", err)
		}

		t.Skip("run 'make tools' first")
	}

	return absPath(t, path)
}

// Variables that tell TestRequireBinaryChild to run requireBinary.
const (
	childPathVar = "AGENT_TEAM_REQUIRE_BINARY_PATH"
	childRunVar  = "AGENT_TEAM_REQUIRE_BINARY_CHILD"
)

// TestRequireBinaryChild is run again by TestRequireBinary, in a child
// process, with a path to check. It does nothing in a normal run. The tools
// module cannot use internal/testutil.RunChild, because it does not require
// the root module.
func TestRequireBinaryChild(t *testing.T) {
	if os.Getenv(childRunVar) == "" {
		t.Skip("run by TestRequireBinary")
	}

	t.Parallel()
	requireBinary(t, os.Getenv(childPathVar))
}

// TestRequireBinary checks the skip of requireBinary: a missing binary fails
// the test when CI is set, and skips it when CI is not set, and a binary that
// exists passes in both.
func TestRequireBinary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		ci       bool
		wantFail bool
		want     string
	}{
		{"missing in CI", "/no/such/binary", true, true, "binary missing in CI"},
		{"missing outside CI", "/no/such/binary", false, false, "--- SKIP: TestRequireBinaryChild"},
		{"present in CI", os.Args[0], true, false, "--- PASS: TestRequireBinaryChild"},
	}
	compared := countCases(t, 3)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			args := []string{"-test.run=^TestRequireBinaryChild$", "-test.v"}
			//nolint:gosec // The test binary runs itself.
			cmd := exec.CommandContext(t.Context(), os.Args[0], args...)

			cmd.Env = slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "CI=") })
			cmd.Env = append(cmd.Env, childRunVar+"=1", childPathVar+"="+tt.path)

			if tt.ci {
				cmd.Env = append(cmd.Env, "CI=1")
			}

			out, err := cmd.CombinedOutput()
			if failed := err != nil; failed != tt.wantFail {
				t.Errorf("failed = %v, want %v; output: %s", failed, tt.wantFail, out)
			}

			if !strings.Contains(string(out), tt.want) {
				t.Errorf("output has no %q: %s", tt.want, out)
			}
		})
	}
}

// deadcodeCase is one fixture module for TestDeadcodeCheck.
type deadcodeCase struct {
	name  string
	files map[string]string
	flags []string
	// dead lists the functions that the output names, in order.
	dead []string
}

const (
	mainFile  = "main.go"
	testFile  = "main_test.go"
	liveFile  = "live.go"
	pkgMain   = "package main\n\n"
	emptyMain = pkgMain + "func main() {}\n\n"
	usedMain  = pkgMain + "func main() { used() }\n\nfunc used() {}\n\n"
	liveTag   = "//go:build live\n\n"
	testsHelp = pkgMain + "import \"testing\"\n\nfunc TestHelper(t *testing.T) { helper() }\n"
)

func deadcodeCases() []deadcodeCase {
	helper := map[string]string{mainFile: emptyMain + "func helper() {}\n", testFile: testsHelp}
	tagged := map[string]string{
		mainFile: emptyMain + "func tagged() {}\n",
		liveFile: liveTag + pkgMain + "func init() { tagged() }\n",
	}

	return []deadcodeCase{
		{
			name:  "a function that nothing calls",
			files: map[string]string{mainFile: usedMain + "func unusedOne() {}\n"},
			dead:  []string{"unusedOne"},
		},
		{
			name: "two functions in two files",
			files: map[string]string{
				mainFile:   emptyMain + "func unusedOne() {}\n",
				"other.go": pkgMain + "func unusedTwo() {}\n",
			},
			dead: []string{"unusedOne", "unusedTwo"},
		},
		{
			name:  "a function that every path uses",
			files: map[string]string{mainFile: usedMain},
		},
		{name: "a function that only a test calls", files: helper, flags: []string{"-test"}},
		{name: "a function that only a test calls, without -test", files: helper, dead: []string{"helper"}},
		{
			name:  "a function that only a file with a build tag calls",
			files: tagged,
			flags: []string{"-tags", "live"},
		},
		{
			name:  "a function that only a file with a build tag calls, without the tag",
			files: tagged,
			dead:  []string{"tagged"},
		},
	}
}

// reportedFunctions returns the names that the lines "unreachable func: name"
// of the output give, in order.
func reportedFunctions(output string) []string {
	var reported []string

	for line := range strings.SplitSeq(output, "\n") {
		if _, name, ok := strings.Cut(line, "unreachable func: "); ok {
			reported = append(reported, name)
		}
	}

	return reported
}

func TestDeadcodeCheck(t *testing.T) {
	t.Parallel()

	binary := requireDeadcodeBinary(t)
	compared := countCases(t, 7)

	for _, tt := range deadcodeCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "go.mod"), "module fixture\n\ngo 1.27\n", 0o600)

			for name, text := range tt.files {
				writeFile(t, filepath.Join(dir, name), text, 0o600)
			}

			args := slices.Concat([]string{binary}, tt.flags, []string{"./..."})
			got := runDeadcodeCheck(t, dir, args...)

			if len(tt.dead) == 0 {
				if got.exitCode != 0 || got.stderr != "" {
					t.Errorf("exit %d and stderr %q, want exit 0 and no output", got.exitCode, got.stderr)
				}

				return
			}

			if got.exitCode != 1 {
				t.Errorf("exit code = %d, want 1; stderr: %s", got.exitCode, got.stderr)
			}

			if reported := reportedFunctions(got.stderr); !slices.Equal(reported, tt.dead) {
				t.Errorf("reported %q, want %q; stderr: %s", reported, tt.dead, got.stderr)
			}
		})
	}
}

func TestDeadcodeCheckFailures(t *testing.T) {
	t.Parallel()

	binary := requireDeadcodeBinary(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module fixture\n\ngo 1.27\n", 0o600)
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n", 0o600)

	tests := []struct {
		name string
		args []string
	}{
		{"a deadcode that fails", []string{binary, "./nothing/..."}},
		{"a command that does not exist", []string{filepath.Join(dir, "none"), "./..."}},
		{"no command", nil},
		{"a command and no package", []string{binary}},
	}
	compared := countCases(t, 4)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if got := runDeadcodeCheck(t, dir, tt.args...); got.exitCode == 0 {
				t.Errorf("exit code = 0, want a failure; stderr: %s", got.stderr)
			}
		})
	}
}

// makeVariable returns the value of a variable that the Makefile sets with :=.
func makeVariable(t *testing.T, name string) string {
	t.Helper()

	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + ` := (.*)$`).FindStringSubmatch(readText(t, makefile))
	if m == nil {
		t.Fatalf("the Makefile does not set %s", name)
	}

	return strings.TrimSpace(m[1])
}

// TestLintTagsAgree checks that the tags of the deadcode run are the
// build-tags of the golangci-lint config, so that each file that the linters
// read is a file that deadcode reads.
func TestLintTagsAgree(t *testing.T) {
	t.Parallel()

	config := readText(t, repoRoot+"/.golangci.yml")
	m := regexp.MustCompile(`(?m)^\s*build-tags: \[(.*)\]\s*$`).FindStringSubmatch(config)
	if m == nil {
		t.Fatal(".golangci.yml has no build-tags")
	}

	want := strings.Split(strings.ReplaceAll(m[1], " ", ""), ",")
	got := strings.Split(makeVariable(t, "LINT_TAGS"), ",")
	slices.Sort(want)
	slices.Sort(got)

	if len(want) != 2 || !slices.Equal(got, want) {
		t.Errorf("LINT_TAGS = %q, build-tags = %q, want the same two tags", got, want)
	}
}

// TestLintRunsDeadcode checks that make lint runs deadcode on the core module
// with -test and the lint tags, from the binary that make tools builds from
// the version that the tools module pins.
func TestLintRunsDeadcode(t *testing.T) {
	t.Parallel()

	text := readText(t, makefile)

	for _, want := range []string{
		"lint: $(LINT) $(DEADCODE)\n",
		"\n\tsh scripts/deadcode-check.sh $(DEADCODE) -test -tags $(LINT_TAGS) ./...\n",
		"tools: $(LINT) $(DEADCODE) $(MDLINT)\n",
		"go -C internal/tools build -o ../../$(DEADCODE) golang.org/x/tools/cmd/deadcode\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the Makefile has no %q", want)
		}
	}

	goMod := readText(t, repoRoot+"/internal/tools/go.mod")
	if !strings.Contains(goMod, "\tgolang.org/x/tools/cmd/deadcode\n") {
		t.Error("the tools module does not list deadcode as a tool, so its version is not pinned")
	}
}
