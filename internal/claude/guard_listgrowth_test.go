// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// listGrowthProgram prints, for each call of its input, the rule that refuses it while the guard makes the list of the
// values, or pass, the lines of Python that run for the list, and its steps. The guard counts no step for a place that
// gives a value, and the program adds one for each: a call with many places has a reading as written that is as long.
// "names" has the commands that set a variable. It uses no clock.
const listGrowthProgram = loadGuard + lineCounter + `

def work(call):
    forget()
    commands = guard.parse(call)
    guard.Work.done, lines[0] = 0, 0
    rule = "pass"
    begin()
    try:
        guard.variable_values(commands, {})
    except guard.Refusal as refusal:
        rule = refusal.rule
    end()
    return {"rule": rule, "lines": lines[0], "steps": guard.Work.done + sum(1 for _ in guard.sources(commands))}


print(json.dumps({"names": guard.SETTERS, "shapes": [work(call) for call in json.load(sys.stdin)]}))
`

// listWork returns the answer of listGrowthProgram for calls.
func listWork(t *testing.T, calls []string) stepAnswers[growthResult] {
	t.Helper()
	var found stepAnswers[growthResult]
	askGuard(t, newValuesFixture(t).guards[memberDev], listGrowthProgram, calls, &found)
	if len(found.Shapes) != len(calls) {
		t.Fatalf("%d answers, want %d", len(found.Shapes), len(calls))
	}
	return found
}

// valueWays returns each way in which a place of a call gives a variable a value: %n stands for the name and %v for the
// text. The guard reads select in the same way as a loop, and the value of x[0]= is not known.
func valueWays() map[string]string {
	return map[string]string{
		"an assignment":  "%n=%v; ",
		"+=":             "%n+=%v; ",
		"a loop":         "for %n in %v; do :; done; ",
		"a default text": "%n=${y:-%v}; ",
		":=":             ": ${%n:=%v}; ",
		"export":         "export %n=%v; ",
	}
}

// waysThatAddNothing returns the commands that TestGuardListGrowsWithWork does not run, each with its reason.
func waysThatAddNothing() map[string]string {
	const same = "sources reads it in the same way as export"
	return map[string]string{
		"declare": same, "typeset": same, "readonly": same, "local": same,
		"unset": "it gives no value",
	}
}

// listKind gives a call for each way and each count of parts. The way += has a small and a large count of its own when
// adds is not zero, because its values multiply.
type listKind struct {
	small, large int
	adds         [2]int
	call         func(way func(name, text string) string, n int) string
}

// listKinds returns the ways in which the work for the list of the values can grow, by their names.
func listKinds() map[string]listKind {
	type wayFunc = func(name, text string) string
	const empty = `""`
	loop := func(name string, n int) string {
		return "for " + name + " in {" + numbered(n, name+"#,") + "x}; do :; done; "
	}
	return map[string]listKind{
		"more values": {5, 20, [2]int{3, 12}, func(way wayFunc, n int) string {
			return loop("a", n) + loop("b", n) + way("x", "$a$b")
		}},
		"more old values": {100, 400, [2]int{}, func(way wayFunc, n int) string {
			return loop("x", n) + strings.Repeat(way("x", empty), 4)
		}},
		"more choices of one text": {5, 20, [2]int{}, func(way wayFunc, n int) string {
			return loop("a", n) + loop("b", n) + way("x", "${a:+}${b:+}")
		}},
		"more old values and equal texts": {20, 80, [2]int{}, func(way wayFunc, n int) string {
			return loop("x", n) + loop("a", n) + way("x", "${a:+}")
		}},
		"more places": {30, 120, [2]int{}, func(way wayFunc, n int) string {
			return strings.Repeat(way("x", empty), n)
		}},
		"more places and values": {30, 120, [2]int{2, 8}, func(way wayFunc, n int) string {
			return numbered(n, way("x", "v#"))
		}},
		"more places and names": {100, 400, [2]int{}, func(way wayFunc, n int) string {
			return strings.Repeat(numbered(n, way("x#", empty)), 2)
		}},
		"more names that need each other": {30, 120, [2]int{}, func(way wayFunc, n int) string {
			chain := make([]string, n)
			for i := range n {
				chain[i] = way("x"+strconv.Itoa(i+1), "$x"+strconv.Itoa(i))
			}
			return "x0=v; " + strings.Join(chain, "")
		}},
		"more characters": {100, 400, [2]int{}, func(way wayFunc, n int) string {
			return way("x", strings.Repeat("v~", n))
		}},
	}
}

// TestGuardListGrowsWithWork finds a loop whose work grows faster than its steps before the first given reading, where
// the guard makes the list of the values. It is TestGuardStepsGrowWithWork for this part: it compares the lines of
// Python for each step for a small and for a large count of parts, for each way of valueWays with each kind of
// listKinds.
func TestGuardListGrowsWithWork(t *testing.T) {
	t.Parallel()
	ways, kinds := valueWays(), listKinds()
	names := make([]string, 0, len(kinds)*len(ways))
	calls := make([]string, 0, 2*len(kinds)*len(ways))
	for _, kindName := range slices.Sorted(maps.Keys(kinds)) {
		for _, wayName := range slices.Sorted(maps.Keys(ways)) {
			kind := kinds[kindName]
			small, large := kind.small, kind.large
			if wayName == "+=" && kind.adds[0] > 0 {
				small, large = kind.adds[0], kind.adds[1]
			}
			way := func(name, text string) string {
				return strings.NewReplacer("%n", name, "%v", text).Replace(ways[wayName])
			}
			names = append(names, wayName+", "+kindName)
			calls = append(calls, kind.call(way, small), kind.call(way, large))
		}
	}
	found, compared := listWork(t, calls), testutil.CountCases(t, 54)
	for i, name := range names {
		less, more := found.Shapes[2*i], found.Shapes[2*i+1]
		if less.Rule != pass || more.Rule != pass || less.Lines < 100 {
			t.Errorf("%s: the rules are %q and %q with %.0f lines, want pass and at least 100 lines",
				name, less.Rule, more.Rule, less.Lines)
			continue
		}
		compared()
		if more.Steps <= less.Steps {
			t.Errorf("%s: %.1f steps with the small count and %.1f with the large one, want more",
				name, less.Steps, more.Steps)
		}
		growth := checkStepGrowth(t, name, less, more, maxGrowth)
		t.Logf("%s: the work for a step grows %.2f times, limit %.1f", name, growth, maxGrowth)
	}
	reasons := waysThatAddNothing()
	for _, setter := range found.Names {
		if ways[setter] == "" && reasons[setter] == "" {
			t.Errorf("no way of the test gives a value with %s, and it has no reason", setter)
		}
	}
}

// TestGuardListEndsAtMaxValues checks that the list of the values ends at the first value over MAX_VALUES, and not
// behind the place that gives it. One += of a loop in a loop of 15 words can give 50,000 values. The steps end it too,
// but much later.
func TestGuardListEndsAtMaxValues(t *testing.T) {
	t.Parallel()
	const most = 150_000
	found := listWork(t, []string{twoLoops(5, twoAdds), twoLoops(15, twoAdds)}).Shapes
	if found[0].Rule != pass || found[1].Rule != ruleParse {
		t.Errorf("the rules are %q and %q, want pass and parse", found[0].Rule, found[1].Rule)
	}
	if found[1].Lines > most {
		t.Errorf("the list with too many values runs %.0f lines, want at most %d", found[1].Lines, most)
	}
	t.Logf("%.0f lines with 5 words, and %.0f with 15", found[0].Lines, found[1].Lines)
}
