// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/graphyard/agent-team/internal/gitcache"
)

const (
	dirPerm    = 0o755
	filePerm   = 0o644
	execBits   = 0o111
	tempPrefix = ".tmp-"
	hashDigits = 16
	wrapName   = "%s: %w"
)

var (
	errNotFile = errors.New("not a file or a folder")
	errCycle   = errors.New("makes a cycle")
)

// Dir returns the cache folder of the source s at the version r, without
// network access and without writes. root is the folder of the library that
// declares s; Dir reads its patch files for the prepare hash.
//
// A git source gives <CacheDir>/sources/<name>/<commit>-<first 16 hex digits
// of the prepare hash>; a release source gives
// <CacheDir>/releases/<name>/<version>-<os>-<arch> for the platform of f.
// An empty CacheDir gives a path relative to the working folder.
//
// It returns a [*gitcache.InvalidError] for a commit that is not a full
// 40-character hash, the errors of [Spec.PrepareHash], a [*MissingAssetError]
// when s or r has no archive for the platform, and an [*InvalidVersionError]
// for a release version that is not semver. A nil f works as a zero Fetcher.
// It is safe for concurrent use.
//
//nolint:gocritic // a value parameter keeps the call simple on a map element
func (f *Fetcher) Dir(s Spec, r Resolved, root string) (string, error) {
	if s.Kind == KindRelease {
		plat := f.platform()
		if s.Assets[plat] == "" || r.Assets[plat] == "" {
			return "", missingAsset(s.Name, r.Version, plat)
		}

		if !isVersion(r.Version) {
			return "", &InvalidVersionError{Source: s.Name, Version: r.Version}
		}

		return filepath.Join(f.cacheDir(), "releases", s.Name,
			r.Version+"-"+strings.ReplaceAll(plat, platformSep, "-")), nil
	}

	if !gitcache.IsCommit(r.Commit) {
		return "", &gitcache.InvalidError{Value: r.Commit, Reason: "not a full 40-character commit"}
	}

	hash, err := s.PrepareHash(root)
	if err != nil {
		return "", err
	}

	return filepath.Join(f.cacheDir(), "sources", s.Name, r.Commit+"-"+hash[:hashDigits]), nil
}

// Ensure makes the folder of [Fetcher.Dir] when it does not exist, and
// returns it. root is the folder of the library that declares s.
//
// For a git source it fetches the commit into the git cache, copies Path and
// the Add files, follows symbolic links, removes the Exclude paths and applies
// the patches with git apply. For a release source it downloads the archive of
// the platform to <CacheDir>/downloads/<sha256>.tar.gz, checks its SHA-256
// against r.Assets, and unpacks it with Strip leading folders removed. A
// download that exists is used without network access. Each file gets the
// mode 0755 when the source has an executable bit, else 0644; each folder
// gets 0755.
//
// Ensure writes into a temporary folder next to the target and renames it
// into place. When another call placed the folder first, Ensure succeeds. A
// failure leaves no folder at the target. A leftover temporary folder of a
// killed run does not change the result.
//
// It returns the errors of [Fetcher.Dir]; for a git source the error of
// [gitcache.Fetch], a [*LinkError] that matches [ErrLink], an
// [*ExcludeError] that matches [ErrExclude], and a [*PatchError] that matches
// [ErrPatch] with an empty Locked; for a release source a
// [*MalformedChecksumError] for a locked checksum that is not a SHA-256 in
// hex, an [*HTTPError] (also for a download larger than 1 GiB), a
// [*ChecksumError] that matches [ErrChecksum], and an [*ArchiveError] that
// matches [ErrArchive] (also for files larger than 4 GiB in total). A nil f works as a zero Fetcher.
// It is safe for concurrent use, also across processes.
//
//nolint:gocritic // a value parameter keeps the call simple on a map element
func (f *Fetcher) Ensure(ctx context.Context, s Spec, r Resolved, root string) (string, error) {
	dir, err := f.Dir(s, r, root)
	if err != nil {
		return "", err
	}

	if exists(dir) {
		return dir, nil
	}

	if s.Kind == KindRelease {
		err = f.install(ctx, &s, r, dir)
	} else {
		err = build(dir, func(tmp string) error { return f.prepare(ctx, &s, r, root, tmp) })
	}

	if err != nil {
		return "", err
	}

	return dir, nil
}

