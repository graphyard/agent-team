// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"regexp"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
)

// ErrUnknownVariable matches the [*UnknownVariableError] that [Render]
// returns.
var ErrUnknownVariable = errors.New("unknown variable")

// UnknownVariableError reports a {{name}} variable that is not in the set.
// It matches [ErrUnknownVariable]. A *UnknownVariableError is safe for
// concurrent reads.
type UnknownVariableError struct {
	Name string // Name is the variable name without braces.
}

// Error returns "unknown variable {{<name>}}".
func (e *UnknownVariableError) Error() string { return "unknown variable {{" + e.Name + "}}" }

// Unwrap returns [ErrUnknownVariable].
func (*UnknownVariableError) Unwrap() error { return ErrUnknownVariable }

// Vars holds the values of the session variables of a build. The zero value
// gives empty values for session.id and session.dir. A Vars is safe for
// concurrent reads.
type Vars struct {
	// SessionID is the value of {{session.id}}.
	SessionID string
	// SessionDir is the value of {{session.dir}}.
	SessionDir string
}

// PlaceholderVars returns the variables of a resolution that writes no
// session, as explain and validate do: the value of {{session.id}} and of
// {{session.dir}} is the variable itself, so that the output shows the
// placeholder. The run part of each session name is then the hash of the
// literal text {{session.id}}. Safe for concurrent use.
func PlaceholderVars() Vars {
	return Vars{SessionID: "{{session.id}}", SessionDir: "{{session.dir}}"}
}

// variablePattern matches a variable: a lowercase dotted name in double
// braces, with optional spaces inside the braces. Only the name of a source
// after "source." can hold a hyphen, as a source name can.
const variablePattern = `\{\{\s*(source\.[a-z][a-z0-9-]*|[a-z][a-z0-9_.]*)\s*\}\}`

// sourcePrefix starts the name of the variable of a tool source.
const sourcePrefix = "source."

// varSet holds the values of the variables of one member and records the
// names of the variables that a render filled in.
type varSet struct {
	re   *regexp.Regexp
	vals map[string]string
	used map[string]bool // nil records nothing
}

// newVarSet returns a set with the values vals that records the names it
// fills in.
func newVarSet(vals map[string]string) *varSet {
	return &varSet{re: regexp.MustCompile(variablePattern), vals: vals, used: map[string]bool{}}
}

// withSources returns a set with the values of vs, where the source
// variables are only those of the sources of lib. It records into vs.
func (vs *varSet) withSources(lib *library.Library) *varSet {
	vals := make(map[string]string, len(vs.vals))
	for k, v := range vs.vals {
		name, ok := strings.CutPrefix(k, sourcePrefix)
		if _, declared := lib.Sources[name]; ok && !declared {
			continue
		}
		vals[k] = v
	}
	return &varSet{re: vs.re, vals: vals, used: vs.used}
}

// Render replaces each {{name}} in s with vars[name]. A name is a variable
// when it starts with a lowercase letter and holds only lowercase letters,
// digits, "_" and ".", or when it is "source." and a source name, which can
// also hold "-". So text such as "{{ .Foo }}" or "{{issue-number}}" stays as
// it is.
// A name that vars lacks returns an [*UnknownVariableError] that matches
// [ErrUnknownVariable]. A nil vars has no variables. Safe for concurrent use.
func Render(s string, vars map[string]string) (string, error) {
	return renderString(&varSet{re: regexp.MustCompile(variablePattern), vals: vars}, s)
}

func renderString(vs *varSet, s string) (string, error) {
	var err error
	out := vs.re.ReplaceAllStringFunc(s, func(m string) string {
		name := vs.re.FindStringSubmatch(m)[1]
		v, ok := vs.vals[name]
		if !ok && err == nil {
			err = &UnknownVariableError{Name: name}
		}
		if ok && vs.used != nil {
			vs.used[name] = true
		}
		return v
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

// renderValue returns a copy of v with each string rendered.
func renderValue(vs *varSet, v any) (any, error) {
	switch x := v.(type) {
	case string:
		return renderString(vs, x)
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			r, err := renderValue(vs, e)
			if err != nil {
				return nil, err
			}
			out[k] = r
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			r, err := renderValue(vs, e)
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	default:
		return v, nil
	}
}
