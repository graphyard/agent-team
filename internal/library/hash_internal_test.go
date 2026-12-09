// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"testing/fstest"
)

func TestHashFSSortedByFullPath(t *testing.T) {
	t.Parallel()
	// WalkDir visits "a/z" and "a.md" in directory order: "a" then "a.md";
	// sorting full paths puts "a.md" before "a/z" ('.' < '/').
	fsys := fstest.MapFS{
		"a/z":  {Data: []byte("1")},
		"a.md": {Data: []byte("2")},
		"b":    {Data: []byte("3")},
	}
	h := sha256.New()
	_, _ = h.Write([]byte("a.md\x002\x00a/z\x001\x00b\x003\x00"))
	want := "sha256:" + hex.EncodeToString(h.Sum(nil))
	got, err := hashFS(fsys)
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}
