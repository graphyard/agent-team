// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package library loads libraries, resolves references to their files and
// materializes the embedded core library into the cache.
package library

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// ErrInvalidRef matches the error that [ParseRef] returns for a malformed
// reference.
var ErrInvalidRef = errors.New("invalid library reference")

// Ref names a file path inside a library. The zero value has no library and
// no path; it is not a valid reference. Ref is a plain value, safe for
// concurrent reads.
type Ref struct {
	// Lib is the library name.
	Lib string
	// Path is the slash-separated path inside the library root.
	Path string
}

// String returns the reference as "lib:path".
func (r Ref) String() string { return r.Lib + ":" + r.Path }

// ParseRef parses "lib:path", or "path" when defaultLib is not empty. The path
// is relative to the library root. ParseRef rejects an empty string, an
// absolute path, a ".." element, an empty path element and a missing library.
// The error matches [ErrInvalidRef]. Safe for concurrent use.
func ParseRef(s, defaultLib string) (Ref, error) {
	lib, p := defaultLib, s
	if l, rest, ok := strings.Cut(s, ":"); ok {
		lib, p = l, rest
	}
	switch {
	case lib == "":
		return Ref{}, fmt.Errorf("%w: %q has no library", ErrInvalidRef, s)
	case p == "":
		return Ref{}, fmt.Errorf("%w: %q has an empty path", ErrInvalidRef, s)
	case strings.HasPrefix(p, "/"):
		return Ref{}, fmt.Errorf("%w: %q is an absolute path", ErrInvalidRef, s)
	}
	for e := range strings.SplitSeq(p, "/") {
		switch e {
		case "":
			return Ref{}, fmt.Errorf("%w: %q has an empty element", ErrInvalidRef, s)
		case "..":
			return Ref{}, fmt.Errorf("%w: %q has a .. element", ErrInvalidRef, s)
		}
	}
	return Ref{Lib: lib, Path: path.Clean(p)}, nil
}
