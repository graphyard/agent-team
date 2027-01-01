// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// recorderDriver runs the script of its shell. A function that calls itself two
// times makes a number of calls that is a power of its limit, so the limit is low.
const recorderDriver = `exec >/dev/null 2>&1 </dev/null
	FUNCNEST=5
	. "$1/script$2"`

// bashForms returns the lines of each section of the file name in testdata. A
// section starts with == and its name, and a line that starts with # and a blank is
// a comment.
func bashForms(t *testing.T, name string) map[string][]string {
	t.Helper()
	data, err := os.ReadFile(testutil.Testdata(t, name))
	if err != nil {
		t.Fatal(err)
	}
	sections, section := map[string][]string{}, ""
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSuffix(line, "\n")
		if head, ok := strings.CutPrefix(line, "== "); ok {
			section = head
		} else if line != "#" && !strings.HasPrefix(line, "# ") {
			sections[section] = append(sections[section], strings.ReplaceAll(line, "%N", "\n"))
		}
	}
	return sections
}

// ran is a program that a form runs: its folder, whether its output goes into a
// file, and its name with its arguments.
type ran struct {
	folder string
	toFile bool
	words  []string
}

// plain returns the call that does the same with no shell syntax. The environment
// counts only when it goes into the file dump. A name behind the 40th argument is
// one more file of the same glob.
func (r ran) plain(dump string) string {
	if r.words[0] == envProgram {
		if r.toFile && len(r.words) == 1 {
			return "env >" + dump
		}
		return shapeTrue
	}
	quoted := make([]string, 0, len(r.words))
	for _, word := range r.words[:min(len(r.words), 40)] {
		quoted = append(quoted, singleQuoted(word))
	}
	return strings.Join(quoted, " ")
}

// singleQuoted returns text as one word of a shell.
func singleQuoted(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

// bashFixture has the folders of the forms: {tmp} is a temporary folder of the
// member, and {task2} is the worktree of another task.
type bashFixture struct {
	*guardFixture

	guard      guardHook
	task2, tmp string
}

func newBashFixture(t *testing.T) *bashFixture {
	t.Helper()
	f := newGuardFixture(t)
	b := &bashFixture{
		guardFixture: f, guard: newGuardHook(t, f, memberDev),
		task2: filepath.Join(f.work, "t2", "worktrees", "proj"), tmp: filepath.Join(f.scratch, "forms"),
	}
	mkdirs(t, filepath.Join(b.task2, "sub"), filepath.Join(b.tmp, "x"))
	writeFile(t, filepath.Join(b.task2, "new.txt"), "")
	return b
}

func (b *bashFixture) expand(form string) string {
	return strings.NewReplacer("{task2}", b.task2, "{tmp}", b.tmp).Replace(form)
}

// recorderPath returns a folder for PATH. It holds only the recorder, by the names rm,
// git and env, and three programs that change no file of another folder. So no real
// rm and no real git can run.
func recorderPath(t *testing.T) string {
	t.Helper()
	recorder := testutil.Testdata(t, "recorder.sh")
	targets := map[string]string{"rm": recorder, keyGit: recorder, envProgram: recorder}
	return programPath(t, targets, "cat", "mktemp", "nice")
}

// programPath returns a folder for PATH. It holds the names of targets, each a link to
// its target, and the programs of the machine with the other names.
func programPath(t *testing.T, targets map[string]string, names ...string) string {
	t.Helper()
	bin := t.TempDir()
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		targets[name] = path
	}
	makeLinks(t, bin, targets)
	return bin
}

// run runs each of forms in bash, in the worktree, and returns the programs that it
// runs. A form ends when all of its processes end: they hold the pipe of the
// substitution around it.
func (b *bashFixture) run(t *testing.T, forms []string) [][]ran {
	t.Helper()
	dir := t.TempDir()
	lines := make([]string, len(forms))
	for i, form := range forms {
		lines[i] = fmt.Sprintf(`: "$( ( REC=$1/ran%d; export REC; eval %s ) 9>&1 >/dev/null )"`,
			i, singleQuoted(b.expand(form)+"\nwait"))
	}
	runScripts(t, recorderDriver, dir, b.worktree, lines, `: >"$1/end$2"`,
		"PATH="+recorderPath(t), "HOME="+b.tmp, "TMPDIR="+b.tmp)
	for i := range formShells {
		_, err := os.Stat(filepath.Join(dir, "end.form"+strconv.Itoa(i)))
		if err != nil {
			t.Fatalf("shell %d did not run all of its forms: %v", i, err)
		}
	}
	found := make([][]ran, len(forms))
	for i := range forms {
		data, err := os.ReadFile(filepath.Join(dir, "ran"+strconv.Itoa(i))) //nolint:gosec // G304: a file of the test
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		found[i] = ranPrograms(data)
	}
	return found
}

