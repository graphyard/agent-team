// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const (
	quietFlag    = "-q"
	headKey      = "+head"
	downloadPart = "/releases/download/"
	checksumFile = "SHA256SUMS"
)

// GitSource makes a local git repository on the branch main and returns its
// path, which is a valid git URL. The first commit holds files; the key
// "+head" is not a file and only asks for the last commit. It makes one more
// empty commit for each tag, in order, and tags it with a lightweight tag. The
// first tag is on the first commit. When files holds "+head", one more empty
// commit follows the last tag. The dates are fixed, so the hashes do not
// change between runs. It fails tb on an error.
func GitSource(tb testing.TB, files map[string]string, tags ...string) string {
	tb.Helper()

	dir := tb.TempDir()
	git(tb, dir, "init", quietFlag, "-b", "main")

	for name, content := range files {
		if name == headKey {
			continue
		}

		err := writeFile(dir+"/"+name, []byte(content))
		if err != nil {
			tb.Fatalf(failFormat, err)
		}
	}

	git(tb, dir, "add", "-A")
	git(tb, dir, "commit", quietFlag, "--allow-empty", "-m", "initial")

	for i, tag := range tags {
		if i > 0 {
			git(tb, dir, "commit", quietFlag, "--allow-empty", "-m", tag)
		}

		git(tb, dir, "tag", tag)
	}

	if _, ok := files[headKey]; ok {
		git(tb, dir, "commit", quietFlag, "--allow-empty", "-m", "head")
	}

	return dir
}

// ReleaseServer starts an HTTP server for tests and returns its URL. It serves
// releases[tag][asset] at /releases/download/<tag>/<asset>. It also serves, for
// each tag, a file SHA256SUMS in the format of sha256sum, with one line for
// each asset. Anything else gives 404. The server closes when the test ends.
func ReleaseServer(tb testing.TB, releases map[string]map[string][]byte) string {
	tb.Helper()

	mux := http.NewServeMux()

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

func serveBytes(data []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(data) //nolint:errcheck // a failed write to a test client has no handler
	}
}
