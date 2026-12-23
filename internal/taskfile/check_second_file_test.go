// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The tests of this file are of the checks that read a second file.

const (
	// servesT9 is the DONE WHEN of a brief that names a condition of the task
	// by the ID T9, and reportD1 the DONE WHEN of its report.
	servesT9 = "- D1 [command] serves T9: run it"
	reportD1 = "- D1: met: the tests pass"
	lacksT9  = "D1 serves T9, which task-brief.md lacks"
)

// taskBriefState is a state of task-brief.md in a folder with a brief that
// serves T9 and its report.
type taskBriefState struct {
	name string
	// set puts the state into the task folder dir, which has no task-brief.md.
	set func(t *testing.T, dir string)
	// found reports whether the folder has a regular file task-brief.md, and
	// skipRoot that root cannot make the state.
	found, skipRoot bool
	// own are the problems of task-brief.md, and lacks reports whether the brief
	// gets the problem of the ID that task-brief.md lacks.
	own   []string
	lacks bool
}

// writeTaskBrief returns a set function that writes text as task-brief.md.
func writeTaskBrief(text string) func(*testing.T, string) {
	return func(t *testing.T, dir string) {
		t.Helper()
		err := os.WriteFile(filepath.Join(dir, fileTaskBrief), []byte(text), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}
}

// taskBriefStates are the states of task-brief.md.
func taskBriefStates(t *testing.T) []taskBriefState {
	t.Helper()
	tb := taskBrief(t)
	with := func(items string) func(*testing.T, string) {
		return writeTaskBrief(tb.with(t, fDoneWhen, items).text("Task brief"))
	}
	noTaskBrief := []string{"no-task-brief"}
	badItem := []string{kDoneWhen}
	return []taskBriefState{
		{name: "missing", set: func(*testing.T, string) {}, own: noTaskBrief},
		{name: "a symbolic link", own: noTaskBrief, set: func(t *testing.T, dir string) {
			t.Helper()
			err := os.Symlink(fileBriefDev, filepath.Join(dir, fileTaskBrief))
			if err != nil {
				t.Fatal(err)
			}
		}},
		{name: "a folder", own: noTaskBrief, set: func(t *testing.T, dir string) {
			t.Helper()
			err := os.Mkdir(filepath.Join(dir, fileTaskBrief), 0o750)
			if err != nil {
				t.Fatal(err)
			}
		}},
		{
			name: "cannot be read", found: true, skipRoot: true, own: []string{kFileName},
			set: func(t *testing.T, dir string) {
				t.Helper()
				writeTaskBrief(tb.text("Task brief"))(t, dir)
				err := os.Chmod(filepath.Join(dir, fileTaskBrief), 0)
				if err != nil {
					t.Fatal(err)
				}
			},
		},
		{name: "0 bytes", set: writeTaskBrief(""), found: true, own: slices.Repeat([]string{kMissing}, 8), lacks: true},
		{
			name: "no DONE WHEN", set: writeTaskBrief(tb.without(t, fDoneWhen).text("Task brief")),
			found: true, own: []string{kMissing}, lacks: true,
		},
		{name: "an item with no ID", set: with("- it works"), found: true, own: badItem, lacks: true},
		{name: "an item with no colon", set: with("- T1 it works"), found: true, own: badItem, lacks: true},
		{name: "an item of placeholders", set: with("- T1 : <condition>"), found: true, own: badItem, lacks: true},
		{
			name: "one valid item and one bad item", set: with("- T1: it works\n- it works"),
			found: true, own: badItem, lacks: true,
		},
		{name: "correct, without T9", set: with(taskItems), found: true, lacks: true},
		{name: "correct, with T9", set: with("- T9: it works"), found: true},
	}
}

// taskBriefRun is a run of the check on a folder with a state of task-brief.md.
type taskBriefRun struct {
	name  string
	names []string
	// files is the number of checked files beside task-brief.md, and reads
	// whether the run reads task-brief.md.
	files int
	reads bool
}

// want returns the problems of the run in the state st.
func (r taskBriefRun) want(st taskBriefState) []string {
	if !r.reads {
		return nil
	}
	var problems []string
	for _, k := range st.own {
		problems = append(problems, one(fileTaskBrief, k)...)
	}
	if st.lacks {
		problems = append(problems, one(fileBriefDev, kDoneWhen)...)
	}
	return problems
}

// checked returns the number of files that the run checks in the state st.
func (r taskBriefRun) checked(st taskBriefState) int {
	if r.reads && st.found {
		return r.files + 1
	}
	return r.files
}

// check runs the check on a new folder with the files in and the state st.
func (r taskBriefRun) check(t *testing.T, st taskBriefState, in files) {
	t.Helper()
	dir := writeFolder(t, in)
	st.set(t, dir)
	res, err := taskfile.Check(dir, r.names, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, r.want(st)...)
	if res.Checked != r.checked(st) {
		t.Errorf("checked %d files, want %d", res.Checked, r.checked(st))
	}
	if got := strings.Contains(messages(res), lacksT9); got != (r.reads && st.lacks) {
		t.Errorf("problems %q: has %q is %t", messages(res), lacksT9, got)
	}
	// A task-brief.md that is a link or a folder is not read: it counts as none.
	const noBrief = "has a brief from the templates and no " + fileTaskBrief
	if got := strings.Contains(messages(res), noBrief); got != (r.reads && !st.found) {
		t.Errorf("problems %q: has %q is %t", messages(res), noBrief, got)
	}
}

// TestCheckTaskBriefStates checks C47 (T-66): a brief that serves T9, against
// each state of task-brief.md, in a run that names the brief, a run of the
// whole folder and a run that names only the report.
func TestCheckTaskBriefStates(t *testing.T) {
	t.Parallel()
	runs := []taskBriefRun{
		{"the brief named", []string{fileBriefDev}, 1, true},
		{"the whole folder", nil, 2, true},
		{"the report named", []string{fileReportDev}, 1, false},
	}
	states := taskBriefStates(t)
	in := files{
		fileBriefDev:  brief(t, tChangeBrief, memberDev).with(t, fDoneWhen, servesT9).text("Brief"),
		fileReportDev: output(t, tReport).with(t, fDoneWhen, reportD1).text("Report"),
	}
	compared := testutil.CountCases(t, 36)
	for _, st := range states {
		for _, r := range runs {
			t.Run(st.name+", "+r.name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				if st.skipRoot && os.Geteuid() == 0 {
					t.Skip("root reads a file of mode 0")
				}
				r.check(t, st, in)
			})
		}
	}
}

