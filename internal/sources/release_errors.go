// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
)

// ErrMissingAsset matches a [*MissingAssetError].
var ErrMissingAsset = errors.New("release has no archive for the platform")

// MissingAssetError reports a release whose checksum file has no line for the
// archive of a platform. It matches [ErrMissingAsset]. A *MissingAssetError is
// safe for concurrent reads.
type MissingAssetError struct {
	Source  string // Source is the name of the source.
	Version string // Version is the release tag.
	OS      string // OS is the operating system of the platform.
	Arch    string // Arch is the architecture of the platform.
}

// Error returns "<source>: <version> has no archive for <os>/<arch>".
func (e *MissingAssetError) Error() string {
	if e == nil {
		return ErrMissingAsset.Error()
	}

	return fmt.Sprintf("%s: %s has no archive for %s/%s", e.Source, e.Version, e.OS, e.Arch)
}

// Unwrap returns [ErrMissingAsset].
func (*MissingAssetError) Unwrap() error { return ErrMissingAsset }

// ErrHTTP matches an [*HTTPError].
var ErrHTTP = errors.New("http request failed")

// HTTPError reports a failed request for a release file. It matches
// [ErrHTTP]. A *HTTPError is safe for concurrent reads.
type HTTPError struct {
	Source string // Source is the name of the source.
	URL    string // URL is the requested URL.
	Status int    // Status is the HTTP status code; 0 when no response came.
	Text   string // Text is the status line, or the text of the transport error.
	Err    error  // Err is the transport error; nil for a bad status.
}

// Error returns "<source>: GET <url>: <status line or transport error>".
func (e *HTTPError) Error() string {
	if e == nil {
		return ErrHTTP.Error()
	}

	return fmt.Sprintf("%s: GET %s: %s", e.Source, e.URL, e.Text)
}

// Unwrap returns [ErrHTTP] and the transport error.
func (e *HTTPError) Unwrap() []error {
	if e == nil || e.Err == nil {
		return []error{ErrHTTP}
	}

	return []error{ErrHTTP, e.Err}
}
