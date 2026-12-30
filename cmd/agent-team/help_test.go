// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/graphyard/agent-team/internal/testutil"
)

// Forms and texts of the help that the tests use more than once.
const (
	helpFlag    = "--help"
	shortHelp   = "-h"
	topHead     = "agent-team runs a team of coding agents in a git repository."
	usageBuild  = usageHead + " build [--team T] [--session-file F] [--id ID]"
	usageHelp   = usageHead + " help [<command>]"
	unknownTail = "\nRun agent-team help for the commands.\n"
)

// commandNames returns the name of each command, in the order of the top help.
func commandNames() []string {
	return strings.Split("init,lock,update,fetch,validate,explain,build,start,status,hc,stop,"+
		"task check,task cleanup,help,version,judge serve,judge ask", ",")
}

// bare runs args in the zero environment.
func bare(t *testing.T, args ...string) result {
	t.Helper()
	return fixture{}.execCtx(t.Context(), args...)
}

// usageOf returns the usage line of the command name.
func usageOf(t *testing.T, name string) string {
	t.Helper()
	cmd := find(name)
	if cmd == nil {
		t.Fatalf("no command %q", name)
	}
	return cmd.usage()
}

// TestHelpForms checks the exit code, the stream and the first line of each form
// of the help, and the full text of each error about a name.
func TestHelpForms(t *testing.T) {
	t.Parallel()
	noTask := func(name string) string {
		return "agent-team: \"" + name + "\" is no command: the commands of task are " +
			"\"task check\" and \"task cleanup\"\nRun agent-team help task.\n"
	}
	noJudge := func(name string) string {
		return "agent-team: \"" + name + "\" is no command: the commands of judge are " +
			"\"judge serve\" and \"judge ask\"\nRun agent-team help judge.\n"
	}
	const judgeServe = usageHead + " judge serve --parent PID --claude PATH <folder>"
	unknown := func(name string) string { return "agent-team: unknown command \"" + name + "\"" + unknownTail }
	cases := []struct {
		args []string
		code int
		want string // The first line of the help, or the full text of an error.
	}{
		{nil, 2, topHead},
		{[]string{nameHelp}, 0, topHead},
		{[]string{helpFlag}, 0, topHead},
		{[]string{shortHelp}, 0, topHead},
		{[]string{"-help"}, 0, topHead},
		{[]string{nameHelp, nameBuild}, 0, usageBuild},
		{[]string{helpFlag, nameBuild}, 0, usageBuild},
		{[]string{shortHelp, nameBuild}, 0, usageBuild},
		{[]string{nameBuild, helpFlag}, 0, usageBuild},
		{[]string{nameBuild, shortHelp}, 0, usageBuild},
		{[]string{nameBuild, extra, helpFlag}, 0, usageBuild},
		{[]string{nameBuild, idFlag, "x", helpFlag}, 0, usageBuild},
		{[]string{nameBuild, helpFlag, bogusFlag}, 0, usageBuild},
		{[]string{nameVersion, helpFlag}, 0, usageHead + " version"},
		{[]string{nameHelp, nameHelp}, 0, usageHelp},
		{[]string{nameHelp, helpFlag}, 0, usageHelp},
		{[]string{nameHC, "s", helpFlag}, 0, usageHead + " hc [--print-env] [<session>] [-- <args>]"},
		{[]string{nameHelp, taskCmd}, 0, "usage: " + synopsis},
		{[]string{taskCmd, helpFlag}, 0, "usage: " + synopsis},
		{[]string{taskCmd, shortHelp}, 0, "usage: " + synopsis},
		{[]string{nameHelp, taskCmd, checkCmd}, 0, "usage: " + synopsis},
		{[]string{taskCmd, checkCmd, "d", helpFlag}, 0, "usage: " + synopsis},
		{[]string{bogus}, 2, unknown(bogus)},
		{[]string{bogus, helpFlag}, 2, unknown(bogus)},
		{[]string{nameHelp, bogus}, 2, unknown(bogus)},
		{[]string{nameHelp, nameBuild, extra}, 2, unknown("build extra")},
		{[]string{applyFlag, taskCmd, cleanupCmd, "d"}, 2, unknown(applyFlag)},
		{[]string{taskCmd}, 2, noTask("task")},
		{[]string{taskCmd, bogus}, 2, noTask("task bogus")},
		{[]string{nameHelp, taskCmd, bogus}, 2, noTask("task bogus")},
		{[]string{nameHelp, judgeCmd}, 0, judgeServe},
		{[]string{judgeCmd, helpFlag}, 0, judgeServe},
		// The guard lets this one pass, so it must not get as far as judge ask.
		{[]string{judgeCmd, helpFlag, askCmd, "/d", "--", "x"}, 0, judgeServe},
		{[]string{judgeCmd, askCmd, helpFlag}, 0, usageHead + " judge ask <folder> [-- <argument>...]"},
		{[]string{judgeCmd}, 2, noJudge("judge")},
		{[]string{judgeCmd, bogus}, 2, noJudge("judge bogus")},
	}
	compared := testutil.CountCases(t, 36)
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := bare(t, c.args...)
			text, other := r.stdout, r.stderr
			if c.code != 0 {
				text, other = r.stderr, r.stdout
			}
			first, _, _ := strings.Cut(text, "\n")
			if r.code != c.code || other != "" || (first != c.want && text != c.want) {
				t.Errorf("%+v, want code %d and %q", r, c.code, c.want)
			}
		})
	}
}

