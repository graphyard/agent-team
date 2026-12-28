// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const ruleEnvironment = "environment"

// dumpPrograms are the builtins of bash 5.3 (compgen -b), but suspend, which
// stops the shell that runs it, and the two programs that print the
// environment.
func dumpPrograms() []string {
	return strings.Fields(`. : [ alias bg bind break builtin caller cd command compgen complete compopt continue declare
		dirs disown echo enable eval exec exit export false fc fg getopts hash help history jobs kill let local logout
		mapfile popd printf pushd pwd read readarray readonly return set shift shopt source test times trap true type
		typeset ulimit umask unalias unset wait env printenv`)
}

// dumpOptions are the options that the test gives each of dumpPrograms: none,
// and each letter, also those that the help of the program does not name.
func dumpOptions() []string {
	options := []string{"", "-0"}
	for letter := 'a'; letter <= 'z'; letter++ {
		options = append(options, "-"+string(letter), "-"+strings.ToUpper(string(letter)))
	}
	return options
}

// otherDumpForms are forms with an operand, a long option, more than one option
// or a wrapper.
func otherDumpForms() []string {
	return []string{
		"env -", "env -u HOME", "env -uHOME", "env A=1", "env -0 A=1", "env --null", "env --unset=HOME",
		"env --uns=HOME",
		"env --ignore-environment", "env --ignore", "env -i A=1", "env -0i", "env /usr/bin/env", "env -u HOME env",
		"env printenv",
		"env -i env", "env true", "env A=1 true", "/usr/bin/env", `\env`, "command env", "timeout 5 env",
		"nice env",
		"exec env", "nohup env", "printenv HOME", "printenv --null", "printenv -0 HOME", "command printenv",
		"export A=1", "export -p A", "builtin export", "command export -p", "declare -px", "declare -xp",
		"declare -p HOME",
		"declare +x", "declare A=1", "typeset -x -p", "readonly -p", "set -- a", "set +x", "set -o posix",
		"compgen -e",
		"compgen -v", "if true; then env; fi", "export -- A=1", "declare -- A=1", "printenv -- HOME",
		"env --", "env -0 --", "env -u HOME --", "env -i --", "env -- true",
	}
}

// waysIntoFile are the ways of the output of {d} into a file.
func waysIntoFile() []string {
	return []string{
		"{d} >f", "{d} >>f", "{d} &>f", "{d} &>>f", "{d} 1>f", "{d} >|f", "{d} >&f", "{d} <>x >f",
		"{d} 3>f >&3", "{d} 3>f 1>&3",
		"{ {d}; } >f", "({d}) >f", "({d} >f)", "if true; then {d}; fi >f", "for i in 1; do {d}; done >f",
		"while {d}; do break; done >f", "case x in x) {d};; esac >f", "{ { {d}; }; } >f",
		"{d} | cat >f", "{d} | tee f", "{d} | tee f >/dev/null", "{d} | sort -o f", "{d} | sort --out=f",
		"{d} | dd of=f",
		"{d} | sort | cat >f", "{d} 2>&1 | cat >f", "{d} |& cat >f", "({d}) | cat >f", "{d} | (cat >f)",
		"{d} | { cat; } >f",
		`{d} | while read -r l; do echo "$l"; done >f`, `{d} | while read -r l; do echo "$l" >>f; done`,
		"cat <({d}) >f", "cp <({d}) f", `echo "$({d})" >f`, "echo `{d}` >f", `cat <<<"$({d})" >f`,
		`{ echo "$({d})"; } >f`,
		"{ {d} >f; } >/dev/null", "{d} >1",
		"exec >f; {d}", "(exec >f; {d})", "exec 3>f; {d} >&3", "true && {d} >f",
		// Descriptor 0 or 2 is the file.
		"{d} 2>f >&2", "{ {d} >&2; } 2>f", "(exec 2>f; {d} >&2)", "{ {d} >/dev/stderr; } 2>f",
		"({d} >&2) 2>>f", "{d} 0>f >&0", "{d} <>f >&0", "{d} 1<>f",
	}
}

