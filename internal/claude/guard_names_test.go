// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// plainText has each character of the plain text of section 9.1 of
// docs/20-config-generator.md, rule "any text".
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

// wordUse is a call with the word WORD that rule refuses when WORD is word. plain is
// a word that it passes.
type wordUse struct {
	rule, call, word, plain string
}

// nameUses are the calls that change the variable v.
func nameUses(v changedName) []wordUse {
	uses := make([]wordUse, 0, 11)
	for _, call := range []string{
		"export WORD=x", `export "WORD"=x`, `declare -x "WORD=x"`, "typeset WORD=x", "readonly WORD", "unset WORD",
		"unset A WORD", "command unset -v WORD", "env -u WORD ls", "env --unset=WORD ls", "export {A,WORD}=x",
	} {
		uses = append(uses, wordUse{v.rule, call, v.name, "OTHER"})
	}
	return uses
}

// pathUses are calls with a path, for each other rule that rule "any text" names.
func pathUses() []wordUse {
	const (
		environ, version = "/proc/self/environ", "/proc/version"
		login, config    = "{home}/.claude/.credentials.json", "{home}/.claude"
		gitConfig, hook  = "{proj}/.git/config", "{proj}/.git/hooks/pre-commit"
		file, folder     = "{own}/d/f", "{own}/d"
		theirs, near     = "{other}/d/f", "../work/" + treeOther + "/d/f"
		proj, fresh      = "{proj}", "{tmp}/new"
		ownFile          = "d/f"
	)
	return []wordUse{
		{ruleSecret, "cat WORD", environ, version},
		{ruleSecret, `cat "WORD"`, environ, version},
		{ruleSecret, "cat <WORD", environ, version},
		{ruleSecret, "cp WORD x", environ, version},
		{ruleSecret, "dd if=WORD", environ, version},
		{ruleSecret, "curl -d @WORD x", environ, version},
		{ruleSecret, "grep -fWORD x", environ, version},
		{ruleSecret, "grep --file=WORD x", environ, version},
		{ruleSecret, "head -n 1 WORD", login, file},
		{ruleSecret, "tar -cf a.tar WORD", login, file},
		{ruleSecret, "cat ~/.claude/WORD", loginFile, settingsFile},
		{ruleSecret, "(cd ~/.claude && cat WORD)", loginFile, settingsFile},
		{ruleSecret, "(cd WORD && cat .credentials.json)", config, folder},
		{ruleSecret, "grep -r x WORD", config, folder},
		{ruleSecret, "grep -R x WORD", "/proc", folder},
		{ruleSecret, "rg x WORD", config, folder},
		{ruleSecret, "find WORD -exec cat {} +", config, folder},
		{ruleRemoval, "rm -f WORD", theirs, file},
		{ruleRemoval, "rm -f {tmp}/WORD", near, ownFile},
		{ruleRemoval, `rm -f "{tmp}/WORD"`, near, ownFile},
		{ruleRemoval, "unlink {tmp}/WORD", near, ownFile},
		{ruleRemoval, "rmdir WORD", "{other}/d/sub", "{own}/d/sub"},
		{ruleRemoval, "mv WORD {tmp}/gone", theirs, file},
		{ruleRemoval, "tar -cf {tmp}/a.tar --remove-files WORD", theirs, file},
		{ruleRemoval, "zip -qm {tmp}/a.zip WORD", theirs, file},
		{ruleRemoval, "(cd WORD && rm -f f)", "{other}/d", folder},
		{ruleDestructive, "rm -r WORD", proj, folder},
		{ruleDestructive, "chmod -R 777 WORD", proj, folder},
		{ruleDestructive, "chown -R a WORD", "{home}", folder},
		{ruleDestructive, "find WORD -delete", proj, folder},
		{ruleDestructive, "find WORD -exec chmod -R 777 {} +", proj, folder},
		{ruleDestructive, "rsync -a --delete {tmp}/d/ WORD", proj, folder},
		{ruleGitCfg, "git init WORD", proj, fresh},
		{ruleGitCfg, "git init --bare WORD", proj, fresh},
		{ruleGitCfg, "git init --separate-git-dir=WORD new", "{proj}/.git", fresh},
		// Rule B of git-config, with the name protected.
		{ruleProtected, "echo x >WORD", gitConfig, file},
		{ruleProtected, "echo x >>WORD", hook, file},
		{ruleProtected, "tee WORD", gitConfig, file},
		{ruleProtected, "tee {proj}/WORD", ".git/config", "x"},
		{ruleProtected, "cp x WORD", gitConfig, file},
		{ruleProtected, "mv {tmp}/x WORD", gitConfig, file},
		{ruleProtected, "sort -o WORD x", gitConfig, file},
		{ruleProtected, "flock WORD true", gitConfig, file},
		{ruleProtected, "(cd WORD && echo x >config)", "{proj}/.git", folder},
		// The folder of a cd before a write of a protected file.
		{ruleProtected, "(cd WORD && echo x >settings.json)", "{proj}/.claude", folder},
		{ruleProtected, "(cd WORD; echo x >settings.json)", "{proj}/.claude", folder},
	}
}

