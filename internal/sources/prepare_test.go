// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	fixPatch  = "patches/fix.patch"
	tmpPrefix = ".tmp-"
	filePerm  = 0o644
	execPerm  = 0o755
	modBody   = "x = 1\n"
	licBody   = "license\n"
	srcPrefix = "x: "
	patchBody = "diff --git a/fix.txt b/fix.txt\n--- a/fix.txt\n+++ b/fix.txt\n@@ -1 +1 @@\n-old\n+new\n"
)

// pluginRepo returns a repository with a plugin folder, a root LICENSE, a link
// inside the repository, a script and files to exclude, tagged v1.0.0.
func pluginRepo(t *testing.T, extra map[string]string) string {
	t.Helper()

	files := map[string]string{
		"plugin/a.txt":       "a\n",
		"plugin/run.sh":      "#!/bin/sh\necho hi\n",
		"plugin/lib/te":      "-> ../../pkg",
		"plugin/drop.md":     "drop\n",
		"plugin/dropdir/x":   "x\n",
		"plugin/fix.txt":     "old\n",
		"pkg/mod.py":         modBody,
		"pkg/sub/deep.txt":   "deep\n",
		licFile:              licBody,
		"plugin/lib/sibling": "-> te/mod.py",
	}
	maps.Copy(files, extra)

	return testutil.GitSource(t, files, v100)
}

// libRoot returns a library root that holds the patch file with body.
func libRoot(t *testing.T, body string) string {
	t.Helper()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, filepath.FromSlash(fixPatch)), body)

	return root
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func pluginSpec(url string) sources.Spec {
	return sources.Spec{
		Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackReleases, Tested: v100,
		Path: "plugin", Add: []string{licFile}, Exclude: []string{"drop.md", "dropdir/"},
		Patches: []string{fixPatch},
	}
}

func lockedAt(t *testing.T, url string) sources.Resolved {
	t.Helper()

	return sources.Resolved{Version: v100, Commit: commitOf(t, url, v100)}
}

func TestPrepare(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)
	root := libRoot(t, patchBody)
	f := newFetcher(t)
	s := pluginSpec(url)
	r := lockedAt(t, url)

	dir, err := f.Ensure(t.Context(), s, r, root)
	if err != nil {
		t.Fatal(err)
	}

	hash, err := s.PrepareHash(root)
	if err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(f.CacheDir, "sources", srcName, r.Commit+"-"+hash[:16])
	if dir != want {
		t.Fatalf("dir %s, want %s", dir, want)
	}

	cases := []pathWant{
		{"root folder", ".", "", os.ModeDir | execPerm},
		{"path content", "a.txt", "a\n", filePerm},
		{"script", "run.sh", "#!/bin/sh\necho hi\n", execPerm},
		{"add", licFile, licBody, filePerm},
		{"linked folder", "lib/te/mod.py", modBody, filePerm},
		{"linked subfolder", "lib/te/sub/deep.txt", "deep\n", filePerm},
		{"linked file", "lib/sibling", modBody, filePerm},
		{"link is a folder", "lib/te", "", os.ModeDir | execPerm},
		{"folder", "lib", "", os.ModeDir | execPerm},
		{"patch", "fix.txt", "new\n", filePerm},
		{"exclude file", "drop.md", "", 0},
		{"exclude folder", "dropdir", "", 0},
		{"no .git", ".git", "", 0},
		{"no repository root", "pkg", "", 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkPath(t, dir, c)
		})
	}
}

// pathWant is the expected state of one path of a folder.
type pathWant struct {
	name, path, body string
	mode             os.FileMode // 0 means the path is absent
}

// checkPath checks the mode and, when w.body is set, the content of a path
// of dir.
func checkPath(t *testing.T, dir string, w pathWant) {
	t.Helper()

	p := filepath.Clean(filepath.Join(dir, filepath.FromSlash(w.path)))

	info, err := os.Lstat(p)
	if w.mode == 0 {
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s exists (err %v)", w.path, err)
		}

		return
	}

	if err != nil {
		t.Fatal(err)
	}

	if info.Mode() != w.mode {
		t.Errorf("mode %v, want %v", info.Mode(), w.mode)
	}

	if w.body == "" {
		return
	}

	data, err := os.ReadFile(p)
	if err != nil || string(data) != w.body {
		t.Errorf("content %q (%v), want %q", data, err, w.body)
	}
}

