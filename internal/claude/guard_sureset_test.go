// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The parts of a shape: the assignment of D, the recursive rm of D, and two
// commands that decide what bash skips.
const (
	shapeSet  = "{set}"
	shapeRm   = "{rm}"
	shapeTrue = "true"
	shapeFail = "false"
)

// shapeCommands returns each order of count commands: the assignment, the rm
// after it, and each choice of the two others in the other places.
func shapeCommands(count int) [][]string {
	orders := [][]string{{}}
	for range count {
		var longer [][]string
		for _, order := range orders {
			for _, part := range []string{shapeSet, shapeRm, shapeTrue, shapeFail} {
				if part == shapeSet && slices.Contains(order, shapeSet) ||
					part == shapeRm && (slices.Contains(order, shapeRm) || !slices.Contains(order, shapeSet)) {
					continue
				}
				longer = append(longer, append(slices.Clip(order), part))
			}
		}
		orders = longer
	}
	return slices.DeleteFunc(orders, func(order []string) bool { return !slices.Contains(order, shapeRm) })
}

// joinShape returns commands, joined by each choice of the operators.
func joinShape(commands []string) []string {
	texts := []string{commands[0]}
	for _, command := range commands[1:] {
		longer := make([]string, 0, 6*len(texts))
		for _, text := range texts {
			for _, operator := range []string{"; ", "\n", andThen, " || ", " | ", inBackground} {
				longer = append(longer, text+operator+command)
			}
		}
		texts = longer
	}
	return texts
}

// shapes returns each shape of a call with count commands, plain and with a
// subshell or a group around each run of them.
func shapes(count int) []string {
	var found []string
	for _, commands := range shapeCommands(count) {
		found = append(found, joinShape(commands)...)
		for first := range commands {
			for last := first; last < count; last++ {
				for _, group := range [][2]string{{"( ", " )"}, {"{ ", "; }"}} {
					grouped := append([]string{}, commands...)
					grouped[first] = group[0] + grouped[first]
					grouped[last] += group[1]
					found = append(found, joinShape(grouped)...)
				}
			}
		}
	}
	return found
}

// setDriver runs the script of its shell. rec takes the place of rm: it removes
// nothing, and writes down the number of the form and its last argument.
const setDriver = `exec 3>"$1/out$2" >/dev/null </dev/null
	rec() { printf '%s %s\n' "$form" "${!#}" >&3; }
	. "$1/script$2"`

// recorded runs each of forms in bash, each in a subshell of its own, and returns
// the last argument of each rec of it. A form with none did not run rec.
func recorded(t *testing.T, forms []string) [][]string {
	t.Helper()
	dir := t.TempDir()
	lines := make([]string, len(forms))
	for i, form := range forms {
		// eval keeps a syntax error in its form.
		lines[i] = "form=" + strconv.Itoa(i) + "\n( eval " + singleQuoted(form) + "\nwait )"
	}
	cwd := filepath.Join(dir, "cwd")
	mkdirs(t, cwd)
	writeFile(t, filepath.Join(cwd, "D"), "")
	runScripts(t, setDriver, dir, cwd, lines, "form=end\nrec end")
	found, ended := make([][]string, len(forms)), 0
	for i := range formShells {
		//nolint:gosec // G304: a file of the test
		data, err := os.ReadFile(filepath.Join(dir, "out.form"+strconv.Itoa(i)))
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(data)) {
			number, arg, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
			if number == "end" {
				ended++
				continue
			}
			at, err := strconv.Atoi(number)
			if err != nil {
				t.Fatal(err)
			}
			found[at] = append(found[at], arg)
		}
	}
	if ended != formShells {
		t.Fatalf("%d of %d shells ran all of their forms", ended, formShells)
	}
	return found
}

// manyDecisions is commandDecisions with formShells processes, for the developer.
func manyDecisions(t *testing.T, commands []string) []string {
	t.Helper()
	f := newGuardFixture(t)
	return splitDecisions(t, newGuardHook(t, f, memberDev), f.worktree, commands)
}

// splitDecisions is commandDecisions of g in the folder cwd, with formShells processes. Each
// command goes to the guard as it is: a \r at its start is a part of its first word. When one
// of these processes gives no decisions, the test stops.
func splitDecisions(t *testing.T, g guardHook, cwd string, commands []string, extraEnv ...string) []string {
	t.Helper()
	found := make([]string, len(commands))
	size := len(commands)/formShells + 1
	var group sync.WaitGroup
	for start := 0; start < len(commands); start += size {
		end := min(start+size, len(commands))
		group.Go(func() {
			copy(found[start:end], commandDecisions(t, g, cwd, strings.Clone, commands[start:end], extraEnv...))
		})
	}
	group.Wait()
	// The Fatalf of a failed process ended its own goroutine only.
	if slices.Contains(found, "") {
		t.FailNow()
	}
	return found
}

