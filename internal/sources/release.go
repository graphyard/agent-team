// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// lockFile names the file that holds a locked checksum, for messages.
	lockFile = "agent-team.lock"
	// maxDownload is the largest archive that a download accepts, in bytes.
	maxDownload int64 = 1 << 30
	// maxUnpacked is the largest total size of the files of an archive, in
	// bytes.
	maxUnpacked int64 = 4 << 30
)

// install downloads, checks and unpacks the archive of the platform of f to
// the folder dir.
func (f *Fetcher) install(ctx context.Context, s *Spec, r Resolved, dir string) error {
	plat := f.platform()
	asset, want := s.Assets[plat], r.Assets[plat]

	if !sha256RE.MatchString(want) {
		return &MalformedChecksumError{Source: s.Name, Asset: asset, URL: lockFile}
	}

	archive, err := f.download(ctx, s, r.Version, asset, want, maxDownload)
	if err != nil {
		return err
	}

	return build(dir, func(tmp string) error { return unpack(s, asset, archive, tmp, maxUnpacked) })
}

// download returns the file <CacheDir>/downloads/<want>.tar.gz. When it does
// not exist, download fetches the asset into a temporary file, checks its
// SHA-256 and renames it into place.
func (f *Fetcher) download(ctx context.Context, s *Spec, version, asset, want string, limit int64) (string, error) {
	dir := filepath.Join(f.cacheDir(), "downloads")
	target := filepath.Join(dir, want+".tar.gz")

	if exists(target) {
		return target, nil
	}

	u := releaseURL(s, version, asset)

	body, err := f.open(ctx, s.Name, u)
	if err != nil {
		return "", err
	}

	defer body.Close() //nolint:errcheck // the body was read or abandoned

	err = os.MkdirAll(dir, dirPerm) //nolint:gosec // G301: a folder of the cache, with the mode of its copies
	if err != nil {
		return "", fmt.Errorf(wrapName, s.Name, err)
	}

	tmp, err := os.CreateTemp(dir, tempPrefix+"*.tar.gz")
	if err != nil {
		return "", fmt.Errorf(wrapName, s.Name, err)
	}

	defer os.Remove(tmp.Name()) //nolint:errcheck // the file is already gone when the rename worked

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(body, limit+1))
	err = errors.Join(err, tmp.Close())
	if err != nil {
		return "", fmt.Errorf("%s: download %s: %w", s.Name, asset, err)
	}

	if n > limit {
		return "", &HTTPError{
			Source: s.Name, URL: u, Status: http.StatusOK, Text: fmt.Sprintf("response is larger than %d bytes", limit),
		}
	}

	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return "", &ChecksumError{Source: s.Name, Asset: asset, Got: got, Want: want}
	}

	err = os.Chmod(tmp.Name(), filePerm) //nolint:gosec // G302: a file of the cache, with the mode of its copies
	if err == nil {
		err = os.Rename(tmp.Name(), target)
	}

	if err != nil {
		return "", fmt.Errorf(wrapName, s.Name, err)
	}

	return target, nil
}

// unpack writes the entries of the .tar.gz file archive into tmp, with
// s.Strip leading folders removed. Each write goes through an [os.Root], so
// no entry and no link writes outside tmp. Each link must resolve inside tmp
// when all entries are written.
func unpack(s *Spec, asset, archive, tmp string, limit int64) error {
	file, err := os.Open(archive) //nolint:gosec // the path is in the cache
	if err != nil {
		return fmt.Errorf(wrapName, s.Name, err)
	}

	defer file.Close() //nolint:errcheck // the file is only read

	gz, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("%s: archive %s: %w", s.Name, asset, err)
	}

	root, err := os.OpenRoot(tmp)
	if err != nil {
		return fmt.Errorf(wrapName, s.Name, err)
	}

	defer root.Close() //nolint:errcheck // the files are closed

	u := unpacker{spec: s, asset: asset, root: root, limit: limit}
	tr := tar.NewReader(gz)

	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err == nil {
			err = u.entry(h, tr)
		}

		if err != nil {
			return u.wrap(err)
		}
	}

	for _, l := range u.links {
		_, err := root.Stat(l.rel)
		if err != nil {
			return u.refuse(l.name, "is a link that points outside the folder")
		}
	}

	return nil
}

// unpacker writes the entries of one archive.
type unpacker struct {
	spec  *Spec
	asset string
	root  *os.Root
	links []link
	limit int64 // limit is the largest total size of the files, in bytes
	size  int64 // size is the total size of the files so far, in bytes
}

// link is a symbolic link that unpacking wrote: its path in the folder and
// its entry name in the archive.
type link struct{ rel, name string }

// entry writes one archive entry.
func (u *unpacker) entry(h *tar.Header, r io.Reader) error {
	if h.Typeflag == tar.TypeXGlobalHeader {
		return nil // PAX records for the whole archive, as git archive writes them
	}

	rel, err := u.strip(h)
	if err != nil || rel == "" {
		return err
	}

	switch h.Typeflag {
	case tar.TypeDir:
		return u.root.MkdirAll(rel, dirPerm) //nolint:wrapcheck // wrapped by the caller
	case tar.TypeReg:
		u.size += h.Size
		if u.size > u.limit {
			return u.refuse(h.Name, fmt.Sprintf("makes the unpacked size larger than %d bytes", u.limit))
		}

		err = u.root.MkdirAll(path.Dir(rel), dirPerm)
		if err != nil {
			return err //nolint:wrapcheck // wrapped by the caller
		}

		w, oerr := u.root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fileMode(h.FileInfo().Mode()))
		if oerr != nil {
			return oerr //nolint:wrapcheck // wrapped by the caller
		}

		_, err = io.Copy(w, r)

		return errors.Join(err, w.Close())
	case tar.TypeSymlink:
		if path.IsAbs(h.Linkname) {
			return u.refuse(h.Name, "is a link that points outside the folder")
		}

		err = u.root.MkdirAll(path.Dir(rel), dirPerm)
		if err == nil {
			err = u.root.Symlink(h.Linkname, rel)
		}

		u.links = append(u.links, link{rel, h.Name})

		return err //nolint:wrapcheck // wrapped by the caller
	default:
		return u.refuse(h.Name, "is not a file, a folder or a symbolic link")
	}
}

// strip returns the path of the entry with the leading folders removed. A
// folder that strip removes whole gives "".
func (u *unpacker) strip(h *tar.Header) (string, error) {
	if strings.HasPrefix(h.Name, "/") {
		return "", u.refuse(h.Name, "is an absolute path")
	}

	var parts []string

	for p := range strings.SplitSeq(h.Name, "/") {
		switch p {
		case "..":
			return "", u.refuse(h.Name, "has a .. part")
		case "", ".":
		default:
			parts = append(parts, p)
		}
	}

	switch {
	case len(parts) > u.spec.Strip:
		return path.Join(parts[u.spec.Strip:]...), nil
	case h.Typeflag == tar.TypeDir:
		return "", nil
	default:
		return "", u.refuse(h.Name, "has fewer folders than strip "+strconv.Itoa(u.spec.Strip))
	}
}

func (u *unpacker) refuse(name, reason string) error {
	return &ArchiveError{Source: u.spec.Name, Asset: u.asset, Entry: name, Reason: reason}
}

// wrap names the source and the archive in err, unless err is an
// [*ArchiveError], which names them already.
func (u *unpacker) wrap(err error) error {
	if _, ok := errors.AsType[*ArchiveError](err); ok {
		return err
	}

	return fmt.Errorf("%s: archive %s: %w", u.spec.Name, u.asset, err)
}
