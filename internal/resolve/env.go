// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package resolve resolves personas and teams: it merges the extends chain,
// the project patches, the team layers, the member with: layers and the
// session file, fills in the variables, renders the prompt and checks the
// capabilities and the tools of each member.
package resolve

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/version"
)

// projectLib is the name of the pseudo-library that holds the project files
// in .agent-team.
const projectLib = "project"

// errWrap prefixes an error with the name of its file or library.
const errWrap = "%s: %w"

// ErrNilArgument matches the error for a nil project, lock, library set or
// environment.
var ErrNilArgument = errors.New("nil argument")

// ErrPatchKind matches the [*PatchKindError] for a project patch whose
// target is of another kind.
var ErrPatchKind = errors.New("patch target of another kind")

// PatchKindError reports a project patch file whose target is not of the
// kind of its folder: a file in personas/ patches only a persona, and a file
// in teams/ only a team. It matches [ErrPatchKind]. A *PatchKindError is
// safe for concurrent reads.
type PatchKindError struct {
	File   string // File names the patch file, for example "project:personas/p.yaml".
	Target string // Target is the patches: reference in "lib:path" form.
	Kind   string // Kind is the kind that the folder holds: "persona" or "team".
}

// Error returns "<file>: patches <target>, which is not a <kind>".
func (e *PatchKindError) Error() string {
	return e.File + ": patches " + e.Target + ", which is not a " + e.Kind
}

// Unwrap returns [ErrPatchKind].
func (*PatchKindError) Unwrap() error { return ErrPatchKind }

// Env is the input of a resolution: the project, its lock and the loaded
// libraries, which include the core library and the project pseudo-library
// "project". An Env without a Project or Libs resolves nothing: its
// methods return [ErrNilArgument] or no teams. Env is safe for concurrent
// use if no caller changes its fields.
type Env struct {
	// Project is the project.
	Project *project.Project
	// Lock is the lock of the project.
	Lock *project.Lock
	// Libs holds the core library, the extension libraries and the project
	// pseudo-library.
	Libs *library.Set
	// Sources maps the name of each locked tool source to its absolute
	// folder in the cache; nil means no sources.
	Sources map[string]string
	// Platform is the "<os>/<arch>" that the release folders of Sources are
	// for; empty means the platform of the running program.
	Platform string
	// DataDir is the agent-team data folder. [Open] and [OpenNoPrepare] set it
	// from [library.DataDir]. Empty means that a persona that uses
	// {{team.work_dir}} fails with an unknown variable error.
	DataDir string
}

// NewEnv returns an environment with the given parts. It keeps the pointers;
// the caller does not change them after the call. Nil parts give an
// environment whose methods return [ErrNilArgument].
func NewEnv(p *project.Project, l *project.Lock, libs *library.Set) *Env {
	return &Env{Project: p, Lock: l, Libs: libs}
}

// Open loads the core library of o, checks that l is current for p, fetches
// the locked libraries into the cache of o and loads them with the core
// library and the project pseudo-library rooted at p.Dir, then checks the
// requires: entries of each library. Then it prepares each locked source in
// the cache ([locking.EnsureSources]) and records its folder in Sources. The
// check of the lock comes first, so a stale lock prepares nothing.
//
// A nil p or l returns an error that matches [ErrNilArgument]. A stale lock
// returns the error of [project.Lock.CheckCurrent]; a library whose name
// differs from project.yaml returns a [*locking.NameMismatchError]; an unmet
// requirement returns a [*locking.RequiresError]; it returns the errors of
// [locking.EnsureSources]. Safe for concurrent use.
func Open(ctx context.Context, p *project.Project, l *project.Lock, o locking.Options) (*Env, error) {
	env, core, err := openLibs(ctx, p, l, &o)
	if err != nil {
		return nil, err
	}
	env.Sources, err = locking.EnsureSources(ctx, l, core, &o.Fetcher)
	if err != nil {
		return nil, err
	}
	return env, nil
}

