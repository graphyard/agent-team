// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	noFolder  = " in the archive is no folder"
	noRegular = " in the archive is no regular file"
	ownArch   = archive + "/" + taskID
)

// setup changes a world, the options and the hooks before a run.
type setup func(tb testing.TB, w *world, opts *taskclean.Options, h *taskclean.Hooks)

// refusal is a world in which a cleanup must be refused.
type refusal struct {
	name  string
	rules []int
	// texts are parts of the message, separated by "|". BASE is the folder of
	// the world.
	texts string
	make  setup
}

// linkTo, holding and emptyFolder make an entry at a path.
func linkTo(target string) func(string) error {
	return func(p string) error { return os.Symlink(target, p) }
}

func holding(content string) func(string) error {
	return func(p string) error { return os.WriteFile(p, []byte(content), 0o600) }
}

func emptyFolder(p string) error {
	return os.Mkdir(p, 0o750) //nolint:wrapcheck // the test prints it
}

// placed puts a new entry at a path below the work root, in place of what is
// there.
func placed(path string, with func(path string) error) setup {
	return func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
		tb.Helper()
		full := filepath.Join(w.root, path)
		if exists(full) {
			w.moveAway(tb, full)
		}
		check(tb, os.MkdirAll(filepath.Dir(full), 0o750))
		check(tb, with(full))
	}
}

// withMode sets the mode of a path below the work root, and sets it to end at
// the end of the test, so that the system can remove the folder of the test.
func withMode(path string, now, end os.FileMode) setup {
	return func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
		tb.Helper()
		if os.Geteuid() == 0 {
			tb.Skip("root reads and writes each file")
		}
		full := filepath.Join(w.root, path)
		check(tb, os.Chmod(full, now))
		tb.Cleanup(func() { check(tb, os.Chmod(full, end)) })
	}
}

// withMounts gives the run a list of mounts below the work root.
func withMounts(paths ...string) setup {
	return func(_ testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
		h.Mounts = func() ([]string, error) {
			mounts := append(make([]string, 0, 1+len(paths)), "/")
			for _, path := range paths {
				mounts = append(mounts, filepath.Join(w.root, path))
			}
			return mounts, nil
		}
	}
}

// ofDir gives the run another task folder, which is below the base of the world.
func ofDir(path string) setup {
	return func(tb testing.TB, w *world, opts *taskclean.Options, _ *taskclean.Hooks) {
		tb.Helper()
		opts.Dir = filepath.Join(w.root, path)
	}
}

// placeRefusals are the refusals of step 1.
func placeRefusals() []refusal {
	return []refusal{
		{
			"the shell is in the task folder",
			[]int{1},
			"the working folder|" + taskID + "/briefs goes away: run cd",
			func(_ testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
				o.From = filepath.Join(w.task, "briefs")
			},
		},
		{
			"another folder",
			[]int{2},
			"BASE/home/" + taskID + ` is not in a work root of this project: want "BASE/data/work/`,
			func(tb testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
				tb.Helper()
				o.Dir = filepath.Join(w.base, "home", taskID)
				put(tb, filepath.Join(o.Dir, taskBrief), "x\n")
			},
		},
		{
			"a folder in the task folder",
			[]int{2, 3},
			"/briefs is not in a work root|briefs is not a task ID",
			ofDir(taskID + "/briefs"),
		},
		{
			"the work root of another project",
			[]int{2},
			"is not in a work root of this project",
			func(tb testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
				tb.Helper()
				o.From = filepath.Join(w.base, "home")
				put(tb, filepath.Join(o.From, ".agent-team", "project.yaml"), "{}\n")
			},
		},
		{"the archive", []int{3}, "archive is not a task ID", ofDir(archive)},
		{"a name with a capital letter", []int{3}, "2026-12-11-Login is not a task ID", ofDir("2026-12-11-Login")},
		{
			"a run folder",
			[]int{4},
			taskID + " has no task-brief.md and no brief: it is no task folder",
			func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
				tb.Helper()
				w.moveAway(tb, w.task)
				put(tb, filepath.Join(w.task, "outputs", "brief-x.md"), "x\n")
			},
		},
		{"no folder", []int{5}, "there is no folder BASE/data/work/|no record of its cleanup", gone},
		{
			"no folder, and an archive with no record",
			[]int{5},
			"no record of its cleanup|/" + ownArch + " is there",
			func(tb testing.TB, w *world, o *taskclean.Options, h *taskclean.Hooks) {
				tb.Helper()
				gone(tb, w, o, h)
				put(tb, w.archived("findings.md"), "x\n")
			},
		},
		{
			"no work root",
			[]int{5},
			"there is no folder BASE/data/work/",
			func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
				tb.Helper()
				w.moveAway(tb, w.root)
			},
		},
		{
			"the disk ignores case, and the name has another case",
			[]int{5},
			"there is no folder BASE/data/work/",
			func(tb testing.TB, w *world, _ *taskclean.Options, h *taskclean.Hooks) {
				tb.Helper()
				check(tb, os.Rename(w.task, filepath.Join(w.root, "2026-12-11-Login")))
				h.ReadDir = testutil.IgnoreCase(tb, w.task)
			},
		},
	}
}

