// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/testutil"
)

// Names and values of the three files of the lead that the tests use more than
// once.
const (
	fileFindings = "findings.md"
	fileStatus   = "status.md"
	kindLimit    = "limit not tested"
	idThree      = "R3-1"
	statusNone   = "OPEN FINDINGS: none\n"
	stateOpen    = "open"
	stateClaimed = "fix claimed"
	stateDone    = "verified"
	noTable      = "has no table with the columns of the template findings"
	// registerHead is the start of a register: its rows start at line 5.
	registerHead = "# Findings\n\n" + headerRow + separatorRow
	separatorRow = "|---|---|---|---|---|---|\n"
	headerRow    = "| ID | Rank | Kind | Finding | State | Evidence |\n"
	// olderHead is the start of a register from before the template.
	olderHead = "# Findings\n\n| ID | Source | Rank | Finding | Status | Closed by |\n|---|---|---|---|---|---|\n"
	noteOlder = "findings.md: note: has no column Kind: a register from before the template, " +
		"so its form and its kinds are not checked"
)

// badCells is the message for a row that is not as long as the header.
func badCells(line int) string {
	return "line " + strconv.Itoa(line) + ": the row has another number of cells than the header: " +
		`write \| for a | in a cell`
}

// badState is the message for a row whose state is not one of the five.
func badState(line int) string {
	return "line " + strconv.Itoa(line) +
		": the state does not start with open, fix claimed, verified, deferred or waived"
}

// dashRow is a row whose cells are all dashes, as the line below a header.
const dashRow = "| - | - | - | - | - | - |\n"

// dashProblems returns the lines of the check for dashRow at the line n.
func dashProblems(n int) []string {
	at := "line " + strconv.Itoa(n) + ": "
	return slices.Concat(formProblem(at+"the column id has no ID"), formProblem(at+"the rank is not P0, P1 or P2"),
		formProblem(badState(n)))
}

// row is a row of a register in the columns of registerHead, with rank P1.
func row(id, kind, state, evidence string) string {
	return "| " + id + " | P1 | " + kind + " | text | " + state + " | " + evidence + " |\n"
}

// openRows returns one open row of the kind kindLimit for each ID.
func openRows(ids ...string) string {
	rows := make([]string, len(ids))
	for i, id := range ids {
		rows[i] = row(id, kindLimit, stateOpen, "report")
	}
	return strings.Join(rows, "")
}

// noteLines returns the whole line of each note of r.
func noteLines(r *taskfile.Result) []string {
	out := make([]string, len(r.Notes))
	for i, n := range r.Notes {
		out[i] = n.String()
	}
	return out
}

// wantNotes checks the whole line of each note of r.
func wantNotes(t *testing.T, r *taskfile.Result, want ...string) {
	t.Helper()
	if got := noteLines(r); !slices.Equal(got, want) {
		t.Errorf("notes %q, want %q", got, want)
	}
}

// lineCase is a file, or a value of a field, and the lines that the check prints.
type lineCase struct {
	name, text string
	want       []string
}