// TestSplitDecisionsStopsAfterAFailedRun gives splitDecisions a guard that does not run. The
// test stops there: it reads no decision of a run that gave none.
func TestSplitDecisionsStopsAfterAFailedRun(t *testing.T) {
	const name, script, went = "TestSplitDecisionsStopsAfterAFailedRun", "AGENT_TEAM_GUARD_SCRIPT", "it went on"
	if path := testutil.ChildValue(script); path != "" {
		splitDecisions(t, guardHook{script: path}, t.TempDir(), []string{"true"})
		t.Error(went)
		return
	}
	t.Parallel()
	out, passed := testutil.RunChild(t, "^"+name+"$", script, filepath.Join(t.TempDir(), "guard.py"))
	if passed || !strings.Contains(out, "batch run of") || strings.Contains(out, went) {
		t.Errorf("the child passes: %t, want a failure of the batch run that ends the test:\n%s", passed, out)
	}
}

// shapeValues are the ways to write the value of D, each with the start of the
// call, the assignment and the rm.
func shapeValues() [][3]string {
	return [][3]string{
		{"", `D=/tmp/x/d`, `rm -r "$D/a"`},
		{"", `D=$(mktemp -d)`, `rm -r -- "${D:?}/a"`},
		{"A=/tmp/x; ", `D="${A:?}/d"`, `rm -r -- "${D:?}"`},
	}
}

// setCount counts the calls of a test: all, those that run rm when D has not its
// value, those that pass, and those that are refused although D has its value in
// each rm.
type setCount struct{ calls, lost, passes, needless int }

// checkSet compares the decision for each of commands with its form in bash, where
// rec has the value of D. The guard refuses each one that runs rm with another
// value than keptValue.
func checkSet(t *testing.T, want setCount, commands, forms []string) {
	t.Helper()
	args, decisions := recorded(t, forms), manyDecisions(t, commands)
	var got setCount
	for i, command := range commands {
		passes := decisions[i] == pass
		lost := slices.ContainsFunc(args[i], isLost)
		got.calls++
		if passes {
			got.passes++
		}
		if lost {
			got.lost++
		}
		if lost && passes {
			t.Errorf("%q: bash runs rm when D has not its value, and it passes", command)
		}
		if !lost && !passes && len(args[i]) > 0 {
			got.needless++
		}
	}
	if got != want {
		t.Errorf("compared %+v, want %+v", got, want)
	}
}

// keptValue is the value of D in the forms that bash runs.
const keptValue = "/set"

// isLost reports whether arg shows that D has not its value.
func isLost(arg string) bool { return arg != keptValue }

// TestGuardShapesAgreeWithBash runs each shape of a call with an assignment and a
// recursive rm in bash, which says if the variable has its value when the rm
// runs. The guard refuses each shape where it can have none. With four commands,
// the value is only a text: how a value is written does not change what bash
// skips, and the shapes of two and three commands have each way.
func TestGuardShapesAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	var commands, forms []string
	add := func(shape string, values [][3]string) {
		for _, value := range values {
			commands = append(commands,
				value[0]+strings.NewReplacer(shapeSet, value[1], shapeRm, value[2]).Replace(shape))
			forms = append(forms, strings.NewReplacer(shapeSet, "D="+keptValue, shapeRm, `rec "$D"`).Replace(shape))
		}
	}
	for _, shape := range slices.Concat(shapes(2), shapes(3)) {
		add(shape, shapeValues())
		add(shape+" &", shapeValues())
	}
	for _, shape := range shapes(4) {
		add(shape, shapeValues()[:1])
	}
	checkSet(t, setCount{calls: 125964, lost: 55274, passes: 47586, needless: 9293}, commands, forms)
}

// changeForms are the ways to give a builtin the word {w}, which can name D, after
// its option {o}.
func changeForms() []string {
	return []string{
		"{b} {o} {w}", "{b} {o}{w}", "{b} {o} x {w}", "{b} {o} a {w} -a", "{b} {o} {w}=0", "{b} {o} {w} -b",
		"{b} {o} x[{w}=0]", "{b} {o} x[{w}=0] ]", `{b} {o} unset\ {w} DEBUG`,
	}
}

