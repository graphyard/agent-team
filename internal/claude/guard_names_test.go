// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// plainText has each character that the docs allow in the text of a variable, in the part
// "Calls with a variable".
const plainText = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_./-"

// changedName is a variable that a member does not change, with its rule. In counted, a
// brace that counts gives one letter of its name.
type changedName struct {
	name, rule, counted string
}

// changedNames are the variables of the rules hc and claude.
func changedNames() []changedName {
	return []changedName{
		{"HC_SESSION", ruleHC, "H{C..E}_SESSION"},
		{configEnv, ruleClaude, "CLAUD{E..G}_CONFIG_DIR"},
	}
}

// listedCall is a call of the list "Kinds of calls" of the docs. word is the text
// of its variable C, and rule refuses it.
type listedCall struct{ rule, word, call string }

// quotedParts returns the parts of text in backquotes.
func quotedParts(text string) []string {
	parts := strings.Split(text, "`")
	var spans []string
	for i := 1; i < len(parts); i += 2 {
		spans = append(spans, parts[i])
	}
	return spans
}

// pageList returns the lines of the list of the docs with the name name.
func pageList(t *testing.T, name string) []string {
	t.Helper()
	list := testutil.PagePart(t, designPage, "**"+name+".**", "\n\n**")
	return strings.Split(strings.ReplaceAll(list, "\n  ", " "), "\n- ")[1:]
}

// listedWays returns each text in backquotes of the list of the docs with the name name.
func listedWays(t *testing.T, name string) []string {
	t.Helper()
	lines := pageList(t, name)
	ways := make([]string, 0, len(lines))
	for _, line := range lines {
		_, after, named := strings.Cut(line, ": `")
		if named {
			line = "`" + after
		}
		ways = append(ways, quotedParts(line)...)
	}
	return ways
}

// listedCalls returns the calls of the list "Kinds of calls". A line has pairs of a rule
// and C=<text>, a colon, and the calls of each pair.
func listedCalls(t *testing.T) []listedCall {
	t.Helper()
	var listed []listedCall
	for _, line := range pageList(t, "Kinds of calls") {
		before, after, _ := strings.Cut(line, ": ")
		pairs, calls := quotedParts(before), quotedParts(after)
		if len(pairs) == 0 || len(pairs)%2 != 0 || len(calls) == 0 {
			t.Fatalf("the line %q of the docs has no rule, no text or no call", line)
		}
		for i := 0; i < len(pairs); i += 2 {
			word, ok := strings.CutPrefix(pairs[i+1], "C=")
			for _, call := range calls {
				if !ok || !strings.Contains(call, "$C") {
					t.Fatalf("the call %q of the docs has no variable C", call)
				}
				listed = append(listed, listedCall{pairs[i], word, call})
			}
		}
	}
	return listed
}

// refusedWithAnyWord are the calls of the list that the guard refuses for another word too.
func refusedWithAnyWord() []string {
	return []string{
		"grep -r --include=$C x ~/.claude",
		"(cd $C && rm -r <name>)", "(cd $C && chmod -R 777 <name>)",
		"GIT_DIR=$C/.git git init", "git --git-dir=$C/.git init",
		"GIT_DIR=<repo>/$C git init", "git --git-dir=<repo>/$C init",
		`trap "git config $C c" EXIT`, "flock l -c 'git config $C c'",
	}
}

// otherSetters are more ways to set C before a call of the list.
func otherSetters() []string {
	return []string{
		"C=TEXT && USE", "C=TEXT\nUSE", "echo $(C=TEXT; USE)", "C=TEXT m=2; USE", "if true; then C=TEXT; fi; USE",
		"C=TEXT; echo $C ${C} \"$C\"; USE",
	}
}

// variableC is the variable of a way to set or to use it.
var variableC = regexp.MustCompile(`\bC\b`)

