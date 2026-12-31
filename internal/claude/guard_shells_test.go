// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	ruleShell   = "shell"
	ruleHeredoc = "heredoc"
	ruleGitForm = "git-form"
	envProgram  = "env"
	sourceWord  = "source"
)

// wrapperTable is the table of a wrapper in the guard script: the short options
// and the long options that take a value, and the number of words that the
// wrapper takes before its command.
type wrapperTable struct {
	optionTable

	Before int `json:"before"`
}

// optionTable is the table of a program that the guard reads the options of:
// the short options and the long options that take a value.
type optionTable struct {
	Short string   `json:"short"`
	Long  []string `json:"long"`
}

// guardLists is what the test reads from the guard script itself: its shells,
// the short options of a shell that take a value, its wrappers, the programs
// that write files (FILE_WRITERS), and the other programs that it reads the
// options of (READERS).
type guardLists struct {
	Shells      []string                `json:"shells"`
	ShellValues string                  `json:"shell_values"`
	Wrappers    map[string]wrapperTable `json:"wrappers"`
	FileWriters map[string]optionTable  `json:"file_writers"`
	Readers     map[string]optionTable  `json:"readers"`
}

// loadGuard is the start of a program that has the names of the guard script at its first
// argument in guard. The time limit of the script is for one call, so it is off here. Its function
// forget drops the answers that the guard keeps for one call, as a new process does.
const loadGuard = `import importlib.util, json, signal, sys
spec = importlib.util.spec_from_file_location("guard", sys.argv[1])
guard = importlib.util.module_from_spec(spec)
spec.loader.exec_module(guard)
signal.alarm(0)
caches = [value for value in vars(guard).values() if hasattr(value, "cache_clear")]


def forget():
    for kept in caches:
        kept.cache_clear()
`

// listProgram prints the lists of a guard script as JSON.
const listProgram = loadGuard + `
wrappers = {n: {"short": w[0], "long": list(w[1]), "before": w[2]} for n, w in guard.WRAPPERS.items()}
tables = lambda table: {n: {"short": w[0], "long": list(w[1])} for n, w in table.items()}
print(json.dumps({"shells": guard.SHELLS, "shell_values": guard.SHELL_VALUES, "wrappers": wrappers,
                  "file_writers": tables(guard.FILE_WRITERS), "readers": tables(guard.READERS)}))
`

func readGuardLists(t *testing.T, g guardHook) guardLists {
	t.Helper()
	var lists guardLists
	askGuard(t, g, listProgram, nil, &lists)
	return lists
}

// askGuard runs program, which starts with loadGuard, on the guard g with input as JSON, and
// reads the JSON that it prints into found. The program gets a fixed HOME, which is not in a temporary
// folder: the guard lets a call remove a file of a HOME that is in one.
func askGuard(t *testing.T, g guardHook, program string, input, found any) {
	t.Helper()
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: python3 on the test hook
	cmd := exec.CommandContext(t.Context(), python(t), "-I", "-c", program, g.script)
	var stderr bytes.Buffer
	cmd.Env, cmd.Stdin, cmd.Stderr = env("HOME=/nowhere/home"), bytes.NewReader(data), &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("ask the guard: %v\n%s", err, stderr.String())
	}
	err = json.Unmarshal(out, found)
	if err != nil {
		t.Fatalf("answer %q: %v", out, err)
	}
}

// inParts gives ask the items in 4 parallel subtests, and returns the answers in the order of items. Each subtest has
// every fourth item, so that slow items that stand together do not make one part long. An item with no answer ends the
// test.
func inParts[T, R any](t *testing.T, name string, items []T, ask func(t *testing.T, items []T) []R) []R {
	t.Helper()
	const parts = 4
	found, answered := make([]R, len(items)), make([]bool, len(items))
	done := t.Run(name, func(t *testing.T) {
		for part := range parts {
			t.Run(strconv.Itoa(part), func(t *testing.T) {
				t.Parallel()
				var own []T
				for i := part; i < len(items); i += parts {
					own = append(own, items[i])
				}
				answers := ask(t, own)
				if len(answers) != len(own) {
					t.Fatalf("%d answers, want %d", len(answers), len(own))
				}
				for i, answer := range answers {
					found[part+i*parts], answered[part+i*parts] = answer, true
				}
			})
		}
	})
	if !done {
		t.FailNow()
	}
	if lost := slices.Index(answered, false); lost >= 0 {
		t.Fatalf("%s: the item %d of %d has no answer", name, lost, len(items))
	}
	return found
}