// wantLines fails t unless the problems of r are exactly the lines want.
func wantLines(t *testing.T, r *taskfile.Result, want []string) {
	t.Helper()
	if got := lines(r); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("problems\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// formProblem is the line of the check for a register that is not in its form.
func formProblem(message string) []string { return []string{"findings.md: register-form: " + message} }

// noKind is the line of the check for a row with no kind.
func noKind(line int) []string {
	return formProblem("line " + strconv.Itoa(line) + ": the column kind is empty")
}

// separatorCases are the cases of TestCheckRegister for the line below a header.
func separatorCases() []lineCase {
	good := row("R1-1", kindLimit, stateOpen, "")
	return []lineCase{
		{
			"a separator with an indent, blanks, tabs and colons",
			headerRow + " \t| \t:---|---|---|---|---|---: \t|\n" + good, nil,
		},
		{"a separator with an empty first cell", headerRow + "| |---|---|---|---|---|\n" + good, nil},
		{"another table with one column and one dash", registerHead + good + "\n| Task |\n|-\n| later |\n", nil},
		{"a line of dashes below a row", registerHead + row("R1-1", "", stateOpen, "x") + "---\n", noKind(5)},
		{"a row of dashes", registerHead + dashRow + good, dashProblems(5)},
		{
			"a row with no pipe at its start",
			registerHead + good + strings.TrimPrefix(row("R1-2", "", stateOpen, "x"), "| "), noKind(6),
		},
		{
			"a header with an empty row below it", headerRow + "| | | | | | |\n" + good,
			append(formProblem(noTable), formProblem(loose(3))...),
		},
	}
}

// loose is the message for a line that names a finding and is no row.
func loose(line int) string {
	return "line " + strconv.Itoa(line) + ": has the ID and the state of a finding, and is no row of the register: " +
		"write it below the rows, with no line of dashes below it, or move its table to another file"
}

// fencedNote is the note for a line in a fenced block that names a finding.
func fencedNote(line int) string {
	return "findings.md: note: line " + strconv.Itoa(line) + ": has the ID and the state of a finding, and is in a " +
		"fenced block, so it is not read: if the finding has no row, write it below the rows"
}

// noEnd is the end of the message for a fenced block with no end.
const noEnd = ": the fenced block does not end, so no row, field or heading below it is read: write its end"

// looseCases are the cases of TestCheckRegister for the lines outside the table.
func looseCases() []lineCase {
	good := row("R1-1", kindLimit, stateOpen, "")
	bad := row("R1-2", "", stateOpen, "x") // it has no kind, so the check names its line when it reads it
	other := good + "\n| ID | Task |\n|---|---|\n| R1-1 | open |\n"
	return []lineCase{
		{
			"a row above a line of dashes, below a blank line",
			registerHead + good + "\n" + bad + dashRow, formProblem(loose(7)),
		},
		{"another table whose row has an ID and a state", registerHead + other, formProblem(loose(9))},
		{
			"a row below another table and a blank line", registerHead + other + "\n" + bad,
			append(formProblem(loose(9)), formProblem(loose(11))...),
		},
		{"a register below another table and a heading with a pipe", registerHead + good +
			"\n| Task | Who |\n|---|---|\n## Round 2 | reviewer\n" + headerRow + separatorRow + bad, noKind(12)},
		{"a row below a text with a pipe and a line of dashes", registerHead + good +
			"\nA text with a | in it.\n" + separatorRow + bad, formProblem(loose(9))},
		{"a heading with a pipe right below a row", registerHead + good + "## Notes | round 2\n\nA text.\n", nil},
		{"a list item with a pipe right below a row", registerHead + good + "  - Run `a | b`.\n", nil},
		{"a list item with a star right below a row", registerHead + good + "* Run `a | b`.\n", nil},
		{"a list item with a plus right below a row", registerHead + good + "+ Run `a | b`.\n", nil},
		{"a numbered item right below a row", registerHead + good + "12. Run `a | b`.\n", nil},
		{"a numbered item with a parenthesis right below a row", registerHead + good + "1) Run `a | b`.\n", nil},
		{
			"a text with a pipe below a row that is below a blank line",
			registerHead + good + "\n" + row("R1-2", "k", stateDone, "x") + "A text with a | in it.\n", nil,
		},
		{
			"a text with a dash in it right below a row", registerHead + good + "A text - with a | b.\n",
			formProblem(badCells(6)),
		},
		{
			"a word with a mark and no blank right below a row", registerHead + good + "#a -b | c\n",
			formProblem(badCells(6)),
		},
		{"a separator that starts like a list item", "ID | Rank | Kind | Finding | State | Evidence\n" +
			"- | - | - | - | - | -\n" + strings.TrimPrefix(bad, "| "), formProblem("line 3: the column kind is empty")},
		{"a row above the register", bad + "\n" + registerHead + good, formProblem(loose(1))},
		{
			"a row with no pipe at its start, below a blank line",
			registerHead + good + "\n" + strings.TrimPrefix(bad, "| "), noKind(7),
		},
		{
			"a register with no pipe at the start of its lines",
			"ID | Rank | Kind | Finding | State | Evidence\n---|---|---|---|---|---\n" + strings.TrimPrefix(bad, "| "),
			formProblem("line 3: the column kind is empty"),
		},
		{"another table with no pipe at the start of its lines", registerHead + good +
			"\nTask | Who\n---|---\nR1-9 | open\n", formProblem(loose(9))},
		{"a text right above the header", "A | b\n" + headerRow + separatorRow + good, nil},
		{"a row above a line of dashes with no pipe", registerHead + good + "\n" + bad + "---\n", noKind(7)},
		{
			"the state before the ID, above the register",
			"| open | R1-2 |\n\n" + registerHead + good, formProblem(loose(1)),
		},
		{"a register that ends with the line below its header", strings.TrimSpace(registerHead), nil},
		{
			"a text with a pipe right below a row", registerHead + good + "A text with a | in it.\n",
			formProblem(badCells(6)),
		},
		{
			"a row with an indent and no state, below a blank line",
			registerHead + good + "\n  " + row("R1-2", "k", "closed", "x"),
			formProblem(badState(7)),
		},
		{"a text with a pipe and an ID", registerHead + good + "\nR1-1 is a | b\n", nil},
		{"a text with a pipe and a state", registerHead + good + "\nA text | open\n", nil},
		{"a text with an ID and a state in one cell", registerHead + good + "\nOpen: R1-1 | a text\n", nil},
		{
			"two rows of dashes below a blank line", registerHead + good + "\n" + dashRow + dashRow,
			slices.Concat(dashProblems(7), dashProblems(8)),
		},
		{"a fence with no end", registerHead + good + "```\n" + bad, formProblem("line 6" + noEnd)},
		{
			"a fenced block with no end after one with an end", registerHead + good + "```\n```\n\n~~~\n" + bad,
			formProblem("line 9" + noEnd),
		},
	}
}

// cellCases are the cases of TestCheckRegister for the ID, the rank and the state.
func cellCases() []lineCase {
	const badRank = "line 5: the rank is not P0, P1 or P2"
	ranked := func(id, rank string) string {
		return strings.Replace(row(id, kindLimit, stateOpen, ""), "| P1 |", "| "+rank+" |", 1)
	}
	return []lineCase{
		{"an ID that is a number", registerHead + openRows("7"), nil},
		{"IDs that end with a letter", registerHead + openRows("R1-a", "R1-b"), nil},
		{"a state in backticks", registerHead + row("R1-1", "k", "`open`", "x"), nil},
		{"each rank, also in bold and in backticks", registerHead + ranked("R1-1", "P0") + ranked("R1-2", "**P1**") +
			ranked("R1-3", "`P2`"), nil},
		{"a rank that is unknown", registerHead + ranked("R1-1", "high"), formProblem(badRank)},
		{"a rank with another number", registerHead + ranked("R1-1", "P3"), formProblem(badRank)},
		{"a rank after another word", registerHead + ranked("R1-1", "not P1"), formProblem(badRank)},
		{"a rank before another word", registerHead + ranked("R1-1", "P1 or P2"), formProblem(badRank)},
		{"a state after another word", registerHead + row("R1-1", "k", "not open", "x"), formProblem(badState(5))},
		{"a state that is unknown", registerHead + row("R1-1", "k", "closed", "x"), formProblem(badState(5))},
		{"a word that starts like a state", registerHead + row("R1-1", "k", "opened", "x"), formProblem(badState(5))},
	}
}

// TestCheckRegister checks the form of findings.md: each message, and each
// form that passes.
func TestCheckRegister(t *testing.T) {
	t.Parallel()
	good := row("R1-1", kindLimit, stateOpen, "")
	cases := []lineCase{
		{"no row", registerHead, nil},
		{"an empty evidence cell", registerHead + good, nil},
		{"each state, with text after it", registerHead + good + row("R1-2", "k", "fix claimed (abc)", "x") +
			row("R1-3", "k", "**verified**: yes", "x") + row("R1-4", "k", "Deferred: next task", "x") +
			row("R1-5", "k", "waived (user, 2030-01-01)", "x"), nil},
		{
			"each form of an ID",
			registerHead + openRows("R1-1", "reviewer-2:R1-1", "V1-1", "N1", "N2, R2-1", "`R2-2`"), nil,
		},
		{"two IDs with a word between them", registerHead + openRows("R1-1 and V1-1", "R1-2 and V1-2"), nil},
		{
			"the columns in another order, and one more",
			"| State | More | Evidence | Finding | Kind | Rank | ID |\n|---|:-:|---|---|---|---|---|\n" +
				"| open | m | e | f | k | P2 | R1-1 |\n", nil,
		},
		{"an escaped pipe and CRLF", strings.ReplaceAll(registerHead+
			row("R1-1", `a \| b`, stateOpen, "x"), "\n", "\r\n"), nil},
		{"a row below a blank line", registerHead + good + "\n" + row("R1-2", "", stateOpen, "x"), noKind(7)},
		{"a row with a blank before it", registerHead + good + "  " + row("R1-2", "", stateOpen, "x"), noKind(6)},
		{"an empty file", "", formProblem(noTable)},
		{"a header on the last line", strings.TrimSpace(headerRow), formProblem(noTable)},
		{"a column Status next to the State", "| State | ID | Rank | Kind | Finding | Evidence | Status |\n" +
			"|---|---|---|---|---|---|---|\n| open | R1-1 | P1 | k | f | x | closed |\n", nil},
		{"no column for the rank", "| ID | Kind | Finding | State | Evidence |\n|---|---|---|---|---|\n" +
			"| R1-1 | k | f | open | x |\n", formProblem("a table lacks the column rank")},
		{
			"a second table with no column for the rank", registerHead + good +
				"\n| ID | Kind | Finding | State | Evidence |\n|---|---|---|---|---|\n| R1-2 | k | f | open | x |\n",
			formProblem("a table lacks the column rank"),
		},
		{
			"a first table with no column for the rank", "| ID | Kind | Finding | State | Evidence |\n" +
				"|---|---|---|---|---|\n| R1-2 | k | f | open | x |\n\n" + registerHead + good,
			formProblem("a table lacks the column rank"),
		},
		{
			"a second table with no column for the kind", registerHead + good +
				"\n| ID | Rank | Finding | State | Evidence |\n|---|---|---|---|---|\n",
			formProblem("a table lacks the column kind"),
		},
		{"a header with no line below it", headerRow + good, append(formProblem(noTable), formProblem(loose(2))...)},
		{"a pipe in a cell", registerHead + row("R1-1", "a | b", stateOpen, "x"), formProblem(badCells(5))},
		{"a row that a line break cuts", registerHead + "| R1-1 | P1 | k |\n", formProblem(badCells(5))},
		{"no ID", registerHead + openRows("-"), formProblem("line 5: the column id has no ID")},
		{"no kind", registerHead + row("R1-1", "", stateOpen, "x"), noKind(5)},
		{
			"an ID in two rows", registerHead + openRows("R1-1", "V1-1, R1-1"),
			formProblem("line 6: an earlier row has its ID R1-1"),
		},
		{
			"a rank in the cells of two IDs", registerHead + openRows("R1-1 (P1)", "R1-2 (P1)"),
			formProblem("line 6: an earlier row has its ID P1"),
		},
	}
	compared := testutil.CountCases(t, 72)
	for _, c := range slices.Concat(cases, separatorCases(), cellCases(), looseCases()) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, files{fileFindings: c.text})
			wantLines(t, r, c.want)
			if r.Checked != 1 || len(r.Notes) != 0 {
				t.Errorf("checked %d, notes %v; want 1 and none", r.Checked, r.Notes)
			}
		})
	}
}

