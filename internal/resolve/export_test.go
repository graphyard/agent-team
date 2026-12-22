// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"fmt"

	"github.com/graphyard/agent-team/internal/library"
)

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
	return newResolver(e, sessionFile).expand(includers{}, text, dir, lib, chain)
}

// RenderVars runs the variable renderer of a member over v with the
// variables vals.
func RenderVars(vals map[string]string, v any) (any, error) {
	return renderValue(newVarSet(vals), v)
}

// ProtocolFile is what one protocol file declares and says.
type ProtocolFile struct {
	// Roles holds the needs of each role that the header declares.
	Roles map[string][]string
	// Limits holds each limit that the header sets.
	Limits map[string]int
	// Texts holds the text of each role section.
	Texts map[string]string
}

// ReadProtocol reads the protocol file data, called name in errors.
func ReadProtocol(data, name string) (ProtocolFile, error) {
	f, err := parseProtocol(data, name)
	if err != nil {
		return ProtocolFile{}, err
	}
	return ProtocolFile{Roles: f.roles, Limits: f.limits, Texts: f.texts}, nil
}

// IncludeTarget returns what the include written as spec in the file self, of
// the folder dir of lib, names, as the build takes it: the path of the file, or
// "<path>#<role>" for a role section.
func IncludeTarget(spec, dir string, lib *library.Library, set *library.Set, self string) (string, error) {
	path, _, _ := library.SplitInclude(spec)
	abs, targetLib, err := library.IncludeFile(path, dir, lib, set)
	if err != nil {
		return "", fmt.Errorf("%s: %w", self, err)
	}
	t, err := includeTargetOf(abs, targetLib, spec, self)
	if err != nil {
		return "", err
	}
	return sectionName(t.abs, t.role), nil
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
		spec, err := includeSpec(text[loc[0]:loc[1]], name)
		if err != nil {
			return nil, err
		}
		out = append(out, IncludeMatch{Start: loc[0], End: loc[1], Path: spec})
	}
	return out, nil
}
