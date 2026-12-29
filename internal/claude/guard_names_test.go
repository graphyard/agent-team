// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"strings"
	"testing"
)

// plainText has each character of the plain text of section 9.1 of
// docs/20-config-generator.md, rule "any text".
const plainText = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_./-"

// changedName is a variable that a member does not change, with its rule. head is its
// name to the first _, and in counted a brace that counts gives one letter.
type changedName struct {
	name, rule, head, counted string
}

// changedNames are the variables of the rules hc and claude.
func changedNames() []changedName {
	return []changedName{
		{"HC_SESSION", ruleHC, "HC", "H{C..E}_SESSION"},
		{configEnv, ruleClaude, "CLAUDE", "CLAUD{E..G}_CONFIG_DIR"},
	}
}

// promisedCalls returns the calls that change v in the form that rule "any text"
// promises to read: "The call sets the variable one time, as C=<text>, and with no
// builtin", to a plain text, and "each other place with the name of the variable is $C
// or ${C}". It joins each name of a variable with each way to set it and each use, and
// gives a text with each character of plainText.
func promisedCalls(v changedName) []string {
	calls := make([]string, 0, 696)
	for _, name := range []string{"n", "D", "name", "_a1", "Ab_9"} {
		for _, setter := range []string{
			"C=TEXT; USE", "C=TEXT && USE", "C=TEXT\nUSE", "(C=TEXT; USE)", "echo $(C=TEXT; USE)", "C=TEXT m=2; USE",
			"if true; then C=TEXT; fi; USE", "f() { USE; }; C=TEXT; f", "C=TEXT; echo $C ${C} \"$C\"; USE",
		} {
			for _, use := range []string{
				"export $C=x", "export ${C}=x", `export "$C"=x`, `declare -x "${C}=x"`, "typeset $C=x", "readonly $C",
				"unset $C", "unset A $C", "command unset -v $C", "env -u $C sh s.sh", "env --unset=$C sh s.sh",
				"export {A,$C}=x", "export HEAD$C=x", "export HEAD${C}=x",
			} {
				text := v.name
				if strings.Contains(use, "HEAD") {
					text = strings.TrimPrefix(text, v.head)
				}
				call := strings.NewReplacer("USE", use, "TEXT", text).Replace(setter)
				calls = append(calls, strings.NewReplacer("HEAD", v.head, "$C", "$"+name, "${C}", "${"+name+"}",
					"C=", name+"=").Replace(call))
			}
		}
	}
	// The guard reads a name to its first other character. So it refuses this text only
	// when it knows it, also where bash takes it for no name.
	for char := range strings.SplitSeq(plainText, "") {
		calls = append(calls, "nn="+v.name+"-"+char+"; export $nn=x")
	}
	return calls
}

// nameCondition is a condition of the guard on the name of a changed variable, with
// calls that it makes the guard refuse and calls that it makes the guard pass.
// NAME is the name of the variable, and COUNTED is its name with a brace that counts.
type nameCondition struct {
	refused, passes []string
}