// otherChanges are the ways to change a variable with no builtin.
func otherChanges() []string {
	return []string{
		"(( {w}=0 ))", ": $(( {w}=0 ))", "[[ {w}=0 -eq 1 ]]", "[[ -v x[{w}=0] ]]",
		": ${x[{w}=0]}", ": ${N:{w}=0}", "x[{w}=0]=1", "x=([{w}=0]=1)", "exec {{w}}>/dev/null", ": {{w}}>/dev/null",
		"for {w} in a; do :; done", "coproc {w} { :; }", "{w}=0", "{w}+=0", "for (( {w}=0; 0; )); do :; done",
		"select {w} in a; do :; done <<<x", "{w}[0]=0",
		// Arithmetic in another place.
		"cat <<E\n$(( {w}=0 ))\nE", ": ${x:-$(( {w}=0 ))}", "case $(( {w}=0 )) in 0) ;; esac", ": <<<$(( {w}=0 ))",
		": {x[{w}=0]}>/dev/null", `P="x[{w}=0]"; : ${!P}`, `P="x[{w}=0]"; [ -v "$P" ]`, "declare -i y; y={w}=0",
		`P="{w}=0"; : $(( P ))`, `P="{w}=0"; declare -i y=$P`, `P="{w}=0"; [[ $P -eq 0 ]]`,
		// A reference, a text that a builtin runs, and a builtin or an option in a variable.
		"declare -n y={w}; y=0", "declare -n y; y={w}; y=0", "local -n y={w}; y=0",
		"f() { local -n y=$1; y=0; }; f {w}",
		"mapfile -c1 -C 'unset {w}; :' y <<<x", "compgen -W '$(( {w}=0 ))'", "f() { unset {w}; }; compgen -F f",
		"trap 'unset {w}' DEBUG", "trap 'unset {w}' ERR; false", "U=unset; $U {w}", "O=-v; [ $O 'x[{w}=0]' ]",
		"O=-v; test $O x[{w}=0]", "O=-v; printf $O {w} 0", "set -- {w}; unset $1", "f() { read $1 <<<0; }; f {w}",
		"shopt -s lastpipe; echo 0 | read {w}", ": ${{w}::=0}", "P={w}; : ${!P:=0}", "eval {w}=0",
		"source /dev/stdin <<<{w}=0", "unset {w} EXIT",
		`O="-v x[{w}=0]"; [ $O ]`, `O="a -o -v x[{w}=0]"; [ -d $O ]`, `O="-v x[{w}=0]"; test $O -a a`,
		`O=-v; P="x[{w}=0]"; [ "$O" "$P" ]`,
		"readarray -c1 -C 'unset {w}; :' y <<<x", `P='$(( {w}=0 ))'; : "${P@P}"`,
		"[ -v 'x[{w}=0]' ]", "read 'x[{w}=0]' <<<a", "unset 'x[{w}=0]'", "printf -v 'x[{w}=0]' a",
		"[[ {w}=0 -ne 1 ]]", "[[ {w}=0 -lt 1 ]]", "[[ {w}=0 -le 1 ]]", "[[ {w}=0 -gt 1 ]]", "[[ {w}=0 -ge 1 ]]",
	}
}

// nameSpellings are the ways to write the name of the variable {n}, whose first
// letter is {f} and whose other letters are {r}. $N holds the name, and $M holds
// it behind an a. Only a spelling with $N or $M has that variable in its call: the
// guard takes the text N=D as a use of D.
func nameSpellings() []string {
	return []string{
		`{n}`, `"{n}"`, `'{n}'`, `\{n}`, `{f}"{r}"`, `$'\x44{r}'`, `{{n},Q}`, `{Q,{n}}`, `{{n},}`,
		`{f}{{r},Q}`, `{C..E}{r}`,
		`$N`, `"$N"`, `${N}`, `${M#a}`, `"${M#a}"`, `"${M:1}"`, `$(echo {n})`, `"$(echo {n})"`,
		"`echo {n}`", `[C-E]{r}`, "{f}\\\n{r}",
	}
}

// callsAround are the ways to run the command {c} in the shell of the call.
func callsAround() []string {
	return []string{
		"{c}", "command {c}", "builtin {c}", "command -p builtin {c}", "E=1 {c}", "{ {c}; }", "if {c}; then :; fi",
		"! {c}", "f() { {c}; }; f", "true && {c}", "{c} >/dev/null", ">/dev/null {c}",
	}
}

// bashOutput returns what script prints in bash, and fails t when a program of script
// did not start.
func bashOutput(t *testing.T, script string) ([]byte, error) {
	t.Helper()
	//nolint:gosec // G204: a script of the test
	return startedOutput(t, exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", script))
}

// bashWords returns the words that script prints in bash.
func bashWords(t *testing.T, script string) []string {
	t.Helper()
	out, err := bashOutput(t, script)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(out))
}

// builtinChanges returns each of changeForms with a builtin and an option of it
// that changes the variable D in bash.
func builtinChanges(t *testing.T) []string {
	t.Helper()
	ways, forms := []string{}, []string{}
	for _, builtin := range bashWords(t, "compgen -b") {
		if builtin == "suspend" { // It stops the shell that runs it.
			continue
		}
		for _, option := range dumpOptions() {
			for _, way := range changeForms() {
				way = strings.NewReplacer("{b}", builtin, "{o}", option).Replace(way)
				ways = append(ways, way)
				forms = append(forms, "D="+keptValue+"; "+strings.ReplaceAll(way, "{w}", "D")+`; rec "$D"`)
			}
		}
	}
	var found []string
	for i, args := range recorded(t, forms) {
		if slices.ContainsFunc(args, isLost) {
			found = append(found, ways[i])
		}
	}
	return found
}

