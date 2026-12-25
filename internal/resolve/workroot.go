// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// homeIDHexChars is the number of hex digits of the hash in a home id.
const homeIDHexChars = 8

// ruleBadChars are the characters that a path in a tool rule cannot have:
// the glob characters of a rule. A comma inside Edit(...) stays one rule,
// in --disallowed-tools and in settings.json (Claude Code 2.1.346).
const ruleBadChars = "*?[]\\"

// spaced returns the characters of chars with a space between them.
func spaced(chars string) string { return strings.Join(strings.Split(chars, ""), " ") }

// workRootBadChars are the characters that a data folder cannot have:
// ruleBadChars, the comma and the single quote. [WorkRootCharError] gives
// the reasons.
const workRootBadChars = ruleBadChars + ",'"

// WorkRoot returns the work root of team: "<dataDir>/work/<home id>/<team>".
// The home id is the base name of root, "-", and the first 8 hex digits of
// the SHA-256 of root, so two projects with a team of one name get different
// roots. In the base name, each character outside [A-Za-z0-9._-] becomes
// "_", so the id is safe in a path and in a glob of a tool rule. root is
// used as given and is not cleaned; callers pass the absolute project root.
// An empty dataDir gives a relative path, "work/<home id>/<team>". An empty
// team gives the folder of the home id itself. The root "/" has the base
// name "/", which becomes "_". It does not touch the file system. Safe for
// concurrent use.
func WorkRoot(dataDir, root, team string) string {
	id := safeName(filepath.Base(root)) + "-" + shortHash(root, homeIDHexChars)
	return filepath.Join(dataDir, "work", id, team)
}

// shortHash returns the first n hex digits of the SHA-256 of s.
func shortHash(s string, n int) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:n]
}

// safeName returns name with each character outside [A-Za-z0-9._-]
// replaced by "_".
func safeName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '_'
	}, name)
}

// ErrWorkRootChar is the error when the data folder has a character that
// a tool rule cannot hold. [*WorkRootCharError] matches it.
var ErrWorkRootChar = errors.New("bad character in data folder")

// WorkRootCharError is the error when the data folder Dir has the
// character Char. The work root goes into the glob of an Edit rule, so
// "*", "?", "[", "]" and "\" change the meaning of the rule. It also goes
// into the comma-joined --allowed-tools, where a comma inside a rule is
// not known to stay in one rule. A "'" breaks the quoted paths of the
// cleanup commands of the prompt. It matches [ErrWorkRootChar].
// A *WorkRootCharError is safe for concurrent reads.
type WorkRootCharError struct {
	// Dir is the data folder.
	Dir string
	// Char is the first bad character of Dir.
	Char rune
}

// Error returns "data folder <dir> has the character <char>, which a tool
// rule cannot hold", and what to do.
func (e *WorkRootCharError) Error() string {
	return fmt.Sprintf("data folder %s has the character %q, which a tool rule cannot hold: "+
		"set XDG_DATA_HOME to a folder with none of %s", e.Dir, string(e.Char), spaced(workRootBadChars))
}

// Unwrap returns [ErrWorkRootChar].
func (*WorkRootCharError) Unwrap() error { return ErrWorkRootChar }

// rootRule returns the first tool rule of m that holds root, or "" when none
// does. The rules are the allow and deny rules of the persona, then those of
// the capabilities. A rule holds root when root is in its text once each
// occurrence of the work root skip is cut out; skip "" cuts out nothing. A
// nil m has no rule.
func (m *Member) rootRule(root, skip string) string {
	if m == nil || root == "" {
		return ""
	}
	tools := asMap(m.Persona[keyTools])
	for _, rule := range slices.Concat(stringList(tools["allow"]), stringList(tools["deny"]), m.Allow, m.Deny) {
		held := rule
		if skip != "" {
			held = strings.ReplaceAll(rule, skip, "")
		}
		if strings.Contains(held, root) {
			return rule
		}
	}
	return ""
}

