// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
)

// ErrIncludeCycle matches the [*IncludeCycleError] for a file that includes
// itself, directly or through other files.
var ErrIncludeCycle = errors.New("include cycle")

// IncludeCycleError reports an include cycle. It matches [ErrIncludeCycle].
// The zero value has an empty chain. A *IncludeCycleError is safe for
// concurrent reads.
type IncludeCycleError struct {
	// Chain holds the display names of the files of the cycle, from the first
	// file of the cycle back to it. A name is "lib:path" for a file of a
	// library, and the absolute path for another file.
	Chain []string
}

// Error returns "include cycle: " and the chain, joined with " -> ".
func (e *IncludeCycleError) Error() string {
	if e == nil {
		return ErrIncludeCycle.Error()
	}
	return "include cycle: " + strings.Join(e.Chain, " -> ")
}

// Unwrap returns [ErrIncludeCycle].
func (*IncludeCycleError) Unwrap() error { return ErrIncludeCycle }

// ErrIncludeSyntax matches the [*IncludeSyntaxError] for an include that is
// not of the form {{include "path"}}.
var ErrIncludeSyntax = errors.New("malformed include")

// IncludeSyntaxError reports text that starts like an include but is not of
// the form {{include "path"}}. It matches [ErrIncludeSyntax]. The zero value
// names no file and no text. A *IncludeSyntaxError is safe for concurrent
// reads.
type IncludeSyntaxError struct {
	File string // File is the display name of the file that has the text.
	Text string // Text is the matched text.
}

// Error returns `<file>: malformed include <text>; write {{include "path"}}`.
func (e *IncludeSyntaxError) Error() string {
	if e == nil {
		return ErrIncludeSyntax.Error()
	}
	return e.File + ": malformed include " + e.Text + `; write {{include "path"}}`
}

// Unwrap returns [ErrIncludeSyntax].
func (*IncludeSyntaxError) Unwrap() error { return ErrIncludeSyntax }

// ErrIncludeRepeat matches the [*IncludeRepeatError] for a fragment or a
// section of a protocol that one prompt text includes more than once.
var ErrIncludeRepeat = errors.New("repeated include")

// IncludeRepeatError reports a fragment or a section of a protocol that the
// includes of one prompt text reach twice, directly or through other files. A
// section has the name "<file>#<role>". It matches
// [ErrIncludeRepeat]. The zero value names no file. A *IncludeRepeatError is
// safe for concurrent reads.
type IncludeRepeatError struct {
	Fragment string // Fragment is the display name of the fragment, as the second include names it.
	// FirstFragment is the display name of the fragment as the first include
	// names it, when it differs from Fragment, for example through a symbolic
	// link. It is empty when both includes name the fragment the same way.
	FirstFragment string
	First         string // First is the display name of the file that has the first include.
	Second        string // Second is the display name of the file that has the second include.
}

// Error returns "<second>: repeated include of <fragment>; <first> includes
// it first". When FirstFragment is set, "(the same file as
// <first fragment>)" follows <fragment>.
func (e *IncludeRepeatError) Error() string {
	if e == nil {
		return ErrIncludeRepeat.Error()
	}
	same := ""
	if e.FirstFragment != "" {
		same = " (the same file as " + e.FirstFragment + ")"
	}
	return e.Second + ": repeated include of " + e.Fragment + same + "; " + e.First + " includes it first"
}

// Unwrap returns [ErrIncludeRepeat].
func (*IncludeRepeatError) Unwrap() error { return ErrIncludeRepeat }

var (
	// includeCandidate finds each text that starts like an include.
	includeCandidate = regexp.MustCompile(`\{\{\s*include\b[^}\r\n]*\}?\}?`)
	// includeStrict matches a valid include and captures its path.
	includeStrict = regexp.MustCompile(`^\{\{\s*include\s+"([^"\n]+)"\s*\}\}$`)
)

// includeSpec returns the path of one include candidate, or an
// [*IncludeSyntaxError] for file if the candidate is not an include.
func includeSpec(candidate, file string) (string, error) {
	m := includeStrict.FindStringSubmatch(candidate)
	if m == nil {
		return "", &IncludeSyntaxError{File: file, Text: candidate}
	}
	return m[1], nil
}

// includeKey is a fragment, or a section of a protocol: the path of the file,
// with its symbolic links resolved, and the role of the section or "".
type includeKey struct{ path, role string }

// includers maps each fragment and section that one call of [resolver.expand]
// includes to its first include.
type includers map[includeKey]firstInclude

// firstInclude holds the display names of a fragment, as its first include
// names it, and of the file that has that include, and the protocol of a
// section.
type firstInclude struct{ fragment, file, protocol string }

// roles returns the roles of the included sections, as "<protocol>#<role>",
// in no order.
func (s includers) roles() []string {
	var roles []string
	for key, first := range s {
		if first.protocol != "" {
			roles = append(roles, sectionName(first.protocol, key.role))
		}
	}
	return roles
}

