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
)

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
	for line := range strings.SplitSeq(value, "\n") {
		text, isItem := strings.CutPrefix(line, itemMark)
		switch {
		case strings.TrimSpace(line) == "":
		case isItem:
			out.items = append(out.items, strings.TrimSpace(text))
		case len(out.items) > 0 && (line[0] == ' ' || line[0] == '\t'):
			out.items[len(out.items)-1] += "\n" + strings.TrimSpace(line)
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
		l.bad = append(l.bad, fmt.Sprintf("%q is not an item that starts with %q", line, itemMark))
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

// notInForm is the parsedItem of an item that does not match its form.
func notInForm(item, form string) parsedItem {
	return parsedItem{bad: fmt.Sprintf("%q is not in the form %s", item, form)}
}

// taskItems reads the DONE WHEN of a task brief: items "T<n>: <condition>".
func taskItems(value string) itemList {
	return readItems(value, func(item string) parsedItem {
		m := named(taskItem, item)
		switch {
		case m == nil:
			return notInForm(item, taskForm)
		case strings.TrimSpace(m[groupText]) == "":
			return parsedItem{prefix: prefixTask, number: m[groupN], bad: prefixTask + m[groupN] + " has no condition"}
		default:
			return parsedItem{prefix: prefixTask, number: m[groupN]}
		}
	})
}

// briefItems reads the DONE WHEN of a brief: items
// "D<n> [<kind>] serves <T-IDs>: <condition>". When taskIDs is not nil, each T
// ID of a serves clause is one of its keys.
func briefItems(value string, taskIDs map[string]bool) itemList {
	return readItems(value, func(item string) parsedItem {
		m := named(briefItem, item)
		id := prefixDone + m[groupN]
		switch {
		case m == nil:
			return notInForm(item, briefForm)
		case strings.TrimSpace(m[groupText]) == "":
			return parsedItem{prefix: prefixDone, number: m[groupN], bad: id + " has no condition"}
		default:
			return parsedItem{prefix: prefixDone, number: m[groupN], bad: servesProblem(id, m[groupServes], taskIDs)}
		}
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
		m := named(outputItem, item)
		switch {
		case m == nil:
			return notInForm(item, outputForm)
		case strings.TrimSpace(m[groupText]) == "":
			id := prefixDone + m[groupN]
			return parsedItem{prefix: prefixDone, number: m[groupN], bad: id + " has no evidence or reason"}
		default:
			return parsedItem{prefix: prefixDone, number: m[groupN], unmet: m[groupState] == statusNotMet}
		}
	})
}

// isNoneWord reports whether s is a word that says "nothing" and says nothing
// else: none, n/a, na, -, nothing or no, in any case, with blanks and a final
// full stop around it.
func isNoneWord(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSpace(strings.TrimSuffix(s, "."))
	switch s {
	case "none", "n/a", "na", "-", "nothing", "no":
		return true
	default:
		return false
	}
}

// dependentsProblem returns what is wrong with a DEPENDENTS value, or "". A word
// for none is allowed only in the form "<word>: <reason>", and the reason is
// not such a word itself.
func dependentsProblem(value string) string {
	const hint = `: write what depends on each thing that the change touches, or "none: <reason>"`
	if isNoneWord(value) {
		return "is only a word for none" + hint
	}
	word, reason, ok := strings.Cut(value, ":")
	if ok && isNoneWord(word) && (strings.TrimSpace(reason) == "" || isNoneWord(reason)) {
		return "gives no reason after the word for none" + hint
	}
	return ""
}

// uncheckedItems returns the number of list items with text in the section
// "## Not checked" of data: a heading line that is exactly that, outside a
// fenced block, up to the next heading line of level 1 or 2. An item whose text
// is a word for none does not count.
func uncheckedItems(data []byte) int {
	count, in, fenced := 0, false, false
	for raw := range strings.SplitSeq(string(data), "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if isFence(line) {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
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
