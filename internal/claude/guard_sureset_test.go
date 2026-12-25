// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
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
				text := strings.Join(order, " ")
				if part == shapeSet && strings.Contains(text, shapeSet) ||
					part == shapeRm && (strings.Contains(text, shapeRm) || !strings.Contains(text, shapeSet)) {
					continue
				}
				longer = append(longer, append(slices.Clip(order), part))
			}
		}
		orders = longer
	}
	var whole [][]string
	for _, order := range orders {
		if strings.Contains(strings.Join(order, " "), shapeRm) {
			whole = append(whole, order)
		}
	}
	return whole
}

// joinShape returns commands, joined by each choice of the operators, plain and
// with a subshell or a group around each part.
func joinShape(commands []string) []string {
	texts := []string{commands[0]}
	for _, command := range commands[1:] {
		longer := make([]string, 0, 6*len(texts))
		for _, text := range texts {
			for _, operator := range []string{"; ", "\n", " && ", " || ", " | ", " & "} {
				longer = append(longer, text+operator+command)
			}
		}
		texts = longer
	}
	return texts
}

// shapes returns each shape of a call with count commands.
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
const setDriver = `exec 3>"$1/out$2" >/dev/null 2>&1 </dev/null
	rec() { printf '%s %s\n' "$form" "${!#}" >&3; }
	. "$1/script$2"`

// recorded runs each of forms in bash, each in a subshell of its own, and returns
// the last argument of each rec of it. A form with none did not run rec.
func recorded(t *testing.T, forms []string) [][]string {
	t.Helper()
	dir := t.TempDir()
	scripts := make([][]string, formShells)
	for i, form := range forms {
		// eval keeps a syntax error in its form.
		scripts[i%formShells] = append(scripts[i%formShells],
			"form="+strconv.Itoa(i)+"\n( eval '"+strings.ReplaceAll(form, "'", `'\''`)+"'\nwait )\n")
	}
	for i, script := range scripts {
		writeFile(t, filepath.Join(dir, "script.form"+strconv.Itoa(i)),
			strings.Join(script, "")+"form=end\nrec end\n")
	}
	cwd := filepath.Join(dir, "cwd")
	mkdirs(t, cwd)
	writeFile(t, filepath.Join(cwd, "D"), "")
	runShells(t, setDriver, dir, cwd)
	found, ended := make([][]string, len(forms)), 0
	for i := range scripts {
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
	g := newGuardHook(t, f, memberDev)
	found := make([]string, len(commands))
	size := len(commands)/formShells + 1
	var group sync.WaitGroup
	for start := 0; start < len(commands); start += size {
		end := min(start+size, len(commands))
		group.Go(func() {
			copy(found[start:end], commandDecisions(t, g, f.worktree, strings.TrimSpace, commands[start:end]))
		})
	}
	group.Wait()
	return found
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
	checkSet(t, setCount{calls: 125964, lost: 55274, passes: 45492, needless: 10918}, commands, forms)
}
