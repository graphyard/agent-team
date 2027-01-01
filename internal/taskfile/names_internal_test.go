// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import "testing"

// Member names that the tests use.
const (
	devMember  = "developer"
	stewMember = "process-steward"
	advMember  = "adversarial-reviewer"
)

// Classes of a file name in the tests.
const (
	classValid = "valid"
	classBad   = "bad"
	classOther = "other"
)

// nameCase is a file name with the result of the forms of the work folder.
type nameCase struct {
	name  string
	class string // classValid, classBad (looks like a task file, is not) or classOther
	want  taskFile
	scan  bool // the default scan reads the name
}

// nameCases returns the names of corner cases C14, C15 and C34.
func nameCases() []nameCase {
	return []nameCase{
		{"task-brief.md", classValid, taskFile{kind: kindTaskBrief}, true},
		{"brief-developer.md", classValid, taskFile{kind: kindBrief, member: devMember}, true},
		{"brief-developer-fix-1.md", classValid, taskFile{kind: kindBrief, member: devMember, round: 1}, true},
		{
			"brief-process-steward-fix-12.md", classValid,
			taskFile{kind: kindBrief, member: stewMember, round: 12},
			true,
		},
		{"report-developer.md", classValid, taskFile{kind: kindReport, member: devMember}, true},
		{"review-reviewer.md", classValid, taskFile{kind: kindReview, member: "reviewer"}, true},
		{
			"verdict-1-adversarial-reviewer.md", classValid,
			taskFile{kind: kindVerdict, member: advMember, round: 1},
			true,
		},
		{"verdict-23-x.md", classValid, taskFile{kind: kindVerdict, member: "x", round: 23}, true},
		{"design-architect.md", classValid, taskFile{kind: kindDesign, member: "architect"}, true},
		{"findings.md", classValid, taskFile{kind: kindFindings}, true},
		{"status.md", classValid, taskFile{kind: kindStatus}, true},
		{"log.md", classValid, taskFile{kind: kindLog}, true},

		{"report.md", classBad, taskFile{}, true},
		{"brief.md", classBad, taskFile{}, true},
		{"review.md", classBad, taskFile{}, true},
		{"brief-developer-fix-0.md", classBad, taskFile{}, true},
		{"brief-developer-fix-01.md", classBad, taskFile{}, true},
		{"brief-a-fix-1-fix-2.md", classBad, taskFile{}, true},
		{"brief-developer-fix-99999999999999999999.md", classBad, taskFile{}, true},
		{"verdict-0-x.md", classBad, taskFile{}, true},
		{"report-Developer.md", classBad, taskFile{}, true},
		{"task-brief-2.md", classBad, taskFile{}, false},
		{"verdict-x.md", classBad, taskFile{}, true},
		{"report-developer-fix-1.md", classBad, taskFile{}, true},
		{"briefing.md", classBad, taskFile{}, true},

		{"notes.md", classOther, taskFile{}, false},
		{"Findings.md", classOther, taskFile{}, false},
		{"Task-Brief.md", classOther, taskFile{}, false},
		{"Report-x.md", classOther, taskFile{}, false},
		{"brief-x.txt", classBad, taskFile{}, false},
		{"brief-x-md", classBad, taskFile{}, false},
		{"brief-x.md.bak", classBad, taskFile{}, false},
	}
}

// TestParseTaskFileName checks the forms of the task file names against the
// valid names, the names that look like a task file and are not one, and the
// names that are not task files.
func TestParseTaskFileName(t *testing.T) {
	t.Parallel()
	count := map[string]int{}
	for _, c := range nameCases() {
		count[c.class]++
		t.Run(c.class+" "+c.name, func(t *testing.T) {
			t.Parallel()
			got, ok := parseFileName(c.name)
			if ok != (c.class == classValid) || got != c.want {
				t.Errorf("parseFileName(%q) = %+v, %v; want %+v, %v", c.name, got, ok, c.want, c.class == classValid)
			}
			if scan := scansByDefault(c.name); scan != c.scan {
				t.Errorf("scansByDefault(%q) = %v, want %v", c.name, scan, c.scan)
			}
		})
	}
	want := map[string]int{classValid: 12, classBad: 16, classOther: 4}
	for class, n := range want {
		if count[class] != n {
			t.Errorf("%d %s names, want %d", count[class], class, n)
		}
	}
}