// OpenNoPrepare works as [Open], but it does not prepare the sources: Sources
// holds the folder of each locked source as [locking.SourceDirs] gives it,
// also when the folder does not exist. It never writes a source to the cache.
// As Open does, it puts the core library and each locked library that is not there
// into the cache, and this can need the network. It returns the errors of Open, with
// those of [locking.SourceDirs] in place of those of [locking.EnsureSources]. Safe for
// concurrent use.
func OpenNoPrepare(ctx context.Context, p *project.Project, l *project.Lock, o locking.Options) (*Env, error) {
	env, core, err := openLibs(ctx, p, l, &o)
	if err != nil {
		return nil, err
	}
	env.Sources, err = locking.SourceDirs(l, core, &o.Fetcher)
	if err != nil {
		return nil, err
	}
	return env, nil
}

// openLibs is the part of [Open] before the sources. It returns the
// environment without Sources, and the core library.
func openLibs(
	ctx context.Context, p *project.Project, l *project.Lock, o *locking.Options,
) (*Env, *library.Library, error) {
	if p == nil || l == nil {
		return nil, nil, fmt.Errorf("open: %w", ErrNilArgument)
	}
	cacheDir := o.Fetcher.CacheDir
	core, err := library.CoreFrom(o.Core, cacheDir)
	if err != nil {
		return nil, nil, fmt.Errorf("built-in library: %w", err)
	}
	recipes, err := core.Recipes()
	if err != nil {
		return nil, nil, fmt.Errorf("built-in library: %w", err)
	}
	err = l.CheckCurrent(p, version.Version, core.ContentHash, recipes)
	if err != nil {
		return nil, nil, err
	}
	items := make([]gitcache.Item, len(p.Libraries))
	entries := make([]project.LockedLib, len(p.Libraries))
	for i, s := range p.Libraries {
		e, _ := l.Entry(s.Name) // CheckCurrent made sure that it exists
		entries[i] = e
		items[i] = gitcache.Item{Name: e.Name, Git: e.Git, Commit: e.Commit}
	}
	err = gitcache.Fetch(ctx, cacheDir, items)
	if err != nil {
		return nil, nil, fmt.Errorf("fetch libraries: %w", err)
	}
	libs := []*library.Library{core}
	for i := range entries {
		lib, lerr := loadLocked(cacheDir, &entries[i])
		if lerr != nil {
			return nil, nil, lerr
		}
		libs = append(libs, lib)
	}
	err = locking.CheckRequires(libs)
	if err != nil {
		return nil, nil, err
	}
	set, err := library.NewSet(append(libs, &library.Library{Name: projectLib, Root: p.Dir})...)
	if err != nil {
		return nil, nil, fmt.Errorf("libraries: %w", err)
	}
	env := NewEnv(p, l, set)
	env.Platform = o.Fetcher.InstallPlatform()
	env.DataDir, err = library.DataDir()
	if err != nil {
		return nil, nil, err
	}
	return env, core, nil
}

func loadLocked(cacheDir string, e *project.LockedLib) (*library.Library, error) {
	dir, err := gitcache.Path(cacheDir, e.Git, e.Commit)
	if err != nil {
		return nil, fmt.Errorf(errWrap, e.Name, err)
	}
	lib, err := library.Load(dir)
	if err != nil {
		return nil, fmt.Errorf(errWrap, e.Name, err)
	}
	if lib.Name != e.Name {
		return nil, &locking.NameMismatchError{Git: e.Git, Library: lib.Name, Project: e.Name}
	}
	lib.Commit, lib.Git, lib.RefName = e.Commit, e.Git, e.Ref
	return lib, nil
}

// Source is one file that contributed to a team or a member. Library and
// Path name it inside its library. The session file, and a file that no
// library holds, has an empty Library and a Path relative to the folder of
// the session file. Version is the commit of the
// library, the version of the core library, or empty for project and session
// files. SHA256 is the hex SHA-256 of the content and Abs the absolute path.
// The zero value names no file. A Source is safe for concurrent reads.
type Source struct {
	Library, Path, Version, SHA256, Abs string
}

// layerFile is one decoded input file.
type layerFile struct {
	abs     string
	display string           // name in error messages
	lib     *library.Library // nil for the session file
	doc     map[string]any
	src     Source
}

