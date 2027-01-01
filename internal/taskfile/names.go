// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"regexp"
	"strconv"
)

// fileKind is the kind of a task file, by its name.
type fileKind int

const (
	kindTaskBrief fileKind = iota + 1
	kindBrief
	kindReport
	kindReview
	kindVerdict
	kindDesign
	kindFindings
	kindStatus
	kindLog
)

// reportsWork reports whether a file of the kind says what its member did: a
// report and a design. Their VERDICT values and the checks of them are the same.
func (k fileKind) reportsWork() bool { return k == kindReport || k == kindDesign }

// taskFile is a task file name read by the forms of the work folder.
type taskFile struct {
	kind   fileKind
	member string
	// round is the number of the round file of a brief, 0 for the first
	// brief, or the number n of a verdict file.
	round int
}

// The names of the templates that the file kinds follow. A report, a review, a
// verdict and a design file have the same word in their names.
const (
	templateTaskBrief = "task-brief"
	templateReport    = "report"
	templateReview    = "review"
	templateVerdict   = "verdict"
	templateDesign    = "design"
)

const (
	// TaskBriefName is the name of the file with the ask of the user.
	TaskBriefName = "task-brief.md"
	findingsName  = "findings.md"
	statusName    = "status.md"
	logName       = "log.md"
	// memberForm is the form of a member name (the team schema) without the
	// rule on the end of the name, which memberOK checks.
	memberForm = `[a-z][a-z0-9_-]{0,31}`
	numberForm = `[1-9]\d*`
	// scanWords are the words that start the name of a file that the default scan reads.
	scanWords = `brief|report|review|verdict|design`
)

var (
	roundBrief = regexp.MustCompile(`^brief-(` + memberForm + `?)-fix-(` + numberForm + `)\.md$`)
	firstBrief = regexp.MustCompile(`^brief-(` + memberForm + `)\.md$`)
	ofMember   = regexp.MustCompile(`^(report|review|design)-(` + memberForm + `)\.md$`)
	verdictRe  = regexp.MustCompile(`^verdict-(` + numberForm + `)-(` + memberForm + `)\.md$`)
	roundTail  = regexp.MustCompile(`-fix-\d+$`)
	numberRe   = regexp.MustCompile(`^` + numberForm + `$`)
	scanRe     = regexp.MustCompile(`^(` + scanWords + `).*\.md$`)
)

// groups returns the groups of the first match of re in s, or nil when s does
// not match.
func groups(re *regexp.Regexp, s string) []string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	return m[1:]
}

// named returns the named groups of the first match of re in s, or nil when s
// does not match. A group that is not named is not in the result.
func named(re *regexp.Regexp, s string) map[string]string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	out := map[string]string{}
	for i, name := range re.SubexpNames() {
		if name != "" {
			out[name] = m[i]
		}
	}
	return out
}

// HasRoundSuffix reports whether name ends as a round file does, in "-fix-" and
// digits. No member of a team has such a name, so each task file name has one
// owner. Safe for concurrent use.
func HasRoundSuffix(name string) bool {
	return roundTail.MatchString(name)
}

// leadFiles returns the kinds of the files at the top of a task folder, by name.
// The lead writes them.
func leadFiles() map[string]fileKind {
	return map[string]fileKind{
		TaskBriefName: kindTaskBrief, findingsName: kindFindings, statusName: kindStatus, logName: kindLog,
	}
}

// parseFileName reads name by the forms of the work folder: a name of leadFiles,
// brief-<member>.md, brief-<member>-fix-<n>.md, report-<member>.md,
// review-<member>.md, design-<member>.md and verdict-<n>-<member>.md. A number is from 1, with no
// leading zero, and fits an int.
func parseFileName(name string) (taskFile, bool) {
	if kind, ok := leadFiles()[name]; ok {
		return taskFile{kind: kind}, true
	}
	if g := groups(roundBrief, name); len(g) > 1 && !HasRoundSuffix(g[0]) {
		return numbered(taskFile{kind: kindBrief, member: g[0]}, g[1])
	}
	if g := groups(firstBrief, name); len(g) > 0 && !HasRoundSuffix(g[0]) {
		return taskFile{kind: kindBrief, member: g[0]}, true
	}
	if g := groups(ofMember, name); len(g) > 1 && !HasRoundSuffix(g[1]) {
		kind := kindReport
		switch g[0] {
		case templateReview:
			kind = kindReview
		case templateDesign:
			kind = kindDesign
		default: // a report
		}
		return taskFile{kind: kind, member: g[1]}, true
	}
	if g := groups(verdictRe, name); len(g) > 1 && !HasRoundSuffix(g[1]) {
		return numbered(taskFile{kind: kindVerdict, member: g[1]}, g[0])
	}
	return taskFile{}, false
}

// numbered sets the round of f to the number n. A number that does not fit an
// int is not a task file name.
func numbered(f taskFile, n string) (taskFile, bool) {
	v, err := strconv.Atoi(n)
	if err != nil {
		return taskFile{}, false
	}
	f.round = v
	return f, true
}

// isNumber reports whether s is a number that a task file name can hold: from
// 1, with no leading zero, and fits an int.
func isNumber(s string) bool {
	_, fits := numbered(taskFile{}, s)
	return fits && numberRe.MatchString(s)
}

// scansByDefault reports whether the default scan reads name: a name of leadFiles,
// or a name that starts with one of scanWords and ends in .md.
func scansByDefault(name string) bool {
	_, isLeadFile := leadFiles()[name]
	return isLeadFile || scanRe.MatchString(name)
}
