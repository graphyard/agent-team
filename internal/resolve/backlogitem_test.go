// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The backlog item files of this repository. Their design is
// docs/80-development/60-backlog-and-indexes.md.
const (
	backlogDir   = "docs/80-development/backlog"
	closedFolder = "closed"
	// minBacklogItems is the number of item files when the backlog became
	// files: 200 from the rows of the table, 8 that were new and the item of the
	// process changes. An item file stays for life, so the count never goes down.
	minBacklogItems = 209
	// maxItemTitle is the longest title of an item, in characters.
	maxItemTitle = 100
	// itemIDPattern is the ID of an item: three digits from 001 to 999, or more
	// digits with no leading zero.
	itemIDPattern = `B-(?:00[1-9]|0[1-9]\d|[1-9]\d{2,})`
)

// The names of the 8 field lines of an item file. fieldStatus names the Status
// line of a lesson file too.
const (
	fieldKind      = "Kind"
	fieldPriority  = "Priority"
	fieldStatus    = "Status"
	fieldTarget    = "Target"
	fieldRecurring = "Recurring"
	fieldSource    = "Source"
	fieldSeen      = "Seen"
	fieldClosed    = "Closed"
)

// itemMerged is the status of an item that another item replaced.
const itemMerged = "merged"

// item is the fields of an item file that the checks and the index read.
type item struct {
	id, title, kind, priority, status, target string
	source, closed                            string
	// mergedInto is the ID that the Closed line of a merged item names.
	mergedInto string
	path       string
}

// itemFields returns the 8 field lines of an item file, in their order.
func itemFields() []string {
	return []string{
		fieldKind, fieldPriority, fieldStatus, fieldTarget, fieldRecurring, fieldSource, fieldSeen, fieldClosed,
	}
}

// itemKinds returns the values of the field Kind.
func itemKinds() []string {
	return []string{kindSafety, kindBug, "process", kindTooling, kindDocs, kindDecision, "feature", "refactor"}
}

// The kinds that the checks name. A lesson that waits on an item of the kinds
// safety, bug or tooling waits on a code fix.
const (
	kindSafety   = "safety"
	kindBug      = "bug"
	kindTooling  = "tooling"
	kindDocs     = "docs"
	kindDecision = "decision"
)

// itemPriorities returns the values of the field Priority.
func itemPriorities() []string { return []string{"P0", "P1", "P2", "P3"} }

// itemStatusFolders maps each value of the field Status to the folder of its
// file below the backlog folder: "" for a live item.
func itemStatusFolders() map[string]string {
	return map[string]string{
		"open": "", "blocked": "", "decision": "", "planned": "",
		statusDone: doneFolder, itemMerged: closedFolder, "obsolete": closedFolder,
	}
}

// itemTargets returns the values of the field Target.
func itemTargets() []string {
	return []string{
		"governance", "process-changes", "subfolders", "codegraph-use", "scripts", "G4",
		"S2a1", "S2a2", "S2b", "S2c1", "S2c2", "S2c3",
		"S2d", "S2e", "S2f", "S2h", "S2", "S3", "later", "shellwarden", "owner", "improve", "probe", "claude-update",
		"product", "tests", "tooling", "refactor", "docs",
	}
}

// itemValueList returns the values of the field name that a list holds, or nil
// for a field that holds any text.
func itemValueList(name string) []string {
	switch name {
	case fieldKind:
		return itemKinds()
	case fieldPriority:
		return itemPriorities()
	case fieldStatus:
		return slices.Sorted(maps.Keys(itemStatusFolders()))
	case fieldTarget:
		return itemTargets()
	case fieldRecurring:
		return []string{"yes", "no"}
	default:
		return nil
	}
}

var (
	// itemTitle matches the title line.
	itemTitle = regexp.MustCompile(`^# (\S+): (\S.*)$`)
	// itemPlaceholder matches a text that says nothing.
	itemPlaceholder = regexp.MustCompile(`(?i)^(?:none|n/a|tbd|todo)\.?$`)
	// itemClosed matches the Closed line of a done or a closed item: the date,
	// who closed it (a task ID or the owner), and the reason.
	itemClosed = regexp.MustCompile(`^(\d{4}-\d\d-\d\d) (owner|\d{4}-\d\d-\d\d-[a-z0-9]+(?:-[a-z0-9]+)*): (\S.*)$`)
	// itemMergeReason matches the reason of a merged item.
	itemMergeReason = regexp.MustCompile(`^merged into (` + itemIDPattern + `)$`)
)