// waysToTheScreen are ways of the output of {d} that write it into no file.
func waysToTheScreen() []string {
	return []string{
		"{d}", "{d} >/dev/null", "{d} >&2", "{d} 2>f", "{d} >/dev/stderr", "{d} 2>&1", "{d} | cat",
		"{d} | sort", "{d} | sort -r | head -5",
		"{d} | grep -q x", "({d}) | cat", "{d} | wc -l", "(exec >f); {d}", "exec 2>f; {d}",
		"echo x >f; {d}", "{d}; echo x >f",
		`echo "$({d})"`, "cat <({d})", "{d} | cat 2>f", "{ {d}; echo x >f; }",
		"{d} | column", "{d} | fold", "{d} | rev", "{d} | cksum", "{d} | fmt", "{d} | expand",
		"{d} | sort -to -k 1", "{d} | env", "{d} <<<x",
	}
}

// compoundReaders are the compound commands around a command that reads its input. They
// write it into a file, or show it.
func compoundReaders() []string {
	forms := make([]string, 0, 24)
	for _, output := range []string{" >>f", ""} {
		for _, compound := range []string{
			"{ {c}; }", "({c})", "{ ({c}); }", "{ {c} | cat; }", "if true; then {c}; fi", "if {c}; then :; fi",
			"for i in 1; do {c}; done", "for ((i = 0; i < 1; i++)); do {c}; done", "while {c}; do break; done",
			"until {c}; do :; done", "case x in x) {c};; esac",
		} {
			forms = append(forms, strings.ReplaceAll(compound, "{c}", "cat"+output))
		}
		forms = append(forms, `while read -r l; do echo "$l"`+output+"; done")
	}
	return forms
}

// inputWays gives {d} to each of compoundReaders, in each way but a heredoc.
func inputWays() []string {
	return crossReaders([]string{
		"{d} | {r}", "{r} < <({d})", "{r} 0< <({d})", `{r} <<<"$({d})"`, "{r} <<<`{d}`", "{d} >x; {r} <x",
		"{ {r}; } < <({d})", "{r} < <({d}) | cat",
	})
}

// crossReaders puts each of compoundReaders into each of ways.
func crossReaders(ways []string) []string {
	readers := compoundReaders()
	forms := make([]string, 0, len(ways)*len(readers))
	for _, way := range ways {
		for _, reader := range readers {
			forms = append(forms, strings.ReplaceAll(way, "{r}", reader))
		}
	}
	return forms
}

// joinedWays joins each two of waysToTheScreen, and each of them with each
// redirection of a descriptor into a file: around it, of the dump in it, and by
// an exec before it. Each part has a file of its own: two programs of a pipe that
// open one file would make the result depend on their order.
func joinedWays() []string {
	redirections := []string{
		">g", ">>g", "1<>g", "&>g", "2>g", "2>>g", "2<>g", "2>|g", "0>g", "0<>g", "<>g", "3>g",
	}
	screen := waysToTheScreen()
	forms := make([]string, 0, len(screen)*(len(screen)+4*len(redirections)))
	for _, way := range screen {
		for _, inner := range screen {
			outer := strings.ReplaceAll(way, ">f", ">h")
			forms = append(forms, strings.ReplaceAll(outer, "{d}", "{ "+inner+"; }"))
		}
		for _, redirection := range redirections {
			forms = append(forms, "{ "+way+"; } "+redirection, "exec "+redirection+"; "+way,
				strings.ReplaceAll(way, "{d}", "{d} "+redirection), strings.ReplaceAll(way, "{d}", redirection+" {d}"))
		}
	}
	return forms
}

// dumpForms puts each of dumps into each of ways.
func dumpForms(ways, dumps []string) []string {
	forms := make([]string, 0, len(ways)*len(dumps))
	for _, way := range ways {
		for _, dump := range dumps {
			forms = append(forms, strings.ReplaceAll(way, "{d}", dump))
		}
	}
	return forms
}