// TestPrepareAddFolders prepares a source whose path is the folder of the
// plugin manifest and whose add takes the manifest, the license and three
// folders, and no other folder of the repository.
func TestPrepareAddFolders(t *testing.T) {
	t.Parallel()

	const (
		manifest = ".claude-plugin/plugin.json"
		market   = ".claude-plugin/marketplace.json"
		script   = "skills/two/find.sh"
	)

	url := testutil.GitSource(t, map[string]string{
		manifest:                 "{}\n",
		market:                   "[]\n",
		licFile:                  licBody,
		"skills/one/SKILL.md":    "one\n",
		"skills/two/SKILL.md":    "two\n",
		script:                   "#!/bin/sh\necho find\n",
		"skills/three/SKILL.md":  "three\n",
		"skills/four/SKILL.md":   "four\n",
		"hooks/hooks.json":       "{}\n",
		"commands/brainstorm.md": "ask\n",
	}, v100)
	s := sources.Spec{
		Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackReleases, Tested: v100,
		Path: ".claude-plugin",
		Add:  []string{manifest, licFile, "skills/one", "skills/two", "skills/three"},
	}

	t.Run("copy", func(t *testing.T) {
		t.Parallel()

		dir, err := newFetcher(t).Ensure(t.Context(), s, lockedAt(t, url), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}

		var got []string

		err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}

			got = append(got, filepath.ToSlash(strings.TrimPrefix(p, dir+string(filepath.Separator))))

			return nil
		})
		if err != nil {
			t.Fatal(err)
		}

		// The two files of the folder path are at the root of the copy, and add
		// puts the manifest at its own place too.
		want := []string{
			manifest, licFile, "marketplace.json", "plugin.json", "skills/one/SKILL.md",
			"skills/three/SKILL.md", "skills/two/SKILL.md", script,
		}

		if !slices.Equal(got, want) {
			t.Errorf("files\n got %q\nwant %q", got, want)
		}

		checkPath(t, dir, pathWant{"script", script, "#!/bin/sh\necho find\n", execPerm})
	})

	t.Run("add matches nothing", func(t *testing.T) {
		t.Parallel()

		gone := s
		gone.Add = []string{manifest, "skills/renamed"}

		dir, err := newFetcher(t).Ensure(t.Context(), gone, lockedAt(t, url), t.TempDir())
		if dir != "" || !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("got %q, %v", dir, err)
		}

		if msg := err.Error(); !strings.HasPrefix(msg, srcName+": ") || !strings.Contains(msg, "skills/renamed") {
			t.Errorf("message %q does not name the source and the entry", msg)
		}
	})
}

func TestPrepareFailures(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		extra    map[string]string
		edit     func(*sources.Spec)
		patch    string
		sentinel error
		as       func(error) bool
		msg      string
	}{
		{
			name: "link outside", extra: map[string]string{"plugin/evil": "-> ../../"},
			sentinel: sources.ErrLink, as: isAs[*sources.LinkError],
			msg: "x: link plugin/evil points outside the repository",
		},
		{
			name: "absolute link", extra: map[string]string{"plugin/abs": "-> /etc"},
			sentinel: sources.ErrLink, as: isAs[*sources.LinkError],
			msg: "x: link plugin/abs points outside the repository",
		},
		{
			name: "link through a link", extra: map[string]string{"plugin/zz": "-> ..", "plugin/b": "-> zz/../outside"},
			sentinel: sources.ErrLink, as: isAs[*sources.LinkError],
			msg: "x: link plugin/b points outside the repository",
		},
		{
			name: "add outside", edit: func(s *sources.Spec) { s.Add = []string{"../x"} },
			sentinel: sources.ErrLink, as: isAs[*sources.LinkError],
			msg: "x: link ../x points outside the repository",
		},
		{
			name: "exclude matches nothing", edit: func(s *sources.Spec) { s.Exclude = []string{"gone.md"} },
			sentinel: sources.ErrExclude, as: isAs[*sources.ExcludeError],
			msg: "x: exclude gone.md matches nothing in v1.0.0",
		},
		{
			name: "exclude folder is a file", edit: func(s *sources.Spec) { s.Exclude = []string{"drop.md/"} },
			sentinel: sources.ErrExclude, as: isAs[*sources.ExcludeError],
			msg: "x: exclude drop.md/ matches nothing in v1.0.0",
		},
		{
			name: "patch does not apply", patch: strings.Replace(patchBody, "-old", "-other", 1),
			sentinel: sources.ErrPatch, as: isAs[*sources.PatchError],
			msg: "x: patch patches/fix.patch does not apply to v1.0.0",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			url := pluginRepo(t, c.extra)
			s := pluginSpec(url)
			if c.edit != nil {
				c.edit(&s)
			}

			root := libRoot(t, cmpOr(c.patch, patchBody))
			f := newFetcher(t)

			_, err := f.Ensure(t.Context(), s, lockedAt(t, url), root)
			if !errors.Is(err, c.sentinel) || !c.as(err) || err.Error() != c.msg {
				t.Fatalf("got %v, want %q", err, c.msg)
			}

			entries, err := os.ReadDir(filepath.Join(f.CacheDir, "sources", srcName))
			if err != nil || len(entries) != 0 {
				t.Errorf("sources folder holds %v (%v), want nothing", entries, err)
			}
		})
	}
}

