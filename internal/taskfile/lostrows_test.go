// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
)

// The parts of the small files of TestNoRowIsLost. A part is one line, or a whole
// table for partOther.
const (
	partHeader    = 'H' // the header of a register
	partSeparator = 'S'
	partOpen      = 'O' // an open row
	partNoPipe    = 'P' // an open row with no pipe at its start
	partDashes    = 'D' // a row of dashes
	partBlank     = 'B'
	partText      = 'T'
	partPipeText  = 'I' // a text with a pipe
	partOther     = 'X' // another table, whose row has an ID and a state
	partFence     = 'F'

	allParts = "HSOPDBTIXF"
)

// smallFile is a findings.md that is built from parts.
type smallFile struct {
	text    string
	open    map[string]int // the line of each open row that the command must report, by its ID
	perfect bool           // the file has a register and no fault; read only when open is empty
}

// isSeparatorPart reports whether the part at i can be the line below a header.
func isSeparatorPart(parts string, i int) bool {
	return i < len(parts) && (parts[i] == partSeparator || parts[i] == partDashes)
}

// buildFile writes the parts, and says what a reader of Markdown sees in them.
func buildFile(parts string) smallFile {
	out := smallFile{open: map[string]int{}, perfect: true}
	lines := make([]int, len(parts))
	line := 1
	for i, part := range parts {
		lines[i] = line
		s := map[rune]string{
			partHeader: headerRow, partSeparator: separatorRow, partDashes: dashRow,
			partOpen: openRows(rowID(i)), partNoPipe: strings.TrimPrefix(openRows(rowID(i)), "| "), partBlank: "\n",
			partText: "A text.\n", partPipeText: "A text with a | in it.\n", partFence: "```\n",
			partOther: "| Task | Who |\n|---|---|\n| R9-1 | open |\n",
		}[part]
		out.text += s
		line += strings.Count(s, "\n")
	}
	register := false
	for start := 0; start < len(parts); {
		if parts[start] == partFence {
			end := strings.IndexByte(parts[start+1:], partFence)
			if end < 0 { // the block does not end
				out.perfect = false
				start++
				continue
			}
			start += end + 2
			continue
		}
		end := start
		for end < len(parts) && !strings.ContainsRune("BTF", rune(parts[end])) {
			end++
		}
		if end == start {
			start++
			continue
		}
		register = out.readBlock(parts, start, end, lines) || register
		start = end
	}
	out.perfect = out.perfect && register
	return out
}

// rowID returns the ID of the open row that is part i.
func rowID(i int) string { return "R1-" + strconv.Itoa(i+1) }

// readBlock reads the parts from start to end, which all have a pipe. It reports
// whether they are a register.
func (f *smallFile) readBlock(parts string, start, end int, lines []int) bool {
	for start < end && parts[start] == partPipeText && !isSeparatorPart(parts, start+1) {
		start++ // a text above a table
	}
	if start == end || parts[start] == partOther || parts[start] == partPipeText {
		return false // each further line is in the body of the other table
	}
	register := parts[start] == partHeader && isSeparatorPart(parts, start+1)
	if register {
		start += 2
	} else {
		f.perfect = false
	}
	for i := start; i < end; i++ {
		if parts[i] != partOpen && parts[i] != partNoPipe {
			f.perfect = false
			continue
		}
		f.open[rowID(i)] = lines[i]
		if !register && i == start && isSeparatorPart(parts, i+1) {
			break // it is the header of another table, and the further rows are its body
		}
	}
	return register
}

// reports tells whether a problem of the landing leads the lead to the open row. A
// fenced block that does not end does so only for the rows below its start. A file with
// no register is refused as a whole, because its row can be in the body of another table.
func reports(problems []string, id string, line int) bool {
	return slices.ContainsFunc(problems, func(p string) bool {
		fence := 0
		_, err := fmt.Sscanf(p, "findings.md: register-form: line %d: the fenced block does not end", &fence)
		return strings.HasPrefix(p, "findings.md: not-verified: "+id+" is open") ||
			strings.HasPrefix(p, fmt.Sprintf("findings.md: register-form: line %d: ", line)) ||
			err == nil && fence < line ||
			p == formProblem(noTable)[0]
	})
}

// lostRows checks small files, and counts the files of each group.
type lostRows struct {
	templates                map[string][]byte
	withOpen, perfect, other atomic.Int64
}

// check writes the file of the parts into dir and checks the landing.
func (l *lostRows) check(t *testing.T, dir, parts string) {
	t.Helper()
	f := buildFile(parts)
	err := os.WriteFile(filepath.Join(dir, fileFindings), []byte(f.text), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	r, err := taskfile.CheckLanding(dir, l.templates)
	if err != nil {
		t.Fatal(err)
	}
	got := lines(r)
	for id, line := range f.open {
		if !reports(got, id, line) {
			t.Errorf("%s: no problem for the open row %s at line %d: %q", parts, id, line, got)
		}
	}
	switch {
	case len(f.open) > 0:
		l.withOpen.Add(1)
	case !f.perfect:
		l.other.Add(1)
	default:
		l.perfect.Add(1)
		if len(got) > 0 {
			t.Errorf("%s: a file with no fault has the problems %q", parts, got)
		}
	}
}

// walk checks the parts, alone and below the start of a register, and each longer
// list of up to 4 parts that starts with them.
func (l *lostRows) walk(t *testing.T, dir, parts string) {
	t.Helper()
	const maxParts = 4
	l.check(t, dir, parts)
	l.check(t, dir, string(partHeader)+string(partSeparator)+parts)
	if len(parts) == maxParts {
		return
	}
	for _, next := range allParts {
		l.walk(t, dir, parts+string(next))
	}
}

// TestNoRowIsLost builds each file of up to 4 parts, alone and below the start of a
// register. The landing check reports each open row, or a fault of the form at its
// line, and it reports nothing for a file with no open row and no fault.
func TestNoRowIsLost(t *testing.T) {
	t.Parallel()
	// The check of findings.md reads no template, so each one has only one field.
	field := []byte("A: x\n")
	l := &lostRows{templates: map[string][]byte{tTaskBrief: field, tReport: field, tReview: field, tVerdict: field}}
	t.Cleanup(func() {
		o, p, x := l.withOpen.Load(), l.perfect.Load(), l.other.Load()
		if o != 11940 || p != 655 || x != 9625 {
			t.Errorf("compared %d files with an open row, %d with no fault and %d others", o, p, x)
		}
	})
	for _, first := range allParts {
		t.Run(string(first), func(t *testing.T) {
			t.Parallel()
			l.walk(t, t.TempDir(), string(first))
		})
	}
}
