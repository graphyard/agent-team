// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// lessonsHome is the folder of the lessons in the fixtures of this file.
const lessonsHome = "lessons"

// lessonOf returns baseLesson with the ID id and the status status. A `done`
// lesson also names its former status in the Decided line.
func lessonOf(id, status string) *fstest.MapFile {
	text := strings.Replace(baseLesson, titleID, id+":", 1)
	text = strings.Replace(text, statusAndHome,
		status+" (project) | Home: .agent-team/fragments/cd-in-sequence.md", 1)
	if status == statusDone {
		text = strings.Replace(text, "owner: backport queued", "owner: done, was adopted", 1)
	}
	return &fstest.MapFile{Data: []byte(text)}
}

// allStatuses returns the 8 statuses of a lesson, in the order of the process
// page.
func allStatuses() []string {
	return []string{
		statusProposed, statusTrial, statusAdopted, statusPlanned, statusCandidate, statusBackported, statusDone,
		statusRetired,
	}
}

// folderCase is one case of TestReadLessonFolders. want is "" for a folder that
// reads with no problem.
type folderCase struct {
	name   string
	fsys   fstest.MapFS
	want   string
	parsed int
}

// statusFolderCases returns one case for each status in each of the 3 folders.
func statusFolderCases() []folderCase {
	statuses := allStatuses()
	cases := make([]folderCase, 0, 3*len(statuses))
	for _, status := range statuses {
		for _, folder := range []string{"", doneFolder, retiredFolder} {
			name := path.Join(lessonsHome, folder, "I-94.md")
			c := folderCase{
				name: status + " in " + path.Join(lessonsHome, folder) + "/",
				fsys: fstest.MapFS{name: lessonOf("I-94", status)}, parsed: 1,
			}
			if folder != lessonFolderOf(status) {
				c.want = name + ": the status \"" + status + "\" belongs in " + lessonFolderPath(status) + ", not in " +
					path.Join(lessonsHome, folder) + "/"
			}
			cases = append(cases, c)
		}
	}
	return cases
}

// lessonFolderPath returns the folder that holds status, as the problem names it.
func lessonFolderPath(status string) string {
	return path.Join(lessonsHome, lessonFolderOf(status)) + "/"
}

// listFolderCases returns the cases for the entries of the 3 folders (C2).
func listFolderCases() []folderCase {
	in := func(folder, name string) string { return path.Join(lessonsHome, folder, name) }
	live := in("", "I-94.md")
	trial := lessonOf("I-94", statusTrial)
	return []folderCase{
		{name: "no done or retired folder", parsed: 1, fsys: fstest.MapFS{live: trial}},
		{
			name: "one ID in two folders", parsed: 1, want: "I-94 is also in " + live,
			fsys: fstest.MapFS{live: trial, in(doneFolder, "I-94.md"): lessonOf("I-94", statusDone)},
		},
		{
			name: "names that differ only in case in two folders", parsed: 1, want: "differs only in case",
			fsys: fstest.MapFS{live: trial, in(retiredFolder, "i-94.md"): lessonOf("I-94", statusRetired)},
		},
		{
			name: "an entry that is not a lesson file in done", parsed: 1, want: wantNotMarkdown,
			fsys: fstest.MapFS{in(doneFolder, "I-2.md"): lessonOf("I-2", statusDone), in(doneFolder, "notes.txt"): {}},
		},
		{
			name: "a folder that is neither done nor retired", parsed: 1, want: wantNotRegular,
			fsys: fstest.MapFS{live: trial, in("old", "I-2.md"): lessonOf("I-2", statusTrial)},
		},
		{
			name: "done is a file", parsed: 1, want: in("", doneFolder) + ": not a folder",
			fsys: fstest.MapFS{live: trial, in("", doneFolder): {Data: []byte("x")}},
		},
		{
			name: "retired is a link", parsed: 1, want: in("", retiredFolder) + ": not a folder",
			fsys: fstest.MapFS{live: trial, in("", retiredFolder): {Mode: fs.ModeSymlink, Data: []byte("done")}},
		},
		{
			name: "a lesson only in done", parsed: 1,
			fsys: fstest.MapFS{in(doneFolder, "I-2.md"): lessonOf("I-2", statusDone)},
		},
	}
}

func TestReadLessonFolders(t *testing.T) {
	t.Parallel()
	tests := slices.Concat(statusFolderCases(), listFolderCases())
	compared := testutil.CountCases(t, 32)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := readLessons(tt.fsys, lessonsHome)
			if len(got.lessons) != tt.parsed {
				t.Errorf("readLessons = %d lessons, want %d (problems %q)", len(got.lessons), tt.parsed, got.problems)
			}
			text := strings.Join(slices.Concat(got.problems, got.misplaced), "\n")
			if tt.want == "" && text != "" {
				t.Errorf("problems = %q, want none", text)
			}
			if tt.want != "" && !strings.Contains(text, tt.want) {
				t.Errorf("problems = %q, want %q", text, tt.want)
			}
		})
	}
}

// TestReadLessonFoldersOnDisk checks the types that the operating system gives
// for a link and a file in place of a folder.
func TestReadLessonFoldersOnDisk(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, lessonsHome, "I-94.md"), baseLesson)
	err := os.Symlink("I-94.md", filepath.Join(dir, lessonsHome, retiredFolder))
	if err != nil {
		t.Skipf("no links on this system: %v", err)
	}
	writeFile(t, filepath.Join(dir, lessonsHome, doneFolder), "x")
	problems := readLessons(os.DirFS(dir), lessonsHome).problems
	want := []string{"lessons/done: not a folder", "lessons/retired: not a folder"}
	if !slices.Equal(problems, want) {
		t.Errorf("readLessons = %q, want %q", problems, want)
	}
}
