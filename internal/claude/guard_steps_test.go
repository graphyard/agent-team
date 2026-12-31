// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// maxStepCalls is the most function calls of Python that a reading makes for each step that it counts. The guard makes
// at most 2,178 with Python 3.10 to 3.14. With one of these faults, it makes 6,000 or more in a shape: the words of a
// brace have no unit, the texts of a cd are not kept, or a cat neither counts the files of a glob nor keeps its answer
// for them. When only the unit of these files is missing, TestGuardVariableLimits fails and not this test.
const maxStepCalls = 3000

// secondReading is the start of a program that measures the work of the reading with the second value in a loop of two
// values. The program defines begin and end, which start and stop its measure. rule_of returns the rule that refuses
// the loop, pass when no rule does, or none when the second value adds no reading. It puts the steps that the reading
// adds into second.
const secondReading = loadGuard + `import itertools
data = json.load(sys.stdin)
given_readings, first, second = guard.given_readings, [], []


def second_reading(commands, start, values, again=False):
    """Yield the given readings of a call. Put the steps after its first one into first, and those of the second
    one, when there is one, into second."""
    readings = given_readings(commands, start, values, again)
    if first:
        yield from readings  # The readings of a text in a reading.
        return
    first.append(None)
    yield from itertools.islice(readings, 1)
    first[0] = guard.Work.done
    begin()
    for reading in readings:
        yield reading
        second.append(guard.Work.done - first[0])
    end()


def rule_of(command):
    forget()
    first.clear()
    second.clear()
    try:
        guard.check_call("Bash", {"cwd": data["folder"], "agent_id": "x", "tool_input": {}},
                         "%sfor w in v0 v1; do %s; done%s" % (command["before"], command["body"], command["after"]))
    except guard.Refusal as refusal:
        return refusal.rule
    finally:
        end()
    return "pass" if second else "none"


guard.given_readings = second_reading
`

// stepsProgram prints, for each command of its input, its rule_of. It also prints the function calls of Python that
// the reading with the second value makes for each step that it adds, and the names that the guard compares a program
// with. It uses no clock.
const stepsProgram = secondReading + `import ast, cProfile, re
PROGRAM = r"name|name_of\(.*\)|\w+\[0\]\.value|subcommand(\.value)?"


def begin():
    profile.enable()


def end():
    profile.disable()


def shape(command):
    global profile  # begin and end use it.
    calls, profile = 0, cProfile.Profile()
    rule = rule_of(command)
    if rule == "pass":
        calls = sum(entry.callcount for entry in profile.getstats()) / max(second[-1], 1e-6)
    return {"rule": rule, "calls": calls}


names = {name.split()[-1] for name in guard.READERS}
with open(sys.argv[1], encoding="utf-8") as file:
    tree = ast.parse(file.read())
for node in ast.walk(tree):
    if isinstance(node, ast.Compare) and re.fullmatch(PROGRAM, ast.unparse(node.left)):
        for part in node.comparators:
            try:
                value = eval(compile(ast.Expression(part), "guard", "eval"), vars(guard))
            except NameError:
                continue  # A variable of a function.
            names |= {value} if isinstance(value, str) else set(value or ())
print(json.dumps({"names": sorted(names - {""}), "shapes": [shape(command) for command in data["commands"]]}))
`

// stepCommand is a loop over the variable w that runs body.
type stepCommand struct {
	Before string `json:"before"`
	Body   string `json:"body"`
	After  string `json:"after"`
}

// stepShape is a program in the command form with a kind of argument.
type stepShape struct{ form, program, kind string }

func (s stepShape) command(f *valuesFixture, kinds map[string]stepKind) stepCommand {
	kind := kinds[s.kind]
	body := strings.NewReplacer("%p", s.program, "%a", kind.arg).Replace(s.form)
	behind := strings.ReplaceAll(kind.behind, "%c", body)
	return stepCommand{f.expand(kind.start), f.expand(kind.before + body + behind), kind.end}
}

// stepShapes returns each program of sections with each of kinds.
func stepShapes(sections map[string][]string, kinds map[string]stepKind) []stepShape {
	shapes, names := []stepShape{}, slices.Sorted(maps.Keys(kinds))
	for _, form := range slices.Sorted(maps.Keys(sections)) {
		for program := range strings.FieldsSeq(strings.Join(sections[form], " ")) {
			for _, kind := range names {
				shapes = append(shapes, stepShape{form, program, kind})
			}
		}
	}
	return shapes
}

// stepRefusal is a line of guard-step-refusals.txt: the rule of the shapes that have one of each of its names, which
// are the kinds, the forms and the programs. used has the names that a shape needs.
type stepRefusal struct {
	line, rule string
	names      [3][]string
	used       map[string]bool
}

// has reports whether s is a shape of r, and marks the names of s as used. A * at the end of a name stands for each
// text.
func (r *stepRefusal) has(s stepShape) bool {
	found := []string{}
	for i, part := range []string{s.kind, s.form, s.program} {
		at := slices.IndexFunc(r.names[i], func(name string) bool {
			start, open := strings.CutSuffix(name, "*")
			return name == part || open && strings.HasPrefix(part, start)
		})
		if at < 0 {
			return false
		}
		found = append(found, r.names[i][at])
	}
	for _, name := range found {
		r.used[name] = true
	}
	return true
}

