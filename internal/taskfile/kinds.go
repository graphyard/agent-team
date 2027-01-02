// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import "errors"

// ErrNoFiles is returned by [Check] when the folder has no task file to check
// and no folder to report, and no name was given that fails as a problem, and by
// [CheckLanding] when the folder has no file with findings to check. The task
// folder of a team has at least one task file.
var ErrNoFiles = errors.New("no task file to check")

// ErrNoTemplates is returned by [Check] and [CheckLanding] when they get no template.
var ErrNoTemplates = errors.New("no task file template")

// ProblemKind is the kind of a [Problem]. The zero value is not a valid kind.
// A ProblemKind is safe for concurrent reads.
type ProblemKind int

// The kinds of problem. The rule of each kind is in section 5.1 of the team
// workflow design.
const (
	// FileName is a file name that does not follow the forms of the work
	// folder, a named file that the command does not check, or a file that it
	// cannot read.
	FileName ProblemKind = iota + 1
	// MissingField is a field of the template that the file lacks.
	MissingField
	// UnknownField is a field line that the template does not have.
	UnknownField
	// FieldOrder is a field that is repeated or out of the order of the template,
	// or a second round of a design.
	FieldOrder
	// EmptyField is a field with no value, or a value of DEPENDENTS, DESIGN
	// CHOICES or a field of a design that is only a word for none.
	EmptyField
	// UnfilledField is a field that still has the placeholder text of the
	// template, or that a design that is done left open.
	UnfilledField
	// UnknownTemplate is a TEMPLATE that names no brief template.
	UnknownTemplate
	// BadValue is a value that does not fit the file name, the task or a fixed set.
	BadValue
	// DoneWhen is a DONE WHEN item that is not in its form, or does not fit the
	// task brief, the brief or the VERDICT.
	DoneWhen
	// NoFirstBrief is a round file of a member that has no first brief.
	NoFirstBrief
	// RoundGap is a gap in the round numbers of a member.
	RoundGap
	// NoBrief is an output file of a member that has no brief.
	NoBrief
	// VerdictFit is a VERDICT that does not fit the counts of FINDINGS.
	VerdictFit
	// NoTaskBrief is a task folder with a brief from the templates and no task brief.
	NoTaskBrief
	// OpenFit is a report that is blocked or needs a decision and has no open question.
	OpenFit
	// HeadingBeforeHeader is a file that has a heading line before its first field line.
	HeadingBeforeHeader
	// Misplaced is a task file, or a probe or data folder, that is not in its
	// place in the task folder.
	Misplaced
	// RegisterForm is a table of findings.md that is not in its form.
	RegisterForm
	// NotVerified is a finding that is not ready for the landing.
	NotVerified
	// RepeatedKind is a fix brief for a kind of finding that comes back, with no
	// generated test.
	RepeatedKind
	// NoControl is a search of DEPENDENTS with no place that it must find.
	NoControl
	// StaleStatus is a status.md that does not agree with findings.md.
	StaleStatus
	// LogOrder is an entry of log.md that is not at the end.
	LogOrder
)

// kindNames are the tokens of the problem kinds, in the order of the constants.
func kindNames() []string {
	return []string{
		"file-name", "missing-field", "unknown-field", "field-order", "empty-field", "unfilled-field",
		"unknown-template", "bad-value", "done-when", "no-first-brief", "round-gap", "no-brief", "verdict-fit",
		"no-task-brief", "open-fit", "heading-before-header", "misplaced", "register-form", "not-verified",
		"repeated-kind", "no-control", "stale-status", "log-order",
	}
}

// String returns the token of k, for example "missing-field", or "unknown" for
// a value that is not a kind.
func (k ProblemKind) String() string {
	names := kindNames()
	if k < 1 || int(k) > len(names) {
		return "unknown"
	}
	return names[k-1]
}

// Problem is one defect of a task file. The zero value has no file and no kind.
// A Problem is safe for concurrent reads.
type Problem struct {
	File    string      // File is the name of the file, or of the file that is missing.
	Kind    ProblemKind // Kind is the kind of the defect.
	Message string      // Message says what is wrong and how to fix it.
}

// String returns "<file>: <kind>: <message>".
func (p Problem) String() string { return p.File + ": " + p.Kind.String() + ": " + p.Message }

// Note says what the command did not check, for example a file with no template. It
// is not a problem. The zero value has no file. A Note is safe for concurrent reads.
type Note struct {
	File    string // File is the name of the file that the note is about.
	Message string // Message says why.
}

// String returns "<file>: note: <message>".
func (n Note) String() string { return n.File + ": note: " + n.Message }

// Result is the outcome of [Check] and of [CheckLanding]. The zero value is an empty result.
type Result struct {
	// Checked is the number of files that the command checked. A skipped file
	// counts, and so does a folder of the default scan that has a problem.
	Checked int
	// Problems are the defects, in the order of the files by name and then in
	// the order of the checks.
	Problems []Problem
	// Notes say what the command did not check.
	Notes []Note
}