// nameConditions returns the conditions of set_texts, expanded, patterns, split_words
// and changed_names in guard.py. Each form that passes is outside the promise, or changes nothing.
func nameConditions() []nameCondition {
	return []nameCondition{
		// set_texts: only an assignment sets a known value.
		{passes: []string{
			"export n=NAME; export $n=x", "readonly n=NAME; export $n=x", "declare n=NAME; export $n=x",
			"for n in NAME; do export $n=x; done", "read n <<< NAME; export $n=x", "printf -v n NAME; export $n=x",
			"n+=NAME; export $n=x", "n[0]=NAME; export $n=x",
		}},
		// set_texts: the call has the name one time. The letter of an option does not count.
		{refused: []string{
			"n=NAME; echo -n x; export $n=x", "n=NAME; echo {n,x}; export $n=x", "n=NAME; echo nn $nn; export $n=x",
			`n=NAME; echo \$n '$n'; export $n=x`, "n=NAME; echo ${n}>f; export $n=x", "n=NAME; echo {n}; export $n=x",
		}, passes: []string{
			"n=A; n=NAME; export $n=x", "n=NAME; n=A; export $n=x", "n=NAME; echo n; export $n=x",
			"n=NAME; ls n.txt; export $n=x", "n=NAME; export n; export $n=x", `n=NAME; echo "n: $n"; export $n=x`,
			`n=NAME; printf 'x\n'; export $n=x`, "n=NAME; echo a-n; export $n=x", "n=NAME; echo ${#n}; export $n=x",
			"n=NAME; echo ${!n}; export $n=x", "n=NAME; echo $((n)); export $n=x", "n=NAME; exec {n}>f; export $n=x",
			"n=NAME; echo x # n\nexport $n=x", "n=NAME-n; export $n=x", "n=NAME; unset {$,x}n",
		}},
		// set_texts: the value is one text with no glob character, also a quoted one.
		{refused: []string{"n=NAME-]; export $n=x", "n='NAME'; export $n=x"}, passes: []string{
			"n=NAME-{a,b}; export $n=x", "n=NAME-*; export $n=x", "n=NAME-?; export $n=x", "n=NAME-[; export $n=x",
			"n='NAME-*'; export $n=x", "n='NAME-?'; export $n=x", "n='NAME-['; export $n=x",
		}},
		// expanded: an empty value and a value that a program gives are not known.
		{refused: []string{"m=NAME; n=$m; export $n=x"}, passes: []string{
			"f() { n=$m; export $n=x; }; m=NAME; f",
			"n=; export ${n}NAME=x", "n=''; export ${n}NAME=x", "n=$(echo NAME); export $n=x",
			"n=`echo NAME`; export $n=x",
			"n=$1NAME; export $n=x",
		}},
		// expanded: the guard takes these variables from its own environment.
		{passes: []string{"HOME=NAME; export $HOME=x", userEnv + "=NAME; export $" + userEnv + "=x"}},
		// expanded: only $n and ${n} give the value.
		{passes: []string{
			"n=NAME; export ${n:-x}=y", "n=NAME; export ${n%z}=y", "n=NAME; export ${n:0}=y", "n=NAME; export ${n:?}=y",
			"n=NAME; export ${n[0]}=y", "Da=NAME; unset $D{a,b}",
		}},
		// patterns: a default text, and a brace with commas. A brace that counts is any text.
		{refused: []string{
			"export ${n:-NAME}=x", "export ${n-NAME}=x", "export NAME${n-A}=x", "export {NAME,X}=y",
			"unset {X,{Y,NAME}}",
		}, passes: []string{"unset COUNTED"}},
		// split_words: bash splits a value outside quotes. The guard splits it only at a blank.
		{refused: []string{"n='A NAME'; unset $n"}, passes: []string{
			`n='A NAME'; unset "$n"`, "IFS=x; n=AxNAME; unset $n",
		}},
		// changed_names: the options of env that remove a variable, and the builtins that set one.
		{refused: []string{
			"n=NAME; env -u$n sh s.sh", "n=NAME; env -iu$n sh s.sh", "n=NAME; env --uns=$n sh s.sh",
			"n=NAME; env --unset $n sh s.sh", "n=NAME; f() { local $n=x; }",
		}, passes: []string{"n=NAME; echo $n=x", "n=NAME; export A$n=x"}},
		// bash sets REPLY by itself, so the guard knows a value that is not the one in bash.
		{passes: []string{"REPLY=A; read <<< NAME; export $REPLY=x"}},
	}
}

// TestGuardVariableNames checks that the guard refuses each call of the form that the
// docs promise, and that each condition of the guard on a name decides its calls.
func TestGuardVariableNames(t *testing.T) {
	t.Parallel()
	var commands, wants []string
	for _, v := range changedNames() {
		fill := strings.NewReplacer("NAME", v.name, "COUNTED", v.counted)
		add := func(want string, calls ...string) {
			for _, call := range calls {
				commands, wants = append(commands, fill.Replace(call)), append(wants, want)
			}
		}
		add(v.rule, promisedCalls(v)...)
		for _, condition := range nameConditions() {
			add(v.rule, condition.refused...)
			add(pass, condition.passes...)
		}
	}
	// check_hc: the start HC_ of a name is enough.
	commands = append(commands, "export HC_$n=x", "export HC_$(echo a)=x", "unset HC_{A..B}")
	wants = append(wants, ruleHC, ruleHC, ruleHC)
	g := layoutGuard(t, t.TempDir(), memberDev)
	decisions := map[string]int{}
	check := func(commands, wants []string, env ...string) {
		for i, got := range commandDecisions(t, g, "", strings.Clone, commands, env...) {
			decisions[got]++
			if got != wants[i] {
				t.Errorf("%s: decision = %q, want %q", commands[i], got, wants[i])
			}
		}
	}
	check(commands, wants)
	// expanded: the guard reads its own environment for these two.
	check([]string{"export $HOME=x", "export $" + userEnv + "=x"}, []string{ruleHC, ruleClaude},
		"HOME=HC_SESSION", userEnv+"="+configEnv)
	if want := map[string]int{ruleHC: 720, ruleClaude: 717, pass: 100}; !maps.Equal(decisions, want) {
		t.Errorf("decisions = %v, want %v", decisions, want)
	}
}
