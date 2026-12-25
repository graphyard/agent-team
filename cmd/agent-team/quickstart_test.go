// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	programName = "agent-team"
	// varTestCore names the folder with the built-in library for the test program
	// when it runs as agent-team.
	varTestCore = "AGENT_TEAM_TEST_CORE"
	readmePage  = "README.md"
	guidePage   = "docs/07-user-guide.md"
)

// TestMain runs the tests. When the test program has the name agent-team, it is
// that program, with the built-in library of the folder in varTestCore.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == programName {
		e := systemEnvironment()
		e.core = os.DirFS(os.Getenv(varTestCore))
		os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, e))
	}
	m.Run()
}

// bashBlocks returns the bash blocks of text.
func bashBlocks(text string) []string {
	found := regexp.MustCompile("(?ms)^ *```bash\n(.*?\n) *```$").FindAllStringSubmatch(text, -1)
	blocks := make([]string, len(found))
	for i, m := range found {
		blocks[i] = m[1]
	}
	return blocks
}

// bash returns the command that runs script and stops at its first error.
func bash(t *testing.T, script string) *exec.Cmd {
	t.Helper()
	return exec.CommandContext(t.Context(), "bash", "-euc", script) //nolint:gosec // G204: a page of the repository
}

// commandLines returns the arguments of each call of agent-team in block, as bash
// gives them to the program.
func commandLines(t *testing.T, block string) [][]string {
	t.Helper()
	const start = "agent-team() { printf '%s\\0' \"$@\"; echo; }\ndir=/session name=lead space=1 args=lead\n"
	calls := regexp.MustCompile(`(?m)\$\((agent-team .*)\)|^ *(agent-team .*)$`).FindAllStringSubmatch(block, -1)
	if len(calls) == 0 {
		return nil
	}
	script := make([]string, len(calls))
	for i, c := range calls {
		script[i] = c[1] + c[2]
	}
	out, err := bash(t, start+strings.Join(script, "\n")).Output()
	if err != nil {
		t.Fatalf("bash cannot read the calls of %q: %v", block, err)
	}
	var lines [][]string
	for line := range strings.Lines(string(out)) {
		lines = append(lines, strings.Split(strings.TrimSuffix(line, "\x00\n"), "\x00"))
	}
	if len(lines) != len(calls) {
		t.Fatalf("bash made %d calls of %d in %q", len(lines), len(calls), block)
	}
	return lines
}

// blockProblems returns what a reader who pastes block into a shell trips over. The
// calls of agent-team in it have the arguments calls.
func blockProblems(block string, calls [][]string) []string {
	var problems []string
	if regexp.MustCompile(`(?m)(^|\s)#`).MatchString(block) {
		problems = append(problems, "a comment: zsh gives its words to the command")
	}
	if regexp.MustCompile(`(?m)^ *(claude setup-token|read |agent-team hc .* attach ).*\n\s*\S`).MatchString(block) {
		problems = append(problems, "a line after a program that reads the terminal")
	}
	started := false
	for _, args := range calls {
		cmd, c, err := read(args)
		if err != nil {
			problems = append(problems, "agent-team refuses it: "+err.Error())
			continue
		}
		needs := slices.Contains([]string{nameStart, nameHC, nameStatus, nameStop}, cmd.name)
		if needs && len(c.rest) == 0 {
			problems = append(problems, "no session: start needs one, and macOS cannot find the team")
		}
		started = started || cmd.name == nameStart
		if started && len(c.passed) > 0 && c.passed[0] == "send" {
			problems = append(problems, "a send after a start: hc refuses it while the member settles")
		}
	}
	return problems
}