// resolver holds the state of one Team call.
type resolver struct {
	env           *Env
	sessionFile   string                   // absolute path, or empty
	sessionDir    string                   // folder of the session file, or empty
	files         map[string]*layerFile    // by absolute path
	patches       map[string][]*layerFile  // project patches by target ref
	patchFiles    map[string]bool          // absolute paths of project patch files
	personas      map[string]*persona      // resolved personas by ref
	protocolFiles map[string]*protocolFile // parsed protocol files by absolute path
	protocols     map[string]protocol      // merged protocols by name
}

func newResolver(e *Env, sessionFile string) *resolver {
	var sessionDir string
	if sessionFile != "" {
		sessionDir = filepath.Dir(sessionFile)
	}
	return &resolver{
		env:         e,
		sessionFile: sessionFile,
		sessionDir:  sessionDir,
		files:       map[string]*layerFile{},
		patches:     map[string][]*layerFile{},
		patchFiles:  map[string]bool{},
		personas:    map[string]*persona{},

		protocolFiles: map[string]*protocolFile{},
		protocols:     map[string]protocol{},
	}
}

// parseRef parses a persona, team or capability reference. An unqualified
// reference is in defaultLib. A path without a slash is a name in folder dir.
// A ".yaml" extension is dropped.
func parseRef(s, defaultLib, dir string) (library.Ref, error) {
	r, err := library.ParseRef(s, defaultLib)
	if err != nil {
		return library.Ref{}, fmt.Errorf("reference: %w", err)
	}
	if !strings.Contains(r.Path, "/") {
		r.Path = dir + "/" + r.Path
	}
	r.Path = strings.TrimSuffix(r.Path, ".yaml")
	return r, nil
}

// libName returns the library that unqualified references of f resolve in.
func libName(f *layerFile) string {
	if f.lib == nil {
		return projectLib
	}
	return f.lib.Name
}

// file returns the absolute path of r. A project patch file is not a
// persona or a team of its own, so it is not found.
func (r *resolver) file(ref library.Ref) (string, *library.Library, error) {
	abs, lib, err := r.env.Libs.File(ref, ".yaml")
	if err != nil {
		return "", nil, err
	}
	if r.patchFiles[abs] {
		return "", nil, fmt.Errorf("%s %w", ref, library.ErrNotFound)
	}
	return abs, lib, nil
}

// read decodes and checks the file abs of lib as kind. A nil lib marks the
// session file. Each file is read once for each resolver.
func (r *resolver) read(abs string, lib *library.Library, kind schema.Kind) (*layerFile, error) {
	if f, ok := r.files[abs]; ok {
		return f, nil
	}
	data, err := os.ReadFile(abs) //nolint:gosec // the path comes from a library or the caller
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	src := r.source(abs, lib, data)
	display := abs
	if lib != nil {
		display = lib.Name + ":" + src.Path
	}
	var doc any
	err = schema.DecodeYAML(display, data, &doc)
	if err != nil {
		return nil, err
	}
	n, ok := asMap(doc)["schema"].(int)
	if ok {
		err = schema.CheckVersion(display, n)
		if err != nil {
			return nil, err
		}
	}
	if hasPromptList(kind, doc) {
		return nil, &PromptListError{File: display, Library: extensionName(lib)}
	}
	err = schema.Validate(kind, display, doc)
	if err != nil {
		return nil, err
	}
	f := &layerFile{abs: abs, display: display, lib: lib, doc: asMap(doc), src: src}
	r.files[abs] = f
	return f, nil
}

// extensionName returns the name of lib when it is an extension library,
// else "". A nil lib marks the session file.
func extensionName(lib *library.Library) string {
	if lib == nil || lib.Name == projectLib || lib.Name == coreLib {
		return ""
	}
	return lib.Name
}

// hasPromptList reports whether doc, which is of kind, has a prompt that is
// a list: the prompt of a persona layer, or the with: prompt of a member of
// a team layer.
func hasPromptList(kind schema.Kind, doc any) bool {
	if kind == schema.PersonaLayer {
		return asList(asMap(doc)[keyPrompt]) != nil
	}
	if kind != schema.TeamLayer {
		return false
	}
	for _, mv := range asMap(asMap(doc)[keyMembers]) {
		if asList(asMap(asMap(mv)["with"])[keyPrompt]) != nil {
			return true
		}
	}
	return false
}

// asMap returns v as a map, or nil.
func asMap(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return m
}