// TestOlderRegisterLosesNoRow checks that a register with no column Kind has a
// problem for each line that names a finding and is not read.
func TestOlderRegisterLosesNoRow(t *testing.T) {
	t.Parallel()
	const open = "| R1-2 | r | P1 | t | open | x |\n"
	cases := []lineCase{
		{"a good row and a state of its own", olderHead + open + "| R1-3 | r | P1 | Open it | closed | x |\n", nil},
		{"a row that is cut", olderHead + "| R1-2 | r | a | b | open | x | y |\n", formProblem(badCells(5))},
		{"a short row that names no finding", olderHead + "| a text |\n", nil},
		{"a line in no table", open + "\n" + olderHead, formProblem(loose(1))},
		{"a row of another table", olderHead + "\n| Task | Who |\n|---|---|\n" + open, formProblem(loose(8))},
		{"a fence with no end, older", olderHead + "```\n" + open, formProblem("line 5" + noEnd)},
	}
	compared := testutil.CountCases(t, 6)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, files{fileFindings: c.text})
			wantLines(t, r, c.want)
			wantNotes(t, r, noteOlder)
		})
	}
}

// TestFencedFindingNote checks that a line in a closed fenced block that names a finding
// gives a note and no problem, because a register can quote an old row.
func TestFencedFindingNote(t *testing.T) {
	t.Parallel()
	good := row("R1-1", kindLimit, stateDone, fileReviewRev)
	quoted := "\n```text\nA text with a | in it.\n" + openRows("R1-2") + "```\n"
	cases := []struct {
		name, text string
		problems   []string
		notes      []string
	}{
		{"a row", registerHead + good + quoted, nil, []string{fencedNote(9)}},
		{"two blocks", registerHead + good + quoted + quoted, nil, []string{fencedNote(9), fencedNote(14)}},
		{"no register", quoted, formProblem(noTable), []string{fencedNote(4)}},
		{"a register with no column Kind", olderHead + quoted, nil, []string{fencedNote(8), noteOlder}},
		{
			"a row below a block with no end", registerHead + good + quoted + "``` R1-4 | open\n" + openRows("R1-3"),
			formProblem("line 11" + noEnd),
			[]string{fencedNote(9)},
		},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := run(t, files{fileFindings: c.text})
			wantLines(t, r, c.problems)
			wantNotes(t, r, c.notes...)
		})
	}
}

// TestBrokenRegisterNote checks that the checks of status.md and of a fix round say
// that findings.md has a problem, and do not refuse the file for it.
func TestBrokenRegisterNote(t *testing.T) {
	t.Parallel()
	const note = ": note: findings.md has a problem, so this check can miss a finding: check findings.md too"
	fix := round(t, 1, fileBriefDev).with(t, fOpenFinding, idThree).text("Brief")
	in := goodFolder(t).with(fileStatus, statusNone).with(fileRoundOneDev, fix)
	good := registerHead + row("R1-1", "k", "verified", "x")
	const misplaced = "outputs/" + fileFindings
	folders := []struct {
		name   string
		in     files
		broken bool
	}{
		{"no register", in, false},
		{"a good register", in.with(fileFindings, good), false},
		{"a fence with no end", in.with(fileFindings, good+"```\n"+openRows("R1-2", idThree)), true},
		{"an unknown state", in.with(fileFindings, registerHead+row("R1-1", "k", "closed", "x")), true},
		{"a register in a wrong folder", in.with(misplaced, registerHead+openRows(idThree)), true},
	}
	compared := testutil.CountCases(t, 10)
	for _, c := range folders {
		for _, name := range []string{fileStatus, fileRoundOneDev} {
			t.Run(c.name+", "+name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				r := run(t, c.in, name)
				wantLines(t, r, nil)
				if c.broken {
					wantNotes(t, r, name+note)
				} else {
					wantNotes(t, r)
				}
			})
		}
	}
}

// TestOpenFenceNote checks that each other task file gets a note for a fenced block that
// does not end: a round below it is not read.
func TestOpenFenceNote(t *testing.T) {
	t.Parallel()
	in := goodFolder(t).with(fileStatus, "# Status\n\nOPEN FINDINGS: R1-1\n")
	names := []string{fileTaskBrief, fileBriefDev, fileReportDev, fileReviewRev, fileVerdictAdv, fileStatus}
	compared := testutil.CountCases(t, 6)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			closed := in[name] + "\n## Body\n\n```\ntext\n```\n"
			wantNotes(t, run(t, in.with(name, closed), name))
			r := run(t, in.with(name, closed+"```\n## Round 2\n\nVERDICT: x\n"), name)
			wantLines(t, r, nil)
			wantNotes(t, r, name+": note: line "+strconv.Itoa(strings.Count(closed, "\n")+1)+noEnd)
		})
	}
}

// TestFindingsTemplateColumns checks that the template findings has the columns
// that the check asks for: it passes as it is, and it fails without each one.
func TestFindingsTemplateColumns(t *testing.T) {
	t.Parallel()
	text := template(t, tFindings)
	for _, s := range []string{
		"Write one row for each finding, on one line, and write `\\|` for a `|` in a cell.",
		`"Findings register" in the prompt of the lead has the rules for each column.`,
	} {
		if !strings.Contains(text, s) {
			t.Errorf("the template lacks %q", s)
		}
	}
	r := run(t, files{fileFindings: text})
	wantLines(t, r, nil)
	if len(r.Notes) != 0 {
		t.Errorf("notes %v, want none", r.Notes)
	}
	cases := map[string]string{
		"ID": noTable, "State": noTable, "Rank": "a table lacks the column rank",
		"Finding": "a table lacks the column finding", "Evidence": "a table lacks the column evidence", "Kind": "",
	}
	compared := testutil.CountCases(t, 6)
	for column, message := range cases {
		t.Run(column, func(t *testing.T) {
			t.Parallel()
			defer compared()
			cell := "| " + column + " "
			if strings.Count(text, cell) != 1 {
				t.Fatalf("the template has %q %d times, want 1", cell, strings.Count(text, cell))
			}
			r := run(t, files{fileFindings: strings.Replace(text, cell, "| Other ", 1)})
			if message == "" { // a register with no Kind is an older one
				wantLines(t, r, nil)
				wantNotes(t, r, noteOlder)
				return
			}
			wantLines(t, r, formProblem(message))
		})
	}
}

