// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// CheckWith is [Check] with the listing of the folder.
func CheckWith(
	readDir func(dir string) ([]fs.DirEntry, error), path string, names []string, templates map[string][]byte,
) (*Result, error) {
	return checkListed(path, names, templates, readDir)
}

// TopNames returns the names of the files at the top of a task folder that the
// command reads.
func TopNames() []string { return slices.Sorted(maps.Keys(leadFiles())) }

// ScanWords returns the words that start the names of the other files that the
// command reads.
func ScanWords() []string {
	return strings.Split(scanWords, "|")
}
