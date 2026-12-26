// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package locking

import (
	"errors"
	"fmt"

	"github.com/graphyard/agent-team/internal/sources"
)

// ErrNilProject is the error that [Lock] and [Update] return for a nil project.
var ErrNilProject = errors.New("nil project")

// ErrUnknownLibrary matches the [*UnknownLibraryError] that [Update] returns.
var ErrUnknownLibrary = errors.New("unknown library or source")

// ErrNameMismatch matches the [*NameMismatchError] that [Lock] and [Update]
// return.
var ErrNameMismatch = errors.New("library name differs from project.yaml")

// ErrRequires matches the [*RequiresError] that [CheckRequires] returns.
var ErrRequires = errors.New("library requirement not met")

// UnknownLibraryError reports a name that is neither a library of
// project.yaml nor a source of the core library. It matches
// [ErrUnknownLibrary]. A *UnknownLibraryError is safe for concurrent reads.
type UnknownLibraryError struct {
	Name  string   // Name is the unknown name.
	Known []string // Known holds the names that exist; nil is none.
}

// Error returns "unknown library or source <name>. Names: <the known names>".
func (e *UnknownLibraryError) Error() string {
	if e == nil {
		return ErrUnknownLibrary.Error()
	}
	return fmt.Sprintf("%v %s. Names: %s", ErrUnknownLibrary, e.Name, sources.NameList(e.Known))
}

// Unwrap returns [ErrUnknownLibrary].
func (*UnknownLibraryError) Unwrap() error { return ErrUnknownLibrary }

// NameMismatchError reports a library whose library.yaml name differs from
// the name in project.yaml. It matches [ErrNameMismatch]. A
// *NameMismatchError is safe for concurrent reads.
type NameMismatchError struct {
	Git     string // Git is the repository of the library, as [gitcache.Repo] prints it.
	Library string // Library is the name in library.yaml.
	Project string // Project is the name in project.yaml.
}

// Error returns "<git> is library <library>, but project.yaml calls it
// <project>".
func (e *NameMismatchError) Error() string {
	if e == nil {
		return ErrNameMismatch.Error()
	}
	return fmt.Sprintf("%s is library %s, but project.yaml calls it %s", e.Git, e.Library, e.Project)
}

// Unwrap returns [ErrNameMismatch].
func (*NameMismatchError) Unwrap() error { return ErrNameMismatch }

// RequiresKind names the way that a requirement fails.
type RequiresKind string

// The kinds of a [RequiresError].
const (
	// RequiresMissing means that the required library is not in the project.
	RequiresMissing RequiresKind = "missing"
	// RequiresNoVersion means that the required library has no version.
	RequiresNoVersion RequiresKind = "no-version"
	// RequiresTooOld means that the locked version is below the minimum.
	RequiresTooOld RequiresKind = "too-old"
)

// RequiresError reports a requirement that a library does not meet. It
// matches [ErrRequires]. A *RequiresError is safe for concurrent reads.
type RequiresError struct {
	Kind    RequiresKind // Kind tells how the requirement fails.
	Library string       // Library is the library that has the requirement.
	Dep     string       // Dep is the required library.
	Min     string       // Min is the minimum version, without ">=".
	Locked  string       // Locked is the locked version of Dep.
}

// Error returns the message for the kind: "<lib> requires <dep>, which is not
// in project.yaml", "<dep> has no version, but <lib> requires >=<min>" or
// "<lib> requires <dep> >=<min>; locked <dep> is <version>".
func (e *RequiresError) Error() string {
	if e == nil {
		return ErrRequires.Error()
	}
	switch e.Kind {
	case RequiresMissing:
		return fmt.Sprintf("%s requires %s, which is not in project.yaml", e.Library, e.Dep)
	case RequiresNoVersion:
		return fmt.Sprintf("%s has no version, but %s requires >=%s", e.Dep, e.Library, e.Min)
	case RequiresTooOld:
		return fmt.Sprintf("%s requires %s >=%s; locked %s is %s", e.Library, e.Dep, e.Min, e.Dep, e.Locked)
	}
	return ErrRequires.Error()
}

// Unwrap returns [ErrRequires].
func (*RequiresError) Unwrap() error { return ErrRequires }
