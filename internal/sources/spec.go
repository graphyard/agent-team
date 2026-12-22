// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package sources defines the tool sources that the core library declares:
// the format of a declaration, the hashes that detect a changed one, and the
// choice of a version with the checksums of a release.
package sources

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/graphyard/agent-team/internal/schema"
)

// Track says which version of a source is the newest.
type Track string

// The tracks.
const (
	// TrackReleases follows the newest semver tag. It is the default.
	TrackReleases Track = "releases"
	// TrackBranch follows the newest commit of the default branch.
	TrackBranch Track = "branch"
)

// Kind says where a source comes from.
type Kind string

// The kinds.
const (
	// KindGit is a git repository that agent-team checks out and prepares.
	KindGit Kind = "git"
	// KindRelease is a release with one archive for each platform.
	KindRelease Kind = "release"
)

// Spec is the declaration of one source in the library.yaml of the core
// library. The zero value is an empty declaration. A Spec is safe for
// concurrent reads.
type Spec struct {
	// Name is the source name.
	Name string
	// Kind is [KindGit] or [KindRelease].
	Kind Kind
	// URL is the git URL of a git source, or the release URL of a release
	// source.
	URL string
	// Track is [TrackReleases] or [TrackBranch].
	Track Track
	// Min is the lowest accepted version; empty for none.
	Min string
	// Tested is the version that this agent-team was tested with: a tag, or
	// a full commit for a branch.
	Tested string
	// Path is the folder of the repository that is the tool; empty for the
	// root. Git sources only.
	Path string
	// Add lists files and folders of the repository root that the prepared
	// copy also gets. Git sources only.
	Add []string
	// Exclude lists paths relative to Path that the prepared copy leaves
	// out. Git sources only.
	Exclude []string
	// Patches lists patch files as slash paths relative to the root of the
	// library that declares the source. Git sources only.
	Patches []string
	// Assets maps "<os>/<arch>" to the archive name. Release sources only.
	Assets map[string]string
	// Checksums is the name of the checksum file of the release. Release
	// sources only.
	Checksums string
	// Strip is the number of leading folders to remove from each archive
	// path. Release sources only.
	Strip int
}

type specDoc struct {
	Git       string            `json:"git"`
	Release   string            `json:"release"`
	Track     Track             `json:"track"`
	Min       string            `json:"min"`
	Tested    string            `json:"tested"`
	Path      string            `json:"path"`
	Add       []string          `json:"add"`
	Exclude   []string          `json:"exclude"`
	Patches   []string          `json:"patches"`
	Assets    map[string]string `json:"assets"`
	Checksums string            `json:"checksums"`
	Strip     int               `json:"strip"`
}

// ParseSpecs reads the value of the "sources" key of a library.yaml that
// passed schema validation. It sets Track to [TrackReleases] where the
// declaration has none. A nil or empty doc gives a nil map. A tested version
// below min, and a path or an add entry that is not a relative slash path
// inside the repository (see [fs.ValidPath]; a backslash and an add entry "."
// also fail), return a [*schema.ValidationError] that matches
// [schema.ErrInvalid]. Its File is empty and its Path is "/<name>/tested",
// "/<name>/path" or "/<name>/add/<index>", relative to the sources map; the
// caller adds the file and the prefix. The first error is the one of the
// first name in sorted order. The result shares nothing with doc. Safe for
// concurrent use.
func ParseSpecs(doc map[string]any) (map[string]Spec, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("sources: %w", err)
	}
	var docs map[string]specDoc
	err = json.Unmarshal(raw, &docs)
	if err != nil {
		return nil, fmt.Errorf("sources: %w", err)
	}
	var out map[string]Spec
	for _, name := range slices.Sorted(maps.Keys(docs)) {
		d := docs[name]
		s := Spec{
			Name: name, Kind: KindGit, URL: d.Git, Track: cmp.Or(d.Track, TrackReleases), Min: d.Min,
			Tested: d.Tested, Path: d.Path, Add: d.Add, Exclude: d.Exclude, Patches: d.Patches,
			Assets: d.Assets, Checksums: d.Checksums, Strip: d.Strip,
		}
		if d.Release != "" {
			s.Kind, s.URL = KindRelease, d.Release
		}
		if s.Min != "" && s.Track == TrackReleases && semver.Compare(vPrefix(s.Tested), vPrefix(s.Min)) < 0 {
			return nil, &schema.ValidationError{
				Path:    "/" + name + "/tested",
				Message: fmt.Sprintf("tested %s is below min %s", s.Tested, s.Min),
			}
		}
		err = checkPaths(&s)
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = make(map[string]Spec, len(docs))
		}
		out[name] = s
	}
	return out, nil
}

