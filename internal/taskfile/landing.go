// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"maps"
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
// findings.md, no field FINDINGS of a review or a verdict of the folder counts a
// finding. It reads no other file. The rules are in section 5.1 of the team workflow
// design.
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
	if f.holds(findingsName) {
		res.Checked++
		f.checkFile(s)
		f.checkVerified(s)
	} else {
		f.checkNoFindings(s)
	}
	if res.Checked == 0 {
		return nil, ErrNoFiles
	}
	if f.holds(statusName) {
		res.Checked++
		f.checkFile(&sink{file: statusName, res: res})
	}
	return res, nil
}

// holds reports whether the folder has a file of the lead, also one that is in a wrong
// folder or that is not a regular file. checkFile reports such a file.
func (f *folder) holds(name string) bool {
	_, there := f.entries[entryKey{topDir, name}]
	return there || len(f.places(name)) > 0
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

// checkNoFindings checks that no review and no verdict of the folder has a finding,
// because the folder has no findings.md.
func (f *folder) checkNoFindings(s *sink) {
	names := map[string]bool{} // also the links, and the files in a wrong folder
	for key := range f.entries {
		if tf, ok := parseFileName(key.name); ok && (tf.kind == kindReview || tf.kind == kindVerdict) {
			names[key.name] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		s.res.Checked++
		if !f.has(name) {
			f.checkFile(&sink{file: name, res: s.res})
			continue
		}
		data, err := f.read(name)
		if err != nil {
			s.addf(FileName, "cannot read %s: %v", name, err)
			continue
		}
		if line := unfenced(Lines(data)).openFence; line > 0 {
			s.addf(FileName, "does not exist, and the fenced block at line %d of %s does not end: "+
				"a round below it is not read", line, name)
		}
		checkCounts(s, name, ParseFields(data))
	}
}

// checkCounts checks that each FINDINGS of the fields of the file name counts no
// finding, also one in a section that is no round. A value in another form can hide a
// finding, so it is a problem too.
func checkCounts(s *sink, name string, fields []Field) {
	read, found := false, false
	for _, field := range fields {
		if field.Name != fieldFindings {
			continue
		}
		read = true
		c, ok := parseFindings(field.Value)
		if !ok {
			s.addf(FileName, "does not exist, and %s at line %d of %s is not in the form P0 <n>, P1 <n>, P2 <n>",
				fieldFindings, field.Line, name)
		}
		found = found || c != counts{}
	}
	if found {
		s.addf(FileName, "does not exist, and %s has findings", name)
	}
	if !read {
		s.notef("does not exist, and %s has no field %s: read its findings", name, fieldFindings)
	}
}
