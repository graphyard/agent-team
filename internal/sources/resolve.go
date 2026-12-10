// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package sources

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"golang.org/x/mod/semver"

	"github.com/graphyard/agent-team/internal/gitcache"
)

var sha256RE = regexp.MustCompile(`^[0-9a-f]{64}$`)

const (
	kindBranch   = "branch"
	maxSumsBytes = 1 << 20
	// maxReleaseTries is the number of release tags that [Fetcher.Newest]
	// tries before it gives up.
	maxReleaseTries = 3
	platformSep     = "/"
)

// Resolved is the version that a [Fetcher] chose for a source: the part of a
// lock record that comes from the remote. The zero value is empty. A Resolved
// is safe for concurrent reads.
type Resolved struct {
	// Version is the tag; empty for a commit that is not a tag.
	Version string
	// Commit is the full commit hash; empty for a release source.
	Commit string
	// Assets maps "<os>/<arch>" to the SHA-256 hex of the archive. Release
	// sources only.
	Assets map[string]string
	// Skipped holds, newest first, the error of each newer release tag that
	// [Fetcher.Newest] left out because its release is not complete: a
	// [*MissingAssetError], or an [*HTTPError] with status 404 for a missing
	// checksum file. Only Newest sets it; the lock file does not record it.
	Skipped []error
}

// Fetcher chooses versions of sources, reads the checksums of releases, and
// writes prepared copies and unpacked releases to the cache. The zero value
// uses a client with request timeouts (see Client), the platform of the
// running program, and a cache relative to the working folder. A Fetcher is
// safe for concurrent use as long as its fields do not change.
type Fetcher struct {
	// CacheDir is the cache folder of agent-team. [Fetcher.Dir] and
	// [Fetcher.Ensure] read it; [Fetcher.Resolve] and [Fetcher.Newest] do
	// not.
	CacheDir string
	// Client makes the HTTP requests; nil means a client whose dial, TLS
	// handshake and wait for the response headers time out after 30 seconds
	// each, with no limit on the whole request.
	Client *http.Client
	// Platform is "<os>/<arch>" of the machine that installs releases; empty
	// means runtime.GOOS + "/" + runtime.GOARCH. [Fetcher.Dir] and
	// [Fetcher.Ensure] read it; [Fetcher.Resolve] and [Fetcher.Newest] do
	// not.
	Platform string
}

// Resolve turns ref into the exact version of the source s. ref is a tag or a
// full 40-character commit; an empty ref means s.Tested. For a git source a
// commit makes no network call and skips the minimum, and a tag must not be
// below s.Min; a tag without a "v" is compared as if it had one. A git source
// reads the commit of the tag with git ls-remote. A release source takes only
// a semver tag, uses no git, reads <URL>/releases/download/<tag>/<Checksums>
// and sets Assets to the checksum of the archive of each platform of s.Assets.
//
// It returns a [*PinError] for a branch name on a git source and for a ref
// that is not a semver tag on a release source, a [*BelowMinError] for a tag
// below the minimum, a [*MissingAssetError] when the checksum file has no line
// for a platform, an [*HTTPError] when the request fails, and a
// [*gitcache.RefNotFoundError] when the tag does not exist. A nil f works as a
// zero Fetcher. It is safe for concurrent use.
//
//nolint:gocritic // a value parameter keeps the call simple on a map element
func (f *Fetcher) Resolve(ctx context.Context, s Spec, ref string) (Resolved, error) {
	if ref == "" {
		ref = s.Tested
	}

	if s.Kind == KindRelease {
		return f.resolveRelease(ctx, &s, ref)
	}

	if gitcache.IsCommit(ref) {
		return Resolved{Commit: ref}, nil
	}

	commit, kind, err := gitcache.Resolve(ctx, s.URL, ref)
	if err != nil {
		return Resolved{}, fmt.Errorf("%s: %w", s.Name, err)
	}

	if kind == kindBranch {
		return Resolved{}, &PinError{Source: s.Name, Ref: ref}
	}

	err = checkMin(&s, ref)
	if err != nil {
		return Resolved{}, err
	}

	return Resolved{Version: ref, Commit: commit}, nil
}

