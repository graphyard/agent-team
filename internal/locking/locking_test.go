// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package locking_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
	"github.com/graphyard/agent-team/internal/version"
)

const (
	filePerm  = 0o600
	branch    = "main"
	moved     = "moved"
	movedFile = "x.txt"
	minOneTwo = ">=1.2"
)

// libYAML builds a library.yaml. A schema of 0 means 1.
func libYAML(name, ver string, sch int, requires map[string]string) string {
	if sch == 0 {
		sch = 1
	}
	var b strings.Builder
	fmt.Fprintf(&b, "name: %s\nschema: %d\n", name, sch)
	if ver != "" {
		fmt.Fprintf(&b, "version: %s\n", ver)
	}
	if len(requires) > 0 {
		fmt.Fprint(&b, "requires:\n")
		for k, v := range requires {
			fmt.Fprintf(&b, "  %s: %q\n", k, v)
		}
	}
	return b.String()
}

// newLib creates a git repository holding a library; it returns the URL.
func newLib(t *testing.T, yaml string) string {
	t.Helper()
	src := t.TempDir()
	err := os.WriteFile(filepath.Join(src, "library.yaml"), []byte(yaml), filePerm)
	if err != nil {
		t.Fatal(err)
	}
	url, _ := testutil.GitRepo(t, src)
	return url
}

func proj(specs ...project.LibSpec) *project.Project {
	return &project.Project{Libraries: specs}
}

func mustLock(t *testing.T, p *project.Project, old *project.Lock, cache string) *locking.Result {
	t.Helper()
	return mustLockWith(t, p, old, opts(t, cache))
}

