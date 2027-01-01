// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// unknownText is the text that the guard gives a part that it does not know (UNKNOWN).
const unknownText = "\x01"

// valueMaker makes random calls that set and use the variables p, q, r and HOME, and that give
// the function rec their words. They have only builtins, functions and rec, so bash can run them.
type valueMaker struct {
	callMaker

	setters []string
}

func newValueMaker(seed uint64, setters ...string) *valueMaker {
	return &valueMaker{
		//nolint:gosec // G404: the calls must be the same in each run
		dice: rand.New(rand.NewPCG(seed, 0)),
		setters: append([]string{
			"%n=%v", "%n=%v", ": ${%n?}; %n+=%v", "export %n=%v", "declare %n=%v", "%n=%v %m=%w", "typeset %n=%v",
			"export %n", "export %n=%v %m=%w", "HOME=/w", ": ${%n:=j}", ": ${%n=%v}",
		}, setters...),
	}
}

func (m *valueMaker) name() string { return m.pick([]string{"p", "q", "r"}) }

// fill returns form with a variable for each %n and %m, and a value for each %v and %w.
func (m *valueMaker) fill(form string) string {
	return strings.NewReplacer("%n", m.name(), "%m", m.name(), "%v", m.value(), "%w", m.value()).Replace(form)
}

// expansion returns an expansion of a variable in one of its forms.
func (m *valueMaker) expansion() string {
	if m.dice.IntN(5) < 3 {
		return m.fill(m.pick([]string{"$%n", `"$%n"`, "${%n}"}))
	}
	return m.expansionWithText(m.pick([]string{":-", "-", ":+", "+", ":=", "=", ":?"}))
}

func (m *valueMaker) expansionWithText(operator string) string {
	texts := []string{"d", "'x y'", "-v", "$%n", "${%n}/t", "e f", "~/k", `"$%n w"`, "", "u{b,c}"}
	text := strings.ReplaceAll(m.pick(texts), "%n", m.name())
	if operator == ":?" {
		text = "no"
	}
	name := m.pick([]string{"p", "q", "r", "HOME"})
	// Each of them has no value here, and bash cannot give it one.
	if strings.ContainsAny(operator, "-+") && m.dice.IntN(5) == 0 {
		name = m.pick([]string{"1", "@", "*", "!"})
	}
	if m.dice.IntN(2) == 0 {
		return "${" + name + operator + text + "}"
	}
	// In double quotes, bash keeps a quote and a ~ of the text.
	if strings.ContainsAny(text, `'"~`) {
		text = "d"
	}
	return `"${` + name + operator + text + `}"`
}

func (m *valueMaker) value() string {
	if m.dice.IntN(20) < 11 {
		return m.pick([]string{"a", "b/c", "'x y'", "''", `"/s"`, "-r", "x.y", `" e"`, "e' '", "~/h", "a{b,c}d"})
	}
	return strings.ReplaceAll(m.pick([]string{"%s", "%s", "%s/t", "h%s"}), "%s", m.expansion())
}

// use returns a call of rec with one or two words. A command with := or = has one expansion:
// a variable that changes between two words of a command is a limit of the docs.
func (m *valueMaker) use() string {
	words := []string{"rec"}
	for range 1 + m.dice.IntN(2) {
		word := strings.ReplaceAll(m.pick([]string{"%s", "%s", "-%s", "u/%s", "%sw", "--o=%s"}), "%s", m.expansion())
		if len(words) > 1 && regexp.MustCompile(`\w:?=`).MatchString(words[1]+word) {
			break
		}
		words = append(words, word)
	}
	if m.dice.IntN(7) == 0 {
		words = append(words, "~/u")
	}
	return strings.Join(words, " ")
}

// block returns some commands.
func (m *valueMaker) block(depth int) string {
	if depth == 0 || m.dice.IntN(10) < 3 {
		if m.dice.IntN(5) < 3 {
			return m.fill(m.pick(m.setters))
		}
		return m.use()
	}
	form := m.pick([]string{
		"%a; %b", "%a; %b", "if true; then %a; else %b; fi", "if false; then %a; else %b; fi",
		"for %n in %v %w; do %a; %b; done", "( %a; %b )", "{ %a; %b; }", "true && { %a; }; %b",
		"false || { %a; }; %b", "false && { %a; }; %b", "f() { %a; }; f; %b", "%a & wait; %b",
		"g() { %a; }; %b; %c; g", "g() { %a; }; %b; %c; g", "case x in x) %a ;; *) %b ;; esac",
		"while true; do %a; break; done; %b",
	})
	form = m.fill(form)
	first, second := m.block(depth-1), m.block(depth-1)
	return strings.NewReplacer("%a", first, "%b", second, "%c", m.fill(m.pick(m.setters))).Replace(form)
}