// TestHelpOfFirstWord checks that the help of the first word of two commands has the
// help of both.
func TestHelpOfFirstWord(t *testing.T) {
	t.Parallel()
	help := func(args ...string) string {
		return bare(t, append([]string{nameHelp}, args...)...).stdout
	}
	for first, second := range map[string][2]string{taskCmd: {checkCmd, cleanupCmd}, judgeCmd: {serveCmd, askCmd}} {
		got, want := help(first), help(first, second[0])+"\n"+help(first, second[1])
		if got != want {
			t.Errorf("help %s = %q, want %q", first, got, want)
		}
	}
}

// TestHelpText compares the top help and the help of each command with the golden
// file, and checks that no line has more than 80 characters.
func TestHelpText(t *testing.T) {
	t.Parallel()
	var all strings.Builder
	names := append([]string{""}, commandNames()...)
	for _, name := range names {
		r := bare(t, append([]string{nameHelp}, strings.Fields(name)...)...)
		if r.code != 0 || r.stdout == "" {
			t.Errorf("help %s: %+v", name, r)
		}
		fmt.Fprintf(&all, "== help %s\n%s", name, r.stdout)
	}
	lines := 0
	for line := range strings.Lines(all.String()) {
		lines++
		if n := utf8.RuneCountInString(strings.TrimSuffix(line, "\n")); n > 80 {
			t.Errorf("%d characters, want at most 80: %s", n, line)
		}
	}
	if lines < 100 {
		t.Errorf("compared %d lines, want 100 or more", lines)
	}
	testutil.AssertGolden(t, filepath.Join("testdata", "help.txt"), []byte(all.String()))
}

// TestHelpHasEachFlag gives each flag to each command: the command takes it if and
// only if its help has a row for it. With --help after the flag, no command runs.
func TestHelpHasEachFlag(t *testing.T) {
	t.Parallel()
	flags := []string{
		"--team T", "--session-file F", "--id ID", "--member M", "--task F", "--hc-prefix P",
		"--print-env", "--landing", "--apply", "--keep-branch", "--parent PID", "--claude PATH",
	}
	compared, taken := 0, 0
	for _, name := range commandNames() {
		words := strings.Fields(name)
		help := bare(t, append([]string{nameHelp}, words...)...).stdout
		for _, row := range flags {
			compared++
			arg, value, hasValue := strings.Cut(row, " ")
			if hasValue {
				arg += "=" + value
			}
			r := bare(t, append(slices.Clone(words), arg, helpFlag)...)
			inHelp := strings.Contains(help, "\n  "+row+"  ")
			switch {
			case r.code == 0 && r.stdout == help && inHelp:
				taken++
			case r.code == 2 && r.stdout == "" && !inHelp:
			default:
				t.Errorf("%s %s: the help has a row: %t, and the command gives %+v", name, arg, inHelp, r)
			}
		}
	}
	if compared != 204 || taken != 14 {
		t.Errorf("compared %d pairs and %d flags were taken, want 204 and 14", compared, taken)
	}
}

