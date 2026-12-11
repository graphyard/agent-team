// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
)

// homeIDHexChars is the number of hex digits of the hash in a home id.
const homeIDHexChars = 8

// WorkRoot returns the work root of team: "<dataDir>/work/<home id>/<team>".
// The home id is the base name of root, "-", and the first 8 hex digits of
// the SHA-256 of root, so two projects with a team of one name get different
// roots. In the base name, each character outside [A-Za-z0-9._-] becomes
// "_", so the id is safe in a path and in a glob of a tool rule. root is
// used as given and is not cleaned; callers pass the absolute project root.
// An empty dataDir gives a relative path, "work/<home id>/<team>". An empty
// team gives the folder of the home id itself. The root "/" has the base
// name "/", which becomes "_". It does not touch the file system. Safe for
// concurrent use.
func WorkRoot(dataDir, root, team string) string {
	sum := sha256.Sum256([]byte(root))
	id := safeName(filepath.Base(root)) + "-" + hex.EncodeToString(sum[:])[:homeIDHexChars]
	return filepath.Join(dataDir, "work", id, team)
}

// safeName returns name with each character outside [A-Za-z0-9._-]
// replaced by "_".
func safeName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '_'
	}, name)
}
