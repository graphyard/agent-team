// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// waitsOn returns the ID of the live item of kind safety, bug or tooling, or of
// target shellwarden, that the Home of l names, or "": the counting rule of
// section 8 of the process page says that l waits on a code fix then.
func waitsOn(l *lesson, items map[string]item) string {
	folders := itemStatusFolders()
	for _, id := range anyItemRef.FindAllString(l.home, -1) {
		it, ok := items[id]
		codeFix := slices.Contains([]string{kindSafety, kindBug, kindTooling}, it.kind) || it.target == "shellwarden"
		if ok && folders[it.status] == "" && codeFix {
			return id
		}
	}
	return ""
}

// sortedLessons returns the lessons in the order of their IDs.
func sortedLessons(lessons []lesson) []lesson {
	return slices.SortedFunc(slices.Values(lessons), func(a, b lesson) int { return compareLessonIDs(a.id, b.id) })
}

// checkWaiting returns a problem for each lesson that waits on a code fix and
// has a streak part or the status done.
func checkWaiting(lessons []lesson, items map[string]item) []string {
	var problems []string
	sorted := sortedLessons(lessons)
	for i := range sorted {
		l := &sorted[i]
		id := waitsOn(l, items)
		if id != "" && (l.hasStreak || l.status == statusDone) {
			problems = append(problems, fmt.Sprintf(
				"%s: waits on %s, a code fix that is not done, so it has no streak part and is not done", l.id, id))
		}
	}
	return problems
}

// checkMergedHome returns a problem for each live lesson whose Home names an
// item that merged into another item. The problem names the other item.
func checkMergedHome(lessons []lesson, items map[string]item) []string {
	var problems []string
	sorted := sortedLessons(lessons)
	for i := range sorted {
		l := &sorted[i]
		if lessonFolderOf(l.status) != "" {
			continue
		}
		for _, id := range anyItemRef.FindAllString(l.home, -1) {
			if it := items[id]; it.status == itemMerged {
				problems = append(problems, fmt.Sprintf("%s: the Home names %s, which merged into %s: name %s",
					l.id, id, it.mergedInto, it.mergedInto))
			}
		}
	}
	return problems
}

// waitCase is one case of the checks of the waiting lessons.
type waitCase struct {
	name string
	l    lesson
	// items are the items of the repository.
	items map[string]item
	// column is what the column Waits on of the lesson index shows.
	column string
	// fails is true when the check of the waiting lessons refuses the lesson.
	fails bool
}

// waitingLesson returns a lesson with the status status, the streak part streak
// (none for a negative number) and the Home that names the item B-5.
func waitingLesson(status string, streak int) lesson {
	l := indexLesson("I-7", status)
	l.home = "the item B-5 and the file `docs/x.md`"
	l.hasStreak = streak >= 0
	return l
}

// codeItem returns the item B-5 with the given kind, target and status.
func codeItem(kind, target, status string) map[string]item {
	return map[string]item{"B-5": {id: "B-5", kind: kind, target: target, status: status}}
}

// waitCases returns the 10 cases of C14.
func waitCases() []waitCase {
	const b5 = "B-5"
	live := codeItem(kindBug, "tests", "open")
	return []waitCase{
		{
			name: "a waiting lesson with streak 1", l: waitingLesson(statusAdopted, 1),
			items: live, column: b5, fails: true,
		},
		{
			name: "a waiting lesson that is done", l: waitingLesson(statusDone, -1),
			items: live, column: b5, fails: true,
		},
		{name: "the item is done", l: waitingLesson(statusAdopted, 1), items: codeItem(kindBug, "tests", statusDone)},
		{name: "an item of kind docs", l: waitingLesson(statusAdopted, 1), items: codeItem(kindDocs, "docs", "open")},
		{
			name: "an item of target shellwarden and kind decision", l: waitingLesson(statusAdopted, 1),
			items: codeItem(kindDecision, "shellwarden", kindDecision), column: b5, fails: true,
		},
		{name: "a Home with no item ID", l: noItemLesson(), items: live},
		{
			name: "an item that was done and is open again", l: waitingLesson(statusAdopted, 1),
			items: codeItem(kindTooling, "tooling", "open"), column: b5, fails: true,
		},
		{name: "the same lesson with no streak part", l: waitingLesson(statusAdopted, -1), items: live, column: b5},
		{
			name: "a done lesson reopened to adopted with streak 0", l: waitingLesson(statusAdopted, 0),
			items: live, column: b5, fails: true,
		},
		{
			name: "a done lesson reopened with no streak part", l: waitingLesson(statusBackported, -1),
			items: live, column: b5,
		},
	}
}

// noItemLesson returns an adopted lesson with streak 1 whose Home names no item.
func noItemLesson() lesson {
	l := waitingLesson(statusAdopted, 1)
	l.home = homeNone
	return l
}

func TestLessonsWaitOnFix(t *testing.T) {
	t.Parallel()
	tests := waitCases()
	compared := testutil.CountCases(t, 10)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := strings.Join(checkWaiting([]lesson{tt.l}, tt.items), "\n")
			if tt.fails && (!strings.Contains(got, tt.l.id) || !strings.Contains(got, "B-5")) {
				t.Errorf("checkWaiting = %q, want a problem that names %s and B-5", got, tt.l.id)
			}
			if !tt.fails && got != "" {
				t.Errorf("checkWaiting = %q, want none", got)
			}
		})
	}
}