func (m *valueMaker) call() string {
	start := m.pick([]string{"p=1 q=2 r=3; ", "p=1; ", "r+=/o; ", ""})
	return start + m.block(2) + "; " + m.block(2) + "; " + m.block(2) + "; " + m.use()
}

// recWords is what one rec gets in a given reading: its texts, and the variables that its
// words use as they are written.
type recWords struct {
	Texts []string `json:"texts"`
	Names []string `json:"names"`
}

// readingsProgram prints, for each call of its input, the words of each rec in each given
// reading, or null when the call is over a limit. A call with no given reading has the words of its
// reading as written.
const readingsProgram = loadGuard + `import re


def texts_of(word):
    chars = [(char, kind not in ("\0", guard.UNKNOWN)) for text, kind in word.parts
             for char in (guard.UNKNOWN if kind == guard.UNKNOWN else text)]
    return ["".join("/home/x" if at == 0 and pair == ("~", True) else pair[0] for at, pair in enumerate(made))
            for made in guard.brace_words(chars)]


def readings(call):
    guard.Work.done, commands, start = 0, guard.parse(call), {"HOME": ["/home/x"]}
    texts = [" ".join(text for w in c.written for text, kind in w.parts if kind == guard.UNKNOWN) for c in commands]
    names = [sorted(set(re.findall(r"\$\{?(\w+)", text))) for text in texts]
    try:
        given = list(guard.given_readings(commands, start, guard.variable_values(commands, start)))
    except guard.Refusal:
        return None
    return [{"texts": [t for word in command.words[1:] for t in texts_of(word)], "names": used}
            for reading in given or [commands] for command, used in zip(reading, names)
            if command.words and command.words[0].value == "rec"]


print(json.dumps([readings(call) for call in json.load(sys.stdin)]))
`

// recFunction prints the words that rec gets.
const recFunction = `rec() { [ $# = 0 ] || printf '\037%s' "$@"; printf '\036'; }
`

// recWordsOfBash returns the words that each rec of each call gets in bash. bash stops at a
// variable that is not set, because the docs name such a variable as not known.
func recWordsOfBash(t *testing.T, calls []string) [][][]string {
	t.Helper()
	var script strings.Builder
	for _, call := range calls {
		fmt.Fprintf(&script, "(set -u; eval %s); printf '\\035'\n", singleQuoted(call))
	}
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile")
	bash.Env, bash.Stdin = []string{"PATH=/nowhere", "HOME=/home/x"}, strings.NewReader(recFunction+script.String())
	out, err := startedOutput(t, bash)
	if err != nil {
		t.Fatal(err)
	}
	groups := strings.Split(string(out), "\x1d")
	if len(groups) != len(calls)+1 {
		t.Fatalf("bash ran %d calls, want %d", len(groups)-1, len(calls))
	}
	found := make([][][]string, len(calls))
	for i := range calls {
		lists := strings.Split(groups[i], "\x1e")
		for _, list := range lists[:len(lists)-1] {
			found[i] = append(found[i], strings.Split(list, "\x1f")[1:])
		}
	}
	return found
}

// recordedCalls runs call in folder with recorders in place of its programs, but flock runs its
// text. It returns each command that ran as text, with its arguments in quotes.
func recordedCalls(t *testing.T, call, folder, home string) []string {
	t.Helper()
	dir, recorder := t.TempDir(), testutil.Testdata(t, "recorder.sh")
	record, flock := filepath.Join(dir, "record"), filepath.Join(dir, "flock")
	// The bash of the test, and not /bin/bash, which is bash 3.2 on macOS.
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	script := []byte("#!/bin/sh\nexec " + singleQuoted(bash) + " -c \"$3\"\n")
	err = os.WriteFile(flock, script, 0o700) //nolint:gosec // G306: a program
	if err != nil {
		t.Fatal(err)
	}
	path := programPath(t, map[string]string{"cat": recorder, "grep": recorder, "tee": recorder, "flock": flock})
	out := runBash(t, folder, []string{"PATH=" + path, "HOME=" + home, "REC=" + record}, call)
	data, err := os.ReadFile(record) //nolint:gosec // G304: a file of the test
	if err != nil {
		t.Fatalf("%s: no program ran: %v\n%s", call, err, out)
	}
	programs := ranPrograms(data)
	texts := make([]string, 0, len(programs))
	for _, program := range programs {
		texts = append(texts, "(cd "+singleQuoted(program.folder)+" && "+program.plain("")+")")
	}
	return texts
}

