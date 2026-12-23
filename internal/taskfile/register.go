// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The columns of findings.md that the checks read, in lower case.
const (
	columnID       = "id"
	columnRank     = "rank"
	columnKind     = "kind"
	columnState    = "state"
	columnEvidence = "evidence"
	// columnStatus is the name of columnState in a register from before the template.
	columnStatus = "status"
)

// The states of a finding that the checks tell apart.
const (
	stateOpen     = "open"
	stateClaimed  = "fix claimed"
	stateVerified = "verified"
)

// maxRepeats is the number of rows of one kind from earlier rounds at which a fix
// round needs a generated test.
const maxRepeats = 2

// numberedAlone is the round of each ID of the form N<n>: such an ID names no
// round.
const numberedAlone = "N"

var (
	// findingID matches an ID of a finding, with the member name before it if it
	// has one, for example R1-1, reviewer-2:R1-1 or N3. A word with no digit is
	// not an ID.
	findingID = regexp.MustCompile(`(?:[\w-]+:)?[\w-]*\d[\w-]*`)
	aloneID   = regexp.MustCompile(`^N\d+$`)
	stateForm = regexp.MustCompile("(?i)^[*`]*(open|fix claimed|verified|deferred|waived)\\b")
	rankForm  = regexp.MustCompile("^[*`]*P[012][*`]*$")
	separator = regexp.MustCompile(`^[ \t]*\|[ \t:|-]*-[ \t:|-]*$`)
	// testLabel starts the text of OPEN FINDINGS that names the generated test for a
	// kind of finding, and testText matches what follows it: the IDs and the test.
	testLabel = regexp.MustCompile(`(?m)^Generated\s+test\s+for\s+`)
	testText  = regexp.MustCompile(`(?s)^(.+?):\s+(.+)$`)
)

// finding is a row of the register.
type finding struct {
	line  int
	ids   []string
	cells map[string]string // by the name of the column
	whole bool              // the row has as many cells as the header
}

// register is the tables of findings.md. The zero value is a folder with no
// register.
type register struct {
	columns  []string // of the first table; nil when the file has no table
	findings []finding
}

// hasKinds reports whether the register has the column Kind. A register from
// before the template has none.
func (r register) hasKinds() bool { return slices.Contains(r.columns, columnKind) }

// findingIDs returns the IDs of findings in text.
func findingIDs(text string) []string { return findingID.FindAllString(text, -1) }

// hasID reports whether ids has one of the IDs of the row.
func (f finding) hasID(ids []string) bool {
	return slices.ContainsFunc(f.ids, func(id string) bool { return slices.Contains(ids, id) })
}

// name returns the IDs of the row, for a message.
func (f finding) name() string { return strings.Join(f.ids, listSep) }

// state returns the word that the cell of the state starts with, or "" when it
// is not one of the states.
func (f finding) state() string {
	if g := groups(stateForm, f.cells[columnState]); g != nil {
		return strings.ToLower(g[0])
	}
	return ""
}

// unfinished reports whether the finding is open or fix claimed.
func (f finding) unfinished() bool { return f.state() == stateOpen || f.state() == stateClaimed }

// kind returns the kind of the finding. Case and blanks do not count.
func (f finding) kind() string {
	return strings.ToLower(strings.Join(strings.Fields(f.cells[columnKind]), " "))
}

// round returns the part of the first ID that names its round: R1 of
// reviewer:R1-2. The member does not count: the first reviews of two reviewers are
// one round.
func (f finding) round() string {
	if len(f.ids) == 0 {
		return ""
	}
	id := f.ids[0][strings.LastIndex(f.ids[0], ":")+1:]
	if aloneID.MatchString(id) {
		return numberedAlone
	}
	if i := strings.LastIndex(id, "-"); i > 0 {
		return id[:i]
	}
	return id
}

// tableCells splits a line of a table into its cells. A pipe that is written as
// \| is part of its cell.
func tableCells(line string) []string {
	const pipe, mark = "|", "\x00"
	line = strings.TrimSpace(strings.ReplaceAll(line, `\|`, mark))
	cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(line, pipe), pipe), pipe)
	for i, c := range cells {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(c, mark, pipe))
	}
	return cells
}

// registerColumns returns the names of the columns of a header line in lower
// case, or nil when the table is not a register: it has no ID or no state.
func registerColumns(header string) []string {
	columns := tableCells(strings.ToLower(header))
	if i := slices.Index(columns, columnStatus); i >= 0 && !slices.Contains(columns, columnState) {
		columns[i] = columnState
	}
	if !slices.Contains(columns, columnID) || !slices.Contains(columns, columnState) {
		return nil
	}
	return columns
}

// newFinding reads the row at a line number of a table with the columns.
func newFinding(line string, number int, columns []string) finding {
	cells := tableCells(line)
	f := finding{line: number, cells: map[string]string{}, whole: len(cells) == len(columns)}
	for i, c := range cells {
		if i < len(columns) {
			f.cells[columns[i]] = c
		}
	}
	f.ids = findingIDs(f.cells[columnID])
	return f
}

