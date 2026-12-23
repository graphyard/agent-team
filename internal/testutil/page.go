// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PagePart returns the text of the file page, a path below the root of the
// repository, between start and the next end, or to the end of the page when end is
// empty. It fails tb when start or end is missing, so that a test does not read the
// rest of the page in place of the part.
// The package of the test is two folders below the root.
func PagePart(tb testing.TB, page, start, end string) string {
	tb.Helper()
	data, err := fs.ReadFile(os.DirFS(filepath.Join("..", "..")), page)
	if err != nil {
		tb.Fatalf("read the page: %v", err)
	}
	_, part, found := strings.Cut(string(data), start)
	ends := true
	if end != "" {
		part, _, ends = strings.Cut(part, end)
	}
	if !found || !ends {
		tb.Fatalf("%s has no part from %q to %q", page, start, end)
	}
	return part
}
