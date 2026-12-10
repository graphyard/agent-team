// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/version"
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

type failRead struct{ fstest.MapFS }

func (failRead) ReadFile(string) ([]byte, error) { return nil, fs.ErrPermission }

func TestHashFSReadError(t *testing.T) {
	t.Parallel()
	_, err := hashFS(failRead{fstest.MapFS{"a": {Data: []byte("1")}}})
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("err = %v", err)
	}
}

func TestResolvedWithinMissingRoot(t *testing.T) {
	t.Parallel()
	if resolvedWithin(filepath.Join(t.TempDir(), "none"), t.TempDir()) {
		t.Fatal("missing root counted as containing")
	}
	if resolvedWithin(t.TempDir(), filepath.Join(t.TempDir(), "none")) {
		t.Fatal("missing path counted as inside")
	}
}

func TestMaterializeModes(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"library.yaml":           {Data: []byte("name: core\n")},
		"plugins/p/scripts/hook": {Data: []byte("#!/bin/sh\necho hi\n")},
		"plugins/p/lib/tool.py":  {Data: []byte("#!/usr/bin/env python3\n")},
		"plugins/p/lib/mod.py":   {Data: []byte("# a comment\n")},
		"plugins/p/empty":        {Data: []byte{}},
		"plugins/p/one":          {Data: []byte("#")},
	}
	parent := filepath.Join(t.TempDir(), "core")
	dir := filepath.Join(parent, "v-x")
	err := materialize(fsys, parent, dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]fs.FileMode{
		"library.yaml": 0o644, "plugins/p/scripts/hook": 0o755, "plugins/p/lib/tool.py": 0o755,
		"plugins/p/lib/mod.py": 0o644, "plugins/p/empty": 0o644, "plugins/p/one": 0o644,
	}
	for p, mode := range want {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil || info.Mode().Perm() != mode {
			t.Errorf("%s: %v, %v; want mode %v", p, info, err, mode)
		}
	}
}

func TestCoreCacheFormat(t *testing.T) {
	t.Parallel()
	l, err := Core(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`^` + regexp.QuoteMeta(version.Version) + `-[0-9a-f]{16}-` + cacheFormat + `$`)
	if !re.MatchString(filepath.Base(l.Root)) {
		t.Errorf("core cache folder %s does not carry the format tag %s", filepath.Base(l.Root), cacheFormat)
	}
	info, err := os.Stat(filepath.Join(l.Root, "library.yaml"))
	if err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("library.yaml: %v, %v; want mode 0644", info, err)
	}
	want := []string{"plain-english", "tokeneconomizer", "codegraph"}
	if !slices.Equal(l.CoreTools, want) {
		t.Errorf("core tools = %v, want %v", l.CoreTools, want)
	}
}