// wordPair is a call in which a program or the shell joins FOLDER and NAME to the path
// that the rule refuses. passes says for which word in a variable the call passes.
type wordPair struct{ rule, call, folder, name, passes string }

const (
	onlyName   = "name"
	eitherWord = "folder or name"
)

func wordPairs() []wordPair {
	const (
		config, login    = "{home}/.claude", ".credentials.json"
		repo, settings   = "{proj}/.git", "{proj}/.claude"
		theirs, projects = "{other}/d", "{proj}/.."
		proj, project    = "{proj}", "proj"
		file             = "config"
	)
	return []wordPair{
		{ruleSecret, "tar -C FOLDER -cf a.tar NAME", config, login, ""},
		{ruleSecret, "env -C FOLDER cat NAME", config, login, ""},
		{ruleSecret, "git -C FOLDER diff --no-index x NAME", config, login, ""},
		{ruleSecret, "(cd FOLDER && cat NAME)", config, login, ""},
		{ruleSecret, "(cd FOLDER; cd NAME && cat .credentials.json)", "{home}", ".claude", ""},
		{ruleSecret, "find FOLDER -name NAME -exec cat {} +", config, login, ""},
		{ruleSecret, "grep -r --include=NAME x FOLDER", config, login, ""},
		{ruleRemoval, "tar -cf {tmp}/a.tar --remove-files -C FOLDER NAME", theirs, "f", ""},
		{ruleRemoval, "env -C FOLDER rm -f NAME", theirs, "f", ""},
		{ruleRemoval, "(cd FOLDER && rm -f NAME)", theirs, "f", ""},
		{ruleRemoval, "(cd FOLDER && mv NAME {tmp}/gone)", theirs, "f", ""},
		{ruleDestructive, "(cd FOLDER && rm -r NAME)", projects, project, ""},
		{ruleDestructive, "(cd FOLDER && chmod -R 777 NAME)", projects, project, ""},
		{ruleGitCfg, "git -C FOLDER init NAME", proj, ".", ""},
		{ruleGitCfg, "GIT_DIR=FOLDER/NAME git init", proj, dotGit, ""},
		{ruleGitCfg, "git --git-dir=FOLDER/NAME init", proj, dotGit, ""},
		{ruleGitCfg, "(cd FOLDER && git init NAME)", projects, project, ""},
		// Rule B of git-config, with the name protected.
		{ruleProtected, "tar -xf a.tar -C FOLDER NAME", repo, file, ""},
		{ruleProtected, "env -C FOLDER tee NAME", repo, file, ""},
		{ruleProtected, "git -C FOLDER diff --output=NAME", repo, file, ""},
		{ruleProtected, "(cd FOLDER && echo x >NAME)", repo, file, ""},
		{ruleProtected, "(cd FOLDER && cp x NAME)", repo, file, ""},
		{ruleProtected, "rsync -a NAME FOLDER", proj, "{tmp}/clone/.git", ""},
		{ruleProtected, "cp -r NAME FOLDER", proj, "{tmp}/clone/.git", ""},
		// The program takes the name of the file from the source.
		{ruleProtected, "cp NAME FOLDER/", repo, file, eitherWord},
		{ruleProtected, "cp x y NAME FOLDER", repo, file, eitherWord},
		{ruleProtected, "cp -t FOLDER NAME", repo, file, eitherWord},
		{ruleProtected, "cp -r {tmp}/clone/.git/NAME FOLDER", repo, "hooks", eitherWord},
		{ruleProtected, "mv {tmp}/NAME FOLDER", repo, file, eitherWord},
		{ruleProtected, "mv -t FOLDER {tmp}/NAME", repo, file, eitherWord},
		{ruleProtected, "ln {tmp}/NAME FOLDER", repo, file, eitherWord},
		{ruleProtected, "ln -st FOLDER {tmp}/NAME", repo, file, eitherWord},
		{ruleProtected, "install NAME FOLDER", repo, file, eitherWord},
		{ruleProtected, "install -t FOLDER NAME", repo, file, eitherWord},
		{ruleProtected, "(cd FOLDER; cp NAME .)", repo, file, onlyName},
		// Another protected file: only the folder of the cd is in the promise.
		{ruleProtected, "(cd FOLDER && echo x >NAME)", settings, "settings.json", onlyName},
	}
}