// repeatedLine is the line of the check for a kind that comes back.
func repeatedLine(ids, count, at string) string {
	return "brief-developer-fix-1.md: repeated-kind: the kind of " + ids + " has " + count +
		" rows from earlier rounds in findings.md (lines " + at + "): add the line \"Generated test for " + ids +
		": <the test or the check>\" to OPEN FINDINGS"
}

// repeatedCase is a register and the OPEN FINDINGS of a fix round file.
type repeatedCase struct {
	name, register, open string
	want                 []string
}

// threeRounds returns a register with one kind in three rounds.
func threeRounds() string { return registerHead + openRows("R1-1", "R2-1", idThree) }

// thirdRound is the line of the check for the last finding of threeRounds.
func thirdRound() []string { return []string{repeatedLine(idThree, "2", "5, 6")} }

// testLine starts the line for the test after the IDs of OPEN FINDINGS.
const testLine = "\n- Generated test for "

// testLineCases are the cases of TestCheckRepeatedKind for the line that names the
// generated test.
func testLineCases() []repeatedCase {
	three, third := threeRounds(), thirdRound()
	return []repeatedCase{
		{"the line for the test", three, idThree + testLine + "R3-1: TestLimits", nil},
		{
			"the line for the test of an ID with a member name",
			registerHead + openRows("reviewer:R1-1", "reviewer:R2-1", "reviewer:R3-1"),
			"reviewer:R3-1" + testLine + "reviewer:R3-1: TestLimits", nil,
		},
		{"the line with the word none", three, idThree + testLine + "R3-1: none", third},
		{"the line with no test", three, idThree + testLine + "R3-1:", third},
		{"the test on the next line", three, idThree + testLine + "R3-1:\n  TestLimits", nil},
		{"a test of two lines", three, idThree + testLine + "R3-1: TestLimits\n  and TestRounds", nil},
		{"the label in a sentence", three, idThree + "\n- No Generated test for R3-1: TestLimits", third},
		{"the test in a nested item", three, idThree + testLine + "R3-1:\n  - TestLimits", nil},
		{"a line break in the label", three, idThree + "\n- Generated test\n  for R3-1: TestLimits", nil},
		{"the line with no test before another item", three, idThree + testLine + "R3-1:\n- R2-1", third},
		{"the line with no test before a paragraph", three, idThree + testLine + "R3-1:\n\nFix each one.", third},
		{"the word none on the next line", three, idThree + testLine + "R3-1:\n  none\n  because", third},
		{"the word none with a reason", three, idThree + testLine + "R3-1: none, no test fits", third},
		{
			"two lines with no list mark", three,
			idThree + "\nGenerated test for R1-9:\nGenerated test for R3-1: TestLimits", nil,
		},
		{"the line for another finding", three, idThree + testLine + "R1-9: covers R3-1", third},
	}
}

// repeatedCases are the other cases of TestCheckRepeatedKind: each form of an ID,
// the rounds and the states.
func repeatedCases() []repeatedCase {
	three, third := threeRounds(), thirdRound()
	mixed := registerHead + row("R1-1", "Limit  not tested", "deferred: later", "x") +
		strings.Replace(row("R2-1", kindLimit, "waived", "x"), "P1", "P2", 1) + openRows(idThree)
	return []repeatedCase{
		{"the third round", three, idThree, third},
		{"the second round", three, "R2-1", nil},
		{"the fourth round", three + openRows("R4-1"), "R4-1", []string{repeatedLine("R4-1", "3", "5, 6, 7")}},
		{"two named rows: the last one counts", three, "R1-1, R3-1", third},
		{"each state and each rank counts, and case and blanks do not", mixed, idThree, third},
		{"another kind", registerHead + openRows("R1-1", "R2-1") + row(idThree, "other", stateOpen, "x"), idThree, nil},
		{
			"two kinds, one with its test", three +
				row("R1-2", "b", stateOpen, "x") + row("R2-2", "b", stateOpen, "x") + row("R3-2", "b", stateOpen, "x"),
			"R3-1, R3-2" + testLine + "R3-1: TestLimits",
			[]string{repeatedLine("R3-2", "2", "8, 9")},
		},
		{"three rows of one review", registerHead + openRows("R1-1", "R1-2", "R1-3"), "R1-1, R1-2, R1-3", nil},
		{"three rows of one verdict", registerHead + openRows("V1-1", "V1-2", "V1-3"), "V1-1, V1-2, V1-3", nil},
		{"three N rows of one report", registerHead + openRows("N1", "N2", "N3"), "N1, N2, N3", nil},
		{
			"N rows, then a review", registerHead + openRows("N1", "N2", "R1-1"), "R1-1",
			[]string{repeatedLine("R1-1", "2", "5, 6")},
		},
		{
			"two rows of one earlier round", registerHead + openRows("R1-1", "R1-2", "V1-1"), "V1-1",
			[]string{repeatedLine("V1-1", "2", "5, 6")},
		},
		{
			"two members in one round", registerHead + openRows("reviewer:R1-1", "reviewer-2:R1-1", "reviewer:R2-1"),
			"reviewer:R2-1",
			[]string{repeatedLine("reviewer:R2-1", "2", "5, 6")},
		},
		{
			"a member name with a dash",
			registerHead + openRows("reviewer-2:R1-1", "reviewer-2:R2-1", "reviewer-2:R3-1"), "reviewer-2:R3-1",
			[]string{repeatedLine("reviewer-2:R3-1", "2", "5, 6")},
		},
		{
			"rows with no kind", registerHead + row("R1-1", "", stateOpen, "x") + row("R2-1", "", stateOpen, "x") +
				row(idThree, "", stateOpen, "x"),
			idThree, nil,
		},
		{
			"an ID without its member name",
			registerHead + openRows("reviewer:R1-1", "reviewer:R2-1", "reviewer-2:R3-1"),
			idThree, nil,
		},
		{
			"a row with two IDs, named by the second", registerHead + openRows("R1-1", "R2-1", "N1, R3-1"), idThree,
			[]string{repeatedLine("N1, R3-1", "2", "5, 6")},
		},
		{
			"a row with two IDs is in the round of the first", registerHead + openRows("N1", "N2", "N3, R3-1"),
			idThree, nil,
		},
		{
			"IDs with two dashes", registerHead + openRows("F-1-1", "F-1-2", "F-2-1"), "F-2-1",
			[]string{repeatedLine("F-2-1", "2", "5, 6")},
		},
		{"a longer ID", three, "R3-10", nil},
		{
			"IDs that name no round", registerHead + openRows("F1", "F2", "F3"), "F3",
			[]string{repeatedLine("F3", "2", "5, 6")},
		},
		{
			"rows with no ID, then a verdict", registerHead + openRows("-", "-", "V2-1"), "V2-1",
			[]string{repeatedLine("V2-1", "2", "5, 6")},
		},
		{
			"the first reviews of two reviewers",
			registerHead + openRows("reviewer:R1-1", "reviewer:R1-2", "reviewer-2:R1-1"),
			"reviewer:R1-1, reviewer:R1-2, reviewer-2:R1-1", nil,
		},
		{"no finding", three, noneValue, nil},
		{"an older register", olderHead + "| R1-1 | r | P1 | t | open | x |\n", "R1-1", nil},
	}
}

