// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
)

var (
	// anyItemRef matches the form of an item ID, also one with a leading zero,
	// which names no file.
	anyItemRef = regexp.MustCompile(`\bB-\d+\b`)
	// datedLessonRef matches the form L-<yyyymmdd>-<hex> of a lesson ID.
	datedLessonRef = regexp.MustCompile(`\bL-\d{8}-[0-9a-f]{6}\b`)
)

// claudeMD is the file of the project rules that the check of the IDs reads.
const claudeMD = "CLAUDE.md"

// refRoots are the places that the check of the IDs reads: the project layer,
// the Claude rules and the docs. CLAUDE.md is read as a file.
func refRoots() []string { return []string{".agent-team", ".claude", "docs", claudeMD} }

// refForms returns the forms of an ID that the file name is read for, or nil for
// a file that is not read (design section 4). The item files and the lesson
// files, and the project layer, are read for each form of ID. A docs page is
// read for the IDs B-<number> and L-<yyyymmdd>-<hex> only, because I-<number> is
// also the form of the finding IDs of a review. The dated records, which keep the
// words of their day, and the design page, whose IDs are examples, are not read.
func refForms(name string) []*regexp.Regexp {
	all := []*regexp.Regexp{anyItemRef, lessonRef}
	switch {
	case !strings.HasSuffix(name, ".md") && !strings.HasPrefix(name, ".agent-team/"):
		return nil
	case strings.HasPrefix(name, backlogDir+"/"):
		return all
	case strings.HasPrefix(name, "docs/"):
		skipped := []string{"docs/90-decisions/", "docs/80-development/plans/", "docs/10-research/"}
		if name == backlogDesign || strings.HasSuffix(name, "-report.md") ||
			slices.ContainsFunc(skipped, func(p string) bool { return strings.HasPrefix(name, p) }) {
			return nil
		}
		return []*regexp.Regexp{anyItemRef, datedLessonRef}
	default:
		return all
	}
}

// readRefFiles calls visit with the name, the text and the forms of each file
// that the checks of references read (refForms). It returns the problems that
// visit gives, and a problem for each file that it cannot read.
func readRefFiles(fsys fs.FS, visit func(name, text string, forms []*regexp.Regexp) []string) []string {
	var problems []string
	for _, root := range refRoots() {
		err := fs.WalkDir(fsys, root, func(name string, d fs.DirEntry, err error) error {
			switch {
			case errors.Is(err, fs.ErrNotExist):
				return nil
			case err != nil:
				return err
			case d.IsDir() && slices.Contains([]string{".agent-team/sessions", ".agent-team/state"}, name):
				return fs.SkipDir
			}
			forms := refForms(name)
			if d.IsDir() || forms == nil {
				return nil
			}
			b, err := fs.ReadFile(fsys, name)
			if err != nil {
				return fmt.Errorf("read %s: %w", name, err)
			}
			problems = append(problems, visit(name, string(b), forms)...)
			return nil
		})
		if err != nil {
			problems = append(problems, err.Error())
		}
	}
	return problems
}

// danglingRefs returns a problem for each ID in the places that section 4 of the
// design reads that is not a key of ids.
func danglingRefs(fsys fs.FS, ids map[string]bool) []string {
	return readRefFiles(fsys, func(name, text string, forms []*regexp.Regexp) []string {
		return danglingInText(name, text, forms, ids)
	})
}

// danglingInText returns a problem for each ID of the forms in the text of the
// file name that is not a key of ids.
func danglingInText(name, text string, forms []*regexp.Regexp, ids map[string]bool) []string {
	var problems []string
	for i, line := range strings.Split(text, "\n") {
		for _, re := range forms {
			for _, id := range re.FindAllString(line, -1) {
				if !ids[id] {
					problems = append(problems, fmt.Sprintf("%s:%d: %s names no file", name, i+1, id))
				}
			}
		}
	}
	return problems
}

