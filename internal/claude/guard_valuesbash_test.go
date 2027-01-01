// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// unknownText is the text that the guard gives a part that it does not know (UNKNOWN).
const unknownText = "\x01"

// processHome is the HOME of the environment of bash in the calls, and of the guard (texts_of and start of
// readingsProgram).
const processHome = "/home/x"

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
	bash.Env = []string{"PATH=/nowhere", "HOME=" + processHome}
	bash.Stdin = strings.NewReader(recFunction + script.String())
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
// the two known limits, those that only a ~ with the old home explains, and the others. over
// counts the calls over a limit, and calls has some of the wrong ones.
type valueCount struct {
	agrees, unknown, passes, tilde, wrong, over int
	calls                                       []string
}

// add counts args, the words that bash gives a rec of call, with the words of each given
// reading. homeless has the readings of tildeReadings when a ~ of bash does not follow HOME,
// and is nil when it does.
func (c *valueCount) add(call string, given, homeless []recWords, args []string) {
	same := func(w recWords) bool { return slices.Equal(w.Texts, args) }
	if slices.ContainsFunc(given, same) {
		c.agrees++
		return
	}
	sources := sourcesOf(call)
	switch {
	case slices.ContainsFunc(given, func(w recWords) bool { return sources.canBeUnknown(w, args) }):
		c.unknown++
	case slices.ContainsFunc(given, func(w recWords) bool { return sources.builtInPasses(call, w) }):
		c.passes++
	case slices.ContainsFunc(homeless, same):
		c.tilde++
	default:
		c.wrong++
		if len(c.calls) < 10 {
			c.calls = append(c.calls, call)
		}
	}
}

// readingsOf returns the given readings of g for calls. name is the name of its subtest.
func readingsOf(t *testing.T, name string, g guardHook, calls []string) [][]recWords {
	t.Helper()
	return inParts(t, name, calls, func(t *testing.T, calls []string) [][]recWords {
		t.Helper()
		var given [][]recWords
		askGuard(t, g, readingsProgram, calls, &given)
		return given
	})
}

// tildeReadings returns the given readings of g for calls with each ~ as the home of the process, as in a bash whose
// ~ does not follow HOME: a copy of g marks each place where a ~ gives HOME, also through a variable.
func tildeReadings(t *testing.T, name string, g guardHook, calls []string) [][]recWords {
	t.Helper()
	const mark = "\x02"
	marked := changedGuard(t, g, `home_text = choice["HOME"] if isinstance(choice["HOME"], str) else ""`,
		`home_text = "\x02"`)
	found := readingsOf(t, name, marked, calls)
	for _, readings := range found {
		for _, words := range readings {
			for i, text := range words.Texts {
				words.Texts[i] = strings.ReplaceAll(text, mark, processHome)
			}
		}
	}
	return found
}

// tildeFollowsHome reports whether a ~ of bash gives the HOME that a call set. A ~ of bash can keep the HOME of the
// environment of the process.
func tildeFollowsHome(t *testing.T) bool {
	t.Helper()
	const set = "/w"
	out := runBash(t, "", []string{"PATH=/nowhere", "HOME=" + processHome}, "HOME="+set+"; echo ~")
	switch string(out) {
	case set + "\n":
		return true
	case processHome + "\n":
		return false
	}
	t.Fatalf("a ~ after HOME=%s is %q", set, out)
	return false
}

// oldReadings gives, for each call, the readings of g that excuse a list of bash for a ~ with the old home.
type oldReadings func(t *testing.T, name string, g guardHook, calls []string) [][]recWords

// noReadings gives no reading, so nothing is excused.
func noReadings(_ *testing.T, _ string, _ guardHook, calls []string) [][]recWords {
	return make([][]recWords, len(calls))
}

// oldHome returns noReadings when the ~ of bash follows HOME, and tildeReadings when it does not.
func oldHome(t *testing.T) oldReadings {
	t.Helper()
	if tildeFollowsHome(t) {
		return noReadings
	}
	return tildeReadings
}

