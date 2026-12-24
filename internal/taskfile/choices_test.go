// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The ends of the messages for DESIGN CHOICES.
const (
	choicesForm = `: write "- <choices>; reason: <place>" for each place, or "none: <cause>"`
	placeForm   = ": write the path of a file from the root of a repository of the task, " +
		"with an optional #<heading>, an https:// address, or open"
)

const (
	noChoice   = "none: a bug fix only"
	item       = "- the flag; reason: "
	goodChoice = item + "docs/a.md"
	goneChoice = item + "docs/gone.md"
	// goneLine and noteLine are the lines for the place docs/gone.md with a
	// worktree and with none.
	goneLine = `report-developer.md: bad-value: DESIGN CHOICES: item 1: the place "docs/gone.md" ` +
		"is no file in a worktree of the task" + placeForm
	noteLine = "report-developer.md: note: worktrees/ has no folder to look in, " +
		"so no path in DESIGN CHOICES was looked up"
	emptyValue = "empty-field"
	appTree    = "worktrees/app/"
	docA       = "docs/a.md"
)

// choicesFolder is a correct task folder whose report has the VERDICT and the
// DESIGN CHOICES, with a question in OPEN.
func choicesFolder(t *testing.T, verdict, value string) files {
	t.Helper()
	return goodFolder(t).report(output(t, tReport).with(t, "VERDICT", verdict).
		with(t, "OPEN", "Why is the limit 2?").with(t, fChoices, value))
}

// withTree returns in with a worktree that has the places of the tests.
func withTree(in files) files {
	return in.with(appTree+docA, "# A\n").with(appTree+"docs/my page.md", "x").
		with(appTree+"docs/empty.md", "").with(appTree+"main.go", "package main\n")
}

// wantChecked fails t unless the lines of the problems and of the notes of r are want.
func wantChecked(t *testing.T, r *taskfile.Result, want ...string) {
	t.Helper()
	problems := slices.DeleteFunc(slices.Clone(want), func(line string) bool { return line == noteLine })
	wantLines(t, r, problems)
	wantNotes(t, r, slices.Repeat([]string{noteLine}, len(want)-len(problems))...)
}

// TestDesignChoicesField checks that a report with no DESIGN CHOICES, with an
// empty one and with the text of the template gets the form of the field, and that
// a field in an older round does not count.
func TestDesignChoicesField(t *testing.T) {
	t.Parallel()
	g, rp := goodFolder(t), output(t, tReport).with(t, fChoices, noChoice)
	without := rp.without(t, fChoices)
	lacks := "missing-field: lacks the field DESIGN CHOICES" + choicesForm
	cases := []struct{ name, text, want string }{
		{"no field", without.text("Report"), lacks},
		{
			"only an older round has it", rp.text("Report") + "\n" + roundSection("Round 2", without), lacks,
		},
		{
			"no value", rp.with(t, fChoices, "").text("Report"),
			"empty-field: the field DESIGN CHOICES has no value" + choicesForm,
		},
		{
			"the text of the template", rp.with(t, fChoices, value(t, tReport, fChoices)).text("Report"),
			"unfilled-field: the field DESIGN CHOICES still has the text of the template" + choicesForm,
		},
		{
			"another field", rp.without(t, "FILE").text("Report"), "missing-field: lacks the field FILE",
		},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantChecked(t, run(t, g.with(fileReportDev, c.text)), fileReportDev+": "+c.want)
		})
	}
}

