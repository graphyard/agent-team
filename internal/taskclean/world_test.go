// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/taskclean"
)

// Names that the tests use more than once.
const (
	taskID    = "2026-12-11-login"
	otherID   = "2026-12-12-other"
	oldID     = "2026-12-01-old"
	briefFile = "briefs/brief-developer.md"
	taskBrief = "task-brief.md"
	logFile   = "log.md"
	briefText = "brief\n"
	dataFile  = "outputs/data-developer/a.txt"
	archive   = "archive"
	partFile  = "cleanup.part"
	record1   = "cleanup-1.txt"
	record2   = "cleanup-2.txt"
	otherText = "another text\n"
	nothing   = "nothing to do"
	done      = "cleanup done"
)

// errStop is the error of a hook that stops a run.
var errStop = errors.New("stop of the test")

// world is a temporary folder with a project, a data folder with the task
// folders, and files that no cleanup touches.
type world struct {
	base, project, data, root, task string
	// typed is the data folder that the options have.
	typed string
}

// wantArchive returns the files of the archive after a cleanup of a new world,
// as a snapshot has them.
func wantArchive() map[string]string {
	want := taskFiles()
	for name, content := range want {
		want[name] = "file " + content
	}
	return want
}

// taskFiles returns the files of the task of a new world.
func taskFiles() map[string]string {
	return map[string]string{
		taskBrief:                      "# Task brief\n",
		logFile:                        "log\n",
		briefFile:                      briefText,
		dataFile:                       "a\n",
		"outputs/data-developer/b.txt": "b\n",
		"outputs/report-developer.md":  "report\n",
	}
}

// newWorld makes a world whose task has the given files.
func newWorld(tb testing.TB, files map[string]string) *world {
	tb.Helper()
	base, err := filepath.EvalSymlinks(tb.TempDir())
	check(tb, err)
	w := &world{base: base, project: filepath.Join(base, "proj"), data: filepath.Join(base, "data")}
	w.typed = w.data
	w.root = resolve.WorkRoot(w.data, w.project, "default")
	w.task = filepath.Join(w.root, taskID)
	put(tb, filepath.Join(w.project, ".agent-team", "project.yaml"), "{}\n")
	put(tb, filepath.Join(base, "home", "keep.txt"), "keep\n")
	check(tb, os.Mkdir(filepath.Join(base, "tmp"), 0o750))
	put(tb, filepath.Join(w.root, archive, oldID, "findings.md"), "old\n")
	for name, text := range files {
		put(tb, filepath.Join(w.task, name), text)
		put(tb, filepath.Join(w.root, otherID, name), "other "+text)
	}
	return w
}

// options returns the options of a cleanup of the task of w.
func (w *world) options() taskclean.Options {
	dir := w.typed + strings.TrimPrefix(w.task, w.data)
	return taskclean.Options{Dir: dir, From: w.project, DataDir: w.typed, Apply: true}
}

// useLink makes the options name the data folder through a link.
func (w *world) useLink(tb testing.TB) {
	tb.Helper()
	w.typed = filepath.Join(w.base, "link")
	check(tb, os.Symlink("data", w.typed))
}

// clean runs the cleanup with the hooks h and returns its output.
func (w *world) clean(tb testing.TB, h taskclean.Hooks) (string, error) {
	tb.Helper()
	return w.cleanWith(tb, w.options(), h)
}

// cleanWith is clean with other options.
func (w *world) cleanWith(tb testing.TB, opts taskclean.Options, h taskclean.Hooks) (string, error) {
	tb.Helper()
	if h.Sync == nil {
		h.Sync = func(*os.File) error { return nil }
	}
	if h.Git == nil {
		h.Git = gitCommand
	}
	h.TempDir = filepath.Join(w.base, "tmp")
	var out strings.Builder
	err := taskclean.RunWith(tb.Context(), &out, opts, h)
	return out.String(), err
}