// gone moves the task folder out of the work root.
func gone(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
	tb.Helper()
	w.moveAway(tb, w.task)
}

// socket makes a socket at p. The path that a socket is bound to has at most 107
// bytes on Linux and 103 on macOS, and TMPDIR alone can be longer. So the bind
// goes through a link in /tmp to the folder of p.
func socket(p string) error {
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return err //nolint:wrapcheck // the test prints it
	}
	dir, err := os.MkdirTemp("/tmp", "s")
	if err != nil {
		return errors.Join(err, syscall.Close(fd))
	}
	link := filepath.Join(dir, "l")
	return errors.Join(os.Symlink(filepath.Dir(p), link),
		syscall.Bind(fd, &syscall.SockaddrUnix{Name: filepath.Join(link, filepath.Base(p))}),
		syscall.Close(fd), os.Remove(link), os.Remove(dir))
}

// entryRefusals are the refusals for what is in the task folder.
func entryRefusals() []refusal {
	const x = taskID + "/outputs/x"
	pipe := func(p string) error { return syscall.Mkfifo(p, 0o600) }
	return []refusal{
		{"the task folder is a link", []int{6}, taskID + " is a link to " + otherID, placed(taskID, linkTo(otherID))},
		{"the task folder is a file", []int{6}, taskID + " is a file", placed(taskID, holding("x"))},
		{"a link", []int{6}, "outputs/x is a link to ../briefs", placed(x, linkTo("../briefs"))},
		{"a pipe", []int{6}, "outputs/x is a named pipe", placed(x, pipe)},
		{"a socket", []int{6}, "outputs/x is a socket", placed(x, socket)},
		{"a file in worktrees/", []int{17}, "/worktrees/x is no worktree", placed(taskID+"/worktrees/x", holding("x"))},
		{
			"a plain folder in worktrees/",
			[]int{17},
			"/worktrees/x" + noDotGit,
			placed(taskID+"/worktrees/x/y", holding("x")),
		},
	}
}

// systemRefusals are the refusals for mounts and rights.
func systemRefusals() []refusal {
	return []refusal{
		{"a mount below the folder", []int{7}, "/outputs/data is a mount", withMounts(taskID + "/outputs/data")},
		{"the folder is a mount", []int{7}, taskID + " is a mount", withMounts(taskID, taskID+"-other")},
		{
			"no list of mounts",
			[]int{8},
			"cannot read the list of mounts: " + errStop.Error(),
			func(_ testing.TB, _ *world, _ *taskclean.Options, h *taskclean.Hooks) {
				h.Mounts = func() ([]string, error) { return nil, errStop }
			},
		},
		{
			"a file with no read right",
			[]int{9},
			"cannot read|" + briefFile + ": permission denied",
			withMode(taskID+"/"+briefFile, 0, 0o600),
		},
		{
			"a folder with no read right",
			[]int{9},
			"cannot read|/briefs: permission denied",
			withMode(taskID+"/briefs", 0, 0o700),
		},
		{
			"a read-only folder",
			[]int{10},
			"cannot remove files in |/briefs: it is read-only",
			withMode(taskID+"/briefs", 0o500, 0o700),
		},
		{
			"a read-only task folder",
			[]int{10},
			"cannot remove files in |/" + taskID + ": it is read-only",
			withMode(taskID, 0o500, 0o700),
		},
		{
			"a read-only worktrees/",
			[]int{10},
			"cannot remove files in |/worktrees: it is read-only",
			func(tb testing.TB, w *world, o *taskclean.Options, h *taskclean.Hooks) {
				tb.Helper()
				placed(taskID+"/worktrees/x/y", emptyFolder)(tb, w, o, h)
				withMode(taskID+"/worktrees", 0o500, 0o700)(tb, w, o, h)
			},
		},
		{
			"a read-only work root",
			[]int{10},
			"cannot remove files in |/default: it is read-only",
			withMode("", 0o500, 0o700),
		},
		{
			"a file with the name of a record",
			[]int{11},
			"cleanup-7.txt has a name that the archive uses: rename it",
			placed(taskID+"/cleanup-7.txt", holding("x")),
		},
		{
			"a file with the name of a part",
			[]int{11},
			partFile + " has a name that the archive uses",
			placed(taskID+"/"+partFile, holding("x")),
		},
	}
}