func TestPrepareLinkCycle(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"-> .", "-> ../plugin", "-> missing"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()

			url := pluginRepo(t, map[string]string{"plugin/loop": target})

			_, err := newFetcher(t).Ensure(t.Context(), pluginSpec(url), lockedAt(t, url), libRoot(t, patchBody))
			if err == nil || !strings.HasPrefix(err.Error(), "x: link plugin/loop ") ||
				errors.Is(err, sources.ErrLink) {
				t.Fatalf("got %v, want an error for the link plugin/loop that is not ErrLink", err)
			}
		})
	}
}

// isAs reports whether errors.As finds a T in err. Each call has its own
// target, so parallel subtests share nothing.
func isAs[T error](err error) bool {
	var target T

	return errors.As(err, &target)
}

// TestPrepareExcludeNotInside gives exclude paths that would remove the
// whole copy or a path outside it.
func TestPrepareExcludeNotInside(t *testing.T) {
	t.Parallel()

	for _, e := range []string{"../LICENSE", ".", "./", "/", "dropdir/.."} {
		t.Run(e, func(t *testing.T) {
			t.Parallel()

			url := pluginRepo(t, nil)
			s := pluginSpec(url)
			s.Exclude = []string{e}

			_, err := newFetcher(t).Ensure(t.Context(), s, lockedAt(t, url), libRoot(t, patchBody))

			ee, ok := errors.AsType[*sources.ExcludeError](err)
			if !ok || !errors.Is(err, sources.ErrExclude) || ee.Kind != sources.ExcludeNotInside ||
				ee.Error() != "x: exclude "+e+" is not a path inside the copy" {
				t.Fatalf("got %v, want a not-inside ExcludeError", err)
			}
		})
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}

	return b
}

func TestPrepareHashFolder(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)
	f := newFetcher(t)
	r := lockedAt(t, url)
	s := pluginSpec(url)

	one, err := f.Ensure(t.Context(), s, r, libRoot(t, patchBody))
	if err != nil {
		t.Fatal(err)
	}

	changed := strings.Replace(patchBody, "+new", "+newer", 1)

	two, err := f.Ensure(t.Context(), s, r, libRoot(t, changed))
	if err != nil {
		t.Fatal(err)
	}

	if one == two || filepath.Dir(one) != filepath.Dir(two) {
		t.Fatalf("folders %s and %s, want two folders of one source", one, two)
	}

	data, err := os.ReadFile(filepath.Clean(filepath.Join(two, "fix.txt")))
	if err != nil || string(data) != "newer\n" {
		t.Errorf("fix.txt %q (%v), want the changed patch", data, err)
	}
}

func TestPrepareDir(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)
	root := libRoot(t, patchBody)
	r := lockedAt(t, url)
	f := newFetcher(t)

	dir, err := f.Dir(pluginSpec(url), r, root)
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(filepath.Join(f.CacheDir, "sources"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Dir wrote the cache: %v", err)
	}

	var nilFetcher *sources.Fetcher

	rel, err := nilFetcher.Dir(pluginSpec(url), r, root)
	if err != nil || filepath.Join(f.CacheDir, rel) != dir {
		t.Errorf("nil fetcher gives %s (%v), want %s under the cache", rel, err, dir)
	}

	_, err = f.Dir(pluginSpec(url), sources.Resolved{Commit: "main"}, root)
	if !errors.Is(err, gitcache.ErrInvalid) {
		t.Errorf("got %v, want gitcache.ErrInvalid", err)
	}

	_, err = f.Dir(pluginSpec(url), r, t.TempDir())
	if err == nil {
		t.Error("missing patch file: no error")
	}
}

func TestPrepareFetchFails(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)
	r := sources.Resolved{Version: v100, Commit: badCommit}

	_, err := newFetcher(t).Ensure(t.Context(), pluginSpec(url), r, libRoot(t, patchBody))
	if err == nil || !strings.HasPrefix(err.Error(), srcName+": ") {
		t.Fatalf("got %v, want a fetch error that names the source", err)
	}
}