// TestGuardValuesNotCovered runs each line of the list "Values that the guard does not know" of the
// docs, with programs that only write down their arguments. The guard passes the line, and refuses one
// of the commands that bash made of it as text.
func TestGuardValuesNotCovered(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 4, 4)
	f := newValuesFixture(t)
	own, home := f.expand("{own}"), f.expand("{home}")
	mkdirs(t, filepath.Join(own, ".claude"))
	writeFile(t, filepath.Join(own, "-r"), "x\n")
	writeFile(t, filepath.Join(home, ".claude", "set.sh"), "o=-r\n")
	compared := testutil.CountCases(t, 32)
	for _, form := range listedForms(t, "**Values that the guard does not know** (") {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			defer compared()
			texts := recordedCalls(t, form, own, home)
			decisions := f.decide(t, f.guards[memberDev], "{own}", append([]string{form}, texts...))
			if decisions[0] != pass {
				t.Errorf("decision = %q, want %q", decisions[0], pass)
			}
			if !slices.ContainsFunc(decisions[1:], func(decision string) bool { return decision != pass }) {
				t.Errorf("bash runs %q: decisions = %q, want a refusal", texts, decisions[1:])
			}
		})
	}
}

// valueSources is what the text of a call says about its variables, and not what the guard
// reads: the variables that the value of each one needs, and the ones with a value from $( ).
type valueSources struct {
	needs   map[string][]string
	unknown []string
}

// sourcesOf reads the sources of call.
func sourcesOf(call string) valueSources {
	const (
		braces   = `\$\{(?:[^{}]|\{[^{}]*\})*\}`
		assigned = `(?:\$\([^)]*\)|` + braces + `|'[^']*'|"(?:` + braces + `|[^"])*"|[^\s;'"])*`
	)
	used := regexp.MustCompile(`\$\{?(\w+)`)
	found := valueSources{needs: map[string][]string{}}
	add := func(name, text string) {
		for _, match := range used.FindAllStringSubmatch(text, -1) {
			found.needs[name] = append(found.needs[name], match[1])
		}
	}
	for _, at := range regexp.MustCompile(`(?:^|[^\w$])(\w+)(\+?)=`).FindAllStringSubmatchIndex(call, -1) {
		name, text := call[at[2]:at[3]], regexp.MustCompile("^"+assigned).FindString(call[at[1]:])
		if strings.HasPrefix(text, "$(") {
			found.unknown = append(found.unknown, name)
		}
		add(name, text)
		if at[4] != at[5] {
			found.needs[name] = append(found.needs[name], name)
		}
	}
	for _, match := range regexp.MustCompile(`for (\w) in (.*?); do`).FindAllStringSubmatch(call, -1) {
		add(match[1], match[2])
	}
	for _, match := range regexp.MustCompile(`\$\{(\w+):?=((?:[^{}]|\{[^{}]*\})*)\}`).FindAllStringSubmatch(call, -1) {
		add(match[1], match[2])
	}
	return found
}

// reach returns names and each variable that their values need, also through others.
func (s valueSources) reach(names []string) []string {
	var found []string
	left := slices.Clone(names)
	for len(left) > 0 {
		name := left[0]
		left = left[1:]
		if !slices.Contains(found, name) {
			found = append(found, name)
			left = append(left, s.needs[name]...)
		}
	}
	return found
}

// canBeUnknown reports whether words can give args because of a variable of words that has a
// value from $( ), when each unknown part can be any text.
func (s valueSources) canBeUnknown(words recWords, args []string) bool {
	fromProgram := func(name string) bool { return slices.Contains(s.unknown, name) }
	if !slices.ContainsFunc(s.reach(words.Names), fromProgram) {
		return false
	}
	pattern := strings.ReplaceAll(regexp.QuoteMeta(strings.Join(words.Texts, " ")), unknownText, ".*")
	return regexp.MustCompile("(?s)^" + pattern + "$").MatchString(strings.Join(args, " "))
}

// builtInPasses reports whether a variable of words needs its own value, in a call that can
// run its commands more than one time. The docs name this limit.
func (s valueSources) builtInPasses(call string, words recWords) bool {
	again := strings.Contains(call, "for ") || strings.Contains(call, "() {")
	return again && slices.ContainsFunc(s.reach(words.Names), func(name string) bool {
		return slices.Contains(s.reach(s.needs[name]), name)
	})
}

// valueCount counts the lists of words that bash gives rec: those that a given reading has,
// the two known limits, and the others. over counts the calls over a limit, and calls has some
// of the wrong ones.
type valueCount struct {
	agrees, unknown, passes, wrong, over int
	calls                                []string
}