// archiveRefusals are the refusals for what is in the archive.
func archiveRefusals() []refusal {
	badRecord := "run 2026-12-11T10:00:00Z agent-team 1\nfile abc\n"
	oldFile := linkTo("../" + oldID + "/findings.md")
	folder := []int{12}
	file := []int{13}
	own := func(name string) string { return ownArch + "/" + name }
	return []refusal{
		{"archive/ is a link", folder, "/archive" + noFolder, placed(archive, linkTo("../"))},
		{"the archive of the task is a link", folder, ownArch + noFolder, placed(ownArch, linkTo(oldID))},
		{"the archive of the task is a file", folder, ownArch + noFolder, placed(ownArch, holding("x"))},
		{"a folder of it is a file", folder, "/briefs" + noFolder, placed(own("briefs"), holding("x"))},
		{"a file of it is a folder", file, "/log.md" + noRegular, placed(own(logFile), emptyFolder)},
		{"a file of it is a link", file, "/log.md" + noRegular, placed(own(logFile), oldFile)},
		{"a record is a folder", file, record1 + noRegular, placed(own(record1), emptyFolder)},
		{"the part file is a folder", file, partFile + noRegular, placed(own(partFile), emptyFolder)},
		{"a bad record", file, record1 + `:2: cannot read "file abc"`, placed(own(record1), holding(badRecord))},
		{
			"a record with a bad escape", file, record1 + ":1: cannot read ",
			placed(own(record1), holding(`worktree "\q" commit `+strings.Repeat("0", 40)+" repository \"/x\"\n")),
		},
		{"another content", []int{14}, "the archive has another log.md", placed(own(logFile), holding("LOG\n"))},
		{
			"a copy with no read right",
			[]int{9},
			"cannot read |/log.md: permission denied",
			func(tb testing.TB, w *world, o *taskclean.Options, h *taskclean.Hooks) {
				tb.Helper()
				put(tb, w.archived(logFile), "log\n")
				withMode(own(logFile), 0, 0o600)(tb, w, o, h)
			},
		},
		{
			"two refusals at once",
			[]int{6, 14},
			"outputs/x is a link|the archive has another log.md",
			func(tb testing.TB, w *world, o *taskclean.Options, h *taskclean.Hooks) {
				tb.Helper()
				placed(taskID+"/outputs/x", linkTo("../briefs"))(tb, w, o, h)
				put(tb, w.archived(logFile), "LOG\n")
			},
		},
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	cases := slices.Concat(placeRefusals(), entryRefusals(), systemRefusals(), archiveRefusals())
	compared := testutil.CountCases(t, 42*2)
	for i := range cases {
		for _, apply := range []bool{false, true} {
			t.Run(cases[i].name+", apply "+strconv.FormatBool(apply), func(t *testing.T) {
				t.Parallel()
				defer compared()
				w := newWorld(t, taskFiles())
				opts, h := w.options(), taskclean.Hooks{}
				opts.Apply = apply
				cases[i].make(t, w, &opts, &h)
				checkRefused(t, w, &cases[i], opts, h)
			})
		}
	}
}

// TestSocketAtALongPath checks that the socket of the test cases does not need a
// short TMPDIR.
func TestSocketAtALongPath(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), strings.Repeat("d", 200), "x")
	check(t, os.Mkdir(filepath.Dir(p), 0o750))
	check(t, socket(p))
	info, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Type() != os.ModeSocket {
		t.Errorf("the mode is %v, want a socket", info.Mode())
	}
}

