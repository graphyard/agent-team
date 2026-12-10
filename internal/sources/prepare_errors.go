// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
)

// ErrPatch matches a [*PatchError].
var ErrPatch = errors.New("patch does not apply")

// PatchError reports a patch that git apply rejects. It matches [ErrPatch]
// and wraps the error of git. A *PatchError is safe for concurrent reads.
type PatchError struct {
	Source  string // Source is the name of the source.
	Patch   string // Patch is the patch path as declared.
	Version string // Version is the tag, or the commit when there is no tag.
	Locked  string // Locked is the locked version to keep; empty when the caller has none.
	Err     error  // Err is the error of git apply.
}

// Error returns "<source>: patch <patch> does not apply to <version>; pin the
// source in project.yaml to keep <locked>". Without Locked it ends after
// <version>.
func (e *PatchError) Error() string {
	if e == nil {
		return ErrPatch.Error()
	}

	msg := fmt.Sprintf("%s: patch %s does not apply to %s", e.Source, e.Patch, e.Version)
	if e.Locked == "" {
		return msg
	}

	return msg + "; pin the source in project.yaml to keep " + e.Locked
}

// Unwrap returns [ErrPatch] and the error of git.
func (e *PatchError) Unwrap() []error {
	if e == nil || e.Err == nil {
		return []error{ErrPatch}
	}

	return []error{ErrPatch, e.Err}
}

// ErrExclude matches an [*ExcludeError].
var ErrExclude = errors.New("exclude matches nothing")

// ExcludeKind says why an exclude path fails.
type ExcludeKind string

// The exclude kinds. The zero value means [ExcludeNoMatch].
const (
	// ExcludeNoMatch is a path that matches nothing in the prepared copy.
	ExcludeNoMatch ExcludeKind = ""
	// ExcludeNotInside is a path that is not a path inside the prepared
	// copy, for example ".", "a/.." or "../x".
	ExcludeNotInside ExcludeKind = "not-inside"
)

// ExcludeError reports an exclude path that matches nothing in the prepared
// copy, or that is not a path inside it. It matches [ErrExclude]. An
// *ExcludeError is safe for concurrent reads.
type ExcludeError struct {
	Source  string      // Source is the name of the source.
	Path    string      // Path is the exclude path as declared.
	Version string      // Version is the tag, or the commit when there is no tag.
	Kind    ExcludeKind // Kind is [ExcludeNotInside], or the zero value for no match.
}

// Error returns "<source>: exclude <path> matches nothing in <version>", or
// for [ExcludeNotInside] "<source>: exclude <path> is not a path inside the
// copy".
func (e *ExcludeError) Error() string {
	if e == nil {
		return ErrExclude.Error()
	}

	if e.Kind == ExcludeNotInside {
		return fmt.Sprintf("%s: exclude %s is not a path inside the copy", e.Source, e.Path)
	}

	return fmt.Sprintf("%s: exclude %s matches nothing in %s", e.Source, e.Path, e.Version)
}

// Unwrap returns [ErrExclude].
func (*ExcludeError) Unwrap() error { return ErrExclude }

// ErrLink matches a [*LinkError].
var ErrLink = errors.New("link points outside the repository")

// LinkError reports a symbolic link, or a path of the declaration, that
// resolves to a place outside the repository. It matches [ErrLink]. A
// *LinkError is safe for concurrent reads.
type LinkError struct {
	Source string // Source is the name of the source.
	Path   string // Path is the slash path of the link, relative to the repository root.
}

// Error returns "<source>: link <path> points outside the repository".
func (e *LinkError) Error() string {
	if e == nil {
		return ErrLink.Error()
	}

	return fmt.Sprintf("%s: link %s points outside the repository", e.Source, e.Path)
}

// Unwrap returns [ErrLink].
func (*LinkError) Unwrap() error { return ErrLink }