// refIDs returns the IDs of all items and lessons as the set that danglingRefs
// takes.
func refIDs(items map[string]item, lessons map[string]lesson) map[string]bool {
	ids := map[string]bool{}
	for id := range items {
		ids[id] = true
	}
	for id := range lessons {
		ids[id] = true
	}
	return ids
}

// TestBacklogRefs checks the dangling IDs: where they are read, where they are
// not, and that an ID of a closed item is not dangling (C13).
func TestBacklogRefs(t *testing.T) {
	t.Parallel()
	const (
		processPage = "docs/80-development/50-process-feedback.md"
		handoff     = ".agent-team/feedback/handoff.md"
		lessonFile  = ".agent-team/feedback/lessons/I-1.md"
		orchestrate = "docs/40-orchestrator.md"
		dangling    = "B-999"
		datedID     = "L-20261201-abcdef"
	)
	text := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s + "\n")} }
	tests := []struct {
		name  string
		path  string
		text  string
		wants string
	}{
		{name: "a docs page", path: processPage, text: "waits on " + dangling, wants: processPage},
		{name: "an item file", path: backlogDir + "/B-001.md", text: "waits on " + dangling, wants: "B-001.md"},
		{name: "CLAUDE.md", path: claudeMD, text: "waits on " + dangling, wants: claudeMD},
		{
			name: "a file of .claude", path: ".claude/rules/workflow.md", text: "waits on " + dangling,
			wants: ".claude/rules/workflow.md",
		},
		{name: "a report", path: "docs/80-development/x-report.md", text: "waits on " + dangling},
		{name: "the hand-off", path: handoff, text: "see " + dangling, wants: handoff},
		{name: "a lesson Home", path: lessonFile, text: "Home: " + dangling, wants: lessonFile},
		{name: "an ADR", path: "docs/90-decisions/0045-x.md", text: dangling},
		{name: "a plan", path: "docs/80-development/plans/p-plan.md", text: dangling},
		{name: "the design page", path: backlogDesign, text: dangling},
		{name: "a finding ID in a docs page", path: orchestrate, text: "finding I-12"},
		{name: "a closed item", path: processPage, text: "see B-7, which is closed"},
		{name: "a lesson ID in the project layer", path: handoff, text: "see I-99", wants: "I-99"},
		{name: "a lesson ID in a docs page", path: processPage, text: "see I-99"},
		{
			name: "a dated lesson ID in a docs page", path: processPage, text: "see " + datedID,
			wants: datedID,
		},
		{name: "an item ID with a leading zero", path: processPage, text: "see B-007", wants: "B-007"},
		{name: "a file of a session", path: ".agent-team/sessions/default-1/notes.md", text: dangling},
		{name: "a file of the state", path: ".agent-team/state/notes.md", text: dangling},
		{
			name: "the Recent line of a waiting lesson", path: lessonFile, wants: lessonFile,
			text: "- 2026-12-21 process-steward: 2026-12-21-x: waits on " + dangling,
		},
	}
	compared := testutil.CountCases(t, 19)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			fsys := fstest.MapFS{tt.path: text(tt.text), "docs/other.md": text("no ID here")}
			ids := map[string]bool{"B-7": true, "I-1": true}
			got := strings.Join(danglingRefs(fsys, ids), "\n")
			if tt.wants == "" && got != "" {
				t.Errorf("danglingRefs = %q, want none", got)
			}
			if tt.wants != "" && !strings.Contains(got, tt.wants) {
				t.Errorf("danglingRefs = %q, want a problem with %q", got, tt.wants)
			}
		})
	}
}

// TestBacklogRefsOnDisk checks the IDs of this repository.
func TestBacklogRefsOnDisk(t *testing.T) {
	t.Parallel()
	items := diskBacklog(t).items
	for _, p := range danglingRefs(os.DirFS(repoDir()), refIDs(items, diskLessons(t).lessons)) {
		t.Error(p)
	}
}