// asList returns v as a list, or nil.
func asList(v any) []any {
	l, ok := v.([]any)
	if !ok {
		return nil
	}
	return l
}

// asString returns v as a string, or "".
func asString(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// fileVersion returns the version that the manifest records for a file of lib:
// the commit of an extension library, the version of the core library, and
// nothing for a project file.
func fileVersion(lib *library.Library) string {
	switch {
	case lib.Commit != "":
		return lib.Commit
	case lib.Name == coreLib:
		return lib.Version
	default:
		return ""
	}
}

// source describes the file abs with content data. A nil lib marks a file
// outside the libraries, unless the file is inside one.
func (r *resolver) source(abs string, lib *library.Library, data []byte) Source {
	sum := sha256.Sum256(data)
	s := Source{Abs: abs, SHA256: hex.EncodeToString(sum[:])}
	root := r.sessionDir
	if lib == nil && abs != r.sessionFile {
		lib, _, _ = r.env.Libs.Attribute(abs)
	}
	if lib != nil {
		root = lib.Root
		s.Library = lib.Name
		s.Version = fileVersion(lib)
	}
	s.Path = filepath.ToSlash(abs)
	if within(root, abs) {
		rel, err := filepath.Rel(root, abs)
		if err == nil {
			s.Path = filepath.ToSlash(rel)
		}
	}
	return s
}

// within reports whether p is inside the folder dir. An empty dir holds
// nothing.
func within(dir, p string) bool {
	if dir == "" {
		return false
	}
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// readSource reads the file abs and records it as a source.
func (r *resolver) readSource(abs string) (string, Source, error) {
	data, err := os.ReadFile(abs) //nolint:gosec // the path comes from a checked include
	if err != nil {
		return "", Source{}, fmt.Errorf("read: %w", err)
	}
	return string(data), r.source(abs, nil, data), nil
}

// scanProject reads each project persona and team file and records the
// patches. Patches of one target apply in file-name order.
func (r *resolver) scanProject() error {
	lib, err := r.env.Libs.Get(projectLib)
	if err != nil {
		return nil //nolint:nilerr // an environment without a project library has no patches
	}
	type patch struct {
		target library.Ref
		file   *layerFile
	}
	var patches []patch
	for _, kind := range []struct {
		dir    string
		noun   string
		schema schema.Kind
	}{{"personas", "persona", schema.PersonaLayer}, {"teams", "team", schema.TeamLayer}} {
		names, err := yamlFiles(r.env.Libs, lib, kind.dir)
		if err != nil {
			return err
		}
		for _, name := range names {
			f, err := r.read(filepath.Join(lib.Root, kind.dir, name), lib, kind.schema)
			if err != nil {
				return err
			}
			ref, ok, err := patchTarget(f, kind.dir, kind.noun)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			r.patchFiles[f.abs] = true
			r.patches[ref.String()] = append(r.patches[ref.String()], f)
			patches = append(patches, patch{ref, f})
		}
	}
	for _, p := range patches {
		_, _, err := r.file(p.target)
		if err != nil {
			return fmt.Errorf("%s: patches: %w", p.file.display, err)
		}
	}
	return nil
}

// patchTarget returns the target of the project file f in folder dir, whose
// files are of the kind noun. ok is false when f patches nothing.
func patchTarget(f *layerFile, dir, noun string) (library.Ref, bool, error) {
	target := asString(f.doc["patches"])
	if target == "" {
		return library.Ref{}, false, nil
	}
	ref, err := parseRef(target, projectLib, dir)
	if err != nil {
		return library.Ref{}, false, fmt.Errorf(errWrap, f.display, err)
	}
	if !strings.HasPrefix(ref.Path, dir+"/") {
		return library.Ref{}, false, &PatchKindError{File: f.display, Target: ref.String(), Kind: noun}
	}
	return ref, true, nil
}

// yamlFiles returns the names of the .yaml files in folder of lib, sorted. It
// returns none when [library.Set.ReadDir] gives an error that matches
// [os.ErrNotExist], and else its error, wrapped.
func yamlFiles(libs *library.Set, lib *library.Library, folder string) ([]string, error) {
	dir := filepath.Join(lib.Root, folder)
	entries, err := libs.ReadDir(lib.Root, dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
			out = append(out, e.Name())
		}
	}
	return out, nil
}
