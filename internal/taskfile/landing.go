// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"cmp"
	"os"
	"regexp"
	"slices"
	"strings"
)

var (
	// saysNone matches a value that starts with the word none.
	saysNone = regexp.MustCompile(`(?i)^(?:[-*][ \t]+)?none\b`)
	// entryDate matches the start of the heading of a log entry: a date, and a time
	// if the entry has one.
	entryDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(?: \d{2}:\d{2})?`)
	// proofFile matches the name of a review or a verdict file in a text.
	proofFile = regexp.MustCompile(
		`\b(?:review-` + memberForm + `|verdict-` + numberForm + `-` + memberForm + `)\.md\b`)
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
	r, _ := f.registerFor(s)
	ids := findingIDs(open)
	var lost []string
	for _, row := range r.findings {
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

// CheckLanding checks the findings of a task folder before the task lands. It
// checks findings.md as [Check] does, and each finding in it: none is open or fix
// claimed, and the evidence of a verified one names a review or a verdict file of
// the folder. It also checks status.md when the folder has one. With no
// findings.md, no review and no verdict of the folder has a finding in a round. It
// reads no other file. The rules are in section 5.1 of the team workflow design.
//
// It returns [ErrNoFiles] when the folder has no findings.md, no review and no
// verdict. The other errors are those of [Check]. Safe for concurrent use when
// templates is not changed.
func CheckLanding(path string, templates map[string][]byte) (*Result, error) {
	f, err := openFolder(path, templates, os.ReadDir)
	if err != nil {
		return nil, err
	}
	res := &Result{}
	s := &sink{file: findingsName, res: res}
	if _, there := f.entries[entryKey{topDir, findingsName}]; there || len(f.places(findingsName)) > 0 {
		res.Checked++
		f.checkFile(s)
		f.checkVerified(s)
	} else {
		f.checkNoFindings(s)
	}
	if res.Checked == 0 {
		return nil, ErrNoFiles
	}
	if f.has(statusName) {
		res.Checked++
		f.checkFile(&sink{file: statusName, res: res})
	}
	slices.SortStableFunc(res.Problems, func(a, b Problem) int { return cmp.Compare(a.File, b.File) })
	return res, nil
}

// checkVerified checks that each finding of the register is ready for the landing.
func (f *folder) checkVerified(s *sink) {
	r, err := f.register()
	if err != nil {
		return // checkFile reports err
	}
	for _, row := range r.findings {
		proofs := proofFile.FindAllString(row.cells[columnEvidence], -1)
		switch {
		case row.unfinished():
			s.addf(NotVerified,
				"%s is %s: no landing before it is verified, deferred or waived", row.name(), row.state())
		case row.state() == stateVerified && r.hasKinds() && !slices.ContainsFunc(proofs, f.has):
			s.addf(NotVerified,
				"%s is verified, but its evidence names no review or verdict file of the task folder", row.name())
		default:
		}
	}
}

// checkNoFindings checks that no round of a review or a verdict of the folder has a
// finding, because the folder has no findings.md.
func (f *folder) checkNoFindings(s *sink) {
	for _, name := range f.listing {
		if kind := f.parsed[name].kind; kind != kindReview && kind != kindVerdict || !f.has(name) {
			continue
		}
		s.res.Checked++
		data, err := f.read(name)
		if err != nil {
			s.addf(FileName, "cannot read %s: %v", name, err)
			continue
		}
		if slices.ContainsFunc(scan(data).shape().rounds, hasFindings) {
			s.addf(FileName, "does not exist, and %s has findings", name)
		}
	}
}

// hasFindings reports whether the FINDINGS of a round count a finding.
func hasFindings(u unit) bool {
	v, _ := fieldValue(u.fields, fieldFindings)
	c, _ := parseFindings(v)
	return c != counts{}
}
