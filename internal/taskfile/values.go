// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// quotedHint ends the message of a problem that quoted output can cause.
const quotedHint = "; put quoted output in a fenced block"

// Names of the fields that the checks read.
const (
	fieldTemplate   = "TEMPLATE"
	fieldTaskID     = "TASK ID"
	fieldMember     = "MEMBER"
	fieldRound      = "ROUND"
	fieldBuildsOn   = "BUILDS ON"
	fieldDoneWhen   = "DONE WHEN"
	fieldDependents = "DEPENDENTS"
	fieldVerdict    = "VERDICT"
	fieldFindings   = "FINDINGS"
	fieldCommit     = "COMMIT"
	fieldOpen       = "OPEN"
	fieldChoices    = "DESIGN CHOICES"
	// fieldFileToWrite is the field of a brief that names the output file.
	fieldFileToWrite = "FILE TO WRITE"
	// fieldChangeKinds and fieldApproval are fields of a design.
	fieldChangeKinds = "CHANGE KINDS"
	fieldApproval    = "APPROVAL"
	// fieldVerdictNumber is a field of a verdict brief.
	fieldVerdictNumber = "VERDICT NUMBER"
	// fieldOpenFindings is a field of a brief and of status.md.
	fieldOpenFindings = "OPEN FINDINGS"
)

// Values that the checks compare.
const (
	firstBriefValue = "first brief"
	verdictRound    = "Verdict " // before the VERDICT NUMBER
	noBuildsOn      = "none"
	verdictDone     = "done"
	verdictBlocked  = "blocked"
	verdictNeeds    = "needs-decision"
	verdictNoMerge  = "no merge"
	verdictApprove  = "approve"
	verdictNits     = "approve-with-nits"
	verdictChanges  = "changes-requested"
	verdictMerge    = "merge"
	verdictFailed   = "failed"
)

var (
	findingsForm = regexp.MustCompile(`^P0 (?P<p0>\d+), P1 (?P<p1>\d+), P2 (?P<p2>\d+)$`)
	commitID     = regexp.MustCompile(`\b(?:[0-9a-f]{40}|[0-9a-f]{64})\b`)
	roundForm    = regexp.MustCompile(`^(?:Fix round|Review round|Verdict) (?P<n>[1-9]\d*)$`)
)

// verdictValues returns the values of VERDICT of the file kind k: nil for a kind
// that has none.
func verdictValues(k fileKind) []string {
	if k.reportsWork() {
		return []string{verdictDone, verdictBlocked, verdictNeeds, verdictFailed}
	}
	if k == kindReview {
		return []string{verdictApprove, verdictNits, verdictChanges, verdictBlocked}
	}
	if k == kindVerdict {
		return []string{verdictMerge, verdictNoMerge}
	}
	return nil
}

// outputTemplate returns the name of the template of an output file kind.
func outputTemplate(k fileKind) string {
	if k == kindReview {
		return templateReview
	}
	if k == kindVerdict {
		return templateVerdict
	}
	if k == kindDesign {
		return templateDesign
	}
	return templateReport
}

// counts are the P0, P1 and P2 numbers of FINDINGS.
type counts struct{ p0, p1, p2 int }

// parseFindings reads a FINDINGS value of the form "P0 <n>, P1 <n>, P2 <n>".
func parseFindings(v string) (counts, bool) {
	m := named(findingsForm, v)
	if m == nil {
		return counts{}, false
	}
	p0, err0 := strconv.Atoi(m["p0"])
	p1, err1 := strconv.Atoi(m["p1"])
	p2, err2 := strconv.Atoi(m["p2"])
	if err0 != nil || err1 != nil || err2 != nil {
		return counts{}, false
	}
	return counts{p0, p1, p2}, true
}

// serious reports whether the counts have a P0 or a P1 finding.
func (c counts) serious() bool { return c.p0 > 0 || c.p1 > 0 }

// fitProblem returns why verdict does not fit the counts c, or "". unchecked is
// the number of items of the section "## Not checked".
func fitProblem(verdict string, c counts, unchecked int) string {
	switch verdict {
	case verdictApprove:
		if c.serious() || c.p2 > 0 {
			return "approve needs P0, P1 and P2 all 0"
		}
	case verdictNits, verdictMerge:
		if c.serious() {
			return verdict + " needs P0 and P1 both 0"
		}
	case verdictChanges:
		if !c.serious() {
			return "changes-requested needs P0 plus P1 of at least 1"
		}
	case verdictNoMerge:
		if !c.serious() && unchecked == 0 {
			return "no merge needs P0 plus P1 of at least 1, or a section \"## Not checked\" with a list item"
		}
	default:
	}
	return ""
}