// words returns, for each wrapper, the words that start a command that it
// runs: the wrapper, and a value for each word that it takes first.
func (l guardLists) words() []string {
	words := make([]string, 0, len(l.Wrappers))
	for _, name := range slices.Sorted(maps.Keys(l.Wrappers)) {
		words = append(words, l.word(name))
	}
	return words
}

func (l guardLists) word(name string) string {
	return name + strings.Repeat(" 5", l.Wrappers[name].Before)
}

// optionWord returns the words of a wrapper as word does, for a form that gives
// the wrapper an option. At the start of a command, time is a keyword that reads
// -p only, and bash runs any other option as the command, so it goes behind
// command, where it is the program that reads its options.
func (l guardLists) optionWord(name string) string {
	if name == "time" {
		return "command " + l.word(name)
	}
	return l.word(name)
}

// optionWords returns the optionWord of each wrapper, in the order of words.
func (l guardLists) optionWords() []string {
	words := make([]string, 0, len(l.Wrappers))
	for _, name := range slices.Sorted(maps.Keys(l.Wrappers)) {
		words = append(words, l.optionWord(name))
	}
	return words
}

// valueLetters returns the short options of a wrapper that take a value, without
// the -S of env, which is the shell rule of envForms.
func (l guardLists) valueLetters(name string) string {
	if name == envProgram {
		return strings.ReplaceAll(l.Wrappers[name].Short, "S", "")
	}
	return l.Wrappers[name].Short
}

// prefixes returns "" and the words of each wrapper.
func (l guardLists) prefixes() []string { return append([]string{""}, l.words()...) }

// formCase is a command form and its decision.
type formCase struct{ form, want string }

// shellForms returns the ways to give a shell a command text, and the ways to
// give it a script file. {sh} is the shell, with the wrapper before it.
func shellForms() []formCase {
	return []formCase{
		{"{sh} -c 'ls'", ruleShell},
		{"{sh} -ec 'ls'", ruleShell},
		{"{sh} -xc 'ls'", ruleShell},
		{"{sh} -ce 'ls'", ruleShell},
		{"{sh} -o pipefail -c 'ls'", ruleShell},
		{"echo ls | {sh}", ruleShell},
		{"{sh} <<< 'ls'", ruleShell},
		{"{sh} < x.sh", ruleShell},
		{"{sh} -s", ruleShell},
		{"{sh}", ruleShell},
		{"echo ls | {sh} /dev/stdin", ruleShell},
		{"{sh} /dev/fd/0", ruleShell},
		{"echo ls | {sh} /proc/self/fd/0", ruleShell},
		{"{sh} <(echo ls)", ruleShell},
		{"{sh} <<'EOF'\nls\nEOF", ruleHeredoc},
		{"{sh} script.sh", pass},
		{"{sh} ./x.sh", pass},
		{"{sh} -e script.sh", pass},
		{"{sh} \"$f\"", pass},
		{"{sh} --version", pass},
	}
}