// add counts args, the words that bash gives a rec of call, with the words of each given
// reading.
func (c *valueCount) add(call string, given []recWords, args []string) {
	if slices.ContainsFunc(given, func(w recWords) bool { return slices.Equal(w.Texts, args) }) {
		c.agrees++
		return
	}
	sources := sourcesOf(call)
	switch {
	case slices.ContainsFunc(given, func(w recWords) bool { return sources.canBeUnknown(w, args) }):
		c.unknown++
	case slices.ContainsFunc(given, func(w recWords) bool { return sources.builtInPasses(call, w) }):
		c.passes++
	default:
		c.wrong++
		if len(c.calls) < 10 {
			c.calls = append(c.calls, call)
		}
	}
}

// compareValues compares the given readings of g for calls with bash. name is the name of its subtest.
func compareValues(t *testing.T, name string, g guardHook, calls []string) valueCount {
	t.Helper()
	given := inParts(t, name, calls, func(t *testing.T, calls []string) [][]recWords {
		t.Helper()
		var given [][]recWords
		askGuard(t, g, readingsProgram, calls, &given)
		return given
	})
	var count valueCount
	for i, lists := range recWordsOfBash(t, calls) {
		if given[i] == nil {
			count.over++
			continue
		}
		for _, args := range lists {
			count.add(calls[i], given[i], args)
		}
	}
	return count
}

// valueCalls returns count random calls, each with start in front.
func valueCalls(m *valueMaker, count int, start string) []string {
	calls := make([]string, count)
	for i := range calls {
		calls[i] = start + m.call()
	}
	return calls
}

// TestGuardHomeAgreesWithBash checks with bash that a ~ is the home folder only at the start of a value, and not behind
// an empty quoted part.
func TestGuardHomeAgreesWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	count := compareValues(t, "home", layoutGuard(t, t.TempDir(), memberDev), []string{
		`p=~/h; rec "$p"`, `p=""~/h; rec "$p"`, `p=''~/h; rec "$p"`, `p=a~/h; rec "$p"`, `p=a""~/h; rec "$p"`,
	})
	if count.agrees != 5 || count.wrong > 0 {
		t.Errorf("%+v, want 5 lists that agree", count)
	}
}

// checkParts reports a part that too few of the random calls have.
func checkParts(t *testing.T, calls []string) {
	t.Helper()
	for _, way := range []string{
		"for ", "+=", "export ", ":=", ":-", "${1", "${@", "HOME=", "${HOME", "~/", "g() {", "''", "$(echo",
	} {
		if found := strings.Count(strings.Join(calls, "\n"), way); found < 90 {
			t.Errorf("the calls have %q %d times, want at least 90", way, found)
		}
	}
	home := 0
	for _, call := range calls {
		if strings.Contains(call, "${HOME") && strings.Contains(call, "~/") {
			home++
		}
	}
	t.Logf("%d calls have HOME with an operator and a ~", home)
	if home < 300 {
		t.Errorf("%d calls have HOME with an operator and a ~, want at least 300", home)
	}
}

// TestGuardValuesAgreeWithBash gives bash random calls, and compares the words of a command
// with the given readings of the guard: one of them must have the words that bash gives. Two
// limits of the docs are excused and counted: a variable of the word with a value from a program,
// and a value that a loop or a function builds in more than one pass.
//
// The control calls have a value from a program too, but for a variable that no word uses, so
// it excuses nothing. A guard that does not know the value of += must fail on them.
func TestGuardValuesAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	g := layoutGuard(t, t.TempDir(), memberDev)
	calls := valueCalls(newValueMaker(randomSeed, "%n=$(echo k)"), 1500, "")
	count := compareValues(t, "calls", g, calls)
	t.Logf("%+v", count)
	if count.wrong > 0 || count.agrees < 1500 || count.unknown < 50 ||
		count.unknown > 200 || count.passes > 15 || count.over > 300 {
		t.Errorf("%+v, want no wrong list, many that agree and few excuses", count)
	}
	checkParts(t, calls)
	control := valueCalls(newValueMaker(randomSeed), 500, "u=$(echo k); ")
	count = compareValues(t, "control", g, control)
	t.Logf("control: %+v", count)
	if count.wrong > 0 || count.unknown > 0 || count.agrees < 500 {
		t.Errorf("the control calls have %+v, want no wrong and no unknown list", count)
	}
	bad := changedGuard(t, g, "found.append(None if GLOB.search(text) else text)", "found.append(None)")
	count = compareValues(t, "no value known", bad, control)
	if count.wrong < 100 || count.unknown > 0 {
		t.Errorf("a guard that knows no value has %+v on the control calls, want wrong lists with no excuse", count)
	}
}
