// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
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
