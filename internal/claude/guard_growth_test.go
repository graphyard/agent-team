// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// maxGrowth is the most times that the work for a step grows from the small count of a kind to the large one.
const maxGrowth = 2.5

// lineCounter defines begin and end, which start and stop a count of the lines of Python that run, also in the library
// of Python. A line counts each time that a loop comes back to it, so a loop that calls no function counts too. The
// count is in lines, and ran has each function that ran.
const lineCounter = `lines, ran = [0], set()


def count_line(frame, event, arg):
    lines[0] += 1
    return count_line


def count_call(frame, event, arg):
    ran.add(frame.f_code)
    return count_line(frame, event, arg)


def begin():
    sys.settrace(count_call)


def end():
    sys.settrace(None)
`

// growthProgram prints, for each command of its input, its rule_of, the steps that the reading with the second value
// adds, and the lines of lineCounter for it. It uses no clock. "names" has each function of the guard with a loop, and
// "ran" of a command has each function that ran for the first time in a loop that passes.
const growthProgram = secondReading + lineCounter + `import ast
names, loops = {}, set()


def read_names(node, name):
    """Put the name of each function below node into names, by its first line, and into loops when it has a loop."""
    for child in ast.iter_child_nodes(node):
        if isinstance(child, (ast.ClassDef, ast.FunctionDef)):
            own = (name + "." + child.name).lstrip(".")
            if isinstance(child, ast.FunctionDef):
                names[min([child.lineno] + [d.lineno for d in child.decorator_list])] = own
            read_names(child, own)
            continue
        if isinstance(child, (ast.For, ast.While, ast.comprehension)):
            loops.add(name)
        read_names(child, name)


def shape(command):
    lines[0] = 0
    ran.clear()
    rule = rule_of(command)
    if rule != "pass":
        return {"rule": rule}
    new = {names.pop(c.co_firstlineno) for c in ran if c.co_filename == guard.__file__ and c.co_firstlineno in names}
    return {"rule": rule, "lines": lines[0], "steps": second[-1], "ran": sorted(new)}


with open(sys.argv[1], encoding="utf-8") as file:
    read_names(ast.parse(file.read()), "")
shapes = [shape(command) for command in data["commands"]]
print(json.dumps({"names": sorted(loops - {""}), "shapes": shapes}))
`

// growthPrograms returns the programs of guard-step-programs.txt that give each rule a turn, for each member.
// checkTurns finds a rule with no turn.
func growthPrograms() map[string][]string {
	return map[string][]string{
		memberDev:  strings.Fields(". bash branch cat cd config cp find gsed init ps rg rm tar"),
		memberLead: strings.Fields("gh push worktree"),
	}
}

// loopsWithNoTurn returns the functions of the guard that have a loop and that no given reading of a shape runs, each
// with its reason.
func loopsWithNoTurn() map[string]string {
	const kept = "the guard keeps the answer"
	return map[string]string{
		"cd_target":         "it runs one time, behind the given readings",
		"check_call":        "it starts the given readings",
		"coordinator_place": "own_place keeps the answer for a path",
		"read_parts":        kept,
		"worktree_roots":    kept,
	}
}

// growthResult is the answer of growthProgram for one command.
type growthResult struct {
	Rule  string   `json:"rule"`
	Lines float64  `json:"lines"`
	Steps float64  `json:"steps"`
	Ran   []string `json:"ran"`
}

// forStep returns the lines for each step.
func (r growthResult) forStep() float64 { return r.Lines / max(r.Steps, 1e-6) }

// checkStepGrowth returns how many times the lines for each step grow from less to more. It reports more than limit.
func checkStepGrowth(t *testing.T, name string, less, more growthResult, limit float64) float64 {
	t.Helper()
	growth := more.forStep() / less.forStep()
	if growth > limit {
		t.Errorf("%s: %.0f lines for a step with the small count and %.0f with the large one, "+
			"so %.2f times as many, want at most %.1f: the work of a loop grows faster than its steps",
			name, less.forStep(), more.forStep(), growth, limit)
	}
	return growth
}