// mustClean runs the cleanup, which must end with last in its last line.
func (w *world) mustClean(tb testing.TB, last string) {
	tb.Helper()
	out, err := w.clean(tb, taskclean.Hooks{})
	check(tb, err)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !strings.HasPrefix(lines[len(lines)-1], last) {
		tb.Errorf("the output ends with %q, want %q", lines[len(lines)-1], last)
	}
}

// moveAway moves an entry to the home folder of the world.
func (w *world) moveAway(tb testing.TB, path string) {
	tb.Helper()
	check(tb, os.Rename(path, filepath.Join(w.base, "home", "moved-"+filepath.Base(path))))
}

// archived returns the path of a file of the task in the archive.
func (w *world) archived(name string) string {
	return filepath.Join(w.root, archive, taskID, name)
}

// outside returns the snapshot of everything but the task folder and its
// archive.
func (w *world) outside(tb testing.TB) map[string]string {
	tb.Helper()
	all := snapshot(tb, w.base)
	own := []string{w.task, w.archived("")}
	maps.DeleteFunc(all, func(path, _ string) bool {
		return slices.ContainsFunc(own, func(dir string) bool {
			rel, err := filepath.Rel(dir, filepath.Join(w.base, path))
			return err == nil && rel != ".." && !strings.HasPrefix(rel, "../")
		})
	})
	return all
}

// check fails tb when err is an error.
func check(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}

// put writes a file and its folders.
func put(tb testing.TB, path, text string) {
	tb.Helper()
	check(tb, os.MkdirAll(filepath.Dir(path), 0o750))
	check(tb, os.WriteFile(path, []byte(text), 0o600))
}

// text returns the content of a file.
func text(tb testing.TB, path string) string {
	tb.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // a file of the test
	check(tb, err)
	return string(data)
}

// exists reports whether path is there; a link is not followed.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// snapshot returns the kind and the content of each entry below dir.
func snapshot(tb testing.TB, dir string) map[string]string {
	tb.Helper()
	all := map[string]string{}
	check(tb, filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err //nolint:wrapcheck // the test prints it
		}
		switch {
		case e.IsDir():
			all[rel] = "folder"
		case e.Type() == fs.ModeSymlink:
			target, linkErr := os.Readlink(path)
			all[rel] = "link " + target
			return linkErr //nolint:wrapcheck // the test prints it
		case e.Type().IsRegular():
			data, readErr := os.ReadFile(path) //nolint:gosec // a file of the test
			all[rel] = "file " + string(data)
			return readErr //nolint:wrapcheck // the test prints it
		default:
			all[rel] = e.Type().String()
		}
		return nil
	}))
	return all
}

// same fails tb for each entry in which two snapshots differ.
func same(tb testing.TB, what string, got, want map[string]string) {
	tb.Helper()
	if len(want) == 0 {
		tb.Errorf("%s: the snapshot is empty", what)
	}
	for _, path := range slices.Sorted(maps.Keys(want)) {
		if got[path] != want[path] {
			tb.Errorf("%s: %s is %q, want %q", what, path, got[path], want[path])
		}
	}
	for _, path := range slices.Sorted(maps.Keys(got)) {
		if _, ok := want[path]; !ok {
			tb.Errorf("%s: %s is new: %q", what, path, got[path])
		}
	}
}

var recordName = regexp.MustCompile(`^cleanup-\d+\.txt$`)

// files returns the files of a snapshot without the records of the cleanup.
func files(all map[string]string) map[string]string {
	all = maps.Clone(all)
	maps.DeleteFunc(all, func(path, entry string) bool {
		return !strings.HasPrefix(entry, "file ") || recordName.MatchString(path)
	})
	return all
}

// events runs a cleanup in a copy of the world that build makes, and returns
// each step with its path below the base of that world.
func events(tb testing.TB, build func() *world) []string {
	tb.Helper()
	var list []string
	w := build()
	_, err := w.clean(tb, taskclean.Hooks{Before: func(step, path string) error {
		rel, err := filepath.Rel(w.base, path)
		list = append(list, step+" "+rel)
		return err //nolint:wrapcheck // the test prints it
	}})
	check(tb, err)
	return list
}
