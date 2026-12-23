// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"regexp"
	"strings"
)

var (
	// saysNone matches a value that starts with the word none.
	saysNone = regexp.MustCompile(`(?i)^(?:[-*][ \t]+)?none\b`)
	// entryDate matches the start of the heading of a log entry: a date, and a time
	// if the entry has one.
	entryDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(?: \d{2}:\d{2})?`)
)

// checkStatus checks OPEN FINDINGS of status.md: a value that starts with none
// names each finding that is open or fix claimed in the register. The other fields
// are not checked.
func (f *folder) checkStatus(s *sink, data []byte) {
	open, ok := firstValue(data, fieldOpenFindings)
	if !ok {
		s.addf(MissingField, "lacks the field %s", fieldOpenFindings)
		return
	}
	if !saysNone.MatchString(open) {
		return
	}
	ids := findingIDs(open)
	var lost []string
	for _, row := range f.registerFor(s).findings {
		if row.unfinished() && !row.hasID(ids) {
			lost = append(lost, strings.Join(row.ids, "/"))
		}
	}
	if len(lost) > 0 {
		s.addf(StaleStatus, "%s says none and does not name these findings, which are open or fix claimed in %s: %s",
			fieldOpenFindings, findingsName, strings.Join(lost, listSep))
	}
}

// checkLog checks that no entry of log.md is older than the one before it. An
// entry is a heading line of level 2 that starts with a date. Two entries of one
// day are compared only when both have a time.
func checkLog(s *sink, data []byte) {
	before, line := "", 0
	for _, h := range Headings(data) {
		date := entryDate.FindString(h.Text)
		if h.Level != roundLevel || date == "" {
			continue
		}
		if n := min(len(date), len(before)); date[:n] < before[:n] {
			s.addf(LogOrder,
				"line %d: the entry of %s comes after the entry of %s at line %d: add each entry at the end",
				h.Line, date, before, line)
		}
		before, line = date, h.Line
	}
}
