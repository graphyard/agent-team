// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package locking

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/version"
)

const shortCommit = 7

// sourceLocker locks the sources of the core library for one run of [Lock]
// or [Update].
type sourceLocker struct {
	f       *sources.Fetcher
	core    *library.Library
	p       *project.Project
	old     *project.Lock
	refresh map[string]bool // refresh holds the sources that Update moves.
	named   bool            // named is true when Update got names.

	locked   []project.LockedSource
	jobs     []job
	warnings []string
	moves    []string
}

// job is a source to prepare in the cache. locked is the label of the locked
// version that the source moved from, or empty.
type job struct {
	spec   sources.Spec
	r      sources.Resolved
	locked string
}

// entry is one source of the core with its pin and its lock record.
type entry struct {
	spec   sources.Spec
	recipe string
	pin    string
	pinned bool
	cur    project.LockedSource // cur is the record of the old lock.
	had    bool                 // had is true when the old lock has cur.
}

// keep reports whether the locked record still fits the declaration and the
// pin.
func (e *entry) keep() bool {
	return e.had && e.cur.Recipe == e.recipe && e.cur.Pinned == e.pinned &&
		(!e.pinned || e.pin == e.cur.Version || e.pin == e.cur.Commit)
}

// run locks each source in name order and then prepares the sources that it
// resolved.
func (sl *sourceLocker) run(ctx context.Context) error {
	recipes, err := sl.core.Recipes()
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(sl.core.Sources)) {
		e := &entry{spec: sl.core.Sources[name], recipe: recipes[name]}
		e.pin, e.pinned = sl.p.Pins[name]
		e.cur, e.had = sl.old.Source(name)
		err = sl.one(ctx, e)
		if err != nil {
			return err
		}
	}
	_, err = ensureAll(ctx, sl.f, sl.core.Root, sl.jobs)
	return err
}

// one adds the lock record of e, and a job when the source needs to be
// prepared.
func (sl *sourceLocker) one(ctx context.Context, e *entry) error {
	if e.spec.Track == sources.TrackBranch && !e.pinned {
		sl.warnings = append(sl.warnings,
			fmt.Sprintf("note: %s has no releases: it stays at the locked commit until you run agent-team update",
				e.spec.Name))
	}
	r, moved, err := sl.target(ctx, e)
	if err != nil {
		return err
	}
	if !moved {
		if e.keep() {
			sl.locked = append(sl.locked, e.cur)
			return nil
		}
		r, err = sl.f.Resolve(ctx, e.spec, e.pin)
		if err != nil {
			return err
		}
	}
	from, to := label(e.cur.Version, e.cur.Commit), label(r.Version, r.Commit)
	if e.keep() && from == to {
		sl.locked = append(sl.locked, e.cur)
		return nil
	}
	s := &e.spec
	sl.locked = append(sl.locked, project.LockedSource{
		Name: s.Name, Kind: s.Kind, URL: s.URL, Track: s.Track, Version: r.Version, Commit: r.Commit,
		Assets: r.Assets, Pinned: e.pinned, Recipe: e.recipe,
	})
	j := job{spec: *s, r: r}
	// A move of Update, or else a move back without one.
	if e.had && moved && from != to {
		sl.moves = append(sl.moves, moveLine(s.Name, from, to, updateSuffix(ctx, e, r)))
		j.locked = from
	} else if movedBack(ctx, e, from, to, r) {
		sl.moves = append(sl.moves, moveLine(s.Name, from, to, " (tested version)"))
	}
	sl.jobs = append(sl.jobs, j)
	return nil
}

// updateSuffix returns the end of the line for a source e that [Update]
// moved to r: " (branch)" for track branch, and " (older than locked)" when
// e no longer fits its lock record and r is older than its locked version. A
// source that fits its lock record never moves back (see target). A failed
// comparison adds nothing: the text is only a notice.
func updateSuffix(ctx context.Context, e *entry, r sources.Resolved) string {
	suffix := ""
	if e.spec.Track == sources.TrackBranch {
		suffix = " (branch)"
	}
	if !e.keep() {
		older, err := sources.Older(ctx, e.spec, r, e.locked())
		if err == nil && older {
			suffix += " (older than locked)"
		}
	}
	return suffix
}

