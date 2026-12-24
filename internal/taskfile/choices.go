// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The forms of a DESIGN CHOICES value and of a place in it, for the messages.
const (
	choicesForm = `: write "- <choices>; reason: <place>" for each place, or "none: <cause>"`
	placeForm   = ": write the path of a file from the root of a repository of the task, " +
		"with an optional #<heading>, an https:// address, or open"
)

const (
	// WorktreesDir is the folder of the worktrees of a task folder.
	WorktreesDir = "worktrees"
	// openPlace is the place of a reason that nobody knows yet.
	openPlace     = "open"
	addressScheme = "https://"
)

var (
	reasonLabel = regexp.MustCompile(`(?i);\s*reason:`)
	placeholder = regexp.MustCompile(`^<[^<>]*>$`)
	addressForm = regexp.MustCompile(`^` + addressScheme + `[^\s/]+\S*$`)
)

// checkChoices checks the DESIGN CHOICES of a report: a word for none with its
// cause, or a list of choices, each item with one place of their reason. The rules
// are in section 5.1 of the team workflow design.
func (f *folder) checkChoices(s *sink, values map[string]string) {
	value, ok := values[fieldChoices]
	if !ok {
		return
	}
	if problem := noneProblem(value); problem != "" {
		s.add(EmptyField, fieldChoices+" "+problem+choicesForm)
		return
	}
	if word, cause, ok := strings.Cut(value, ":"); ok && isNoneWord(word) {
		if problem := causeProblem(cause); problem != "" {
			s.add(BadValue, fieldChoices+" "+problem+choicesForm)
		}
		return
	}
	trees, skipped := f.worktrees(), false
	for _, item := range textItems(value) {
		c := readChoice(item, values[fieldVerdict])
		switch {
		case c.problem != "":
			s.add(BadValue, fieldChoices+": "+c.problem)
		case c.path == "": // the place open, or an address
		case len(trees) == 0:
			skipped = true
		case !f.inTree(trees, c.path):
			s.add(BadValue, fieldChoices+": "+c.place+" is no file in a worktree of the task"+placeForm)
		default:
		}
	}
	if skipped {
		s.notef("%s/ has no worktree that can be read, so no path in %s was looked up", WorktreesDir, fieldChoices)
	}
}

// causeProblem returns what is wrong with the text after a word for none and its
// colon, or "". A list there is a second answer.
func causeProblem(cause string) string {
	isItem := func(item textItem) bool { return item.number > 0 }
	if slices.ContainsFunc(textItems(cause), isItem) || reasonLabel.MatchString(cause) {
		return "has a list or a reason after the word for none"
	}
	if placeholder.MatchString(strings.TrimSpace(cause)) {
		return "still has the text of the form"
	}
	return ""
}

// choice is what an item of DESIGN CHOICES says about the place of its reason.
type choice struct {
	place   string // names the item and its place, for a message
	path    string // the file to look up; "" for another place and for a problem
	problem string // what is wrong with the form
}

// readChoice reads an item of DESIGN CHOICES in a report with the VERDICT verdict.
func readChoice(item textItem, verdict string) choice {
	if item.number == 0 {
		line, _, _ := strings.Cut(item.text, lineEnd)
		return choice{problem: fmt.Sprintf("%q is no item of a list%s", line, choicesForm)}
	}
	where := fmt.Sprintf("item %d", item.number)
	label := reasonLabel.FindString(item.text)
	what, place, _ := strings.Cut(item.text, label)
	what = strings.TrimSpace(what)
	switch {
	case label == "":
		return choice{problem: where + ` has no "; reason: <place>"` + choicesForm}
	case reasonLabel.MatchString(place):
		return choice{problem: where + ` has more than one "; reason:"` + choicesForm}
	case what == "" || isNoneWord(what):
		return choice{problem: where + " names no choice" + choicesForm}
	case placeholder.MatchString(what):
		return choice{problem: where + " still has the text of the form" + choicesForm}
	default:
	}
	place = strings.Trim(place, "` \t\n")
	where += fmt.Sprintf(": the place %q", place)
	path, heading, _ := strings.Cut(place, "#") // the heading is not looked up
	isOpen := strings.EqualFold(place, openPlace)
	switch {
	case isOpen && verdict == verdictDone:
		return choice{problem: where + " does not go with VERDICT done: write the place of the reason, " +
			"or report needs-decision and ask for it in OPEN"}
	case isOpen, addressForm.MatchString(place):
		return choice{}
	case strings.HasPrefix(place, addressScheme):
		return choice{problem: where + " is no address" + placeForm}
	case !fs.ValidPath(path):
		return choice{problem: where + " is no path from the root of a repository" + placeForm}
	case strings.ContainsAny(heading, " \t\n"):
		return choice{problem: where + ` has a blank after the "#"` + placeForm}
	default:
		return choice{place: where, path: path}
	}
}

// worktrees returns the folders in worktrees/ of the task folder: nil when it has
// none, or cannot be listed.
func (f *folder) worktrees() []string {
	dir := filepath.Join(f.path, WorktreesDir)
	entries, err := f.names.ReadDir(f.path, dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// inTree reports whether path is a regular file by its exact name, or a link to one,
// from the root of one of trees.
func (f *folder) inTree(trees []string, path string) bool {
	return slices.ContainsFunc(trees, func(root string) bool {
		abs := filepath.Join(root, filepath.FromSlash(path))
		info, err := os.Stat(abs)
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		return f.names.Exact(root, abs) == nil
	})
}
