// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"os"
	"regexp"
	"slices"
)

// markdownName matches a word that can be the name of a task file.
var markdownName = regexp.MustCompile(`[\w-]+\.md\b`)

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
	return res, nil
}

// checkVerified checks that each finding of the register is ready for the landing.
func (f *folder) checkVerified(s *sink) {
	r, err := f.register()
	if err != nil {
		return // checkFile reports err
	}
	for _, row := range r.findings {
		named := markdownName.FindAllString(row.cells[columnEvidence], -1)
		switch {
		case row.unfinished():
			s.addf(NotVerified,
				"%s is %s: no landing before it is verified, deferred or waived", row.name(), row.state())
		case row.state() == stateVerified && r.hasKinds() && !slices.ContainsFunc(named, f.hasReview):
			s.addf(NotVerified,
				"%s is verified, but its evidence names no review or verdict file of the task folder", row.name())
		default:
		}
	}
}

// hasReview reports whether name is a review or a verdict file of the folder.
func (f *folder) hasReview(name string) bool {
	kind := f.parsed[name].kind
	return (kind == kindReview || kind == kindVerdict) && f.has(name)
}

// checkNoFindings checks that no round of a review or a verdict of the folder has a
// finding, because the folder has no findings.md.
func (f *folder) checkNoFindings(s *sink) {
	for _, name := range f.listing {
		if !f.hasReview(name) {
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