// idAndLabelCases are the cases of TestCheckRepeatedKind for the parts of the forms
// that find an ID and the line for the test.
func idAndLabelCases() []repeatedCase {
	three, third := threeRounds(), thirdRound()
	return []repeatedCase{
		{"an ID after a colon", three, "(P1):R3-1", third},
		{
			"a word with a colon before the member name",
			registerHead + openRows("reviewer:R1-1", "reviewer:R2-1", "reviewer:R3-1"), "ID:reviewer:R3-1",
			[]string{repeatedLine("reviewer:R3-1", "2", "5, 6")},
		},
		{
			"IDs that end like an N ID", registerHead + openRows("FN1", "FN2", "FN3"), "FN3",
			[]string{repeatedLine("FN3", "2", "5, 6")},
		},
		{
			"IDs that start like an N ID", registerHead + openRows("N1-1", "N1-2", "N2-1"), "N2-1",
			[]string{repeatedLine("N2-1", "2", "5, 6")},
		},
		{
			"two blanks between the words of the label", three,
			idThree + "\n- Generated  test  for  R3-1: TestLimits", nil,
		},
		{
			"a line break after the first and the last word of the label", three,
			idThree + "\n- Generated\n  test for\n  R3-1: TestLimits", nil,
		},
		{
			"no blank between two words of the label", three,
			idThree + "\n- Generatedtest for R3-1: a\n- Generated testfor R3-1: a\n- Generated test forR3-1: a", third,
		},
		{"a line break between two IDs", three, idThree + testLine + "R1-9,\n  R3-1: TestLimits", nil},
		{"two blanks and a colon before the IDs", three, idThree + testLine + " : R3-1: TestLimits", nil},
		{"the finding after a second colon", three, idThree + testLine + "R1-9: covers R3-1: yes", third},
		{"the word none in backticks", three, idThree + testLine + "R3-1: `none`", third},
		{"two blanks before the word none", three, idThree + testLine + "R3-1:  none, no test fits", third},
		{
			"no list mark, and no test before the next label", three,
			idThree + "\nGenerated test for R3-1:\nGenerated test for R1-9: TestLimits", third,
		},
	}
}

// idForm is a form of the ID of a finding.
type idForm struct {
	letter string // R for a review, V for a verdict, N for a finding of a report
	member string // with its colon, or empty
	round  int
}

// id returns the ID of the finding with the number n. An ID N<n> has no place for
// its round, so the round is only a part of its number.
func (f idForm) id(n int) string {
	dash := "-"
	if f.letter == "N" {
		dash = ""
	}
	return f.member + f.letter + strconv.Itoa(f.round) + dash + strconv.Itoa(n)
}

// sameRound reports whether two forms are one round: the member does not count,
// and all IDs N<n> are one round.
func (f idForm) sameRound(other idForm) bool {
	return f.letter == other.letter && (f.letter == "N" || f.round == other.round)
}

// TestRoundOfEachID checks each pair of the forms of an ID: with two rows of the
// first form and one of the second, the kind is repeated only when the forms are
// two rounds.
func TestRoundOfEachID(t *testing.T) {
	t.Parallel()
	forms := make([]idForm, 0, 18)
	for _, letter := range []string{"R", "V", "N"} {
		for _, name := range []string{"", "reviewer:", "reviewer-2:"} {
			for _, n := range []int{1, 2} {
				forms = append(forms, idForm{letter, name, n})
			}
		}
	}
	base := goodFolder(t)
	pairs := map[bool]int{} // by: the two forms are one round
	for i, first := range forms {
		for _, second := range forms[i:] {
			same := first.sameRound(second)
			pairs[same]++
			ids := []string{first.id(1), first.id(2), second.id(3)}
			var want []string
			if !same {
				want = []string{repeatedLine(ids[2], "2", "5, 6")}
			}
			fix := round(t, 1, fileBriefDev).with(t, fOpenFinding, ids[2]).text("Brief")
			in := base.with(fileRoundOneDev, fix).with(fileFindings, registerHead+openRows(ids...))
			if got := lines(run(t, in, fileRoundOneDev)); !slices.Equal(got, want) {
				t.Errorf("%v: problems %q, want %q", ids, got, want)
			}
		}
	}
	// 18 forms: 3 letters, 3 names, 2 rounds.
	if pairs[true] != 45 || pairs[false] != 126 {
		t.Errorf("compared %d pairs of one round and %d of two, want 45 and 126", pairs[true], pairs[false])
	}
}

// TestCheckRepeatedKind checks that a fix round file for a kind that has 2 or
// more rows from earlier rounds names the generated test.
func TestCheckRepeatedKind(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 53)
	for _, c := range slices.Concat(repeatedCases(), testLineCases(), idAndLabelCases()) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			fix := round(t, 1, fileBriefDev).with(t, fOpenFinding, c.open).text("Brief")
			in := goodFolder(t).with(fileRoundOneDev, fix).with(fileFindings, c.register)
			wantLines(t, run(t, in, fileRoundOneDev), c.want)
		})
	}
	t.Run("a review round", func(t *testing.T) {
		t.Parallel()
		review := reviewRound(t, 1).with(t, fOpenFinding, idThree).text("Brief")
		in := goodFolder(t).with("brief-reviewer-fix-1.md", review).
			with(fileFindings, registerHead+openRows("R1-1", "R2-1", idThree))
		wantLines(t, run(t, in, "brief-reviewer-fix-1.md"), nil)
	})
	t.Run("a first brief and a folder with no register", func(t *testing.T) {
		t.Parallel()
		first := brief(t, tChangeBrief, memberDev).with(t, fOpenFinding, idThree).text("Brief")
		in := goodFolder(t).with(fileBriefDev, first)
		wantLines(t, run(t, in.with(fileFindings, registerHead+openRows("R1-1", "R2-1", idThree)), fileBriefDev), nil)
		fix := round(t, 1, fileBriefDev).with(t, fOpenFinding, idThree).text("Brief")
		wantLines(t, run(t, in.with(fileRoundOneDev, fix), fileRoundOneDev), nil)
	})
}