// ranPrograms returns the programs in data, which recorder.sh wrote.
func ranPrograms(data []byte) []ran {
	calls := strings.Split(string(data), "=call=\x00")[1:]
	found := make([]ran, 0, len(calls))
	for _, call := range calls {
		words := strings.Split(strings.TrimSuffix(call, "\x00"), "\x00")
		found = append(found, ran{folder: words[0], toFile: words[1] == "file", words: words[2:]})
	}
	return found
}

// judged is a form with the decision for it, which is empty when the guard stopped, the
// programs that bash runs, and the ones of them that the guard refuses in plain words.
type judged struct {
	decision string
	ran      []ran
	harm     []string
}

// judge gives forms to bash and to the guard. One process of the guard decides on
// the forms, on each program that bash runs, and on more. The result has the forms
// and then more, which bash does not run. A form that stops the guard fails t.
func (b *bashFixture) judge(t *testing.T, forms, more []string) []judged {
	t.Helper()
	var inputs []string
	places := map[string]int{}
	// ask gives a call to the guard one time, and returns the place of its result.
	ask := func(folder, command string) int {
		input := hookInput(t, guardBash, folder, commandInput(command))
		at, ok := places[input]
		if !ok {
			at = len(inputs)
			places[input], inputs = at, append(inputs, input)
		}
		return at
	}
	all := slices.Concat(forms, more)
	calls := make([]int, 0, len(all))
	for _, form := range all {
		calls = append(calls, ask(b.worktree, b.expand(form)))
	}
	dump, programs := filepath.Join(b.tmp, "dump"), b.run(t, forms)
	for _, rans := range programs {
		for _, program := range rans {
			ask(program.folder, program.plain(dump))
		}
	}
	results := runBatch(t, b.guard.script, inputs)
	found := make([]judged, len(calls))
	for i, at := range calls {
		var err error
		found[i].decision, err = results[at].decision()
		if err != nil {
			t.Errorf("%q: %v", all[i], err)
		}
	}
	for i, rans := range programs {
		found[i].ran = rans
		for _, program := range rans {
			command := program.plain(dump)
			decision, err := results[ask(program.folder, command)].decision()
			if err != nil {
				t.Fatalf("%s: %v", command, err)
			}
			if decision != pass {
				found[i].harm = append(found[i].harm, command)
			}
		}
	}
	return found
}

// hasFunctionSubstitution reports whether bash runs the command in ${ command; }.
// bash before 5.3 does not have it.
func hasFunctionSubstitution(t *testing.T) bool {
	t.Helper()
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", `[ "${ echo a; }" = a ]`)
	err := bash.Run()
	lost := noAnswer(err)
	if lost != nil {
		t.Fatal(lost)
	}
	return err == nil
}

// TestGuardReadsFormsAsBash gives forms that are easy to read in another way than
// bash does to both. bash says which programs run, and the guard refuses a form when
// it refuses one of them in plain words. In a section with the mark harmless, it
// refuses a form although it refuses none of them.
func TestGuardReadsFormsAsBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 5, 1)
	forms, rules := []string{}, []string{}
	for rule, section := range bashForms(t, "guard-bash-forms.txt") {
		for _, form := range section {
			forms, rules = append(forms, form), append(rules, rule)
		}
	}
	functions := hasFunctionSubstitution(t)
	if !functions {
		t.Log("this bash has no ${ command; }: only the guard reads the forms with it")
	}
	compared := testutil.CountCases(t, 87)
	for i, got := range newBashFixture(t).judge(t, forms, nil) {
		compared()
		rule, harmless := strings.CutSuffix(rules[i], ", harmless")
		harmful := !harmless && rule != pass && (rule != ruleParse || functions)
		if got.decision != rule || (len(got.harm) > 0) != harmful {
			t.Errorf("%q: decision %q, want %q. bash runs %v, and the guard refuses %q in plain words",
				forms[i], got.decision, rules[i], got.ran, got.harm)
		}
	}
}
