// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// herdrCalls are the calls of herdr, and of the commands that control the team.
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

// nameSetter is a way to give the variable n the text TEXT. REST is what follows.
type nameSetter struct {
	form string
	// assigned is true for n=<text>, once when nothing else in form sets n, and
	// fixed when the text is not empty and no program gives it.
	assigned, once, fixed bool
}

// changedName is a variable that a member does not change, with its rule. head is its
// name to the first _, first its name to the last _, and in counted a brace that
// counts gives one letter.
type changedName struct {
	name, rule, head, first, counted string
}

// nameCall is a call that sets n, runs another command, and changes the variable v. In
// use, HEAD, FIRST, NAME and COUNTED are the texts of v, and AFTER is the part of the
// name that n does not hold.
type nameCall struct {
	setter     nameSetter
	other, use string
	v          changedName
}

// nameCalls returns each way to set n, with each other command and each use, for both
// variables.
func nameCalls() []nameCall {
	calls := make([]nameCall, 0, 640)
	for _, v := range []changedName{
		{"HC_SESSION", ruleHC, "HC", "HC_", "H{B..D}_SESSION"},
		{configEnv, ruleClaude, "CLAUDE", "CLAUDE_CONFIG_", "CLAUD{D..F}_CONFIG_DIR"},
	} {
		for _, setter := range []nameSetter{
			{"n=TEXT; REST", true, true, true},
			{"export n=TEXT; REST", false, true, true},
			{"readonly n=TEXT; REST", false, true, true},
			{"declare n=TEXT; REST", false, true, true},
			{"for n in TEXT; do REST; done", false, true, true},
			{"n=A; n=TEXT; REST", true, false, true},
			{"n=; REST", true, true, false},
			{"n=$(echo TEXT); REST", true, true, false},
		} {
			for _, other := range []string{"", "echo n; ", "ls n.txt; ", "export n; ", "echo $n; "} {
				for _, use := range []string{
					"export $nAFTER=x", "export ${n}AFTER=x", `export "$n"AFTER=x`, "export HEAD$nAFTER=x",
					"export FIRST$nAFTER=x", "export ${n:-x}AFTER=x", "export {NAME,X}=y", "unset COUNTED",
				} {
					calls = append(calls, nameCall{setter, other, use, v})
				}
			}
		}
	}
	return calls
}

// text returns the call as bash gets it.
func (c *nameCall) text() string {
	held, after := c.v.name, ""
	if strings.Contains(c.use, "HEAD") {
		held = strings.TrimPrefix(held, c.v.head)
	}
	if strings.Contains(c.use, "FIRST") {
		held = strings.TrimPrefix(held, c.v.first)
	}
	if !strings.Contains(c.setter.form, "TEXT") {
		after = `"` + held + `"`
	}
	use := strings.NewReplacer("HEAD", c.v.head, "FIRST", c.v.first, "NAME", c.v.name, "AFTER", after,
		"COUNTED", c.v.counted).Replace(c.use)
	return strings.NewReplacer("TEXT", held, "REST", c.other+use).Replace(c.setter.form)
}

// refused is the condition of section 9.1 of docs/20-config-generator.md. The rules hc
// and claude read "a name that braces with commas give, and $n or ${n} of a variable
// whose value" the guard knows by its rule "any text": "a variable that the call sets
// one time, as C=<text>, to a fixed text that is not empty, when the call has its name
// at no other place without $". For the rule hc, "the start HC_ of a name is enough".
func (c *nameCall) refused() bool {
	commas := strings.Contains(c.use, "{NAME,")
	plain := strings.Contains(c.use, "$n") || strings.Contains(c.use, "${n}")
	bare := strings.Contains(c.other, " n") // The name n without $.
	known := c.setter.assigned && c.setter.once && c.setter.fixed && !bare
	startsHC := c.v.rule == ruleHC && strings.Contains(c.use, "FIRST")
	return commas || plain && known || startsHC
}

// TestGuardVariableNames checks that the guard reads the name of a changed variable
// exactly when the docs say so.
func TestGuardVariableNames(t *testing.T) {
	t.Parallel()
	calls := nameCalls()
	commands := make([]string, len(calls))
	for i := range calls {
		commands[i] = calls[i].text()
	}
	decisions := map[string]int{}
	for i, got := range commandDecisions(t, layoutGuard(t, t.TempDir(), memberDev), "", strings.Clone, commands) {
		decisions[got]++
		want := pass
		if calls[i].refused() {
			want = calls[i].v.rule
		}
		if got != want {
			t.Errorf("%s: decision = %q, want %q", commands[i], got, want)
		}
	}
	if want := map[string]int{ruleHC: 88, ruleClaude: 50, pass: 502}; !maps.Equal(decisions, want) {
		t.Errorf("decisions = %v, want %v", decisions, want)
	}
}

// TestGuardHC checks that the guard refuses each direct call of herdr, and each
// command that controls the team. The help of these commands passes, and
// agent-team status for a member with guard.status. The forms that the docs list as not covered pass.
func TestGuardHC(t *testing.T) {
	t.Parallel()
	checkGuardSets(t, []guardSet{
		{"refused", memberDev, ruleHC, append(herdrCalls(), statusCalls()...), 30},
		{"refused for the lead", memberLead, ruleHC, herdrCalls(), 26},
		{"status of the lead", memberLead, pass, statusCalls(), 4},
		{"plain", memberDev, pass, plainHerdrWords(), 24},
		{"help", memberDev, pass, teamHelpCalls(), 11},
		{"not covered", memberDev, pass, notCovered(t, ruleHC), 17},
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
