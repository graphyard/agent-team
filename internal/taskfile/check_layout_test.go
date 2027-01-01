// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The tests of this file are of the layout of a task folder: task-brief.md at
// the top, the briefs in briefs/ and the output files in outputs/. A file name
// with a slash is written at that path.

// devFolder is a task folder of one developer that passes.
func devFolder(t *testing.T) files {
	t.Helper()
	good := goodFolder(t)
	return files{
		fileTaskBrief: good[fileTaskBrief],
		fileBriefDev:  good[fileBriefDev],
		fileReportDev: good[fileReportDev],
	}
}

// layoutCase is a run of the check on a task folder.
type layoutCase struct {
	name    string
	in      files
	names   []string
	checked int
	want    []string // the whole lines of the problems
}

// runLayoutCases runs each case, and checks that it ran n of them.
func runLayoutCases(t *testing.T, cases []layoutCase, n int32) {
	t.Helper()
	compared := testutil.CountCases(t, n)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, c.in, c.names...)
			want := slices.Sorted(slices.Values(c.want))
			if got := lines(r); !slices.Equal(got, want) {
				t.Errorf("problems %q, want %q", got, want)
			}
			if r.Checked != c.checked {
				t.Errorf("checked %d, want %d", r.Checked, c.checked)
			}
		})
	}
}

// TestCheckLayout checks the places of the task files: the check finds each
// file from its bare name, and it checks the files of no other folder.
func TestCheckLayout(t *testing.T) {
	t.Parallel()
	runLayoutCases(t, append(layoutCases(t), buildsOnCases(t)...), 16)
}

// layoutCases are the folders of TestCheckLayout with no round file.
func layoutCases(t *testing.T) []layoutCase {
	t.Helper()
	good := devFolder(t)
	report := good[fileReportDev]
	return []layoutCase{
		{name: "each file in its folder", in: good, checked: 3},
		{name: "a bare name", in: good, names: []string{fileReportDev}, checked: 1},
		{name: "a brief by its bare name", in: good, names: []string{fileBriefDev}, checked: 2},
		{name: "only the task brief", in: files{fileTaskBrief: good[fileTaskBrief]}, checked: 1},
		{
			name: "other files and folders are not read",
			in: good.with("outputs/notes.txt", "x").with("outputs/data-developer/report-qa.md", "x").
				with("outputs/probes-reviewer/brief-qa.md", "x").with("briefs/old/brief-qa.md", "x").
				with(fileNotes, "x"),
			checked: 3,
		},
		{
			name: "a wrong name in outputs", in: good.with("outputs/report.md", "x"), checked: 4,
			want: []string{
				"report.md: file-name: is not the name of a task file: use task-brief.md, brief-<member>.md, " +
					"brief-<member>-fix-<n>.md, report-<member>.md, review-<member>.md, " +
					"design-<member>.md, verdict-<n>-<member>.md, " +
					"findings.md, status.md or log.md",
			},
		},
		{
			name: "a named output that is not there", in: good, names: []string{fileReviewRev}, checked: 1,
			want: []string{"review-reviewer.md: file-name: does not exist in outputs/"},
		},
		{
			name: "a named brief that is not there", in: good, names: []string{fileBriefRev}, checked: 1,
			want: []string{"brief-reviewer.md: file-name: does not exist in briefs/"},
		},
		{
			name: "a named task brief that is not there", in: files{fileReportDev: report},
			names: []string{fileTaskBrief}, checked: 1,
			want: []string{"task-brief.md: file-name: does not exist"},
		},
		{
			name: "a folder with the name of a report",
			in:   good.with("outputs/report-qa.md/x", "x"), names: []string{"report-qa.md"}, checked: 1,
			want: []string{"report-qa.md: file-name: is not a regular file"},
		},
	}
}

// buildsOnCases are the folders of TestCheckLayout with a round file.
func buildsOnCases(t *testing.T) []layoutCase {
	t.Helper()
	good := devFolder(t)
	withRound := func(builds string) files {
		return good.with(fileRoundOneDev, round(t, 1, builds).text("Brief"))
	}
	// notIn is the line of a BUILDS ON that names no file of the folder where.
	notIn := func(builds, where string) string {
		return "brief-developer-fix-1.md: bad-value: BUILDS ON is \"" + builds + "\", which is not a file of " + where
	}
	const noTaskFolderFile = "the task folder"
	return []layoutCase{
		{name: "a round file that builds on a report", in: withRound(fileReportDev), checked: 4},
		{
			name: "a round file that builds on a missing brief",
			in:   withRound(fileBriefDev).without(fileBriefDev).without(fileReportDev), checked: 2,
			want: []string{
				notIn(fileBriefDev, "briefs/"),
				"brief-developer-fix-1.md: no-first-brief: is a round file, " +
					"and its first brief brief-developer.md does not exist",
			},
		},
		{
			name: "a round file that builds on a missing report", in: withRound(fileReviewRev), checked: 4,
			want: []string{notIn(fileReviewRev, "outputs/")},
		},
		{
			name: "a round file that builds on a missing log", in: withRound(fileLog), checked: 4,
			want: []string{notIn(fileLog, noTaskFolderFile)},
		},
		{
			name: "a round file that builds on a report at the top", checked: 4,
			in:   withRound(fileReportDev).without(fileReportDev).with("./"+fileReportDev, good[fileReportDev]),
			want: []string{reportAtTop, notIn(fileReportDev, "outputs/")},
		},
		{
			name: "a round file that builds on a path", in: withRound("outputs/" + fileReportDev), checked: 4,
			want: []string{notIn("outputs/"+fileReportDev, noTaskFolderFile)},
		},
	}
}