// checkRoot returns a [*RootCharError] when root has a character of
// ruleBadChars and a member of t holds root in a rule: the member has
// recipients, whose Edit rules the claude package gives it, or a tool rule
// of its own, for example the main checkout deny of the developer.
func checkRoot(t *Team, root string) error {
	i := strings.IndexAny(root, ruleBadChars)
	if i < 0 {
		return nil
	}
	holds := func(m *Member) bool { return m.HasRecipients() || m.rootRule(root, "") != "" }
	if slices.ContainsFunc(t.Members, holds) {
		return &RootCharError{Root: root, Char: rune(root[i])}
	}
	return nil
}

// ErrWorkRootInRoot is the error when the work root is at or below the
// project root and a member has a tool rule that holds the project root.
// [*WorkRootInRootError] matches it.
var ErrWorkRootInRoot = errors.New("work root inside the project root")

// WorkRootInRootError is the error when the work root WorkRoot is at or below
// the project root Root and the tool rule Rule of the member Member holds
// Root. Such a rule can name the files of the work folder: the main checkout
// deny of the developer does, and the member then cannot write its own files.
// The check does not read the rule, so it also fires for an allow rule. It
// matches [ErrWorkRootInRoot]. The zero value has no names. A
// *WorkRootInRootError is safe for concurrent reads.
type WorkRootInRootError struct {
	// WorkRoot is the work root of the team.
	WorkRoot string
	// Root is the project root.
	Root string
	// Member is the first member, by name, that has Rule.
	Member string
	// Rule is the first tool rule of Member that holds Root.
	Rule string
}

// Error returns "work root <work root> is inside project root <root>, and
// rule <rule> of member <member> holds the project root". A nil e returns the
// text of [ErrWorkRootInRoot].
func (e *WorkRootInRootError) Error() string {
	if e == nil {
		return ErrWorkRootInRoot.Error()
	}
	return fmt.Sprintf("work root %s is inside project root %s, and rule %s of member %s holds the project root",
		e.WorkRoot, e.Root, e.Rule, e.Member)
}

// Unwrap returns [ErrWorkRootInRoot].
func (*WorkRootInRootError) Unwrap() error { return ErrWorkRootInRoot }

// checkWorkRoot returns a [*WorkRootInRootError] when the work root of t is
// at or below root and a member of t has a tool rule that holds root outside
// the work root.
func checkWorkRoot(t *Team, root string) error {
	dir := strings.TrimSuffix(root, string(filepath.Separator))
	if t.WorkRoot != dir && !strings.HasPrefix(t.WorkRoot, dir+string(filepath.Separator)) {
		return nil
	}
	for _, m := range t.Members {
		if rule := m.rootRule(root, t.WorkRoot); rule != "" {
			return &WorkRootInRootError{WorkRoot: t.WorkRoot, Root: root, Member: m.Name, Rule: rule}
		}
	}
	return nil
}

// ErrRootChar is the error when the project root has a character that a
// tool rule cannot hold. [*RootCharError] matches it.
var ErrRootChar = errors.New("bad character in project root")

// RootCharError is the error when the project root Root has the character
// Char, and a member of the team has recipients or a tool rule that holds
// the root. The Edit rules of such a member hold the project root, so "*",
// "?", "[", "]" and "\" change the meaning of the glob. A "," is allowed:
// a comma inside Edit(...) stays one rule (Claude Code 2.1.346). A "'" is
// allowed: no rule gives it a meaning, and the hook command quotes it. It
// matches [ErrRootChar]. The zero value reports an empty root and the
// character 0. A *RootCharError is safe for concurrent reads.
type RootCharError struct {
	// Root is the project root.
	Root string
	// Char is the first bad character of Root.
	Char rune
}

// Error returns "project root <root> has the character <char>, which a tool
// rule cannot hold", and what to do. A nil e returns the text of [ErrRootChar].
func (e *RootCharError) Error() string {
	if e == nil {
		return ErrRootChar.Error()
	}
	return fmt.Sprintf("project root %s has the character %q, which a tool rule cannot hold: "+
		"rename or move the project, so that its path has none of %s", e.Root, string(e.Char), spaced(ruleBadChars))
}

// Unwrap returns [ErrRootChar].
func (*RootCharError) Unwrap() error { return ErrRootChar }
