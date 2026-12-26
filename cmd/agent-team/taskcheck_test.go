// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// Names and text that the task check tests use more than once.
const (
	taskCmd       = "task"
	checkCmd      = "check"
	taskFolder    = "task-demo"
	fileTaskBrief = "task-brief.md"
	fileOldBrief  = "briefs/brief-developer.md" // the path in a task folder
	fileNotes     = "notes.md"                  // not a task file
	fileFindings  = "findings.md"
	landingFlag   = "--landing"
	oldBriefText  = "# Brief\n\nDo the thing.\n"
	summaryClean  = "checked 1 files, 0 problems\n"
	synopsis      = "agent-team task check [--landing] <task folder> [<file>...]" // TestTaskCheckUsage compares it
	summaryOne    = "checked 1 files, 1 problems\n"
	noteOldBrief  = "brief-developer.md: note: has no TEMPLATE field: a brief from before the templates, " +
		"not checked against a template\n"
)

// goodTaskBrief is a task brief that follows the template; its TASK ID is the
// name of the folder of the tests.
const goodTaskBrief = "# Task brief\n\nTASK ID: task-demo\nGOAL: Add the thing\nCONTEXT: none\nPERSONAS: none\n" +
	"CONSTRAINTS: none\nSTOP AT: when it works\nDONE WHEN:\n- T1: it works\nREPORT: a summary\n"

// newTaskFolder writes the files into a new folder named taskFolder and returns it.
func newTaskFolder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), taskFolder)
	for name, text := range files {
		write(t, filepath.Join(dir, name), text)
	}
	return dir
}

// lockedFixture returns a fixture whose project is locked.
func lockedFixture(t *testing.T) fixture {
	t.Helper()
	f := newFixture(t, "v1")
	f.mustOK(t, nameLock)
	return f
}

// checkCase is a run of agent-team task check on a folder with the given files.
type checkCase struct {
	name   string
	files  map[string]string
	flags  []string // before the folder
	names  []string // the files that the command names
	code   int
	stdout string
	// stderr is the whole standard error when it has one item, else the parts
	// that it holds.
	stderr []string
}

// taskCheckCases are the runs of TestTaskCheckCommand.
func taskCheckCases() []checkCase {
	const noStop, missingStop = "STOP AT: when it works\n", "task-brief.md: missing-field: lacks the field STOP AT\n"
	good := map[string]string{fileTaskBrief: goodTaskBrief}
	both := map[string]string{fileTaskBrief: goodTaskBrief, fileOldBrief: oldBriefText}
	const register = "| ID | Rank | Kind | Finding | State | Evidence |\n|---|---|---|---|---|---|\n" +
		"| R1-1 | P2 | k | f | "
	landing := []string{landingFlag}
	return []checkCase{
		{"a good task brief", good, nil, nil, 0, summaryClean, []string{""}},
		{
			"a missing field",
			map[string]string{fileTaskBrief: strings.Replace(goodTaskBrief, noStop, "", 1)},
			nil, nil, 1, "",
			[]string{missingStop, summaryOne},
		},
		{
			"an older brief",
			map[string]string{fileOldBrief: oldBriefText},
			nil, nil, 0, summaryClean,
			[]string{noteOldBrief},
		},
		{
			"a note and a problem",
			map[string]string{fileOldBrief: oldBriefText, fileTaskBrief: "# Task brief\n"},
			nil, nil, 1, "",
			[]string{
				noteOldBrief, "task-brief.md: missing-field: lacks the field GOAL\n", "checked 2 files, 8 problems\n",
			},
		},
		{"a named file", both, nil, []string{fileTaskBrief}, 0, summaryClean, []string{""}},
		{
			"a brief at the top",
			map[string]string{"brief-developer.md": oldBriefText},
			nil, nil, 1, "",
			[]string{
				"brief-developer.md: misplaced: is in the top of the task folder: move it to briefs/\n",
				summaryOne,
			},
		},
		{
			"a named file that is not a task file",
			map[string]string{fileTaskBrief: goodTaskBrief, fileNotes: "x"},
			nil,
			[]string{fileNotes},
			1, "",
			[]string{"notes.md: file-name: is not the name of a task file", summaryOne},
		},
		{
			"an open finding without --landing",
			map[string]string{fileFindings: register + "open | - |\n"},
			nil, nil, 0, summaryClean,
			[]string{""},
		},
		{
			"an open finding at the landing",
			map[string]string{fileFindings: register + "open | - |\n", fileTaskBrief: "not read"},
			landing, nil, 1, "",
			[]string{"findings.md: not-verified: R1-1 is open: no landing before it is verified, deferred or waived\n" +
				summaryOne},
		},
		{
			"a landing that is ready",
			map[string]string{fileFindings: register + "deferred | - |\n"},
			landing, nil, 0, summaryClean,
			[]string{""},
		},
	}
}

