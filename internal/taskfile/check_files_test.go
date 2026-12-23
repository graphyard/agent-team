// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// TestCheckNoFiles checks C13: a folder with no task file gives ErrNoFiles.
func TestCheckNoFiles(t *testing.T) {
	t.Parallel()
	other := files{fileLog: "x", "status.md": "x", "notes.md": "x", "findings.md": "x"}
	for _, in := range []files{{}, other} {
		_, err := runIn(t, in)
		if !errors.Is(err, taskfile.ErrNoFiles) {
			t.Errorf("files %v: err = %v, want ErrNoFiles", in, err)
		}
	}
	dir := writeFolder(t, files{})
	err := os.Mkdir(filepath.Join(dir, "worktrees"), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	_, err = taskfile.Check(dir, nil, coreTemplates(t))
	if !errors.Is(err, taskfile.ErrNoFiles) {
		t.Errorf("a folder with a folder only: err = %v, want ErrNoFiles", err)
	}
}

// TestCheckUnreadableFolder checks that a folder that cannot be read is an error
// and not ErrNoFiles.
func TestCheckUnreadableFolder(t *testing.T) {
	t.Parallel()
	templates := coreTemplates(t)
	_, err := taskfile.Check(filepath.Join(t.TempDir(), "nothing"), nil, templates)
	if !errors.Is(err, fs.ErrNotExist) || errors.Is(err, taskfile.ErrNoFiles) {
		t.Errorf("a missing folder: err = %v, want a not-exist error", err)
	}
	file := filepath.Join(t.TempDir(), "file")
	err = os.WriteFile(file, nil, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = taskfile.Check(file, nil, templates)
	if err == nil || errors.Is(err, taskfile.ErrNoFiles) {
		t.Errorf("a file as the folder: err = %v, want a read error", err)
	}
}

// TestCheckNoTemplates checks that Check needs the templates of the task brief
// and of the three output files.
func TestCheckNoTemplates(t *testing.T) {
	t.Parallel()
	dir := writeFolder(t, goodFolder(t))
	without := coreTemplates(t)
	delete(without, tReview)
	cases := []map[string][]byte{nil, {}, without}
	compared := testutil.CountCases(t, 3)
	for _, templates := range cases {
		_, err := taskfile.Check(dir, nil, templates)
		if !errors.Is(err, taskfile.ErrNoTemplates) {
			t.Errorf("%d templates: err = %v, want ErrNoTemplates", len(templates), err)
		}
		compared()
	}
}

// TestCheckBadFileNames checks C14: a file that starts like a task file and does
// not follow a form is a file-name problem, and it counts as checked.
func TestCheckBadFileNames(t *testing.T) {
	t.Parallel()
	bad := []string{
		"report.md", "brief.md", "review.md", "brief-developer-fix-0.md", "brief-developer-fix-01.md",
		"brief-developer-fix-99999999999999999999.md", "verdict-0-x.md", "report-Developer.md",
	}
	const wantBad = 8
	if len(bad) != wantBad {
		t.Fatalf("%d bad names, want %d", len(bad), wantBad)
	}
	for _, name := range bad {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := run(t, files{name: "x"})
			wantKinds(t, r, one(name, kFileName)...)
			if r.Checked != 1 {
				t.Errorf("checked %d, want 1", r.Checked)
			}
		})
	}
}

// TestCheckScanSkips checks C17: the default scan reads no other file than a
// task file, no link and no folder. A link or a folder that the caller names is
// not a regular file.
func TestCheckScanSkips(t *testing.T) {
	t.Parallel()
	good := goodFolder(t)
	t.Run("files that are not read", func(t *testing.T) {
		t.Parallel()
		in := good.with("notes.md", "x").with("findings.md", "x").with("Report-qa.md", "x").
			with("task-brief-2.md", "x").with(fileLog, "x")
		r := run(t, in)
		wantKinds(t, r)
		if r.Checked != len(good) {
			t.Errorf("checked %d, want %d", r.Checked, len(good))
		}
	})
	t.Run("a symbolic link and a folder", func(t *testing.T) {
		t.Parallel()
		dir := writeFolder(t, files{fileTaskBrief: taskBrief(t).text("Task brief"), "outputs/report-dir.md/x": "x"})
		err := os.Symlink("../"+fileTaskBrief, filepath.Join(dir, "outputs", "report-link.md"))
		if err != nil {
			t.Fatal(err)
		}
		r, err := taskfile.Check(dir, nil, coreTemplates(t))
		if err != nil || r.Checked != 1 || len(r.Problems) != 0 || len(r.Notes) != 0 {
			t.Errorf("scan: %+v, %v; want 1 file checked, no problem and no note", r, err)
		}
		r, err = taskfile.Check(dir, []string{"report-dir.md", "report-link.md"}, coreTemplates(t))
		if err != nil {
			t.Fatal(err)
		}
		wantKinds(t, r, append(one("report-dir.md", kFileName), one("report-link.md", kFileName)...)...)
		const msg = "is not a regular file"
		if got := messages(r); got != msg+"\n"+msg {
			t.Errorf("messages %q, want %q for each file", got, msg)
		}
	})
}

// TestCheckUnreadableFile checks the message for a file that cannot be read:
// a checked file, and the brief of a checked report.
func TestCheckUnreadableFile(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads a file of mode 0")
	}
	cases := []struct{ name, file, msg string }{
		{"a checked file", fileReportDev, "cannot be read: read " + fileReportDev},
		{"the brief of a report", fileBriefDev, "cannot read its brief: read " + fileBriefDev},
	}
	compared := testutil.CountCases(t, 2)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			compared()
			dir := writeFolder(t, goodFolder(t))
			err := os.Chmod(filepath.Join(dir, pathOf(c.file)), 0)
			if err != nil {
				t.Fatal(err)
			}
			r, err := taskfile.Check(dir, []string{fileReportDev}, coreTemplates(t))
			if err != nil {
				t.Fatal(err)
			}
			wantKinds(t, r, one(fileReportDev, kFileName)...)
			if !strings.Contains(messages(r), c.msg) {
				t.Errorf("problems %q lack %q", messages(r), c.msg)
			}
		})
	}
}

// TestCheckNamedFiles checks C18 and C34: the files that the caller names.
func TestCheckNamedFiles(t *testing.T) {
	t.Parallel()
	good := goodFolder(t).with(fileLog, "x").with("task-brief-2.md", "x")
	const notName = "is not the name of a task file"
	named := []struct{ name, file, msg string }{
		{"a file that does not exist", "report-nothere.md", "does not exist"},
		{"log.md", fileLog, notName},
		{"task-brief-2.md", "task-brief-2.md", notName},
		{"a name with a slash", "a/b.md", notName},
		{"an empty name", "", notName},
	}
	const wantNamed = 5
	if len(named) != wantNamed {
		t.Fatalf("%d named cases, want %d", len(named), wantNamed)
	}
	for _, c := range named {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := run(t, good, c.file)
			wantKinds(t, r, one(c.file, kFileName)...)
			if len(r.Problems) != 1 {
				return
			}
			if r.Checked != 1 || !strings.Contains(r.Problems[0].Message, c.msg) {
				t.Errorf("checked %d, message %q; want 1 and %q", r.Checked, r.Problems[0].Message, c.msg)
			}
		})
	}
	for _, names := range [][]string{{fileReportDev, fileReportDev}, {fileTaskBrief}} {
		r := run(t, good, names...)
		if r.Checked != 1 || len(r.Problems) != 0 {
			t.Errorf("names %q: checked %d, problems %v; want 1 and none", names, r.Checked, r.Problems)
		}
	}
}
