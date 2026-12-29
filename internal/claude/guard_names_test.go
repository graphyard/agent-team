// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"path/filepath"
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

// listedCall is a call of the list "Calls with a variable" of the docs. word is the text
// of its variable C, and rule refuses it.
type listedCall struct{ rule, word, call string }

// listedCalls returns the calls of that list. A line has pairs of a rule and C=<text>, a
// colon, and the calls of each pair.
func listedCalls(t *testing.T) []listedCall {
	t.Helper()
	quoted := func(text string) []string {
		parts := strings.Split(text, "`")
		var spans []string
		for i := 1; i < len(parts); i += 2 {
			spans = append(spans, parts[i])
		}
		return spans
	}
	list := testutil.PagePart(t, designPage, "**Calls with a variable** (", "\n\n**")
	lines := strings.Split(strings.ReplaceAll(list, "\n  ", " "), "\n- ")
	var listed []listedCall
	for _, line := range lines[1:] {
		before, after, _ := strings.Cut(line, ": ")
		pairs, calls := quoted(before), quoted(after)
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
	}
}

// passingCalls are calls that a rule refuses for the word in brackets, and passes when a
// variable holds it: an option, or one of two words that a program joins to a path.
func passingCalls() map[string][]string {
	return map[string][]string{
		ruleSecret: {
			"grep [-r] x ~/.claude", "grep [-R] x ~/.claude", "grep [--recursive] x ~/.claude",
			"grep [-d] recurse x ~/.claude", "grep [-f/proc/self/environ] x", "grep [--file=/proc/self/environ] x",
			"find ~/.claude [-exec] cat {} +", "tar -cf a.tar [-C] ~/.claude .credentials.json",
			"git diff [--no-index] docs ~/.claude/.credentials.json", "ps [e]", "ps [auxe]", "ps [-E]",
		},
		ruleRemoval: {
			"tar -cf <tmp>/a.tar [--remove-files] <other>/d/f", "find <other>/d [-delete]",
			"rsync -a [--delete] <tmp>/d/ <other>/d", "zip [-m] <tmp>/a.zip <other>/d/f",
		},
		ruleDestructive: {
			"chmod [-R] 777 <repo>", "chown [-R] a <repo>", "find <repo> [-delete]",
			"rsync -a [--delete] <tmp>/d/ <repo>",
		},
		ruleGitCfg: {"git config --get a.b [--unset]"},
		ruleProtected: {
			"git diff [--output=<repo>/.git/config] HEAD",
			"cp [config] <repo>/.git/", "cp config [<repo>/.git]/", "cp x y [config] <repo>/.git",
			"cp -t [<repo>/.git] config", "cp -r <tmp>/clone/.git/[hooks] <repo>/.git",
			"mv <tmp>/[config] <repo>/.git", "mv -t [<repo>/.git] <tmp>/config",
			"ln <tmp>/[config] <repo>/.git", "ln -st [<repo>/.git] <tmp>/config",
			"install [config] <repo>/.git", "install -t [<repo>/.git] config",
			"(cd <repo>/.git; cp [config] .)", "(cd <repo>/.claude && echo x >[settings.json])",
		},
		ruleGitShared:   {"git branch [-f] other HEAD~1"},
		ruleEnvironment: {"declare [-x] >f"},
	}
}

