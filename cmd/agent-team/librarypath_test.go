// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// libraryAt returns a project whose library ext is the repository at the path rel from
// the root of the project, and is written as name in project.yaml. In name, TOP stands
// for the parent of the project. A second project folder is a link in another folder.
func libraryAt(t *testing.T, core fs.FS, rel, name string) fixture {
	t.Helper()
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{root: filepath.Join(top, "project"), cache: t.TempDir(), core: core}
	repo := filepath.Join(f.root, rel)
	write(t, filepath.Join(repo, libraryFile), extLibrary)
	write(t, filepath.Join(repo, "personas", "tester.yaml"), extPersona)
	testutil.Git(t, repo, "init", "-q", "-b", "main")
	testutil.Git(t, repo, "add", "-A")
	testutil.Git(t, repo, "commit", "-q", "-m", "x")
	testutil.Git(t, repo, "tag", "v1")
	f.url = strings.ReplaceAll(name, "TOP", top)
	write(t, f.inProject("project.yaml"), projectWith(f, "v1", ""))
	write(t, f.inProject("teams/dev.yaml"), projectTeam)
	write(t, filepath.Join(f.root, "sub", "file"), "x\n")
	link := filepath.Join(top, "far", "link")
	err = os.Mkdir(filepath.Dir(link), dirPerm)
	if err == nil {
		err = os.Symlink(f.root, link)
	}
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// hide moves the repository dir to another folder.
func hide(t *testing.T, dir string) {
	t.Helper()
	err := os.Rename(dir, filepath.Join(t.TempDir(), "gone"))
	if err != nil {
		t.Fatal(err)
	}
}

// from returns f in the folder dir.
func (f fixture) from(dir string) fixture {
	f.root = dir
	return f
}

// builtLibraries returns the libraries in the manifest of a new session of f.
func builtLibraries(t *testing.T, f fixture) string {
	t.Helper()
	dir := strings.TrimSuffix(f.mustOK(t, nameBuild, teamFlag, devTeam), "\n")
	var m struct {
		Libraries json.RawMessage `json:"libraries"`
	}
	err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, "manifest.json"))), &m)
	if err != nil || !strings.Contains(string(m.Libraries), `"ext"`) {
		t.Fatalf("the manifest has the libraries %s, %v", m.Libraries, err)
	}
	return string(m.Libraries)
}

// cachedLibraries returns the folders of the local repositories in the cache of f.
func cachedLibraries(t *testing.T, f fixture) string {
	t.Helper()
	dirs, err := filepath.Glob(filepath.Join(f.cache, "libs", "local", "*", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("the cache has %v, %v, want a library", dirs, err)
	}
	return strings.Join(dirs, "\n")
}

// firsts holds the first text of each kind.
type firsts map[string]string

// same checks that got is the first text of the kind what, or equal to it.
func (f firsts) same(t *testing.T, what, got string) {
	t.Helper()
	if _, ok := f[what]; !ok {
		f[what] = got
	}
	if got != f[what] {
		t.Errorf("%s:\n%s\nwant the first one\n%s", what, got, f[what])
	}
}

// besideLib is the relative path of a library next to the project.
const besideLib = "../mylib"

// TestLibraryPath checks each form of a local library: it means one folder, one cache
// folder, one lock file and one build from the root of the project, from a subfolder and
// from a link to the project.
func TestLibraryPath(t *testing.T) {
	t.Parallel()
	core := testutil.FixtureCore(t)
	compared := testutil.CountCases(t, 6)
	for name, rel := range map[string]string{
		"./libs/x": "libs/x", besideLib: besideLib, "mylib": "mylib", "../my lib": "../my lib",
		"TOP/mylib": besideLib, "file://TOP/mylib": besideLib,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := libraryAt(t, core, rel, name)
			places := []string{f.root, filepath.Join(f.root, "sub"), filepath.Join(filepath.Dir(f.root), "far", "link")}
			lockFile := f.inProject("agent-team.lock")
			first := firsts{}
			for _, dir := range places {
				f.from(dir).mustOK(t, nameLock)
				first.same(t, "the lock file", readFile(t, lockFile))
				first.same(t, "the cache", cachedLibraries(t, f))
				remove(t, lockFile)
			}
			if !strings.Contains(first["the lock file"], "git: "+f.url+"\n") {
				t.Errorf("the lock file lacks the value as written, %s:\n%s", f.url, first["the lock file"])
			}
			write(t, lockFile, first["the lock file"])
			// The builds find the library in the cache, or they fail.
			hide(t, filepath.Join(f.root, rel))
			for _, dir := range places {
				first.same(t, "the libraries of the build", builtLibraries(t, f.from(dir)))
				f.from(dir).mustOK(t, nameFetch)
				first.same(t, "the cache", cachedLibraries(t, f))
			}
			if built := first["the libraries of the build"]; !strings.Contains(built, `"git": "`+f.url+`"`) {
				t.Errorf("the manifest lacks the value as written, %s:\n%s", f.url, built)
			}
		})
	}
}

// TestLibraryPathErrors checks that an error of a library with a relative path names the
// path as written and its folder, from each folder of the project.
func TestLibraryPathErrors(t *testing.T) {
	t.Parallel()
	core := testutil.FixtureCore(t)
	const both = besideLib + " (REPO)"
	hidden := func(t *testing.T, _ fixture, repo string) {
		t.Helper()
		hide(t, repo)
	}
	tests := map[string]struct {
		spoil func(t *testing.T, f fixture, repo string)
		args  []string
		want  string
	}{
		"no such ref": {func(t *testing.T, f fixture, _ string) {
			t.Helper()
			write(t, f.inProject("project.yaml"), projectWith(f, "nope", ""))
		}, []string{nameLock}, "ext: " + both + ": ref nope not found in REPO"},
		"no such folder": {
			hidden,
			[]string{nameUpdate},
			"ext: " + both + ": git ls-remote -- REPO ",
		},
		"no such folder and an empty cache": {
			hidden,
			[]string{nameBuild},
			"fetch libraries: ext: " + both + ": git clone ",
		},
		"a fetch with an empty cache": {
			hidden,
			[]string{nameFetch},
			"ext: " + both + ": git clone ",
		},
		"another name": {func(t *testing.T, f fixture, _ string) {
			t.Helper()
			text := strings.Replace(projectWith(f, "v1", ""), "name: ext", "name: other", 1)
			write(t, f.inProject("project.yaml"), text)
		}, []string{nameLock}, both + " is library ext, but project.yaml calls it other"},
	}
	compared := testutil.CountCases(t, 5*2)
	for name, tt := range tests {
		for _, sub := range []string{"", "sub"} {
			t.Run(name+"/"+sub, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := libraryAt(t, core, besideLib, besideLib)
				repo := filepath.Join(f.root, besideLib)
				f.mustOK(t, nameLock)
				tt.spoil(t, f, repo)
				spoiled := tree(t, f.root)
				f.cache = t.TempDir()
				want := "agent-team: " + strings.ReplaceAll(tt.want, "REPO", repo)
				r := f.from(filepath.Join(f.root, sub)).exec(tt.args...)
				if r.code != 1 || r.stdout != "" || !strings.HasPrefix(r.stderr, want) {
					t.Errorf("%+v, want exit 1 and %q", r, want)
				}
				if after := tree(t, f.root); !maps.Equal(after, spoiled) {
					t.Errorf("the files are %v, want %v", after, spoiled)
				}
			})
		}
	}
}
