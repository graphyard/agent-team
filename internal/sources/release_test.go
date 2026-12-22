// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

const scriptBody = "#!/bin/sh\n"

const zeroSum = "0000000000000000000000000000000000000000000000000000000000000000"

// entry is one entry of a test archive. A non-empty link makes a symbolic
// link; a type of 0 means a regular file, or a folder when the name ends
// with "/".
type entry struct {
	name, body, link string
	mode             int64
	typ              byte
}

func tarGz(t *testing.T, entries ...entry) []byte {
	t.Helper()

	var buf bytes.Buffer

	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: e.mode, Typeflag: e.typ, Linkname: e.link}

		switch {
		case e.typ != 0:
		case e.link != "":
			h.Typeflag = tar.TypeSymlink
		case strings.HasSuffix(e.name, "/"):
			h.Typeflag = tar.TypeDir
		default:
			h.Typeflag, h.Size = tar.TypeReg, int64(len(e.body))
		}

		if h.Mode == 0 {
			h.Mode = filePerm
		}

		if e.typ == tar.TypeXGlobalHeader {
			h = &tar.Header{Typeflag: e.typ, Name: e.name, PAXRecords: map[string]string{"comment": "test"}}
		}

		err := tw.WriteHeader(h)
		if err == nil {
			_, err = tw.Write([]byte(e.body))
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	err := errors.Join(tw.Close(), gz.Close())
	if err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func goodArchive(t *testing.T) []byte {
	t.Helper()

	return tarGz(t,
		entry{name: "tool/", mode: execPerm},
		entry{name: "tool/bin/x", body: scriptBody, mode: execPerm},
		entry{name: "tool/README", body: "read me\n", mode: 0o600},
		entry{name: "tool/bin/y", link: "x"},
		entry{name: "tool/setuid", body: "s", mode: 0o4755},
		entry{name: "tool/share/", mode: 0o700},
	)
}

func installSpec(url string) sources.Spec {
	s := releaseSpec(url)
	s.Strip = 1

	return s
}

func installFetcher(t *testing.T) *sources.Fetcher {
	t.Helper()

	return &sources.Fetcher{CacheDir: t.TempDir(), Platform: platLX64}
}

func TestInstall(t *testing.T) {
	t.Parallel()

	archive := goodArchive(t)
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: {assetLX64: archive}})
	f := installFetcher(t)
	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(archive)}}

	dir, err := f.Ensure(t.Context(), installSpec(url), r, "")
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(f.CacheDir, "releases", srcName, "v1.0.0-linux-amd64"); dir != want {
		t.Fatalf("dir %s, want %s", dir, want)
	}

	cases := []pathWant{
		{"executable", "bin/x", scriptBody, execPerm},
		{"plain file", "README", "read me\n", filePerm},
		{"no setuid", "setuid", "s", execPerm},
		{"folder", "share", "", os.ModeDir | execPerm},
		{"link", "bin/y", "", linkMode()},
		{"download", "../../../downloads/" + sum(archive) + ".tar.gz", "", filePerm},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkPath(t, dir, c)
		})
	}
}

// linkMode is the mode of a symbolic link that a test expects. The system sets
// it: Linux gives 0777, and macOS takes the umask, here 022, away.
func linkMode() os.FileMode {
	if runtime.GOOS == "darwin" {
		return os.ModeSymlink | 0o755
	}
	return os.ModeSymlink | 0o777
}

// installFailure is one case of TestInstallFailures.
type installFailure struct {
	name     string
	entries  []entry
	strip    int
	version  string
	platform string
	sum      string // "" means the right sum
	sentinel error
	as       func(error) bool
	msg      string
}

