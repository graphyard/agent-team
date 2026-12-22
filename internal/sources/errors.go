// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
	"strings"
)

// ErrPatchPath matches the [*PatchPathError] that [Spec.PrepareHash] returns.
var ErrPatchPath = errors.New("patch path leaves the library")

// PatchPathError reports a patch path that is absolute or that leaves the
// library folder. It matches [ErrPatchPath]. A *PatchPathError is safe for
// concurrent reads.
type PatchPathError struct {
	Source string // Source is the name of the source.
	Patch  string // Patch is the patch path as declared.
}

// Error returns "<source>: patch <patch> is not a path inside the library".
func (e *PatchPathError) Error() string {
	if e == nil {
		return ErrPatchPath.Error()
	}
	return fmt.Sprintf("%s: patch %s is not a path inside the library", e.Source, e.Patch)
}

// Unwrap returns [ErrPatchPath].
func (*PatchPathError) Unwrap() error { return ErrPatchPath }

// ErrIncompleteRelease matches an [*IncompleteReleaseError].
var ErrIncompleteRelease = errors.New("no complete release")

// IncompleteReleaseError reports that [Fetcher.Newest] found no complete
// release in the newest release tags that it tried. A release is not complete
// when its checksum file is missing or has no line for a platform. It matches
// [ErrIncompleteRelease]. An *IncompleteReleaseError is safe for concurrent
// reads.
type IncompleteReleaseError struct {
	Source   string   // Source is the name of the source.
	Versions []string // Versions lists the tags that were tried, newest first.
}

// Error returns "<source>: no complete release in <version>, <version>, ...".
func (e *IncompleteReleaseError) Error() string {
	if e == nil {
		return ErrIncompleteRelease.Error()
	}

	return fmt.Sprintf("%s: no complete release in %s", e.Source, strings.Join(e.Versions, ", "))
}

// Unwrap returns [ErrIncompleteRelease].
func (*IncompleteReleaseError) Unwrap() error { return ErrIncompleteRelease }
