// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The parts of the fixture that the tests name.
const (
	fragmentX     = "fragments/x.md"
	fromLib       = "lib"
	fromSession   = "session"
	fromPersonas  = "personas"
	fromFragments = "fragments"
)

// caseFixture is a library "a" and the folder of a session file on a disk that
// ignores case.
type caseFixture struct {
	lib     *library.Library
	set     *library.Set
	session string // the folder of the session file
}

// newCaseFixture makes the fixture: the library holds fragments/x.md and
// personas/p.yaml, and the folder that holds the session folder holds
// shared/x.md.
func newCaseFixture(t *testing.T) caseFixture {
	t.Helper()
	lib := mkLib(t, "a", fragmentX, "personas/p.yaml")
	top := t.TempDir()
	session := filepath.Join(top, fromSession)
	write(t, filepath.Join(session, "notes", "n.md"), "n")
	write(t, filepath.Join(top, "shared", "x.md"), "x")
	at := func(root string, p ...string) string { return filepath.Join(root, filepath.Join(p...)) }
	list := testutil.IgnoreCase(t,
		at(lib.Root, "FRAGMENTS"), at(lib.Root, fromFragments, "X.md"), at(lib.Root, fromPersonas, "P.yaml"),
		at(session, "NOTES"), at(session, "notes", "N.md"), at(top, "SHARED"), at(top, "shared", "X.md"))
	return caseFixture{lib: lib, set: mustSet(t, lib).WithReadDir(list), session: session}
}

// TestSetFileExact checks that File finds a file only by the names on the
// disk, also on a disk that ignores case, with the error of a missing file.
func TestSetFileExact(t *testing.T) {
	t.Parallel()
	cases := []struct {
		path  string
		found bool
	}{
		{"fragments/x", true},
		{fragmentX, true},
		{"fragments/X", false},
		{"fragments/X.md", false},
		{"FRAGMENTS/x.md", false},
		{"FRAGMENTS/X.md", false},
	}
	compared := testutil.CountCases(t, 6)
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			compared()
			f := newCaseFixture(t)
			ref := library.Ref{Lib: "a", Path: tc.path}
			abs, lib, err := f.set.File(ref, ".md")
			if tc.found {
				want := filepath.Join(f.lib.Root, fromFragments, "x.md")
				if err != nil || abs != want || lib != f.lib {
					t.Fatalf("File = %q, %v, %v; want %q", abs, lib, err, want)
				}
				return
			}
			want := ref.String() + " not found"
			if abs != "" || lib != nil || !errors.Is(err, library.ErrNotFound) || err.Error() != want {
				t.Fatalf("File = %q, %v, %v; want %q", abs, lib, err, want)
			}
		})
	}
}

// TestIncludeFileExact checks that IncludeFile compares the names of the
// cleaned path with the names on the disk: from the root of a library, or, for
// a spec of a session file that names no library, from the folder of that file,
// also after "..".
func TestIncludeFileExact(t *testing.T) {
	t.Parallel()
	type result struct {
		spec, from string
		found      bool
	}
	cases := []result{
		{fragmentX, fromLib, true},
		{"fragments/X.md", fromLib, false},
		{"FRAGMENTS/x.md", fromLib, false},
		{"FRAGMENTS/X.md", fromLib, false},
		{"a:fragments/x.md", fromSession, true},
		{"a:fragments/X.md", fromSession, false},
		{"a:FRAGMENTS/x.md", fromSession, false},
		{"./x.md", fromFragments, true},
		{"./X.md", fromFragments, false},
		{"../fragments/x.md", fromPersonas, true},
		{"../FRAGMENTS/x.md", fromPersonas, false},
		{"FRAGMENTS/../fragments/x.md", fromLib, true},
		{"notes/n.md", fromSession, true},
		{"notes/N.md", fromSession, false},
		{"NOTES/n.md", fromSession, false},
		{"./notes/n.md", fromSession, true},
		{"./NOTES/n.md", fromSession, false},
		{"../shared/x.md", fromSession, true},
		{"../shared/X.md", fromSession, false},
		{"../SHARED/x.md", fromSession, false},
	}
	compared := testutil.CountCases(t, 20)
	for _, tc := range cases {
		t.Run(tc.from+" "+tc.spec, func(t *testing.T) {
			t.Parallel()
			compared()
			f := newCaseFixture(t)
			dir, lib := f.session, (*library.Library)(nil)
			switch tc.from {
			case fromLib:
				dir, lib = filepath.Join(f.lib.Root, fromPersonas), f.lib
			case fromPersonas, fromFragments:
				dir, lib = filepath.Join(f.lib.Root, tc.from), f.lib
			default:
			}
			abs, _, err := library.IncludeFile(tc.spec, dir, lib, f.set)
			if tc.found {
				_, serr := os.Stat(abs)
				if err != nil || serr != nil {
					t.Fatalf("IncludeFile = %q, %v, %v; want the file", abs, err, serr)
				}
				return
			}
			want := tc.spec + ": not found"
			if abs != "" || !errors.Is(err, library.ErrNotFound) || err.Error() != want {
				t.Fatalf("IncludeFile = %q, %v; want %q", abs, err, want)
			}
		})
	}
}

