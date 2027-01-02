// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The forms of the items of a DONE WHEN field. The group "n" is the number of
// the ID; it has no leading zero.
var (
	taskItem = regexp.MustCompile(`(?s)^T(?P<n>[1-9]\d*):[ \t]*(?P<text>.*)$`)
	// briefItem has the groups of the item of a brief: the kind and the serves clause.
	briefItem = regexp.MustCompile(
		`(?s)^D(?P<n>[1-9]\d*) \[(?P<kind>command|file|commit)\] serves (?P<serves>[^:]*):[ \t]*(?P<text>.*)$`)
	outputItem = regexp.MustCompile(`(?s)^D(?P<n>[1-9]\d*): (?P<state>met|not met):[ \t]*(?P<text>.*)$`)
	servesID   = regexp.MustCompile(`^T[1-9]\d*$`)
	listItem   = regexp.MustCompile(`^(?:[-*]|\d+\.)[ \t]+(?P<text>.*)$`)
	searchForm = regexp.MustCompile("(?i)^search:|`(?:git\\s+grep|grep|rg)\\s")
	mustFind   = regexp.MustCompile(`(?i)must\s+find:\s*(?P<place>[^;\n]*)`)
	// saysNone and saysOpen match a value that starts with the word none or open.
	saysNone = regexp.MustCompile(wordStart + "none\\b")
	saysOpen = regexp.MustCompile(wordStart + "open\\b")
)

// wordStart is the start of a value before its first word: a list mark, and
// backticks or stars of bold.
const wordStart = "(?i)^(?:[-*][ \t]+)?[*`]*"

// The names of the groups of the item forms.
const (
	groupN      = "n"
	groupText   = "text"
	groupServes = "serves"
	groupState  = "state"
)

const (
	prefixTask     = "T"
	prefixDone     = "D"
	gatesWord      = "gates"
	notCheckedHead = "## Not checked"
	itemMark       = "- "
	lineEnd        = "\n"
	statusNotMet   = "not met"
	// The forms of an item, for the messages.
	taskForm   = "- T<n>: <condition>, with n from 1 and no leading zero"
	briefForm  = "- D<n> [command|file|commit] serves <T-IDs>: <condition>"
	outputForm = "- D<n>: met: <evidence> or - D<n>: not met: <reason>"
)

// splitLines are the items of a DONE WHEN value and the lines that are not part
// of an item.
type splitLines struct {
	items []string
	stray []string
}

// splitItems splits the value of a DONE WHEN field into items. An item starts
// with "- " and goes on with the lines that start with a blank. A line that is
// neither is stray.
func splitItems(value string) splitLines {
	var out splitLines
	for line := range strings.SplitSeq(value, lineEnd) {
		text, isItem := strings.CutPrefix(line, itemMark)
		switch {
		case strings.TrimSpace(line) == "":
		case isItem:
			out.items = append(out.items, strings.TrimSpace(text))
		case len(out.items) > 0 && (line[0] == ' ' || line[0] == '\t'):
			out.items[len(out.items)-1] += lineEnd + strings.TrimSpace(line)
		default:
			out.stray = append(out.stray, line)
		}
	}
	return out
}

// parsedItem is what a parser reads from one item: the ID (prefix and number,
// empty when the item is not in the form), what is wrong with it, and whether it
// says "not met".
type parsedItem struct {
	prefix string
	number string
	bad    string
	unmet  bool
}

// itemList is the IDs of a list of items, what is wrong with the list, and the
// IDs of the items that say "not met".
type itemList struct {
	ids   []string
	bad   []string
	unmet []string
}

// add records the ID of an item, or that the ID is used twice or is too large
// for an int.
func (l *itemList) add(p parsedItem) {
	id := p.prefix + p.number
	_, err := strconv.Atoi(p.number)
	switch {
	case err != nil:
		l.bad = append(l.bad, id+" is too large")
	case slices.Contains(l.ids, id):
		l.bad = append(l.bad, id+" is used twice")
	default:
	}
	l.ids = append(l.ids, id)
	if p.unmet {
		l.unmet = append(l.unmet, id)
	}
}