func TestPrepareLeftoverTemp(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)
	root := libRoot(t, patchBody)
	f := newFetcher(t)
	s := pluginSpec(url)
	r := lockedAt(t, url)

	dir, err := f.Dir(s, r, root)
	if err != nil {
		t.Fatal(err)
	}

	leftover := filepath.Join(filepath.Dir(dir), tmpPrefix+"killed")
	writeFile(t, filepath.Join(leftover, "half.txt"), "half")

	got, err := f.Ensure(t.Context(), s, r, root)
	if err != nil || got != dir {
		t.Fatalf("got %s (%v), want %s", got, err, dir)
	}

	_, err = os.Stat(filepath.Join(dir, "fix.txt"))
	if err != nil {
		t.Errorf("prepared copy is incomplete: %v", err)
	}
}

func TestPrepareConcurrent(t *testing.T) {
	t.Parallel()

	const workers = 8

	url := pluginRepo(t, nil)
	root := libRoot(t, patchBody)
	f := newFetcher(t)
	s := pluginSpec(url)
	r := lockedAt(t, url)

	start := make(chan struct{})
	type result struct {
		dir string
		err error
	}
	results := make(chan result, workers)

	for range workers {
		go func() {
			<-start
			dir, err := f.Ensure(t.Context(), s, r, root)
			results <- result{dir, err}
		}()
	}

	close(start)

	want, err := f.Dir(s, r, root)
	if err != nil {
		t.Fatal(err)
	}

	for range workers {
		got := <-results
		if got.err != nil || got.dir != want {
			t.Errorf("got %s (%v), want %s", got.dir, got.err, want)
		}
	}

	entries, err := os.ReadDir(filepath.Dir(want))
	if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(want) {
		t.Errorf("source folder holds %v (%v), want only %s", entries, err, filepath.Base(want))
	}
}

// TestPrepareInsideRepository puts the cache inside another git repository:
// git apply must not take that repository for its own.
func TestPrepareInsideRepository(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)
	f := &sources.Fetcher{CacheDir: filepath.Join(testutil.GitSource(t, nil), "cache")}

	dir, err := f.Ensure(t.Context(), pluginSpec(url), lockedAt(t, url), libRoot(t, patchBody))
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "fix.txt")))
	if err != nil || string(data) != "new\n" {
		t.Errorf("fix.txt %q (%v), want the patched content", data, err)
	}
}

func TestPrepareErrors(t *testing.T) {
	t.Parallel()

	gitErr := os.ErrPermission

	cases := []struct {
		name     string
		err      error
		sentinel error
		as       func(error) bool
		msg      string
	}{
		{
			"patch with locked",
			&sources.PatchError{Source: "a", Patch: "p.patch", Version: "v2", Locked: "v1", Err: gitErr},
			sources.ErrPatch, isAs[*sources.PatchError],
			"a: patch p.patch does not apply to v2; pin the source in project.yaml to keep v1",
		},
		{"nil patch", (*sources.PatchError)(nil), sources.ErrPatch, isAs[*sources.PatchError], "patch does not apply"},
		{
			"nil exclude", (*sources.ExcludeError)(nil), sources.ErrExclude, isAs[*sources.ExcludeError],
			"exclude matches nothing",
		},
		{
			"nil link", (*sources.LinkError)(nil), sources.ErrLink, isAs[*sources.LinkError],
			"link points outside the repository",
		},
		{
			"nil checksum", (*sources.ChecksumError)(nil), sources.ErrChecksum, isAs[*sources.ChecksumError],
			"checksum does not match",
		},
		{
			"nil archive", (*sources.ArchiveError)(nil), sources.ErrArchive, isAs[*sources.ArchiveError],
			"unsafe archive entry",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			if !errors.Is(c.err, c.sentinel) || !c.as(c.err) || c.err.Error() != c.msg {
				t.Errorf("is %v, as %v, message %q", errors.Is(c.err, c.sentinel), c.as(c.err), c.err)
			}
		})
	}

	var err error = &sources.PatchError{Err: gitErr}
	if !errors.Is(err, gitErr) {
		t.Error("PatchError does not wrap the error of git")
	}
}

func TestPrepareBadInput(t *testing.T) {
	t.Parallel()

	url := pluginRepo(t, nil)

	cases := []struct {
		name   string
		edit   func(*sources.Spec)
		prefix string
	}{
		{"bad URL", func(s *sources.Spec) { s.URL = "-bad" }, srcPrefix + "gitcache: git URL starts with a dash"},
		{"missing add", func(s *sources.Spec) { s.Add = []string{"NOTICE"} }, srcPrefix},
		{"missing path", func(s *sources.Spec) { s.Path = "gone" }, srcPrefix},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := pluginSpec(url)
			c.edit(&s)

			_, err := newFetcher(t).Ensure(t.Context(), s, lockedAt(t, url), libRoot(t, patchBody))
			if err == nil || !strings.HasPrefix(err.Error(), c.prefix) ||
				c.prefix == srcPrefix && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("got %v, want an error that starts with %q", err, c.prefix)
			}
		})
	}
}
