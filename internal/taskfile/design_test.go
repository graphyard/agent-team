// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The names of the design file and of the brief of its member.
const (
	memberArch    = "architect"
	fileBriefArch = "brief-architect.md"
	fileDesign    = "design-architect.md"
)

// designFields is the number of fields of the design template, and ownFields the
// number of those that only a design has, from GOALS on.
const (
	designFields = 21
	ownFields    = 14
)

// The field of the approval of the owner, and the kind of an empty field.
const (
	fApproval = "APPROVAL"
	kEmpty    = "empty-field"
	kUnfilled = "unfilled-field"
)

// A search of CHANGE KINDS with a place that it must find, and one without.
const (
	goodSearch  = "- Search: `git grep -n Effort`; hits: 1; must find: a.go\n- a.go: change"
	blindSearch = "- Search: `git grep -n Effort`; hits: 1\n- a.go: change"
)

// design is a correct design file.
func design(t *testing.T) fields {
	t.Helper()
	return filled(t, tDesign, map[string]string{
		fVerdict: doneValue, fFile: noneValue, fOpen: noneValue, fDoneWhen: metItems, fChangeKinds: goodSearch,
	})
}

// designFolder returns a task folder that passes, with the design and the brief
// of its member.
func designFolder(t *testing.T) files {
	t.Helper()
	return files{
		fileTaskBrief: taskBrief(t).text("Task brief"),
		fileBriefArch: brief(t, tReviewBrief, memberArch).text("Brief"),
		fileDesign:    design(t).text("Design"),
	}
}

// designCase is one form of a design file: the folder, and the checked files and
// the problems of a default run and of a run that names the design.
type designCase struct {
	name string
	in   files
	// link makes the file in link a link to the design of a correct folder.
	link string
	// named is the name of the run that names a file, fileDesign when empty.
	named      string
	defChecked int
	def        []string
	namedWant  []string
}

// designCases returns the forms of a design file.
func designCases(t *testing.T) []designCase {
	t.Helper()
	good := designFolder(t)
	with := func(fl fields) files { return good.with(fileDesign, fl.text("Design")) }
	set := func(name, value string) files { return with(design(t).with(t, name, value)) }
	// same is a case with one file checked by a run that names it, and the same
	// problems in both runs.
	same := func(name string, in files, want ...string) designCase {
		return designCase{name: name, in: in, defChecked: 3, def: want, namedWant: want}
	}
	// skipped is a case that the default run does not read.
	skipped := func(name string, in files) designCase {
		return designCase{
			name: name, in: in, defChecked: 2, namedWant: one(fileDesign, kFileName),
		}
	}
	strayName := func(file string) designCase {
		c := same("the name "+file, good.without(fileDesign).with(file, good[fileDesign]), one(file, kFileName)...)
		c.named = file
		return c
	}
	misplaced := one(fileDesign, "misplaced")
	needsDecision := design(t).with(t, fVerdict, vNeeds).with(t, "APPROACH", "open").with(t, "APPROVAL", "open")
	link := skipped("a link", good.without(fileDesign))
	link.link = "outputs/" + fileDesign
	noBrief := same("no brief", good.without(fileBriefArch), one(fileDesign, "no-brief")...)
	noBrief.defChecked = 2
	// An old folder has no design: the check of its files does not change.
	old := designCase{name: "a folder with no design", in: goodFolder(t), defChecked: 7}
	old.named = fileReportDev
	return []designCase{
		same("a correct design", good),
		skipped("no design", good.without(fileDesign)),
		same("an empty file", good.with(fileDesign, ""), missing(fileDesign, designFields)...),
		same("the text of the template", set("APPROACH", value(t, tDesign, "APPROACH")),
			one(fileDesign, "unfilled-field")...),
		same("done with a field left open", set("APPROACH", "open"), one(fileDesign, "unfilled-field")...),
		same("needs-decision with fields left open",
			with(needsDecision.with(t, fOpen, "the owner approves the requirements"))),
		strayName("design.md"),
		strayName("design-x-fix-1.md"),
		same("at the top", good.without(fileDesign).with("./"+fileDesign, good[fileDesign]), misplaced...),
		same("in briefs", good.without(fileDesign).with("briefs/"+fileDesign, good[fileDesign]), misplaced...),
		link,
		skipped("a folder", good.without(fileDesign).with("outputs/"+fileDesign+"/x", "x")),
		same("a search with no place to find", set(fChangeKinds, blindSearch), one(fileDesign, "no-control")...),
		same("no change kinds", set(fChangeKinds, noneValue), one(fileDesign, "empty-field")...),
		same("change kinds with no search", set(fChangeKinds, "the field moves to one package")),
		noBrief,
		same("sections after the fields", good.with(fileDesign,
			good[fileDesign]+"\n## Self-check\n\nText: x\n\n## Process notes\n\nNone.\n")),
		old,
		same("a verdict of a review", set(fVerdict, vApprove), one(fileDesign, kBadValue)...),
		same("done with a condition not met", set(fDoneWhen, unmetItems), one(fileDesign, kDoneWhen)...),
		same("needs-decision with no open question", with(needsDecision),
			one(fileDesign, "open-fit")...),
	}
}