// goodChoices returns values of DESIGN CHOICES that pass with a worktree. Some of
// them are wrong in a way that the check cannot see (ADR 0051).
func goodChoices() []string {
	return []string{
		noChoice, "- " + noChoice, "None: a bug fix\nin two files", "none: a bug fix\n\nIt changes no limit.",
		"n/a: a review task", "no: the limit is not new", "none: the user chose it", "none: todo", "none: ?",
		goodChoice, "* the flag; reason: docs/a.md", "1. the flag; reason: docs/a.md", "-  the flag; reason: docs/a.md",
		goodChoice + "\n  - the limit; reason: docs/a.md", goodChoice + "\n- the limit; reason: main.go",
		"- the flag; Reason: `docs/a.md`", "- the flag;\n  reason: docs/a.md", "- the flag\n  ; reason: docs/a.md",
		"- the flag\nand the limit; reason: docs/a.md", "- the flag, the limit; reason: docs/a.md",
		"- the flag: its default; reason: docs/a.md", "- all; reason: docs/a.md", "- ?; reason: docs/a.md",
		"- none, the rule is new; reason: docs/a.md",
		item + "docs/a.md#any-text", item + "docs/a.md#a#b", item + "docs/a.md#", item + "main.go#L3",
		item + "docs/my page.md", item + "docs/empty.md", item + "link.md", item + "out.md",
		item + "https://example.com/t/1", item + "https://example.com/a#b", item + "https://localhost",
	}
}

// refusedChoice is a value of DESIGN CHOICES, the kind of its problem and the
// message after the name of the field.
type refusedChoice struct{ value, kind, message string }

// refusedForms returns the values that are not in the form.
func refusedForms() []refusedChoice {
	const (
		word   = " is only a word for none" + choicesForm
		cause  = " gives no reason after the word for none" + choicesForm
		both   = " has a list or a reason after the word for none" + choicesForm
		text   = " still has the text of the form" + choicesForm
		more   = `: item 1 has more than one "; reason:"` + choicesForm
		lacks  = `: item 1 has no "; reason: <place>"` + choicesForm
		nobody = ": item 1 names no choice" + choicesForm
	)
	noItem := func(line string) string { return `: "` + line + `" is no item of a list` + choicesForm }
	return []refusedChoice{
		{noneValue, emptyValue, word},
		{"None.", emptyValue, word},
		{"- none", emptyValue, word},
		{"**none**", emptyValue, word},
		{"n/a", emptyValue, word},
		{"none:", emptyValue, cause},
		{"none: none", emptyValue, cause},
		{"none: <cause>", kBadValue, text},
		{"none: see the list\n" + goneChoice, kBadValue, both},
		{"none: see the list\n  " + goneChoice, kBadValue, both},
		{"none: see the list\n* the flag; reason: docs/gone.md", kBadValue, both},
		{"none: see the list\n1. the flag; reason: docs/gone.md", kBadValue, both},
		{"none: see the list\n- the flag", kBadValue, both},
		{"none:\n" + goneChoice, kBadValue, both},
		{"- none: see the list\n" + goodChoice, kBadValue, both},
		{"none: see below; reason: docs/gone.md", kBadValue, both},
		{"none: see below\n\nthe flag; reason: docs/gone.md", kBadValue, both},
		{"no choice was made", kBadValue, noItem("no choice was made")},
		{"none, a bug fix only", kBadValue, noItem("none, a bug fix only")},
		{"none - a bug fix only", kBadValue, noItem("none - a bug fix only")},
		{"the flag; reason: docs/a.md", kBadValue, noItem("the flag; reason: docs/a.md")},
		{"The choices are\nthese:\n" + goodChoice, kBadValue, noItem("The choices are")},
		{goodChoice + "\n\nNo other one.", kBadValue, noItem("No other one.")},
		{"- the flag: docs/a.md", kBadValue, lacks},
		{"- the flag; reasons: docs/a.md", kBadValue, lacks},
		{"- the flag, reason: docs/a.md", kBadValue, lacks},
		{"- the flag\n  - the limit; reason: docs/a.md", kBadValue, lacks},
		{goneChoice + "; reason: docs/a.md", kBadValue, more},
		{goneChoice + "; the limit; reason: docs/a.md", kBadValue, more},
		{"- ; reason: docs/a.md", kBadValue, nobody},
		{"- none; reason: docs/a.md", kBadValue, nobody},
		{"- <choices>; reason: docs/a.md", kBadValue, ": item 1" + text},
	}
}

