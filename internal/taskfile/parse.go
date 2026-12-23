// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package taskfile reads the task files of a team work folder and checks them
// against the task file templates. The line rules are in section 5.1 of the
// team workflow design: a file is Markdown with field lines, heading lines and
// fenced blocks. A protocol file has the same heading lines and fenced blocks.
package taskfile

import (
	"math"
	"regexp"
	"strings"
)

// Field is a field line of a task file with its value. The zero value is an
// empty field. A Field is safe for concurrent reads.
type Field struct {
	// Name is the capital-letter name before the colon, for example "DONE WHEN".
	Name string
	// Value is the rest of the field line and the lines up to the next field
	// line or heading line, without the blanks at both ends.
	Value string
	// Line is the line number of the field line, from 1; 0 means unknown.
	Line int
}

// fieldLine matches a field line: capital-letter words, a colon, then a blank
// or the end of the line. The text after the blank is the start of the value.
var fieldLine = regexp.MustCompile(`^([A-Z]+(?: [A-Z]+)*):(?:[ \t](.*))?$`)

// headingLine matches a heading line: 1 to 6 "#" in the first column, then a
// blank.
var headingLine = regexp.MustCompile(`^(#{1,6})[ \t](.*)$`)

// Levels of the heading lines that the rules name.
const (
	titleLevel = 1
	roundLevel = 2
)

// Heading is a heading line outside a fenced block. The zero value has level
// 0, which no heading line has. A Heading is safe for concurrent reads.
type Heading struct {
	// Level is the number of "#" of the line, from 1 to 6.
	Level int
	// Line is the line number, from 1.
	Line int
	// Text is the rest of the line, without the blanks at both ends.
	Text string
}

// heading is a [Heading] as the rounds of a task file read it.
type heading struct {
	Heading

	// roundStart is true when the first line after the heading that is not
	// blank is a field line.
	roundStart bool
}

// scanned holds the field lines and the heading lines of a file, in file order.
type scanned struct {
	fields   []Field
	headings []heading
}

// isFence reports whether line starts or ends a fenced block.
func isFence(line string) bool {
	return strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~")
}

// plainText is the lines of a file with an empty line for each line of a fenced block.
type plainText struct {
	lines     []string
	openFence int // the number of the line that starts a block with no end, or 0
}

// unfenced reads the fenced blocks of lines.
func unfenced(lines []string) plainText {
	out, open := make([]string, len(lines)), 0
	for i, line := range lines {
		switch {
		case isFence(line) && open == 0:
			open = i + 1
		case isFence(line):
			open = 0
		case open == 0:
			out[i] = line
		default:
		}
	}
	return plainText{lines: out, openFence: open}
}

// scanner holds the state of a scan: whether a fenced block is open, the lines
// of the value of the open field line, and the heading line that no line that is
// not blank has followed yet.
type scanner struct {
	out     scanned
	inFence bool
	open    bool
	value   []string
	pending int
}

// add adds line to the value of the open field line, if there is one.
func (sc *scanner) add(line string) {
	if sc.open {
		sc.value = append(sc.value, line)
	}
}

// end ends the open field line.
func (sc *scanner) end() {
	if sc.open {
		sc.out.fields[len(sc.out.fields)-1].Value = strings.TrimSpace(strings.Join(sc.value, "\n"))
	}
	sc.open, sc.value = false, nil
}

// line reads line number n.
func (sc *scanner) line(line string, n int) {
	if h := groups(headingLine, line); h != nil && !sc.inFence {
		sc.end()
		sc.out.headings = append(sc.out.headings, heading{Level: len(h[0]), Line: n, Text: strings.TrimSpace(h[1])})
		sc.pending = len(sc.out.headings) - 1
		return
	}
	if f := groups(fieldLine, line); f != nil && !sc.inFence {
		sc.end()
		sc.out.fields = append(sc.out.fields, Field{Name: f[0], Line: n})
		sc.open, sc.value = true, []string{f[1]}
		if sc.pending >= 0 {
			sc.out.headings[sc.pending].roundStart = true
		}
		sc.pending = -1
		return
	}
	if isFence(line) {
		sc.inFence = !sc.inFence
	}
	if strings.TrimSpace(line) != "" {
		sc.pending = -1
	}
	sc.add(line)
}

