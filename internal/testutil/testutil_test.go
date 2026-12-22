// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

func write(t *testing.T, dir, rel, content string) {
	t.Helper()

	path := filepath.Join(dir, rel)

	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

// pinnedCommit is the hash of the fixture of TestGitRepoStableHash. It must not
// depend on the environment of the caller.
const pinnedCommit = "c05b26b324cad1d931c7262be9e1eaa377b86522"

func TestGitRepoStableHash(t *testing.T) {
	t.Parallel()

	src := t.TempDir()
	write(t, src, "a/b.txt", "hello")

	url1, c1 := testutil.GitRepo(t, src)
	_, c2 := testutil.GitRepo(t, src)

	if c1 != pinnedCommit {
		t.Fatalf("fixture hash changed: got %s; want %s", c1, pinnedCommit)
	}

	if c1 != c2 || len(c1) != 40 || !strings.HasPrefix(url1, "file://") {
		t.Fatalf("got %q %q %q", url1, c1, c2)
	}

	c3 := testutil.Commit(t, url1, map[string]string{"x/y.txt": "y"})
	if c3 == c1 {
		t.Fatal("Commit must make a new commit")
	}

	testutil.Tag(t, url1, "v1")
	testutil.Branch(t, url1, "b")
}

func TestAssertGoldenTree(t *testing.T) {
	t.Parallel()

	want := t.TempDir()
	write(t, want, "same.txt", "PLACE")
	write(t, want, "diff.txt", "one")
	write(t, want, "missing.txt", "m")

	got := t.TempDir()
	write(t, got, "same.txt", "/real/path")
	write(t, got, "diff.txt", "two")
	write(t, got, "extra.txt", "e")

	rec := &recorder{}
	testutil.AssertGoldenTree(rec, want, got, map[string]string{"/real/path": "PLACE"})

	for _, w := range []string{"missing: missing.txt", "extra: extra.txt", "differs: diff.txt"} {
		if !strings.Contains(strings.Join(rec.errors, "\n"), w) {
			t.Errorf("message lacks %q: %s", w, strings.Join(rec.errors, "\n"))
		}
	}

	if strings.Contains(strings.Join(rec.errors, "\n"), "same.txt") {
		t.Errorf("same.txt must match after replacement: %s", strings.Join(rec.errors, "\n"))
	}

	ok := &recorder{}
	testutil.AssertGoldenTree(ok, got, got, nil)

	if len(ok.errors) != 0 {
		t.Errorf("equal trees must pass: %s", ok.errors)
	}

	copied := t.TempDir()
	testutil.CopyTree(t, got, copied)
	testutil.AssertGoldenTree(t, got, copied, nil)
}

func TestAssertGoldenTreeUpdate(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	t.Setenv("AGENT_TEAM_UPDATE_GOLDEN", "1")

	want := t.TempDir()
	write(t, want, "stale.txt", "x")

	got := t.TempDir()
	write(t, got, "sub/b.txt", "/real")

	testutil.AssertGoldenTree(t, want, got, map[string]string{"/real": "R"})

	data, err := os.ReadFile(filepath.Join(want, "sub", "b.txt")) //nolint:gosec // test path
	if err != nil || string(data) != "R" {
		t.Fatalf("got %q, %v", data, err)
	}

	_, err = os.Stat(filepath.Join(want, "stale.txt"))
	if !os.IsNotExist(err) {
		t.Fatalf("stale file must go: %v", err)
	}
}
