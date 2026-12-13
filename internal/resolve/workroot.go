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

// workRootBadChars are the characters that a data folder cannot have:
// ruleBadChars, the comma, and the single quote that quotes the paths of
// the cleanup commands. The work root goes into --allowed-tools, which
// joins its rules with commas; a comma inside a rule was checked to stay in
// one rule only in --disallowed-tools and in settings.json, so the comma
// stays banned.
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
	sum := sha256.Sum256([]byte(root))
	id := safeName(filepath.Base(root)) + "-" + hex.EncodeToString(sum[:])[:homeIDHexChars]
	return filepath.Join(dataDir, "work", id, team)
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
// rule cannot hold".
func (e *WorkRootCharError) Error() string {
	return fmt.Sprintf("data folder %s has the character %q, which a tool rule cannot hold", e.Dir, string(e.Char))
}

// Unwrap returns [ErrWorkRootChar].
func (*WorkRootCharError) Unwrap() error { return ErrWorkRootChar }

// checkRoot returns a [*RootCharError] when a member of t has recipients
// and root has a character of ruleBadChars: the Edit rules that the claude
// package gives that member hold root.
func checkRoot(t *Team, root string) error {
	if !slices.ContainsFunc(t.Members, (*Member).HasRecipients) {
		return nil
	}
	if i := strings.IndexAny(root, ruleBadChars); i >= 0 {
		return &RootCharError{Root: root, Char: rune(root[i])}
	}
	return nil
}

// ErrRootChar is the error when the project root has a character that a
// tool rule cannot hold. [*RootCharError] matches it.
var ErrRootChar = errors.New("bad character in project root")

// RootCharError is the error when the project root Root has the character
// Char, and a member of the team has recipients. The Edit rules of such a
// member hold the project root and the session folder below it, so "*",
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
// rule cannot hold". A nil e returns the text of [ErrRootChar].
func (e *RootCharError) Error() string {
	if e == nil {
		return ErrRootChar.Error()
	}
	return fmt.Sprintf("project root %s has the character %q, which a tool rule cannot hold", e.Root, string(e.Char))
}

// Unwrap returns [ErrRootChar].
func (*RootCharError) Unwrap() error { return ErrRootChar }