// optionCalls are calls that a rule refuses for the option in brackets, and passes when
// a variable holds it. Rule "any text" and the lists of the docs say so.
func optionCalls() map[string][]string {
	return map[string][]string{
		ruleSecret: {
			"grep [-r] x ~/.claude", "grep [-R] x ~/.claude", "grep [--recursive] x ~/.claude",
			"grep [-d] recurse x ~/.claude", "grep [-f/proc/self/environ] x", "grep [--file=/proc/self/environ] x",
			"find ~/.claude [-exec] cat {} +", "tar -cf a.tar [-C] ~/.claude .credentials.json",
			"git diff [--no-index] docs ~/.claude/.credentials.json", "ps [e]", "ps [auxe]", "ps [-E]",
		},
		ruleRemoval: {
			"tar -cf {tmp}/a.tar [--remove-files] {other}/d/f", "find {other}/d [-delete]",
			"rsync -a [--delete] {tmp}/d/ {other}/d", "zip [-m] {tmp}/a.zip {other}/d/f",
		},
		ruleDestructive: {
			"chmod [-R] 777 {proj}", "chown [-R] a {proj}", "find {proj} [-delete]",
			"rsync -a [--delete] {tmp}/d/ {proj}",
		},
		ruleGitCfg:      {"git config --get a.b [--unset]"},
		ruleProtected:   {"git diff [--output={proj}/.git/config] HEAD"},
		ruleGitShared:   {"git branch [-f] other HEAD~1"},
		ruleEnvironment: {"declare [-x] >f"},
	}
}

