// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// herdrCalls are the calls of herdr, and of the commands that control the team or can
// start claude.
func herdrCalls() []string {
	return []string{
		"hc ls", "hc --version", "/usr/local/bin/hc ls", "herdr", "herdr-core serve", "herdr-app ls",
		"timeout 5 hc ls",
		"(hc ls)", "echo $(hc ls)", "hc ls | cat", "xargs hc send x", "find . -name x -exec hc ls {} +",
		"HC_SESSION=x hc ls",
		"agent-team hc x -- ls", "agent-team start x", "agent-team stop", "/x/bin/agent-team stop x",
		"agent-team st$x",
		"c=stop; agent-team $c", "agent-team $(echo stop)",
		// Only the first word after the command is its help.
		"agent-team start x --help", "agent-team stop x -h", "agent-team hc -- --help", "agent-team start --help=x",
		"h=--help; agent-team start $h", "agent-team $c --help",
		// judge ask becomes claude when it has a token, also a made-up one.
		"agent-team judge ask /x -- mcp list", "CLAUDE_CODE_OAUTH_TOKEN=x agent-team judge ask /x -- mcp list",
		"env CLAUDE_CODE_OAUTH_TOKEN=x agent-team judge ask /x -- mcp list",
		"/x/bin/agent-team judge ask /x -- mcp list",
		"agent-team judge ask /x -- --help", "agent-team judge ask --help",
		"agent-team judge serve --parent 1 --claude /x/claude /x", "agent-team judge",
		"c=judge; agent-team $c ask /x",
	}
}

// teamHelpCalls are the calls that only print the usage of these commands.
func teamHelpCalls() []string {
	return []string{
		"agent-team start --help", "agent-team start -h", "agent-team stop --help", "agent-team stop -h",
		"agent-team hc --help", "agent-team hc -h", "agent-team status --help", "agent-team status -h",
		"timeout 5 /x/bin/agent-team start --help | head", "agent-team help start", "agent-team help stop",
		"agent-team judge --help", "agent-team judge -h", "agent-team help judge",
		// The program prints the usage and reads no word after the help.
		"CLAUDE_CODE_OAUTH_TOKEN=x agent-team judge --help ask /x -- mcp list",
	}
}

// statusCalls are the calls of agent-team status, which only a member with the
// persona key guard.status may run.
func statusCalls() []string {
	return []string{
		"agent-team status", "agent-team status x", "/x/bin/agent-team status", "timeout 60 agent-team status",
	}
}

// plainHerdrWords are calls of the normal work that only name herdr or its
// variables.
func plainHerdrWords() []string {
	return []string{
		"agent-team validate", "agent-team build", "agent-team task check x", "agent-team lock", "agent-team --help",
		"agent-team validate $x", "agent-team", "go run ./cmd/agent-team validate",
		"go test ./internal/teamcore -run TestHC",
		"grep -rn 'HC_SESSION=' docs", "grep -rn hc docs", "git grep -n HC_SESSION -- library", "echo $HC_SESSION",
		"echo HC_SESSION=x", "command -v hc", "which hc", "ls testdata/hc", "cat testdata/hc/get.json",
		"git commit -F hc",
		"HCX=1 sh script.sh", "export HCX=1 PATH=$PATH", "env -u HCX sh script.sh", "codegraph sync hc",
		"printenv HC_SESSION",
	}
}

// variableChanges are the changes of the variable name. In some, bash gives the
// name only after it expands braces or a variable. The last two change nothing, and
// the docs say that they count as a change.
func variableChanges(name string) []string {
	last := len(name) - 1
	part := strings.LastIndex(name, "_") + 1
	inName := strings.NewReplacer("NAME", name, "LETTER", name[:last]+"{"+name[last:]+",S}",
		"PART", name[:part]+"{"+name[part:]+",X}")
	calls := []string{
		"NAME=x sh script.sh", "NAME=x", "NAME= sh script.sh", "NAME+=x", "A=1 NAME=x sh script.sh",
		"export NAME=x", "export NAME", "export A=1 NAME=x", "export 'NAME'=x", "unset NAME", "unset -v NAME",
		"declare -x NAME=x", "typeset NAME=x", "readonly NAME=x", "f() { local NAME=x; }",
		"command export NAME=x", "builtin export NAME=x", "command unset NAME",
		"env -u NAME sh script.sh", "env -uNAME sh script.sh", "env -iu NAME sh script.sh",
		"env --unset=NAME sh script.sh", "env --uns=NAME sh script.sh", "env --unset NAME sh script.sh",
		"env NAME=/x sh script.sh", "env A=1 NAME=/x sh script.sh", "sudo NAME=/x sh script.sh",
		"find . -exec env NAME=x sh script.sh ;",
		"export PART=y", "unset LETTER", "export {NAME,X}=y", "declare -x PART=y",
		"env --unset=LETTER sh script.sh", "n=NAME; export $n=x",
		"declare -p NAME", "unset -f NAME",
	}
	for i, call := range calls {
		calls[i] = inName.Replace(call)
	}
	return calls
}

// TestGuardVariables checks that the rules hc and claude refuse the same changes,
// each for its own variable.
func TestGuardVariables(t *testing.T) {
	t.Parallel()
	ofHerdr, ofClaude := variableChanges("HC_SESSION"), variableChanges(configEnv)
	checkGuardSets(t, []guardSet{
		{"herdr, developer", memberDev, ruleHC, ofHerdr, 36},
		{"herdr, lead", memberLead, ruleHC, ofHerdr, 36},
		{"claude, developer", memberDev, ruleClaude, ofClaude, 36},
		{"claude, lead", memberLead, ruleClaude, ofClaude, 36},
	})
}

// TestGuardHC checks that the guard refuses each direct call of herdr, and each
// command that controls the team or can start claude. The help of these commands
// passes, and agent-team status for a member with guard.status. The forms that the docs list as not covered pass.
func TestGuardHC(t *testing.T) {
	t.Parallel()
	checkGuardSets(t, []guardSet{
		{"refused", memberDev, ruleHC, append(herdrCalls(), statusCalls()...), 39},
		{"refused for the lead", memberLead, ruleHC, herdrCalls(), 35},
		{"status of the lead", memberLead, pass, statusCalls(), 4},
		{"plain", memberDev, pass, plainHerdrWords(), 24},
		{"help", memberDev, pass, teamHelpCalls(), 15},
		{"not covered", memberDev, pass, notCovered(t, ruleHC), 12},
	})
}

// guardSet is calls of a member with one decision, and their number.
type guardSet struct {
	name, member, want string
	commands           []string
	count              int32
}

// checkGuardSets checks the decision of the guard on each call of sets.
func checkGuardSets(t *testing.T, sets []guardSet) {
	t.Helper()
	f := newGuardFixture(t)
	for _, set := range sets {
		g := newGuardHook(t, f, set.member)
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()
			compared := testutil.CountCases(t, set.count)
			for i, got := range commandDecisions(t, g, f.worktree, strings.Clone, set.commands) {
				compared()
				if got != set.want {
					t.Errorf("%s: decision = %q, want %q", set.commands[i], got, set.want)
				}
			}
		})
	}
}
