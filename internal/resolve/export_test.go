// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import "github.com/graphyard/agent-team/internal/library"

// ReadRef parses a persona, team or capability reference as the resolver
// does.
func ReadRef(s, defaultLib, dir string) (library.Ref, error) {
	return parseRef(s, defaultLib, dir)
}

// Expand runs the include expander of a new resolver over e. sessionFile is
// the absolute path of the session file, or empty.
func Expand(
	e *Env, sessionFile, text, dir string, lib *library.Library, chain []string,
) (string, []Source, error) {
	return newResolver(e, sessionFile).expand(text, dir, lib, chain)
}

// RenderVars runs the variable renderer of a member over v with the
// variables vals.
func RenderVars(vals map[string]string, v any) (any, error) {
	return renderValue(newVarSet(vals), v)
}

// IncludeMatch is one include of a text: its place and its path.
type IncludeMatch struct {
	Start, End int
	Path       string
}

// IncludeMatches finds the includes of text as the expander does, with the
// same patterns. Text that starts like an include and is not one is an
// [*IncludeSyntaxError] for the file name.
func IncludeMatches(text, name string) ([]IncludeMatch, error) {
	var out []IncludeMatch
	for _, loc := range includeCandidate.FindAllStringIndex(text, -1) {
		m := includeStrict.FindStringSubmatch(text[loc[0]:loc[1]])
		if m == nil {
			return nil, &IncludeSyntaxError{File: name, Text: text[loc[0]:loc[1]]}
		}
		out = append(out, IncludeMatch{Start: loc[0], End: loc[1], Path: m[1]})
	}
	return out, nil
}