// Newest returns the newest version of the track of s. For the releases track
// it is the tag with the highest semver version; a tag is read as a version
// when it is semver with an optional "v", and a pre-release tag or another
// tag is left out. For the branch track it is the commit of HEAD.
//
// A release source also gets its Assets, as [Fetcher.Resolve] gives them.
// A release whose checksum file is missing (HTTP 404) or has no line for a
// platform is not complete: Newest skips its tag, records the error in
// Skipped, and tries the next lower tag. It tries at most 3 tags, and returns
// an [*IncompleteReleaseError] that matches [ErrIncompleteRelease] when none
// of them is complete. Another HTTP error stops the walk and returns its
// [*HTTPError].
//
// It returns a [*NoVersionError] when no tag qualifies, and the other errors of
// [Fetcher.Resolve] for the checksums. A nil f works as a zero Fetcher. It is
// safe for concurrent use.
//
//nolint:gocritic // a value parameter keeps the call simple on a map element
func (f *Fetcher) Newest(ctx context.Context, s Spec) (Resolved, error) {
	tags, head, err := gitcache.ListRefs(ctx, s.URL)
	if err != nil {
		return Resolved{}, fmt.Errorf("%s: %w", s.Name, err)
	}

	if s.Track == TrackBranch {
		return Resolved{Commit: head}, nil
	}

	versions := releaseTags(tags)
	if len(versions) == 0 {
		return Resolved{}, &NoVersionError{Source: s.Name, URL: s.URL}
	}

	if s.Kind != KindRelease {
		return Resolved{Version: versions[0], Commit: tags[versions[0]]}, nil
	}

	return f.newestRelease(ctx, &s, versions[:min(len(versions), maxReleaseTries)])
}

// releaseTags returns the tags that are versions and not pre-releases,
// newest first. Two tags of the same version are in string order.
func releaseTags(tags map[string]string) []string {
	var versions []string

	for tag := range tags {
		if isVersion(tag) && semver.Prerelease(vPrefix(tag)) == "" {
			versions = append(versions, tag)
		}
	}

	slices.SortFunc(versions, func(a, b string) int {
		return cmp.Or(semver.Compare(vPrefix(b), vPrefix(a)), strings.Compare(a, b))
	})

	return versions
}

// Older reports whether a is older than b for the source s. For the releases
// track it compares the versions as semver, with a "v" added when missing.
// For the branch track a is older when it differs from b and b is not an
// ancestor of a. The test is git merge-base --is-ancestor, which needs the
// history of the repository, so Older clones it from s.URL. It returns a
// [*gitcache.RefNotFoundError] that matches [gitcache.ErrRefNotFound] when no
// branch or tag of the repository reaches a commit, and an
// [*InvalidVersionError] for a releases version that is empty or not semver.
// It is safe for concurrent use.
//
//nolint:gocritic // a value parameter keeps the call simple on a map element
func Older(ctx context.Context, s Spec, a, b Resolved) (bool, error) {
	if s.Track != TrackBranch {
		for _, v := range []string{a.Version, b.Version} {
			if !isVersion(v) {
				return false, &InvalidVersionError{Source: s.Name, Version: v}
			}
		}

		return semver.Compare(vPrefix(a.Version), vPrefix(b.Version)) < 0, nil
	}

	if a.Commit == b.Commit {
		return false, nil
	}

	newer, err := gitcache.IsAncestor(ctx, s.URL, b.Commit, a.Commit)
	if err != nil {
		return false, fmt.Errorf("%s: %w", s.Name, err)
	}

	return !newer, nil
}

// InstallPlatform returns the platform "<os>/<arch>" that [Fetcher.Dir] and
// [Fetcher.Ensure] use for a release source: Platform, or the platform of the
// running program when Platform is empty. A nil f works as a zero Fetcher.
// It is safe for concurrent use.
func (f *Fetcher) InstallPlatform() string { return f.platform() }

// resolveRelease checks that ref is a release tag and reads its checksums. A
// release source uses no git.
func (f *Fetcher) resolveRelease(ctx context.Context, s *Spec, ref string) (Resolved, error) {
	if !isVersion(ref) || gitcache.IsCommit(ref) {
		return Resolved{}, &PinError{Source: s.Name, Ref: ref, Kind: KindRelease}
	}

	err := checkMin(s, ref)
	if err != nil {
		return Resolved{}, err
	}

	assets, err := f.checksums(ctx, s, ref)
	if err != nil {
		return Resolved{}, err
	}

	return Resolved{Version: ref, Assets: assets}, nil
}

// newestRelease returns the first complete release of tags, with the errors
// of the tags before it in Skipped.
func (f *Fetcher) newestRelease(ctx context.Context, s *Spec, tags []string) (Resolved, error) {
	var skipped []error

	for _, tag := range tags {
		assets, err := f.checksums(ctx, s, tag)
		if err == nil {
			return Resolved{Version: tag, Assets: assets, Skipped: skipped}, nil
		}

		he, isHTTP := errors.AsType[*HTTPError](err)
		if !errors.Is(err, ErrMissingAsset) && (!isHTTP || he.Status != http.StatusNotFound) {
			return Resolved{}, err
		}

		skipped = append(skipped, err)
	}

	return Resolved{}, &IncompleteReleaseError{Source: s.Name, Versions: tags}
}

