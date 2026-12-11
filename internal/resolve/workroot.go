// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
)

// homeIDHexChars is the number of hex digits of the hash in a home id.
const homeIDHexChars = 8

// WorkRoot returns the work root of team: "<dataDir>/work/<home id>/<team>".
// The home id is the base name of root, "-", and the first 8 hex digits of
// the SHA-256 of root, so two projects with a team of one name get different
// roots. root is the absolute project root and is hashed as given. It does
// not touch the file system. An empty team gives the folder of the home id
// itself. The root "/" has the base name "/", and the join removes the
// doubled slash, so the result is "<dataDir>/work/-<hash>/<team>". Safe for
// concurrent use.
func WorkRoot(dataDir, root, team string) string {
	sum := sha256.Sum256([]byte(root))
	id := filepath.Base(root) + "-" + hex.EncodeToString(sum[:])[:homeIDHexChars]
	return filepath.Join(dataDir, "work", id, team)
}