// itemSections returns the headings of the three sections, in their order.
func itemSections() []string { return []string{"## What", "## Why it waits", "## Done when"} }

// folderName names the folder sub of the backlog folder for a problem.
func folderName(sub string) string {
	if sub == "" {
		return "backlog/"
	}
	return sub + "/"
}

// parseItem reads the text of the item file B-<number>.md, which is in the
// subfolder folder of the backlog folder, into it. It returns the first rule of the format that the text breaks, or ""
// for a text that keeps them all.
func parseItem(text, id, folder string, it *item) string {
	if problem := checkTextForm(text); problem != "" {
		return problem
	}
	if strings.HasSuffix(text, "\n\n") {
		return "more than one line end at the end"
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if problem := readItemTitle(lines[0], id, it); problem != "" {
		return problem
	}
	if len(lines) < 2 || lines[1] != "" {
		return "line 2: want a blank line after the title"
	}
	for i, name := range itemFields() {
		if problem := readItemField(lines, 2+i, name, it); problem != "" {
			return problem
		}
	}
	for _, problem := range []string{
		checkItemFolder(it, folder), checkItemClosed(it), readItemSections(lines[2+len(itemFields()):]),
		checkItemLinks(text),
	} {
		if problem != "" {
			return problem
		}
	}
	return ""
}

// readItemTitle keeps the title of an item and checks it.
func readItemTitle(line, id string, it *item) string {
	m := itemTitle.FindStringSubmatch(line)
	switch {
	case m == nil:
		return `line 1: want the title line "# <ID>: <title>"`
	case m[1] != id:
		return "the title ID " + m[1] + " " + problemIDName
	case utf8.RuneCountInString(m[2]) > maxItemTitle:
		return fmt.Sprintf("the title has more than %d characters", maxItemTitle)
	}
	it.id, it.title = m[1], m[2]
	return ""
}

// readItemField reads the field name from lines[i] into it, and checks its
// value against its list.
func readItemField(lines []string, i int, name string, it *item) string {
	if i >= len(lines) {
		return "no field line " + name
	}
	m := regexp.MustCompile(`^- ` + name + `: (\S(?:.*\S)?)$`).FindStringSubmatch(lines[i])
	switch {
	case m == nil && strings.HasPrefix(lines[i], "- "+name+":"):
		return fmt.Sprintf("line %d: the value of the field %s is empty or has a space at an end", i+1, name)
	case m == nil:
		return fmt.Sprintf("line %d: want the field %s", i+1, name)
	case strings.Contains(m[1], "\t"):
		return fmt.Sprintf("line %d: the value of the field %s has a tab", i+1, name)
	}
	value := m[1]
	if list := itemValueList(name); list != nil && !slices.Contains(list, value) {
		return fmt.Sprintf("line %d: the value %q of the field %s is not one of %s", i+1, value, name,
			strings.Join(list, ", "))
	}
	if name == fieldSeen {
		if problem := checkDate(time.DateOnly, value); problem != "" {
			return problem
		}
	}
	keepItemField(it, name, value)
	return ""
}

// keepItemField keeps the value of the field name in it.
func keepItemField(it *item, name, value string) {
	switch name {
	case fieldKind:
		it.kind = value
	case fieldPriority:
		it.priority = value
	case fieldStatus:
		it.status = value
	case fieldTarget:
		it.target = value
	case fieldSource:
		it.source = value
	case fieldClosed:
		it.closed = value
	default:
	}
}

// checkItemFolder returns a problem when the status of it is not one that the
// subfolder folder of the backlog folder holds.
func checkItemFolder(it *item, folder string) string {
	if want := itemStatusFolders()[it.status]; want != folder {
		return fmt.Sprintf("the status %q belongs in %s, not in %s", it.status, folderName(want), folderName(folder))
	}
	return ""
}

// checkItemClosed returns a problem when the Closed line does not fit the
// status: none for a live item, and the date, who and the reason for the others.
// It keeps the item that a merged item names in it.
func checkItemClosed(it *item) string {
	if itemStatusFolders()[it.status] == "" {
		if it.closed != homeNone {
			return fmt.Sprintf("Closed is %q, want none for the live status %s", it.closed, it.status)
		}
		return ""
	}
	m := itemClosed.FindStringSubmatch(it.closed)
	if m == nil {
		return fmt.Sprintf("Closed is %q, want <yyyy-mm-dd> <task ID or owner>: <reason> for the status %s",
			it.closed, it.status)
	}
	if problem := checkDate(time.DateOnly, m[1]); problem != "" {
		return problem
	}
	if it.status != itemMerged {
		return ""
	}
	merge := itemMergeReason.FindStringSubmatch(m[3])
	if merge == nil {
		return fmt.Sprintf("Closed reason is %q, want merged into B-<number> for the status merged", m[3])
	}
	it.mergedInto = merge[1]
	return ""
}

// readItemSections checks the part of an item after its fields: the blank line,
// then the three sections.
func readItemSections(lines []string) string {
	if len(lines) == 0 || lines[0] != "" {
		return "want a blank line after the fields"
	}
	bodies := map[string][]string{}
	var headings []string
	for _, line := range lines[1:] {
		switch {
		case strings.HasPrefix(line, "## "):
			headings = append(headings, line)
		case len(headings) > 0 && strings.TrimSpace(line) != "":
			last := headings[len(headings)-1]
			bodies[last] = append(bodies[last], line)
		case len(headings) == 0 && strings.TrimSpace(line) != "":
			return "text before the first section"
		default:
		}
	}
	if want := itemSections(); !slices.Equal(headings, want) {
		return fmt.Sprintf("want the sections %q in this order, not %q", want, headings)
	}
	for _, h := range headings {
		if problem := checkItemSection(h, bodies[h]); problem != "" {
			return problem
		}
	}
	return ""
}

// checkItemSection returns a problem when the body of the section h is empty or
// says nothing, or when Done when is not a list.
func checkItemSection(h string, body []string) string {
	if len(body) == 0 {
		return "the section " + h + " is empty"
	}
	texts := []string{strings.TrimSpace(strings.Join(body, " "))}
	if h == "## Done when" {
		texts = texts[:0]
		for _, line := range body {
			text, ok := strings.CutPrefix(line, "-")
			if !ok || (text != "" && !strings.HasPrefix(text, " ")) {
				continue
			}
			if text = strings.TrimSpace(text); text == "" {
				return "the section " + h + " has an empty list item"
			}
			texts = append(texts, text)
		}
		if len(texts) == 0 {
			return "the section " + h + " has no list item"
		}
	}
	for _, text := range texts {
		if itemPlaceholder.MatchString(text) {
			return fmt.Sprintf("the section %s is only %q", h, text)
		}
	}
	return ""
}

// checkItemLinks returns a problem for each link of the text whose address does
// not start with https://: a link to a file breaks when the file moves.
func checkItemLinks(text string) string {
	for rest := text; ; {
		i := strings.Index(rest, "](")
		if i < 0 {
			return ""
		}
		rest = rest[i+2:]
		if !strings.HasPrefix(rest, "https://") {
			addr, _, _ := strings.Cut(rest, ")")
			return fmt.Sprintf("the link %q does not start with https://", addr)
		}
	}
}

// backlogFolder is what readBacklog found: each item that parses, by ID, and
// each problem.
type backlogFolder struct {
	items    map[string]item
	problems []string
}

// readBacklog reads the backlog folder dir of fsys: one file for each live item,
// and the folders done and closed.
func readBacklog(fsys fs.FS, dir string) backlogFolder {
	out := backlogFolder{items: map[string]item{}}
	idPattern := regexp.MustCompile(`^` + itemIDPattern + `$`)
	file := func(sub, name, id, text string) []string {
		if !idPattern.MatchString(id) {
			return []string{name + ": " + id + " is not an item ID: want B-<number>"}
		}
		it := item{path: name}
		if problem := parseItem(text, id, sub, &it); problem != "" {
			return []string{name + ": " + problem}
		}
		out.items[id] = it
		return nil
	}
	out.problems = readIDFolders(fsys, dir, []string{doneFolder, closedFolder}, file)
	if len(out.items) == 0 && len(out.problems) == 0 {
		out.problems = append(out.problems, path.Clean(dir)+": no item file")
	}
	return out
}

// checkItemMerges returns a problem for each merged item whose target names no
// item, is the item itself, or leads to a cycle of merges.
func checkItemMerges(items map[string]item) []string {
	targets := make(map[string]string, len(items))
	for id := range items {
		targets[id] = items[id].mergedInto
	}
	return mergeProblems("item", targets)
}