// Lines returns the lines of data, without a leading byte order mark and
// without a CR at the end of a line. Nil or empty data gives one empty line.
// Safe for concurrent use.
func Lines(data []byte) []string {
	lines := strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, "\r")
	}
	return lines
}

// scan reads the lines of data, as [Lines] splits them. A file that is not
// UTF-8 is read byte by byte.
func scan(data []byte) scanned {
	sc := scanner{pending: -1}
	for i, line := range Lines(data) {
		sc.line(line, i+1)
	}
	sc.end()
	return sc.out
}

// ParseFields returns the field lines of data, in file order, with the lines
// that follow each one up to the next field line or heading line. A field line
// or a heading line in a fenced block is text. Nil or empty data gives nil.
// Data that is not UTF-8 is read byte by byte. A repeated name gives two
// fields. Safe for concurrent use.
func ParseFields(data []byte) []Field {
	return scan(data).fields
}

// Headings returns the heading lines of data outside fenced blocks, in file
// order. Nil or empty data, and data with no heading line, give nil. The line
// rules are those of [ParseFields]. Safe for concurrent use.
func Headings(data []byte) []Heading {
	headings := scan(data).headings
	if len(headings) == 0 {
		return nil
	}
	out := make([]Heading, len(headings))
	for i, h := range headings {
		out[i] = h.Heading
	}
	return out
}

// unit is the header at the top of a file, or one round section.
type unit struct {
	// heading is the heading line of a round section; nil for the header at
	// the top.
	heading *heading
	fields  []Field
}

// shape is the rounds of a file, the first one first. When the file has no
// round, stray is its first heading line other than the title, if it has one.
type shape struct {
	rounds []unit
	stray  *heading
}

// afterTitle returns the index of the first heading line that is not the title:
// a heading line of level 1 that comes before the first field line.
func (s scanned) afterTitle() int {
	if len(s.headings) > 0 && s.headings[0].Level == titleLevel &&
		(len(s.fields) == 0 || s.headings[0].Line < s.fields[0].Line) {
		return 1
	}
	return 0
}

// fieldsBetween returns the field lines with a line number after and before
// the given ones.
func (s scanned) fieldsBetween(after, before int) []Field {
	var out []Field
	for _, f := range s.fields {
		if f.Line > after && f.Line < before {
			out = append(out, f)
		}
	}
	return out
}

// nextHeading returns the line number of the heading line after the one at
// index i, or the largest line number.
func (s scanned) nextHeading(i int) int {
	if i+1 < len(s.headings) {
		return s.headings[i+1].Line
	}
	return math.MaxInt
}

// shape returns the rounds of the file. The header at the top is round 1: the
// field lines before the first heading line that is not the title. A round
// section is a heading line of level 2 whose first line that is not blank is a
// field line. Its fields are the field lines up to the next heading line.
func (s scanned) shape() shape {
	first, end, sh := s.afterTitle(), math.MaxInt, shape{}
	if first < len(s.headings) {
		end = s.headings[first].Line
	}
	if top := s.fieldsBetween(0, end); len(top) > 0 {
		sh.rounds = append(sh.rounds, unit{fields: top})
	}
	for i := first; i < len(s.headings); i++ {
		if h := &s.headings[i]; h.Level == roundLevel && h.roundStart {
			sh.rounds = append(sh.rounds, unit{heading: h, fields: s.fieldsBetween(h.Line, s.nextHeading(i))})
		}
	}
	if len(sh.rounds) == 0 && first < len(s.headings) {
		sh.stray = &s.headings[first]
	}
	return sh
}

// HeaderFields returns the field lines of the header of data: the field lines
// at the top of the file, after an optional title line and before the first
// other heading line. A file with no such field line gives nil. Safe for
// concurrent use.
func HeaderFields(data []byte) []Field {
	rounds := scan(data).shape().rounds
	if len(rounds) > 0 && rounds[0].heading == nil {
		return rounds[0].fields
	}
	return nil
}