// TestHelpWriteFailure checks that a help that cannot be written exits 1.
func TestHelpWriteFailure(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{helpFlag}, {nameBuild, helpFlag}, {nameHelp, taskCmd}} {
		var errb bytes.Buffer
		if code := run(t.Context(), args, failWriter{}, &errb, environment{}); code != 1 {
			t.Errorf("%q: code %d, want 1", args, code)
		}
	}
}

// parsed describes what read makes of args: the command with its flags, its
// arguments and those for hc, or the help or the error.
func parsed(args []string) string {
	c, got, err := read(args)
	var usage *usageError
	var name *nameError
	switch {
	case errors.Is(err, flag.ErrHelp):
		return "help " + c.name
	case errors.As(err, &usage):
		return "usage " + c.name
	case errors.As(err, &name):
		return "no command"
	case err != nil:
		return err.Error()
	default:
	}
	var flags []string
	for _, f := range []struct{ name, value string }{
		{flagTeam, got.team},
		{"session-file", got.sessionFile},
		{"id", got.id},
		{"member", got.member},
		{flagTask, got.task},
		{"hc-prefix", got.hcPrefix},
		{"parent", got.parent},
		{"claude", got.claude},
	} {
		if f.value != "" {
			flags = append(flags, f.name+"="+f.value)
		}
	}
	for _, f := range []struct {
		name string
		on   bool
	}{
		{"landing", got.landing}, {"apply", got.apply}, {"keep-branch", got.keepBranch}, {"print-env", got.printEnv},
	} {
		if f.on {
			flags = append(flags, f.name)
		}
	}
	return fmt.Sprintf("%s %q %q %q", c.name, flags, got.rest, got.passed)
}

// TestFlagsAnywhere checks the rule for flags with the command lines of
// testdata/flags.txt: the first "--" ends the flags, and before it a flag stands
// before or after the arguments.
func TestFlagsAnywhere(t *testing.T) {
	t.Parallel()
	forms, err := os.ReadFile(filepath.Join("testdata", "flags.txt"))
	if err != nil {
		t.Fatal(err)
	}
	compared := testutil.CountCases(t, 79)
	for form := range strings.Lines(string(forms)) {
		line, want, ok := strings.Cut(strings.TrimSuffix(form, "\n"), " => ")
		if !ok {
			continue
		}
		compared()
		args := strings.Fields(line)
		for i := range args {
			args[i] = strings.Trim(args[i], "'")
		}
		if got := parsed(args); got != want {
			t.Errorf("agent-team %s: read %s, want %s", line, got, want)
		}
	}
}

// TestExplainListsMembers checks that explain names the members of the team only
// when no --member is there: an empty name is an error.
func TestExplainListsMembers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	write(t, filepath.Join(f.root, ".agent-team", "teams", "dev.yaml"),
		"name: dev\nmembers:\n  tester: {persona: ext:personas/tester}\n  coder: {persona: ext:personas/tester}\n")
	f.mustOK(t, nameLock)
	if got := f.mustOK(t, nameExplain, teamFlag, devTeam); got != "coder\ntester\n" {
		t.Errorf("the members: %q, want coder and tester", got)
	}
	const want = "agent-team explain: the flag --member needs a value\n" +
		"usage: agent-team explain [--team T] [--member M]\n"
	for _, args := range [][]string{{memberFlag, ""}, {memberFlag + "="}} {
		r := f.exec(append([]string{nameExplain, teamFlag, devTeam}, args...)...)
		if r != (result{2, "", want}) {
			t.Errorf("%q: %+v, want code 2 and %q", args, r, want)
		}
	}
}

// TestCommandsInDocs checks that the design has the usage line of each command.
func TestCommandsInDocs(t *testing.T) {
	t.Parallel()
	const page = "docs/20-config-generator.md"
	text := testutil.PagePart(t, page, "\n## 10. Commands\n", "\n### 10.1")
	compared := testutil.CountCases(t, 17)
	for _, name := range commandNames() {
		compared()
		line := strings.TrimSpace(strings.TrimPrefix(usageOf(t, name), "usage: "))
		if form := "| `" + line + "` |"; !strings.Contains(text, form) {
			t.Errorf("%s has no %q", page, form)
		}
	}
}