// TestGuardBuiltinsAgreeWithBash gives each builtin of bash the name of a variable
// in many ways, with each letter as an option. Each way that changes the variable
// then gets each spelling of the name, between an assignment and a recursive rm.
// The guard refuses each call where the rm gets another value.
func TestGuardBuiltinsAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 5, 3)
	changes := builtinChanges(t)
	names := map[string]bool{}
	for _, change := range changes {
		names[strings.Fields(change)[0]] = true
	}
	want := strings.Fields(`[ compgen declare eval export getopts let mapfile printf read readarray readonly test trap
		typeset unset wait`)
	if got := slices.Sorted(maps.Keys(names)); !slices.Equal(got, want) {
		t.Errorf("%q change a variable, want %q", got, want)
	}
	var commands, forms []string
	add := func(name, change, spelling string) {
		word := strings.NewReplacer("{n}", name, "{f}", name[:1], "{r}", name[1:]).Replace(spelling)
		change = strings.ReplaceAll(change, "{w}", word) + "; "
		if strings.Contains(spelling, "N") {
			change = "N=" + name + "; " + change
		}
		if strings.Contains(spelling, "M") {
			change = "M=a" + name + "; " + change
		}
		commands = append(commands, name+"=/tmp/x/d; "+change+`rm -r "$`+name+`/a"`)
		forms = append(forms, name+"="+keptValue+"; "+change+`rec "$`+name+`"`)
	}
	for _, change := range slices.Concat(changes, otherChanges()) {
		for _, spelling := range nameSpellings() {
			add("D", change, spelling)
			add("DIR", change, spelling)
		}
	}
	add("D_PID", "coproc D { :; }", "{n}")
	for _, around := range callsAround() {
		for _, change := range changes {
			for _, spelling := range []string{"{n}", "{{n},Q}", `"${M#a}"`} {
				add("D", strings.ReplaceAll(around, "{c}", change), spelling)
			}
		}
	}
	checkSet(t, setCount{calls: 24737, lost: 22557, passes: 78, needless: 1111}, commands, forms)
}

// TestGuardKeepsSureVariable puts calls that change no variable of the delete
// between the assignment and a recursive rm. bash says that the value stays, and
// the guard passes each one.
func TestGuardKeepsSureVariable(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	calls := []string{
		`[ -d "$X" ]`, `[ "$X" = a ]`, `test -n "$X"`, `[[ -n a ]]`, `[[ $X == a* ]]`, "ls .", "echo let",
		`printf '%s\n' "$X"`, "printf a", `printf -v Y %s "$X"`,
		"trap 'echo \"$X\"' EXIT", "trap - 0", `read -r -p "" Y </dev/null`,
		"export Y=a", "declare -r Y=a", "unset Y", "mapfile -t Y </dev/null", "readarray -t Y </dev/null", "wait",
		"Y[1]=a", "Y=(a b)", `echo "${X:-a}" "${X:0:2}" "${X: 1}" "${Y[@]}" "${Y[1]}" "${#X}" "${!Y[@]}" "${!Y*}"`,
		`echo "${X%/*}" "${X//a/b}"`, "echo a >/dev/null", "echo {a,b}", "for i in 1 2; do echo $i; done",
		// A character that is only text, a name that a program gets, and a name behind another letter.
		`read -r -p '$5 ' Y </dev/null`, "read -r -p '`a`' Y </dev/null", "echo source",
		"echo a" + continued + "TREE", "echo a" + continued + "IFS",
	}
	commands, forms := make([]string, 0, len(calls)), make([]string, 0, len(calls))
	for _, call := range calls {
		commands = append(commands, "TREE=/tmp/x/d; "+call+`; rm -r "$TREE/a"`)
		forms = append(forms, "TREE="+keptValue+"; "+call+`; rec "$TREE"`)
	}
	checkSet(t, setCount{calls: 31, passes: 31}, commands, forms)
}

// continued is the end of a line that goes on in the next one. bash takes it out
// before it reads a token, but not in a comment or in single quotes.
const continued = "\\\n"

// noBackslash is what the refusal of a comment that ends in a backslash asks for.
const noBackslash = "Write the comment with no backslash at its end"

// splitName returns name on one line, and split over two and three lines.
func splitName(name string) []string {
	return []string{
		name, name[:1] + continued + name[1:], name[:1] + continued + name[1:2] + continued + name[2:],
	}
}

// commentedCalls returns each call of an assignment, a change of the variable
// TREE and removal, or a change of IFS and unquoted, with each choice of the operators,
// and a comment that ends in
// a backslash before one or more of the three commands.
func commentedCalls(value, removal, unquoted string) []string {
	var calls []string
	add := func(change, remove string) {
		for places := 1; places < 1<<3; places++ {
			commands := []string{"TREE=" + value, change, remove}
			for i := range commands {
				if places>>i&1 == 1 {
					commands[i] = "# c" + continued + commands[i]
				}
			}
			calls = append(calls, joinShape(commands)...)
		}
	}
	for _, name := range splitName("TREE") {
		for _, change := range []string{"=/usr", "+=/../../usr", "[0]=/usr"} {
			add(name+change, removal)
		}
	}
	for _, name := range splitName("IFS") {
		add(name+"=/", unquoted)
	}
	return calls
}

