// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

// The rules of the refusals, by their numbers in the table of the generator
// design, section 10.2.
const (
	ruleShell         = 1
	ruleWorkRoot      = 2
	ruleTaskID        = 3
	ruleRunFolder     = 4
	ruleNoFolder      = 5
	ruleKind          = 6
	ruleMount         = 7
	ruleMountList     = 8
	ruleUnreadable    = 9
	ruleReadOnly      = 10
	ruleArchiveName   = 11
	ruleArchiveFolder = 12
	ruleArchiveFile   = 13
	ruleOtherCopy     = 14
	ruleNoWorktree    = 17
	ruleSecondRun     = 31
)

// The messages that more than one check gives.
const (
	noArchiveFolder = "%s in the archive is no folder"
	noArchiveFile   = "%s in the archive is no regular file"
)

// plan is the result of one check: what a cleanup does, or why it does not
// start.
type plan struct {
	refusals []Refusal
	// root is the task folder, or nil when there is none. It has no entry below
	// worktrees/.
	root *entry
	// worktreesDir is the folder worktrees/, or nil, and worktrees are its
	// entries.
	worktreesDir *entry
	worktrees    []*entry
	// records is the count of the records in the archive.
	records int
}

// refusef adds a refusal. Each argument that is a string is a name, and goes
// through quote.
func (p *plan) refusef(rule int, format string, args ...any) {
	shown := make([]any, 0, len(args))
	for _, arg := range args {
		if name, ok := arg.(string); ok {
			arg = quote(name)
		}
		shown = append(shown, arg)
	}
	p.refusals = append(p.refusals, Refusal{Rule: rule, Text: fmt.Sprintf(format, shown...)})
}

// refused returns the error of the refusals, or nil when there are none.
func (p *plan) refused() error {
	if len(p.refusals) == 0 {
		return nil
	}
	return &RefusedError{Refusals: p.refusals}
}

// collect adds the refusals of err, and returns each other error.
func (p *plan) collect(err error) error {
	refused, ok := errors.AsType[*RefusedError](err)
	if !ok || refused == nil {
		return err
	}
	p.refusals = append(p.refusals, refused.Refusals...)
	return nil
}

// refusal returns the error of one refusal of the rule about the name.
func refusal(rule int, format, name string) error {
	var p plan
	p.refusef(rule, format, name)
	return p.refused()
}

// text returns the lines of the plan, one for each thing that goes, or "" when
// nothing goes.
func (c *cleanup) text(p *plan) string {
	if p.root == nil {
		return ""
	}
	var b strings.Builder
	const padding = 2
	w := tabwriter.NewWriter(&b, 0, 0, padding, ' ', 0)
	// A strings.Builder returns no error.
	row := func(verb, path, reason string) {
		_, _ = io.WriteString(w, verb+"\t"+quote(path)+"\t"+reason+"\n") //nolint:errcheck // see above
	}
	folders := -1 // the task folder is no folder below it
	p.root.walk(func(e *entry) {
		switch {
		case e.isDir():
			folders++
		case e.archived:
			row("remove", e.path, "the archive has a copy")
		default:
			row("copy", e.path, "to the archive, then remove")
		}
	})
	for _, e := range p.worktrees {
		row("folder", e.path, "it has no file")
	}
	_ = w.Flush() //nolint:errcheck // see above
	return b.String() + fmt.Sprintf("folder  %s  and %d folders below it\n", quote(c.path), folders)
}

// quote returns name, in quotes when it holds a blank, a quote or a character
// that a terminal does not show.
func quote(name string) string {
	if q := strconv.Quote(name); strings.ContainsRune(name, ' ') || q != `"`+name+`"` {
		return q
	}
	return name
}