// TestCheckTaskBriefOfNamedBriefs checks T-66 for the named files that the
// table of states does not have: task-brief.md counts one time, a brief with no
// TEMPLATE field does not read it, and the problems stay in the order of the
// files.
func TestCheckTaskBriefOfNamedBriefs(t *testing.T) {
	t.Parallel()
	g := goodFolder(t).with(fileTaskBrief, "").with(fileVerdictAdv, "")
	cases := []struct {
		name    string
		in      files
		names   []string
		checked int
		first   []string // the files of the problems, each one time, in order
	}{
		{
			"the task brief is named too", g,
			[]string{fileBriefDev, fileTaskBrief},
			2,
			[]string{fileBriefDev, fileTaskBrief},
		},
		{"an older brief", g.with(fileBriefDev, oldBrief), []string{fileBriefDev}, 1, nil},
		{
			"two briefs", g,
			[]string{fileBriefDev, fileBriefRev},
			3,
			[]string{fileBriefDev, fileBriefRev, fileTaskBrief},
		},
		{
			"a file that sorts after the task brief", g,
			[]string{fileVerdictAdv, fileBriefDev},
			3,
			[]string{fileBriefDev, fileTaskBrief, fileVerdictAdv},
		},
		{
			"no task brief, and a file that sorts after it", g.without(fileTaskBrief),
			[]string{fileVerdictAdv, fileBriefDev},
			2,
			[]string{fileTaskBrief, fileVerdictAdv},
		},
		{
			"a brief with an unknown template",
			g.dev(brief(t, tChangeBrief, memberDev).with(t, "TEMPLATE", "nonexistent-brief")),
			[]string{fileBriefDev},
			2,
			[]string{fileBriefDev, fileTaskBrief},
		},
	}
	compared := testutil.CountCases(t, 6)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in, c.names...)
			var got []string
			for _, p := range r.Problems {
				got = append(got, p.File)
			}
			// c.first is in order, so this checks the order of the problems too.
			if got = slices.Compact(got); !slices.Equal(got, c.first) {
				t.Errorf("files of the problems %q, want %q\nall: %v", got, c.first, r.Problems)
			}
			if r.Checked != c.checked {
				t.Errorf("checked %d files, want %d", r.Checked, c.checked)
			}
		})
	}
}

// TestCheckVerdictNumberUnreadable checks that an earlier brief that cannot be
// read does not hide a number that may be used twice: the brief that is checked
// gets a problem, also in a run that names only that brief.
func TestCheckVerdictNumberUnreadable(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads a file of mode 0")
	}
	second := verdictRound(t, fileBriefAdv, "1").text("Brief")
	dir := writeFolder(t, goodFolder(t).without(fileVerdictAdv).with(fileBriefAdvFix, second))
	err := os.Chmod(filepath.Join(dir, pathOf(fileBriefAdv)), 0)
	if err != nil {
		t.Fatal(err)
	}
	r, err := taskfile.Check(dir, []string{fileBriefAdvFix}, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, r, one(fileBriefAdvFix, kFileName)...)
	const msg = "cannot read an earlier brief of the member: read " + fileBriefAdv
	if !strings.Contains(messages(r), msg) {
		t.Errorf("problems %q lack %q", messages(r), msg)
	}
}
