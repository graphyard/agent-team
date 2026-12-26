// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/schema"
)

const (
	lockFile = "agent-team.lock"
	lockMode = 0o644
	dirMode  = 0o755
)

// ErrNoLock matches the error that [ReadLock] returns when the lock file
// does not exist. The error also matches [fs.ErrNotExist].
var ErrNoLock = errors.New("no agent-team.lock; run agent-team lock")

// ErrCoreChanged matches the [*CoreChangedError] that [Lock.CheckCurrent]
// returns.
var ErrCoreChanged = errors.New("the built-in library changed")

// ErrStaleLock matches the [*StaleLockError] that
// [Lock.CheckCurrent] returns.
var ErrStaleLock = errors.New("project.yaml changed")

type noLockError struct{}

func (noLockError) Error() string   { return ErrNoLock.Error() }
func (noLockError) Unwrap() []error { return []error{ErrNoLock, fs.ErrNotExist} }

// CoreChangedError reports a core library that differs from the locked one.
// It matches [ErrCoreChanged]. A *CoreChangedError is safe for concurrent
// reads.
type CoreChangedError struct {
	Locked      string // Locked is the locked core version.
	LockedHash  string // LockedHash is the locked content hash.
	Current     string // Current is the version of the core in this binary.
	CurrentHash string // CurrentHash is the content hash of the core in this binary.
}

// Error returns the two versions, each with the first 8 characters of its hash,
// because two builds of one version can have another core, and the command that
// accepts the new one.
func (e *CoreChangedError) Error() string {
	if e == nil {
		return ErrCoreChanged.Error()
	}
	return fmt.Sprintf("%v: the lock file has %s (%s), this agent-team has %s (%s). Run agent-team lock to accept it",
		ErrCoreChanged, e.Locked, shortHash(e.LockedHash), e.Current, shortHash(e.CurrentHash))
}

// shortHash returns the first characters of a content hash.
func shortHash(hash string) string {
	const chars = 8
	hash = strings.TrimPrefix(hash, "sha256:")
	return hash[:min(chars, len(hash))]
}

// Unwrap returns [ErrCoreChanged].
func (*CoreChangedError) Unwrap() error { return ErrCoreChanged }

// StaleKind says why a lock is stale. A StaleKind is safe for concurrent
// reads.
type StaleKind string

// The kinds of a [StaleLockError]. The zero value means [StaleProject].
const (
	// StaleProject is a change in project.yaml: a library or a pin.
	StaleProject StaleKind = ""
	// StaleRecipe is a source whose declaration in the core changed.
	StaleRecipe StaleKind = "recipe"
	// StaleNotLocked is a source of the core that the lock lacks.
	StaleNotLocked StaleKind = "not-locked"
)

// StaleLockError reports a lock that no longer fits the project or the
// core. The cause is one of these: the lock lacks a project library, or locks
// it with another git URL or ref; the lock lacks a source; or a source has
// another pin or recipe than the lock. It matches [ErrStaleLock]. A
// *StaleLockError is safe for concurrent reads.
type StaleLockError struct {
	Library string    // Library is the name of the library; empty for a source.
	Source  string    // Source is the name of the source; empty for a library.
	Kind    StaleKind // Kind tells why the lock is stale.
}

// Error returns "project.yaml changed since agent-team.lock was written
// (<library or source>); run agent-team lock" for [StaleProject],
// "<source>: its declaration in the built-in library changed; run agent-team
// lock" for [StaleRecipe] and "<source>: not in the lock file; run agent-team lock"
// for [StaleNotLocked]. Another Kind gives the text of [ErrStaleLock].
func (e *StaleLockError) Error() string {
	if e == nil {
		return ErrStaleLock.Error()
	}
	switch e.Kind {
	case StaleRecipe:
		return e.Source + ": its declaration in the built-in library changed; run agent-team lock"
	case StaleNotLocked:
		return e.Source + ": not in the lock file; run agent-team lock"
	case StaleProject:
		return fmt.Sprintf("project.yaml changed since %s was written (%s); run agent-team lock",
			lockFile, cmp.Or(e.Library, e.Source))
	default:
		return ErrStaleLock.Error()
	}
}

// Unwrap returns [ErrStaleLock].
func (*StaleLockError) Unwrap() error { return ErrStaleLock }