// TestSecondRun locks the task folder, as another run does.
func TestSecondRun(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	folder, err := os.Open(w.task)
	check(t, err)
	check(t, syscall.Flock(int(folder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB))
	tc := refusal{rules: []int{31}, texts: "another cleanup of " + taskID + " runs"}
	checkRefused(t, w, &tc, w.options(), taskclean.Hooks{})
	// A child process of a parallel test can hold a copy of the handle until its
	// exec, so the close alone does not end the lock.
	check(t, syscall.Flock(int(folder.Fd()), syscall.LOCK_UN))
	check(t, folder.Close())
	w.mustClean(t, done)
}

// checkRefused runs the cleanup, which must be refused with the rules and the
// texts of tc, and must change nothing.
func checkRefused(t *testing.T, w *world, tc *refusal, opts taskclean.Options, h taskclean.Hooks) {
	t.Helper()
	readable := !slices.Contains(tc.rules, 9)
	before := map[string]string{}
	if readable {
		before = snapshot(t, w.base)
	}
	out, err := w.cleanWith(t, opts, h)
	refused, ok := errors.AsType[*taskclean.RefusedError](err)
	if !ok || refused == nil || !errors.Is(err, taskclean.ErrRefused) {
		t.Fatalf("err = %v, want a RefusedError; output %q", err, out)
	}
	rules := make([]int, 0, len(refused.Refusals))
	for _, r := range refused.Refusals {
		rules = append(rules, r.Rule)
	}
	if !slices.Equal(rules, tc.rules) {
		t.Errorf("the rules are %v, want %v: %v", rules, tc.rules, err)
	}
	message := refused.Error()
	for part := range strings.SplitSeq(strings.ReplaceAll(tc.texts, "BASE", w.base), "|") {
		if !strings.Contains(message, part) {
			t.Errorf("the message lacks %q: %v", part, err)
		}
	}
	if readable {
		same(t, "everything", snapshot(t, w.base), before)
	}
}

func TestNoRefusal(t *testing.T) {
	t.Parallel()
	behindLink := func(tb testing.TB, w *world) {
		tb.Helper()
		check(tb, os.Symlink("data", filepath.Join(w.base, "link")))
	}
	tests := []struct {
		name string
		make setup
	}{
		{"a brief at the top only", func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			w.moveAway(tb, w.task)
			put(tb, filepath.Join(w.task, "brief-developer.md"), "x\n")
		}},
		{"a brief in briefs/ only", func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			check(tb, os.Remove(filepath.Join(w.task, taskBrief)))
		}},
		{"no brief, and a record", func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			w.moveAway(tb, filepath.Join(w.task, "briefs"))
			check(tb, os.Remove(filepath.Join(w.task, taskBrief)))
			put(tb, w.archived(record1), "run 2026-12-11T10:00:00Z agent-team 1\n")
		}},
		{"a relative path", func(tb testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			rel, err := filepath.Rel(w.project, w.task)
			check(tb, err)
			o.Dir = rel + "/"
		}},
		{"the data folder is behind a link", func(tb testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			behindLink(tb, w)
			o.DataDir = filepath.Join(w.base, "link")
		}},
		{"the path goes through a link", func(tb testing.TB, w *world, o *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			behindLink(tb, w)
			o.Dir = strings.Replace(w.task, "/data/", "/link/", 1)
		}},
		{"an empty read-only folder", func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			check(tb, os.Mkdir(filepath.Join(w.task, "empty"), 0o500))
		}},
		{"names that a shell would change", func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			for _, name := range []string{"a b", "-rf", "a\nb", `a"b`, "$HOME", "*"} {
				put(tb, filepath.Join(w.task, "outputs", name, name), name)
			}
		}},
		{"a name that is not UTF-8", func(tb testing.TB, w *world, _ *taskclean.Options, _ *taskclean.Hooks) {
			tb.Helper()
			const name = "\xff"
			err := os.MkdirAll(filepath.Join(w.task, "outputs", name), 0o750)
			if errors.Is(err, syscall.EILSEQ) {
				tb.Skipf("the file system of this folder takes no name that is not UTF-8: %v; "+
					"run it on one that does, as those of Linux do", err)
			}
			check(tb, err)
			put(tb, filepath.Join(w.task, "outputs", name, name), name)
		}},
		{"empty folders in worktrees/", placed(taskID+"/worktrees/x/y", emptyFolder)},
		{"a mount next to the folder", withMounts(taskID+"-x", "")},
	}
	compared := testutil.CountCases(t, 11)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			w := newWorld(t, taskFiles())
			opts, h := w.options(), taskclean.Hooks{}
			tc.make(t, w, &opts, &h)
			want := files(snapshot(t, w.task))
			out, err := w.cleanWith(t, opts, h)
			if err != nil || !strings.Contains(out, done) || exists(w.task) {
				t.Fatalf("err = %v, the folder is there: %t, output %q", err, exists(w.task), out)
			}
			same(t, "the archive", files(snapshot(t, w.archived(""))), want)
		})
	}
}

