// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrBelowMin matches a [*BelowMinError].
var ErrBelowMin = errors.New("version is below the minimum")

// BelowMinError reports a version that is below the minimum of a source. It
// matches [ErrBelowMin]. A *BelowMinError is safe for concurrent reads.
type BelowMinError struct {
	Source  string // Source is the name of the source.
	Version string // Version is the rejected version.
	Min     string // Min is the minimum version of the declaration.
}

// Error returns "<source>: version <version> is below the minimum <min>".
func (e *BelowMinError) Error() string {
	if e == nil {
		return ErrBelowMin.Error()
	}

	return fmt.Sprintf("%s: version %s is below the minimum %s", e.Source, e.Version, e.Min)
}

// Unwrap returns [ErrBelowMin].
func (*BelowMinError) Unwrap() error { return ErrBelowMin }

// ErrPin matches a [*PinError].
var ErrPin = errors.New("pin is a branch")

// PinError reports a pin that a source does not accept. For a git source it
// names a branch. For a release source it is not a release tag. It matches
// [ErrPin]. A *PinError is safe for concurrent reads.
type PinError struct {
	Source string // Source is the name of the source.
	Ref    string // Ref is the rejected pin.
	Kind   Kind   // Kind is [KindRelease] for a release source; otherwise the zero value.
}

// Error returns "<source>: pin <ref> is a branch; pin a tag or a commit", or
// for [KindRelease] "<source>: pin <ref> is not a release tag; pin a tag".
func (e *PinError) Error() string {
	if e == nil {
		return ErrPin.Error()
	}

	if e.Kind == KindRelease {
		return fmt.Sprintf("%s: pin %s is not a release tag; pin a tag", e.Source, e.Ref)
	}

	return fmt.Sprintf("%s: pin %s is a branch; pin a tag or a commit", e.Source, e.Ref)
}

// Unwrap returns [ErrPin].
func (*PinError) Unwrap() error { return ErrPin }

// ErrUnknownSource matches a [*UnknownSourceError].
var ErrUnknownSource = errors.New("unknown source")

// UnknownSourceError reports a name that no library declares as a source. It
// matches [ErrUnknownSource]. A *UnknownSourceError is safe for concurrent
// reads.
type UnknownSourceError struct {
	Name  string   // Name is the unknown source name.
	Known []string // Known holds the names that the library declares; nil is none.
}

// Error returns "unknown source <name>. Sources: <the known names>".
func (e *UnknownSourceError) Error() string {
	if e == nil {
		return ErrUnknownSource.Error()
	}

	return fmt.Sprintf("%v %s. Sources: %s", ErrUnknownSource, e.Name, NameList(e.Known))
}

// Unwrap returns [ErrUnknownSource].
func (*UnknownSourceError) Unwrap() error { return ErrUnknownSource }

// NameList returns the names for an error about an unknown name: sorted, with
// ", " between them, or "none" when there is no name. It has no limit, because a
// cut list can hide the wanted name. It does not change names. Safe for
// concurrent use.
func NameList(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(slices.Sorted(slices.Values(names)), ", ")
}

// ErrNoVersion matches a [*NoVersionError].
var ErrNoVersion = errors.New("no release tag")

// NoVersionError reports a repository that has no tag with a semver version
// without a pre-release part. It matches [ErrNoVersion]. A *NoVersionError is
// safe for concurrent reads.
type NoVersionError struct {
	Source string // Source is the name of the source.
	URL    string // URL is the repository that was searched.
}

// Error returns "<source>: no release tag in <url>".
func (e *NoVersionError) Error() string {
	if e == nil {
		return ErrNoVersion.Error()
	}

	return fmt.Sprintf("%s: no release tag in %s", e.Source, e.URL)
}

// Unwrap returns [ErrNoVersion].
func (*NoVersionError) Unwrap() error { return ErrNoVersion }

// ErrInvalidVersion matches an [*InvalidVersionError].
var ErrInvalidVersion = errors.New("version is not semver")

// InvalidVersionError reports a version that is empty or is not a semver
// version, where a comparison needs one. It matches [ErrInvalidVersion]. A
// *InvalidVersionError is safe for concurrent reads.
type InvalidVersionError struct {
	Source  string // Source is the name of the source.
	Version string // Version is the rejected version.
}

// Error returns "<source>: version <version> is not a semver version".
func (e *InvalidVersionError) Error() string {
	if e == nil {
		return ErrInvalidVersion.Error()
	}

	return fmt.Sprintf("%s: version %s is not a semver version", e.Source, e.Version)
}

// Unwrap returns [ErrInvalidVersion].
func (*InvalidVersionError) Unwrap() error { return ErrInvalidVersion }