// expand replaces each {{include "path"}} in text with the content of the
// fragment, and each {{include "path#role"}} of a protocol with the text of
// the section of the role, expanded in turn, without its trailing newlines
// ("\n" and "\r"). An include whose path and role do not name such a text is
// an [*IncludeRoleError], and a protocol file with a defect is an error of
// [parseProtocol]. The files of the protocol of a section merge at its first
// include. seen holds the fragments and sections that were included before,
// and takes each new one.
// dir is the folder of the file that holds text and lib is the library of
// that file; a nil lib marks a file outside the libraries. chain holds the
// absolute paths of the files that are being expanded, the file that holds
// text last. It returns the sources of the included texts, in the order of the
// includes: for each include, the sources that [resolver.fragment] returns.
//
// A path error of [library.IncludeFile], and a read error, is prefixed with
// the display name of the file that has the include. An include of a file in
// chain, also through a symbolic link, is an [*IncludeCycleError]. A second
// include of a fragment, also through other fragments or a symbolic link, is
// an [*IncludeRepeatError]. Text that starts like an include and is not one
// is an [*IncludeSyntaxError]. These three errors name their files.
func (r *resolver) expand(
	seen includers, text, dir string, lib *library.Library, chain []string,
) (string, []Source, error) {
	var (
		out  []string
		srcs []Source
		last int
	)
	self := r.displayName(chain[len(chain)-1])
	for _, loc := range includeCandidate.FindAllStringIndex(text, -1) {
		spec, err := includeSpec(text[loc[0]:loc[1]], self)
		if err != nil {
			return "", nil, err
		}
		path, _, _ := library.SplitInclude(spec)
		abs, flib, err := library.IncludeFile(path, dir, lib, r.env.Libs)
		if err != nil {
			return "", nil, fmt.Errorf(errWrap, self, err)
		}
		target, err := includeTargetOf(abs, flib, spec, self)
		if err != nil {
			return "", nil, err
		}
		key := resolved(abs)
		if i := indexResolved(chain, abs, key); i >= 0 {
			names := make([]string, 0, len(chain)-i+1)
			for _, p := range chain[i:] {
				names = append(names, r.displayName(p))
			}
			names = append(names, r.displayName(abs))
			return "", nil, &IncludeCycleError{Chain: names}
		}
		name := sectionName(r.displayName(abs), target.role)
		ik := includeKey{key, target.role}
		if first, ok := seen[ik]; ok {
			e := &IncludeRepeatError{Fragment: name, First: first.file, Second: self}
			if first.fragment != name {
				e.FirstFragment = first.fragment
			}
			return "", nil, e
		}
		seen[ik] = firstInclude{fragment: name, file: self, protocol: target.protocol}
		body, sub, err := r.fragment(seen, target, chain, self)
		if err != nil {
			return "", nil, err
		}
		out = append(out, text[last:loc[0]], body)
		last = loc[1]
		srcs = append(srcs, sub...)
	}
	out = append(out, text[last:])
	return strings.Join(out, ""), srcs, nil
}

// sectionName returns the name of an included text in error messages: file, or
// "<file>#<role>" for the section of a role. With the name of a protocol as
// file, it gives the form of a role of a member.
func sectionName(file, role string) string {
	if role == "" {
		return file
	}
	return file + "#" + role
}

// fragment reads the file of the target t and expands the includes of its
// text: the whole file, or, for a protocol, the section of the role. It
// returns the text without its trailing newlines, and its sources: the file,
// or for a section those that [resolver.section] returns, and then the sources
// of its includes. self is the display name of the file that has the include.
func (r *resolver) fragment(seen includers, t includeTarget, chain []string, self string) (string, []Source, error) {
	content, srcs, err := r.included(t, self)
	if err != nil {
		return "", nil, err
	}
	body, sub, err := r.expand(seen, content, filepath.Dir(t.abs), t.lib, append(slices.Clip(chain), t.abs))
	if err != nil {
		return "", nil, err
	}
	return strings.TrimRight(body, "\r\n"), append(srcs, sub...), nil
}

// included returns the text of the target t and its sources: the whole file,
// or the section of a role of a protocol. self is the display name of the file
// that has the include.
func (r *resolver) included(t includeTarget, self string) (string, []Source, error) {
	if t.protocol != "" {
		return r.section(t, self)
	}
	content, src, err := r.readSource(t.abs)
	if err != nil {
		return "", nil, fmt.Errorf(errWrap, self, err)
	}
	return content, []Source{src}, nil
}

// indexResolved returns the index of the first path of chain that is the same
// file as abs, after the symbolic links of both are resolved, or -1. want is
// abs with its symbolic links resolved.
func indexResolved(chain []string, abs, want string) int {
	return slices.IndexFunc(chain, func(p string) bool { return p == abs || resolved(p) == want })
}

// resolved returns p with its symbolic links resolved, or p when it cannot.
func resolved(p string) string {
	q, err := filepath.EvalSymlinks(p)
	if err != nil {
		return p
	}
	return q
}

// displayName returns the name of the file abs in error messages: "lib:path"
// inside a library, otherwise the absolute path. It names a layer file the
// same way.
func (r *resolver) displayName(abs string) string {
	if abs != r.sessionFile {
		lib, rel, ok := r.env.Libs.Attribute(abs)
		if ok {
			return lib.Name + ":" + rel
		}
	}
	return abs
}
