// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import "io/fs"

// CheckWith is [Check] with the listing of the folder.
func CheckWith(
	readDir func(dir string) ([]fs.DirEntry, error), path string, names []string, templates map[string][]byte,
) (*Result, error) {
	return checkListed(path, names, templates, readDir)
}