func installFailures() []installFailure {
	return []installFailure{
		{
			name: "checksum", entries: []entry{{name: "tool/x"}}, strip: 1, sum: zeroSum,
			sentinel: sources.ErrChecksum, as: isAs[*sources.ChecksumError],
			msg: "x: checksum of tool-linux-x64.tar.gz is {sum}, want " + zeroSum,
		},
		{
			name: "parent", entries: []entry{{name: "../x"}},
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry ../x has a .. part",
		},
		{
			name: "parent inside", entries: []entry{{name: "a/../../x"}},
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry a/../../x has a .. part",
		},
		{
			name: "absolute", entries: []entry{{name: "/abs"}},
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry /abs is an absolute path",
		},
		{
			name: "link outside", entries: []entry{{name: "tool/l", link: "../../x"}}, strip: 1,
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry tool/l is a link that points outside the folder",
		},
		{
			name: "absolute link", entries: []entry{{name: "l", link: "/etc/passwd"}},
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry l is a link that points outside the folder",
		},
		{
			name: "link through a link", entries: []entry{{name: "s", link: "."}, {name: "t", link: "s/../outside"}},
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry t is a link that points outside the folder",
		},
		{
			name: "fewer folders than strip", entries: []entry{{name: "tool/a"}, {name: "x"}}, strip: 1,
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry x has fewer folders than strip 1",
		},
		{
			name: "hard link", entries: []entry{{name: "a"}, {name: "b", link: "a", typ: tar.TypeLink}},
			sentinel: sources.ErrArchive, as: isAs[*sources.ArchiveError],
			msg: "x: archive tool-linux-x64.tar.gz: entry b is not a file, a folder or a symbolic link",
		},
		{
			name: "not found", entries: []entry{{name: "a"}}, version: "v9.9.9",
			sentinel: sources.ErrHTTP, as: isAs[*sources.HTTPError],
			msg: "x: GET {url}/releases/download/v9.9.9/tool-linux-x64.tar.gz: 404 Not Found",
		},
		{
			name: "missing platform", entries: []entry{{name: "a"}}, platform: "darwin/amd64",
			sentinel: sources.ErrMissingAsset, as: isAs[*sources.MissingAssetError],
			msg: "x: v1.0.0 has no archive for darwin/amd64",
		},
		{
			name: "malformed locked sum", entries: []entry{{name: "a"}}, sum: "../../evil",
			sentinel: sources.ErrMalformedChecksum, as: isAs[*sources.MalformedChecksumError],
			msg: "x: checksum of tool-linux-x64.tar.gz in agent-team.lock is not a SHA-256 in hex",
		},
	}
}

func TestInstallFailures(t *testing.T) {
	t.Parallel()

	cases := installFailures()

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			archive := tarGz(t, c.entries...)
			url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: {assetLX64: archive}})
			s := releaseSpec(url)
			s.Strip = c.strip
			f := &sources.Fetcher{CacheDir: t.TempDir(), Platform: cmpOr(c.platform, platLX64)}
			r := sources.Resolved{
				Version: cmpOr(c.version, v100), Assets: map[string]string{platLX64: cmpOr(c.sum, sum(archive))},
			}

			_, err := f.Ensure(t.Context(), s, r, "")

			msg := strings.NewReplacer("{url}", url, "{sum}", sum(archive)).Replace(c.msg)

			if !errors.Is(err, c.sentinel) || !c.as(err) || err.Error() != msg {
				t.Fatalf("got %v, want %q", err, msg)
			}

			entries, err := os.ReadDir(filepath.Join(f.CacheDir, "releases", srcName))
			if err == nil && len(entries) != 0 {
				t.Errorf("releases folder holds %v, want nothing", entries)
			}

			if c.sum == zeroSum {
				downloads, err := os.ReadDir(filepath.Join(f.CacheDir, "downloads"))
				if err != nil || len(downloads) != 0 {
					t.Errorf("downloads folder holds %v (%v), want nothing", downloads, err)
				}
			}
		})
	}
}