// TestTaskCheckCommand checks A5, A10 and A33: the output, the streams and the
// exit code of agent-team task check.
func TestTaskCheckCommand(t *testing.T) {
	t.Parallel()
	cases := taskCheckCases()
	compared := testutil.CountCases(t, 10)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := lockedFixture(t)
			args := slices.Concat([]string{taskCmd, checkCmd}, c.flags, []string{newTaskFolder(t, c.files)}, c.names)
			r := f.exec(args...)
			if r.code != c.code || r.stdout != c.stdout {
				t.Errorf("code %d, stdout %q; want %d and %q (stderr %q)", r.code, r.stdout, c.code, c.stdout, r.stderr)
			}
			if len(c.stderr) == 1 && r.stderr != c.stderr[0] {
				t.Errorf("stderr %q, want %q", r.stderr, c.stderr[0])
			}
			for _, part := range c.stderr {
				if !strings.Contains(r.stderr, part) {
					t.Errorf("stderr %q lacks %q", r.stderr, part)
				}
			}
		})
	}
}

// TestTaskCheckRelativeFolder checks that a folder that is not absolute is
// relative to the folder where the command starts.
func TestTaskCheckRelativeFolder(t *testing.T) {
	t.Parallel()
	f := lockedFixture(t)
	write(t, filepath.Join(f.root, "tasks", taskFolder, fileTaskBrief), goodTaskBrief)
	if out := f.mustOK(t, taskCmd, checkCmd, filepath.Join("tasks", taskFolder)); out != summaryClean {
		t.Errorf("stdout %q, want %q", out, summaryClean)
	}
}

// TestTaskCheckCommandNoFiles checks C13: a folder with no task file, and a
// folder that cannot be read, exit 1 with a message that names the folder.
func TestTaskCheckCommandNoFiles(t *testing.T) {
	t.Parallel()
	f := lockedFixture(t)
	empty := newTaskFolder(t, map[string]string{fileNotes: "x"})
	r := f.exec(taskCmd, checkCmd, empty)
	want := "agent-team: no task file to check in " + empty + "\n"
	if r.code != 1 || r.stdout != "" || r.stderr != want {
		t.Errorf("%+v, want exit 1 and stderr %q", r, want)
	}
	missing := filepath.Join(t.TempDir(), "nothing")
	r = f.exec(taskCmd, checkCmd, missing)
	named := strings.Contains(r.stderr, missing) && strings.Contains(r.stderr, syscall.ENOENT.Error())
	if r.code != 1 || r.stdout != "" || !named {
		t.Errorf("%+v, want exit 1 and stderr that names the folder and says that it does not exist", r)
	}
}