// stepRefusals returns the lines of guard-step-refusals.txt.
func stepRefusals(t *testing.T) []stepRefusal {
	t.Helper()
	data, err := os.ReadFile(testutil.Testdata(t, "guard-step-refusals.txt"))
	if err != nil {
		t.Fatal(err)
	}
	refusals, reason := []stepRefusal{}, ""
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if head, ok := strings.CutPrefix(line, "== "); ok {
			reason = head
		} else if line != "" && !strings.HasPrefix(line, "#") {
			parts := strings.Split(line, " | ")
			if reason == "" || len(parts) != 4 {
				t.Fatalf("the line %q has no reason or not 4 parts", line)
			}
			names := [3][]string{strings.Split(parts[1], ", "), strings.Split(parts[2], ", "), strings.Fields(parts[3])}
			refusals = append(refusals, stepRefusal{line, parts[0], names, map[string]bool{}})
		}
	}
	return refusals
}

// checkPrograms reports a name that the guard compares a program with and that has no row, and a line of the names
// that are no program that is not needed.
func checkPrograms(t *testing.T, names []string, shapes []stepShape, without []string) {
	t.Helper()
	rows := map[string]bool{}
	for _, s := range shapes {
		rows[s.program] = true
	}
	other := map[string]bool{}
	for _, line := range without {
		words, reason, _ := strings.Cut(line, ": ")
		for word := range strings.FieldsSeq(words) {
			other[word] = true
			if reason == "" || rows[word] || !slices.Contains(names, word) {
				t.Errorf("the name %s has no reason, has a row, or is not in the guard", word)
			}
		}
	}
	if len(names) < 250 {
		t.Errorf("the guard compares a program with %d names, want at least 250", len(names))
	}
	for _, name := range names {
		if !rows[name] && !other[name] {
			t.Errorf("the guard has a rule for the program %s, and guard-step-programs.txt has no row for it", name)
		}
	}
}

// stepCommands returns the command of each shape with kinds.
func stepCommands(f *valuesFixture, shapes []stepShape, kinds map[string]stepKind) []stepCommand {
	commands := make([]stepCommand, 0, len(shapes))
	for _, s := range shapes {
		commands = append(commands, s.command(f, kinds))
	}
	return commands
}

// stepAnswers is what a program with secondReading prints: names of the guard, and an answer for each command.
type stepAnswers[R any] struct {
	Names  []string `json:"names"`
	Shapes []R      `json:"shapes"`
}

// askShapes asks program, which starts with secondReading, for commands with the guard of member.
func askShapes[R any](t *testing.T, f *valuesFixture, member, program string, commands []stepCommand) stepAnswers[R] {
	t.Helper()
	var names atomic.Pointer[[]string] // Each part gives the same names.
	shapes := inParts(t, member, commands, func(t *testing.T, commands []stepCommand) []R {
		t.Helper()
		var found stepAnswers[R]
		input := map[string]any{"folder": f.expand("{own}"), "commands": commands}
		askGuard(t, f.guards[member], program, input, &found)
		names.Store(&found.Names)
		return found.Shapes
	})
	return stepAnswers[R]{*names.Load(), shapes}
}

// stepResult is the answer of stepsProgram for one shape.
type stepResult struct {
	Rule  string  `json:"rule"`
	Calls float64 `json:"calls"`
}

// TestGuardStepsCountEachLoop finds a loop of the guard that a value of a variable repeats and that no step counts. It
// has no clock: it counts the function calls of Python that one more value adds, for each step that it adds. Its
// shapes are each program that the guard has a rule for with each of stepKinds, and the checks are over all of them. It
// does not find a loop that calls no function (TestGuardStepsGrowWithWork does), or a loop over something that no
// kind has.
func TestGuardStepsCountEachLoop(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	f.addMany(t, 20, 800, "v")
	sections := bashForms(t, "guard-step-programs.txt")
	without := sections["no program"]
	delete(sections, "no program")
	kinds := stepKinds()
	shapes := stepShapes(sections, kinds)
	answers := askShapes[stepResult](t, f, memberDev, stepsProgram, stepCommands(f, shapes, kinds))
	checkPrograms(t, answers.Names, shapes, without)
	refusals, compared, most := stepRefusals(t), testutil.CountCases(t, 4502), 0.0
	for i, got := range answers.Shapes {
		rule := "pass"
		if at := slices.IndexFunc(refusals, func(r stepRefusal) bool { return r.has(shapes[i]) }); at >= 0 {
			rule = refusals[at].rule
		}
		if got.Rule != rule {
			t.Errorf("%q: the rule of the loop is %q, and guard-step-refusals.txt has %q", shapes[i], got.Rule, rule)
		}
		if got.Rule == "pass" {
			compared()
			most = max(most, got.Calls)
		}
		if got.Calls > maxStepCalls {
			t.Errorf("%q: %.0f function calls for a step, want at most %d: a loop has no unit or no kept answer",
				shapes[i], got.Calls, maxStepCalls)
		}
	}
	for _, r := range refusals {
		for _, name := range slices.Concat(r.names[:]...) {
			if !r.used[name] {
				t.Errorf("no shape needs the name %q of the line %q", name, r.line)
			}
		}
	}
	t.Logf("%d shapes, with at most %.0f function calls for a step", len(shapes), most)
}