// sink collects the problems and the notes of one file.
type sink struct {
	file string
	res  *Result
}

// add records a problem of the file.
func (s *sink) add(kind ProblemKind, message string) {
	s.res.Problems = append(s.res.Problems, Problem{File: s.file, Kind: kind, Message: message})
}

// addf records a problem of the file, with a message that has a format.
func (s *sink) addf(kind ProblemKind, format string, args ...any) {
	s.add(kind, fmt.Sprintf(format, args...))
}

// notef records what the command did not check.
func (s *sink) notef(format string, args ...any) {
	s.res.Notes = append(s.res.Notes, Note{File: s.file, Message: fmt.Sprintf(format, args...)})
}

// newest returns the fields of the newest round of data, and the first heading
// line that is not a round when the file has no round.
func newest(data []byte) ([]Field, *heading) {
	sh := scan(data).shape()
	if len(sh.rounds) == 0 {
		return nil, sh.stray
	}
	return sh.rounds[len(sh.rounds)-1].fields, nil
}

// fieldValue returns the value of the first field with the name, if there is one.
func fieldValue(fields []Field, name string) (string, bool) {
	for _, f := range fields {
		if f.Name == name {
			return f.Value, true
		}
	}
	return "", false
}

// slot is a field of a template and its position.
type slot struct {
	field Field
	pos   int
}

// header compares the newest round of data with the fields of a template, adds
// the problems, and returns the values of the fields that are not empty and not
// the placeholder of the template, by name. A file with no header gets
// heading-before-header when it has a heading line other than the title, and
// missing-field for each field when it has none.
func (s *sink) header(data []byte, want []Field) map[string]string {
	got, stray := newest(data)
	if stray != nil {
		s.addf(HeadingBeforeHeader, "line %d: the heading %q comes before the first field line; "+
			"put the fields at the top of the file, after the title", stray.Line, stray.Text)
		return nil
	}
	slots := map[string]slot{}
	for i, w := range want {
		slots[w.Name] = slot{w, i}
	}
	usable, seen, furthest := map[string]string{}, map[string]bool{}, -1
	for _, f := range got {
		w, known := slots[f.Name]
		switch {
		case !known:
			s.addf(UnknownField, "has the field %s, which the template does not have: "+
				"a line that starts with %q is read as a field line%s", f.Name, f.Name+":", quotedHint)
		case seen[f.Name]:
			s.addf(FieldOrder, "has the field %s more than once", f.Name)
		case w.pos < furthest:
			s.addf(FieldOrder, "has the field %s out of the order of the template", f.Name)
			seen[f.Name] = true
		default:
			furthest, seen[f.Name] = w.pos, true
			s.value(f, w.field, usable)
		}
	}
	for _, w := range want {
		if !seen[w.Name] {
			s.addf(MissingField, "lacks the field %s%s", w.Name, cmp.Or(cutOff(data, got, w.Name), fieldForm(w.Name)))
		}
	}
	return usable
}

// fieldForm returns the end of a message that gives the form of the field name, or
// "". A report from before DESIGN CHOICES has a template that does not give it.
func fieldForm(name string) string {
	if name == fieldChoices {
		return choicesForm
	}
	return ""
}

// cutOff returns the hint for a missing field whose field line follows the
// heading line that ended the newest round, whose fields are got. It returns ""
// when there is no such line.
func cutOff(data []byte, got []Field, name string) string {
	if len(got) == 0 {
		return ""
	}
	all := scan(data)
	last := got[len(got)-1].Line
	i := slices.IndexFunc(all.headings, func(h heading) bool { return h.Line > last })
	if i < 0 {
		return ""
	}
	end := all.headings[i]
	for _, f := range all.fieldsBetween(end.Line, math.MaxInt) {
		if f.Name == name {
			return fmt.Sprintf(": line %d, %q, is read as a heading line, so the field at line %d "+
				"is not part of the header%s", end.Line, end.Text, f.Line, quotedHint)
		}
	}
	return ""
}

// value checks that the value of f is not empty and not the placeholder text of
// the template field w. A value that passes goes into usable.
func (s *sink) value(f, w Field, usable map[string]string) {
	switch {
	case f.Value == "":
		s.addf(EmptyField, "the field %s has no value%s", f.Name, fieldForm(f.Name))
	case f.Value == w.Value && strings.Contains(w.Value, "<"):
		s.addf(UnfilledField, "the field %s still has the text of the template%s", f.Name, fieldForm(f.Name))
	default:
		usable[f.Name] = f.Value
	}
}
