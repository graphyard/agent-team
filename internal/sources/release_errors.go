// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"errors"
	"fmt"
)

// ErrMissingAsset matches a [*MissingAssetError].
var ErrMissingAsset = errors.New("release has no archive for the platform")

// MissingAssetError reports a release that has no archive for a platform: the
// checksum file has no line for it, or the declaration or the lock has no
// entry for it. It matches [ErrMissingAsset]. A *MissingAssetError is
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

// ErrMalformedChecksum matches a [*MalformedChecksumError].
var ErrMalformedChecksum = errors.New("checksum is not a SHA-256")

// MalformedChecksumError reports a checksum line whose hash is not 64 lowercase hex
// characters. It matches [ErrMalformedChecksum]. A *MalformedChecksumError is safe for
// concurrent reads.
type MalformedChecksumError struct {
	Source string // Source is the name of the source.
	Asset  string // Asset is the archive name of the line.
	URL    string // URL is the checksum file.
}

// Error returns "<source>: checksum of <asset> in <url> is not a SHA-256 in
// hex".
func (e *MalformedChecksumError) Error() string {
	if e == nil {
		return ErrMalformedChecksum.Error()
	}

	return fmt.Sprintf("%s: checksum of %s in %s is not a SHA-256 in hex", e.Source, e.Asset, e.URL)
}

// Unwrap returns [ErrMalformedChecksum].
func (*MalformedChecksumError) Unwrap() error { return ErrMalformedChecksum }

// ErrChecksum matches a [*ChecksumError].
var ErrChecksum = errors.New("checksum does not match")

// ChecksumError reports a downloaded archive whose SHA-256 differs from the
// locked one. It matches [ErrChecksum]. A *ChecksumError is safe for
// concurrent reads.
type ChecksumError struct {
	Source string // Source is the name of the source.
	Asset  string // Asset is the archive name.
	Got    string // Got is the SHA-256 hex of the download.
	Want   string // Want is the locked SHA-256 hex.
}

// Error returns "<source>: checksum of <asset> is <got>, want <want>".
func (e *ChecksumError) Error() string {
	if e == nil {
		return ErrChecksum.Error()
	}

	return fmt.Sprintf("%s: checksum of %s is %s, want %s", e.Source, e.Asset, e.Got, e.Want)
}

// Unwrap returns [ErrChecksum].
func (*ChecksumError) Unwrap() error { return ErrChecksum }

// ErrArchive matches an [*ArchiveError].
var ErrArchive = errors.New("unsafe archive entry")

// ArchiveError reports an archive entry that unpacking refuses: an absolute
// path, a ".." part, a link that points outside the folder, an entry with
// fewer folders than strip, a type other than a file, a folder or a
// symbolic link, or a file that makes the unpacked size too large. It
// matches [ErrArchive]. An *ArchiveError is safe for concurrent reads.
type ArchiveError struct {
	Source string // Source is the name of the source.
	Asset  string // Asset is the archive name.
	Entry  string // Entry is the name of the entry in the archive.
	Reason string // Reason says why the entry is refused, for example "has a .. part".
}

// Error returns "<source>: archive <asset>: entry <entry> <reason>".
func (e *ArchiveError) Error() string {
	if e == nil {
		return ErrArchive.Error()
	}

	return fmt.Sprintf("%s: archive %s: entry %s %s", e.Source, e.Asset, e.Entry, e.Reason)
}

// Unwrap returns [ErrArchive].
func (*ArchiveError) Unwrap() error { return ErrArchive }
