// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package gitcache_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	graphyardKey = "github.com/graphyard/x"
	fullCommit   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	filePrefix   = "file://"
	filePerm     = 0o600
	dirPerm      = 0o750
)

func TestMain(m *testing.M) {
	os.Exit(testutil.VerifyTestMain(m))
}

// newRepo makes a repository with a library.yaml file and returns its URL and
// commit.
func newRepo(t *testing.T) (url, commit string) { //nolint:nonamedreturns // names document the results
	t.Helper()

	src := t.TempDir()

	err := os.WriteFile(filepath.Join(src, "library.yaml"), []byte("name: x\n"), filePerm)
	if err != nil {
		t.Fatal(err)
	}

	return testutil.GitRepo(t, src)
}

func mustKey(t *testing.T, url string) string {
	t.Helper()

	key, err := gitcache.Key(url)
	if err != nil {
		t.Fatal(err)
	}

	return key
}

func mustPath(t *testing.T, cache, url, commit string) string {
	t.Helper()

	path, err := gitcache.Path(cache, url, commit)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

func TestResolveTagBranchCommit(t *testing.T) {
	t.Parallel()

	url, first := newRepo(t)
	testutil.Tag(t, url, "v1")
	second := testutil.Commit(t, url, map[string]string{"a.txt": "a"})
	testutil.Branch(t, url, "feature")

	tests := []struct {
		name, ref, wantCommit, wantKind string
	}{
		{"annotated tag", "v1", first, "tag"},
		{"branch", "feature", second, "branch"},
		{"commit", first, first, "commit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			commit, kind, err := gitcache.Resolve(t.Context(), url, tt.ref)
			if err != nil || commit != tt.wantCommit || kind != tt.wantKind {
				t.Fatalf("got %q, %q, %v; want %q, %q", commit, kind, err, tt.wantCommit, tt.wantKind)
			}
		})
	}
}

func TestResolveMissingRef(t *testing.T) {
	t.Parallel()

	url, _ := newRepo(t)

	_, _, err := gitcache.Resolve(t.Context(), url, "nope")
	want := "ref nope not found in " + url + " (use a tag, a branch, or a full 40-character commit)"

	var refErr *gitcache.RefNotFoundError

	if err == nil || err.Error() != want || !errors.Is(err, gitcache.ErrRefNotFound) || !errors.As(err, &refErr) {
		t.Fatalf("got %v; want %q matching ErrRefNotFound", err, want)
	}
}

func TestResolveBadURL(t *testing.T) {
	t.Parallel()

	_, _, err := gitcache.Resolve(t.Context(), filePrefix+filepath.Join(t.TempDir(), "none"), "v1")
	if err == nil || errors.Is(err, gitcache.ErrRefNotFound) {
		t.Fatalf("got %v; want a git error", err)
	}
}

func TestKey(t *testing.T) {
	t.Parallel()

	local := regexp.MustCompile(`^local/[0-9a-f]{16}$`)
	tests := []struct {
		name, url, want string
		wantLocal       bool
		wantErr         bool
	}{
		{name: "scp", url: "git@github.com:graphyard/x.git", want: graphyardKey},
		{name: "scp no suffix", url: "git@github.com:graphyard/x", want: graphyardKey},
		{name: "ssh", url: "ssh://git@github.com/graphyard/x.git", want: graphyardKey},
		{name: "https", url: "https://github.com/graphyard/x.git", want: graphyardKey},
		{name: "https no suffix", url: "https://github.com/graphyard/x", want: graphyardKey},
		{name: "file", url: "file:///tmp/a", wantLocal: true},
		{name: "path", url: "/tmp/a", wantLocal: true},
		{name: "empty", url: "", wantErr: true},
		{name: "traversal", url: "https://host/../../x", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := gitcache.Key(tt.url)

			switch {
			case tt.wantErr:
				if !errors.Is(err, gitcache.ErrInvalid) {
					t.Fatalf("got %q, %v; want ErrInvalid", got, err)
				}
			case err != nil:
				t.Fatal(err)
			case tt.wantLocal && !local.MatchString(got):
				t.Fatalf("got %q; want local/<16 hex>", got)
			case !tt.wantLocal && got != tt.want:
				t.Fatalf("got %q; want %q", got, tt.want)
			default:
			}
		})
	}

	a, b, c := mustKey(t, "file:///tmp/a"), mustKey(t, "/tmp/a"), mustKey(t, "/tmp/b")
	if a != b || a == c {
		t.Fatalf("file and path of one folder must match, others differ: %q %q %q", a, b, c)
	}
}

func TestPath(t *testing.T) {
	t.Parallel()

	got := mustPath(t, "/c", "https://github.com/graphyard/x.git", fullCommit)
	want := filepath.Join(string(filepath.Separator)+"c", "libs", "github.com", "graphyard", "x", fullCommit)

	if got != want {
		t.Fatalf("got %q; want %q", got, want)
	}

	_, err := gitcache.Path("/c", "", fullCommit)
	if _, ok := errors.AsType[*gitcache.InvalidError](err); !ok {
		t.Fatalf("empty URL: got %v", err)
	}

	_, err = gitcache.Path("/c", "https://h/o/r", "abc")
	if !errors.Is(err, gitcache.ErrInvalid) || !strings.Contains(err.Error(), "commit") {
		t.Fatalf("short commit: got %v", err)
	}
}