// prepare writes the prepared copy of a git source into tmp.
func (f *Fetcher) prepare(ctx context.Context, s *Spec, r Resolved, root, tmp string) error {
	checkout, err := gitcache.Path(f.cacheDir(), s.URL, r.Commit)
	if err != nil {
		return fmt.Errorf(wrapName, s.Name, err)
	}

	err = gitcache.Fetch(ctx, f.cacheDir(), []gitcache.Item{{Name: s.Name, Git: s.URL, Commit: r.Commit}})
	if err != nil {
		return err // the error starts with the name of the source
	}

	repo, err := os.OpenRoot(checkout)
	if err != nil {
		return fmt.Errorf(wrapName, s.Name, err)
	}

	defer repo.Close() //nolint:errcheck // the root is only read

	c := copier{source: s.Name, repo: repo}

	err = c.copy(path.Clean(s.Path), tmp, nil)
	if err != nil {
		return err
	}

	for _, a := range s.Add {
		if !filepath.IsLocal(a) {
			return &LinkError{Source: s.Name, Path: a}
		}

		err = c.copy(path.Clean(a), filepath.Join(tmp, filepath.FromSlash(a)), nil)
		if err != nil {
			return err
		}
	}

	err = exclude(s, r, tmp)
	if err != nil {
		return err
	}

	return patch(ctx, s, r, root, tmp)
}

// copier copies files out of a git checkout and follows symbolic links that
// stay inside it.
type copier struct {
	source string
	repo   *os.Root
}

// copy copies the file or folder rel of the checkout (a slash path) to dst.
// stack holds the folders that contain rel, to find a link cycle.
func (c *copier) copy(rel, dst string, stack []os.FileInfo) error {
	info, err := c.repo.Lstat(rel)
	if err == nil && info.Mode()&fs.ModeSymlink != 0 {
		info, err = c.repo.Stat(rel)
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: link %s has no target: %w", c.source, rel, err)
		}
	}

	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf(wrapName, c.source, err)
	case err != nil:
		// os.Root refuses a path that resolves outside the checkout.
		return &LinkError{Source: c.source, Path: rel}
	case info.IsDir():
		return c.copyDir(rel, dst, info, stack)
	case info.Mode().IsRegular():
		return c.copyFile(rel, dst, info.Mode())
	default:
		return fmt.Errorf("%s: %s: %w", c.source, rel, errNotFile)
	}
}

func (c *copier) copyDir(rel, dst string, info os.FileInfo, stack []os.FileInfo) error {
	for _, a := range stack {
		if os.SameFile(a, info) {
			return fmt.Errorf("%s: link %s %w", c.source, rel, errCycle)
		}
	}

	// writeFile makes the folders; a git tree has no empty folder.
	entries, err := fs.ReadDir(c.repo.FS(), rel)
	if err != nil {
		return fmt.Errorf(wrapName, c.source, err)
	}

	stack = append(stack, info)
	for _, e := range entries {
		err = c.copy(path.Join(rel, e.Name()), filepath.Join(dst, e.Name()), stack)
		if err != nil {
			return err
		}
	}

	return nil
}

func (c *copier) copyFile(rel, dst string, mode fs.FileMode) error {
	src, err := c.repo.Open(rel)
	if err != nil {
		return fmt.Errorf(wrapName, c.source, err)
	}

	defer src.Close() //nolint:errcheck // the file is only read

	err = writeFile(dst, src, mode)
	if err != nil {
		return fmt.Errorf(wrapName, c.source, err)
	}

	return nil
}

// exclude removes the Exclude paths of s from tmp.
func exclude(s *Spec, r Resolved, tmp string) error {
	for _, e := range s.Exclude {
		rel := strings.TrimSuffix(e, "/")
		bad := &ExcludeError{Source: s.Name, Path: e, Version: r.label()}

		if !filepath.IsLocal(rel) || path.Clean(rel) == "." {
			bad.Kind = ExcludeNotInside

			return bad
		}

		p := filepath.Join(tmp, filepath.FromSlash(rel))

		info, err := os.Lstat(p)
		if err != nil || rel != e && !info.IsDir() {
			return bad
		}

		err = os.RemoveAll(p)
		if err != nil {
			return fmt.Errorf(wrapName, s.Name, err)
		}
	}

	return nil
}

