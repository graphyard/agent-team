// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package locking resolves the libraries and the tool sources of a project
// into a lock, fetches them, and checks that they fit together.
package locking

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/version"
)

const (
	coreName = "core"
	errWrap  = "%s: %w" // errWrap puts the name of a library before its error.
)

// Options holds what [Lock], [Update] and [Fetch] work with. The zero value
// uses the embedded core library, the running platform, the default HTTP
// client and a cache relative to the working folder. An Options is safe for
// concurrent use if its fields do not change.
type Options struct {
	// Core holds the files of the core library; nil is the embedded core
	// library. Tests set a fixture core here.
	Core fs.FS
	// Fetcher chooses the versions of the sources and writes the cache.
	// Fetcher.CacheDir is the cache folder for libraries and sources.
	Fetcher sources.Fetcher
}

// Result is the outcome of [Lock] and [Update]. Lock is the lock to write.
// Libs holds the core library first, then each extension library in
// project.yaml order. Warnings holds one text for each branch entry, each
// unpinned source with track branch, and each source that [Update] kept at
// its locked version. Moves holds one line for each locked source that
// [Update] moved, "<name> <old> → <new>" with " (branch)" added for track
// branch and " (older than locked)" added when a changed declaration or a
// removed pin took the source to a newest version that is older than the
// locked one, and
// "<name> pinned" for each named pinned source, in name order.
// For an unpinned locked source that goes, without a move of Update, to a
// version that is not newer than the locked one ([sources.Older]), for
// example to its tested version after its declaration changed, Moves holds
// "<name> <old> → <new> (tested version)". [Lock] and Update both add it.
// The zero value is empty. A Result is not safe for concurrent use if a caller
// changes it; read-only use is safe.
type Result struct {
	Lock     *project.Lock
	Libs     []*library.Library
	Warnings []string
	Moves    []string
}

// Lock resolves the libraries and the sources of p. An entry of old whose
// name, git and ref match p keeps its commit. Other entries are resolved. An
// entry of old that p does not list is dropped. The result always records the
// current core library of o. Lock then fetches and loads each library, and
// checks the library name, the schema version and [CheckRequires].
//
// A source keeps its locked version unless it is new, its pin changed, or its
// recipe differs from the lock; such a source goes to its pin, or else to its
// tested version, and is prepared in the cache. A source that the core no
// longer declares is dropped. A pin of a name that the core does not declare
// returns a [*sources.UnknownSourceError]; the other errors of
// [sources.Fetcher.Resolve] and [sources.Fetcher.Ensure] are returned as they
// are.
//
// A nil old is an empty lock. It does not write the lock file. It returns an
// error when resolving, fetching or a check fails; a schema error from a
// library matches `schema.ErrUnsupportedSchema`. It is safe for concurrent
// use.
func Lock(ctx context.Context, p *project.Project, old *project.Lock, o Options) (*Result, error) {
	if p == nil {
		return nil, ErrNilProject
	}
	core, err := openCore(&o)
	if err != nil {
		return nil, err
	}
	return run(ctx, p, old, &o, core, nil, nil)
}

// Update is like [Lock], but it resolves the libraries and the sources that
// names lists again, and all of them when names is empty. A name is a library
// of p or a source of the core. A library goes to the commit of its ref. A
// source that p does not pin goes to the newest version of its track
// ([sources.Fetcher.Newest]) and is prepared; a named pinned source does not
// move and gets the line "<name> pinned". A source that Update re-resolves
// only because its declaration changed goes to its pin or its tested version,
// as with [Lock], and can get the "(tested version)" line of [Result]. A
// source whose locked record still fits its declaration never moves back:
// when the newest version is older than the locked one, or has no archive
// for the platform, it keeps the locked version and adds a warning. A patch
// that does not apply returns a [*sources.PatchError] whose Locked is the
// locked version. A name that is neither returns a [*UnknownLibraryError]
// that matches [ErrUnknownLibrary]. It is safe for concurrent use.
func Update(
	ctx context.Context, p *project.Project, old *project.Lock, o Options, names []string,
) (*Result, error) {
	if p == nil {
		return nil, ErrNilProject
	}
	core, err := openCore(&o)
	if err != nil {
		return nil, err
	}
	refresh, err := refreshed(p, core, names)
	if err != nil {
		return nil, err
	}
	return run(ctx, p, old, &o, core, refresh, names)
}