// TestDesignFile checks the forms of a design file, each with a default run and
// with a run that names the file.
func TestDesignFile(t *testing.T) {
	t.Parallel()
	cases := designCases(t)
	compared := testutil.CountCases(t, 21)
	for i := range cases {
		c := &cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			c.check(t)
		})
	}
}

// folder writes the task folder of the case and returns its path.
func (c *designCase) folder(t *testing.T) string {
	t.Helper()
	dir := writeFolder(t, c.in)
	if c.link == "" {
		return dir
	}
	target := filepath.Join(t.TempDir(), fileDesign)
	err := os.WriteFile(target, []byte(design(t).text("Design")), 0o600)
	if err == nil {
		err = os.MkdirAll(filepath.Join(dir, "outputs"), 0o750)
	}
	if err == nil {
		err = os.Symlink(target, filepath.Join(dir, c.link))
	}
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// check makes the default run and the named run of the case and compares the
// checked files and the problems of each.
func (c *designCase) check(t *testing.T) {
	t.Helper()
	dir := c.folder(t)
	named := cmp.Or(c.named, fileDesign)
	runs := []struct {
		run     string
		names   []string
		checked int
		want    []string
	}{
		{"default", nil, c.defChecked, c.def},
		{"named", []string{named}, 1, c.namedWant},
	}
	for _, run := range runs {
		r, err := taskfile.Check(dir, run.names, coreTemplates(t))
		if err != nil {
			t.Fatalf("%s run: %v", run.run, err)
		}
		got, want := kinds(r), slices.Sorted(slices.Values(run.want))
		if r.Checked != run.checked || !slices.Equal(got, want) {
			t.Errorf("%s run: checked %d with %q, want %d with %q\nall: %v",
				run.run, r.Checked, got, run.checked, run.want, r.Problems)
		}
	}
}

// TestDesignOpenFields sets each field of a done design in turn to the word
// open. A done design has no field that is left open.
func TestDesignOpenFields(t *testing.T) {
	t.Parallel()
	names := header(t, tDesign)
	if len(names) != designFields {
		t.Fatalf("the design template has %d fields, want %d", len(names), designFields)
	}
	unfilled := one(fileDesign, "unfilled-field")
	wants := map[string][]string{
		// A VERDICT that is not done has no check of open fields.
		fVerdict:  one(fileDesign, kBadValue),
		fDoneWhen: slices.Concat(unfilled, one(fileDesign, kDoneWhen)),
	}
	compared := testutil.CountCases(t, designFields)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			want, special := wants[name]
			if !special {
				want = unfilled
			}
			in := designFolder(t).with(fileDesign, design(t).with(t, name, "open").text("Design"))
			wantKinds(t, run(t, in), want...)
		})
	}
}

// TestDesignNoneWords sets each field that only a design has to each word for
// none, with and without a reason. A done design has no such word without a
// reason, and no word for none as the approval of the owner.
func TestDesignNoneWords(t *testing.T) {
	t.Parallel()
	own := header(t, tDesign)[len(outputHeader()):]
	if len(own) != ownFields || own[0] != "GOALS" {
		t.Fatalf("the design template has the own fields %q, want %d from GOALS on", own, ownFields)
	}
	compared := testutil.CountCases(t, ownFields*6*2)
	for _, name := range own {
		for _, word := range noneWords() {
			for _, reason := range []string{"", ": the task has one place"} {
				value := word + reason
				t.Run(name+" "+value, func(t *testing.T) {
					t.Parallel()
					defer compared()
					var want []string
					if reason == "" || name == fApproval {
						want = one(fileDesign, kEmpty)
					}
					in := designFolder(t).with(fileDesign, design(t).with(t, name, value).text("Design"))
					wantKinds(t, run(t, in), want...)
				})
			}
		}
	}
}