// CoreLock records the core library in the lock file. The zero value is an
// empty record. A CoreLock is safe for concurrent reads.
type CoreLock struct {
	// Version is the agent-team version of the core library.
	Version string
	// ContentHash is the content hash of the core library.
	ContentHash string
}

// LockedLib records one locked extension library. The zero value is an empty
// record. A LockedLib is safe for concurrent reads.
type LockedLib struct {
	// Name is the library name.
	Name string
	// Git is the value of git: from project.yaml, as the user wrote it.
	Git string
	// Ref is the ref from project.yaml.
	Ref string
	// Kind is "tag", "branch" or "commit".
	Kind string
	// Commit is the full commit hash that Ref resolved to.
	Commit string
}

// Lock is the content of agent-team.lock. The zero value is an empty lock.
// Lock is not safe for concurrent use if a caller changes it; read-only use
// is safe.
type Lock struct {
	// Core records the core library.
	Core CoreLock
	// Libraries lists the locked extension libraries.
	Libraries []LockedLib
	// Sources lists the locked tool sources.
	Sources []LockedSource
}

type lockCoreDoc struct {
	Version     string `yaml:"version"`
	ContentHash string `yaml:"content_hash"`
}

type lockDoc struct {
	Schema    int             `yaml:"schema"`
	Core      lockCoreDoc     `yaml:"core"`
	Libraries []lockLibDoc    `yaml:"libraries"`
	Sources   []lockSourceDoc `yaml:"sources,omitempty"`
}

type lockLibDoc struct {
	Name   string `yaml:"name"`
	Git    string `yaml:"git"`
	Ref    string `yaml:"ref"`
	Kind   string `yaml:"kind"`
	Commit string `yaml:"commit"`
}

func lockPath(p *Project) string { return filepath.Join(p.Dir, lockFile) }

// ReadLock reads and validates agent-team.lock in the project folder. A
// missing file gives an error that matches [ErrNoLock] and [fs.ErrNotExist].
// A nil p gives an error that matches [ErrNilArgument]. A file that is empty or
// null gives an error that says what to do. Schema problems give a
// [*schema.ValidationError] or [*schema.VersionError]. Safe for concurrent use.
func ReadLock(p *Project) (*Lock, error) {
	if p == nil {
		return nil, fmt.Errorf("read lock: nil project: %w", ErrNilArgument)
	}
	file := lockPath(p)
	data, err := os.ReadFile(file) //nolint:gosec // path built from the project folder
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, noLockError{}
		}
		return nil, fmt.Errorf(errFmt, file, err)
	}
	var doc lockDoc
	err = decode(schema.Lock, file, data, &doc)
	if errors.Is(err, errNoSettings) {
		return nil, fmt.Errorf("%s %w: remove it, then run agent-team lock", file, err)
	}
	if err != nil {
		return nil, err
	}
	l := &Lock{Core: CoreLock{Version: doc.Core.Version, ContentHash: doc.Core.ContentHash}}
	for _, d := range doc.Libraries {
		l.Libraries = append(l.Libraries, LockedLib(d))
	}
	for i := range doc.Sources {
		l.Sources = append(l.Sources, doc.Sources[i].locked())
	}
	return l, nil
}

// WriteLock writes l to agent-team.lock in the project folder with
// the current schema version, and the libraries and sources sorted by name. It writes a temporary file in
// the same folder and renames it, so a reader never sees a partial file. A
// nil p or l gives an error. l is not changed. Safe for concurrent use with
// distinct projects.
func WriteLock(p *Project, l *Lock) error {
	if p == nil || l == nil {
		return fmt.Errorf("write lock: nil project or lock: %w", ErrNilArgument)
	}
	doc := lockDoc{Schema: schema.Current}
	doc.Core = lockCoreDoc{Version: l.Core.Version, ContentHash: l.Core.ContentHash}
	doc.Libraries = make([]lockLibDoc, 0, len(l.Libraries))
	for _, e := range l.Libraries {
		doc.Libraries = append(doc.Libraries, lockLibDoc(e))
	}
	slices.SortStableFunc(doc.Libraries, func(a, b lockLibDoc) int { return cmp.Compare(a.Name, b.Name) })
	for i := range l.Sources {
		doc.Sources = append(doc.Sources, l.Sources[i].doc())
	}
	slices.SortStableFunc(doc.Sources, func(a, b lockSourceDoc) int { return cmp.Compare(a.Name, b.Name) })
	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("encode %s: %w", lockFile, err)
	}
	return WriteFile(lockPath(p), data, lockMode)
}