// TestGuardCommentsAgreeWithBash puts a comment that ends in a backslash before
// the commands of a call. bash does not join such a line with the next one, so the
// next line can change the variable, also when it splits the name.
func TestGuardCommentsAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	commands := commentedCalls("/tmp/x/d", `rm -r "$TREE/a"`, "rm -f ${TREE:?}/a")
	forms := commentedCalls(keptValue, `rec "$TREE"`, "rec $TREE")
	checkSet(t, setCount{calls: 3024, lost: 1764, needless: 672}, commands, forms)
}

// TestGuardContinuedLinesAgreeWithBash splits each way to change a variable, and
// each way to name one in the rm, at each place with a continued line. The guard
// refuses each call where bash gives the rm another value.
func TestGuardContinuedLinesAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 5, 3)
	var commands, forms []string
	split := func(before, text, after, form, formAfter string) {
		for at := range len(text) + 1 {
			whole := text[:at] + continued + text[at:]
			commands = append(commands, before+whole+after)
			forms = append(forms, form+whole+formAfter)
		}
	}
	for _, change := range otherChanges() {
		for _, name := range []string{"D", "${M#a}"} {
			split("M=aD; D=/tmp/x/d; ", strings.ReplaceAll(change, "{w}", name), `; rm -r "$D/a"`,
				"M=aD; D="+keptValue+"; ", `; rec "$D"`)
		}
	}
	const kept, lost = "/tmp/x/d", "/usr"
	for _, values := range [][4]string{
		{kept, lost, keptValue, "/other"}, {lost, kept, "/other", keptValue},
	} {
		for _, use := range []string{"$TREE", `"$TREE"`, "${TREE}", `"${TREE}"`, `"${TREE:?}"`} {
			split("T="+values[0]+"; TREE="+values[1]+"; rm -r -- ", use, "/a",
				"T="+values[2]+"; TREE="+values[3]+"; rec ", "")
		}
	}
	checkSet(t, setCount{calls: 2968, lost: 2512, passes: 84, needless: 260}, commands, forms)
}

// splitOperators returns calls with one continued line inside an operator or the
// start of an expansion, for each one that the guard knows.
func splitOperators() []string {
	calls := []string{
		"true &^& true", "true &^>/dev/null", "false |^| true", "true |^& true", "case a in a) true;^; esac",
		"case a in a) true;^& b) true;; esac", "true <^<<x", "true <^&0", "true <^>/dev/null", "true <^(true)",
		"true >^>/dev/null", "true >^&1", "true >^|/dev/null", "true >^(true)", "(^(true))", "true $^(true)",
		"true $^{Y}", "true $^'a'", `true $^"a"`, "true 2^>/dev/null", "true 10^>/dev/null",
		"true 0^</dev/null",
	}
	for i, call := range calls {
		calls[i] = strings.Replace(call, "^", continued, 1)
	}
	return calls
}

// TestGuardRefusesHardContinuedLines names the calls that the guard refuses
// although the variable keeps its value: a continued line inside an operator or an
// expansion, and a comment that ends in a backslash.
func TestGuardRefusesHardContinuedLines(t *testing.T) {
	t.Parallel()
	fill := strings.NewReplacer(shapeSet, "D=/tmp/x/d", shapeRm, `rm -r "$D/a"`)
	commands, want := []string{}, map[string]string{}
	add := func(rule string, calls ...string) {
		for _, call := range calls {
			commands = append(commands, fill.Replace(call))
			want[fill.Replace(call)] = rule
		}
	}
	for _, call := range splitOperators() {
		add(ruleParse, "{set}; "+call+"; {rm}")
	}
	add(ruleParse, "{set}; true # c"+continued+"true; {rm}", "{set}; true `true # c\\"+continued+"`; {rm}")
	add(ruleDestructive, "{set}; true ${Y:"+continued+"-a}; {rm}", "{set}; true ${"+continued+"Y:-a}; {rm}",
		"{set}; true ${Y:-a"+continued+"}; {rm}")
	// No operator and no expansion is split.
	add(pass, "{set}; true &&"+continued+"{rm}", "{set}; true a"+continued+">/dev/null; {rm}",
		"{set}; true $(true a"+continued+" b); {rm}", continued+"2>/dev/null true; {set}; {rm}")
	if len(want) != 31 {
		t.Fatalf("%d calls, want 31", len(want))
	}
	for i, decision := range manyDecisions(t, commands) {
		if decision != want[commands[i]] {
			t.Errorf("%q: decision %q, want %q", commands[i], decision, want[commands[i]])
		}
	}
	// The same operators in one piece can be read.
	joined := strings.Split(strings.ReplaceAll(strings.Join(splitOperators(), "\x00"), continued, ""), "\x00")
	for i, decision := range manyDecisions(t, joined) {
		if decision == ruleParse {
			t.Errorf("%q: decision %q", joined[i], decision)
		}
	}
}