// TestCheckStatus checks OPEN FINDINGS of status.md against findings.md, also in
// the middle of a task, where a finding is open and the value names it.
func TestCheckStatus(t *testing.T) {
	t.Parallel()
	stale := func(ids string) []string {
		return []string{"status.md: stale-status: OPEN FINDINGS says none and does not name these findings, " +
			"which are open or fix claimed in findings.md: " + ids}
	}
	register := registerHead + row("R1-1", "k", stateClaimed, "x") + row("reviewer-2:R1-2", "k", stateOpen, "x") +
		row("N1, V1-1", "k", stateOpen, "x") + row("R1-9", "k", "verified", "x")
	const all = "R1-1, reviewer-2:R1-2, N1"
	allStale := stale("R1-1, reviewer-2:R1-2, N1/V1-1")
	cases := []lineCase{
		{"none", noneValue, allStale},
		{"none, with more text", "None. All fixed.", allStale},
		{"a list item none", "\n- none", allStale},
		{"the list mark *", "\n* none", allStale},
		{"a tab after the list mark", "\n-\tnone", allStale},
		{"two blanks after the list mark", "\n-  none", allStale},
		{"none in backticks", "`none`", allStale},
		{"a list item none in bold, with more text", "\n- **none** open", allStale},
		{"a dash with no blank after it", "-none", nil},
		{"two list marks", "\n- - none", nil},
		{"none after another word", "R1-1 is open, and none is of rank P0", nil},
		{"a word that starts like none", "nonetheless R1-1 is open", nil},
		{"none open, and each finding", "none open; " + all + ": fix claimed, review round 2", nil},
		{"none of a rank, and each finding", "none of rank P0 or P1. P2: " + all + ".", nil},
		{"one ID of the row with two", "none of rank P0: R1-1, reviewer-2:R1-2, V1-1", nil},
		{"one finding is not named", "none open; R1-1, V1-1", stale("reviewer-2:R1-2")},
		{"longer IDs", "none; R1-10, reviewer-2:R1-2, N12, V1-1", stale("R1-1")},
		{"an ID without its member name", "none; R1-1, R1-2, N1", stale("reviewer-2:R1-2")},
		{"a value that does not say none", "R1-1 (P1, developer)", nil},
		{"another field that says none", "R1-1 (P1, developer)\nOWNER DECISIONS: none", nil},
		{"a second field that says none", "R1-1 (P1, developer)\nOPEN FINDINGS: none", allStale},
		{"a second field in a later section", "R1-1 (P1, developer)\n\n## Later\n\nOPEN FINDINGS: none", allStale},
	}
	compared := testutil.CountCases(t, 22)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			text := "# Status\n\nSTAGE: x\nOPEN FINDINGS: " + c.text + "\nSTOP AT: x\n"
			wantLines(t, run(t, files{fileStatus: text, fileFindings: register}, fileStatus), c.want)
		})
	}
	t.Run("no register, no open row and an older register", func(t *testing.T) {
		t.Parallel()
		in := files{fileStatus: statusNone}
		wantLines(t, run(t, in), nil)
		wantLines(t, run(t, in.with(fileFindings, registerHead+row("R1-1", "k", "deferred", "x"))), nil)
		older := in.with(fileFindings, olderHead+"| F-1 | r | P1 | t | open | x |\n")
		wantLines(t, run(t, older), stale("F-1"))
	})
	t.Run("no field", func(t *testing.T) {
		t.Parallel()
		wantLines(t, run(t, files{fileStatus: "# Status\n"}),
			[]string{"status.md: missing-field: lacks the field OPEN FINDINGS"})
	})
}

// TestCheckLog checks the order of the entries of log.md.
func TestCheckLog(t *testing.T) {
	t.Parallel()
	const first, second = "## 2030-01-02 10:00 lead\n\na\n\n", "## 2030-01-03 lead\n\nb\n"
	after := func(late, early, line string) []string {
		return []string{"log.md: log-order: line " + line + ": the entry of " + late + " comes after the entry of " +
			early + " at line 1: add each entry at the end"}
	}
	cases := []lineCase{
		{"entries in order", first + second, nil},
		{"a date with no time on the same day", first + "## 2030-01-02 lead\n\nb\n", nil},
		{"a heading with no date", first + "## Notes\n\nb\n\n" + second, nil},
		{"an example and a lower heading", first + "## Example: 2029-01-31 lead\n\n### 2029-01-01\n", nil},
		{
			"a year, a month and a day with a digit less are no dates",
			first + "## 203-01-01\n\n## 2030-1-01\n\n" + second + "## 2030-01-1\n\n## 2030-01-03\n", nil,
		},
		{
			"an hour and a minute with one digit are no times",
			first + "## 2030-01-02 9:59\n\n## 2030-01-02 10:30\n\n## 2030-01-02 10:5\n\n## 2030-01-02 10:30\n", nil,
		},
		{"only the first time counts", first + "## 2030-01-02 10:00 11:00\n\n## 2030-01-02 10:00 10:30\n", nil},
		{"a date in a fenced block", first + "```text\n## 2029-01-01 lead\n```\n", nil},
		{
			"a fenced block with no end", first + "```\n" + second,
			[]string{"log.md: log-order: line 5" + noEnd},
		},
		{"an empty file", "", nil},
		{"an earlier day", first + "## 2030-01-01 11:00 lead\n", after("2030-01-01 11:00", "2030-01-02 10:00", "5")},
		{
			"an earlier day after a heading with no date", first + "## Notes\n\n## 2030-01-01 lead\n",
			after("2030-01-01", "2030-01-02 10:00", "7"),
		},
		{
			"an earlier day than the entry before it", first + second + "## 2030-01-02 lead\n",
			[]string{"log.md: log-order: line 8: the entry of 2030-01-02 comes after the entry of 2030-01-03 " +
				"at line 5: add each entry at the end"},
		},
		{"an earlier time", first + "## 2030-01-02 09:59 lead\n", after("2030-01-02 09:59", "2030-01-02 10:00", "5")},
		{
			"an earlier time after an entry with no time", first + "## 2030-01-02 lead\n\n## 2030-01-02 09:59 lead\n",
			after("2030-01-02 09:59", "2030-01-02 10:00", "7"),
		},
	}
	compared := testutil.CountCases(t, 15)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			wantLines(t, run(t, files{fileLog: c.text}), c.want)
		})
	}
}

// wantErr fails t unless err matches want.
func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

// land writes the files into a new task folder and runs CheckLanding.
func land(t *testing.T, in files) (*taskfile.Result, error) {
	t.Helper()
	return taskfile.CheckLanding(writeFolder(t, in), coreTemplates(t))
}

// landingFolder is a task folder, and what CheckLanding gives for it.
type landingFolder struct {
	name    string
	in      files
	checked int
	want    []string
}

// lineOf returns the number of the first line of text that starts with start.
func lineOf(text, start string) string {
	before, _, _ := strings.Cut("\n"+text, "\n"+start)
	return strconv.Itoa(strings.Count(before, "\n") + 1)
}