// WriteFile replaces file with data and mode. It writes a temporary file in
// the same folder and renames it, so that no reader sees a part of the data. The data
// is on the disk before the rename: else a power loss can leave an empty file. It
// returns an error when it cannot write, sync or rename.
// Safe for concurrent use.
func WriteFile(file string, data []byte, mode fs.FileMode) error {
	name, err := writeTemp(file, data, mode)
	if err != nil {
		return err
	}
	err = os.Rename(name, file)
	if err != nil {
		err = errors.Join(err, os.Remove(name))
		return fmt.Errorf(errFmt, file, err)
	}
	return nil
}

// writeTemp writes data to a new temporary file next to file and returns its name.
func writeTemp(file string, data []byte, mode fs.FileMode) (string, error) {
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".tmp-*")
	if err == nil {
		err = fill(tmp, data, mode)
	}
	if err != nil {
		return "", fmt.Errorf(errFmt, file, err)
	}
	return tmp.Name(), nil
}

// fill writes data to the new file f and to the disk, closes it and sets its mode.
// When it fails, it removes the file.
func fill(f *os.File, data []byte, mode fs.FileMode) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(f.Name(), mode)
	}
	if err != nil {
		err = errors.Join(err, os.Remove(f.Name()))
	}
	return err
}

// Entry returns the locked library with the given name. The second result is
// false when the lock has no such library. A nil l has no entries. Safe for
// concurrent reads.
func (l *Lock) Entry(name string) (LockedLib, bool) {
	if l == nil {
		return LockedLib{}, false
	}
	for _, e := range l.Libraries {
		if e.Name == name {
			return e, true
		}
	}
	return LockedLib{}, false
}

// CheckCurrent reports whether the lock still matches the core library and
// the project. recipes maps each source of the core library to its recipe; a
// nil map means none. A different core hash gives a [*CoreChangedError]. A
// project library that the lock lacks, or that has another git or ref, gives
// a [*StaleLockError] with Library set. A source of recipes that the lock
// lacks or locks with another recipe, a pin of a source that the lock lacks,
// a pin that differs from the locked version and commit, and a locked pin
// that project.yaml no longer has give a [*StaleLockError] with Source set.
// A nil l or p gives an error that matches [ErrNilArgument]. Safe for
// concurrent reads.
func (l *Lock) CheckCurrent(p *Project, coreVersion, coreHash string, recipes map[string]string) error {
	if l == nil || p == nil {
		return fmt.Errorf("check lock: nil lock or project: %w", ErrNilArgument)
	}
	if l.Core.ContentHash != coreHash {
		return &CoreChangedError{
			Locked: l.Core.Version, LockedHash: l.Core.ContentHash, Current: coreVersion, CurrentHash: coreHash,
		}
	}
	for _, spec := range p.Libraries {
		e, ok := l.Entry(spec.Name)
		if !ok || e.Git != spec.Git || e.Ref != spec.Ref {
			return &StaleLockError{Library: spec.Name}
		}
	}
	return l.checkSources(p, recipes)
}

// checkSources is the part of [Lock.CheckCurrent] for the sources.
func (l *Lock) checkSources(p *Project, recipes map[string]string) error {
	for _, name := range slices.Sorted(maps.Keys(recipes)) {
		s, ok := l.Source(name)
		if !ok {
			return &StaleLockError{Source: name, Kind: StaleNotLocked}
		}
		if s.Recipe != recipes[name] {
			return &StaleLockError{Source: name, Kind: StaleRecipe}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.Pins)) {
		s, ok := l.Source(name)
		if !ok || !s.Pinned || p.Pins[name] != s.Version && p.Pins[name] != s.Commit {
			return &StaleLockError{Source: name}
		}
	}
	for i := range l.Sources {
		if _, ok := p.Pins[l.Sources[i].Name]; l.Sources[i].Pinned && !ok {
			return &StaleLockError{Source: l.Sources[i].Name}
		}
	}
	return nil
}