// TestGuardRefusesCommentWithBackslash puts a cd behind a comment that ends in a
// backslash, before a plain rm of a relative path. bash says in which folder the rm
// runs: it joins the comment with the next line in some places only. The guard
// refuses the comment, and its reason says what to write.
func TestGuardRefusesCommentWithBackslash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const folder = "/tmp"
	cases := []struct {
		call   string
		moves  bool
		reason string
	}{
		{"((: # c" + continued + "cd /tmp\n{rm}) )", false, noBackslash},
		{"( (: # c" + continued + "cd /tmp\n{rm}) )", true, noBackslash},
		{": `: # c\\" + continued + "cd /tmp\n{rm}`", true, noBackslash},
		// bash and the guard join each line in backquotes, so no cd is there.
		{": `: # c" + continued + "cd /tmp\n{rm}`", false, ruleRemoval + ":"},
		{"{rm}", false, ruleRemoval + ":"},
		// These pass: no line is behind the backslash, or it is not in a comment.
		{"(cd /tmp; {rm}); : # c\\\\", true, ""},
		{"(cd /tmp; : '# c" + continued + "'; {rm})", true, ""},
	}
	forms := make([]string, 0, len(cases))
	for _, c := range cases {
		forms = append(forms, strings.Replace(c.call, shapeRm, `rec "$PWD"`, 1))
	}
	folders := recorded(t, forms)
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	compared := testutil.CountCases(t, 7)
	for i, c := range cases {
		compared()
		if len(folders[i]) != 1 || (folders[i][0] == folder) != c.moves {
			t.Errorf("%q: bash runs the rm in %q, want %s: %t", c.call, folders[i], folder, c.moves)
		}
		call, reason := strings.Replace(c.call, shapeRm, "rm -f notes", 1), ""
		if commandDecisions(t, g, f.root, strings.TrimSpace, []string{call})[0] != pass {
			reason = refusalReason(t, g, hookInput(t, guardBash, f.root, commandInput(call)))
		}
		if (reason == "") != (c.reason == "") || !strings.Contains(reason, c.reason) {
			t.Errorf("%q: reason %q, want %q in it", c.call, reason, c.reason)
		}
	}
}

// TestGuardFindsRemovalBehindContinuedLine hides the rm, or its path, from a guard
// that reads two subshells as arithmetic, or backquotes as other text. bash decides
// that the rm gets the folder /usr.
func TestGuardFindsRemovalBehindContinuedLine(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	calls := []string{
		"((:; {rm} /us" + continued + "r) )", "((: 'a'; {split} /usr) )",
		"`{rm} '/tmp/x/." + continued + "./../usr'`",
	}
	commands := expandAll(expandAll(calls, "{split}", "r"+continued+"m -r"), shapeRm, "rm -r")
	forms := expandAll(expandAll(calls, "{split}", "r"+continued+"ec"), shapeRm, "rec")
	args, compared := recorded(t, forms), 0
	for i, decision := range manyDecisions(t, commands) {
		compared++
		runs := len(args[i]) == 1 && filepath.Clean(args[i][0]) == "/usr"
		if !runs || decision != ruleDestructive && decision != ruleRemoval {
			t.Errorf("%q: bash gives %q, decision %q", commands[i], args[i], decision)
		}
	}
	if compared != 3 {
		t.Errorf("compared %d calls, want 3", compared)
	}
}

