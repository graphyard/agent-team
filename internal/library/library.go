// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library

import (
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
	"github.com/graphyard/agent-team/internal/sources"
)

// ErrNotFound matches the error for a library or file that does not exist.
var ErrNotFound = errors.New("not found")

// ErrOutsideLibrary matches the [*OutsideError] that [IncludePath] returns.
var ErrOutsideLibrary = errors.New("outside library")

// ErrDuplicateName matches the error that [NewSet] returns for two libraries
// with the same name.
var ErrDuplicateName = errors.New("duplicate library name")

// ErrNilLibrary matches the error that [NewSet] returns for a nil library.
var ErrNilLibrary = errors.New("nil library")

// ErrSourcesNotCore matches the [*SourcesNotCoreError] that [Load] returns.
var ErrSourcesNotCore = errors.New("only the built-in library can declare sources")

const errFmt = "%s: %w"

// OutsideError reports an include path that leaves its library. It matches
// [ErrOutsideLibrary]. A *OutsideError is safe for concurrent reads.
type OutsideError struct {
	Spec    string
	Library string
}

// Error returns "<spec>: outside library <name>".
func (e *OutsideError) Error() string {
	if e == nil {
		return ErrOutsideLibrary.Error()
	}
	return fmt.Sprintf("%s: outside library %s", e.Spec, e.Library)
}

// Unwrap returns [ErrOutsideLibrary].
func (*OutsideError) Unwrap() error { return ErrOutsideLibrary }

// SourcesNotCoreError reports a library other than core that declares
// sources. It matches [ErrSourcesNotCore]. A *SourcesNotCoreError is safe for
// concurrent reads.
type SourcesNotCoreError struct {
	Library string // Library is the library name.
}

// Error returns "library <name>: only the built-in library can declare
// sources".
func (e *SourcesNotCoreError) Error() string {
	if e == nil {
		return ErrSourcesNotCore.Error()
	}
	return fmt.Sprintf("library %s: %s", e.Library, ErrSourcesNotCore)
}

// Unwrap returns [ErrSourcesNotCore].
func (*SourcesNotCoreError) Unwrap() error { return ErrSourcesNotCore }

// Library is a loaded library. Name, Root and Requires come from the folder;
// Version also comes from library.yaml. The other fields are set by the
// caller that fetched the library (locking). The zero value is an empty
// library without a root. Library is not safe for concurrent use if a caller
// changes it; read-only use is safe.
type Library struct {
	// Name is the library name from library.yaml.
	Name string
	// Root is the absolute path of the library folder.
	Root string
	// Version is the library version; empty when library.yaml has none.
	Version string
	// Commit is the resolved git commit; empty for core and local libraries.
	Commit string
	// ContentHash is the "sha256:" hash of the library content, if known.
	ContentHash string
	// Git is the git URL the library was fetched from, if any.
	Git string
	// RefName is the git ref the library was fetched at, if any.
	RefName string
	// Requires maps a library name to its minimum version ("" for none).
	Requires map[string]string
	// CoreTools lists the core tools of the core library: the names of its
	// capabilities that each member gets. It is nil for another library.
	CoreTools []string
	// Sources maps a source name to its declaration. It is nil for a library
	// without sources.
	Sources map[string]sources.Spec
}

type libraryFile struct {
	Name      string             `yaml:"name"`
	Schema    int                `yaml:"schema"`
	Version   string             `yaml:"version"`
	Requires  map[string]*string `yaml:"requires"`
	CoreTools []string           `yaml:"core_tools"`
	Sources   map[string]any     `yaml:"sources"`
}

