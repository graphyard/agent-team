// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package library

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	corelib "github.com/graphyard/agent-team/library"

	"github.com/graphyard/agent-team/internal/version"
)

const (
	dirPerm   = 0o750
	filePerm  = 0o644
	execPerm  = 0o755
	hashChars = 16
	// cacheFormat ends the name of each core cache folder. It names the
	// rule that writes the files, so that a folder that an older rule wrote
	// is not used.
	cacheFormat = "f2"
)

// CacheDir returns the agent-team cache folder: the user cache folder plus
// "agent-team". It reads the environment, as [DataDir] does; no other
// function of this package does. It returns an error when the system has no
// user cache folder. Safe for concurrent use.
func CacheDir() (string, error) {
	d, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find cache folder: %w", err)
	}
	return filepath.Join(d, "agent-team"), nil
}

// DataDir returns the agent-team data folder: $XDG_DATA_HOME plus
// "agent-team". It uses "<home>/.local/share" when XDG_DATA_HOME is empty or
// not absolute. It reads the environment, as [CacheDir] does; no other
// function of this package does. It returns an error when the system has no
// home folder. Safe for concurrent use.
func DataDir() (string, error) {
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" || !filepath.IsAbs(d) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find data folder: %w", err)
		}
		d = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(d, "agent-team"), nil
}

// CoreHash returns [HashOf] of the embedded core library. It returns an error
// when an embedded file cannot be read. Safe for concurrent use.
func CoreHash() (string, error) {
	return HashOf(corelib.FS)
}

// HashOf returns "sha256:" and the hex hash of the files of fsys. The hash
// covers each file in path order as path, a zero byte, the content and a
// zero byte. A nil fsys is the embedded core library. It returns an error
// when a file cannot be read. Safe for concurrent use.
func HashOf(fsys fs.FS) (string, error) {
	if fsys == nil {
		fsys = corelib.FS
	}
	var paths []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			paths = append(paths, p)
		}
		return err
	})
	if err != nil {
		return "", fmt.Errorf("hash built-in library: %w", err)
	}
	slices.Sort(paths)
	h := sha256.New()
	for _, p := range paths {
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return "", fmt.Errorf("hash built-in library: %w", err)
		}
		_, _ = h.Write([]byte(p + "\x00"))
		_, _ = h.Write(b)
		_, _ = h.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// Core returns [CoreFrom] of the embedded core library. It returns the errors
// of CoreFrom. Safe for concurrent use, also across processes.
func Core(cacheDir string) (*Library, error) {
	return CoreFrom(corelib.FS, cacheDir)
}

// CoreFrom writes the files of fsys to
// <cacheDir>/core/<version>-<hash prefix>-f2/ unless that folder exists, and
// returns it as a [Library] with the version of agent-team and the content
// hash of [HashOf]. The folder is the Root of the library, so the patch files
// of its sources are on disk. A nil fsys is the embedded core library. A file
// that starts with "#!" gets the mode 0755, each other file 0644. An existing
// folder is not written again. It returns an error when the folder cannot be
// written or [Load] fails. Safe for concurrent use, also across processes.
func CoreFrom(fsys fs.FS, cacheDir string) (*Library, error) {
	if fsys == nil {
		fsys = corelib.FS
	}
	sum, err := HashOf(fsys)
	if err != nil {
		return nil, err
	}
	const prefix = "sha256:"
	parent := filepath.Join(cacheDir, "core")
	dir := filepath.Join(parent, version.Version+"-"+sum[len(prefix):len(prefix)+hashChars]+"-"+cacheFormat)
	_, err = os.Stat(dir)
	if err != nil {
		err = materialize(fsys, parent, dir)
		if err != nil {
			return nil, err
		}
	}
	lib, err := Load(dir)
	if err != nil {
		return nil, err
	}
	lib.Version = version.Version
	lib.ContentHash = sum
	return lib, nil
}

// materialize writes the files of fsys into a new folder in parent and
// renames it to dir. A file that starts with "#!" gets the mode 0755, each
// other file 0644, since an embedded file has no mode.
func materialize(fsys fs.FS, parent, dir string) error {
	err := os.MkdirAll(parent, dirPerm)
	if err != nil {
		return fmt.Errorf("create built-in library cache: %w", err)
	}
	tmp, err := os.MkdirTemp(parent, ".tmp-")
	if err != nil {
		return fmt.Errorf("create built-in library cache: %w", err)
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // best-effort cleanup of a temp folder
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(tmp, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(dst, dirPerm)
		}
		b, err := fs.ReadFile(fsys, path.Clean(p))
		if err != nil {
			return err //nolint:wrapcheck // wrapped below
		}
		perm := fs.FileMode(filePerm)
		if bytes.HasPrefix(b, []byte("#!")) {
			perm = execPerm
		}
		err = os.WriteFile(dst, b, perm)
		if err == nil {
			// Chmod sets perm exactly, without the umask.
			err = os.Chmod(dst, perm)
		}
		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return fmt.Errorf("write built-in library: %w", err)
	}
	err = os.Rename(tmp, dir)
	if err != nil {
		_, serr := os.Stat(dir)
		if serr != nil {
			return errors.Join(fmt.Errorf("install built-in library: %w", err), serr)
		}
	}
	return nil
}