// TestPagesGiveTaskCheck checks each page that gives the arguments of the command:
// the design pages have the usage line, or the form for the landing.
func TestPagesGiveTaskCheck(t *testing.T) {
	t.Parallel()
	root := os.DirFS(filepath.Join("..", ".."))
	pages, err := fs.Glob(root, "docs/*.md")
	if err != nil {
		t.Fatal(err)
	}
	form := regexp.MustCompile("`(agent-team task check [^`]*<task folder>[^`]*)`")
	got := map[[2]string]int{} // by the page and the form
	for _, page := range pages {
		data, err := fs.ReadFile(root, page)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range form.FindAllStringSubmatch(strings.Join(strings.Fields(string(data)), " "), -1) {
			got[[2]string{page, m[1]}]++
		}
	}
	const workflow = "docs/30-team-workflow.md"
	want := map[[2]string]int{
		{"docs/20-config-generator.md", synopsis}: 2, {workflow, synopsis}: 1,
		{workflow, "agent-team task check --landing <task folder>"}: 1,
	}
	if !maps.Equal(got, want) {
		t.Errorf("the forms of the command on the pages: %v, want %v", got, want)
	}
}

// TestTaskCheckUsage checks A5: a usage error exits 2 with the usage line.
func TestTaskCheckUsage(t *testing.T) {
	t.Parallel()
	const usage = "usage: " + synopsis + "\n"
	dir := newTaskFolder(t, map[string]string{fileTaskBrief: goodTaskBrief})
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no folder", []string{taskCmd, checkCmd}, usage},
		{"an unknown flag", []string{taskCmd, checkCmd, bogusFlag, dir}, usage},
		{"an unknown flag after the folder", []string{taskCmd, checkCmd, dir, bogusFlag}, usage},
		{"a short flag after the folder", []string{taskCmd, checkCmd, dir, "-x"}, usage},
		{
			"a file with a slash",
			[]string{taskCmd, checkCmd, dir, "a/" + fileTaskBrief},
			"a <file> is the name of a task file, with no /: the command finds its folder",
		},
		{
			"--landing and a file",
			[]string{taskCmd, checkCmd, landingFlag, dir, fileFindings},
			"--landing takes no <file>\n" + usage,
		},
	}
	compared := testutil.CountCases(t, 6)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var out, errb bytes.Buffer
			code := run(context.Background(), c.args, &out, &errb, environment{})
			if code != 2 || out.Len() != 0 || !strings.Contains(errb.String(), c.want) {
				t.Errorf("code %d, stdout %q, stderr %q; want 2, none, %q", code, out.String(), errb.String(), c.want)
			}
		})
	}
}

// TestLookingCommandsGetLibraries checks the commands that only look at a project: with
// an empty cache they get the locked library and prepare no source, and they write
// nothing into the project. With the library in the cache they need no repository.
func TestLookingCommandsGetLibraries(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	for _, args := range [][]string{{nameValidate}, {nameExplain}, {taskCmd, checkCmd, taskFolder}} {
		t.Run(args[0], func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := lockedFixture(t)
			write(t, filepath.Join(f.root, taskFolder, fileTaskBrief), goodTaskBrief)
			f.cache = t.TempDir()
			before := tree(t, f.root)
			f.mustOK(t, args...)
			if after := tree(t, f.root); !maps.Equal(after, before) {
				t.Errorf("the project has %v, want %v", after, before)
			}
			testutil.CheckNoSources(t, f.cache)
			err := os.Rename(strings.TrimPrefix(f.url, "file://"), filepath.Join(t.TempDir(), "gone"))
			if err != nil {
				t.Fatal(err)
			}
			f.mustOK(t, args...)
			f.cache = t.TempDir()
			const want = "agent-team: fetch libraries: ext: git clone "
			if r := f.exec(args...); r.code != 1 || !strings.HasPrefix(r.stderr, want) {
				t.Errorf("%+v, want exit 1 and %q", r, want)
			}
		})
	}
}

