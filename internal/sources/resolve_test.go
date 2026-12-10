// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

func TestMain(m *testing.M) {
	os.Exit(testutil.VerifyTestMain(m))
}

const (
	v100      = "v1.0.0"
	v200      = "v2.0.0"
	v120      = "v1.2.0"
	badCommit = "0123456789abcdef0123456789abcdef01234567"
	assetLX64 = "tool-linux-x64.tar.gz"
	assetDA64 = "tool-darwin-arm64.tar.gz"
	platLX64  = "linux/amd64"
	platDA64  = "darwin/arm64"
)

func commitOf(t *testing.T, url, ref string) string {
	t.Helper()

	c, _, err := gitcache.Resolve(t.Context(), url, ref)
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func newFetcher(t *testing.T) *sources.Fetcher {
	t.Helper()

	return &sources.Fetcher{CacheDir: t.TempDir()}
}

func TestNewestVersion(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, "v0.5.0", "0.6.1", "v0.7.0-rc.1", "latest", "v0.6.0")
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackReleases}

	got, err := newFetcher(t).Newest(t.Context(), s)
	if err != nil {
		t.Fatal(err)
	}

	if got.Version != "0.6.1" || got.Commit != commitOf(t, url, "0.6.1") {
		t.Errorf("got %+v, want 0.6.1 at %s", got, commitOf(t, url, "0.6.1"))
	}
}

func TestNewestNoVersion(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, "latest", "v1.0.0-rc.1")
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackReleases}

	_, err := newFetcher(t).Newest(t.Context(), s)

	var nv *sources.NoVersionError
	if !errors.Is(err, sources.ErrNoVersion) || !errors.As(err, &nv) || nv.Source != srcName {
		t.Fatalf("got %v, want NoVersionError", err)
	}

	if err.Error() != "x: no release tag in "+url {
		t.Errorf("message %q", err)
	}
}

func TestNewestBranch(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, map[string]string{"+head": ""}, v100)
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackBranch}

	got, err := newFetcher(t).Newest(t.Context(), s)
	if err != nil {
		t.Fatal(err)
	}

	if got.Version != "" || got.Commit != commitOf(t, url, "main") || got.Commit == commitOf(t, url, v100) {
		t.Errorf("got %+v, want the head commit %s", got, commitOf(t, url, "main"))
	}
}

func TestMinimum(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, v100, v120)
	s := sources.Spec{
		Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackReleases,
		Min: "v1.1.0", Tested: v120,
	}
	f := newFetcher(t)

	_, err := f.Resolve(t.Context(), s, v100)

	var be *sources.BelowMinError
	if !errors.Is(err, sources.ErrBelowMin) || !errors.As(err, &be) {
		t.Fatalf("got %v, want BelowMinError", err)
	}

	if err.Error() != "x: version v1.0.0 is below the minimum v1.1.0" {
		t.Errorf("message %q", err)
	}

	got, err := f.Resolve(t.Context(), s, "")
	if err != nil || got.Version != v120 {
		t.Errorf("tested: got %+v, %v", got, err)
	}

	s.Tested = v100

	_, err = f.Resolve(t.Context(), s, "")
	if !errors.Is(err, sources.ErrBelowMin) {
		t.Errorf("tested below min: got %v", err)
	}
}

func TestMinimumNoPrefix(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, "0.5.0", "0.6.1")
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Min: v061}

	_, err := newFetcher(t).Resolve(t.Context(), s, "0.5.0")
	if !errors.Is(err, sources.ErrBelowMin) {
		t.Fatalf("got %v", err)
	}

	_, err = newFetcher(t).Resolve(t.Context(), s, "0.6.1")
	if err != nil {
		t.Fatal(err)
	}
}

func TestPinIsBranch(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, v100)
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Tested: v100}

	_, err := newFetcher(t).Resolve(t.Context(), s, "main")

	var pe *sources.PinError
	if !errors.Is(err, sources.ErrPin) || !errors.As(err, &pe) || pe.Ref != "main" {
		t.Fatalf("got %v, want PinError", err)
	}

	if err.Error() != "x: pin main is a branch; pin a tag or a commit" {
		t.Errorf("message %q", err)
	}
}