// growingKinds returns kinds with their small and with their large count. It ends the test for a kind with no counts,
// and for one that gives the same call for both.
func growingKinds(t *testing.T, kinds map[string]countedKind) [2]map[string]stepKind {
	t.Helper()
	found := [2]map[string]stepKind{{}, {}}
	for name, kind := range kinds {
		if kind.small < 1 || kind.large < 4*kind.small {
			t.Fatalf("the kind %q has the counts %d and %d, want one count and 4 times as many",
				name, kind.small, kind.large)
		}
		less, more := kind.kind(kind.small), kind.kind(kind.large)
		if less == more {
			t.Fatalf("the kind %q gives the same call for %d and for %d parts", name, kind.small, kind.large)
		}
		found[0][name], found[1][name] = less, more
	}
	return found
}

// checkGrowth reports a kind that no program passes with, and one with a limit of its own that it does not need. most
// has the highest growth of each kind.
func checkGrowth(t *testing.T, kinds map[string]countedKind, most map[string]float64) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(kinds)) {
		if most[name] == 0 {
			t.Errorf("no program passes with the kind %q", name)
		}
		if kinds[name].limit > 0 && most[name] <= maxGrowth {
			t.Errorf("the kind %q needs no limit of its own: it grows %.2f times", name, most[name])
		}
		t.Logf("%s: the work for a step grows at most %.2f times, limit %.1f",
			name, most[name], max(maxGrowth, kinds[name].limit))
	}
}

// checkTurns reports a function of loops that did not run and has no reason, and a reason that is not needed.
func checkTurns(t *testing.T, loops []string, ran map[string]bool) {
	t.Helper()
	without := loopsWithNoTurn()
	if len(loops) < 100 {
		t.Errorf("the guard has %d functions with a loop, want at least 100", len(loops))
	}
	for _, name := range loops {
		if !ran[name] && without[name] == "" {
			t.Errorf("the function %s has a loop, and no shape runs it", name)
		}
	}
	for name := range without {
		if ran[name] || !slices.Contains(loops, name) {
			t.Errorf("the function %s needs no reason: it ran, or it has no loop", name)
		}
	}
}

// TestGuardStepsGrowWithWork finds a loop of the guard whose work grows faster than its steps, such as a loop in a
// loop that no step counts. For each kind of countedKinds, it compares the lines of Python that one more value runs,
// for each step that it adds, for a small and for a large count of parts. Each kind has the programs of growthPrograms.
// It does not find a loop inside a function that is written in C, or a loop over something that no kind has. The work
// before the first given reading has its own test, TestGuardListGrowsWithWork.
func TestGuardStepsGrowWithWork(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	f.addMany(t, 20, 800, "v")
	sections := bashForms(t, "guard-step-programs.txt")
	delete(sections, "no program")
	kinds := countedKinds()
	sizes := growingKinds(t, kinds)
	compared, most, ran, loops := testutil.CountCases(t, 1341), map[string]float64{}, map[string]bool{}, []string{}
	for member, programs := range growthPrograms() {
		shapes := slices.DeleteFunc(stepShapes(sections, sizes[0]), func(s stepShape) bool {
			return !slices.Contains(programs, s.program)
		})
		commands := slices.Concat(stepCommands(f, shapes, sizes[0]), stepCommands(f, shapes, sizes[1]))
		answers := askShapes[growthResult](t, f, member, growthProgram, commands)
		loops = answers.Names // Each member has the same guard.
		for i, s := range shapes {
			less, more := answers.Shapes[i], answers.Shapes[len(shapes)+i]
			for _, name := range less.Ran {
				ran[name] = true
			}
			if less.Rule != more.Rule {
				t.Errorf("%q: the rule is %q for the small count and %q for the large one", s, less.Rule, more.Rule)
				continue
			}
			if less.Rule != pass {
				continue
			}
			compared()
			growth := checkStepGrowth(t, fmt.Sprintf("%q", s), less, more, max(maxGrowth, kinds[s.kind].limit))
			most[s.kind] = max(most[s.kind], growth)
		}
	}
	checkGrowth(t, kinds, most)
	checkTurns(t, loops, ran)
}