// TestTaskCheckNoProject checks that the command needs a project with a lock
// file, as validate does.
func TestTaskCheckNoProject(t *testing.T) {
	t.Parallel()
	dir := newTaskFolder(t, map[string]string{fileTaskBrief: goodTaskBrief})
	t.Run("no project", func(t *testing.T) {
		t.Parallel()
		var out, errb bytes.Buffer
		start := t.TempDir()
		code := run(context.Background(), []string{taskCmd, checkCmd, dir}, &out, &errb,
			environment{dir: start, cacheDir: t.TempDir()})
		want := "agent-team: no .agent-team/project.yaml found from " + start +
			": go to your project, or run agent-team init in the root of your git repository\n"
		if code != 1 || out.Len() != 0 || errb.String() != want {
			t.Errorf("code=%d stdout=%q stderr=%q; want 1 and stderr %q", code, out.String(), errb.String(), want)
		}
	})
	t.Run("no lock", func(t *testing.T) {
		t.Parallel()
		r := newFixture(t, "v1").exec(taskCmd, checkCmd, dir)
		if r.code != 1 || r.stdout != "" || r.stderr != "agent-team: "+noLock+"\n" {
			t.Errorf("%+v", r)
		}
	})
}

// TestTaskCheckProjectTemplate checks A9 in the command: the templates of the
// project are the ones in effect, so a template that adds a field makes a file
// without it fail.
func TestTaskCheckProjectTemplate(t *testing.T) {
	t.Parallel()
	f := newFixture(t, "v1")
	core, err := fs.ReadFile(corelib.FS, "task-templates/task-brief.md")
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.root, project.DirName, "task-templates", "task-brief.md"),
		string(core)+"AUDIENCE: <who reads the result>\n")
	f.mustOK(t, nameLock)
	dir := newTaskFolder(t, map[string]string{fileTaskBrief: goodTaskBrief})
	r := f.exec(taskCmd, checkCmd, dir)
	want := "task-brief.md: missing-field: lacks the field AUDIENCE\n"
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, want) {
		t.Errorf("%+v, want exit 1 and stderr with %q", r, want)
	}
}

// TestTaskCheckWriteFailure checks that a failed write of the summary exits 1.
func TestTaskCheckWriteFailure(t *testing.T) {
	t.Parallel()
	f := lockedFixture(t)
	dir := newTaskFolder(t, map[string]string{fileTaskBrief: goodTaskBrief})
	var errb bytes.Buffer
	e := environment{dir: f.root, cacheDir: f.cache, core: f.core}
	code := run(context.Background(), []string{taskCmd, checkCmd, dir}, failWriter{}, &errb, e)
	if code != 1 || !strings.Contains(errb.String(), errWrite.Error()) {
		t.Errorf("code=%d stderr=%q; want 1 and the write failure", code, errb.String())
	}
}

// TestTaskCheckErrorStreamFailure checks that a failed write to stderr is
// reported: the first write (the notes and the problems), so no summary follows,
// and the write of the summary, whose error is printed after it.
func TestTaskCheckErrorStreamFailure(t *testing.T) {
	t.Parallel()
	f := lockedFixture(t)
	good := newTaskFolder(t, map[string]string{fileTaskBrief: goodTaskBrief})
	bad := newTaskFolder(t, map[string]string{fileNotes: "x\n", fileTaskBrief: "# Task\n"})
	e := environment{dir: f.root, cacheDir: f.cache, core: f.core}
	var out bytes.Buffer
	if code := run(context.Background(), []string{taskCmd, checkCmd, good}, &out, failWriter{}, e); code != 1 {
		t.Errorf("first write fails: code=%d, want 1", code)
	}
	if out.Len() != 0 {
		t.Errorf("first write fails: stdout=%q, want no summary", out.String())
	}
	errb := &failSecond{}
	if code := run(context.Background(), []string{taskCmd, checkCmd, bad}, &out, errb, e); code != 1 {
		t.Errorf("second write fails: code=%d, want 1", code)
	}
	if !strings.Contains(errb.kept.String(), errWrite.Error()) {
		t.Errorf("second write fails: stderr=%q, want the write failure", errb.kept.String())
	}
}