// Load reads and checks root/library.yaml. Only a library named "core" can
// list core_tools or declare sources; another library that declares sources
// returns a [*SourcesNotCoreError] that matches [ErrSourcesNotCore]. A schema
// newer than this build returns an error that matches [schema.ErrUnsupportedSchema]; a file that
// does not match the schema returns one that matches [schema.ErrInvalid].
// A missing file returns an error that matches [os.ErrNotExist]. Root in the
// result is the absolute form of root. Safe for concurrent use.
func Load(root string) (*Library, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("library %s: %w", root, err)
	}
	file := filepath.Join(abs, "library.yaml")
	data, err := os.ReadFile(file) //nolint:gosec // the caller names the library folder
	if err != nil {
		return nil, fmt.Errorf("read library: %w", err)
	}
	var doc map[string]any
	err = yaml.Unmarshal(data, &doc)
	if err != nil {
		return nil, fmt.Errorf(errFmt, file, err)
	}
	var lf libraryFile
	err = yaml.Unmarshal(data, &lf)
	if err != nil {
		return nil, fmt.Errorf(errFmt, file, err)
	}
	err = schema.CheckVersion(file, lf.Schema)
	if err != nil {
		return nil, err
	}
	err = schema.Validate(schema.Library, file, doc)
	if err != nil {
		return nil, err
	}
	var specs map[string]sources.Spec
	if lf.Sources != nil {
		if lf.Name != "core" {
			return nil, &SourcesNotCoreError{Library: lf.Name}
		}
		specs, err = sources.ParseSpecs(lf.Sources)
		if verr, ok := errors.AsType[*schema.ValidationError](err); ok {
			verr.File, verr.Path = file, "/sources"+verr.Path
		}
		if err != nil {
			return nil, err
		}
	}
	req := make(map[string]string, len(lf.Requires))
	for k, v := range lf.Requires {
		if v != nil {
			req[k] = *v
		} else {
			req[k] = ""
		}
	}
	return &Library{
		Name: lf.Name, Root: abs, Version: lf.Version, Requires: req, CoreTools: lf.CoreTools, Sources: specs,
	}, nil
}

// UnknownSource returns the error for the source name, which l does not declare. It
// names the sources that l has: a nil l has none. Safe for concurrent use.
func (l *Library) UnknownSource(name string) error {
	e := &sources.UnknownSourceError{Name: name}
	if l != nil {
		e.Known = slices.Collect(maps.Keys(l.Sources))
	}
	return e
}

// Recipes maps the name of each source of l to its recipe, the
// [sources.Spec.DeclHash] with l.Root as the root. A nil l or a library
// without sources gives an empty map. It returns the errors of DeclHash. Safe
// for concurrent use.
func (l *Library) Recipes() (map[string]string, error) {
	out := map[string]string{}
	if l == nil {
		return out, nil
	}
	for name := range l.Sources {
		r, err := l.Sources[name].DeclHash(l.Root)
		if err != nil {
			return nil, err
		}
		out[name] = r
	}
	return out, nil
}

// Set is an ordered collection of libraries with unique names. Set is safe
// for concurrent reads. The zero value is an empty set.
type Set struct {
	libs    []*Library
	readDir func(dir string) ([]fs.DirEntry, error) // nil means os.ReadDir
}

// NewSet returns a set of libs in the given order. Two libraries with the
// same name, or a nil library, return an error; the duplicate error matches
// [ErrDuplicateName].
func NewSet(libs ...*Library) (*Set, error) {
	s := &Set{}
	seen := map[string]bool{}
	for _, l := range libs {
		if l == nil {
			return nil, ErrNilLibrary
		}
		if seen[l.Name] {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateName, l.Name)
		}
		seen[l.Name] = true
		s.libs = append(s.libs, l)
	}
	return s, nil
}

// Get returns the library called name. An unknown name returns an error that
// matches [ErrNotFound]. A nil set has no libraries.
func (s *Set) Get(name string) (*Library, error) {
	if s != nil {
		for _, l := range s.libs {
			if l.Name == name {
				return l, nil
			}
		}
	}
	return nil, fmt.Errorf("library %s: %w", name, ErrNotFound)
}

// Names returns the library names in insertion order. The slice is a copy.
func (s *Set) Names() []string {
	if s == nil {
		return nil
	}
	out := make([]string, 0, len(s.libs))
	for _, l := range s.libs {
		out = append(out, l.Name)
	}
	return out
}

// File returns the absolute path of r in its library. When the last element
// of the path has no extension, ext (for example ".yaml") is added. A missing
// library or file returns an error that matches [ErrNotFound]; the file
// message is "<ref> not found". A file is missing when the disk does not find
// it, and also when [Set.Exact] reports that a name of its path is not there.
// File returns each other error of Exact, such as a folder that cannot be
// listed, with the reference.
func (s *Set) File(r Ref, ext string) (string, *Library, error) {
	lib, err := s.Get(r.Lib)
	if err != nil {
		return "", nil, err
	}
	p := filepath.FromSlash(r.Path)
	if filepath.Ext(p) == "" {
		p += ext
	}
	abs := filepath.Join(lib.Root, p)
	if !Within(lib.Root, abs) {
		return "", nil, &OutsideError{Spec: r.String(), Library: lib.Name}
	}
	found, err := s.find(lib.Root, abs)
	if err != nil {
		return "", nil, fmt.Errorf(errFmt, r, err)
	}
	if !found {
		return "", nil, fmt.Errorf("%s %w", r, ErrNotFound)
	}
	if !resolvedWithin(lib.Root, abs) {
		return "", nil, &OutsideError{Spec: r.String(), Library: lib.Name}
	}
	return abs, lib, nil
}