// TestQuickStart runs the first block of the quick start as written, and checks each
// bash block of the README and of the guide.
func TestQuickStart(t *testing.T) {
	t.Parallel()
	quick := bashBlocks(testutil.PagePart(t, readmePage, "\n## Quick start\n", "\n## "))
	if len(quick) != 5 {
		t.Fatalf("%d blocks in the quick start, want 5", len(quick))
	}
	f := emptyRepo(t, testutil.FixtureCore(t))
	bin, core := t.TempDir(), t.TempDir()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	err = os.Symlink(program, filepath.Join(bin, programName))
	if err != nil {
		t.Fatal(err)
	}
	err = os.CopyFS(core, f.core)
	if err != nil {
		t.Fatal(err)
	}
	cmd := bash(t, quick[0]+`printf %s "$dir"`)
	cmd.Dir = f.root
	cmd.Env = []string{
		"PATH=" + bin + string(filepath.ListSeparator) + os.Getenv("PATH"), "HOME=" + t.TempDir(),
		"XDG_CACHE_HOME=" + f.cache, "XDG_DATA_HOME=" + t.TempDir(), varTestCore + "=" + core,
		"GOCOVERDIR=" + t.TempDir(), // a test program with coverage warns on stderr without it
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	dir, err := cmd.Output()
	if want := nextBuild + nextLine(string(dir), nameBuild); err != nil || stderr.String() != want {
		t.Fatalf("the first block: %v, stderr %q, want %q", err, &stderr, want)
	}
	readFile(t, filepath.Join(string(dir), "manifest.json"))

	blocks, calls := 0, 0
	for _, page := range []string{readmePage, guidePage} {
		for _, block := range bashBlocks(testutil.PagePart(t, page, "", "")) {
			lines := commandLines(t, block)
			blocks, calls = blocks+1, calls+len(lines)
			if problems := blockProblems(block, lines); len(problems) > 0 {
				t.Errorf("%s: %q\nin the block\n%s", page, problems, block)
			}
		}
	}
	if blocks != 19 || calls != 16 {
		t.Errorf("checked %d blocks with %d calls of agent-team, want 19 and 16", blocks, calls)
	}
}

// TestBlockProblems checks that TestQuickStart refuses each bad block for its reason,
// and takes the good forms that look like one.
func TestBlockProblems(t *testing.T) {
	t.Parallel()
	const comment, after, noSession, refused = "a comment", "a line after", "no session", "agent-team refuses it"
	const early, send = "a send after a start", "agent-team hc \"$dir\" -- send lead \"Hi.\"\n"
	compared := testutil.CountCases(t, 19)
	for _, tt := range []struct{ name, block, want string }{
		{"a comment line", "# build it\nagent-team build\n", comment},
		{"a comment after a command", "claude setup-token # one year\n", comment},
		{"a line after the login", "claude setup-token\nagent-team build\n", after},
		{"a line after read", "read -rs TOKEN\nexport TOKEN\n", after},
		{"a line after attach", "agent-team hc \"$dir\" -- attach lead\n\nagent-team stop \"$dir\"\n", after},
		{"hc", "agent-team hc -- send lead \"Hi.\"\n", noSession},
		{"hc in a substitution", "eval \"$(agent-team hc --print-env)\"\n", noSession},
		{"status", "agent-team status\n", noSession},
		{"stop", "agent-team stop\n", noSession},
		{"a flag that build has not", "dir=$(agent-team build --tem x)\n", refused},
		{"an unknown command", "agent-team bild\n", refused},
		{"start with no session", "agent-team start\n", noSession},
		{"send after start", "agent-team start \"$dir\"\n" + send, early},
		{"send some lines after start", "agent-team start \"$dir\"\nagent-team status \"$dir\"\n" + send, early},
		{"only send", send, ""},
		{"send before start", send + "agent-team start \"$dir\"\n", ""},
		{"read in a loop", "while read -r name; do\n  agent-team hc \"$dir\" -- label \"$name\" a=b\ndone\n", ""},
		{"read and export", "read -rs TOKEN && export TOKEN\n", ""},
		{"attach at the end", "agent-team start \"$dir\"\nagent-team hc \"$dir\" -- attach lead\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			problems := blockProblems(tt.block, commandLines(t, tt.block))
			if tt.want == "" && len(problems) == 0 {
				return
			}
			if tt.want == "" || len(problems) != 1 || !strings.HasPrefix(problems[0], tt.want) {
				t.Errorf("problems %q, want one that starts with %q", problems, tt.want)
			}
		})
	}
}

// TestTaskNeedsARemote checks that a reader learns what a task needs before the first
// start of the team.
func TestTaskNeedsARemote(t *testing.T) {
	t.Parallel()
	const need = "A task needs a remote with a commit on its default branch"
	compared := testutil.CountCases(t, 2)
	for page, part := range map[string]string{readmePage: "\n## Quick start\n", guidePage: "\n## Run a team\n"} {
		t.Run(page, func(t *testing.T) {
			t.Parallel()
			defer compared()
			before := testutil.PagePart(t, page, part, "\nagent-team start ")
			if !strings.Contains(strings.Join(strings.Fields(before), " "), need) {
				t.Errorf("%s does not say %q before the first start", page, need)
			}
		})
	}
}

// TestGlossaryIsLinked checks the pages that send a reader to the glossary.
func TestGlossaryIsLinked(t *testing.T) {
	t.Parallel()
	const inDocs = "](08-glossary.md)"
	compared := testutil.CountCases(t, 3)
	for page, link := range map[string]string{
		readmePage: "](docs/08-glossary.md)", guidePage: inDocs, "docs/05-overview.md": inDocs,
	} {
		t.Run(page, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if !strings.Contains(testutil.PagePart(t, page, "", ""), link) {
				t.Errorf("%s has no link %s", page, link)
			}
		})
	}
}