// variantsOf returns the call u with its word, or a part of it, in a variable. It joins
// each name of a variable with each way to set it and each part of the word.
func variantsOf(u listedCall) []string {
	// A part ends behind the last folder, or in the middle of a word with none.
	cut := strings.LastIndex(u.word, "/") + 1
	if cut == 0 {
		cut = len(u.word) / 2
	}
	first, last := u.word[:cut], u.word[cut:]
	parts := []struct{ text, word string }{
		{u.word, "$C"}, {u.word, "${C}"}, {last, first + "$C"}, {last, first + "${C}"}, {first, "${C}" + last},
	}
	calls := make([]string, 0, 225)
	for _, name := range []string{"n", "C", "name", "_a1", "Ab_9"} {
		named := strings.NewReplacer("$C", "$"+name, "${C}", "${"+name+"}", "C=", name+"=")
		for _, setter := range []string{
			"C=TEXT; USE", "C=TEXT && USE", "C=TEXT\nUSE", "(C=TEXT; USE)", "echo $(C=TEXT; USE)", "C=TEXT m=2; USE",
			"if true; then C=TEXT; fi; USE", "f() { USE; }; C=TEXT; f", "C=TEXT; echo $C ${C} \"$C\"; USE",
		} {
			for _, part := range parts {
				use := strings.ReplaceAll(u.call, "$C", part.word)
				call := strings.NewReplacer("USE", use, "TEXT", part.text).Replace(setter)
				calls = append(calls, named.Replace(call))
			}
		}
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
// and changed_names in guard.py. Each form that passes is outside the list, or changes nothing.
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

// notRule before a rule wants each decision but the rule.
const notRule = "not "

// wantedCalls holds calls for the guard, each with its decision.
type wantedCalls struct{ commands, wants []string }

func (w *wantedCalls) add(want string, calls ...string) {
	for _, call := range calls {
		w.commands, w.wants = append(w.commands, call), append(w.wants, want)
	}
}

// addListed adds the call u as text, with a word that its rule does not refuse, and with
// the word in a variable.
func (w *wantedCalls) addListed(u listedCall) {
	plain := notRule + u.rule
	if slices.Contains(refusedWithAnyWord(), u.call) {
		plain = u.rule
	}
	w.add(u.rule, strings.ReplaceAll(u.call, "$C", u.word))
	w.add(plain, strings.ReplaceAll(u.call, "$C", "<tmp>/new"))
	w.add(u.rule, variantsOf(u)...)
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

// addPassing adds the calls of passingCalls, as they are and with the word in a
// variable.
func (w *wantedCalls) addPassing() {
	for rule, calls := range passingCalls() {
		for _, call := range calls {
			start, rest, _ := strings.Cut(call, "[")
			word, end, _ := strings.Cut(rest, "]")
			w.add(rule, start+word+end)
			w.add(pass, "o="+word+"; "+start+"$o"+end, "o="+word+"; "+start+"${o}"+end)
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
		"<other>", filepath.Join(top, "work", treeOther))
}

// TestGuardVariableNames checks that the guard refuses each call of the list "Calls with a
// variable" of the docs, in each way to write it, that it passes some calls that are not on
// the list, and that each condition of the guard on a name decides its calls.
func TestGuardVariableNames(t *testing.T) {
	t.Parallel()
	top := filepath.Join(t.TempDir(), "top")
	marks := variableLayout(t, top)
	var calls wantedCalls
	listed := listedCalls(t)
	if len(listed) != 113 {
		t.Errorf("the docs list %d calls, want 113", len(listed))
	}
	for _, u := range listed {
		u.word = marks.Replace(u.word) // addListed cuts the word.
		calls.addListed(u)
	}
	for _, v := range changedNames() {
		calls.addName(v)
	}
	calls.addPassing()
	calls.add(ruleProtected, `tee "$D/.git/config"`)
	// check_hc: the start HC_ of a name is enough.
	calls.add(ruleHC, "export HC_$n=x", "export HC_$(echo a)=x", "unset HC_{A..B}")
	g := layoutGuard(t, top, memberDev)
	decisions := map[string]int{}
	check := func(commands, wants []string, env ...string) {
		for i, got := range commandDecisions(t, g, marks.Replace("<own>"), marks.Replace, commands, env...) {
			decisions[got]++
			if other, not := strings.CutPrefix(wants[i], notRule); (got == other) == not {
				t.Errorf("%s: decision = %q, want %q", commands[i], got, wants[i])
			}
		}
	}
	check(calls.commands, calls.wants, "HOME="+marks.Replace("<home>"))
	// expanded: the guard reads its own environment for these two.
	check([]string{"export $HOME=x", "export $" + userEnv + "=x"}, []string{ruleHC, ruleClaude},
		"HOME=HC_SESSION", userEnv+"="+configEnv)
	want := map[string]int{
		ruleSecret: 6567, ruleRemoval: 3620, ruleDestructive: 2266, ruleGitCfg: 2491, ruleProtected: 5665,
		ruleHC: 2576, ruleClaude: 2573, ruleGitShared: 1, ruleEnvironment: 1, pass: 272,
		// The harmless word of a listed call can meet another rule.
		ruleCd: 2, ruleGitForm: 6,
	}
	if !maps.Equal(decisions, want) {
		t.Errorf("decisions = %v, want %v", decisions, want)
	}
}