// Attribute finds the library that holds the absolute path abs and returns
// that library with the slash-separated path relative to its root. ok is
// false when no library holds abs.
func (s *Set) Attribute(abs string) (*Library, string, bool) {
	if s == nil {
		return nil, "", false
	}
	for _, l := range s.libs {
		if Within(l.Root, abs) {
			rel, err := filepath.Rel(l.Root, abs)
			if err != nil {
				continue
			}
			return l, filepath.ToSlash(rel), true
		}
	}
	return nil, "", false
}

// resolvedWithin reports whether p, with symbolic links resolved, is inside
// root, with symbolic links resolved. An unresolvable path is outside.
func resolvedWithin(root, p string) bool {
	r, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	q, err := filepath.EvalSymlinks(p)
	if err != nil {
		return false
	}
	return Within(r, q)
}

// Within reports whether the path p is root or below it. It compares the texts,
// and resolves no link. A relative path is below no absolute one. Safe for
// concurrent use.
func Within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// IncludePath resolves the include path spec of a file in fileDir. It
// returns the path that [IncludeFile] returns, and it takes the same inputs
// and returns the same errors.
func IncludePath(spec, fileDir string, lib *Library, s *Set) (string, error) {
	abs, _, err := IncludeFile(spec, fileDir, lib, s)
	return abs, err
}

// SplitInclude splits the text of an include at its first "#" into the path of
// the file and the role of a protocol section. found is false when spec has no
// "#". An empty spec gives "", "", false. Safe for concurrent use.
//
//nolint:nonamedreturns // the names tell the two strings apart
func SplitInclude(spec string) (path, role string, found bool) {
	return strings.Cut(spec, "#")
}

// IncludeFile resolves the include path spec of a file in fileDir. A spec
// that starts with "./" or "../" is relative to fileDir. A "lib:path" spec is
// relative to the root of the named library in s. Any other spec is relative
// to the root of lib. A nil lib marks a session file: its root is fileDir, and
// only a "lib:path" spec is checked against a library root. A file of a library
// may not resolve outside that library: the error is an [*OutsideError]. The
// result must exist, or the error names spec. It exists only when [Set.Exact]
// of s finds it. Exact starts at the root of the named library for a "lib:path"
// spec, and else at the root of lib. For a session file with any other spec
// there is no lib: Exact starts at fileDir and compares the names of the path
// from fileDir to the file, also after a "..". When the disk does not find the
// result, or Exact reports that a name is not there, the error matches
// [ErrNotFound]. Each other error of Exact, such as a folder that cannot be
// listed, is returned with spec.
//
// The returned library bounds the result: the named library for a qualified
// spec, otherwise lib. So it is nil for a session file with a spec that is not
// qualified, and it is nil on an error.
func IncludeFile(spec, fileDir string, lib *Library, s *Set) (string, *Library, error) {
	var abs string
	target := lib // library whose root bounds the result
	switch {
	case strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../"):
		abs = filepath.Join(fileDir, filepath.FromSlash(spec))
	case isQualified(spec):
		r, err := ParseRef(spec, "")
		if err != nil {
			return "", nil, err
		}
		l, err := s.Get(r.Lib)
		if err != nil {
			return "", nil, fmt.Errorf(errFmt, spec, err)
		}
		target = l
		abs = filepath.Join(l.Root, filepath.FromSlash(r.Path))
	default:
		root := fileDir
		if lib != nil {
			root = lib.Root
		}
		abs = filepath.Join(root, filepath.FromSlash(spec))
	}
	if target != nil && !Within(target.Root, abs) {
		return "", nil, &OutsideError{Spec: spec, Library: target.Name}
	}
	root := fileDir
	if target != nil {
		root = target.Root
	}
	found, err := s.find(root, abs)
	if err != nil {
		return "", nil, fmt.Errorf(errFmt, spec, err)
	}
	if !found {
		return "", nil, fmt.Errorf(errFmt, spec, ErrNotFound)
	}
	if target != nil && !resolvedWithin(target.Root, abs) {
		return "", nil, &OutsideError{Spec: spec, Library: target.Name}
	}
	return abs, target, nil
}

func isQualified(spec string) bool {
	i := strings.IndexByte(spec, ':')
	return i > 0 && !strings.ContainsRune(spec[:i], '/')
}
