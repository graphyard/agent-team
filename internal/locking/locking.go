// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package locking resolves the libraries of a project into a lock, fetches
// them, and checks that they fit together.
package locking

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/version"
)

const coreName = "core"

// Result is the outcome of [Lock] and [Update]. Lock is the lock to write.
// Libs holds the core library first, then each extension library in
// project.yaml order. Warnings holds one text for each branch entry. The zero
// value is empty. A Result is not safe for concurrent use if a caller changes
// it; read-only use is safe.
type Result struct {
	Lock     *project.Lock
	Libs     []*library.Library
	Warnings []string
}

// Lock resolves the libraries of p. An entry of old whose name, git and ref
// match p keeps its commit. Other entries are resolved. An entry of old that p
// does not list is dropped. The result always records the current core
// library. Lock then fetches and loads each library, and checks the library
// name, the schema version and [CheckRequires]. A nil old is an empty lock. It
// does not write the lock file. It returns an error when resolving, fetching
// or a check fails; a schema error from a library matches
// [schema.ErrUnsupportedSchema]. It is safe for concurrent use.
func Lock(ctx context.Context, p *project.Project, old *project.Lock, cacheDir string) (*Result, error) {
	return run(ctx, p, old, cacheDir, nil)
}

// Update is like [Lock], but it resolves the entries that names lists again,
// and all entries when names is empty. A name that p does not list returns
// a [*UnknownLibraryError] that matches [ErrUnknownLibrary]. It is safe for
// concurrent use.
func Update(
	ctx context.Context, p *project.Project, old *project.Lock, cacheDir string, names []string,
) (*Result, error) {
	if p == nil {
		return nil, ErrNilProject
	}
	for _, n := range names {
		if !slices.ContainsFunc(p.Libraries, func(s project.LibSpec) bool { return s.Name == n }) {
			return nil, &UnknownLibraryError{Name: n}
		}
	}
	if len(names) == 0 {
		names = make([]string, len(p.Libraries))
		for i, s := range p.Libraries {
			names[i] = s.Name
		}
	}
	return run(ctx, p, old, cacheDir, names)
}

func run(
	ctx context.Context, p *project.Project, old *project.Lock, cacheDir string, refresh []string,
) (*Result, error) {
	if p == nil {
		return nil, ErrNilProject
	}
	hash, err := library.CoreHash()
	if err != nil {
		return nil, fmt.Errorf("core: %w", err)
	}
	lock := &project.Lock{Core: project.CoreLock{Version: version.Version, ContentHash: hash}}
	var warnings []string
	for _, s := range p.Libraries {
		e, ok := old.Entry(s.Name)
		if !ok || e.Git != s.Git || e.Ref != s.Ref || slices.Contains(refresh, s.Name) {
			commit, kind, rerr := gitcache.Resolve(ctx, s.Git, s.Ref)
			if rerr != nil {
				return nil, fmt.Errorf("%s: %w", s.Name, rerr)
			}
			e = project.LockedLib{Name: s.Name, Git: s.Git, Ref: s.Ref, Kind: kind, Commit: commit}
		}
		lock.Libraries = append(lock.Libraries, e)
		if e.Kind == "branch" {
			warnings = append(warnings,
				fmt.Sprintf("warning: %s: ref %s is a branch; agent-team update will move it", e.Name, e.Ref))
		}
	}
	libs, err := fetchAll(ctx, cacheDir, lock)
	if err != nil {
		return nil, err
	}
	err = CheckRequires(libs)
	if err != nil {
		return nil, err
	}
	return &Result{Lock: lock, Libs: libs, Warnings: warnings}, nil
}

// fetchAll fetches the locked libraries and loads them, core first.
func fetchAll(ctx context.Context, cacheDir string, lock *project.Lock) ([]*library.Library, error) {
	items := make([]gitcache.Item, len(lock.Libraries))
	for i, e := range lock.Libraries {
		items[i] = gitcache.Item{Name: e.Name, Git: e.Git, Commit: e.Commit}
	}
	err := gitcache.Fetch(ctx, cacheDir, items)
	if err != nil {
		return nil, fmt.Errorf("fetch libraries: %w", err)
	}
	core, err := library.Core(cacheDir)
	if err != nil {
		return nil, fmt.Errorf("core: %w", err)
	}
	libs := []*library.Library{core}
	for _, e := range lock.Libraries {
		dir, err := gitcache.Path(cacheDir, e.Git, e.Commit)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name, err)
		}
		lib, err := library.Load(dir)
		if errors.Is(err, schema.ErrUnsupportedSchema) {
			return nil, err //nolint:wrapcheck // the message of the schema check stays exact
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name, err)
		}
		if lib.Name != e.Name {
			return nil, &NameMismatchError{Git: e.Git, Library: lib.Name, Project: e.Name}
		}
		lib.Commit, lib.Git, lib.RefName = e.Commit, e.Git, e.Ref
		libs = append(libs, lib)
	}
	return libs, nil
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