// refusedPlaces returns the items whose place is refused.
func refusedPlaces() []refusedChoice {
	var out []refusedChoice
	for _, group := range []struct {
		why    string
		places []string
	}{
		{"is no file in a worktree of the task", []string{
			"docs/gone.md", "docs/gone.md#x", "Docs/a.md", "docs", "dead.md", "docs/a.md:12", "docs/a.md.",
			"docs/a.md?x", "docs/a.md, section 2", "docs/a.md, main.go", "[a](docs/a.md)", "<place>", "T-12",
			"the user chose it", noneValue, "unknown, asked in OPEN", "open.",
		}},
		{"is no path from the root of a repository", []string{
			"", "/etc/hosts", "../task-brief.md", "./docs/a.md", "docs/", "#x", "http://example.com/t/1",
			"HTTPS://example.com/t/1",
		}},
		{`has a blank after the "#"`, []string{"docs/a.md#the choices"}},
		{"is no address", []string{"https://", "https:///t", "https://example.com/a b"}},
	} {
		for _, place := range group.places {
			out = append(out, refusedChoice{
				item + place, kBadValue, `: item 1: the place "` + place + `" ` + group.why + placeForm,
			})
		}
	}
	return out
}

// TestDesignChoicesValues checks the result and the whole message of each value
// of DESIGN CHOICES, in a task with a worktree.
func TestDesignChoicesValues(t *testing.T) {
	t.Parallel()
	refused := slices.Concat(refusedForms(), refusedPlaces())
	const wantPasses, wantRefused = 35, 61
	if len(goodChoices()) != wantPasses || len(refused) != wantRefused {
		t.Fatalf("%d values pass and %d are refused, want %d and %d",
			len(goodChoices()), len(refused), wantPasses, wantRefused)
	}
	check := func(t *testing.T, value string, want ...string) {
		t.Helper()
		dir := writeFolder(t, withTree(choicesFolder(t, doneValue, value)))
		outside := filepath.Join(t.TempDir(), "out.md")
		err := os.WriteFile(outside, nil, 0o600)
		for link, target := range map[string]string{"link.md": docA, "dead.md": "docs/gone.md", "out.md": outside} {
			if err == nil {
				err = os.Symlink(target, filepath.Join(dir, appTree, link))
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		r, err := taskfile.Check(dir, nil, coreTemplates(t))
		if err != nil {
			t.Fatal(err)
		}
		wantChecked(t, r, want...)
	}
	compared := testutil.CountCases(t, wantPasses+wantRefused)
	for _, v := range goodChoices() {
		t.Run("passes: "+v, func(t *testing.T) {
			t.Parallel()
			defer compared()
			check(t, v)
		})
	}
	for _, c := range refused {
		t.Run("refused: "+c.value, func(t *testing.T) {
			t.Parallel()
			defer compared()
			check(t, c.value, fileReportDev+": "+c.kind+": DESIGN CHOICES"+c.message)
		})
	}
	t.Logf("%d values of DESIGN CHOICES pass and %d are refused", wantPasses, wantRefused)
}

// TestDesignChoicesEachItem checks that each item is checked, and that a message
// has the number of its item.
func TestDesignChoicesEachItem(t *testing.T) {
	t.Parallel()
	line := func(n string) string { return strings.Replace(goneLine, "item 1", "item "+n, 1) }
	value := goneChoice + "\n  " + goneChoice + "\n" + goodChoice + "\n\n" + goneChoice
	wantChecked(t, run(t, withTree(choicesFolder(t, doneValue, value))), line("1"), line("2"), line("4"))
}

// TestDesignChoicesWorktrees checks where a path is looked up: in each folder of
// worktrees/. With no such folder the form is still checked, and a path gives one
// note and no problem.
func TestDesignChoicesWorktrees(t *testing.T) {
	t.Parallel()
	both := goneChoice + "\n- the limit; reason: docs/gone.md"
	gone := choicesFolder(t, doneValue, goneChoice)
	const inApp, inLib = appTree + "docs/gone.md", "worktrees/lib/docs/gone.md"
	cases := []struct {
		name string
		in   files
		want []string
	}{
		{"no worktree", choicesFolder(t, doneValue, both), []string{noteLine}},
		{"worktrees is a file", gone.with("worktrees", "x"), []string{noteLine}},
		{"worktrees has only a file", gone.with("worktrees/notes.txt", "x"), []string{noteLine}},
		{"no worktree and no path", choicesFolder(t, doneValue, "- a; reason: https://example.com"), nil},
		{"no worktree and no choice", choicesFolder(t, doneValue, noChoice), nil},
		{
			"no worktree and a wrong form", choicesFolder(t, doneValue, "- the flag; reason: /etc/hosts"),
			[]string{fileReportDev + `: bad-value: DESIGN CHOICES: item 1: the place "/etc/hosts" ` +
				"is no path from the root of a repository" + placeForm},
		},
		{"two worktrees, the first has it", gone.with(inApp, "x").with("worktrees/lib/x", ""), nil},
		{"two worktrees, the second has it", withTree(gone).with(inLib, "x"), nil},
		{"two worktrees, none has it", withTree(gone).with("worktrees/lib/x", ""), []string{goneLine}},
	}
	compared := testutil.CountCases(t, 9)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantChecked(t, run(t, c.in), c.want...)
		})
	}
}

