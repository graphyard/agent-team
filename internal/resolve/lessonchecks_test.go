// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// mergedPrefix starts the Home of a lesson that another lesson replaced.
const mergedPrefix = "merged into "

// checkMerges returns a problem for each lesson whose Home is "merged into
// <ID>" and whose ID names no lesson, is the lesson itself, or leads to a
// cycle of merges. The problems come in the order of the lesson IDs.
func checkMerges(lessons map[string]lesson) []string {
	targets := make(map[string]string, len(lessons))
	for id := range lessons {
		if target, merged := strings.CutPrefix(lessons[id].home, mergedPrefix); merged {
			targets[id] = target
		} else {
			targets[id] = ""
		}
	}
	return mergeProblems("lesson", targets)
}

// mergeProblems returns a problem for each ID of targets whose target, which
// is "" for an ID that merges into none, is not a key of targets (noun names
// what the keys are), is the ID itself, or leads to a cycle of merges. The
// problems come in the order of the IDs.
func mergeProblems(noun string, targets map[string]string) []string {
	var problems []string
	for _, id := range slices.Sorted(maps.Keys(targets)) {
		target := targets[id]
		_, exists := targets[target]
		switch {
		case target == "":
		case target == id:
			problems = append(problems, id+": merged into itself")
		case !exists:
			problems = append(problems, id+": merged into "+target+", which is no "+noun)
		case mergeCycle(targets, id):
			problems = append(problems, id+": merged into "+target+", which leads to "+problemCycle)
		default:
		}
	}
	return problems
}

// mergeCycle reports whether the chain of merges that starts at id comes back
// to an ID that it already passed.
func mergeCycle(targets map[string]string, id string) bool {
	passed := map[string]bool{}
	for {
		if passed[id] {
			return true
		}
		passed[id] = true
		next := targets[id]
		if _, ok := targets[next]; next == "" || !ok {
			return false
		}
		id = next
	}
}

// lessonLink matches the address of a Markdown link.
var lessonLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// brokenLessonLinks returns a problem for each relative link of a lesson file
// in the folder dir of fsys, and its folders done and retired, that names no
// file of fsys. A link that starts with https:// or # is not relative.
func brokenLessonLinks(fsys fs.FS, dir string) []string {
	var problems []string
	err := fs.WalkDir(fsys, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(name, ".md") {
			return err
		}
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		for _, m := range lessonLink.FindAllStringSubmatch(string(b), -1) {
			target, _, _ := strings.Cut(m[1], "#")
			if target == "" || strings.HasPrefix(target, "https://") {
				continue
			}
			resolved := path.Join(path.Dir(name), target)
			_, statErr := fs.Stat(fsys, resolved)
			if statErr != nil {
				problems = append(problems, name+": the link "+m[1]+" does not resolve: no file "+resolved)
			}
		}
		return nil
	})
	if err != nil {
		problems = append(problems, err.Error())
	}
	return problems
}

func TestMergedInto(t *testing.T) {
	t.Parallel()
	merged := func(ids ...string) map[string]lesson {
		out := map[string]lesson{}
		for i := 0; i+1 < len(ids); i += 2 {
			out[ids[i]] = lesson{id: ids[i], home: ids[i+1]}
		}
		return out
	}
	tests := []struct {
		name    string
		lessons map[string]lesson
		want    string
	}{
		{name: "no merge", lessons: merged("I-1", homeNone)},
		{name: "a merge into a lesson", lessons: merged("I-1", "merged into I-2", "I-2", homeNone)},
		{
			name:    "a chain of merges",
			lessons: merged("I-1", "merged into I-2", "I-2", "merged into I-3", "I-3", homeNone),
		},
		{
			name: "a name with no lesson", lessons: merged("I-1", "merged into I-9"),
			want: "I-1: merged into I-9, which is no lesson",
		},
		{name: "the lesson itself", lessons: merged("I-1", "merged into I-1"), want: "I-1: merged into itself"},
		{
			name:    "a cycle of two",
			lessons: merged("I-1", "merged into I-2", "I-2", "merged into I-1"), want: problemCycle,
		},
		{
			name: "a cycle of three that a chain leads to",
			lessons: merged("I-1", "merged into I-2", "I-2", "merged into I-3", "I-3", "merged into I-4",
				"I-4", "merged into I-2"),
			want: problemCycle,
		},
	}
	compared := testutil.CountCases(t, 7)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := strings.Join(checkMerges(tt.lessons), "\n")
			if (tt.want == "") != (got == "") || !strings.Contains(got, tt.want) {
				t.Errorf("checkMerges = %q, want %q", got, tt.want)
			}
		})
	}
}

// lessonsRoot is the lesson folder in the fixtures of TestLessonLinksResolve.
const lessonsRoot = ".agent-team/feedback/lessons"

func TestLessonLinksResolve(t *testing.T) {
	t.Parallel()
	const (
		live     = lessonsRoot + "/I-1.md"
		retired  = lessonsRoot + "/retired/I-1.md"
		done     = lessonsRoot + "/done/I-2.md"
		deep     = "../../../docs/x.md"
		deeper   = "../../../../docs/x.md"
		brokenOn = " does not resolve"
		docsX    = "docs/x.md"
	)
	link := func(target string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("See [x](" + target + ").\n")}
	}
	docs := &fstest.MapFile{Data: []byte("x\n")}
	tests := []struct {
		name string
		fsys fstest.MapFS
		want string
	}{
		{name: "a link from the live folder", fsys: fstest.MapFS{live: link(deep), docsX: docs}},
		{
			name: "the same link from retired", fsys: fstest.MapFS{retired: link(deep), docsX: docs},
			want: retired + ": the link " + deep + brokenOn,
		},
		{name: "a link with one more level from retired", fsys: fstest.MapFS{retired: link(deeper), docsX: docs}},
		{name: "an anchor is cut", fsys: fstest.MapFS{live: link(deep + "#a"), docsX: docs}},
		{name: "an address with https", fsys: fstest.MapFS{live: link("https://example.org/x")}},
		{name: "a bare anchor", fsys: fstest.MapFS{live: link("#a")}},
		{
			name: "a file that is not there", fsys: fstest.MapFS{live: link(deep)},
			want: live + ": the link " + deep + brokenOn,
		},
		{name: "a link in the done folder", fsys: fstest.MapFS{done: link(deeper), docsX: docs}},
	}
	compared := testutil.CountCases(t, 8)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := strings.Join(brokenLessonLinks(tt.fsys, lessonsRoot), "\n")
			if (tt.want == "") != (got == "") || !strings.Contains(got, tt.want) {
				t.Errorf("brokenLessonLinks = %q, want %q", got, tt.want)
			}
		})
	}
}