// isVersion reports whether tag is a full semver version (major, minor and
// patch), with an optional "v" and optional build metadata. Shorthand such as
// "v1" or "1.2" is not a version.
func isVersion(tag string) bool {
	v := vPrefix(tag)

	return semver.Canonical(v)+semver.Build(v) == v
}

// checkMin returns a [*BelowMinError] when tag is not a full semver version or
// is below s.Min.
func checkMin(s *Spec, tag string) error {
	if s.Min == "" || isVersion(tag) && semver.Compare(vPrefix(tag), vPrefix(s.Min)) >= 0 {
		return nil
	}

	return &BelowMinError{Source: s.Name, Version: tag, Min: s.Min}
}

// checksums reads the checksum file of the release tag and returns the SHA-256
// of the archive of each platform of s.Assets.
func (f *Fetcher) checksums(ctx context.Context, s *Spec, tag string) (map[string]string, error) {
	u := releaseURL(s, tag, s.Checksums)

	body, err := f.get(ctx, s.Name, u)
	if err != nil {
		return nil, err
	}

	sums := map[string]string{}

	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		sum, name, ok := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		if ok {
			sums[strings.TrimPrefix(strings.TrimSpace(name), "*")] = sum
		}
	}

	assets := make(map[string]string, len(s.Assets))

	for _, plat := range slices.Sorted(maps.Keys(s.Assets)) {
		sum, ok := sums[s.Assets[plat]]
		if !ok {
			return nil, missingAsset(s.Name, tag, plat)
		}

		if !sha256RE.MatchString(sum) {
			return nil, &MalformedChecksumError{Source: s.Name, Asset: s.Assets[plat], URL: u}
		}

		assets[plat] = sum
	}

	return assets, nil
}

// releaseURL returns the URL of the file of the release tag of s.
func releaseURL(s *Spec, tag, file string) string {
	return strings.TrimSuffix(s.URL, "/") + "/releases/download/" + url.PathEscape(tag) + "/" + url.PathEscape(file)
}

// missingAsset returns the [*MissingAssetError] of the platform plat.
func missingAsset(name, version, plat string) error {
	osName, arch, _ := strings.Cut(plat, platformSep)

	return &MissingAssetError{Source: name, Version: version, OS: osName, Arch: arch}
}

// open makes a GET request and returns the body of a 200 response. A
// transport error and another status return an [*HTTPError].
func (f *Fetcher) open(ctx context.Context, name, u string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, &HTTPError{Source: name, URL: u, Text: err.Error(), Err: err}
	}

	resp, err := f.client().Do(req)
	if err != nil {
		return nil, &HTTPError{Source: name, URL: u, Text: err.Error(), Err: err}
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close() //nolint:errcheck // the body is abandoned

		return nil, &HTTPError{Source: name, URL: u, Status: resp.StatusCode, Text: resp.Status}
	}

	return resp.Body, nil
}

// get returns the body of a GET request, at most 1 MiB. Errors are those of
// [Fetcher.open], and an [*HTTPError] for a larger body.
func (f *Fetcher) get(ctx context.Context, name, u string) (string, error) {
	body, err := f.open(ctx, name, u)
	if err != nil {
		return "", err
	}

	defer body.Close() //nolint:errcheck // the body was read or abandoned

	data, err := io.ReadAll(io.LimitReader(body, maxSumsBytes+1))
	if err != nil {
		return "", &HTTPError{Source: name, URL: u, Text: err.Error(), Err: err}
	}

	if len(data) > maxSumsBytes {
		return "", &HTTPError{Source: name, URL: u, Status: http.StatusOK, Text: "response is larger than 1 MiB"}
	}

	return string(data), nil
}

// platform returns Platform, or the platform of the running program.
func (f *Fetcher) platform() string {
	if f == nil || f.Platform == "" {
		return runtime.GOOS + platformSep + runtime.GOARCH
	}

	return f.Platform
}

// requestTimeout limits the dial, the TLS handshake and the wait for the
// response headers of each request of the default client.
const requestTimeout = 30 * time.Second

// newClient returns a client whose transport limits the dial, the TLS
// handshake and the wait for the response headers to timeout each. It sets no
// overall timeout, because a large download takes long. It keeps no idle
// connections, so that a new client for each request leaves nothing open.
func newClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: timeout}).DialContext,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		DisableKeepAlives:     true,
		ForceAttemptHTTP2:     true,
	}}
}

// client returns Client, or else a new client with the default timeouts.
func (f *Fetcher) client() *http.Client {
	if f == nil || f.Client == nil {
		return newClient(requestTimeout)
	}

	return f.Client
}