// compareValues compares the given readings of g for calls with bash. old gives the readings of a ~ with the old
// home, and name is the name of the subtest.
func compareValues(t *testing.T, name string, old oldReadings, g guardHook, calls []string) valueCount {
	t.Helper()
	given := readingsOf(t, name, g, calls)
	homeless := old(t, name+" with the home of the process", g, calls)
	var count valueCount
	for i, lists := range recWordsOfBash(t, calls) {
		if given[i] == nil {
			count.over++
			continue
		}
		for _, args := range lists {
			count.add(calls[i], given[i], homeless[i], args)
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

// TestGuardExcusesOnlyATildeThatKeepsTheHome checks the excuse for a bash whose ~ does not follow HOME. A list is
// excused when a given reading has it with each ~ as the home of the process, and no $HOME as that folder. With a
// bash whose ~ follows HOME, there is no such reading, and nothing is excused.
func TestGuardExcusesOnlyATildeThatKeepsTheHome(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	g := layoutGuard(t, t.TempDir(), memberDev)
	const oldU, kept = processHome + "/u", "/w/z" // The word of a ~ with the old home, and a word with no ~.
	calls := []string{
		`HOME=/w; rec ~/u "$HOME" /w/z`, `HOME=/w; p=~/h; rec "$p" "$HOME" ~/u`, `HOME=/w; rec "$HOME" ${q-~/k}`,
		`rec ~/u`,
	}
	given := readingsOf(t, "given", g, calls)
	homeless := tildeReadings(t, "homeless", g, calls)
	compared := testutil.CountCases(t, 9)
	for _, c := range []struct {
		call            int
		args            []string
		excused, agrees int
	}{
		{0, []string{oldU, "/w", kept}, 1, 0},
		{1, []string{"/home/x/h", "/w", oldU}, 1, 0},
		{2, []string{"/w", "/home/x/k"}, 1, 0},
		{0, []string{"/w/u", "/w", kept}, 0, 1},
		{3, []string{oldU}, 0, 1},
		{0, []string{oldU, "/w", "/home/x/z"}, 0, 0}, // The word /w/z is no ~.
		{0, []string{"/home/x/v", "/w", kept}, 0, 0}, // No ~ gives this word.
	} {
		var count valueCount
		count.add(calls[c.call], given[c.call], homeless[c.call], c.args)
		compared()
		want := valueCount{agrees: c.agrees, tilde: c.excused, wrong: 1 - c.agrees - c.excused}
		count.calls = nil
		if !reflect.DeepEqual(count, want) {
			t.Errorf("%q of %s: %+v, want %+v", c.args, calls[c.call], count, want)
		}
	}
	// oldHome gives readings only for a bash whose ~ does not follow HOME.
	if got := oldHome(t)(t, "old home", g, calls); (got[0] == nil) != tildeFollowsHome(t) {
		t.Errorf("the readings of the old home are %v, with a ~ that follows HOME: %t", got[0], tildeFollowsHome(t))
	}
	// A guard that forgets the HOME of the start is wrong on these calls, in each bash. compareValues excuses that
	// only with the readings of the old home.
	forgets := changedGuard(t, g, "{name: list(values) for name, values in start.items()}", "{}")
	calls = []string{`(HOME=/w); rec ~/u`, `(HOME=/w); rec ~/v`, `(HOME=/w); rec ~`, `(HOME=/w); rec x ~/u`}
	for name, c := range map[string]struct {
		old  oldReadings
		want valueCount
	}{
		"no readings":  {noReadings, valueCount{wrong: 4}},
		"the old home": {tildeReadings, valueCount{tilde: 4}},
	} {
		count := compareValues(t, name, c.old, forgets, calls)
		compared()
		count.calls = nil
		if !reflect.DeepEqual(count, c.want) {
			t.Errorf("%s: %+v, want %+v", name, count, c.want)
		}
	}
}

// TestGuardHomeAgreesWithBash checks with bash that a ~ is the home folder only at the start of a value, and not behind
// an empty quoted part.
func TestGuardHomeAgreesWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	count := compareValues(t, "home", noReadings, layoutGuard(t, t.TempDir(), memberDev), []string{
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
// and a value that a loop or a function builds in more than one pass. With a bash whose ~ does
// not follow HOME, a ~ with the old home is excused and counted too (tildeReadings).
//
// The control calls have a value from a program too, but for a variable that no word uses, so
// it excuses nothing. A guard that does not know the value of += must fail on them.
func TestGuardValuesAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const oldHomes = 10 // The lists that a ~ with the old home excuses, at most.
	old := oldHome(t)
	g := layoutGuard(t, t.TempDir(), memberDev)
	calls := valueCalls(newValueMaker(randomSeed, "%n=$(echo k)"), 1500, "")
	count := compareValues(t, "calls", old, g, calls)
	t.Logf("%+v", count)
	if count.wrong > 0 || count.agrees < 1500 || count.unknown < 50 ||
		count.unknown > 200 || count.passes > 15 || count.tilde > oldHomes || count.over > 300 {
		t.Errorf("%+v, want no wrong list, many that agree and few excuses", count)
	}
	checkParts(t, calls)
	control := valueCalls(newValueMaker(randomSeed), 500, "u=$(echo k); ")
	count = compareValues(t, "control", old, g, control)
	t.Logf("control: %+v", count)
	if count.wrong > 0 || count.unknown > 0 || count.tilde > oldHomes || count.agrees < 500 {
		t.Errorf("the control calls have %+v, want no wrong and no unknown list", count)
	}
	bad := changedGuard(t, g, "found.append(None if GLOB.search(text) else text)", "found.append(None)")
	count = compareValues(t, "no value known", old, bad, control)
	if count.wrong < 100 || count.unknown > 0 {
		t.Errorf("a guard that knows no value has %+v on the control calls, want wrong lists with no excuse", count)
	}
}