// openCore loads the core library of o.
func openCore(o *Options) (*library.Library, error) {
	core, err := library.CoreFrom(o.Core, o.Fetcher.CacheDir)
	if err != nil {
		return nil, fmt.Errorf("built-in library: %w", err)
	}
	return core, nil
}

// run locks p. refresh holds the libraries and sources that Update resolves
// again; names holds the names that Update got.
func run(
	ctx context.Context, p *project.Project, old *project.Lock, o *Options,
	core *library.Library, refresh map[string]bool, names []string,
) (*Result, error) {
	// An unknown pin fails before any network access.
	for _, name := range slices.Sorted(maps.Keys(p.Pins)) {
		if _, ok := core.Sources[name]; !ok {
			return nil, core.UnknownSource(name)
		}
	}
	lock := &project.Lock{Core: project.CoreLock{Version: version.Version, ContentHash: core.ContentHash}}
	var warnings []string
	for _, s := range p.Libraries {
		e, ok := old.Entry(s.Name)
		if !ok || e.Git != s.Git || e.Ref != s.Ref || refresh[s.Name] {
			repo, label, rerr := locate(p, s.Name, s.Git)
			if rerr != nil {
				return nil, rerr
			}
			commit, kind, rerr := gitcache.Resolve(ctx, repo.URL, s.Ref)
			if rerr != nil {
				return nil, fmt.Errorf(errWrap, label, rerr)
			}
			e = project.LockedLib{Name: s.Name, Git: s.Git, Ref: s.Ref, Kind: kind, Commit: commit}
		}
		lock.Libraries = append(lock.Libraries, e)
		if e.Kind == "branch" {
			warnings = append(warnings,
				fmt.Sprintf("warning: %s: ref %s is a branch; agent-team update will move it", e.Name, e.Ref))
		}
	}
	libs, err := FetchLibraries(ctx, p, core, lock.Libraries, o.Fetcher.CacheDir)
	if err != nil {
		return nil, err
	}
	err = CheckRequires(libs)
	if err != nil {
		return nil, err
	}
	sl := sourceLocker{f: &o.Fetcher, core: core, p: p, old: old, refresh: refresh, named: len(names) > 0}
	err = sl.run(ctx)
	if err != nil {
		return nil, err
	}
	lock.Sources = sl.locked
	return &Result{Lock: lock, Libs: libs, Warnings: append(warnings, sl.warnings...), Moves: sl.moves}, nil
}

// refreshed returns the names of the libraries and sources that [Update]
// resolves again: names, or all of them when names is empty.
func refreshed(p *project.Project, core *library.Library, names []string) (map[string]bool, error) {
	out := map[string]bool{}
	isLib := func(n string) bool {
		return slices.ContainsFunc(p.Libraries, func(s project.LibSpec) bool { return s.Name == n })
	}
	for _, n := range names {
		if _, ok := core.Sources[n]; !ok && !isLib(n) {
			known := slices.Collect(maps.Keys(core.Sources))
			for _, s := range p.Libraries {
				known = append(known, s.Name)
			}
			return nil, &UnknownLibraryError{Name: n, Known: known}
		}
		out[n] = true
	}
	if len(names) == 0 {
		for _, s := range p.Libraries {
			out[s.Name] = true
		}
		for n := range core.Sources {
			out[n] = true
		}
	}
	return out, nil
}

// locate returns the repository of the library name of p, and the start of an error about
// it: the name, and for a relative path also the path as written and its folder.
func locate(p *project.Project, name, gitURL string) (gitcache.Repo, string, error) {
	repo, err := gitcache.Locate(p.Root, gitURL)
	if err != nil {
		return repo, name, fmt.Errorf(errWrap, name, err)
	}
	if repo.URL != repo.Git {
		name += ": " + repo.String()
	}
	return repo, name, nil
}

