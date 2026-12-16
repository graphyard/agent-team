// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestLessonsCopyTheRegister checks, once, at the commit that adds the lesson
// files, that each row of the improvements register was copied into its
// lesson. The commit that removes the register removes this test.
func TestLessonsCopyTheRegister(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(layerDir(), "feedback", "improvements.md"))
	if err != nil {
		t.Fatal(err)
	}
	folder := readLessons(os.DirFS(layerDir()), lessonsDir)
	if len(folder.problems) > 0 {
		t.Fatal(folder.problems)
	}
	rows := 0
	for line := range strings.SplitSeq(string(b), "\n") {
		cells := strings.Split(line, "|")
		if len(cells) != 11 || !strings.HasPrefix(cells[1], " I-") {
			continue
		}
		rows++
		want := registerRow(t, cells)
		if got := folder.lessons[want.id]; got != want {
			t.Errorf("lesson %s = %+v, want %+v from the register", want.id, got, want)
		}
	}
	if rows != 105 || len(folder.lessons) != 105 {
		t.Errorf("compared %d rows with %d lessons, want 105 of each", rows, len(folder.lessons))
	}
}

// registerRow returns what the lesson of a register row holds. cells are the
// parts of the row between its "|" signs.
func registerRow(t *testing.T, cells []string) lesson {
	t.Helper()
	cell := func(i int) string { return strings.Trim(strings.TrimSpace(cells[i]), "`") }
	// The counts that a row states in other words than "broken".
	stated := map[string]int{
		"I-19":  2, // "one time not from date", in two runs
		"I-91":  2, // "two copies wider than the probe"
		"I-101": 2, // "1 lead ruling, R15, and 1 owner stop"
	}
	l := lesson{id: cell(1), status: cell(6), destination: cell(4), broken: stated[cell(1)]}
	brokenTimes := regexp.MustCompile(`\bbroken (?:at least )?(\d+) times|\bbroken once\b`)
	for _, entry := range regexp.MustCompile(`\]\(runs/[^)]*\): `).Split(cells[7], -1)[1:] {
		if !strings.HasPrefix(entry, "used") {
			continue
		}
		l.runs++
		for _, m := range brokenTimes.FindAllStringSubmatch(entry, -1) {
			if m[1] == "" {
				l.broken++
				continue
			}
			n, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatal(err)
			}
			l.broken += n
		}
	}
	return l
}