// dumpDriver runs each form of its shell in bash, each in a folder of its own.
const dumpDriver = `for folder in "$1"/*"$2"; do ( cd "$folder/run" && . ../form ) >/dev/null 2>&1 </dev/null; done`

// dumpsIntoFile runs each form in bash, with two made-up variables in the
// environment, and returns whether a file that it wrote has both.
func dumpsIntoFile(t *testing.T, forms []string) []bool {
	t.Helper()
	top := t.TempDir()
	folder := func(i int) string { return filepath.Join(top, formFolder(i)) }
	for i, form := range forms {
		mkdirs(t, filepath.Join(folder(i), "run"))
		writeFile(t, filepath.Join(folder(i), "form"), form+"\n")
	}
	runShells(t, dumpDriver, top, top, "HOME="+top, "PROBE_ONE="+madeUp+"ONE", "PROBE_TWO="+madeUp+"TWO")
	found := make([]bool, len(forms))
	for i := range forms {
		files, err := filepath.Glob(filepath.Join(folder(i), "run", "*"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			data, err := os.ReadFile(file) //nolint:gosec // G304: a file of the test
			if err != nil {
				t.Fatal(err)
			}
			text := string(data)
			found[i] = found[i] || strings.Contains(text, madeUp+"ONE") && strings.Contains(text, madeUp+"TWO")
		}
	}
	return found
}

// attributeForms returns declare and typeset with each option that bash takes, alone and
// with each other one, with - and with +, as one word and as two, and with -- behind it.
func attributeForms(t *testing.T) []string {
	t.Helper()
	letters := bashWords(t, `for o in {a..z} {A..Z}; do (declare -$o) >/dev/null 2>&1; [ $? = 2 ] || echo $o; done`)
	options := make([]string, 0, 1+2*len(letters)*(1+3*len(letters)))
	options = append(options, "")
	for _, sign := range []string{"-", "+"} {
		for _, letter := range letters {
			options = append(options, sign+letter)
			for _, second := range letters {
				options = append(options, sign+letter+second, sign+letter+" -"+second, sign+letter+" +"+second)
			}
		}
	}
	forms := make([]string, 0, 4*len(options))
	for _, option := range options {
		for _, program := range []string{"declare", "typeset"} {
			form := strings.TrimSpace(program + " " + option)
			forms = append(forms, form, form+" --")
		}
	}
	return forms
}

// dumpSet is a set of forms, those of them that the docs list as not covered,
// what the test compares, and the number of the forms that the guard refuses
// although they write no dump.
type dumpSet struct {
	name          string
	forms, listed []string
	want          agreement
	needless      int
}

// dumpSets returns the sets of TestGuardEnvironmentFormsAgreeWithBash.
func dumpSets(t *testing.T) []dumpSet {
	t.Helper()
	options := make([]string, 0, 2*len(dumpOptions())*len(dumpPrograms()))
	for _, program := range dumpPrograms() {
		for _, option := range dumpOptions() {
			form := strings.TrimSpace(program + " " + option)
			options = append(options, form)
			// The rule shell refuses env -S --, so the other forms of env have rows.
			if program != envProgram {
				options = append(options, form+" --")
			}
		}
	}
	options = dumpForms(waysIntoFile()[:1], append(options, otherDumpForms()...))
	dumps := []string{
		envProgram, "printenv", "set", "export -p", "declare -x", "typeset -p", "env -u HOME", "env A=1",
		"timeout 5 printenv",
	}
	attributes := dumpForms(waysIntoFile()[:1], attributeForms(t))
	listed := notCovered(t, ruleEnvironment)
	return []dumpSet{
		// env refuses an option that it does not know, or that has no value.
		{"options", options, nil, agreement{forms: 6696, effects: 67}, 49},
		// The needless refusals are -x with -a or -A, and +F with p, or with -x.
		{"attributes", attributes, nil, agreement{forms: 6276, effects: 3056}, 64},
		{"ways", dumpForms(waysIntoFile(), dumps), nil, agreement{forms: 468, effects: 468}, 0},
		{"shown", dumpForms(waysToTheScreen(), dumps), nil, agreement{forms: 261, effects: 0}, 0},
		// The guard does not follow the order of the redirections.
		{"joined", dumpForms(joinedWays(), []string{envProgram}), nil, agreement{forms: 2233, effects: 428}, 84},
		// The guard takes break for a program that can write its input.
		{"inputs", dumpForms(inputWays(), []string{envProgram, "echo a"}), nil, agreement{forms: 384, effects: 108}, 7},
		{"not covered", listed, listed, agreement{forms: 9, effects: 9, listed: 9}, 0},
	}
}

// check compares the forms of s with what they do in bash.
func (s *dumpSet) check(t *testing.T, g guardHook, folder string) {
	t.Helper()
	decisions := commandDecisions(t, g, folder, strings.TrimSpace, s.forms)
	effects := dumpsIntoFile(t, s.forms)
	for _, line := range compareEffects(s.want, ruleEnvironment, s.forms, effects, decisions, s.listed) {
		t.Error(line)
	}
	checkNeedless(t, s.needless, ruleEnvironment, s.forms, effects, decisions)
}

// TestGuardEnvironmentFormsAgreeWithBash runs in bash each builtin and each
// option letter of it, each pair of options of declare and typeset, each other form
// of a dump, and each way of a dump into a
// file. The guard refuses a form exactly when a file has each variable of the
// session, but for the needless refusals that dumpSets counts. The forms that the
// docs list as not covered write the file and pass.
func TestGuardEnvironmentFormsAgreeWithBash(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	for _, set := range dumpSets(t) {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()
			set.check(t, g, f.worktree)
		})
	}
}