// readItems reads the items of value with parse. Each line that is not an item
// is a problem.
func readItems(value string, parse func(item string) parsedItem) itemList {
	var l itemList
	lines := splitItems(value)
	for _, line := range lines.stray {
		l.bad = append(l.bad, fmt.Sprintf("%q is not an item that starts with %q; "+
			"indent each further line of an item, a fenced block too", line, itemMark))
	}
	for _, item := range lines.items {
		p := parse(item)
		if p.number != "" {
			l.add(p)
		}
		if p.bad != "" {
			l.bad = append(l.bad, p.bad)
		}
	}
	return l
}

// matchItem reads item against re: it returns the groups and the parsed item.
// The item has a problem when it is not in form, or when it has no text (noText
// says what it lacks). An item that is not in the form has no ID and no groups.
func matchItem(re *regexp.Regexp, item, form, prefix, noText string) (map[string]string, parsedItem) {
	m := named(re, item)
	if m == nil {
		return nil, parsedItem{bad: fmt.Sprintf("%q is not in the form %s", item, form)}
	}
	p := parsedItem{prefix: prefix, number: m[groupN]}
	if strings.TrimSpace(m[groupText]) == "" {
		p.bad = prefix + p.number + noText
	}
	return m, p
}

// taskItems reads the DONE WHEN of a task brief: items "T<n>: <condition>".
func taskItems(value string) itemList {
	return readItems(value, func(item string) parsedItem {
		_, p := matchItem(taskItem, item, taskForm, prefixTask, " has no condition")
		return p
	})
}

// briefItems reads the DONE WHEN of a brief: items
// "D<n> [<kind>] serves <T-IDs>: <condition>". When taskIDs is not nil, each T
// ID of a serves clause is one of its keys.
func briefItems(value string, taskIDs map[string]bool) itemList {
	return readItems(value, func(item string) parsedItem {
		m, p := matchItem(briefItem, item, briefForm, prefixDone, " has no condition")
		if p.bad == "" {
			p.bad = servesProblem(p.prefix+p.number, m[groupServes], taskIDs)
		}
		return p
	})
}

// servesProblem checks the serves clause of an item: the word gates, or a list
// of T IDs that taskIDs has. It returns "" when the clause is right.
func servesProblem(id, serves string, taskIDs map[string]bool) string {
	serves = strings.TrimSpace(serves)
	if serves == gatesWord {
		return ""
	}
	for part := range strings.SplitSeq(serves, ",") {
		part = strings.TrimSpace(part)
		switch {
		case !servesID.MatchString(part):
			return fmt.Sprintf("%s serves %q, which is not a list of T IDs or the word gates alone", id, serves)
		case taskIDs != nil && !taskIDs[part]:
			return fmt.Sprintf("%s serves %s, which task-brief.md lacks", id, part)
		default:
		}
	}
	return ""
}

// outputItems reads the DONE WHEN of an output file: items
// "D<n>: met: <evidence>" and "D<n>: not met: <reason>".
func outputItems(value string) itemList {
	return readItems(value, func(item string) parsedItem {
		m, p := matchItem(outputItem, item, outputForm, prefixDone, " has no evidence or reason")
		p.unmet = p.bad == "" && m[groupState] == statusNotMet
		return p
	})
}

// isNoneWord reports whether s is a word that says "nothing" and says nothing
// else: none, n/a, na, -, nothing or no, as [bareWord] reads it.
func isNoneWord(s string) bool {
	switch bareWord(s) {
	case "none", "n/a", "na", "-", "nothing", "no":
		return true
	default:
		return false
	}
}

// isOpenWord reports whether s is the word open and nothing else, as [bareWord]
// reads it.
func isOpenWord(s string) bool { return bareWord(s) == "open" }

// bareWord returns s in lower case without the blanks, backticks, stars and a
// final full stop around it, and without the mark of a list item.
func bareWord(s string) string {
	const marks = "*` \t"
	s = strings.TrimSpace(s)
	if item := named(listItem, s); item != nil {
		s = item[groupText]
	}
	s = strings.Trim(strings.TrimSuffix(strings.Trim(s, marks), "."), marks)
	return strings.ToLower(s)
}

