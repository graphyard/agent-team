// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/graphyard/agent-team/internal/taskfile"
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
	ruleNoGit         = 15
	ruleGit           = 16
	ruleNoWorktree    = 17
	ruleOutside       = 18
	ruleInUse         = 19
	ruleChanged       = 20
	ruleIgnored       = 21
	ruleLocked        = 22
	ruleOpenWork      = 23
	ruleSubmodule     = 24
	ruleNotLanded     = 25
	ruleNoHolder      = 26
	ruleGoneFolder    = 27
	ruleNoRemote      = 28
	ruleNoDefault     = 29
	ruleNoFetch       = 30
	ruleSecondRun     = 31
	ruleBytes         = 32
	ruleSymbolic      = 33
	ruleEachFile      = 34
)

// The messages that more than one check gives.
const (
	differs         = "its content is different"
	noArchiveFolder = "%s in the archive is no folder"
	noArchiveFile   = "%s in the archive is no regular file"
	noDotGit        = "%s has no .git, so it is no worktree: move its files out of the task folder"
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
	// trees are the worktrees of the task, by their names, and branches the
	// branch of the task in each repository.
	trees    []*tree
	branches []*branch
	// broken are the folders in which git failed.
	broken []string
	// records is the count of the records in the archive, and recorded what they
	// say about worktrees and branches, the oldest first.
	records  int
	recorded []recorded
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

// collect adds the refusals of err, or the failure of git. It returns each other
// error.
func (p *plan) collect(err error) error {
	failed, ok := errors.AsType[*gitError](err)
	if ok && failed != nil {
		p.refusef(ruleGit, "%v", failed)
		return nil
	}
	refused, ok := errors.AsType[*RefusedError](err)
	if !ok || refused == nil {
		return err
	}
	p.refusals = append(p.refusals, refused.Refusals...)
	return nil
}

// refusalf returns the error of one refusal. The arguments are those of refusef.
func refusalf(rule int, format string, args ...any) error {
	var p plan
	p.refusef(rule, format, args...)
	return p.refused()
}

// text returns the lines of the plan, one for each thing that goes, or "" when
// nothing goes.
func (c *cleanup) text(p *plan) string {
	var b strings.Builder
	const padding = 2
	w := tabwriter.NewWriter(&b, 0, 0, padding, ' ', 0)
	// A strings.Builder returns no error.
	row := func(verb, path, reason string) {
		_, _ = io.WriteString(w, verb+"\t"+quote(path)+"\t"+reason+"\n") //nolint:errcheck // see above
	}
	folders := -1 // the task folder is no folder below it
	count := func(e *entry) {
		switch {
		case e.isDir():
			folders++
		case e.archived:
			row("remove", e.path, "the archive has a copy")
		default:
			row("copy", e.path, "to the archive, then remove")
		}
	}
	p.root.walk(count)
	for _, t := range p.trees {
		reason := fmt.Sprintf("%d files are in commit %s, which is in %s", t.files, short(t.commit), quote(t.holder))
		if !t.full {
			reason = fmt.Sprintf("no file is left, and commit %s is in %s", short(t.commit), quote(t.holder))
		}
		row(worktreeWord, filepath.Join(taskfile.WorktreesDir, t.name), reason)
		if name := strings.TrimPrefix(t.ref, branchPrefix); name != "" && name != c.branchName() {
			row(branchWord, name, "it stays")
		}
		for _, e := range t.rebuilt {
			row("rebuilt", e.path+e.slash(), "a rebuild makes it again")
		}
	}
	for _, e := range p.notTrees() {
		row("folder", e.path, "it has no file")
	}
	for _, br := range p.branches {
		if br.kept {
			row(branchWord, c.branchName(), "it stays: "+short(br.commit)+" did not land in "+quote(br.repo.dir))
			continue
		}
		row(branchWord, c.branchName(), short(br.commit)+" is in "+quote(br.repo.landing()))
	}
	_ = w.Flush() //nolint:errcheck // see above
	if p.root == nil {
		return b.String()
	}
	return b.String() + fmt.Sprintf("folder  %s  and %d folders below it\n", quote(c.path), folders)
}

// short returns the first characters of a commit ID.
func short(commit string) string {
	const length = 8
	return commit[:min(length, len(commit))]
}

// notTrees returns the entries of worktrees/ that are no worktree. The check
// refuses each one with a file, so a cleanup removes only empty folders.
func (p *plan) notTrees() []*entry {
	var others []*entry
	for _, e := range p.worktrees {
		if !slices.ContainsFunc(p.trees, func(t *tree) bool { return t.entry == e }) {
			others = append(others, e)
		}
	}
	return others
}

// quote returns name, in quotes when it holds a blank, a quote or a character
// that a terminal does not show.
func quote(name string) string {
	if q := strconv.Quote(name); strings.ContainsRune(name, ' ') || q != `"`+name+`"` {
		return q
	}
	return name
}
