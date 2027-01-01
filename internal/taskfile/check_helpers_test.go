// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
)

// folderName is the name of the task folder of the tests; it is the TASK ID.
const folderName = "2026-12-17-demo"

// Names of the members and files that the tests use.
const (
	memberDev       = "developer"
	memberReviewer  = "reviewer"
	memberAdversary = "adversarial-reviewer"
	fileTaskBrief   = "task-brief.md"
	fileBriefDev    = "brief-developer.md"
	fileRoundOneDev = "brief-developer-fix-1.md"
	fileReportDev   = "report-developer.md"
	fileBriefRev    = "brief-reviewer.md"
	fileReviewRev   = "review-reviewer.md"
	fileBriefAdv    = "brief-adversarial-reviewer.md"
	fileVerdictAdv  = "verdict-1-adversarial-reviewer.md"
	fileLog         = "log.md"
	fileNotes       = "notes.md" // not a task file
)

// Values that the tests use more than once.
const (
	someCommit = "0123456789abcdef0123456789abcdef01234567"
	noneValue  = "none"
	doneValue  = "done"
	zeroCounts = "P0 0, P1 0, P2 0"
	validItems = "- D1 [command] serves T1: run the tests\n- D2 [file] serves T1, T2: the doc exists"
	metItems   = "- D1: met: the tests pass\n- D2: met: the doc exists"
	unmetItems = "- D1: met: x\n- D2: not met: y"
	taskItems  = "- T1: The thing works\n- T2: The docs agree"
)

// The values of VERDICT.
const (
	vApprove = "approve"
	vNits    = "approve-with-nits"
	vChanges = "changes-requested"
	vBlocked = "blocked"
	vNeeds   = "needs-decision"
	vFailed  = "failed"
	vMerge   = "merge"
	vNoMerge = "no merge"
)

// The tokens of the problem kinds that the tests name.
const (
	kMissing  = "missing-field"
	kHeading  = "heading-before-header"
	kBadValue = "bad-value"
	kFileName = "file-name"
	kDoneWhen = "done-when"
)

// one returns the want of a test with one problem: "<file>: <kind>".
func one(file, kind string) []string { return []string{file + ": " + kind} }

// missing returns the want of a test with n problems missing-field in the file.
func missing(file string, n int) []string { return slices.Repeat(one(file, kMissing), n) }

// kv is a field line with its value.
type kv struct{ name, value string }

// fields is the header of a file, in order.
type fields []kv

// index returns the position of the field name, or fails t.
func (f fields) index(t *testing.T, name string) int {
	t.Helper()
	i := slices.IndexFunc(f, func(e kv) bool { return e.name == name })
	if i < 0 {
		t.Fatalf("no field %s", name)
	}
	return i
}

// with returns a copy of f with the value of the field name replaced.
func (f fields) with(t *testing.T, name, value string) fields {
	t.Helper()
	out := slices.Clone(f)
	out[out.index(t, name)].value = value
	return out
}

// without returns a copy of f with the field name removed.
func (f fields) without(t *testing.T, name string) fields {
	t.Helper()
	i := f.index(t, name)
	return slices.Delete(slices.Clone(f), i, i+1)
}

// swap returns a copy of f with the fields a and b exchanged.
func (f fields) swap(t *testing.T, a, b string) fields {
	t.Helper()
	out := slices.Clone(f)
	i, j := out.index(t, a), out.index(t, b)
	out[i], out[j] = out[j], out[i]
	return out
}

// plus returns a copy of f with the field line name: value added at the end.
func (f fields) plus(name, value string) fields {
	return append(slices.Clone(f), kv{name, value})
}