func TestPlan(t *testing.T) {
	t.Parallel()
	w := newWorld(t, map[string]string{taskBrief: "x\n", logFile: "log\n", "outputs/a b.txt": "a\n"})
	check(t, os.Mkdir(filepath.Join(w.task, "outputs", "empty"), 0o750))
	put(t, w.archived(logFile), "log\n")
	before := snapshot(t, w.base)
	opts := w.options()
	opts.Apply = false
	out, err := w.cleanWith(t, opts, taskclean.Hooks{})
	check(t, err)
	want := "remove log.md the archive has a copy\n" +
		"copy \"outputs/a b.txt\" to the archive, then remove\n" +
		"copy task-brief.md to the archive, then remove\n" +
		"folder " + w.task + " and 2 folders below it\n" +
		"to do this, run the command again with --apply\n"
	if squeeze(out) != want {
		t.Errorf("the plan is\n%s\nwant\n%s", out, want)
	}
	same(t, "everything", snapshot(t, w.base), before)
}

// squeeze makes one blank of several, so that a test does not depend on the
// width of the columns.
func squeeze(s string) string {
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return s
}

func TestThePlanChanges(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	// The list of mounts is read after the walk, so only the check after the
	// lock sees the new file.
	_, err := w.clean(t, taskclean.Hooks{Mounts: func() ([]string, error) {
		return nil, os.WriteFile(filepath.Join(w.task, "new.md"), nil, 0o600)
	}})
	if !errors.Is(err, taskclean.ErrStopped) || exists(w.archived("")) {
		t.Errorf("err = %v, the archive is there: %t; want a stop before the first copy", err, exists(w.archived("")))
	}
}

// TestOutputFails gives a run an output that takes no byte: a plan that nobody
// saw is not done.
func TestOutputFails(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	before := snapshot(t, w.base)
	err := taskclean.Run(t.Context(), &cutWriter{w: io.Discard}, w.options())
	if !errors.Is(err, errStop) {
		t.Errorf("err = %v, want the error of the writer", err)
	}
	same(t, "everything", snapshot(t, w.base), before)
}

func TestNilArguments(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	err := taskclean.Run(nil, &strings.Builder{}, w.options()) //nolint:staticcheck // the nil context is the case
	if !errors.Is(err, taskclean.ErrNilArgument) {
		t.Errorf("a nil context: %v", err)
	}
	err = taskclean.Run(t.Context(), nil, w.options())
	if !errors.Is(err, taskclean.ErrNilArgument) {
		t.Errorf("a nil writer: %v", err)
	}
	all := w.options()
	for _, opts := range []taskclean.Options{
		{},
		{From: all.From, DataDir: all.DataDir},
		{Dir: all.Dir, DataDir: all.DataDir},
		{Dir: all.Dir, From: all.From},
	} {
		err = taskclean.Run(t.Context(), &strings.Builder{}, opts)
		if !errors.Is(err, taskclean.ErrNoOptions) {
			t.Errorf("%+v: %v, want ErrNoOptions", opts, err)
		}
	}
	var refused *taskclean.RefusedError
	var stopped *taskclean.StoppedError
	if refused.Error() != taskclean.ErrRefused.Error() || stopped.Error() != taskclean.ErrStopped.Error() {
		t.Errorf("nil errors say %q and %q", refused.Error(), stopped.Error())
	}
}