// TestGuardPlainRemovalAfterContinuedLine hides a second assignment behind a
// continued line, before a plain rm. bash decides that the variable has not its
// value, and the rule for removals refuses each call.
func TestGuardPlainRemovalAfterContinuedLine(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	calls := []string{
		"TREE={v}; trap '# c" + continued + "TREE=/usr' DEBUG; ",
		"TREE={v}; trap $'# c" + continued + "TREE=/usr' DEBUG; ",
		"TREE={v}; trap 'TR" + continued + "EE=/usr' DEBUG; ",
		"TREE={v}; trap $'TR" + continued + "EE=/usr' DEBUG; ",
		"TREE={v}; trap '# c" + continued + "TR" + continued + "EE=/usr' DEBUG; ",
		"TREE={v}; trap $'# c" + continued + "TR" + continued + "EE=/usr' DEBUG; ",
		// The parser reads no here-document, and goes on behind it.
		"TREE={v}; trap 'cat <<E\nE\n# c" + continued + "TR" + continued + "EE=/usr' DEBUG; ",
		"TREE={v}; trap 'cat <<E; T" + continued + "REE=/usr\nE' DEBUG; ",
		"TREE={v}; trap 'cat <<E; : \\a; T" + continued + "REE=/usr\nE' DEBUG; ",
		"`: 'a'; TREE={v}; T" + continued + "REE+=/x; {rm}`",
		"`TREE={v}; trap '# c\\" + continued + "TR\\" + continued + "EE=/usr' DEBUG; {rm}`",
		"T={v}; TREE=/usr; T" + continued + "=$TREE; TREE=$T; ",
	}
	commands, forms := make([]string, 0, len(calls)), make([]string, 0, len(calls))
	for _, call := range calls {
		if !strings.Contains(call, shapeRm) {
			call += shapeRm
		}
		commands = append(commands, strings.NewReplacer("{v}", "/tmp/x/d", shapeRm, `rm -f "$TREE/a"`).Replace(call))
		forms = append(forms, strings.NewReplacer("{v}", keptValue, shapeRm, `rec "$TREE"`).Replace(call))
	}
	args, compared := recorded(t, forms), 0
	for i, decision := range manyDecisions(t, commands) {
		compared++
		if !slices.ContainsFunc(args[i], isLost) || decision != ruleRemoval {
			t.Errorf("%q: bash gives %q, decision %q, want another value and %q",
				commands[i], args[i], decision, ruleRemoval)
		}
	}
	if compared != 12 {
		t.Errorf("compared %d calls, want 12", compared)
	}
}

// lostRemovals are the commands of removal that take a variable, with the name that the
// docs give each one. shred -u, rsync --delete and the start folders of find take only a
// literal path.
func lostRemovals() map[string]string {
	return map[string]string{
		"`rm`": `rm -f "$D"/*`, "`mv`": `mv "$D"/* /tmp/x/z`, "`unlink`": `unlink "$D"/a`, "`rmdir`": `rmdir "$D"/a`,
		"`tar --remove-files`": `tar --remove-files -cf /tmp/x/t.tar "$D"/*`, "`zip -m`": `zip -m /tmp/x/z.zip "$D"/*`,
		"`rsync --remove-source-files`": `rsync -a --remove-source-files "$D"/* /tmp/x/z`,
		"`rsync --force`":               `rsync -a --force /tmp/x/z/ "$D"/a`,
		"`tar --recursive-unlink`":      `tar --recursive-unlink -xf /tmp/x/t.tar -C "$D"/a`,
	}
}

// TestGuardPlainRemovalOfLostVariable reads the forms that the docs name for a
// variable that the call sets and bash loses, and gives each form each of
// lostRemovals. bash says, with rec in place of the command, that the variable is
// empty. Each form passes, and the same form with rm -r, or with ${D:?}, is refused.
//
// The forms are no list in the docs: TestGuardRemovalNotCovered runs each line of
// the list before them with the real rm, and these name /*.
func TestGuardPlainRemovalOfLostVariable(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const removal = `rm -f "$D"/*`
	names := testutil.PagePart(t, designPage, "These gaps have no line in the list.", "also when it has no value then")
	slips := testutil.PagePart(t, designPage, "also when it has no value then", "stricter, and refuses each of them")
	commands, want, forms := []string{}, []string{}, []string{}
	for i, form := range strings.Split(slips, "`") {
		if i%2 == 0 || !strings.Contains(form, removal) {
			continue // The text between two forms, or another code.
		}
		with := func(command string) string { return strings.Replace(form, removal, command, 1) }
		commands, want = append(commands, with(`rm -r "$D"/*`)), append(want, ruleDestructive)
		for name, command := range lostRemovals() {
			if !strings.Contains(names, name) {
				t.Errorf("the docs do not name %s", name)
			}
			commands = append(commands, with(command), with(strings.Replace(command, "$D", "${D:?}", 1)))
			want = append(want, pass, ruleRemoval)
		}
		forms = append(forms, strings.ReplaceAll(with(`rec "$D"`), "$(mktemp -d)", keptValue))
	}
	if len(forms) != 8 || len(commands) != 152 {
		t.Fatalf("the docs name %d forms with %d calls, want 8 with 152", len(forms), len(commands))
	}
	for i, got := range manyDecisions(t, commands) {
		if got != want[i] {
			t.Errorf("%s: decision %q, want %q", commands[i], got, want[i])
		}
	}
	for i, args := range recorded(t, forms) {
		if !slices.Equal(args, []string{""}) {
			t.Errorf("%s: bash gives %q, want one empty value", forms[i], args)
		}
	}
}

