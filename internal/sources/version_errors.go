// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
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

// PinError reports a pin that names a branch. It matches [ErrPin]. A *PinError
// is safe for concurrent reads.
type PinError struct {
	Source string // Source is the name of the source.
	Ref    string // Ref is the branch name.
}

// Error returns "<source>: pin <ref> is a branch; pin a tag or a commit".
func (e *PinError) Error() string {
	if e == nil {
		return ErrPin.Error()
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
	Name string // Name is the unknown source name.
}

// Error returns "unknown source <name>".
func (e *UnknownSourceError) Error() string {
	if e == nil {
		return ErrUnknownSource.Error()
	}

	return "unknown source " + e.Name
}

// Unwrap returns [ErrUnknownSource].
func (*UnknownSourceError) Unwrap() error { return ErrUnknownSource }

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