// envForms returns the ways to give env a command text, and ways that look like
// them and do not. {env} is env, with the wrapper before it.
func envForms() []formCase {
	return []formCase{
		{"{env} -S 'ls'", ruleShell},
		{"{env} -vS 'ls'", ruleShell},
		{"{env} -iS 'ls'", ruleShell},
		{"{env} -ivS 'ls'", ruleShell},
		{"{env} -iSls", ruleShell},
		{"{env} -i -S 'ls'", ruleShell},
		{"{env} --split-string='ls'", ruleShell},
		{"{env} --split-string 'ls'", ruleShell},
		{"{env} --split-s='ls'", ruleShell},
		{"{env} -u S ls", pass},
		{"{env} -uS ls", pass},
		{"{env} -C . ls", pass},
		{"{env} -i ls", pass},
		// env reads its options again after an assignment.
		{"{env} X=1 -S 'ls'", ruleShell},
		{"{env} X=1 -vS 'ls'", ruleShell},
		{"{env} X=1 --split-string='ls'", ruleShell},
		{"{env} X=1 --split-string 'ls'", ruleShell},
		{"{env} X=1 Y=2 -S 'ls'", ruleShell},
		{"{env} -i X=1 -S 'ls'", ruleShell},
		{"{env} -i X=1 -vS 'ls'", ruleShell},
		{"{env} X=1 -u Y -S 'ls'", ruleShell},
		{"{env} -i X=1 -u Y Z=2 -S 'ls'", ruleShell},
		{"{env} X=1 -u S ls", pass},
		{"{env} X=1 -i ls", pass},
		{"{env} X=1 -C . ls", pass},
		{"{env} X=1 ls", pass},
		// Other orders of the options with a value, the options with none, and --.
		{"{env} -C . -S 'ls'", ruleShell},
		{"{env} --chdir=. -S 'ls'", ruleShell},
		{"{env} --chdir . -S 'ls'", ruleShell},
		{"{env} -0 -S 'ls'", ruleShell},
		{"{env} -0 X=1 -S 'ls'", ruleShell},
		{"{env} X=1 -0 -S 'ls'", ruleShell},
		{"{env} -C . X=1 -S 'ls'", ruleShell},
		{"{env} X=1 -C . -S 'ls'", ruleShell},
		{"{env} --chdir=. X=1 Y=2 -S 'ls'", ruleShell},
		{"{env} --unset=A -S 'ls'", ruleShell},
		{"{env} --unset A X=1 -S 'ls'", ruleShell},
		{"{env} X=1 --unset=A -S 'ls'", ruleShell},
		{"{env} --unset=A X=1 --split-s='ls'", ruleShell},
		{"{env} X=1 --split-s='ls'", ruleShell},
		// After -- there are no options, but the guard reads the options after
		// the assignments that follow it. env rejects both forms.
		{"{env} -- X=1 -S 'ls'", ruleShell},
		{"{env} X=1 -- -S 'ls'", pass},
		{"{env} -0 ls", pass},
		{"{env} --chdir=. X=1 ls", pass},
		{"{env} --unset=S ls", pass},
		{"{env} X=1 --unset=A ls", pass},
	}
}

// wrapperForms returns plain words behind a wrapper: a destructive command, a
// git command that is not the plain form, and two that pass. {w} is the
// wrapper with the words that it takes first, or nothing.
func wrapperForms() []formCase {
	return []formCase{
		{"{w} rm -rf \"$D\"", ruleDestructive},
		{"{w} git -C /x status", ruleGitForm},
		{"{w} ls", pass},
		{"{w} go test ./...", pass},
	}
}

// timeoutForms returns timeout with its options before its duration, after it,
// and both, with the commands of wrapperForms behind it. {timeout} is timeout
// with the wrapper before it.
func timeoutForms() []formCase {
	return []formCase{
		{"{timeout} 5 -k 1 rm -rf \"$D\"", ruleDestructive},
		{"{timeout} -k 1 5 rm -rf \"$D\"", ruleDestructive},
		{"{timeout} -k 1 5 -s KILL rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 -s KILL -k 1 rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 --kill-after=1 rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 --kill-after 1 --signal KILL rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 --signal=KILL rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 --foreground rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 --preserve-status rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 -v rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 -vk 1 rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 -- rm -rf \"$D\"", ruleDestructive},
		{"{timeout} -s KILL 5 -- rm -rf \"$D\"", ruleDestructive},
		{"{timeout} 5 -k 1 git -C /x status", ruleGitForm},
		{"{timeout} -k 1 5 -s KILL git -C /x status", ruleGitForm},
		{"{timeout} 5 -k 1 ls", pass},
		{"{timeout} -s KILL 5 go test ./...", pass},
		{"{timeout} 5 go test ./...", pass},
		{"{timeout} 5 ls -k 1", pass},
	}
}

// stdinPaths are the paths of the standard input of a process, as the design
// names them: a descriptor, and the proc folder of this process, of a thread,
// of a process by number, and of a task of it.
func stdinPaths() []string {
	return []string{
		"/dev/stdin", "/dev/fd/0", "/dev/fd/3", "/proc/self/fd/0", "/proc/self/fd/3",
		"/proc/thread-self/fd/0", "/proc/1234/fd/0", "/proc/1234/task/1235/fd/0",
	}
}