func TestFetchPlacesTree(t *testing.T) {
	t.Parallel()

	url, commit := newRepo(t)
	cache := t.TempDir()

	err := gitcache.Fetch(t.Context(), cache, []gitcache.Item{{Name: "x", Git: url, Commit: commit}})
	if err != nil {
		t.Fatal(err)
	}

	dir := mustPath(t, cache, url, commit)

	_, err = os.Stat(filepath.Join(dir, "library.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(filepath.Join(dir, ".git"))
	if !os.IsNotExist(err) {
		t.Fatalf(".git must not exist: %v", err)
	}
}

func TestFetchSkipsCached(t *testing.T) {
	t.Parallel()

	url, commit := newRepo(t)
	cache := t.TempDir()
	items := []gitcache.Item{{Name: "x", Git: url, Commit: commit}}

	err := gitcache.Fetch(t.Context(), cache, items)
	if err != nil {
		t.Fatal(err)
	}

	err = os.RemoveAll(strings.TrimPrefix(url, filePrefix))
	if err != nil {
		t.Fatal(err)
	}

	err = gitcache.Fetch(t.Context(), cache, items)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFetchConcurrentSameCommit(t *testing.T) {
	t.Parallel()

	url, commit := newRepo(t)
	cache := t.TempDir()
	items := []gitcache.Item{{Name: "x", Git: url, Commit: commit}}

	var wg sync.WaitGroup

	errs := make([]error, 2)
	for i := range errs {
		wg.Go(func() {
			errs[i] = gitcache.Fetch(t.Context(), cache, items)
		})
	}

	wg.Wait()

	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	entries, err := os.ReadDir(filepath.Join(cache, "libs", filepath.FromSlash(mustKey(t, url))))
	if err != nil || len(entries) != 1 || entries[0].Name() != commit {
		t.Fatalf("want only %s, got %v, %v", commit, entries, err)
	}
}

func TestFetchFailureLeavesNoTree(t *testing.T) {
	t.Parallel()

	url, _ := newRepo(t)
	cache := t.TempDir()
	bad := strings.Repeat("0", len(fullCommit))

	err := gitcache.Fetch(t.Context(), cache, []gitcache.Item{{Name: "broken", Git: url, Commit: bad}})
	if err == nil || !strings.HasPrefix(err.Error(), "broken: ") {
		t.Fatalf("got %v; want an error starting with the item name", err)
	}

	_, err = os.Stat(mustPath(t, cache, url, bad))
	if !os.IsNotExist(err) {
		t.Fatalf("tree must not exist: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join(cache, "libs", filepath.FromSlash(mustKey(t, url))))
	if err != nil || len(entries) != 0 {
		t.Fatalf("temp folder left behind: %v, %v", entries, err)
	}
}

func TestFetchInvalidItem(t *testing.T) {
	t.Parallel()

	err := gitcache.Fetch(t.Context(), t.TempDir(), []gitcache.Item{{Name: "bad", Git: "", Commit: fullCommit}})
	if err == nil || !errors.Is(err, gitcache.ErrInvalid) || !strings.HasPrefix(err.Error(), "bad: ") {
		t.Fatalf("got %v", err)
	}
}

func TestLeftoverTempIgnored(t *testing.T) {
	t.Parallel()

	url, commit := newRepo(t)
	cache := t.TempDir()

	stale := filepath.Join(cache, "libs", filepath.FromSlash(mustKey(t, url)), ".tmp-x")

	err := os.MkdirAll(stale, dirPerm)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(stale, "junk"), []byte("x"), filePerm)
	if err != nil {
		t.Fatal(err)
	}

	err = gitcache.Fetch(t.Context(), cache, []gitcache.Item{{Name: "x", Git: url, Commit: commit}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestHostileURLsRunNothing(t *testing.T) {
	t.Parallel()

	marker := filepath.Join(t.TempDir(), "ran")
	cmd := "touch " + marker
	urls := []string{"--upload-pack=" + cmd, "ext::sh -c " + strings.ReplaceAll(cmd, " ", "\\ ")}

	for _, u := range urls {
		_, _, err := gitcache.Resolve(t.Context(), u, "v1")
		if err == nil {
			t.Errorf("Resolve(%q): want an error", u)
		}

		err = gitcache.Fetch(t.Context(), t.TempDir(), []gitcache.Item{{Name: "h", Git: u, Commit: fullCommit}})
		if err == nil {
			t.Errorf("Fetch(%q): want an error", u)
		}
	}

	_, err := os.Stat(marker)
	if !os.IsNotExist(err) {
		t.Fatalf("a hostile URL ran a command: %v", err)
	}

	_, _, err = gitcache.Resolve(t.Context(), urls[0], "v1")
	if !errors.Is(err, gitcache.ErrInvalid) {
		t.Fatalf("dash URL: got %v; want ErrInvalid", err)
	}
}