// patch applies the patches of s in tmp with git apply. GIT_CEILING_DIRECTORIES
// keeps git from taking a repository that holds the cache for its own.
func patch(ctx context.Context, s *Spec, r Resolved, root, tmp string) error {
	// Both paths are absolute: git runs in tmp, and git ignores a relative
	// ceiling.
	absRoot, err := filepath.Abs(root)
	ceiling, cerr := filepath.Abs(filepath.Dir(tmp))

	err = errors.Join(err, cerr)
	if err != nil {
		return fmt.Errorf(wrapName, s.Name, err)
	}

	for _, p := range s.Patches {
		cmd := applyCommand(ctx, tmp, ceiling, filepath.Join(absRoot, filepath.FromSlash(p)))

		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatchError{
				Source: s.Name, Patch: p, Version: r.label(),
				Err: fmt.Errorf("git apply: %w: %s", err, strings.TrimSpace(string(out))),
			}
		}
	}

	return nil
}

// applyCommand makes the git apply command for the patch file in dir. It
// reads no system and no global git configuration, so that a setting such as
// apply.whitespace of the user does not change the prepared copy. The fetch
// keeps that configuration: it can hold credentials and URL rewrites.
func applyCommand(ctx context.Context, dir, ceiling, file string) *exec.Cmd {
	cmd := gitcache.Command(ctx, dir, "apply", "-p1", file)
	cmd.Env = append(cmd.Env, "GIT_CEILING_DIRECTORIES="+ceiling,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)

	return cmd
}

// build makes the folder target: fill writes into a temporary folder next to
// it, the modes are set, and the folder is renamed into place.
func build(target string, fill func(tmp string) error) error {
	parent := filepath.Dir(target)

	err := os.MkdirAll(parent, dirPerm) //nolint:gosec // G301: a folder of the cache, with the mode of its copies
	if err != nil {
		return fmt.Errorf("create cache folder: %w", err)
	}

	tmp, err := os.MkdirTemp(parent, tempPrefix)
	if err != nil {
		return fmt.Errorf("create temporary folder: %w", err)
	}

	defer os.RemoveAll(tmp) //nolint:errcheck // the folder is already gone when the rename worked

	err = fill(tmp)
	if err == nil {
		err = setModes(tmp)
	}

	if err != nil {
		return err
	}

	return place(tmp, target)
}

// setModes gives each folder under dir the mode 0755 and each file 0755 or
// 0644. It leaves symbolic links as they are. The changes go through an
// [os.Root], so they stay inside dir.
func setModes(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("set modes: %w", err)
	}

	defer root.Close() //nolint:errcheck // nothing is written through the handle

	err = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&fs.ModeSymlink != 0 {
			return err
		}

		info, err := d.Info()
		if err == nil {
			err = root.Chmod(p, fileMode(info.Mode()))
		}

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("set modes: %w", err)
	}

	return nil
}

// fileMode returns 0755 for a folder or an executable file, else 0644.
func fileMode(m fs.FileMode) fs.FileMode {
	if m.IsDir() || m&execBits != 0 {
		return dirPerm
	}

	return filePerm
}

// place renames tmp to target. A target that exists is success: another
// call placed it first.
func place(tmp, target string) error {
	err := os.Rename(tmp, target)
	if err != nil && !exists(target) {
		return fmt.Errorf("place %s: %w", target, err)
	}

	return nil
}

// writeFile writes the content of r to the new file path with the mode of
// fileMode(mode).
func writeFile(p string, r io.Reader, mode fs.FileMode) error {
	err := os.MkdirAll(filepath.Dir(p), dirPerm) //nolint:gosec // G301: the mode of git (docs/25-tool-sources.md)
	if err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	w, err := os.OpenFile(p, flags, fileMode(mode)) //nolint:gosec // p is in the temporary folder
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}

	_, err = io.Copy(w, r)

	return errors.Join(err, w.Close())
}

func exists(p string) bool {
	_, err := os.Stat(p)

	return err == nil
}

func (r *Resolved) label() string { return cmp.Or(r.Version, r.Commit) }

func (f *Fetcher) cacheDir() string {
	if f == nil {
		return ""
	}

	return f.CacheDir
}
