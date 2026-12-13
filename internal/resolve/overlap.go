// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// ErrFileOverlap matches the [*FileOverlapError] that [Env.Team] returns.
var ErrFileOverlap = errors.New("overlapping task files")

// FileOverlapError reports an Edit allow rule of one member that also
// matches a task file of another member. It matches [ErrFileOverlap].
// A *FileOverlapError is safe for concurrent reads.
type FileOverlapError struct {
	Member string // Member is the member that has the rule.
	Other  string // Other is the member that the file belongs to.
	Rule   string // Rule is the allow rule, with its variables filled in.
	File   string // File is the path of the file of Other; "*" stands for any name.
}

// Error names both members, the rule and the file, and says why the team is
// refused. On a nil receiver it returns the text of [ErrFileOverlap].
func (e *FileOverlapError) Error() string {
	if e == nil {
		return ErrFileOverlap.Error()
	}
	return fmt.Sprintf("members %s and %s: the allow rule %q of %s also matches %s, a task file of %s, "+
		"so %s can change it without a question; rename one of the two members",
		e.Member, e.Other, e.Rule, e.Member, e.File, e.Other, e.Member)
}

// Unwrap returns [ErrFileOverlap].
func (*FileOverlapError) Unwrap() error { return ErrFileOverlap }

// The parts of a path pattern.
const (
	anyName    = "*"
	anyFolders = "**"
	separator  = "/"
	homePrefix = "~/"
)

// classLen is the length of the shortest character class with a member,
// "[x]", and classMember is the position of its first member.
const (
	classLen    = len("[x]")
	classMember = len("[")
)

// memberRules holds what the overlap check reads of one member: its name and
// its Edit allow rules that name it with {{persona.name}}.
type memberRules struct {
	name  string
	rules []string
}

// ownRules returns the allow rules of the persona that name the member:
// each rule of rendered whose text in written, at the same position, holds
// the variable persona.name. rendered is written with its variables filled
// in.
func ownRules(re *regexp.Regexp, written, rendered map[string]any) []string {
	before := stringList(asMap(written[keyTools])["allow"])
	isName := func(v []string) bool { return v[1] == varPersonaName }
	var out []string
	for i, rule := range stringList(asMap(rendered[keyTools])["allow"]) {
		if i < len(before) && slices.ContainsFunc(re.FindAllStringSubmatch(before[i], -1), isName) {
			out = append(out, rule)
		}
	}
	return out
}

// pathRule is an Edit allow rule with its path pattern, split at "/".
type pathRule struct {
	rule    string
	pattern []string
}

// memberPaths holds the own rules of one member with a path, and its task
// files, each split at "/".
type memberPaths struct {
	name  string
	rules []pathRule
	files [][]string
}

// pathsOf returns the rules and the task files of m. The task files are its
// brief and its report in a task folder of workRoot, and one file of each
// rule that [rulePath] reads with home. An empty workRoot has no brief and
// report files.
func pathsOf(home, workRoot string, wildcard *regexp.Regexp, m memberRules) memberPaths {
	out := memberPaths{name: m.name}
	if workRoot != "" {
		for _, kind := range []string{"brief", "report"} {
			file := []string{workRoot, anyName, kind + "-" + m.name + ".md"}
			out.files = append(out.files, strings.Split(strings.Join(file, separator), separator))
		}
	}
	for _, rule := range m.rules {
		if pattern, ok := rulePath(home, rule); ok {
			out.rules = append(out.rules, pathRule{rule: rule, pattern: pattern})
			out.files = append(out.files, ruleFile(wildcard, pattern))
		}
	}
	return out
}

// overlapOf returns the error for the first rule of m that matches a task
// file of other, or nil.
func overlapOf(m, other memberPaths) *FileOverlapError {
	for _, r := range m.rules {
		for _, file := range other.files {
			if canMatch(r.pattern, file) {
				return &FileOverlapError{
					Member: m.name, Other: other.name, Rule: r.rule, File: strings.Join(file, separator),
				}
			}
		}
	}
	return nil
}

// checkOverlap returns a [*FileOverlapError] when a rule of one member can
// match a task file of another member ([pathsOf]). home is the folder that
// "~/" stands for in a rule, "" when it is not known. It also returns the
// number of ordered pairs of members that it compared.
func checkOverlap(home, workRoot string, members []memberRules) (int, error) {
	// One match is a wildcard or a character class of a path pattern.
	wildcard := regexp.MustCompile(`[*?]|\[[^\]]*\]`)
	paths := make([]memberPaths, 0, len(members))
	for _, m := range members {
		paths = append(paths, pathsOf(home, workRoot, wildcard, m))
	}
	pairs := 0
	for i, m := range paths {
		for j, other := range paths {
			if i == j {
				continue
			}
			pairs++
			err := overlapOf(m, other)
			if err != nil {
				return pairs, err
			}
		}
	}
	return pairs, nil
}

// ruleFile returns one file that the pattern of a member's own rule matches.
// In a name, "*" and "?" become "1", as in the number of a verdict, and a
// character class becomes its first character. A segment "*" or "**" stays:
// it is a task folder, or each file in a folder of the member.
func ruleFile(wildcard *regexp.Regexp, pattern []string) []string {
	out := slices.Clone(pattern)
	for i, s := range out {
		if s == anyName || s == anyFolders {
			continue
		}
		out[i] = wildcard.ReplaceAllStringFunc(s, func(w string) string {
			if len(w) >= classLen && w[classMember] != '!' && w[classMember] != '^' {
				return w[classMember : classMember+1]
			}
			return "1"
		})
	}
	return out
}

// rulePath returns the path pattern of an Edit rule, split at "/", for a
// rule with an absolute path ("//..."), a path in the home folder ("~/..."),
// or a pattern that matches at any depth (no "/", or "**/" first). A "~/"
// rule is read only when home is an absolute path. Another rule ("/..." or
// "dir/...") is relative to the project of the member or to the folder where
// it runs, which the check does not know.
func rulePath(home, rule string) ([]string, bool) {
	p, ok := strings.CutPrefix(rule, "Edit(")
	if !ok {
		return nil, false
	}
	p = strings.TrimSuffix(p, ")")
	switch {
	case strings.HasPrefix(p, "//"):
		p = p[1:]
	case strings.HasPrefix(p, homePrefix):
		if !path.IsAbs(home) {
			return nil, false
		}
		p = strings.TrimSuffix(home, separator) + p[1:]
	case !strings.Contains(p, separator):
		p = anyFolders + separator + p
	case !strings.HasPrefix(p, anyFolders+separator):
		return nil, false
	default:
	}
	// [path.Match] writes a negated class as "[^", not "[!".
	return strings.Split(strings.ReplaceAll(p, "[!", "[^"), separator), true
}

// canMatch reports whether the rule pattern matches the file, both split at
// "/". A segment "**" of either one stands for each run of segments, also an
// empty one, and a segment "*" of the file stands for each name.
func canMatch(rule, file []string) bool {
	switch {
	case len(rule) > 0 && rule[0] == anyFolders:
		return canMatch(rule[1:], file) || len(file) > 0 && canMatch(rule, file[1:])
	case len(file) > 0 && file[0] == anyFolders:
		return canMatch(rule, file[1:]) || len(rule) > 0 && canMatch(rule[1:], file)
	case len(rule) == 0 || len(file) == 0:
		return len(rule) == len(file)
	default:
	}
	ok, err := path.Match(rule[0], file[0])
	return (file[0] == anyName || err == nil && ok) && canMatch(rule[1:], file[1:])
}
