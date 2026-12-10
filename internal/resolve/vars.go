// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"regexp"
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
// placeholder. Safe for concurrent use.
func PlaceholderVars() Vars {
	return Vars{SessionID: "{{session.id}}", SessionDir: "{{session.dir}}"}
}

// variablePattern matches a variable: a lowercase dotted name in double
// braces, with optional spaces inside the braces.
const variablePattern = `\{\{\s*([a-z][a-z0-9_.]*)\s*\}\}`

// Render replaces each {{name}} in s with vars[name]. Only a lowercase
// dotted name is a variable, so text such as "{{ .Foo }}" stays as it is.
// A name that vars lacks returns an [*UnknownVariableError] that matches
// [ErrUnknownVariable]. A nil vars has no variables. Safe for concurrent use.
func Render(s string, vars map[string]string) (string, error) {
	return renderString(regexp.MustCompile(variablePattern), s, vars)
}

func renderString(re *regexp.Regexp, s string, vars map[string]string) (string, error) {
	var err error
	out := re.ReplaceAllStringFunc(s, func(m string) string {
		name := re.FindStringSubmatch(m)[1]
		v, ok := vars[name]
		if !ok && err == nil {
			err = &UnknownVariableError{Name: name}
		}
		return v
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

// renderValue returns a copy of v with each string rendered.
func renderValue(re *regexp.Regexp, v any, vars map[string]string) (any, error) {
	switch x := v.(type) {
	case string:
		return renderString(re, x, vars)
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			r, err := renderValue(re, e, vars)
			if err != nil {
				return nil, err
			}
			out[k] = r
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			r, err := renderValue(re, e, vars)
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