// TestDesignApproval checks the values of APPROVAL in a done design, each with a
// near value that is an approval, and that a design that is not done has no such
// check.
func TestDesignApproval(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value string
		want  string // the kind of the problem, or ""
	}{
		{"open: waits for the owner", kUnfilled},
		{"Open (to do)", kUnfilled},
		{"- open\n- open", kUnfilled},
		{"**open** until Friday", kUnfilled},
		{"none, not asked", kEmpty},
		{"- None yet", kEmpty},
		{"2027-01-01: yes, with no open question", ""},
		{"opened by the owner on 2027-01-01: yes", ""},
		{"no objections, 2027-01-01", ""},
		{"nonetheless approved on 2027-01-01", ""},
	}
	compared := testutil.CountCases(t, 10)
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var want []string
			if tt.want != "" {
				want = one(fileDesign, tt.want)
			}
			in := designFolder(t).with(fileDesign, design(t).with(t, fApproval, tt.value).text("Design"))
			wantKinds(t, run(t, in), want...)
		})
	}
	t.Run("needs-decision", func(t *testing.T) {
		t.Parallel()
		waits := design(t).with(t, fVerdict, vNeeds).with(t, fOpen, "the owner approves the requirements").
			with(t, fApproval, noneValue).with(t, "CASES", noneValue)
		wantKinds(t, run(t, designFolder(t).with(fileDesign, waits.text("Design"))))
	})
}

// TestDesignOneRound checks that a design has no second round section, and that
// a section with no field line is not a round.
func TestDesignOneRound(t *testing.T) {
	t.Parallel()
	top := design(t).with(t, "CASES", "open").text("Design")
	later := "\n## Round 2\n\n" + design(t).text("")
	line := strings.Count(top, "\n") + 2
	waits := design(t).with(t, fVerdict, vNeeds).with(t, fOpen, "the owner approves the requirements")
	tests := []struct {
		name string
		text string
		want []string
	}{
		{
			"a second round hides an open field",
			top + later,
			[]string{fileDesign + ": field-order: line " + strconv.Itoa(line) + `: the section "Round 2" is a ` +
				"second round, but a design is one document: change its fields in place"},
		},
		{"a second round of a design that is not done", waits.text("Design") + later, []string{
			fileDesign + ": field-order: line " + strconv.Itoa(strings.Count(waits.text("Design"), "\n")+2) +
				`: the section "Round 2" is a second round, but a design is one document: change its fields in place`,
		}},
		{
			"sections with no field line",
			design(t).text("Design") + "\n## Process notes\n\n- **Observation:** x\n\n## Self-check\n\nNone.\n",
			nil,
		},
	}
	compared := testutil.CountCases(t, 3)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, designFolder(t).with(fileDesign, tt.text))
			if got := lines(r); !slices.Equal(got, tt.want) {
				t.Errorf("problems %q, want %q", got, tt.want)
			}
		})
	}
}

// TestDesignOpenWord checks which values are the word open, and that only a
// design has this check.
func TestDesignOpenWord(t *testing.T) {
	t.Parallel()
	tests := []struct {
		value string
		open  bool
	}{
		{"open", true},
		{"Open.", true},
		{"`open`", true},
		{"**OPEN**", true},
		{"- open", true},
		{"open: the owner did not answer", false},
		{"the owner left it open", false},
		{"opened", false},
	}
	compared := testutil.CountCases(t, 8)
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var want []string
			if tt.open {
				want = one(fileDesign, "unfilled-field")
			}
			in := designFolder(t).with(fileDesign, design(t).with(t, "APPROACH", tt.value).text("Design"))
			wantKinds(t, run(t, in), want...)
		})
	}
	t.Run("a report", func(t *testing.T) {
		t.Parallel()
		r := run(t, goodFolder(t).report(output(t, tReport).with(t, "SUMMARY", "open")))
		if r.Checked != 7 || len(r.Problems) != 0 {
			t.Errorf("checked %d, problems %v; want 7 and none", r.Checked, r.Problems)
		}
	})
}