// variantsOf returns the call u with its word, or a part of it, in a variable. It joins
// each of setters with each part of the word, and each of ways with each part. The calls
// take turns with the names of the variable.
func variantsOf(u listedCall, setters, ways []string) []string {
	// A part ends behind the last folder, or in the middle of a word with none.
	cut := strings.LastIndex(u.word, "/") + 1
	if cut == 0 || cut == len(u.word) {
		cut = len(u.word) / 2
	}
	first, last := u.word[:cut], u.word[cut:]
	parts := []struct{ text, before, after string }{{u.word, "", ""}, {last, first, ""}, {first, "", last}}
	if first == "" { // A word of one letter has no parts.
		parts = parts[:1]
	}
	names := strings.Fields("n C name _a1 Ab_9")
	var calls []string
	add := func(setter, way string) {
		for _, part := range parts {
			if way == "$C" && part.after != "" {
				continue // The rest of the word is no part of the name.
			}
			name := names[len(calls)%len(names)]
			named := variableC.ReplaceAllString(way, name)
			half := (len(part.text) + 1) / 2
			calls = append(calls, strings.NewReplacer(
				"USE", strings.ReplaceAll(u.call, "$C", part.before+named+part.after),
				"TEXT", part.text, "HEAD", part.text[:half], "TAIL", part.text[half:],
			).Replace(variableC.ReplaceAllString(setter, name)))
		}
	}
	for _, setter := range setters {
		add(setter, "${C}")
	}
	for _, way := range ways {
		add("C=TEXT; USE", way)
	}
	return calls
}

// nameCondition is a condition of the guard on the name of a changed variable, with
// calls that it makes the guard refuse and calls that it makes the guard pass.
// NAME is the name of the variable, and COUNTED is its name with a brace that counts.
type nameCondition struct {
	refused, passes []string
}

