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
// at most 2,097 with Python 3.10 to 3.14. When it does not count a brace, or does not keep the answer for the files of
// a glob or the texts of each cd, it makes 5,900 or more in a shape.
const maxStepCalls = 3000

// stepsProgram prints, for each command of its input, the rule that refuses a loop of two values that runs it, pass
// when no rule does, or none when the second value adds no reading. It also prints the function calls of Python that
// the reading with the second value makes for each step that it adds, and the names that the guard compares a program
// with. It uses no clock.
const stepsProgram = loadGuard + `import ast, cProfile, itertools, re
data = json.load(sys.stdin)
given_readings, first, second = guard.given_readings, [], []
PROGRAM = r"name|name_of\(.*\)|\w+\[0\]\.value|subcommand(\.value)?"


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
    profile.enable()
    for reading in readings:
        yield reading
        second.append(guard.Work.done - first[0])
    profile.disable()


def shape(command):
    global profile
    forget()
    first.clear()
    second.clear()
    profile = cProfile.Profile()
    try:
        guard.check_call("Bash", {"cwd": data["folder"], "agent_id": "x", "tool_input": {}},
                         "%sfor w in v0 v1; do %s; done%s" % (command["before"], command["body"], command["after"]))
    except guard.Refusal as refusal:
        return {"rule": refusal.rule, "calls": 0}
    finally:
        profile.disable()
    if not second:
        return {"rule": "none", "calls": 0}
    return {"rule": "pass", "calls": sum(entry.callcount for entry in profile.getstats()) / max(second[-1], 1e-6)}


guard.given_readings = second_reading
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

// stepKind is a kind of argument that a loop of the guard reads: the argument, the text before and behind the
// command, where %c stands for the command, and the text before and behind the loop.
type stepKind struct{ arg, before, behind, start, end string }

// stepKinds returns the kinds of argument by their names.
func stepKinds() map[string]stepKind {
	const files = "{own}/many/*/*"
	brace := "{own}/d/{x" + numbered(7, ",n#") + "}/{x" + numbered(17, ",m#") + "}"
	execs := "find d" + strings.Repeat(" -exec cat {} +", 20) + " -exec "
	path := "{own}/" + strings.Repeat("d/../", 100) + "x"
	few := "(" + numbered(10, "cd {own}/"+strings.Repeat("d/../", 10)+"many/#; ")
	folders := "(" + numbered(20, "cd {own}/"+strings.Repeat("d/../", 30)+"many/#; ")
	return map[string]stepKind{
		"a glob":                  {arg: files},
		"a glob with the value":   {arg: "{own}/many/*/$w*"},
		"a brace":                 {arg: brace},
		"many words":              {arg: strings.Repeat("x ", 150)},
		"a word with many parts":  {arg: strings.Repeat(":x", 200)},
		"many new paths":          {arg: numbered(12, "{own}/$w/# ")},
		"a long path":             {arg: path},
		"unknown options":         {arg: numbered(6, "--u#=x ") + "x"},
		"many folder options":     {arg: strings.Repeat("-C d ", 6) + "x"},
		"a quoted text":           {arg: "'" + strings.Repeat("cat a b; tee c; ", 20) + "'"},
		"a glob of repositories":  {arg: "{own}/many/*/"},
		"many cd and a folder":    {arg: "-C " + path + strings.Repeat(" x", 40), start: few, end: ")"},
		"many cd of a glob":       {arg: "x", start: "(" + strings.Repeat("cd {own}/many/*; ", 10), end: ")"},
		"many cd and redirects":   {arg: "x", behind: numbered(8, " >x#"), start: few, end: ")"},
		"many cd and commands":    {arg: "x", behind: strings.Repeat("; %c", 15), start: folders, end: ")"},
		"many redirects":          {arg: "x", behind: numbered(30, " >x#")},
		"a redirect of a glob":    {arg: "x", behind: " <" + files},
		"many assignments":        {arg: "x", before: numbered(30, "A#=x ")},
		"many wrappers":           {arg: "x", before: strings.Repeat("sudo -A ", 4)},
		"many -exec":              {arg: "x", before: execs, behind: " {} +"},
		"a glob in a text":        {arg: files, before: "flock l -c '", behind: "; ls'"},
		"a glob in a text of git": {arg: files, before: "git submodule foreach '", behind: "'"},
		"a brace in a text":       {arg: brace, before: "flock l -c '", behind: "; ls'"},
	}
}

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

// stepResult is the answer of stepsProgram for one shape.
type stepResult struct {
	Rule  string  `json:"rule"`
	Calls float64 `json:"calls"`
}

// TestGuardStepsCountEachLoop finds a loop of the guard that a value of a variable repeats and that no step counts. It
// has no clock: it counts the function calls of Python that one more value adds, for each step that it adds. Its
// shapes are each program that the guard has a rule for with each of stepKinds, and the checks are over all of them. It
// does not find a loop that calls no function, or a loop over something that no kind has.
func TestGuardStepsCountEachLoop(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	f.addMany(t, 20, 800, "v")
	sections := bashForms(t, "guard-step-programs.txt")
	without := sections["no program"]
	delete(sections, "no program")
	kinds := stepKinds()
	shapes := stepShapes(sections, kinds)
	commands := make([]stepCommand, 0, len(shapes))
	for _, s := range shapes {
		commands = append(commands, s.command(f, kinds))
	}
	var names atomic.Pointer[[]string] // Each part gives the same names.
	results := inParts(t, "shapes", commands, func(t *testing.T, commands []stepCommand) []stepResult {
		t.Helper()
		var found struct {
			Names  []string     `json:"names"`
			Shapes []stepResult `json:"shapes"`
		}
		input := map[string]any{"folder": f.expand("{own}"), "commands": commands}
		askGuard(t, f.guards[memberDev], stepsProgram, input, &found)
		names.Store(&found.Names)
		return found.Shapes
	})
	checkPrograms(t, *names.Load(), shapes, without)
	refusals, compared, most := stepRefusals(t), testutil.CountCases(t, 4497), 0.0
	for i, got := range results {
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
