// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// herdrCalls are the calls of herdr, of the commands that control the team,
// and the changes of a variable of herdr.
func herdrCalls() []string {
	return []string{
		"hc ls", "hc --version", "/usr/local/bin/hc ls", "herdr", "herdr-core serve", "herdr-app ls",
		"timeout 5 hc ls",
		"(hc ls)", "echo $(hc ls)", "hc ls | cat", "xargs hc send x", "find . -name x -exec hc ls {} +",
		"HC_SESSION=x hc ls", "HC_SESSION=x sh script.sh", "HC_SESSION=x", "export HC_SESSION=x", "export HC_SESSION",
		"unset HC_SESSION", "unset -v HC_SESSION", "declare -x HC_SESSION=x", "typeset HC_X=1", "readonly HC_X=1",
		"f() { local HC_X=1; }", "command export HC_SESSION=x", "builtin export HC_SESSION=x",
		"command unset HC_SESSION",
		"env -u HC_SESSION sh script.sh", "env -uHC_SESSION sh script.sh", "env -iu HC_SESSION sh script.sh",
		"env --unset=HC_SESSION sh script.sh", "env --uns=HC_SESSION sh script.sh",
		"env --unset HC_SESSION sh script.sh",
		"env HC_SOCKET=/x sh script.sh", "env A=1 HC_SOCKET=/x sh script.sh", "sudo HC_SOCKET=/x sh script.sh",
		"find . -exec env HC_X=1 sh script.sh ;",
		"agent-team hc x -- ls", "agent-team start x", "agent-team stop", "/x/bin/agent-team stop x",
		"agent-team st$x",
		"c=stop; agent-team $c", "agent-team $(echo stop)",
		// Only the first word after the command is its help.
		"agent-team start x --help", "agent-team stop x -h", "agent-team hc -- --help", "agent-team start --help=x",
		"h=--help; agent-team start $h", "agent-team $c --help",
	}
}

// teamHelpCalls are the calls that only print the usage of the commands that
// control the team.
func teamHelpCalls() []string {
	return []string{
		"agent-team start --help", "agent-team start -h", "agent-team stop --help", "agent-team stop -h",
		"agent-team hc --help", "agent-team hc -h", "agent-team status --help", "agent-team status -h",
		"timeout 5 /x/bin/agent-team start --help | head", "agent-team help start", "agent-team help stop",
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

// TestGuardHC checks that the guard refuses each direct call of herdr, each
// command that controls the team, and each change of a variable of herdr. The
// help of these commands passes, and agent-team status for a member with
// guard.status. The forms that the docs list as not covered pass.
func TestGuardHC(t *testing.T) {
	t.Parallel()
	checkGuardSets(t, []guardSet{
		{"refused", memberDev, ruleHC, append(herdrCalls(), statusCalls()...), 53},
		{"refused for the lead", memberLead, ruleHC, herdrCalls(), 49},
		{"status of the lead", memberLead, pass, statusCalls(), 4},
		{"plain", memberDev, pass, plainHerdrWords(), 24},
		{"help", memberDev, pass, teamHelpCalls(), 11},
		{"not covered", memberDev, pass, notCovered(t, ruleHC), 6},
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
