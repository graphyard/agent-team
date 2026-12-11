// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import "github.com/graphyard/agent-team/internal/library"

// Expand runs the include expander of a new resolver over e. sessionFile is
// the absolute path of the session file, or empty.
func Expand(
	e *Env, sessionFile, text, dir string, lib *library.Library, chain []string,
) (string, []Source, error) {
	return newResolver(e, sessionFile).expand(text, dir, lib, chain)
}