func TestInstallCachedNoNetwork(t *testing.T) {
	t.Parallel()

	archive := goodArchive(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive) //nolint:errcheck // a failed write to a test client has no handler
	}))
	cache := t.TempDir()
	s := installSpec(srv.URL)
	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(archive)}}

	first, err := (&sources.Fetcher{CacheDir: cache, Platform: platLX64}).Ensure(t.Context(), s, r, "")
	if err != nil {
		t.Fatal(err)
	}

	srv.Close()

	second, err := (&sources.Fetcher{CacheDir: cache, Platform: platLX64}).Ensure(t.Context(), s, r, "")
	if err != nil || second != first {
		t.Fatalf("cached: got %s (%v), want %s", second, err, first)
	}

	// The unpacked folder is gone but the download is kept: unpack again
	// without the network.
	err = os.RemoveAll(first)
	if err != nil {
		t.Fatal(err)
	}

	third, err := (&sources.Fetcher{CacheDir: cache, Platform: platLX64}).Ensure(t.Context(), s, r, "")
	if err != nil || third != first {
		t.Fatalf("from download: got %s (%v), want %s", third, err, first)
	}

	_, err = os.Stat(filepath.Join(third, "bin", "x"))
	if err != nil {
		t.Errorf("bin/x: %v", err)
	}
}

func TestInstallDir(t *testing.T) {
	t.Parallel()

	plat := runtime.GOOS + "/" + runtime.GOARCH
	s := releaseSpec("u")
	s.Assets = map[string]string{plat: assetLX64}
	r := sources.Resolved{Version: v100, Assets: map[string]string{plat: zeroSum}}
	f := &sources.Fetcher{CacheDir: t.TempDir()}

	dir, err := f.Dir(s, r, "")
	want := filepath.Join(f.CacheDir, "releases", srcName, v100+"-"+runtime.GOOS+"-"+runtime.GOARCH)

	if err != nil || dir != want {
		t.Errorf("got %s (%v), want %s", dir, err, want)
	}

	_, err = f.Dir(s, sources.Resolved{Version: "../../x", Assets: r.Assets}, "")
	if !errors.Is(err, sources.ErrInvalidVersion) {
		t.Errorf("got %v, want ErrInvalidVersion", err)
	}

	_, err = f.Dir(s, sources.Resolved{Version: v100}, "")
	if !errors.Is(err, sources.ErrMissingAsset) {
		t.Errorf("got %v, want ErrMissingAsset", err)
	}
}

func TestInstallLeftoverTemp(t *testing.T) {
	t.Parallel()

	archive := goodArchive(t)
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: {assetLX64: archive}})
	f := installFetcher(t)
	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(archive)}}

	writeFile(t, filepath.Join(f.CacheDir, "releases", srcName, tmpPrefix+"killed", "half"), "half")
	writeFile(t, filepath.Join(f.CacheDir, "downloads", tmpPrefix+"killed.tar.gz"), "half")

	dir, err := f.Ensure(t.Context(), installSpec(url), r, "")
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(filepath.Join(dir, "bin", "x"))
	if err != nil {
		t.Errorf("bin/x: %v", err)
	}
}

// TestInstallBadDownloads serves archives that fail after the checksum
// check, or downloads that fail half-way.
func TestInstallBadDownloads(t *testing.T) {
	t.Parallel()

	const archivePrefix = "x: archive tool-linux-x64.tar.gz: "

	var gzBad bytes.Buffer

	gz := gzip.NewWriter(&gzBad)
	_, _ = gz.Write([]byte("not a tar archive at all")) //nolint:errcheck // checked by Close
	err := gz.Close()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		body   []byte
		length string // a Content-Length larger than the body cuts the download
		prefix string
	}{
		{"not gzip", []byte("plain"), "", archivePrefix},
		{"not tar", gzBad.Bytes(), "", archivePrefix},
		{"file below a file", tarGz(t, entry{name: "a"}, entry{name: "a/b"}), "", archivePrefix},
		{"file on a folder", tarGz(t, entry{name: "a/"}, entry{name: "a"}), "", archivePrefix},
		{"cut download", []byte("short"), "1000", "x: download tool-linux-x64.tar.gz: "},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if c.length != "" {
					w.Header().Set("Content-Length", c.length)
				}

				_, _ = w.Write(c.body) //nolint:errcheck // a failed write to a test client has no handler
			}))
			t.Cleanup(srv.Close)

			r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(c.body)}}

			_, err := installFetcher(t).Ensure(t.Context(), releaseSpec(srv.URL), r, "")
			if err == nil || !strings.HasPrefix(err.Error(), c.prefix) || errors.Is(err, sources.ErrArchive) {
				t.Fatalf("got %v, want an error that starts with %q", err, c.prefix)
			}
		})
	}
}