// checkPaths returns a [*schema.ValidationError] for the first path or add
// entry of s that is not a relative slash path inside the repository.
func checkPaths(s *Spec) error {
	bad := func(p string) bool { return !fs.ValidPath(p) || strings.Contains(p, `\`) }
	if s.Path != "" && bad(s.Path) {
		return pathError("/"+s.Name+"/path", "path", s.Path)
	}
	for i, a := range s.Add {
		if a == "." || bad(a) {
			return pathError("/"+s.Name+"/add/"+strconv.Itoa(i), "add", a)
		}
	}
	return nil
}

// pathError returns the [*schema.ValidationError] of the bad entry p of the
// field key at the JSON pointer ptr.
func pathError(ptr, key, p string) error {
	msg := key + " " + p + " is not a relative slash path inside the repository"
	return &schema.ValidationError{Path: ptr, Message: msg}
}

func vPrefix(v string) string {
	if strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

// PrepareHash returns the SHA-256 hex of the declaration that decides the
// prepared copy: Path, Add, Exclude, and the bytes of each patch file under
// root, in list order. root is the folder of the library that declares the
// source. A patch path that is absolute or leaves root returns a
// [*PatchPathError]; a patch file that cannot be read returns the read
// error. Safe for concurrent use.
//
//nolint:gocritic // a value receiver keeps the call simple on a map element
func (s Spec) PrepareHash(root string) (string, error) {
	h := sha256.New()
	putString(h, s.Path)
	putStrings(h, s.Add)
	putStrings(h, s.Exclude)
	for _, p := range s.Patches {
		if !fs.ValidPath(p) {
			return "", &PatchPathError{Source: s.Name, Patch: p}
		}
		file := filepath.Join(root, filepath.FromSlash(p))
		data, err := os.ReadFile(file) //nolint:gosec // p is checked by fs.ValidPath
		if err != nil {
			return "", fmt.Errorf("%s: patch %s: %w", s.Name, p, err)
		}
		putString(h, string(data))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// DeclHash returns the SHA-256 hex of the prepare hash (see
// [Spec.PrepareHash]) together with Kind, URL, Track, Min, Tested, Assets,
// Checksums and Strip. The lock file stores it as the recipe. Errors are
// those of PrepareHash. Safe for concurrent use.
//
//nolint:gocritic // a value receiver keeps the call simple on a map element
func (s Spec) DeclHash(root string) (string, error) {
	prep, err := s.PrepareHash(root)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fields := []string{
		prep, string(s.Kind), s.URL, string(s.Track), s.Min, s.Tested, s.Checksums, strconv.Itoa(s.Strip),
	}
	for _, f := range fields {
		putString(h, f)
	}
	keys := make([]string, 0, len(s.Assets))
	for k := range s.Assets {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	putString(h, strconv.Itoa(len(keys)))
	for _, k := range keys {
		putString(h, k)
		putString(h, s.Assets[k])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// putString writes s with its length, so that two lists of fields never
// give the same bytes.
func putString(h hash.Hash, s string) {
	_, _ = fmt.Fprintf(h, "%d:%s", len(s), s) //nolint:errcheck // a hash write never fails
}

func putStrings(h hash.Hash, list []string) {
	putString(h, strconv.Itoa(len(list)))
	for _, s := range list {
		putString(h, s)
	}
}