// stdinForms returns the form, once for each path of stdinPaths, with {path}
// replaced.
func stdinForms(form string) []formCase {
	forms := make([]formCase, 0, len(stdinPaths()))
	for _, path := range stdinPaths() {
		forms = append(forms, formCase{strings.ReplaceAll(form, "{path}", path), ruleShell})
	}
	return forms
}

// sourcePrograms returns the builtins that run a script file in the shell.
func sourcePrograms() []string { return []string{sourceWord, "."} }

// builtinWrappers are the wrappers that a shell lets run a builtin.
func builtinWrappers() []string { return []string{"", "builtin", "command", "time"} }

// sourceForms returns the ways to give source and the dot a script file that is
// the standard input, and ways that look like them and do not. {src} is the
// builtin, with the wrapper before it.
func sourceForms() []formCase {
	return []formCase{
		{"{src} /dev/stdin", ruleShell},
		{"echo ls | {src} /dev/stdin", ruleShell},
		{"{src} /dev/fd/0", ruleShell},
		{"{src} /proc/self/fd/0", ruleShell},
		{"{src} <(echo ls)", ruleShell},
		{"{src} -- /dev/stdin", ruleShell},
		{"{src} ./x.sh", pass},
		{"{src} \"$f\"", pass},
		{"{src} ./x.sh /dev/stdin", pass},
		{"{src} /dev/stdin.sh", pass},
	}
}

// shellOptionForms returns a shell with an option that no table lists, with a
// value word and without one, before -c, a stdin path, a process substitution
// and a script file, and the options that its table lists, which keep their one
// reading. {sh} is the shell, with the wrapper before it.
func shellOptionForms() []formCase {
	return []formCase{
		{"{sh} -Q x -c 'ls'", ruleShell},
		{"{sh} -Q -c 'ls'", ruleShell},
		{"{sh} -ZY x -c 'ls'", ruleShell},
		{"{sh} -Zo x -c 'ls'", ruleShell},
		{"{sh} --zz x -c 'ls'", ruleShell},
		{"{sh} --zz -c 'ls'", ruleShell},
		{"{sh} -Q x /dev/stdin", ruleShell},
		{"{sh} -Q /dev/stdin", ruleShell},
		{"{sh} --zz x /dev/stdin", ruleShell},
		{"{sh} --zz /dev/stdin", ruleShell},
		{"{sh} -Q x <(echo ls)", ruleShell},
		{"{sh} -Q", ruleShell},
		{"{sh} -O extglob /dev/stdin", ruleShell},
		{"{sh} --rcfile x -c 'ls'", ruleShell},
		{"{sh} -Q x script.sh", pass},
		{"{sh} -Q script.sh", pass},
		{"{sh} --zz x script.sh", pass},
		{"{sh} --zz script.sh", pass},
		{"{sh} -o -c script.sh", pass},
		{"{sh} -O -c script.sh", pass},
		{"{sh} --rcfile -c script.sh", pass},
		{"{sh} --init-file -c script.sh", pass},
	}
}

// wrapperOptionForms returns a wrapper with an option that no table lists, with
// a value word and without one, before plain words, a shell with -c, a stdin
// path and a process substitution. {w} is the wrapper, with the words that it
// takes first.
func wrapperOptionForms() []formCase {
	return []formCase{
		{"{w} -Z rm -rf \"$D\"", ruleDestructive},
		{"{w} -Z x rm -rf \"$D\"", ruleDestructive},
		{"{w} -ZY x rm -rf \"$D\"", ruleDestructive},
		{"{w} --zz rm -rf \"$D\"", ruleDestructive},
		{"{w} --zz x rm -rf \"$D\"", ruleDestructive},
		{"{w} -Z x git -C /x status", ruleGitForm},
		{"{w} --zz x git -C /x status", ruleGitForm},
		{"{w} -Z x bash -c 'ls'", ruleShell},
		{"{w} --zz x bash -c 'ls'", ruleShell},
		{"{w} -Z x bash /dev/stdin", ruleShell},
		{"{w} -Z x bash <(echo ls)", ruleShell},
		{"{w} -Z x ls", pass},
		{"{w} --zz x ls", pass},
		{"{w} -Z ls", pass},
	}
}