// TestDesignChoicesExactName checks that a name of another case is no file, on a
// disk that finds it: the disk finds a.md, and the listing of its folder does not
// have that name.
func TestDesignChoicesExactName(t *testing.T) {
	t.Parallel()
	dir := writeFolder(t, withTree(choicesFolder(t, doneValue, goodChoice)))
	listing := func(folder string) ([]fs.DirEntry, error) {
		entries, err := os.ReadDir(folder)
		if err != nil {
			return nil, fmt.Errorf("list: %w", err)
		}
		if filepath.Base(folder) == "docs" {
			entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return e.Name() == "a.md" })
		}
		return entries, nil
	}
	r, err := taskfile.CheckWith(listing, dir, nil, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	wantChecked(t, r, strings.Replace(goneLine, "docs/gone.md", docA, 1))
}

// TestDesignChoicesOpen checks the place open with each VERDICT of a report: a
// report that is done has no reason that is still open.
func TestDesignChoicesOpen(t *testing.T) {
	t.Parallel()
	const refused = `report-developer.md: bad-value: DESIGN CHOICES: item 1: the place "open" does not go with ` +
		"VERDICT done: write the place of the reason, or report needs-decision and ask for it in OPEN"
	cases := []struct {
		verdict, place string
		want           []string
	}{
		{doneValue, stateOpen, []string{refused}},
		{doneValue, "`Open`", []string{strings.Replace(refused, `"open"`, `"Open"`, 1)}},
		{vBlocked, stateOpen, nil},
		{vNeeds, stateOpen, nil},
		{vNeeds, "`Open`", nil},
		{vFailed, stateOpen, nil},
	}
	compared := testutil.CountCases(t, 6)
	for _, c := range cases {
		t.Run(c.verdict+" "+c.place, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantChecked(t, run(t, choicesFolder(t, c.verdict, "- the limit; reason: "+c.place)), c.want...)
		})
	}
}

// TestDesignChoicesRounds checks that only the newest round of a report counts.
func TestDesignChoicesRounds(t *testing.T) {
	t.Parallel()
	g, rp := withTree(goodFolder(t)), output(t, tReport)
	good, gone := rp.with(t, fChoices, goodChoice), rp.with(t, fChoices, goneChoice)
	wantChecked(t, run(t, g.with(fileReportDev, gone.text("Report")+"\n"+roundSection("Round 2", good))))
	wantChecked(t, run(t, g.with(fileReportDev, good.text("Report")+"\n"+roundSection("Round 2", gone))), goneLine)
}

// TestListsChoicesFirst checks that the first text of the findings of a review and
// of the facts of a verdict asks for the list of the design choices.
func TestListsChoicesFirst(t *testing.T) {
	t.Parallel()
	const first = "\n\nList first each design choice of the diff with the place of its reason, " +
		"as the review rubric says.\n\n"
	compared := testutil.CountCases(t, 2)
	for name, heading := range map[string]string{tReview: "## Findings", tVerdict: "## Facts"} {
		compared()
		if !strings.Contains(template(t, name), "\n"+heading+first) {
			t.Errorf("the template %s does not start %q with %q", name, heading, first)
		}
	}
}
