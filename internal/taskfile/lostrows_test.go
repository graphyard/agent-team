// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	partShort     = 'K' // a line of dashes with two cells
	partBlank     = 'B'
	partText      = 'T'
	partPipeText  = 'I' // a text with a pipe
	partHeading   = 'G' // a heading with a pipe
	partList      = 'L' // a list item with a pipe
	partQuote     = 'Q' // a quote with a pipe
	partOther     = 'X' // another table, whose row has an ID and a state
	partFence     = 'F'

	allParts = "HSOPKBTIGLQXF"
)

// goodParts matches the parts of a file with a register and no fault. Lines with a pipe
// can be above the register, but below it only after a line that ends a table.
// closedBlock matches a fenced block, which is one blank line for goodParts.
var (
	closedBlock = regexp.MustCompile(`F[^F]*F`)
	goodParts   = regexp.MustCompile(`^[BTIGLQ]*HS(?:[BTGL][BTIGLQ]*HS)*(?:[BTGL][BTIGLQ]*)?$`)
)

// smallFile is a findings.md that is built from parts.
type smallFile struct {
	text   string
	open   map[string]int // the line of each open row that the command must report, by its ID
	fenced []string       // the note for each open row in a closed fenced block
	good   bool           // the file has a register and no fault, outside its closed fenced blocks
}

// buildFile writes the parts. What it expects of an open row does not depend on a table:
// only a closed fenced block changes it.
func buildFile(parts string) smallFile {
	out := smallFile{open: map[string]int{}}
	line := 1
	for i, part := range parts {
		id := "R1-" + strconv.Itoa(i+1)
		s := map[rune]string{
			partHeader: headerRow, partSeparator: separatorRow, partShort: "|---|---|\n",
			partOpen: openRows(id), partNoPipe: strings.TrimPrefix(openRows(id), "| "), partBlank: "\n",
			partText: "A text.\n", partPipeText: "A text with a | in it.\n", partHeading: "## Round 2 | reviewer\n",
			partList: "- Read `a | b`.\n", partQuote: "> a quote | of two\n", partFence: "```\n",
			partOther: "| Task | Who |\n|---|---|\n| " + id + " | open |\n",
		}[part]
		out.text += s
		line += strings.Count(s, "\n")
		inFence := strings.Count(parts[:i], string(partFence))%2 == 1
		closed := inFence && strings.ContainsRune(parts[i:], partFence)
		switch isOpen := strings.ContainsRune("OPX", part); {
		case isOpen && closed:
			out.fenced = append(out.fenced, fencedNote(line-1))
		case isOpen:
			out.open[id] = line - 1
		default:
		}
	}
	out.good = goodParts.MatchString(closedBlock.ReplaceAllString(parts, string(partBlank)))
	return out
}

// reports tells whether a problem of the landing leads the lead to the open row. A
// fenced block that does not end does so only for the rows below its start.
func reports(problems []string, id string, line int) bool {
	return slices.ContainsFunc(problems, func(p string) bool {
		fence := 0
		_, err := fmt.Sscanf(p, "findings.md: register-form: line %d: the fenced block does not end", &fence)
		return strings.HasPrefix(p, "findings.md: not-verified: "+id+" is open") ||
			strings.HasPrefix(p, fmt.Sprintf("findings.md: register-form: line %d: ", line)) ||
			err == nil && fence < line
	})
}

// lostRows checks small files, and counts the files of each group.
type lostRows struct {
	templates                     map[string][]byte
	withOpen, fenced, good, other atomic.Int64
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
	if notes := noteLines(r); !slices.Equal(notes, f.fenced) {
		t.Errorf("%s: notes %q, want %q", parts, notes, f.fenced)
	}
	if f.good && len(got) > 0 {
		t.Errorf("%s: a file with no fault has the problems %q", parts, got)
	}
	switch {
	case len(f.open) > 0:
		l.withOpen.Add(1)
	case len(f.fenced) > 0:
		l.fenced.Add(1)
	case f.good:
		l.good.Add(1)
	default:
		l.other.Add(1)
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
// register. The landing check has a problem for each open row outside a closed fenced
// block and a note for each one inside, whatever table it is in. It has no problem for a
// file with no such row outside and no fault.
func TestNoRowIsLost(t *testing.T) {
	t.Parallel()
	// The check of findings.md reads no template, so each one has only one field.
	field := []byte("A: x\n")
	l := &lostRows{templates: map[string][]byte{
		tTaskBrief: field, tReport: field, tReview: field, tVerdict: field, tDesign: field,
	}}
	t.Cleanup(func() {
		o, f, g, x := l.withOpen.Load(), l.fenced.Load(), l.good.Load(), l.other.Load()
		if o != 39414 || f != 246 || g != 1454 || x != 20766 {
			t.Errorf("compared %d files with an open row, %d with one only in a block, %d with no fault and %d others",
				o, f, g, x)
		}
	})
	for _, first := range allParts {
		t.Run(string(first), func(t *testing.T) {
			t.Parallel()
			l.walk(t, t.TempDir(), string(first))
		})
	}
}