func TestLessonIndexWaitsOn(t *testing.T) {
	t.Parallel()
	tests := waitCases()
	compared := testutil.CountCases(t, 10)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			index := buildLessonIndex(lessonsOf(tt.l), tt.items)
			var rows []string
			for line := range strings.SplitSeq(index, "\n") {
				if strings.HasPrefix(line, "| [I-7]") {
					rows = append(rows, line)
				}
			}
			if len(rows) != 1 {
				t.Fatalf("the index has %d rows for I-7, want 1:\n%s", len(rows), index)
			}
			cells := strings.Split(strings.TrimSuffix(rows[0], " |"), " | ")
			if got := cells[len(cells)-1]; got != tt.column {
				t.Errorf("the column Waits on = %q, want %q", got, tt.column)
			}
		})
	}
}

func TestLessonHomeMergedItem(t *testing.T) {
	t.Parallel()
	merged := map[string]item{
		itemB2: {id: itemB2, status: itemMerged, mergedInto: itemB1},
		itemB1: {id: itemB1, status: "open", kind: kindDocs},
	}
	home := func(status, text string) lesson {
		l := indexLesson("I-7", status)
		l.home = text
		return l
	}
	tests := []struct {
		name string
		l    lesson
		want string
	}{
		{name: "a trial lesson that names a merged item", l: home(statusTrial, "the item B-2"), want: itemB1},
		{name: "a planned lesson that names a merged item", l: home(statusPlanned, "the item B-2"), want: itemB1},
		{name: "a retired lesson that names a merged item", l: home(statusRetired, "the item B-2")},
		{name: "a live lesson that names a live item", l: home(statusTrial, "the item B-1")},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := strings.Join(checkMergedHome([]lesson{tt.l}, merged), "\n")
			if tt.want == "" && got != "" {
				t.Errorf("checkMergedHome = %q, want none", got)
			}
			if tt.want != "" && (!strings.Contains(got, ": name "+tt.want) || !strings.Contains(got, itemB2)) {
				t.Errorf("checkMergedHome = %q, want a problem that names B-2 and says name %s", got, tt.want)
			}
		})
	}
}

// processFeedbackPage is the process page, which gives the Recent line of a
// lesson that waits on a code fix.
const processFeedbackPage = "docs/80-development/50-process-feedback.md"

// waitsRecentLine matches the sentence of the process page that gives the whole
// Recent line that the steward adds to a lesson that waits.
var waitsRecentLine = regexp.MustCompile("(?s)adds\\s+the\\s+`Recent`\\s+line\\s+`([^`]+)`")

// TestWaitsRecentLineOnPage checks that the Recent line that the process page
// gives for a waiting lesson is a Recent entry that a lesson file may hold, once
// its placeholders have values.
func TestWaitsRecentLineOnPage(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(repoDir(), processFeedbackPage))
	if err != nil {
		t.Fatal(err)
	}
	m := waitsRecentLine.FindStringSubmatch(string(b))
	if m == nil {
		t.Fatalf("%s has no sentence \"adds the `Recent` line `...`\"", processFeedbackPage)
	}
	line := strings.NewReplacer("<date>", "2026-12-21", "<task id>", "2026-12-21-governance",
		"<item ID>", itemB1).Replace(strings.Join(strings.Fields(m[1]), " "))
	if problem := checkRecent([]string{line}, 0); problem != "" {
		t.Errorf("the Recent line %q of the process page: %s", m[1], problem)
	}
	if !strings.Contains(line, ": waits on "+itemB1) {
		t.Errorf("the Recent line %q does not say \"waits on <item ID>\"", m[1])
	}
}

// TestExpiryExcludesCountingTasks checks that the process page says, for the
// expiry of a lesson and for the expiry of a P3 item, that a task in which the
// steward only counted notes is not a landed task (owner decisions of
// 2026-12-20 and 2026-12-21).
func TestExpiryExcludesCountingTasks(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(repoDir(), processFeedbackPage))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	compared := testutil.CountCases(t, 2)
	for _, tt := range []struct{ name, start, want string }{
		{"lesson", "**Expiry.**", "neither does a task in which the steward only counted notes"},
		{"P3 item", "**The expiry of a P3 item.**", "neither is a task in which the steward only counted notes"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, rest, found := strings.Cut(page, tt.start)
			if !found {
				t.Fatalf("%s has no paragraph %q", processFeedbackPage, tt.start)
			}
			paragraph, _, _ := strings.Cut(rest, "\n\n")
			if !strings.Contains(strings.Join(strings.Fields(paragraph), " "), tt.want) {
				t.Errorf("the paragraph %q has no sentence with %q", tt.start, tt.want)
			}
		})
		compared()
	}
}

// TestLessonItemChecksOnDisk runs the checks of the waiting lessons and of the
// merged Home on the files of this repository. Until the files have moved, the
// items are none and no lesson waits.
func TestLessonItemChecksOnDisk(t *testing.T) {
	t.Parallel()
	lessons := diskLessons(t).lessons
	list := make([]lesson, 0, len(lessons))
	for id := range lessons {
		list = append(list, lessons[id])
	}
	items := diskItems(t)
	for _, p := range append(checkWaiting(list, items), checkMergedHome(list, items)...) {
		t.Error(p)
	}
}