// noneProblem returns what is wrong with the word for none of a value, or "". Such
// a word is allowed only in the form "<word>: <reason>", and the reason is not such
// a word itself.
func noneProblem(value string) string {
	if isNoneWord(value) {
		return "is only a word for none"
	}
	word, reason, ok := strings.Cut(value, ":")
	if ok && isNoneWord(word) && (strings.TrimSpace(reason) == "" || isNoneWord(reason)) {
		return "gives no reason after the word for none"
	}
	return ""
}

// namesNothing reports whether s is only a word for none, or starts with none, for
// example "none, the rule is new".
func namesNothing(s string) bool { return isNoneWord(s) || saysNone.MatchString(s) }

// textItem is a list item of a value, or a paragraph outside the list.
type textItem struct {
	number int    // from 1, or 0 for a paragraph
	nested bool   // the mark of the item is indented
	text   string // its lines with no indent, so that a form can match over a line end
}

// textItems splits value into its list items and its paragraphs. Each list mark
// starts an item, also an indented one. A line with no mark goes on with the item
// before it, unless it has no indent and comes after a blank line.
func textItems(value string) []textItem {
	var items []textItem
	count, blank := 0, false // blank: the line before is blank
	for line := range strings.SplitSeq(value, lineEnd) {
		text := strings.TrimSpace(line)
		if text == "" {
			blank = true
			continue
		}
		nested := line[0] == ' ' || line[0] == '\t'
		m := named(listItem, text)
		switch {
		case m != nil:
			count++
			items = append(items, textItem{number: count, nested: nested, text: m[groupText]})
		case len(items) == 0 || blank && !nested:
			items = append(items, textItem{text: text})
		default:
			items[len(items)-1].text += lineEnd + text
		}
		blank = false
	}
	return items
}

// labeled returns the items and paragraphs of value that match label. The nested
// items after one that do not match label are parts of it.
func labeled(value string, label *regexp.Regexp) []textItem {
	var out []textItem
	open := false // the last one can go on
	for _, item := range textItems(value) {
		switch {
		case label.MatchString(item.text):
			out = append(out, item)
			open = true
		case open && item.nested && len(out) > 0:
			out[len(out)-1].text += lineEnd + item.text
		default:
			open = false
		}
	}
	return out
}

// searchProblem returns what is wrong with the searches of a DEPENDENTS value, or
// "". A search is an item or a paragraph that starts with "Search:" or has git grep,
// grep or rg as a command in backticks. Each one names a place that it must find: a
// search with a wrong pattern has no hit and looks like a good one.
func searchProblem(value string) string {
	found := false
	var bad []string // the numbers of the items
	for _, search := range labeled(value, searchForm) {
		if word, _, ok := strings.Cut(search.text, ":"); ok && isNoneWord(word) {
			continue // "none: <reason>" is no search, and it can name a command
		}
		place := named(mustFind, search.text)["place"]
		if place != "" && !namesNothing(place) {
			continue
		}
		found = true
		if search.number > 0 {
			bad = append(bad, strconv.Itoa(search.number))
		}
	}
	if !found {
		return ""
	}
	where := ""
	if len(bad) > 0 {
		where = " in item " + strings.Join(bad, listSep)
	}
	return "has a search" + where + ` that names no place that it must find: add "must find: <place>" to the item`
}

// uncheckedItems returns the number of list items with text in the section
// "## Not checked" of data: a heading line that is exactly that, outside a
// fenced block, up to the next heading line of level 1 or 2. An item whose text
// is a word for none does not count.
func uncheckedItems(data []byte) int {
	count, in := 0, false
	for _, line := range unfenced(Lines(data)).lines {
		if h := groups(headingLine, line); h != nil {
			if len(h[0]) <= roundLevel {
				in = line == notCheckedHead
			}
			continue
		}
		if text := strings.TrimSpace(named(listItem, line)[groupText]); in && text != "" && !isNoneWord(text) {
			count++
		}
	}
	return count
}