// valueShortForms and valueLongForms return a short option and a long option
// that a table lists as taking a value. {w} is the wrapper, and {o} the option
// without its dashes. With the option as its value taker, the next word is its
// value, so git behind it is not run in the form that the guard refuses.
// With the option taking no value, that git would be refused, so the third form
// of each fails when a table lacks the option.
func valueShortForms() []formCase {
	return []formCase{
		{"{w} -{o} v rm -rf \"$D\"", ruleDestructive},
		{"{w} -{o}v rm -rf \"$D\"", ruleDestructive},
		{"{w} -{o} git -C /x status", pass},
	}
}

func valueLongForms() []formCase {
	return []formCase{
		{"{w} --{o} v rm -rf \"$D\"", ruleDestructive},
		{"{w} --{o}=v rm -rf \"$D\"", ruleDestructive},
		{"{w} --{o} git -C /x status", pass},
	}
}

// sourceOptionForms returns source and the dot with an option that no table
// lists, with a value word and without one, and the option -p of bash. {src}
// is the builtin, with the wrapper before it.
func sourceOptionForms() []formCase {
	return []formCase{
		{"{src} -Z /dev/stdin", ruleShell},
		{"{src} -Z x /dev/stdin", ruleShell},
		{"{src} --zz x /dev/stdin", ruleShell},
		{"{src} -Z x <(echo ls)", ruleShell},
		{"{src} -p /x /dev/stdin", ruleShell},
		{"{src} -p /x <(echo ls)", ruleShell},
		{"{src} -Z x ./env.sh", pass},
		{"{src} -Z ./env.sh", pass},
		{"{src} --zz x ./env.sh", pass},
		{"{src} -Z x ./env.sh /dev/stdin", pass},
		{"{src} -p /x ./env.sh", pass},
	}
}

// formTemplates returns each group of forms of TestGuardShellForms by its name.
// The test writes them to a golden file, so that a swap of one form for another
// shows, which the count of the cases does not.
func formTemplates() map[string][]formCase {
	return map[string][]formCase{
		"shell":               shellForms(),
		"shell-stdin":         stdinForms("{sh} {path}"),
		"shell-option":        shellOptionForms(),
		"shell-option-stdin":  stdinForms("{sh} -Q x {path}"),
		"env-split":           envForms(),
		"wrapper":             wrapperForms(),
		"wrapper-option":      wrapperOptionForms(),
		"value-short":         valueShortForms(),
		"value-long":          valueLongForms(),
		"timeout":             timeoutForms(),
		sourceWord:            sourceForms(),
		"source-stdin":        stdinForms("{src} {path}"),
		"source-option":       sourceOptionForms(),
		"source-option-stdin": stdinForms("{src} -Z x {path}"),
	}
}