// parseRegister reads the rows of each table of data that has the columns ID and
// State. A table in a fenced block is text. A line that is not a row does not end a
// table, so that no row below a blank line is lost. Only the first line of a table is
// a header, so a row of dashes is a row, and a line with a pipe right below a row is a
// row too, as in Markdown.
func parseRegister(data []byte) register {
	var r register
	var columns []string // of the last header; nil when its table is not a register
	inFence, lines := false, Lines(data)
	inTable, header := false, -1 // the line before is one of a table; the line of the last header
	for i, line := range lines {
		if isFence(line) {
			inFence = !inFence
		}
		first := !inTable
		inTable = !inFence &&
			(strings.HasPrefix(strings.TrimSpace(line), "|") || inTable && strings.Contains(line, "|"))
		if !inTable {
			continue
		}
		switch {
		case first && i+1 < len(lines) && separator.MatchString(lines[i+1]):
			header, columns = i, registerColumns(line)
			if r.columns == nil {
				r.columns = columns
			}
		case columns != nil && i != header+1:
			r.findings = append(r.findings, newFinding(line, i+1, columns))
		default:
		}
	}
	return r
}

// register reads findings.md. A folder with no such file has the zero register.
func (f *folder) register() (register, error) {
	if !f.has(findingsName) {
		return register{}, nil
	}
	data, err := f.read(findingsName)
	if err != nil {
		return register{}, err
	}
	return parseRegister(data), nil
}

// registerFor is register for the check of another file, which gets the problem
// of a register that cannot be read. Such a register is the zero one.
func (f *folder) registerFor(s *sink) register {
	r, err := f.register()
	if err != nil {
		s.addf(FileName, "cannot read the register: %v", err)
	}
	return r
}

// checkRegister checks the form of findings.md. A message never has the text of a
// cell other than the ID: a member that may not read the file can run the check.
func checkRegister(s *sink, r register) {
	if r.columns == nil {
		s.add(RegisterForm, "has no table with the columns of the template findings")
		return
	}
	if !r.hasKinds() {
		s.notef("has no column Kind: a register from before the template, so its form and its kinds are not checked")
		return
	}
	for _, c := range []string{columnID, columnRank, columnKind, "finding", columnState, columnEvidence} {
		if !slices.Contains(r.columns, c) {
			s.addf(RegisterForm, "lacks the column %s", c)
		}
	}
	var seen []string
	for _, row := range r.findings {
		if !row.whole {
			s.addf(RegisterForm,
				`line %d: the row has another number of cells than the header: write \| for a | in a cell`, row.line)
			continue
		}
		checkFinding(s, row)
		if row.hasID(seen) {
			s.addf(RegisterForm, "line %d: an earlier row has one of its IDs", row.line)
		}
		seen = append(seen, row.ids...)
	}
}

// checkFinding checks the cells of a row. A missing column for the rank is a problem
// of the header.
func checkFinding(s *sink, row finding) {
	if len(row.ids) == 0 {
		s.addf(RegisterForm, "line %d: the column id has no ID", row.line)
	}
	if row.kind() == "" {
		s.addf(RegisterForm, "line %d: the column kind is empty", row.line)
	}
	if rank, ok := row.cells[columnRank]; ok && !rankForm.MatchString(rank) {
		s.addf(RegisterForm, "line %d: the rank is not P0, P1 or P2", row.line)
	}
	if row.state() == "" {
		s.addf(RegisterForm,
			"line %d: the state does not start with open, fix claimed, verified, deferred or waived", row.line)
	}
}

// testedIDs returns the IDs for which the OPEN FINDINGS value open names a
// generated test.
func testedIDs(open string) []string {
	var ids []string
	for _, item := range labeled(open, testLabel) {
		for _, part := range testLabel.Split(item.text, -1)[1:] {
			if m := groups(testText, part); len(m) > 1 && !namesNothing(m[1]) {
				ids = append(ids, findingIDs(m[0])...)
			}
		}
	}
	return ids
}

// checkRepeatedKinds checks the OPEN FINDINGS value open of a fix round. For each
// kind of the findings that it names, the last of these rows counts: when the
// register has maxRepeats or more rows of the kind from other rounds before that
// row, the value names the generated test.
func (f *folder) checkRepeatedKinds(s *sink, open string) {
	ids, tested := findingIDs(open), testedIDs(open)
	r := f.registerFor(s)
	last := map[string]int{}             // the last named row of each kind
	hasTest := map[string]bool{"": true} // no kind: a problem of the register, or an older one
	for i, row := range r.findings {
		if row.hasID(ids) {
			last[row.kind()] = i
		}
		if row.hasID(tested) {
			hasTest[row.kind()] = true
		}
	}
	for i, row := range r.findings {
		// A kind that no named row has gives 0: the first row has no earlier one.
		if last[row.kind()] != i || hasTest[row.kind()] {
			continue
		}
		var lines []string
		for _, earlier := range r.findings[:i] {
			if earlier.kind() == row.kind() && earlier.round() != row.round() {
				lines = append(lines, strconv.Itoa(earlier.line))
			}
		}
		if len(lines) >= maxRepeats {
			s.addf(RepeatedKind, "the kind of %s has %d rows from earlier rounds in %s (lines %s): add the line "+
				"\"Generated test for %[1]s: <the test or the check>\" to %[5]s",
				row.name(), len(lines), findingsName, strings.Join(lines, listSep), fieldOpenFindings)
		}
	}
}