// moveLine returns "<name> <from> → <to>" and then suffix.
func moveLine(name, from, to, suffix string) string {
	return name + " " + from + " → " + to + suffix
}

// movedBack reports whether the locked source e goes from the version from
// back to an older version to, which is r, while it is not pinned. A failed
// comparison of the versions reports false: the line it decides is only a
// notice.
func movedBack(ctx context.Context, e *entry, from, to string, r sources.Resolved) bool {
	if !e.had || e.pinned || from == to {
		return false
	}
	older, err := sources.Older(ctx, e.spec, r, e.locked())
	return err == nil && older
}

// locked returns the locked version of e.
func (e *entry) locked() sources.Resolved {
	return sources.Resolved{Version: e.cur.Version, Commit: e.cur.Commit}
}

// target returns the newest version of a source that [Update] moves, and
// true. It returns false for a source that does not move: [Lock], a source
// that Update does not name, a pinned source, and a source that keeps its
// locked version because the newest is older, the newest releases are not
// complete, or the branch history no longer has the locked commit. It adds a
// warning for each release tag that the newest version skipped.
func (sl *sourceLocker) target(ctx context.Context, e *entry) (sources.Resolved, bool, error) {
	if !sl.refresh[e.spec.Name] {
		return sources.Resolved{}, false, nil
	}
	if e.pinned {
		if sl.named {
			sl.moves = append(sl.moves, e.spec.Name+" pinned")
		}
		return sources.Resolved{}, false, nil
	}
	n, err := sl.f.Newest(ctx, e.spec)
	locked := label(e.cur.Version, e.cur.Commit)
	if e.keep() && errors.Is(err, sources.ErrIncompleteRelease) {
		sl.warnings = append(sl.warnings, fmt.Sprintf("warning: %v; kept %s", err, locked))
		return sources.Resolved{}, false, nil
	}
	if err != nil {
		return sources.Resolved{}, false, err
	}
	for _, skip := range n.Skipped {
		sl.warnings = append(sl.warnings, fmt.Sprintf("warning: %v; skipped", skip))
	}
	if !e.keep() {
		return n, true, nil
	}
	older, err := sources.Older(ctx, e.spec, n, e.locked())
	nf, gone := errors.AsType[*gitcache.RefNotFoundError](err)
	if gone && nf.Ref == e.cur.Commit {
		sl.warnings = append(sl.warnings, fmt.Sprintf("warning: %s: the branch history changed; kept %s",
			e.spec.Name, locked))
		return sources.Resolved{}, false, nil
	}
	if err != nil {
		return sources.Resolved{}, false, err
	}
	if older {
		sl.warnings = append(sl.warnings, fmt.Sprintf("warning: %s: newest %s is older than the locked %s; kept %s",
			e.spec.Name, label(n.Version, n.Commit), locked, locked))
		return sources.Resolved{}, false, nil
	}
	return n, true, nil
}

// label returns the version, or else the first 7 hex digits of the commit.
func label(ver, commit string) string {
	if ver != "" || len(commit) < shortCommit {
		return ver
	}
	return commit[:shortCommit]
}

// ensureAll prepares the jobs in parallel and returns the folder of each job,
// in the order of jobs. A [*sources.PatchError] of a job that moved gets the
// locked version, so that its message tells how to keep it.
func ensureAll(ctx context.Context, f *sources.Fetcher, root string, jobs []job) ([]string, error) {
	dirs := make([]string, len(jobs))
	g, gctx := errgroup.WithContext(ctx)
	for i := range jobs {
		j := &jobs[i]
		g.Go(func() error {
			dir, err := f.Ensure(gctx, j.spec, j.r, root)
			if pe, ok := errors.AsType[*sources.PatchError](err); ok {
				pe.Locked = j.locked
			}
			dirs[i] = dir
			return err
		})
	}
	err := g.Wait()
	if err != nil {
		return nil, err //nolint:wrapcheck // the error of each job names its source
	}
	return dirs, nil
}

