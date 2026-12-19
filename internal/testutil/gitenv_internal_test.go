// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// caller is a repository that stands for the one of the caller of a test run:
// a main worktree and a linked worktree, with a hook and a template folder
// that write into the main worktree when a git command runs them.
type caller struct {
	root, linked, hooks, template string
}

// newCaller makes a caller repository in temporary folders of t.
func newCaller(t *testing.T) caller {
	t.Helper()

	src := t.TempDir()

	err := writeFile(filepath.Join(src, "own.txt"), []byte("own\n"))
	if err != nil {
		t.Fatal(err)
	}

	url, _ := GitRepo(t, src)
	c := caller{
		root: repoDir(t, url), linked: filepath.Join(t.TempDir(), "linked"),
		hooks: t.TempDir(), template: t.TempDir(),
	}
	hook := "#!/bin/sh\n: >'" + filepath.Join(c.root, "hook-ran") + "'\n"

	for _, path := range []string{
		filepath.Join(c.hooks, "pre-commit"), filepath.Join(c.template, "hooks", "pre-commit"),
	} {
		err = writeFile(path, []byte(hook))
		if err == nil {
			err = os.Chmod(path, 0o700) //nolint:gosec // git runs a hook only when it is executable
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	git(t, c.root, "config", "core.hooksPath", c.hooks)
	git(t, c.root, "worktree", "add", "-q", "-b", "linked", c.linked)

	return c
}

// snapshot returns the content of each file of the caller repository: its
// config, refs, HEAD, index, reflogs, objects and worktree files.
func (c caller) snapshot(t *testing.T) map[string][]byte {
	t.Helper()

	files := map[string][]byte{}

	// readTree skips a .git folder below its root, so the .git folder is a
	// root of its own.
	for _, root := range []string{c.root, filepath.Join(c.root, ".git"), c.linked} {
		tree, err := readTree(root)
		if err != nil {
			t.Fatal(err)
		}

		for rel, data := range tree {
			files[filepath.Join(root, rel)] = data
		}
	}

	return files
}

// fixtures uses each git helper of the package and returns the hashes of the
// commits that it made. The hashes show the files that the commits hold.
func fixtures(t *testing.T) []string {
	t.Helper()

	src := t.TempDir()

	err := writeFile(filepath.Join(src, "a.txt"), []byte("a\n"))
	if err != nil {
		t.Fatal(err)
	}

	url, first := GitRepo(t, src)
	Tag(t, url, "v9")
	Branch(t, url, "other")
	second := Commit(t, url, map[string]string{"b.txt": "b\n"})
	source := GitSource(t, map[string]string{"c.txt": "c\n"}, "v1")

	return []string{first, second, Commit(t, filePrefix+source, nil)}
}

// TestFixturesIgnoreCallerRepository sets each GIT_ variable that can move a
// git command of a fixture to the repository of the caller, or make it run a
// hook. The fixtures must get the same hashes, and no file of the repository of
// the caller may change.
//
// Not parallel: t.Setenv changes the environment.
func TestFixturesIgnoreCallerRepository(t *testing.T) {
	dotGit := func(c caller, names ...string) string {
		return filepath.Join(append([]string{c.root, ".git"}, names...)...)
	}
	one := func(name string, value func(c caller) string) func(caller) map[string]string {
		return func(c caller) map[string]string { return map[string]string{name: value(c)} }
	}

	cases := []struct {
		name string
		env  func(c caller) map[string]string
	}{
		{"git dir", one("GIT_DIR", func(c caller) string { return dotGit(c) })},
		// Each folder of t.TempDir has the same parent, so the path leads to
		// the caller from the folder of each fixture.
		{"relative git dir", one("GIT_DIR", func(c caller) string {
			return filepath.Join("..", filepath.Base(c.root), ".git")
		})},
		{"empty git dir", one("GIT_DIR", func(caller) string { return "" })},
		{"work tree", one("GIT_WORK_TREE", func(c caller) string { return c.root })},
		{"index file", one("GIT_INDEX_FILE", func(c caller) string { return dotGit(c, "index") })},
		{"object directory", one("GIT_OBJECT_DIRECTORY", func(c caller) string { return dotGit(c, "objects") })},
		{"common directory", one("GIT_COMMON_DIR", func(c caller) string { return dotGit(c) })},
		{"template directory", one("GIT_TEMPLATE_DIR", func(c caller) string { return c.template })},
		{"config parameters", one("GIT_CONFIG_PARAMETERS", func(c caller) string {
			return "'core.hooksPath'='" + c.hooks + "'"
		})},
		{"config count", func(c caller) map[string]string {
			return map[string]string{
				"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "core.hooksPath", "GIT_CONFIG_VALUE_0": c.hooks,
			}
		}},
		{"linked worktree", func(c caller) map[string]string {
			dir := dotGit(c, "worktrees", "linked")

			return map[string]string{
				"GIT_DIR": dir, "GIT_WORK_TREE": c.linked, "GIT_INDEX_FILE": filepath.Join(dir, "index"),
			}
		}},
	}
	want := fixtures(t)
	compared := CountCases(t, 11)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newCaller(t)
			before := c.snapshot(t)

			for name, value := range tc.env(c) {
				t.Setenv(name, value)
			}

			got := fixtures(t)
			after := c.snapshot(t)

			compared()

			if !slices.Equal(got, want) {
				t.Errorf("fixture hashes = %v, want %v", got, want)
			}

			for _, problem := range compareTrees(before, after) {
				// The lines after the first hold the bytes of a git file.
				line, _, _ := strings.Cut(problem, "\n")
				t.Errorf("the repository of the caller changed: %s", line)
			}
		})
	}
}

// TestWithoutGitVars checks which entries of an environment the filter of the
// git commands of the tests keeps.
func TestWithoutGitVars(t *testing.T) {
	t.Parallel()

	kept := []string{"PATH=/bin", "GIT=1", "GITHUB_TOKEN=x", "git_dir=/v", "X=GIT_DIR=/v", "LC_ALL=C"}
	dropped := []string{
		"GIT_DIR=/v/.git", "GIT_DIR=../v/.git", "GIT_DIR=", "GIT_DIR", "GIT_WORK_TREE=/v", "GIT_INDEX_FILE=/v/i",
		"GIT_OBJECT_DIRECTORY=/o", "GIT_COMMON_DIR=/c", "GIT_NAMESPACE=n", "GIT_TEMPLATE_DIR=/t",
		"GIT_CONFIG_PARAMETERS='core.bare'='true'", "GIT_CONFIG_PARAMETERS=", "GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=core.hooksPath", "GIT_CONFIG_VALUE_0=/h", "GIT_SSH_COMMAND=ssh",
	}

	cases := []struct {
		name          string
		environ, want []string
	}{
		{"nil", nil, nil},
		{"nothing to drop", kept, kept},
		{"each GIT_ variable", slices.Concat(dropped, kept, dropped), kept},
	}
	compared := CountCases(t, 3)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			environ := slices.Clone(tc.environ)
			got := WithoutGitVars(environ)

			compared()

			if !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Errorf("WithoutGitVars = %q, want %q", got, tc.want)
			}

			if !slices.Equal(environ, tc.environ) {
				t.Errorf("WithoutGitVars changed its input to %q", environ)
			}
		})
	}
}
