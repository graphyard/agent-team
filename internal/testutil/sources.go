// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"crypto/sha1" //nolint:gosec // G505: git names objects by SHA-1
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	quietFlag    = "-q"
	headKey      = "+head"
	downloadPart = "/releases/download/"
	checksumFile = "SHA256SUMS"
	linkPrefix   = "-> "
	scriptPrefix = "#!"
	scriptPerm   = 0o755
)

// GitSource makes a local git repository on the branch main and returns its
// path, which is a valid git URL. The first commit holds files; the key
// "+head" is not a file and only asks for the last commit. A content that
// starts with "-> " makes a symbolic link to the rest of the content. A content
// that starts with "#!" makes an executable file. It makes one more
// empty commit for each tag, in order, and tags it with a lightweight tag. The
// first tag is on the first commit. When files holds "+head", one more empty
// commit follows the last tag. The dates are fixed, so the hashes do not
// change between runs. It fails tb on an error.
func GitSource(tb testing.TB, files map[string]string, tags ...string) string {
	tb.Helper()

	dir := tb.TempDir()
	Git(tb, dir, "init", quietFlag, "-b", "main")

	for name, content := range files {
		if name == headKey {
			continue
		}

		err := writeEntry(filepath.Join(dir, filepath.FromSlash(name)), content)
		if err != nil {
			tb.Fatalf(failFormat, err)
		}
	}

	Git(tb, dir, "add", "-A")
	Git(tb, dir, "commit", quietFlag, "--allow-empty", "-m", "initial")

	for i, tag := range tags {
		if i > 0 {
			Git(tb, dir, "commit", quietFlag, "--allow-empty", "-m", tag)
		}

		Git(tb, dir, "tag", tag)
	}

	if _, ok := files[headKey]; ok {
		Git(tb, dir, "commit", quietFlag, "--allow-empty", "-m", "head")
	}

	return dir
}

// ReleaseServer starts an HTTP server for tests and returns its URL. It serves
// releases[tag][asset] at /releases/download/<tag>/<asset>. It also serves, for
// each tag, a file SHA256SUMS in the format of sha256sum, with one line for
// each asset. It serves /info/refs with one line for each tag, as the dumb
// HTTP protocol of git gives the refs, so that git ls-remote lists the tags;
// the hash of a tag is the SHA-1 of its name. Anything else gives 404. The
// server closes when the test ends.
func ReleaseServer(tb testing.TB, releases map[string]map[string][]byte) string {
	tb.Helper()

	mux := http.NewServeMux()

	var refs strings.Builder

	for _, tag := range slices.Sorted(maps.Keys(releases)) {
		sum := sha1.Sum([]byte(tag)) //nolint:gosec // G401: a name, not a secret
		fmt.Fprintf(&refs, "%x\trefs/tags/%s\n", sum, tag)
	}

	mux.HandleFunc("/info/refs", serveBytes([]byte(refs.String())))

	for tag, assets := range releases {
		var sums strings.Builder

		names := make([]string, 0, len(assets))
		for name := range assets {
			names = append(names, name)
		}

		slices.Sort(names)

		for _, name := range names {
			sum := sha256.Sum256(assets[name])
			fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(sum[:]), name)

			mux.HandleFunc(downloadPart+tag+"/"+name, serveBytes(assets[name]))
		}

		mux.HandleFunc(downloadPart+tag+"/"+checksumFile, serveBytes([]byte(sums.String())))
	}

	srv := httptest.NewServer(mux)
	tb.Cleanup(srv.Close)

	return srv.URL
}

// writeEntry writes one file of [GitSource]: a symbolic link, an executable
// script or a plain file.
func writeEntry(path, content string) error {
	if target, ok := strings.CutPrefix(content, linkPrefix); ok {
		err := os.MkdirAll(filepath.Dir(path), goldenDirPerm)
		if err != nil {
			return fmt.Errorf("create folder: %w", err)
		}

		return os.Symlink(target, path) //nolint:wrapcheck // a test fixture
	}

	err := writeFile(path, []byte(content))
	if err != nil || !strings.HasPrefix(content, scriptPrefix) {
		return err
	}

	return os.Chmod(path, scriptPerm) //nolint:gosec,wrapcheck // G302: a script runs; a test fixture
}

func serveBytes(data []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(data) //nolint:errcheck // a failed write to a test client has no handler
	}
}