func TestInstallBadURL(t *testing.T) {
	t.Parallel()

	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: zeroSum}}

	_, err := installFetcher(t).Ensure(t.Context(), releaseSpec("http://bad\x7f"), r, "")
	if !errors.Is(err, sources.ErrHTTP) {
		t.Fatalf("got %v, want ErrHTTP", err)
	}
}

func TestInstallCacheIsFile(t *testing.T) {
	t.Parallel()

	cache := filepath.Join(t.TempDir(), "file")
	writeFile(t, cache, "")

	archive := goodArchive(t)
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: {assetLX64: archive}})
	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(archive)}}
	f := &sources.Fetcher{CacheDir: cache, Platform: platLX64}

	_, err := f.Ensure(t.Context(), installSpec(url), r, "")
	if err == nil || !strings.HasPrefix(err.Error(), srcPrefix) {
		t.Fatalf("got %v, want an error that names the source", err)
	}
}

func TestReleaseCutChecksums(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("short")) //nolint:errcheck // a failed write to a test client has no handler
	}))
	t.Cleanup(srv.Close)

	_, err := newFetcher(t).Resolve(t.Context(), releaseSpec(srv.URL), v100)
	if !errors.Is(err, sources.ErrHTTP) {
		t.Fatalf("got %v, want ErrHTTP", err)
	}
}

// TestInstallPAXGlobalHeader unpacks an archive that starts with the PAX
// global header that git archive writes.
func TestInstallPAXGlobalHeader(t *testing.T) {
	t.Parallel()

	archive := tarGz(t,
		entry{name: "pax_global_header", typ: tar.TypeXGlobalHeader},
		entry{name: "tool/bin/x", body: scriptBody, mode: execPerm},
	)
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: {assetLX64: archive}})
	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(archive)}}

	dir, err := installFetcher(t).Ensure(t.Context(), installSpec(url), r, "")
	if err != nil {
		t.Fatal(err)
	}

	checkPath(t, dir, pathWant{path: "bin/x", body: scriptBody, mode: execPerm})
	checkPath(t, dir, pathWant{path: "pax_global_header"})
}

func TestInstallConcurrent(t *testing.T) {
	t.Parallel()

	const workers = 8

	archive := goodArchive(t)
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: {assetLX64: archive}})
	f := installFetcher(t)
	s := installSpec(url)
	r := sources.Resolved{Version: v100, Assets: map[string]string{platLX64: sum(archive)}}

	want, err := f.Dir(s, r, "")
	if err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	errs := make(chan error, workers)

	for range workers {
		go func() {
			<-start

			dir, err := f.Ensure(t.Context(), s, r, "")
			if err == nil && dir != want {
				err = errors.New("dir " + dir + ", want " + want) //nolint:err113 // a test message
			}

			errs <- err
		}()
	}

	close(start)

	for range workers {
		err := <-errs
		if err != nil {
			t.Error(err)
		}
	}

	for _, folder := range []string{filepath.Dir(want), filepath.Join(f.CacheDir, "downloads")} {
		entries, err := os.ReadDir(folder)
		if err != nil || len(entries) != 1 {
			t.Errorf("%s holds %v (%v), want one entry", folder, entries, err)
		}
	}
}