func TestResolveUnknownRef(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, v100)
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url}

	_, err := newFetcher(t).Resolve(t.Context(), s, "v9.9.9")
	if !errors.Is(err, gitcache.ErrRefNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestResolveCommitPin(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "does-not-exist")
	s := sources.Spec{
		Name: srcName, Kind: sources.KindGit, URL: missing, Track: sources.TrackReleases, Min: "v9.0.0",
	}

	got, err := newFetcher(t).Resolve(t.Context(), s, badCommit)
	if err != nil {
		t.Fatal(err)
	}

	if got.Commit != badCommit || got.Version != "" {
		t.Errorf("got %+v", got)
	}
}

func TestResolveTagCommit(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, v100, "v1.1.0")
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url}

	got, err := newFetcher(t).Resolve(t.Context(), s, v100)
	if err != nil {
		t.Fatal(err)
	}

	if got.Version != v100 || got.Commit != commitOf(t, url, v100) {
		t.Errorf("got %+v", got)
	}
}

func sum(data []byte) string {
	h := sha256.Sum256(data)

	return hex.EncodeToString(h[:])
}

func releaseSpec(url string) sources.Spec {
	return sources.Spec{
		Name: srcName, Kind: sources.KindRelease, URL: url, Track: sources.TrackReleases,
		Assets:    map[string]string{platLX64: assetLX64, platDA64: assetDA64},
		Checksums: "SHA256SUMS",
	}
}

func TestReleaseChecksums(t *testing.T) {
	t.Parallel()

	lx, da := []byte("linux archive"), []byte("darwin archive")
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{
		v100: {assetLX64: lx, assetDA64: da, "other.tar.gz": []byte("o")},
		v200: {assetLX64: lx},
	})
	f := newFetcher(t)
	s := releaseSpec(url)

	got, err := f.Resolve(t.Context(), s, v100)
	if err != nil {
		t.Fatal(err)
	}

	if got.Version != v100 || got.Commit != "" ||
		len(got.Assets) != 2 || got.Assets[platLX64] != sum(lx) || got.Assets[platDA64] != sum(da) {
		t.Errorf("got %+v", got)
	}

	_, err = f.Resolve(t.Context(), s, v200)

	var me *sources.MissingAssetError
	if !errors.Is(err, sources.ErrMissingAsset) || !errors.As(err, &me) || me.OS != "darwin" || me.Arch != "arm64" {
		t.Fatalf("got %v, want MissingAssetError", err)
	}

	if err.Error() != "x: v2.0.0 has no archive for darwin/arm64" {
		t.Errorf("message %q", err)
	}
}

func TestReleaseHTTPError(t *testing.T) {
	t.Parallel()

	url := testutil.ReleaseServer(t, nil)

	_, err := newFetcher(t).Resolve(t.Context(), releaseSpec(url), v100)

	var he *sources.HTTPError
	if !errors.Is(err, sources.ErrHTTP) || !errors.As(err, &he) || he.Status != http.StatusNotFound {
		t.Fatalf("got %v, want HTTPError 404", err)
	}

	want := "x: GET " + url + "/releases/download/v1.0.0/SHA256SUMS: 404 Not Found"
	if err.Error() != want {
		t.Errorf("message %q, want %q", err, want)
	}
}

func TestReleaseUnreachable(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL

	srv.Close()

	_, err := newFetcher(t).Resolve(t.Context(), releaseSpec(url), v100)
	if !errors.Is(err, sources.ErrHTTP) {
		t.Fatalf("got %v", err)
	}
}

func TestReleaseBelowMin(t *testing.T) {
	t.Parallel()

	s := releaseSpec("http://127.0.0.1:1")
	s.Min = v200

	_, err := newFetcher(t).Resolve(t.Context(), s, v100)
	if !errors.Is(err, sources.ErrBelowMin) {
		t.Fatalf("got %v", err)
	}
}

