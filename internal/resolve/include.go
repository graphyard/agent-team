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

var (
	// includeCandidate finds each text that starts like an include.
	includeCandidate = regexp.MustCompile(`\{\{\s*include\b[^}\r\n]*\}?\}?`)
	// includeStrict matches a valid include and captures its path.
	includeStrict = regexp.MustCompile(`^\{\{\s*include\s+"([^"\n]+)"\s*\}\}$`)
)

// expandMemo holds the expansion of each fragment that one call of
// [resolver.expand] has finished, by absolute path and library.
type expandMemo map[memoKey]memoEntry

type memoKey struct{ abs, lib string }

type memoEntry struct {
	body string
	srcs []Source
}

// expand replaces each {{include "path"}} in text with the content of the
// fragment, expanded in turn, without its trailing newlines ("\n" and "\r").
// dir is the folder of the file that holds text and lib is the library of
// that file; a nil lib marks a file outside the libraries. chain holds the
// absolute paths of the files that are being expanded, the file that holds
// text last. It returns each fragment that it read, in reading order, once.
// A fragment that several includes reach is read and expanded once.
//
// A path error of [library.IncludeFile], and a read error, is prefixed with
// the display name of the file that has the include. An include of a file in
// chain, also through a symbolic link, is an [*IncludeCycleError]. Text that
// starts like an include and is not one is an [*IncludeSyntaxError]. These
// two errors name their files.
func (r *resolver) expand(text, dir string, lib *library.Library, chain []string) (string, []Source, error) {
	return r.expandMemo(expandMemo{}, text, dir, lib, chain)
}

func (r *resolver) expandMemo(
	memo expandMemo, text, dir string, lib *library.Library, chain []string,
) (string, []Source, error) {
	var (
		out  []string
		srcs []Source
		last int
	)
	self := r.displayName(chain[len(chain)-1])
	for _, loc := range includeCandidate.FindAllStringIndex(text, -1) {
		match := text[loc[0]:loc[1]]
		m := includeStrict.FindStringSubmatch(match)
		if m == nil {
			return "", nil, &IncludeSyntaxError{File: self, Text: match}
		}
		abs, flib, err := library.IncludeFile(m[1], dir, lib, r.env.Libs)
		if err != nil {
			return "", nil, fmt.Errorf(errWrap, self, err)
		}
		if i := indexResolved(chain, abs); i >= 0 {
			names := make([]string, 0, len(chain)-i+1)
			for _, p := range chain[i:] {
				names = append(names, r.displayName(p))
			}
			names = append(names, r.displayName(abs))
			return "", nil, &IncludeCycleError{Chain: names}
		}
		e, err := r.fragment(memo, abs, flib, chain, self)
		if err != nil {
			return "", nil, err
		}
		out = append(out, text[last:loc[0]], e.body)
		last = loc[1]
		srcs = append(srcs, e.srcs...)
	}
	out = append(out, text[last:])
	return strings.Join(out, ""), dedupe(srcs), nil
}

// fragment returns the expansion of the fragment abs of library lib. It
// reads and expands the fragment once for each memo. self is the display name
// of the file that has the include.
func (r *resolver) fragment(
	memo expandMemo, abs string, lib *library.Library, chain []string, self string,
) (memoEntry, error) {
	key := memoKey{abs: abs}
	if lib != nil {
		key.lib = lib.Name
	}
	if e, ok := memo[key]; ok {
		return e, nil
	}
	content, src, err := r.readSource(abs)
	if err != nil {
		return memoEntry{}, fmt.Errorf(errWrap, self, err)
	}
	body, sub, err := r.expandMemo(memo, content, filepath.Dir(abs), lib, append(slices.Clip(chain), abs))
	if err != nil {
		return memoEntry{}, err
	}
	e := memoEntry{body: strings.TrimRight(body, "\r\n"), srcs: append([]Source{src}, sub...)}
	memo[key] = e
	return e, nil
}

// indexResolved returns the index of the first path of chain that is the same
// file as abs, after the symbolic links of both are resolved, or -1.
func indexResolved(chain []string, abs string) int {
	want := resolved(abs)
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