// text renders f as a file: the title line, a blank line and the field lines.
// A value with a line break starts on the line after the name.
func (f fields) text(title string) string {
	var lines []string
	if title != "" {
		lines = append(lines, "# "+title, "")
	}
	for _, e := range f {
		if strings.Contains(e.value, "\n") {
			lines = append(lines, e.name+":", e.value)
		} else {
			lines = append(lines, e.name+": "+e.value)
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// coreTemplates returns the 11 templates of the core library by name.
func coreTemplates(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, name := range coreTemplateFiles(t) {
		out[name] = []byte(template(t, name))
	}
	return out
}

// filled returns the header of the template name, with a default value for
// each field and the values of over.
func filled(t *testing.T, name string, over map[string]string) fields {
	t.Helper()
	header := taskfile.HeaderFields([]byte(template(t, name)))
	out := make(fields, 0, len(header))
	for _, f := range header {
		v, ok := over[f.Name]
		if !ok {
			v = "filled"
		}
		out = append(out, kv{f.Name, v})
	}
	return out
}

// taskBrief is a correct task brief.
func taskBrief(t *testing.T) fields {
	t.Helper()
	return filled(t, tTaskBrief, map[string]string{
		fTaskID: folderName, "GOAL": "Add the thing", "CONTEXT": noneValue, "PERSONAS": noneValue,
		"CONSTRAINTS": noneValue, fDoneWhen: taskItems,
	})
}

// brief is a correct first brief for member from the template tmpl.
func brief(t *testing.T, tmpl, member string) fields {
	t.Helper()
	return filled(t, tmpl, map[string]string{
		fTemplate: tmpl, fTaskID: folderName, fMember: member, "ROUND": "first brief", "BUILDS ON": noneValue,
		"TASK GOAL": "Add the thing", "TASK DONE WHEN": taskItems, fDoneWhen: validItems,
		fDependents: "none: no name is added", fCommit: someCommit, "VERDICT NUMBER": "1",
	})
}

// round is a correct round file of the developer, number n, built on the file builds.
func round(t *testing.T, n int, builds string) fields {
	t.Helper()
	return brief(t, tChangeBrief, memberDev).with(t, "ROUND", "Fix round "+strconv.Itoa(n)).with(t, "BUILDS ON", builds)
}

// output is a correct output file of kind tmpl (report, review or verdict).
func output(t *testing.T, tmpl string) fields {
	t.Helper()
	over := map[string]string{
		fVerdict: doneValue, fFile: noneValue, fOpen: noneValue, fDoneWhen: metItems,
		fCommit: someCommit, "FINDINGS": zeroCounts, fChoices: "none: a bug fix only",
	}
	switch tmpl {
	case tReview:
		over["VERDICT"] = vApprove
	case tVerdict:
		over["VERDICT"] = vMerge
	default:
	}
	return filled(t, tmpl, over)
}

// files is the content of the files of a task folder, by file name.
type files map[string]string

// goodFolder returns a task folder that passes: the task brief, and for the
// developer, the reviewer and the adversarial reviewer a first brief and an
// output file.
func goodFolder(t *testing.T) files {
	t.Helper()
	return files{
		fileTaskBrief:  taskBrief(t).text("Task brief"),
		fileBriefDev:   brief(t, tChangeBrief, memberDev).text("Brief"),
		fileReportDev:  output(t, tReport).text("Report"),
		fileBriefRev:   brief(t, tReviewBrief, memberReviewer).text("Brief"),
		fileReviewRev:  output(t, tReview).text("Review"),
		fileBriefAdv:   brief(t, tVerdictBrief, memberAdversary).text("Brief"),
		fileVerdictAdv: output(t, tVerdict).text("Verdict"),
	}
}

// with returns a copy of f with the file name set to text.
func (f files) with(name, text string) files {
	out := maps.Clone(f)
	out[name] = text
	return out
}

// without returns a copy of f without the file name.
func (f files) without(name string) files {
	out := maps.Clone(f)
	delete(out, name)
	return out
}

// dev returns a copy of f with the first brief of the developer set to fl.
func (f files) dev(fl fields) files { return f.with(fileBriefDev, fl.text("Brief")) }

// report returns a copy of f with the report of the developer set to fl.
func (f files) report(fl fields) files { return f.with(fileReportDev, fl.text("Report")) }

// review returns a copy of f with the review of the reviewer set to fl.
func (f files) review(fl fields) files { return f.with(fileReviewRev, fl.text("Review")) }

// pathOf returns the path in a task folder of the file name: a brief is in
// briefs/, an output file in outputs/ and another file at the top. A name with a
// slash is a path already.
func pathOf(name string) string {
	switch {
	case strings.Contains(name, "/"):
		return name
	case strings.HasPrefix(name, "brief"):
		return "briefs/" + name
	case strings.HasPrefix(name, "report"), strings.HasPrefix(name, "review"), strings.HasPrefix(name, "verdict"),
		strings.HasPrefix(name, "design"):
		return "outputs/" + name
	default:
		return name
	}
}

// writeFolder writes the files into a new task folder, each at its path, and
// returns the path of the folder.
func writeFolder(t *testing.T, in files) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), folderName)
	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range in {
		path := filepath.Join(dir, pathOf(name))
		err = os.MkdirAll(filepath.Dir(path), 0o750)
		if err == nil {
			err = os.WriteFile(path, []byte(text), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// runIn writes the files into a new task folder, runs Check with the templates
// of the core and returns the result and the error.
func runIn(t *testing.T, in files, names ...string) (*taskfile.Result, error) {
	t.Helper()
	return taskfile.Check(writeFolder(t, in), names, coreTemplates(t))
}

// run is runIn that fails t on an error.
func run(t *testing.T, in files, names ...string) *taskfile.Result {
	t.Helper()
	r, err := runIn(t, in, names...)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return r
}

// problemTexts returns the text of each problem of r, sorted.
func problemTexts(r *taskfile.Result, text func(taskfile.Problem) string) []string {
	out := make([]string, len(r.Problems))
	for i, p := range r.Problems {
		out[i] = text(p)
	}
	slices.Sort(out)
	return out
}

// kinds returns "<file>: <kind>" for each problem of r, sorted.
func kinds(r *taskfile.Result) []string {
	return problemTexts(r, func(p taskfile.Problem) string { return p.File + ": " + p.Kind.String() })
}

// lines returns the whole line of each problem of r, sorted.
func lines(r *taskfile.Result) []string { return problemTexts(r, taskfile.Problem.String) }

// wantKinds fails t unless the problems of r are exactly want, in any order.
func wantKinds(t *testing.T, r *taskfile.Result, want ...string) {
	t.Helper()
	want = slices.Sorted(slices.Values(want))
	if got := kinds(r); !slices.Equal(got, want) {
		t.Errorf("problems %q, want %q\nall: %v", got, want, r.Problems)
	}
}

// kindsOf returns the kinds of the problems of r that name file, sorted.
func kindsOf(r *taskfile.Result, file string) []string {
	var out []string
	for _, p := range r.Problems {
		if p.File == file {
			out = append(out, p.Kind.String())
		}
	}
	slices.Sort(out)
	return out
}

// wantOf fails t unless the problems of r in file are exactly the kinds want.
func wantOf(t *testing.T, r *taskfile.Result, file string, want ...string) {
	t.Helper()
	if got := kindsOf(r, file); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("problems of %s: %q, want %q\nall: %v", file, got, want, r.Problems)
	}
}