func mustLockWith(t *testing.T, p *project.Project, old *project.Lock, o locking.Options) *locking.Result {
	t.Helper()
	res, err := locking.Lock(context.Background(), p, old, o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestLockResolvesNewEntries(t *testing.T) {
	t.Parallel()
	url := newLib(t, libYAML("a", "1.0.0", 0, nil))
	testutil.Tag(t, url, "v1")
	o := opts(t, t.TempDir())
	res := mustLockWith(t, proj(project.LibSpec{Name: "a", Git: url, Ref: "v1"}), nil, o)
	e, ok := res.Lock.Entry("a")
	if !ok || e.Kind != "tag" || len(e.Commit) != 40 || e.Git != url || e.Ref != "v1" {
		t.Fatalf("entry = %+v, %v", e, ok)
	}
	hash, err := library.HashOf(o.Core)
	if err != nil {
		t.Fatal(err)
	}
	if res.Lock.Core.Version != version.Version || res.Lock.Core.ContentHash != hash {
		t.Fatalf("core = %+v", res.Lock.Core)
	}
	var found *library.Library
	for _, l := range res.Libs {
		if l.Name == "a" {
			found = l
		}
	}
	if found == nil || found.Commit != e.Commit || found.Version != "1.0.0" {
		t.Fatalf("libs = %+v", res.Libs)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("warnings = %v", res.Warnings)
	}
}

func TestLockKeepsUnchangedEntries(t *testing.T) {
	t.Parallel()
	url := newLib(t, libYAML("a", "", 0, nil))
	p := proj(project.LibSpec{Name: "a", Git: url, Ref: branch})
	cache := t.TempDir()
	first := mustLock(t, p, nil, cache)
	testutil.Commit(t, url, map[string]string{movedFile: moved})
	second := mustLock(t, p, first.Lock, cache)
	e1, _ := first.Lock.Entry("a")
	e2, _ := second.Lock.Entry("a")
	if e1.Commit != e2.Commit {
		t.Fatalf("commit moved: %s -> %s", e1.Commit, e2.Commit)
	}
}

func TestLockReresolvesChangedRef(t *testing.T) {
	t.Parallel()
	url := newLib(t, libYAML("a", "", 0, nil))
	testutil.Tag(t, url, "v1")
	testutil.Commit(t, url, map[string]string{"x.txt": "two"})
	testutil.Tag(t, url, "v2")
	cache := t.TempDir()
	first := mustLock(t, proj(project.LibSpec{Name: "a", Git: url, Ref: "v1"}), nil, cache)
	second := mustLock(t, proj(project.LibSpec{Name: "a", Git: url, Ref: "v2"}), first.Lock, cache)
	e1, _ := first.Lock.Entry("a")
	e2, _ := second.Lock.Entry("a")
	if e1.Commit == e2.Commit || e2.Ref != "v2" {
		t.Fatalf("e1 = %+v, e2 = %+v", e1, e2)
	}
}

func TestLockDropsRemovedLibrary(t *testing.T) {
	t.Parallel()
	ua := newLib(t, libYAML("a", "", 0, nil))
	ub := newLib(t, libYAML("b", "", 0, nil))
	sa := project.LibSpec{Name: "a", Git: ua, Ref: branch}
	sb := project.LibSpec{Name: "b", Git: ub, Ref: branch}
	cache := t.TempDir()
	first := mustLock(t, proj(sa, sb), nil, cache)
	second := mustLock(t, proj(sa), first.Lock, cache)
	if _, ok := second.Lock.Entry("b"); ok || len(second.Lock.Libraries) != 1 {
		t.Fatalf("lock = %+v", second.Lock)
	}
}

// twoBranches builds two branch libraries a and b and locks them.
type fixture struct {
	p     *project.Project
	old   *project.Lock
	cache string
}

func twoBranches(t *testing.T) fixture {
	t.Helper()
	ua := newLib(t, libYAML("a", "", 0, nil))
	ub := newLib(t, libYAML("b", "", 0, nil))
	p := proj(
		project.LibSpec{Name: "a", Git: ua, Ref: branch},
		project.LibSpec{Name: "b", Git: ub, Ref: branch},
	)
	cache := t.TempDir()
	res := mustLock(t, p, nil, cache)
	testutil.Commit(t, ua, map[string]string{movedFile: moved})
	testutil.Commit(t, ub, map[string]string{movedFile: moved})
	return fixture{p: p, old: res.Lock, cache: cache}
}

func TestUpdateMovesOnlyNamed(t *testing.T) {
	t.Parallel()
	f := twoBranches(t)
	p, old, cache := f.p, f.old, f.cache
	res, err := locking.Update(context.Background(), p, old, opts(t, cache), []string{"a"})
	if err != nil {
		t.Fatal(err)
	}
	oa, _ := old.Entry("a")
	ob, _ := old.Entry("b")
	na, _ := res.Lock.Entry("a")
	nb, _ := res.Lock.Entry("b")
	if na.Commit == oa.Commit || nb.Commit != ob.Commit {
		t.Fatalf("a: %s -> %s; b: %s -> %s", oa.Commit, na.Commit, ob.Commit, nb.Commit)
	}
}

func TestUpdateAllWhenNoNames(t *testing.T) {
	t.Parallel()
	f := twoBranches(t)
	p, old, cache := f.p, f.old, f.cache
	res, err := locking.Update(context.Background(), p, old, opts(t, cache), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b"} {
		o, _ := old.Entry(n)
		e, _ := res.Lock.Entry(n)
		if o.Commit == e.Commit {
			t.Fatalf("%s did not move", n)
		}
	}
}

func TestUpdateUnknownName(t *testing.T) {
	t.Parallel()
	f := twoBranches(t)
	p, old, cache := f.p, f.old, f.cache
	_, err := locking.Update(context.Background(), p, old, opts(t, cache), []string{"zzz"})
	const want = "unknown library or source zzz. " +
		"Names: a, b, codegraph, plain-english, superpowers, tokeneconomizer"
	if !errors.Is(err, locking.ErrUnknownLibrary) || err.Error() != want {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckRequires(t *testing.T) {
	t.Parallel()
	mk := func(name, ver string, req map[string]string) *library.Library {
		return &library.Library{Name: name, Version: ver, Requires: req}
	}
	tests := []struct {
		name string
		libs []*library.Library
		want string
	}{
		{"ok", []*library.Library{mk("a", "1.2.0", nil), mk("b", "", map[string]string{"a": minOneTwo})}, ""},
		{
			"unmet minimum",
			[]*library.Library{mk("a", "1.1.0", nil), mk("b", "", map[string]string{"a": minOneTwo})},
			"b requires a >=1.2; locked a is 1.1.0",
		},
		{
			"missing library",
			[]*library.Library{mk("b", "", map[string]string{"a": ""})},
			"b requires a, which is not in project.yaml",
		},
		{
			"no version",
			[]*library.Library{mk("a", "", nil), mk("b", "", map[string]string{"a": minOneTwo})},
			"a has no version, but b requires >=1.2",
		},
		{
			"core uses binary version",
			[]*library.Library{mk("b", "", map[string]string{"core": ">=99"})},
			"b requires core >=99; locked core is " + version.Version,
		},
		{
			"core met",
			[]*library.Library{mk("b", "", map[string]string{"core": ">=0.1"})},
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := locking.CheckRequires(tt.libs)
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var re *locking.RequiresError
			if !errors.Is(err, locking.ErrRequires) || !errors.As(err, &re) || err.Error() != tt.want {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRequiresThroughLock(t *testing.T) {
	t.Parallel()
	ua := newLib(t, libYAML("a", "1.1.0", 0, nil))
	ub := newLib(t, libYAML("b", "", 0, map[string]string{"a": minOneTwo}))
	p := proj(project.LibSpec{Name: "a", Git: ua, Ref: branch}, project.LibSpec{Name: "b", Git: ub, Ref: branch})
	_, err := locking.Lock(context.Background(), p, nil, opts(t, t.TempDir()))
	if err == nil || err.Error() != "b requires a >=1.2; locked a is 1.1.0" {
		t.Fatalf("err = %v", err)
	}
	p = proj(project.LibSpec{Name: "b", Git: ub, Ref: branch})
	_, err = locking.Lock(context.Background(), p, nil, opts(t, t.TempDir()))
	if err == nil || err.Error() != "b requires a, which is not in project.yaml" {
		t.Fatalf("err = %v", err)
	}
}

func TestNameMismatch(t *testing.T) {
	t.Parallel()
	url := newLib(t, libYAML("x", "", 0, nil))
	p := proj(project.LibSpec{Name: "y", Git: url, Ref: branch})
	_, err := locking.Lock(context.Background(), p, nil, opts(t, t.TempDir()))
	want := url + " is library x, but project.yaml calls it y"
	var nm *locking.NameMismatchError
	if !errors.Is(err, locking.ErrNameMismatch) || !errors.As(err, &nm) || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestNewerSchemaInLibrary(t *testing.T) {
	t.Parallel()
	good := newLib(t, libYAML("good", "", 0, nil))
	bad := newLib(t, libYAML("bad", "", 3, nil))
	p := proj(
		project.LibSpec{Name: "good", Git: good, Ref: branch},
		project.LibSpec{Name: "bad", Git: bad, Ref: branch},
	)
	_, err := locking.Lock(context.Background(), p, nil, opts(t, t.TempDir()))
	var ve *schema.VersionError
	if !errors.Is(err, schema.ErrUnsupportedSchema) || !errors.As(err, &ve) {
		t.Fatalf("err = %v", err)
	}
	// The file name in the message is the absolute path in the cache.
	const tail = "library.yaml uses schema 3; this agent-team reads up to 2; upgrade agent-team"
	if !strings.HasPrefix(err.Error(), "bad: ") || !strings.HasSuffix(err.Error(), tail) {
		t.Fatalf("err = %q", err)
	}
}

func TestBranchWarning(t *testing.T) {
	t.Parallel()
	ub := newLib(t, libYAML("b", "", 0, nil))
	ut := newLib(t, libYAML("t", "", 0, nil))
	testutil.Tag(t, ut, "v1")
	res := mustLock(t, proj(
		project.LibSpec{Name: "b", Git: ub, Ref: branch},
		project.LibSpec{Name: "t", Git: ut, Ref: "v1"},
	), nil, t.TempDir())
	want := "warning: b: ref main is a branch; agent-team update will move it"
	if len(res.Warnings) != 1 || res.Warnings[0] != want {
		t.Fatalf("warnings = %v", res.Warnings)
	}
}

func TestFetchLibrariesNil(t *testing.T) {
	t.Parallel()
	_, err := locking.FetchLibraries(t.Context(), nil, nil, nil, t.TempDir())
	if !errors.Is(err, project.ErrNilArgument) {
		t.Errorf("a nil project: %v, want ErrNilArgument", err)
	}
	_, err = locking.FetchLibraries(nil, proj(), nil, nil, t.TempDir()) //nolint:staticcheck // the nil is the case
	if !errors.Is(err, project.ErrNilArgument) {
		t.Errorf("a nil context: %v, want ErrNilArgument", err)
	}
}

// TestLibraryFolderErrors checks a project whose folder is not there, with a library that
// has a relative path.
func TestLibraryFolderErrors(t *testing.T) {
	t.Parallel()
	const git = "../lib"
	locked := []project.LockedLib{{Name: "x", Git: git, Ref: "v1", Kind: "tag", Commit: strings.Repeat("a", 40)}}
	p := proj(project.LibSpec{Name: "x", Git: git, Ref: "v1"})
	p.Root = filepath.Join(t.TempDir(), "gone")
	_, lockErr := locking.Lock(t.Context(), p, nil, opts(t, t.TempDir()))
	_, libsErr := locking.FetchLibraries(t.Context(), p, nil, locked, t.TempDir())
	for name, err := range map[string]error{"Lock": lockErr, "FetchLibraries": libsErr} {
		if !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "x: ../lib: folder of the project: ") {
			t.Errorf("%s: %v, want fs.ErrNotExist with the library and its path", name, err)
		}
	}
}

// TestFetchRelative checks that Fetch reads a relative path from the folder of the
// project: it gets the library there, and an error names the path and its folder.
func TestFetchRelative(t *testing.T) {
	t.Parallel()
	url := testutil.GitSource(t, map[string]string{"library.yaml": "name: x\n"}, "v1")
	p := proj(project.LibSpec{Name: "x", Git: "./" + filepath.Base(url), Ref: "v1"})
	p.Root = filepath.Dir(url)
	o := opts(t, t.TempDir())
	l := mustLockWith(t, p, nil, o).Lock
	o.Fetcher.CacheDir = t.TempDir()
	err := locking.Fetch(t.Context(), p, l, o)
	if err != nil {
		t.Fatal(err)
	}
	p.Root = filepath.Join(t.TempDir(), "gone")
	err = locking.Fetch(t.Context(), p, l, o)
	if err == nil || !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "x: "+p.Libraries[0].Git+": ") {
		t.Errorf("Fetch: %v, want fs.ErrNotExist with the library and its path", err)
	}
}

func TestNilAndErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, err := locking.Lock(ctx, nil, nil, opts(t, t.TempDir()))
	if !errors.Is(err, locking.ErrNilProject) {
		t.Fatalf("Lock(nil) = %v", err)
	}
	_, err = locking.Update(ctx, nil, nil, opts(t, t.TempDir()), nil)
	if !errors.Is(err, locking.ErrNilProject) {
		t.Fatalf("Update(nil) = %v", err)
	}
	err = locking.CheckRequires([]*library.Library{nil})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []error{
		(*locking.UnknownLibraryError)(nil), (*locking.NameMismatchError)(nil),
		(*locking.RequiresError)(nil), &locking.RequiresError{Kind: "bogus"},
	} {
		if e.Error() == "" {
			t.Fatalf("empty message for %T", e)
		}
	}
}

func TestLockUnknownRef(t *testing.T) {
	t.Parallel()
	url := newLib(t, libYAML("a", "", 0, nil))
	p := proj(project.LibSpec{Name: "a", Git: url, Ref: "nope"})
	_, err := locking.Lock(context.Background(), p, nil, opts(t, t.TempDir()))
	if !errors.Is(err, gitcache.ErrRefNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestMain(m *testing.M) {
	os.Exit(testutil.VerifyTestMain(m))
}

// opts returns the options of a lock with the cache folder in cache and the
// core of [testutil.FixtureCore], whose sources are local.
func opts(tb testing.TB, cache string) locking.Options {
	tb.Helper()
	return locking.Options{Core: testutil.FixtureCore(tb), Fetcher: sources.Fetcher{CacheDir: cache}}
}