// landingFolders are the folders of TestCheckLanding.
func landingFolders(t *testing.T) []landingFolder {
	t.Helper()
	notReady := func(ids, state string) string {
		return "findings.md: not-verified: " + ids + " is " + state +
			": no landing before it is verified, deferred or waived"
	}
	const noProof = "findings.md: not-verified: R1-1 is verified, but its evidence names no review or verdict " +
		"file of the task folder"
	review := files{fileReviewRev: "x\n", fileVerdictAdv: "x\n"}
	return []landingFolder{
		{
			"open and fix claimed",
			files{fileFindings: registerHead + row("R1-1", "k", stateOpen, "x") +
				row("N1, V1-1", "k", stateClaimed, "x")},
			1,
			[]string{notReady("R1-1", stateOpen), notReady("N1, V1-1", stateClaimed)},
		},
		{
			"a state in capitals",
			files{fileFindings: registerHead + row("R1-1", "k", "OPEN", "x")},
			1,
			[]string{notReady("R1-1", stateOpen)},
		},
		{"open, above a row of dashes", files{fileFindings: registerHead + openRows("R1-1") +
			dashRow}, 1, append(dashProblems(6), notReady("R1-1", stateOpen))},
		{"deferred and waived", files{fileFindings: registerHead + row("R1-1", "k", "deferred", "x") +
			row("R1-2", "k", "waived", "x")}, 1, nil},
		{"verified by a review and by a verdict", review.with(fileFindings, registerHead+
			row("R1-1", "k", stateDone, "`"+fileReviewRev+"`, round 2")+
			row("R1-2", "k", stateDone, "see "+fileVerdictAdv+", D2")), 1, nil},
		{
			"verified with no file name",
			review.with(fileFindings, registerHead+row("R1-1", "k", stateDone, "round 2")),
			1,
			[]string{noProof},
		},
		{"verified by a report", review.with(fileReportDev, "x\n").with(fileFindings, registerHead+
			row("R1-1", "k", stateDone, fileReportDev)), 1, []string{noProof}},
		{"verified by a file that is not there", files{fileFindings: registerHead +
			row("R1-1", "k", stateDone, fileReviewRev)}, 1, []string{noProof}},
		{"verified by a review in a wrong folder", files{
			"briefs/" + fileReviewRev: "x\n",
			fileFindings:              registerHead + row("R1-1", "k", stateDone, fileReviewRev),
		}, 1, []string{noProof}},
		{"verified by a longer name", review.with(fileFindings, registerHead+
			row("R1-1", "k", stateDone, "old-"+fileReviewRev)), 1, []string{noProof}},
		{"verified by a name that goes on", review.with(fileFindings, registerHead+
			row("R1-1", "k", stateDone, fileReviewRev+"x")), 1, []string{noProof}},
		{"an older register", files{fileFindings: olderHead + "| R1-1 | r | P1 | t | verified | - |\n" +
			"| R1-2 | r | P1 | t | fix claimed | - |\n"}, 1, []string{notReady("R1-2", stateClaimed)}},
		{
			"a register that is not in its form",
			files{fileFindings: registerHead + row("R1-1", "k", "closed", "x")},
			1,
			formProblem(badState(5)),
		},
		{"a stale status", files{
			fileFindings: registerHead + row("R1-1", "k", stateOpen, "x"),
			fileStatus:   statusNone,
		}, 2, []string{
			notReady("R1-1", stateOpen),
			"status.md: stale-status: OPEN FINDINGS says none and does not name these findings, " +
				"which are open or fix claimed in findings.md: R1-1",
		}},
		{
			"a status in a wrong folder",
			files{fileFindings: registerHead, "briefs/" + fileStatus: statusNone},
			2,
			[]string{"status.md: misplaced: is in briefs/: move it to the top of the task folder"},
		},
		{"a bad log and a bad brief are not read", files{
			fileFindings: registerHead, fileBriefDev: "x",
			fileLog: "## 2030-01-02\n\n## 2030-01-01\n",
		}, 1, nil},
	}
}

// noRegisterFolders are the folders of TestCheckLanding with no findings.md.
func noRegisterFolders(t *testing.T) []landingFolder {
	t.Helper()
	const oneP2 = "P0 0, P1 0, P2 1"
	found := output(t, tReview).with(t, "VERDICT", vNits).with(t, "FINDINGS", oneP2).text("Review")
	later := found + "\n" + roundSection("Round 2", output(t, tReview))
	const fence = "\n## Body\n\n```\n"
	badForm := strings.Replace(found, oneP2, "P1 1", 1)
	clean, badField := output(t, tReview).text("Review"), "FINDINGS: P0 0, P1 1, P2 0\n"
	hasFindings := []string{"findings.md: file-name: does not exist, and " + fileReviewRev + " has findings"}
	return []landingFolder{
		{
			"no register, and a finding below a fence with no end",
			files{fileReviewRev: output(t, tReview).text("Review") + fence + found},
			1,
			[]string{"findings.md: file-name: does not exist, and the fenced block at line " +
				lineOf(output(t, tReview).text("Review")+fence, "```") + " of " + fileReviewRev +
				" does not end: a round below it is not read"},
		},
		{
			"no register, and a verdict in a wrong folder",
			files{fileReviewRev: output(t, tReview).text("Review"), "briefs/" + fileVerdictAdv: "x\n"},
			2,
			[]string{fileVerdictAdv + ": misplaced: is in briefs/: move it to outputs/"},
		},
		{"no register, and a review with no finding", files{fileReviewRev: output(t, tReview).text("Review")}, 1, nil},
		{
			"no register, and a finding in an earlier round",
			files{fileReviewRev: later, fileStatus: statusNone},
			2, hasFindings,
		},
		{
			"no register, and a finding below a text in a later round",
			files{fileReviewRev: clean + "\n## Round 2\n\nA text.\n\n" + badField},
			1, hasFindings,
		},
		{
			"no register, and a finding below a heading of level 3",
			files{fileReviewRev: clean + "\n### Round 2\n\n" + badField},
			1, hasFindings,
		},
		{
			"no register, and a finding below a second title",
			files{fileReviewRev: clean + "\n# Round 2\n\n" + badField},
			1, hasFindings,
		},
		{
			"no register, and a finding only in a fenced block",
			files{fileReviewRev: clean + "\n## Round 2\n\n```\n" + badField + "```\n"},
			1, nil,
		},
		{
			"no register, and a finding in another form",
			files{fileReviewRev: badForm},
			1,
			[]string{"findings.md: file-name: does not exist, and FINDINGS at line " + lineOf(found, "FINDINGS:") +
				" of " + fileReviewRev + " is not in the form P0 <n>, P1 <n>, P2 <n>"},
		},
	}
}

// TestCheckLanding checks which findings stop a landing.
func TestCheckLanding(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 25)
	for _, c := range slices.Concat(landingFolders(t), noRegisterFolders(t)) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r, err := land(t, c.in)
			if err != nil {
				t.Fatal(err)
			}
			wantLines(t, r, c.want)
			if r.Checked != c.checked {
				t.Errorf("checked %d files, want %d", r.Checked, c.checked)
			}
		})
	}
}

// TestCheckLandingUnreadReview checks that a landing with no register names a review
// that has no FINDINGS, and does not refuse it.
func TestCheckLandingUnreadReview(t *testing.T) {
	t.Parallel()
	r, err := land(t, files{
		fileReviewRev: "# Review\n\nP1: a text.\n", fileVerdictAdv: output(t, tVerdict).text("Verdict"),
	})
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, r, nil)
	wantNotes(t, r, "findings.md: note: does not exist, and "+fileReviewRev+" has no field FINDINGS: read its findings")
}