// TestCheckMisplaced checks the files and the folders that are not in their
// place. A file that is misplaced is not checked, and it does not count as the
// brief of an output.
func TestCheckMisplaced(t *testing.T) {
	t.Parallel()
	runLayoutCases(t, append(misplacedCases(t), strayCases(t)...), 15)
}

// The lines of the report of the developer at the top, and with no brief.
const (
	reportAtTop = "report-developer.md: misplaced: is in the top of the task folder: move it to outputs/"
	noBriefDev  = "report-developer.md: no-brief: has no brief of the member developer: " +
		"write brief-developer.md first"
)

// misplacedCases are the folders of TestCheckMisplaced with a task file that
// is not in its place.
func misplacedCases(t *testing.T) []layoutCase {
	t.Helper()
	good := devFolder(t)
	brief, report, taskBriefText := good[fileBriefDev], good[fileReportDev], good[fileTaskBrief]
	return []layoutCase{
		{
			name: "the flat layout", checked: 3,
			in: files{fileTaskBrief: taskBriefText, "./" + fileBriefDev: brief, "./" + fileReportDev: report},
			want: []string{
				"brief-developer.md: misplaced: is in the top of the task folder: move it to briefs/",
				reportAtTop,
			},
		},
		{
			name: "a named report at the top", names: []string{fileReportDev}, checked: 1,
			in:   good.without(fileReportDev).with("./"+fileReportDev, report),
			want: []string{reportAtTop},
		},
		{
			name: "a brief in outputs", checked: 3,
			in: good.without(fileBriefDev).with("outputs/"+fileBriefDev, brief),
			want: []string{
				"brief-developer.md: misplaced: is in outputs/: move it to briefs/",
				noBriefDev,
			},
		},
		{
			name: "a report in briefs", checked: 3,
			in:   good.without(fileReportDev).with("briefs/"+fileReportDev, report),
			want: []string{"report-developer.md: misplaced: is in briefs/: move it to outputs/"},
		},
		{
			name: "the task brief in briefs", checked: 3,
			in:   good.without(fileTaskBrief).with("briefs/"+fileTaskBrief, taskBriefText),
			want: []string{"task-brief.md: misplaced: is in briefs/: move it to the top of the task folder"},
		},
		{
			name: "the task brief in outputs, and a named brief", names: []string{fileBriefDev}, checked: 2,
			in:   good.without(fileTaskBrief).with("outputs/"+fileTaskBrief, taskBriefText),
			want: []string{"task-brief.md: misplaced: is in outputs/: move it to the top of the task folder"},
		},
		{
			name: "a name at the top and in its folder", checked: 3,
			in: good.with("./"+fileReportDev, report).
				with(fileReportDev, output(t, tReport).without(t, "OPEN").text("Report")),
			want: []string{
				reportAtTop,
				"report-developer.md: missing-field: lacks the field OPEN",
			},
		},
		{
			name: "a name at the top, and a folder in its place", checked: 3,
			in: good.without(fileReportDev).with("./"+fileReportDev, report).
				with("outputs/"+fileReportDev+"/x", "x"),
			want: []string{reportAtTop, "report-developer.md: file-name: is not a regular file"},
		},
	}
}