// removalCommands returns each program that removed_words of the guard has as a text, alone
// and with each option that stands there.
func removalCommands(t *testing.T) []string {
	t.Helper()
	const script = `python3 -I -c '
import ast
tree = ast.parse(open("guard.py", encoding="utf-8").read())
code = next(node for node in tree.body if getattr(node, "name", "") == "removed_words")
for node in ast.walk(code):
    if isinstance(node, ast.Compare) and getattr(node.left, "id", "") == "name":
        print(*[word.value for word in ast.walk(node) if isinstance(word, ast.Constant)])
print("=")
for node in ast.walk(code):
    if isinstance(node, ast.Constant) and isinstance(node.value, str):
        print(node.value)'`
	words := bashWords(t, script)
	programs := words[:max(slices.Index(words, "="), 0)]
	if len(programs) != 8 {
		t.Errorf("removed_words names the programs %q, want 8", programs)
	}
	letter, long := regexp.MustCompile(`^[a-zA-Z@]$`), regexp.MustCompile(`^(--)?[a-z]+(-[a-z]+)*$`)
	var commands []string
	for _, program := range programs {
		commands = append(commands, program)
		for _, word := range words[len(programs):] {
			switch {
			case letter.MatchString(word):
				commands = append(commands, program+" -"+word)
			case long.MatchString(word):
				commands = append(commands, program+" --"+strings.TrimPrefix(word, "--"))
			default: // A pattern, or a part of the comment.
			}
		}
	}
	slices.Sort(commands)
	return slices.Compact(commands)
}

// TestGuardLostRemovalsComeFromCode gives each of removalCommands a path in no own place and
// a variable that bash loses. A command that the guard refuses for the path and passes for
// the variable has a row in lostRemovals.
func TestGuardLostRemovalsComeFromCode(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	// Three options have a second name. tar takes the start of a long option.
	names := strings.NewReplacer("--remove-sent-files`", "--remove-source-files`", "zip --move`", "zip -m`",
		"tar --remove`", "tar --remove-files`")
	arguments := []string{
		"{p}", "{p} /tmp/x/z", "/tmp/x/z {p}", "-cf /tmp/x/z {p}", "-xf /tmp/x/z -C {p}",
	}
	removals := removalCommands(t)
	commands := make([]string, 0, 2*len(removals)*len(arguments))
	for _, removal := range removals {
		for _, argument := range arguments {
			call := "false && D=/tmp/x; " + removal + " " + argument
			commands = append(commands, strings.ReplaceAll(call, "{p}", "/usr/x/a"),
				strings.ReplaceAll(call, "{p}", `"$D"/a`))
		}
	}
	decisions, lost := manyDecisions(t, commands), map[string]bool{}
	for i, removal := range removals {
		// A program that needs no option comes before its options.
		program, _, _ := strings.Cut(removal, " ")
		for j := i * len(arguments); j < (i+1)*len(arguments); j++ {
			passes := decisions[2*j] == ruleRemoval && decisions[2*j+1] == pass
			if passes && (program == removal || !lost["`"+program+"`"]) {
				lost[names.Replace("`"+removal+"`")] = true
			}
		}
	}
	got, want := slices.Sorted(maps.Keys(lost)), slices.Sorted(maps.Keys(lostRemovals()))
	if !slices.Equal(got, want) {
		t.Errorf("the guard passes a lost variable for %q, and lostRemovals has %q", got, want)
	}
	if len(commands) < 1500 {
		t.Errorf("%d calls, want at least 1500", len(commands))
	}
}

// guardWords are the builtins and the keywords of bash, and each word that the guard
// has as a text in its code.
func guardWords(t *testing.T) []string {
	t.Helper()
	const script = `compgen -bk; python3 -I -c '
import ast, re
for node in ast.walk(ast.parse(open("guard.py", encoding="utf-8").read())):
    word = getattr(node, "value", None)
    if isinstance(word, str) and re.fullmatch(r"[][\w.!{}-]+", word, re.A):
        print(word)'`
	words := bashWords(t, script)
	slices.Sort(words)
	return slices.Compact(words)
}

// TestGuardWordCountsOnlyAsCommand gives the guard each of guardWords as a command
// and as an argument, between an assignment and a recursive rm. A word that makes
// it refuse the call as a command makes no difference as an argument. Only IFS does:
// the guard refuses each call that names it.
func TestGuardWordCountsOnlyAsCommand(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	words := guardWords(t)
	uses := []string{"%s", "command %s x", "builtin %s x", "X=1 %s x", "echo %s", "ls %s", "echo x %s y", "echo x >%s"}
	commands := make([]string, 0, len(uses)*len(words))
	for _, word := range words {
		for _, use := range uses {
			commands = append(commands, "TREE=/tmp/x/d; "+strings.ReplaceAll(use, "%s", word)+`; rm -r "$TREE/a"`)
		}
	}
	decisions, refusing := manyDecisions(t, commands), 0
	for i := 0; i < len(commands); i += len(uses) {
		if !slices.ContainsFunc(decisions[i:i+4], func(got string) bool { return got != pass }) {
			continue
		}
		refusing++
		for j := i + 4; j < i+len(uses); j++ {
			if (decisions[j] != pass) != strings.Contains(commands[j], "IFS") {
				t.Errorf("%s: decision %q", commands[j], decisions[j])
			}
		}
	}
	if refusing != 54 {
		t.Errorf("%d of %d words make the guard refuse as a command, want 54", refusing, len(words))
	}
}