// libraryItems returns the repository of each locked library of p, and what
// [gitcache.Fetch] needs for it.
func libraryItems(p *project.Project, locked []project.LockedLib) ([]gitcache.Repo, []gitcache.Item, error) {
	repos, items := make([]gitcache.Repo, len(locked)), make([]gitcache.Item, len(locked))
	for i, e := range locked {
		repo, label, err := locate(p, e.Name, e.Git)
		if err != nil {
			return nil, nil, err
		}
		repos[i], items[i] = repo, gitcache.Item{Name: label, Git: repo.URL, Commit: e.Commit}
	}
	return repos, items, nil
}

// FetchLibraries fetches each library of locked that is not in the cache folder cacheDir,
// and loads them all. It returns core, and then the libraries in the order of locked. A
// relative path in git: counts from the folder of p ([gitcache.Locate]). It returns the
// errors of Locate, [gitcache.Fetch] and [library.Load], and a [*NameMismatchError] when a
// library has another name than its entry. A nil ctx or p returns an error that matches
// [project.ErrNilArgument]. A nil core stays the first entry. It is safe for concurrent
// use.
func FetchLibraries(
	ctx context.Context, p *project.Project, core *library.Library, locked []project.LockedLib, cacheDir string,
) ([]*library.Library, error) {
	if ctx == nil || p == nil {
		return nil, fmt.Errorf("fetch libraries: %w", project.ErrNilArgument)
	}
	repos, items, err := libraryItems(p, locked)
	if err != nil {
		return nil, err
	}
	err = gitcache.Fetch(ctx, cacheDir, items)
	if err != nil {
		return nil, fmt.Errorf("fetch libraries: %w", err)
	}
	libs := []*library.Library{core}
	for i, e := range locked {
		lib, err := loadLibrary(&items[i], cacheDir)
		if err != nil {
			return nil, err
		}
		if lib.Name != e.Name {
			return nil, &NameMismatchError{Git: repos[i].String(), Library: lib.Name, Project: e.Name}
		}
		lib.Commit, lib.Git, lib.RefName = e.Commit, e.Git, e.Ref
		libs = append(libs, lib)
	}
	return libs, nil
}

// loadLibrary loads the library item from the cache.
func loadLibrary(item *gitcache.Item, cacheDir string) (*library.Library, error) {
	dir, err := gitcache.Path(cacheDir, item.Git, item.Commit)
	if err != nil {
		return nil, fmt.Errorf(errWrap, item.Name, err)
	}
	lib, err := library.Load(dir)
	if err != nil {
		return nil, fmt.Errorf(errWrap, item.Name, err)
	}
	return lib, nil
}

// CheckRequires checks each entry of the requires map of each library in libs.
// A required library that is not in libs is an error, and so is a locked
// version below the minimum. The library "core" is always present, with the
// version of agent-team. An entry with an empty minimum only needs the library
// to be present. A nil or empty libs is valid. It is safe for concurrent use.
func CheckRequires(libs []*library.Library) error {
	versions := map[string]string{coreName: version.Version}
	for _, l := range libs {
		if l != nil && l.Name != coreName {
			versions[l.Name] = l.Version
		}
	}
	for _, l := range libs {
		if l == nil {
			continue
		}
		for _, d := range slices.Sorted(maps.Keys(l.Requires)) {
			err := checkOne(l, d, versions)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// checkOne checks the requirement of l on d against the locked versions.
func checkOne(l *library.Library, d string, versions map[string]string) error {
	have, ok := versions[d]
	if !ok {
		return &RequiresError{Kind: RequiresMissing, Library: l.Name, Dep: d}
	}
	minimum := strings.TrimPrefix(l.Requires[d], ">=")
	switch {
	case minimum == "":
		return nil
	case have == "":
		return &RequiresError{Kind: RequiresNoVersion, Library: l.Name, Dep: d, Min: minimum}
	case semver.Compare("v"+have, "v"+minimum) < 0:
		return &RequiresError{Kind: RequiresTooOld, Library: l.Name, Dep: d, Min: minimum, Locked: have}
	}
	return nil
}