// TestGuardCompoundHeredoc gives each of compoundReaders a heredoc. The rule heredoc
// refuses it, so the rule environment never sees one.
func TestGuardCompoundHeredoc(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 24)
	calls := crossReaders([]string{"{r} <<E\n$(env)\nE"})
	for i, decision := range manyDecisions(t, calls) {
		compared()
		if decision != "heredoc" {
			t.Errorf("%q: decision %q, want heredoc", calls[i], decision)
		}
	}
}

// TestGuardEnvironmentPlaces checks where a dump can go, for each class of a
// member, and the filters after a dump. bash runs none of them: a file in
// /dev/shm stays, and a filter counts as a dump also when it drops each value.
func TestGuardEnvironmentPlaces(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	compared := testutil.CountCases(t, 45)
	for _, member := range []string{memberLead, memberDev, memberSolo} {
		t.Run(member, func(t *testing.T) {
			t.Parallel()
			want := map[string]string{
				"env >/dev/shm/x": ruleEnvironment, "env >/dev/fd/3": ruleEnvironment,
				`env >"$F"`:            ruleEnvironment,
				"env | cut -d= -f1 >f": ruleEnvironment, "env | grep ^LC_ >f": ruleEnvironment,
				"env | grep -c . >f":                 ruleEnvironment,
				`find . -maxdepth 0 -exec env \; >f`: ruleEnvironment, "xargs env >f": ruleEnvironment,
				"env >/dev/null": pass, "env >/dev/fd/2": pass, "env >/dev/tty": pass,
				"env | xargs -n1 echo":  pass,
				"printenv HOME PATH >f": pass, "compgen -e >f": pass, "env -i sh script.sh >f": pass,
			}
			commands := make([]string, 0, len(want))
			for command := range want {
				commands = append(commands, command)
			}
			g := newGuardHook(t, f.fresh(t), member)
			for i, got := range commandDecisions(t, g, f.worktree, strings.TrimSpace, commands) {
				compared()
				if got != want[commands[i]] {
					t.Errorf("%s: decision = %q, want %q", commands[i], got, want[commands[i]])
				}
			}
		})
	}
}