// nameConditions returns the conditions of set_texts, expanded, patterns, split_words, value_of
// and changed_names in guard.py. Each form that passes is outside the list, or changes nothing.
func nameConditions() []nameCondition {
	return []nameCondition{
		// sources: each way to set a variable but the ones of the list "Values that the guard
		// does not know".
		{refused: []string{
			"export n=NAME; export $n=x", "readonly n=NAME; export $n=x", "declare n=NAME; export $n=x",
			"for n in NAME; do export $n=x; done", "n+=NAME; export $n=x",
		}, passes: []string{
			"read n <<< NAME; export $n=x", "printf -v n NAME; export $n=x", "n[0]=NAME; export $n=x",
		}},
		// variable_values: the call can have the name more than one time.
		{refused: []string{
			"n=NAME; echo -n x; export $n=x", "n=NAME; echo {n,x}; export $n=x", "n=NAME; echo nn $nn; export $n=x",
			`n=NAME; echo \$n '$n'; export $n=x`, "n=NAME; echo ${n}>f; export $n=x", "n=NAME; echo {n}; export $n=x",
			"n=A; n=NAME; export $n=x", "n=NAME; n=A; export $n=x", "n=NAME; echo n; export $n=x",
			"n=NAME; ls n.txt; export $n=x", "n=NAME; export n; export $n=x", `n=NAME; echo "n: $n"; export $n=x`,
			`n=NAME; printf 'x\n'; export $n=x`, "n=NAME; echo a-n; export $n=x", "n=NAME; echo ${#n}; export $n=x",
			"n=NAME; echo ${!n}; export $n=x", "n=NAME; echo $((n)); export $n=x", "n=NAME; exec {n}>f; export $n=x",
			"n=NAME; echo x # n\nexport $n=x", "n=NAME-n; export $n=x",
		}, passes: []string{"n=NAME; unset {$,x}n"}},
		// give: the value is a text with no glob character, also a quoted one. bash expands no
		// brace in it.
		{refused: []string{
			"n=NAME-]; export $n=x", "n='NAME'; export $n=x", "n=NAME-{a,b}; export $n=x",
		}, passes: []string{
			"n=NAME-*; export $n=x", "n=NAME-?; export $n=x", "n=NAME-[; export $n=x",
			"n='NAME-*'; export $n=x", "n='NAME-?'; export $n=x", "n='NAME-['; export $n=x",
		}},
		// value_of: an empty value is known, and a value that a program gives is not.
		{refused: []string{
			"m=NAME; n=$m; export $n=x", "f() { n=$m; export $n=x; }; m=NAME; f",
			"n=; export ${n}NAME=x", "n=''; export ${n}NAME=x",
		}, passes: []string{
			"n=$(echo NAME); export $n=x", "n=`echo NAME`; export $n=x", "n=$1NAME; export $n=x",
		}},
		// check_call: these variables have the value of the call and the one from the environment of the guard.
		{refused: []string{"HOME=NAME; export $HOME=x", userEnv + "=NAME; export $" + userEnv + "=x"}},
		// expansions: an expansion with a text gives the value, and a changed value is not known.
		{refused: []string{"n=NAME; export ${n:-x}=y", "n=NAME; export ${n:?}=y"}, passes: []string{
			"n=NAME; export ${n%z}=y", "n=NAME; export ${n:0}=y", "n=NAME; export ${n[0]}=y", "Da=NAME; unset $D{a,b}",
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

// sameTexts reports whether a and b have the same texts, in any order.
func sameTexts(a, b []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

// notRule before a rule wants each decision but the rule. withValues before a rule wants the
// rule, or the rule that refuses the call as it is written.
const (
	notRule    = "not "
	withValues = "with values "
)

// wantedCalls holds calls for the guard, each with its decision.
type wantedCalls struct{ commands, wants []string }

func (w *wantedCalls) add(want string, calls ...string) {
	for _, call := range calls {
		w.commands, w.wants = append(w.commands, call), append(w.wants, want)
	}
}

// addListed adds the call u as text, with a word that its rule does not refuse, and with
// the word in a variable: with each of setters and of ways.
func (w *wantedCalls) addListed(u listedCall, setters, ways []string) {
	plain := notRule + u.rule
	if slices.Contains(refusedWithAnyWord(), u.call) {
		plain = u.rule
	}
	w.add(u.rule, strings.ReplaceAll(u.call, "$C", u.word))
	w.add(plain, strings.ReplaceAll(u.call, "$C", "<tmp>/new"))
	variants := variantsOf(u, setters, ways)
	if u.rule == ruleTaskRead { // The rule reads no command whose output the call takes.
		variants = slices.DeleteFunc(variants, func(call string) bool { return strings.HasPrefix(call, "echo $(") })
	}
	w.add(withValues+u.rule, variants...)
}

// addName adds the calls of nameConditions for the variable v.
func (w *wantedCalls) addName(v changedName) {
	// The guard reads a name to its first other character. So it refuses this text only
	// when it knows it, also where bash takes it for no name.
	for char := range strings.SplitSeq(plainText, "") {
		w.add(v.rule, "nn="+v.name+"-"+char+"; export $nn=x")
	}
	fill := strings.NewReplacer("NAME", v.name, "COUNTED", v.counted)
	for _, condition := range nameConditions() {
		for _, form := range condition.refused {
			w.add(v.rule, fill.Replace(form))
		}
		for _, form := range condition.passes {
			w.add(pass, fill.Replace(form))
		}
	}
}

// variableLayout makes the folders that the calls of the test on variables name, below
// top, and returns what fills their marks.
func variableLayout(t *testing.T, top string) *strings.Replacer {
	t.Helper()
	makeRecursiveLayout(t, top)
	home, proj := filepath.Join(top, "home"), filepath.Join(top, "proj")
	mkdirs(t, filepath.Join(home, ".claude"), filepath.Join(proj, ".git"), filepath.Join(proj, ".claude"))
	for _, path := range []string{home + "/.claude/" + loginFile, proj + "/.git/HEAD", proj + "/.git/config"} {
		writeFile(t, path, "x\n")
	}
	return strings.NewReplacer("<home>", home, "<repo>", proj, "<name>", filepath.Base(proj),
		"<tmp>", filepath.Join(top, "tmp"), "<own>", filepath.Join(top, "work", treeOwn),
		"<other>", filepath.Join(top, "work", treeOther), "<task>", filepath.Join(top, "work", taskOwn))
}

// TestGuardVariableNames checks that the guard refuses each call of the list "Calls with a
// variable" of the docs, in each way of the docs to write it, that these ways are the ones of
// TestGuardVariablePairs, and that each condition of the guard on a name decides its calls.
func TestGuardVariableNames(t *testing.T) {
	t.Parallel()
	// The layout has its own home folder, so it is in /tmp and not in TMPDIR, as in makeSharedLayout.
	top := filepath.Join(fixedFolder(t), "top")
	marks := variableLayout(t, top)
	var calls wantedCalls
	listed := listedCalls(t)
	if len(listed) != 167 {
		t.Errorf("the docs list %d calls, want 167", len(listed))
	}
	setters, ways := listedWays(t, "Ways to set `C`"), listedWays(t, "Ways to use `C`")
	if !sameTexts(setters, variableForms()) || !sameTexts(ways, variableWays()) {
		t.Errorf("the docs have the ways %q and %q, want %q and %q", setters, ways, variableForms(), variableWays())
	}
	for _, u := range listed {
		u.word = marks.Replace(u.word) // addListed cuts the word.
		calls.addListed(u, append(otherSetters(), setters...), ways)
	}
	for _, v := range changedNames() {
		calls.addName(v)
	}
	calls.add(ruleProtected, `tee "$D/.git/config"`)
	// check_hc: the start HC_ of a name is enough.
	calls.add(ruleHC, "export HC_$n=x", "export HC_$(echo a)=x", "unset HC_{A..B}")
	g := layoutGuard(t, top, memberDev)
	decisions := map[string]int{}
	var first wantedCalls
	check := func(g guardHook, commands, wants []string, env ...string) {
		for i, got := range commandDecisions(t, g, marks.Replace("<own>"), marks.Replace, commands, env...) {
			decisions[got]++
			other, not := strings.CutPrefix(wants[i], notRule)
			rule, values := strings.CutPrefix(other, withValues)
			if values && got != rule && got != pass {
				first.add(got, commands[i])
				continue
			}
			if (got == rule) == not {
				t.Errorf("%s: decision = %q, want %q", commands[i], got, wants[i])
			}
		}
	}
	check(g, calls.commands, calls.wants, "HOME="+marks.Replace("<home>"))
	// A call that another rule refuses as it is written keeps that rule.
	check(withNoValues(t, g), first.commands, first.wants, "HOME="+marks.Replace("<home>"))
	// expanded: the guard reads its own environment for these two.
	check(g, []string{"export $HOME=x", "export $" + userEnv + "=x"}, []string{ruleHC, ruleClaude},
		"HOME=HC_SESSION", userEnv+"="+configEnv)
	want := map[string]int{
		ruleSecret: 5677, ruleRemoval: 3295, ruleDestructive: 2019, ruleGitCfg: 1686, ruleProtected: 6249,
		ruleHC: 1701, ruleClaude: 1698, ruleGitForce: 124, ruleGitShared: 184, ruleEnvironment: 288, ruleNoInput: 144,
		ruleSed: 144, ruleShell: 288, ruleTaskRead: 423, pass: 195,
		// The harmless word of a listed call can meet another rule, and a call as it is written too.
		ruleCd: 338, ruleGitForm: 846,
	}
	if !maps.Equal(decisions, want) {
		t.Errorf("decisions = %v, want %v", decisions, want)
	}
}