// TestOutsideBeforeDisk checks that a path that leaves its library is outside
// it before any look at the disk: no folder is listed, and the file need not
// exist.
func TestOutsideBeforeDisk(t *testing.T) {
	t.Parallel()
	lib := mkLib(t, "a")
	set := mustSet(t, lib).WithReadDir(func(dir string) ([]fs.DirEntry, error) {
		t.Errorf("listed %s", dir)
		return nil, nil
	})
	_, _, err := set.File(library.Ref{Lib: "a", Path: "../none"}, ".md")
	if !errors.Is(err, library.ErrOutsideLibrary) {
		t.Errorf("File err = %v", err)
	}
	compared := testutil.CountCases(t, 2)
	for _, spec := range []string{"../../none.md", "a:fragments/../../none.md"} {
		compared()
		_, _, err = library.IncludeFile(spec, filepath.Join(lib.Root, "personas"), lib, set)
		if !errors.Is(err, library.ErrOutsideLibrary) && !errors.Is(err, library.ErrInvalidRef) {
			t.Errorf("IncludeFile(%s) err = %v", spec, err)
		}
	}
}

// TestExactLinks checks the paths that go through a symbolic link: the names of
// the links are compared, the target text of a link is not, and a root that is
// a link is found.
func TestExactLinks(t *testing.T) {
	t.Parallel()
	target := mkLib(t, "a", "real/x.md", "real/sub/y.md")
	root := filepath.Join(t.TempDir(), "root")
	at := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	symlink := func(target, name string) {
		err := os.Symlink(filepath.FromSlash(target), name)
		if err != nil {
			t.Fatal(err)
		}
	}
	symlink(target.Root, root)
	err := os.Mkdir(at("fragments"), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	symlink("../real/x.md", at("fragments/alias.md"))
	symlink("../REAL/x.md", at("fragments/caps.md")) // the target text has another case
	symlink("real", at("linked"))
	list := testutil.IgnoreCase(t, at("REAL"), at("fragments/Alias.md"), at("LINKED"), at("linked/SUB"))
	lib := &library.Library{Name: "a", Root: root}
	set := mustSet(t, lib).WithReadDir(list)
	cases := []struct {
		spec  string
		found bool
	}{
		{"fragments/alias.md", true},
		{"fragments/Alias.md", false},
		{"fragments/caps.md", true},
		{"linked/x.md", true},
		{"linked/sub/y.md", true},
		{"linked/SUB/y.md", false},
		{"LINKED/x.md", false},
		{".", true},
		{"./fragments/alias.md", true},
		{"linked/../linked/x.md", true},
	}
	compared := testutil.CountCases(t, 10)
	for _, tc := range cases {
		t.Run(tc.spec, func(t *testing.T) {
			t.Parallel()
			compared()
			_, _, err := library.IncludeFile(tc.spec, root, lib, set)
			if (err == nil) != tc.found || (!tc.found && !errors.Is(err, library.ErrNotFound)) {
				t.Fatalf("IncludeFile: %v; want found %v", err, tc.found)
			}
		})
	}
}

// TestRootNotCompared checks that a root is found as the disk finds it, also
// when its own name on the disk differs by case: the root of the library of a
// reference, of the file that has the include, of another library that an
// include names, and the folder of a session file.
func TestRootNotCompared(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	at := func(p string) string { return filepath.Join(parent, filepath.FromSlash(p)) }
	for _, name := range []string{"a", "b"} {
		write(t, at("lib-"+name+"/library.yaml"), "name: "+name+"\nschema: 1\n")
		write(t, at("lib-"+name+"/"+fragmentX), "x")
	}
	write(t, at("session/n.md"), "n")
	list := testutil.IgnoreCase(t, at("LIB-A"), at("LIB-B"), at("SESSION"))
	libA, errA := library.Load(at("LIB-A"))
	libB, errB := library.Load(at("LIB-B"))
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	set := mustSet(t, libA, libB).WithReadDir(list)

	_, _, fileErr := set.File(library.Ref{Lib: "a", Path: fragmentX}, ".md")
	_, _, ownErr := library.IncludeFile(fragmentX, libA.Root, libA, set)
	_, _, otherErr := library.IncludeFile("a:"+fragmentX, filepath.Join(libB.Root, fromFragments), libB, set)
	_, _, sessionErr := library.IncludeFile("n.md", at("SESSION"), nil, set)
	compared := testutil.CountCases(t, 4)
	for name, err := range map[string]error{"File": fileErr, "own": ownErr, "other": otherErr, "session": sessionErr} {
		compared()
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestExactNames checks the comparison on the names of a folder: two names that
// differ only by case are two names, and two Unicode forms of one name differ.
// The folders are in memory, so the disk of the test decides nothing. A root
// and a path with no relative form are an error too, not a missing file.
func TestExactNames(t *testing.T) {
	t.Parallel()
	composed, decomposed := "\u00e9.md", "e\u0301.md"
	files := fstest.MapFS{"lib/x.md": {}, "lib/X.md": {}, "lib/sub/" + composed: {}}
	set := (*library.Set)(nil).WithReadDir(func(dir string) ([]fs.DirEntry, error) {
		return fs.ReadDir(files, strings.TrimPrefix(filepath.ToSlash(dir), "/"))
	})
	cases := []struct {
		path  string
		found bool
	}{
		{"x.md", true},
		{"X.md", true},
		{"x.MD", false},
		{"sub/" + composed, true},
		{"sub/" + decomposed, false},
		{"SUB/" + composed, false},
		{"", true},
		{"../lib/x.md", true},
	}
	compared := testutil.CountCases(t, 8)
	root := string(filepath.Separator) + "lib"
	relErr := set.Exact(fromLib, root)
	if relErr == nil || errors.Is(relErr, fs.ErrNotExist) {
		t.Errorf("Exact(%s, %s) = %v; want an error of the two paths", fromLib, root, relErr)
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			compared()
			abs := filepath.Join(root, tc.path)
			err := set.Exact(root, abs)
			if (err == nil) != tc.found || (!tc.found && !errors.Is(err, fs.ErrNotExist)) {
				t.Fatalf("Exact(%q) = %v; want found %v", abs, err, tc.found)
			}
		})
	}
}

// TestSetReadDir checks that ReadDir lists a folder only by the names on the
// disk.
func TestSetReadDir(t *testing.T) {
	t.Parallel()
	f := newCaseFixture(t)
	entries, err := f.set.ReadDir(f.lib.Root, filepath.Join(f.lib.Root, "fragments"))
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	if err != nil || !slices.Equal(names, []string{"x.md"}) {
		t.Errorf("ReadDir = %v, %v; want x.md", names, err)
	}
	entries, err = f.set.ReadDir(f.lib.Root, filepath.Join(f.lib.Root, "FRAGMENTS"))
	if len(entries) != 0 || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadDir of another case = %v, %v; want fs.ErrNotExist", entries, err)
	}
}