func TestReleaseUsesClient(t *testing.T) {
	t.Parallel()

	rel := map[string][]byte{assetLX64: []byte("a"), assetDA64: []byte("b")}
	url := testutil.ReleaseServer(t, map[string]map[string][]byte{v100: rel})
	called := false
	f := &sources.Fetcher{Client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		called = true

		return http.DefaultTransport.RoundTrip(r)
	})}}

	_, err := f.Resolve(t.Context(), releaseSpec(url), v100)
	if err != nil || !called {
		t.Fatalf("err %v, called %v", err, called)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNewestRelease(t *testing.T) {
	t.Parallel()

	// The release URL is also the git URL of the repository that holds the tags.
	url := testutil.GitSource(t, nil, v100, "v1.1.0")
	s := sources.Spec{Name: srcName, Kind: sources.KindRelease, URL: url, Assets: map[string]string{}}

	// No server: the checksum read fails, so the error is an HTTPError, which
	// proves that Newest picked the tag and went on to read the checksums.
	_, err := newFetcher(t).Newest(t.Context(), s)
	if !errors.Is(err, sources.ErrHTTP) {
		t.Fatalf("got %v", err)
	}
}

func TestOlderReleases(t *testing.T) {
	t.Parallel()

	s := sources.Spec{Track: sources.TrackReleases}
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"older", v120, "v1.10.0", true},
		{"newer", "v1.10.0", v120, false},
		{"same", v100, v100, false},
		{"v prefix", "1.0.0", "v1.0.1", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			got, err := sources.Older(t.Context(), s, sources.Resolved{Version: c.a}, sources.Resolved{Version: c.b})
			if err != nil || got != c.want {
				t.Errorf("got %v, %v; want %v", got, err, c.want)
			}
		})
	}
}

func TestOlderBranch(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, map[string]string{"+head": ""}, v100)
	first, second := commitOf(t, url, v100), commitOf(t, url, "main")
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackBranch}
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"older", first, second, true},
		{"newer", second, first, false},
		{"same", first, first, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			got, err := sources.Older(t.Context(), s, sources.Resolved{Commit: c.a}, sources.Resolved{Commit: c.b})
			if err != nil || got != c.want {
				t.Errorf("got %v, %v; want %v", got, err, c.want)
			}
		})
	}
}

func TestOlderBranchMissingCommit(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil)
	s := sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url, Track: sources.TrackBranch}

	head := sources.Resolved{Commit: commitOf(t, url, "main")}

	_, err := sources.Older(t.Context(), s, sources.Resolved{Commit: badCommit}, head)
	if err == nil {
		t.Fatal("want an error for a commit that the repository does not have")
	}
}

func TestSourceErrors(t *testing.T) {
	t.Parallel()

	var (
		bm *sources.BelowMinError
		pe *sources.PinError
		ma *sources.MissingAssetError
		us *sources.UnknownSourceError
	)

	cases := []struct {
		name     string
		err      error
		sentinel error
		as       any
		msg      string
	}{
		{
			"below min", &sources.BelowMinError{Source: "a", Version: "v1", Min: "v2"}, sources.ErrBelowMin, &bm,
			"a: version v1 is below the minimum v2",
		},
		{
			"pin", &sources.PinError{Source: "a", Ref: "main"}, sources.ErrPin, &pe,
			"a: pin main is a branch; pin a tag or a commit",
		},
		{
			"missing asset", &sources.MissingAssetError{Source: "a", Version: "v1", OS: "linux", Arch: "arm64"},
			sources.ErrMissingAsset, &ma, "a: v1 has no archive for linux/arm64",
		},
		{"unknown source", &sources.UnknownSourceError{Name: "a"}, sources.ErrUnknownSource, &us, "unknown source a"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			if !errors.Is(c.err, c.sentinel) || !errors.As(c.err, c.as) || c.err.Error() != c.msg {
				t.Errorf("is %v, as %v, message %q", errors.Is(c.err, c.sentinel), errors.As(c.err, c.as), c.err)
			}
		})
	}
}

func TestFetcherCancelled(t *testing.T) {
	t.Parallel()

	url := testutil.GitSource(t, nil, v100)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := newFetcher(t).Newest(ctx, sources.Spec{Name: srcName, Kind: sources.KindGit, URL: url})
	if err == nil {
		t.Fatal("want an error")
	}
}