// strayCases are the folders of TestCheckMisplaced with a folder in a wrong
// place or with a wrong name.
func strayCases(t *testing.T) []layoutCase {
	t.Helper()
	good := devFolder(t)
	brief, report := good[fileBriefDev], good[fileReportDev]
	// atTop is the line of a probe or data folder at the top.
	atTop := func(name string) string {
		return name + ": misplaced: is a folder at the top of the task folder: move it to outputs/"
	}
	return []layoutCase{
		{
			name: "probe and data folders at the top", checked: 5,
			in: good.with("probes-adversarial-reviewer/a.sh", "x").with("data-developer/a.sh", "x").
				with("datasets/a", "x").with("data-notes.txt", "x"),
			want: []string{atTop("data-developer"), atTop("probes-adversarial-reviewer")},
		},
		{
			name: "only a probe folder at the top", checked: 1,
			in:   files{"probes-adversarial-reviewer/a.sh": "x"},
			want: []string{atTop("probes-adversarial-reviewer")},
		},
		{
			name: "a named probe folder is no task file", names: []string{"probes-adversarial-reviewer"}, checked: 1,
			in: good.with("probes-adversarial-reviewer/a.sh", "x"),
			want: []string{
				"probes-adversarial-reviewer: file-name: is not the name of a task file: use task-brief.md, " +
					"brief-<member>.md, brief-<member>-fix-<n>.md, report-<member>.md, review-<member>.md, " +
					"design-<member>.md, verdict-<n>-<member>.md, findings.md, status.md or log.md",
			},
		},
		{
			name: "briefs is a file", checked: 3,
			in: good.without(fileBriefDev).with("./briefs", "x"),
			want: []string{
				"briefs: file-name: is not a folder",
				noBriefDev,
			},
		},
		{
			name: "a folder briefs in another case", checked: 3,
			in: good.without(fileBriefDev).with("Briefs/"+fileBriefDev, brief),
			want: []string{
				"Briefs: file-name: is not the folder briefs/: rename it",
				noBriefDev,
			},
		},
		{
			name: "a folder outputs in another case", checked: 3,
			in:   good.without(fileReportDev).with("OUTPUTS/"+fileReportDev, report),
			want: []string{"OUTPUTS: file-name: is not the folder outputs/: rename it"},
		},
		{
			name: "a file with the name of a folder in another case", checked: 2,
			in: good.without(fileReportDev).with("OUTPUTS", "x"),
		},
	}
}

// TestCheckLinkedFolder checks that the check does not follow a link in place
// of outputs/.
func TestCheckLinkedFolder(t *testing.T) {
	t.Parallel()
	good := devFolder(t)
	dir := writeFolder(t, good.without(fileReportDev))
	other := writeFolder(t, files{"./" + fileReportDev: good[fileReportDev]})
	err := os.Symlink(other, filepath.Join(dir, "outputs"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := taskfile.Check(dir, nil, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"outputs: file-name: is not a folder"}
	if got := lines(r); !slices.Equal(got, want) || r.Checked != 3 {
		t.Errorf("problems %q with %d files checked, want %q with 3", got, r.Checked, want)
	}
}

// TestCheckLinkedTaskBrief checks that the check does not follow a link in
// place of task-brief.md to get the item IDs of the task.
func TestCheckLinkedTaskBrief(t *testing.T) {
	t.Parallel()
	good := devFolder(t)
	dir := writeFolder(t, good.without(fileTaskBrief).with("briefs/"+fileTaskBrief, good[fileTaskBrief]))
	// The target of the link names no item.
	other := writeFolder(t, files{fileTaskBrief: "DONE WHEN:\n"})
	err := os.Symlink(filepath.Join(other, fileTaskBrief), filepath.Join(dir, fileTaskBrief))
	if err != nil {
		t.Fatal(err)
	}
	r, err := taskfile.Check(dir, nil, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"task-brief.md: file-name: is not a regular file",
		"task-brief.md: misplaced: is in briefs/: move it to the top of the task folder",
	}
	if got := lines(r); !slices.Equal(got, want) || r.Checked != 3 {
		t.Errorf("problems %q with %d files checked, want %q with 3", got, r.Checked, want)
	}
}

// TestCheckEmptyFolders checks that a missing or an empty briefs/ or outputs/
// is a normal state.
func TestCheckEmptyFolders(t *testing.T) {
	t.Parallel()
	dir := writeFolder(t, files{fileTaskBrief: taskBrief(t).text("Task brief")})
	for _, name := range []string{"briefs", "outputs"} {
		err := os.Mkdir(filepath.Join(dir, name), 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}
	r, err := taskfile.Check(dir, nil, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	if r.Checked != 1 || len(r.Problems) != 0 {
		t.Errorf("checked %d, problems %v; want 1 and none", r.Checked, r.Problems)
	}
}

// TestCheckUnreadableSubfolder checks that a briefs/ or an outputs/ that cannot
// be read is an error, as the task folder is.
func TestCheckUnreadableSubfolder(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads a folder of mode 0")
	}
	compared := testutil.CountCases(t, 2)
	for _, name := range []string{"briefs", "outputs"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			dir := writeFolder(t, devFolder(t))
			sub := filepath.Join(dir, name)
			err := os.Chmod(sub, 0)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				errMode := os.Chmod(sub, 0o700) //nolint:gosec // a folder of the test, so that it can be removed
				if errMode != nil {
					t.Error(errMode)
				}
			})
			_, err = taskfile.Check(dir, nil, coreTemplates(t))
			if !errors.Is(err, fs.ErrPermission) || !strings.Contains(err.Error(), "read task folder: open "+sub) {
				t.Errorf("err = %v, want a permission error that names %s", err, sub)
			}
		})
	}
}