// lockedJobs returns a job for each locked source of l, in lock order. A
// locked source that core does not declare returns a
// [*sources.UnknownSourceError].
func lockedJobs(l *project.Lock, core *library.Library) ([]job, error) {
	jobs := make([]job, 0, len(l.Sources))
	for i := range l.Sources {
		s := &l.Sources[i]
		spec, ok := core.Sources[s.Name]
		if !ok {
			return nil, &sources.UnknownSourceError{Name: s.Name, Known: slices.Collect(maps.Keys(core.Sources))}
		}
		r := sources.Resolved{Version: s.Version, Commit: s.Commit, Assets: s.Assets}
		jobs = append(jobs, job{spec: spec, r: r})
	}
	return jobs, nil
}

// EnsureSources prepares each locked source of l in the cache of f, in
// parallel, and maps the name of each to its folder. core is the core
// library that declares the sources. A nil l or core gives an empty map. A
// locked source that core does not declare returns a
// [*sources.UnknownSourceError]; it returns the errors of
// [sources.Fetcher.Ensure]. A nil f works as a zero Fetcher. It is safe for
// concurrent use.
func EnsureSources(
	ctx context.Context, l *project.Lock, core *library.Library, f *sources.Fetcher,
) (map[string]string, error) {
	if l == nil || core == nil {
		return map[string]string{}, nil
	}
	jobs, err := lockedJobs(l, core)
	if err != nil {
		return nil, err
	}
	dirs, err := ensureAll(ctx, f, core.Root, jobs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(jobs))
	for i := range jobs {
		out[jobs[i].spec.Name] = dirs[i]
	}
	return out, nil
}

// SourceDirs maps the name of each locked source of l to its folder in the
// cache of f, as [sources.Fetcher.Dir] gives it, without network access and
// without writes. core is the core library that declares the sources. A nil
// l or core gives an empty map. A locked source that core does not declare
// returns a [*sources.UnknownSourceError]; it returns the errors of
// [sources.Fetcher.Dir]. A nil f works as a zero Fetcher. It is safe for
// concurrent use.
func SourceDirs(l *project.Lock, core *library.Library, f *sources.Fetcher) (map[string]string, error) {
	if l == nil || core == nil {
		return map[string]string{}, nil
	}
	jobs, err := lockedJobs(l, core)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(jobs))
	for i := range jobs {
		dir, err := f.Dir(jobs[i].spec, jobs[i].r, core.Root)
		if err != nil {
			return nil, err
		}
		out[jobs[i].spec.Name] = dir
	}
	return out, nil
}

// Fetch checks that l is current for the project p and the core library of
// o, as a build does, then fetches each locked library into the git cache of
// o and prepares each locked source in the cache, in parallel. A nil l
// fetches nothing. A stale lock returns the error of
// [project.Lock.CheckCurrent] and fetches nothing; a nil p returns an error
// that matches [project.ErrNilArgument]. A locked source that the core
// library of o does not declare returns a [*sources.UnknownSourceError]. It
// returns the errors of [gitcache.Fetch] and [sources.Fetcher.Ensure]. It is
// safe for concurrent use.
func Fetch(ctx context.Context, p *project.Project, l *project.Lock, o Options) error {
	if l == nil {
		return nil
	}
	core, err := library.CoreFrom(o.Core, o.Fetcher.CacheDir)
	if err != nil {
		return fmt.Errorf("built-in library: %w", err)
	}
	recipes, err := core.Recipes()
	if err != nil {
		return fmt.Errorf("built-in library: %w", err)
	}
	err = l.CheckCurrent(p, version.Version, core.ContentHash, recipes)
	if err != nil {
		return err
	}
	items := make([]gitcache.Item, len(l.Libraries))
	for i, e := range l.Libraries {
		items[i] = gitcache.Item{Name: e.Name, Git: e.Git, Commit: e.Commit}
	}
	err = gitcache.Fetch(ctx, o.Fetcher.CacheDir, items)
	if err != nil {
		return err
	}
	_, err = EnsureSources(ctx, l, core, &o.Fetcher)
	return err
}