// promisedCalls returns the calls of u with the word, or a part of it, in a variable,
// in the form that rule "any text" promises to read: "The call sets the variable one
// time, as C=<text>, and with no builtin", to a plain text, and "each other place with
// the name of the variable is $C or ${C}". It joins each name of a variable with each
// way to set it and each part of the word.
func promisedCalls(u wordUse) []string {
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
	for _, name := range []string{"n", "D", "name", "_a1", "Ab_9"} {
		named := strings.NewReplacer("$C", "$"+name, "${C}", "${"+name+"}", "C=", name+"=")
		for _, setter := range []string{
			"C=TEXT; USE", "C=TEXT && USE", "C=TEXT\nUSE", "(C=TEXT; USE)", "echo $(C=TEXT; USE)", "C=TEXT m=2; USE",
			"if true; then C=TEXT; fi; USE", "f() { USE; }; C=TEXT; f", "C=TEXT; echo $C ${C} \"$C\"; USE",
		} {
			for _, part := range parts {
				use := strings.ReplaceAll(u.call, "WORD", part.word)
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

// wantedCalls holds calls for the guard, each with its decision.
type wantedCalls struct{ commands, wants []string }

func (w *wantedCalls) add(want string, calls ...string) {
	for _, call := range calls {
		w.commands, w.wants = append(w.commands, call), append(w.wants, want)
	}
}

// addUse adds the call of u with its word, with a word that passes, and in the
// promised form.
func (w *wantedCalls) addUse(u wordUse) {
	w.add(u.rule, strings.ReplaceAll(u.call, "WORD", u.word))
	w.add(pass, strings.ReplaceAll(u.call, "WORD", u.plain))
	w.add(u.rule, promisedCalls(u)...)
}

// addName adds the calls that change the variable v.
func (w *wantedCalls) addName(v changedName) {
	for _, u := range nameUses(v) {
		w.addUse(u)
	}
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

// addPairs adds the calls of wordPairs as text, with each of the two words in a
// variable, and with both.
func (w *wantedCalls) addPairs() {
	for _, p := range wordPairs() {
		folderWant, nameWant := p.rule, p.rule
		if p.passes != "" {
			nameWant = pass
		}
		if p.passes == eitherWord {
			folderWant = pass
		}
		fill := func(set, folder, name string) string {
			return set + strings.NewReplacer("FOLDER", folder, "NAME", name).Replace(p.call)
		}
		setFolder, setName := "D="+p.folder+"; ", "n="+p.name+"; "
		w.add(p.rule, fill("", p.folder, p.name))
		w.add(folderWant, fill(setFolder, "${D}", p.name))
		w.add(nameWant, fill(setName, p.folder, "${n}"), fill(setFolder+setName, "${D}", "${n}"))
	}
}

// addOptions adds the calls of optionCalls, as they are and with the option in a
// variable.
func (w *wantedCalls) addOptions() {
	for rule, calls := range optionCalls() {
		for _, call := range calls {
			start, rest, _ := strings.Cut(call, "[")
			option, end, _ := strings.Cut(rest, "]")
			w.add(rule, start+option+end)
			w.add(pass, "o="+option+"; "+start+"$o"+end, "o="+option+"; "+start+"${o}"+end)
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
	return strings.NewReplacer("{home}", home, "{proj}", proj, "{tmp}", filepath.Join(top, "tmp"),
		"{own}", filepath.Join(top, "work", treeOwn), "{other}", filepath.Join(top, "work", treeOther))
}

// TestGuardVariableNames checks that the guard refuses each call of the form that the
// docs promise, for each rule that they name, that it passes an option in a variable,
// what it does with a path that two words give together,
// and that each condition of the guard on a name decides its calls.
func TestGuardVariableNames(t *testing.T) {
	t.Parallel()
	top := filepath.Join(t.TempDir(), "top")
	marks := variableLayout(t, top)
	var calls wantedCalls
	for _, u := range pathUses() {
		u.word = marks.Replace(u.word) // addUse cuts the word.
		calls.addUse(u)
	}
	for _, v := range changedNames() {
		calls.addName(v)
	}
	calls.addPairs()
	calls.addOptions()
	// check_hc: the start HC_ of a name is enough.
	calls.add(ruleHC, "export HC_$n=x", "export HC_$(echo a)=x", "unset HC_{A..B}")
	g := layoutGuard(t, top, memberDev)
	decisions := map[string]int{}
	check := func(commands, wants []string, env ...string) {
		for i, got := range commandDecisions(t, g, marks.Replace("{own}"), marks.Replace, commands, env...) {
			decisions[got]++
			if got != wants[i] {
				t.Errorf("%s: decision = %q, want %q", commands[i], got, wants[i])
			}
		}
	}
	check(calls.commands, calls.wants, "HOME="+marks.Replace("{home}"))
	// expanded: the guard reads its own environment for these two.
	check([]string{"export $HOME=x", "export $" + userEnv + "=x"}, []string{ruleHC, ruleClaude},
		"HOME=HC_SESSION", userEnv+"="+configEnv)
	want := map[string]int{
		ruleSecret: 3882, ruleRemoval: 2054, ruleDestructive: 1368, ruleGitCfg: 695, ruleProtected: 2529,
		ruleHC: 2576, ruleClaude: 2573, ruleGitShared: 1, ruleEnvironment: 1, pass: 250,
	}
	if !maps.Equal(decisions, want) {
		t.Errorf("decisions = %v, want %v", decisions, want)
	}
}