// formsGolden returns the text of the golden file of formTemplates.
func formsGolden(templates map[string][]formCase) []byte {
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(templates)) {
		lines = append(lines, "## "+name)
		for _, c := range templates[name] {
			lines = append(lines, c.want+"\t"+c.form)
		}
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// valueOptionCases returns, for each option that a wrapper table lists as taking
// a value, the forms of valueShortForms or valueLongForms. The -S of env is the
// shell rule of envForms.
func valueOptionCases(lists guardLists, templates map[string][]formCase) []formCase {
	var cases []formCase
	for _, name := range slices.Sorted(maps.Keys(lists.Wrappers)) {
		table := lists.Wrappers[name]
		words := lists.optionWord(name)
		for _, letter := range lists.valueLetters(name) {
			cases = append(cases, replaceAll(templates["value-short"], "{w}", words, "{o}", string(letter))...)
		}
		for _, long := range table.Long {
			cases = append(cases, replaceAll(templates["value-long"], "{w}", words, "{o}", long)...)
		}
	}
	return cases
}

// guardShellFormCases is the number of cases of TestGuardShellForms. Each of the
// 5 shells, with no wrapper and behind each of the 13 wrappers (14 prefixes),
// has the 20 forms of shellForms, the 8 stdin paths, the 22 forms of
// shellOptionForms and the 8 stdin paths with an option. env has the 46 forms of
// envForms behind each prefix. Each of the 14 programs (none, and each wrapper),
// behind each prefix, has the 4 forms of wrapperForms. Each of the 13 wrappers
// has the 14 forms of wrapperOptionForms, and each option of a table that takes
// a value (34 short options without the -S of env, and 21 long) has 3 forms. A
// timeout behind each prefix has the 19 forms of timeoutForms. source and the
// dot, with no wrapper and behind each of the 3 wrappers of builtinWrappers (4
// prefixes), have the 10 forms of sourceForms, the 8 stdin paths, the 11 forms
// of sourceOptionForms and the 8 stdin paths with an option. A new shell,
// wrapper or option of a table changes it.
const guardShellFormCases = 5*14*(20+8+22+8) + 14*46 + 14*14*4 + 13*14 + 3*(34+21) + 14*19 + 2*4*(10+8+11+8)

// TestGuardShellForms checks each shell and each wrapper that the guard lists,
// from the guard script itself, with each way to give a command text: a shell
// refuses each of them and runs a script file, env refuses each form of -S in
// each order of its words, and source and the dot refuse a script file that is
// the standard input. Each wrapper has plain words behind each wrapper, and
// timeout has its options before and after its duration. Each shell, wrapper,
// source and the dot has an option that no table lists, with a value word and
// without one, and each option that a table lists as taking a value has a form
// that fails when the table lacks it. A shell or a wrapper that a change adds
// to a list gets these cases. The forms are in a golden file, so a swap of one
// for another shows.
func TestGuardShellForms(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	testutil.AssertGolden(t, "testdata/guard-shell-forms.golden", formsGolden(formTemplates()))
	cases := generatedForms(t, g)
	inputs := make([]string, len(cases))
	for i, c := range cases {
		inputs[i] = hookInput(t, guardBash, f.worktree, commandInput(c.form))
	}
	results := runBatch(t, g.script, inputs)
	compared := testutil.CountCases(t, guardShellFormCases)
	for i, c := range cases {
		t.Run(c.form, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got, err := results[i].decision()
			if err != nil {
				t.Fatalf("form %q: %v", c.form, err)
			}
			if got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
}

// generatedForms returns the cases of TestGuardShellForms: each form with the
// decision that the design gives it. The lists come from the guard script g.
func generatedForms(t *testing.T, g guardHook) []formCase {
	t.Helper()
	lists := readGuardLists(t, g)
	templates := formTemplates()
	prefixes, builtins, sources := lists.prefixes(), builtinWrappers(), sourcePrograms()
	return slices.Concat(
		expandForms(templates["shell"], "{sh}", lists.Shells, prefixes),
		expandForms(templates["shell-stdin"], "{sh}", lists.Shells, prefixes),
		expandForms(templates["shell-option"], "{sh}", lists.Shells, prefixes),
		expandForms(templates["shell-option-stdin"], "{sh}", lists.Shells, prefixes),
		expandForms(templates["env-split"], "{env}", []string{envProgram}, prefixes),
		expandForms(templates["wrapper"], "{w}", slices.Concat([]string{""}, lists.words()), prefixes),
		expandForms(templates["wrapper-option"], "{w}", lists.optionWords(), []string{""}),
		valueOptionCases(lists, templates),
		expandForms(templates["timeout"], "{timeout}", []string{"timeout"}, prefixes),
		expandForms(templates[sourceWord], "{src}", sources, builtins),
		expandForms(templates["source-stdin"], "{src}", sources, builtins),
		expandForms(templates["source-option"], "{src}", sources, builtins),
		expandForms(templates["source-option-stdin"], "{src}", sources, builtins),
	)
}

// replaceAll returns the forms with each old text of pairs replaced by the new
// text that follows it.
func replaceAll(forms []formCase, pairs ...string) []formCase {
	replacer := strings.NewReplacer(pairs...)
	cases := make([]formCase, 0, len(forms))
	for _, c := range forms {
		cases = append(cases, formCase{replacer.Replace(c.form), c.want})
	}
	return cases
}

// expandForms returns each form for each program behind each prefix, with the
// placeholder replaced by the prefix and the program.
func expandForms(forms []formCase, placeholder string, programs, prefixes []string) []formCase {
	cases := make([]formCase, 0, len(programs)*len(prefixes)*len(forms))
	for _, program := range programs {
		for _, prefix := range prefixes {
			words := strings.TrimSpace(prefix + " " + program)
			for _, c := range forms {
				cases = append(cases, formCase{strings.ReplaceAll(c.form, placeholder, words), c.want})
			}
		}
	}
	return cases
}
