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

// badCellsText is the message for a row that is not as long as the header.
const badCellsText = `line %d: the row has another number of cells than the header: write \| for a | in a cell`

// numberedAlone is the round of each ID of the form N<n>: such an ID names no
// round.
const numberedAlone = "N"

var (
	// findingID matches an ID of a finding, with the member name before it if it
	// has one, for example R1-1, reviewer-2:R1-1 or N3. A word with no digit is
	// not an ID.
	findingID = regexp.MustCompile(`(?:[\w-]+:)?[\w-]*\d[\w-]*`)
	aloneID   = regexp.MustCompile(`^N\d+$`)
	// blockStart matches a heading or a list item: as in Markdown, it ends a table.
	blockStart = regexp.MustCompile(`^\s*(?:#+|[-*+]|\d+[.)])\s`)
	stateForm  = regexp.MustCompile("(?i)^[*`]*(open|fix claimed|verified|deferred|waived)\\b")
	rankForm   = regexp.MustCompile("^[*`]*P[012][*`]*$")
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
	cut   bool              // the row is not whole, and names a finding in any of its cells
}

// register is the tables of findings.md. The zero value is a folder with no
// register.
type register struct {
	tables   [][]string // the columns of each table with an ID and a state
	findings []finding
	loose    []int // the lines that name a finding and are no row
	fenced   []int // the lines in a closed fenced block that name a finding
}

// hasKinds reports whether the first table of the register has the column Kind. A
// register from before the template has none.
func (r *register) hasKinds() bool {
	return len(r.tables) > 0 && slices.Contains(r.tables[0], columnKind)
}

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
	f.cut = !f.whole && namesFinding(line)
	for i, c := range cells {
		if i < len(columns) {
			f.cells[columns[i]] = c
		}
	}
	f.ids = findingIDs(f.cells[columnID])
	return f
}

// hasPipe reports whether line can be a line of a table.
func hasPipe(line string) bool { return strings.Contains(line, "|") }

// isSeparator reports whether line can be the line below a header: it has a dash and
// a pipe, and nothing else but colons and blanks.
func isSeparator(line string) bool {
	return hasPipe(line) && strings.Contains(line, "-") && strings.Trim(line, " \t:|-") == ""
}

// namesFinding reports whether a line has a cell with an ID and another cell that
// starts with a state, as a row of a register has.
func namesFinding(line string) bool {
	hasID, hasState := false, false
	for _, c := range tableCells(line) {
		id, state := findingID.MatchString(c), stateForm.MatchString(c)
		if id && hasState || state && hasID {
			return true
		}
		hasID, hasState = hasID || id, hasState || state
	}
	return false
}

// startsTable reports whether the first of lines is the header of a table.
func startsTable(lines []string) bool {
	return len(lines) > 1 && isSeparator(lines[1]) && hasPipe(lines[0]) && !isSeparator(lines[0])
}

// endsTable reports whether line is outside the table above it.
func endsTable(line string) bool { return !hasPipe(line) || blockStart.MatchString(line) }

// fencedFindings returns the numbers of the lines in a closed fenced block that name a
// finding. text is what unfenced gives for lines.
func fencedFindings(lines []string, text plainText) []int {
	if text.openFence > 0 {
		lines = lines[:text.openFence-1]
	}
	var out []int
	for i, line := range lines {
		if text.lines[i] == "" && namesFinding(line) {
			out = append(out, i+1)
		}
	}
	return out
}

// parseRegister reads the rows of each table of data that has the columns ID and
// State. A line with a pipe above a separator starts a table, and each further line with
// a pipe is a row of it, also a row of dashes, up to a heading or a list item. Below a
// register and a blank line, a line that starts with a pipe or names a finding is a row
// too. No line that names a finding is lost: outside a closed fenced block, it is a row
// or a loose line, whatever table it is in.
func parseRegister(data []byte) *register {
	all := Lines(data)
	text := unfenced(all)
	r := &register{fenced: fencedFindings(all, text)}
	var columns []string            // of the last header; nil when its table is not a register
	inTable, separator := false, -1 // separator is the index of the line below the last header
	for i, line := range text.lines {
		if i == separator {
			continue // it has only dashes
		}
		if endsTable(line) {
			inTable = false
		}
		switch {
		case !inTable && startsTable(text.lines[i:]):
			inTable, separator, columns = true, i+1, registerColumns(line)
			if columns != nil {
				r.tables = append(r.tables, columns)
			}
			r.addLoose(line, i+1)
		case columns != nil && (inTable || strings.HasPrefix(strings.TrimSpace(line), "|") || namesFinding(line)):
			r.findings = append(r.findings, newFinding(line, i+1, columns))
		default:
			r.addLoose(line, i+1)
		}
	}
	return r
}

// addLoose records the number of a line that is no row of a register, if it names a
// finding.
func (r *register) addLoose(line string, number int) {
	if namesFinding(line) {
		r.loose = append(r.loose, number)
	}
}

// register reads findings.md. A folder with no such file has the zero register.
func (f *folder) register() (*register, error) {
	if !f.has(findingsName) {
		return &register{}, nil
	}
	data, err := f.read(findingsName)
	if err != nil {
		return nil, err
	}
	return parseRegister(data), nil
}

// registerFor is register for the check of another file, which gets the problem
// of a register that cannot be read, and a note for one that has another problem.
// A register that cannot be read is the zero one.
func (f *folder) registerFor(s *sink) *register {
	r, err := f.register()
	if err != nil {
		s.addf(FileName, "cannot read the register: %v", err)
		return &register{}
	}
	if !f.holds(findingsName) {
		return r
	}
	own := &Result{}
	f.checkFile(&sink{file: findingsName, res: own})
	if len(own.Problems) > 0 {
		s.notef("%s has a problem, so this check can miss a finding: check %[1]s too", findingsName)
	}
	return r
}

// checkRegister checks the form of findings.md. A message never has the text of a
// cell other than the ID: a member that may not read the file can run the check.
func checkRegister(s *sink, r *register) {
	for _, line := range r.loose {
		s.addf(RegisterForm, "line %d: has the ID and the state of a finding, and is no row of the register: "+
			"write it below the rows, with no line of dashes below it, or move its table to another file", line)
	}
	for _, line := range r.fenced {
		s.notef("line %d: has the ID and the state of a finding, and is in a fenced block, so it is not read: "+
			"if the finding has no row, write it below the rows", line)
	}
	if len(r.tables) == 0 {
		s.add(RegisterForm, "has no table with the columns of the template findings")
		return
	}
	if !r.hasKinds() {
		s.notef("has no column Kind: a register from before the template, so its form and its kinds are not checked")
		for _, row := range r.findings {
			if row.cut {
				s.addf(RegisterForm, badCellsText, row.line)
			}
		}
		return
	}
	for _, columns := range r.tables {
		for _, c := range []string{columnRank, columnKind, "finding", columnEvidence} {
			if !slices.Contains(columns, c) {
				s.addf(RegisterForm, "a table lacks the column %s", c)
			}
		}
	}
	var seen []string
	for _, row := range r.findings {
		if !row.whole {
			s.addf(RegisterForm, badCellsText, row.line)
			continue
		}
		checkFinding(s, row)
		if i := slices.IndexFunc(row.ids, func(id string) bool { return slices.Contains(seen, id) }); i >= 0 {
			s.addf(RegisterForm, "line %d: an earlier row has its ID %s", row.line, row.ids[i])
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