// TestExactUnlistableFolder checks a file that is there, with a folder of its
// path that the process can open but not list: the error names the folder and
// the cause, and is not "not found".
func TestExactUnlistableFolder(t *testing.T) {
	t.Parallel()
	lib := mkLib(t, "a", "fragments/x.md")
	dir := filepath.Join(lib.Root, "fragments")
	err := os.Chmod(dir, 0o111) //nolint:gosec // the test takes the read bit away
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cerr := os.Chmod(dir, 0o750) //nolint:gosec // gives the read bit back, to remove the test folder
		if cerr != nil {
			t.Error(cerr)
		}
	})
	_, err = os.ReadDir(dir)
	if err == nil {
		t.Skip("this user can list each folder")
	}
	set := mustSet(t, lib)
	_, _, fileErr := set.File(library.Ref{Lib: "a", Path: fragmentX}, ".md")
	_, _, includeErr := library.IncludeFile(fragmentX, lib.Root, lib, set)
	compared := testutil.CountCases(t, 2)
	for name, err := range map[string]error{"File": fileErr, "IncludeFile": includeErr} {
		compared()
		if !errors.Is(err, fs.ErrPermission) || errors.Is(err, library.ErrNotFound) ||
			!strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), fragmentX+": ") {
			t.Errorf("%s: err = %v; want the folder %s and the cause", name, err, dir)
		}
	}
}