// TestCheckLandingLinkedReview checks that a landing with no register names a review that
// is a link, which it does not read.
func TestCheckLandingLinkedReview(t *testing.T) {
	t.Parallel()
	dir := writeFolder(t, files{fileVerdictAdv: output(t, tVerdict).text("Verdict")})
	err := os.Symlink(fileVerdictAdv, filepath.Join(dir, pathOf(fileReviewRev)))
	if err != nil {
		t.Fatal(err)
	}
	r, err := taskfile.CheckLanding(dir, coreTemplates(t))
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, r, []string{fileReviewRev + ": file-name: is not a regular file"})
}

// TestCheckLandingNoFiles checks that a landing with nothing to check is an error
// and not a pass, and that a folder or a template that is missing is one.
func TestCheckLandingNoFiles(t *testing.T) {
	t.Parallel()
	cases := []files{{}, {fileStatus: statusNone, fileLog: "x", fileTaskBrief: "x", fileReportDev: "x"}}
	compared := testutil.CountCases(t, 2)
	for _, in := range cases {
		compared()
		_, err := land(t, in)
		wantErr(t, err, taskfile.ErrNoFiles)
	}
	_, err := taskfile.CheckLanding(filepath.Join(t.TempDir(), "nothing"), coreTemplates(t))
	wantErr(t, err, os.ErrNotExist)
	_, err = taskfile.CheckLanding(t.TempDir(), nil)
	wantErr(t, err, taskfile.ErrNoTemplates)
}

// TestLeadFilesNotRegular checks findings.md that is a link, a folder, missing
// or in another folder, and that a read-only file passes.
func TestLeadFilesNotRegular(t *testing.T) {
	t.Parallel()
	const notRegular = "findings.md: file-name: is not a regular file"
	linked := writeFolder(t, files{"x.md": registerHead})
	err := os.Symlink("x.md", filepath.Join(linked, fileFindings))
	if err != nil {
		t.Fatal(err)
	}
	readOnly := writeFolder(t, files{fileFindings: registerHead})
	err = os.Chmod(filepath.Join(readOnly, fileFindings), 0o400)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, dir string
		want      []string
		landing   bool // the landing gives the same lines
	}{
		{"a link", linked, []string{notRegular}, true},
		{"a folder", writeFolder(t, files{"findings.md/x": "x"}), []string{notRegular}, true},
		{"missing", writeFolder(t, files{fileLog: "x"}), []string{"findings.md: file-name: does not exist"}, false},
		{
			"misplaced", writeFolder(t, files{"outputs/findings.md": registerHead}),
			[]string{"findings.md: misplaced: is in outputs/: move it to the top of the task folder"},
			true,
		},
		{"read-only", readOnly, nil, true},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r, err := taskfile.Check(c.dir, []string{fileFindings}, coreTemplates(t))
			if err != nil {
				t.Fatal(err)
			}
			wantLines(t, r, c.want)
			if !c.landing {
				return
			}
			r, err = taskfile.CheckLanding(c.dir, coreTemplates(t))
			if err != nil {
				t.Fatal(err)
			}
			wantLines(t, r, c.want)
		})
	}
}

// TestRegisterUnreadable checks the files whose check reads a file that cannot
// be read: the problem names it, and no check passes for that reason.
func TestRegisterUnreadable(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads a file of mode 0")
	}
	fix := round(t, 1, fileBriefDev).with(t, fOpenFinding, noneValue).text("Brief")
	in := goodFolder(t).with(fileFindings, registerHead).with(fileStatus, statusNone).
		with(fileRoundOneDev, fix)
	const cannot = ": file-name: cannot read the register: read findings.md"
	cases := []struct {
		file, named, want string
	}{
		{fileFindings, fileFindings, "findings.md: file-name: cannot be read: read findings.md"},
		{fileFindings, fileStatus, fileStatus + cannot},
		{fileFindings, fileRoundOneDev, fileRoundOneDev + cannot},
		{fileFindings, "", "findings.md: file-name: cannot be read: read findings.md"},
		{fileReviewRev, "", "findings.md: file-name: cannot read review-reviewer.md: read review-reviewer.md"},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.file+" for "+c.named, func(t *testing.T) {
			t.Parallel()
			defer compared()
			content := in
			if c.file == fileReviewRev {
				content = in.without(fileFindings)
			}
			dir := writeFolder(t, content)
			err := os.Chmod(filepath.Join(dir, pathOf(c.file)), 0)
			if err != nil {
				t.Fatal(err)
			}
			var r *taskfile.Result
			if c.named == "" { // the landing
				r, err = taskfile.CheckLanding(dir, coreTemplates(t))
			} else {
				r, err = taskfile.Check(dir, []string{c.named}, coreTemplates(t))
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := lines(r); len(got) == 0 || !strings.HasPrefix(got[0], c.want) {
				t.Errorf("problems %q, want the first to start with %q", got, c.want)
			}
		})
	}
}

// TestRegisterMessagesHideFindings checks that no line that the command prints
// has the text of a finding, of its kind, its state or its evidence: a member
// that may not read findings.md can run the command.
func TestRegisterMessagesHideFindings(t *testing.T) {
	t.Parallel()
	const secret = "hidden"
	register := registerHead +
		"| R1-1 | P1 | " + secret + " | " + secret + " | open " + secret + " | " + secret + " |\n" +
		"| R2-1 | " + secret + " | " + secret + " | " + secret + " | " + secret + " | " + secret + " |\n" +
		"| R3-1 | P1 | " + secret + " | " + secret + " | verified " + secret + " | " + secret + " |\n" +
		"| R3-1 | P1 | | " + secret + " | " + secret + " | " + secret + " | " + secret + " |\n" +
		"\n| R4-1 | " + secret + " | open " + secret + " |\n|---|---|---|\n" +
		"\n```\n| R5-1 | " + secret + " | open " + secret + " |\n```\n\n```" + secret + "\n"
	fix := round(t, 1, fileBriefDev).with(t, fOpenFinding, idThree).text("Brief")
	in := goodFolder(t).with(fileFindings, register).with(fileStatus, statusNone).with(fileRoundOneDev, fix)
	landing, err := land(t, in)
	if err != nil {
		t.Fatal(err)
	}
	all := slices.Concat(lines(run(t, in)), lines(landing))
	seen := map[string]bool{}
	if all = append(all, noteLines(landing)...); len(landing.Notes) == 0 {
		t.Error("no note, so the text of a note is not checked")
	}
	for _, l := range all {
		seen[strings.Split(l, ": ")[1]] = true
		if strings.Contains(l, secret) {
			t.Errorf("a line has the text of a finding: %s", l)
		}
	}
	for _, kind := range []string{"register-form", "repeated-kind", "stale-status", "not-verified"} {
		if !seen[kind] {
			t.Errorf("no line of the kind %s, so its message is not checked: %q", kind, all)
		}
	}
}
