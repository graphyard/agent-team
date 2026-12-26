// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package gitcache_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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
		{name: "bad escape", url: "https://host/%zz", wantErr: true},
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

// TestLocate asks git which repository a name means in the folder of the project, and
// checks that the result of Locate means the same one from another folder. The folder of
// the project is behind a link, and its parent is not the parent of the link.
func TestLocate(t *testing.T) {
	t.Parallel()
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	work, link := filepath.Join(top, "project"), filepath.Join(top, "far", "link")
	for _, name := range []string{"project/x", "lib", "project/lib", "project/my lib", "project/a:b", "far/lib"} {
		makeRepo(t, filepath.Join(top, name), name)
	}
	makeLinks(t, map[string]string{link: work, work + "/out": top + "/far/lib", work + "/twice": "out"})
	tests := []struct {
		git, url string
		ssh      bool
	}{
		{"out/../lib", top + "/far/lib", false},
		{"twice/../lib", top + "/far/lib", false},
		{"./x//../out/.././lib", top + "/far/lib", false},
		{"./x", work + "/x", false},
		{"../lib", top + "/lib", false},
		{"lib", work + "/lib", false},
		{"lib/", work + "/lib", false},
		{"my lib", work + "/my lib", false},
		{"./a:b", work + "/a:b", false},
		{work + "/x", work + "/x", false},
		{"file://" + work + "/x", "file://" + work + "/x", false},
		{"git@localhost:o/r", "git@localhost:o/r", true},
		{"localhost:o/r", "localhost:o/r", true},
		{"a@b@localhost:o", "a@b@localhost:o", true},
		{"ssh://git@localhost/o/r", "ssh://git@localhost/o/r", true},
	}
	compared := testutil.CountCases(t, 15*2)
	for _, tt := range tests {
		for _, root := range []string{work, link} {
			got, err := gitcache.Locate(root, tt.git)
			if want := (gitcache.Repo{Git: tt.git, URL: tt.url}); err != nil || got != want {
				t.Errorf("Locate(%s, %s) = %+v, %v, want %+v", root, tt.git, got, err, want)
			}
			text := map[bool]string{true: tt.git, false: tt.git + " (" + tt.url + ")"}[tt.url == tt.git]
			if got.String() != text {
				t.Errorf("String() = %q, want %q", got, text)
			}
			there, here := lsRemote(t, root, tt.git), lsRemote(t, top, got.URL)
			if there != here {
				t.Errorf("git finds %q for %s in %s, and %q for %s", there, tt.git, root, here, got.URL)
			}
			want := map[bool]string{true: "it uses ssh", false: "refs/heads/"}[tt.ssh]
			if !strings.Contains(there, want) {
				t.Errorf("git finds %q for %s, want %q", there, tt.git, want)
			}
			compared()
		}
	}
}

// TestLocatePaths asks the operating system which folder each relative path of up to 4
// parts names in the folder of the project, and checks that the result of Locate names
// the same one. For a path that is not there, Locate must name no folder.
func TestLocatePaths(t *testing.T) {
	t.Parallel()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Each path of 4 parts stays below base, so no folder of the machine counts.
	top := filepath.Join(base, "a", "b", "c")
	work, link := filepath.Join(top, "project"), filepath.Join(top, "far", "project")
	for _, dir := range []string{"here", "project/here", "project/dir/here", "far/here", "far/folder/here"} {
		err = errors.Join(err, os.MkdirAll(filepath.Join(top, dir), dirPerm))
	}
	err = errors.Join(err, os.WriteFile(filepath.Join(work, "file"), nil, filePerm))
	if err != nil {
		t.Fatal(err)
	}
	makeLinks(t, map[string]string{link: work, work + "/away": "../far/folder", work + "/twice": "away"})
	compared := testutil.CountCases(t, 8*(1+9+81+729)*2)
	there := testutil.CountCases(t, 1192)
	for _, root := range []string{work, link} {
		for _, name := range relativePaths() {
			if checkLocate(t, root, name) {
				there()
			}
			compared()
		}
	}
}

// relativePaths returns each relative path of up to 4 parts. The first part is not
// empty, because such a path is absolute.
func relativePaths() []string {
	parts := []string{"here", "dir", "away", "twice", "file", "none", "..", ".", ""}
	longest := parts[:8]
	paths := slices.Clone(longest)
	for range 3 {
		longer := make([]string, 0, len(longest)*len(parts))
		for _, path := range longest {
			for _, part := range parts {
				longer = append(longer, path+"/"+part)
			}
		}
		longest = longer
		paths = append(paths, longer...)
	}
	return paths
}

// checkLocate compares the result of Locate for the path name with what the operating
// system finds, and tells whether the path is there.
func checkLocate(t *testing.T, root, name string) bool {
	t.Helper()
	want, wantErr := os.Stat(root + "/" + name)
	repo, err := gitcache.Locate(root, name)
	var got fs.FileInfo
	if err == nil {
		got, err = os.Stat(repo.URL)
	}
	if wantErr == nil && !os.SameFile(got, want) {
		t.Errorf("Locate(%s, %s) = %+v, %v, want the folder of the path", root, name, repo, err)
	}
	if wantErr != nil && got != nil && got.IsDir() {
		t.Errorf("Locate(%s, %s) = %+v, want no folder: %v", root, name, repo, wantErr)
	}
	return wantErr == nil
}

// makeLinks makes each link of links, which maps the path of a link to its target.
func makeLinks(t *testing.T, links map[string]string) {
	t.Helper()
	for link, target := range links {
		err := os.Symlink(target, link)
		if err != nil {
			t.Fatal(err)
		}
	}
}

// lsRemote returns what git in the folder dir says about the branches of the repository
// name. It uses no network: in place of ssh, it says that it would use it.
func lsRemote(t *testing.T, dir, name string) string {
	t.Helper()
	cmd := gitcache.Command(t.Context(), dir, "ls-remote", "--", name, "refs/heads/*")
	cmd.Env = append(cmd.Env, "GIT_SSH_COMMAND=echo it uses ssh >&2; false")
	out, err := cmd.CombinedOutput()
	if (err == nil) != strings.Contains(string(out), "refs/heads/") {
		t.Errorf("git ls-remote %s: %v and %q", name, err, out)
	}
	return string(out)
}

// makeRepo makes a git repository in dir with one commit, whose hash comes from name.
func makeRepo(t *testing.T, dir, name string) {
	t.Helper()
	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	testutil.Git(t, dir, "init", "-q", "-b", "main")
	testutil.Git(t, dir, "commit", "-q", "--allow-empty", "-m", name)
}

// TestLocateErrors checks the names that Locate refuses, and a project folder that is
// not there.
func TestLocateErrors(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"", "-x"} {
		_, err := gitcache.Locate(t.TempDir(), name)
		if !errors.Is(err, gitcache.ErrInvalid) {
			t.Errorf("Locate(%q) = %v, want ErrInvalid", name, err)
		}
	}
	_, err := gitcache.Locate(filepath.Join(t.TempDir(), "none"), "../lib")
	if !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "../lib: ") {
		t.Errorf("err = %v, want fs.ErrNotExist and the name", err)
	}
	// The library is there, but git does not go through a folder that is not.
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	makeRepo(t, filepath.Join(root, "repo"), "repo")
	const name = "none/../repo"
	if out := lsRemote(t, root, name); strings.Contains(out, "refs/heads/") {
		t.Errorf("git finds %q for %s", out, name)
	}
	_, err = gitcache.Locate(root, name)
	if !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), name+" ("+root+"/"+name+"): ") {
		t.Errorf("err = %v, want fs.ErrNotExist, the name and its folder", err)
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

	// A cache folder that is a file cannot hold the tree.
	file := filepath.Join(t.TempDir(), "file")

	err = os.WriteFile(file, nil, filePerm)
	if err != nil {
		t.Fatal(err)
	}

	err = gitcache.Fetch(t.Context(), file, []gitcache.Item{{Name: "x", Git: "https://h/o/r", Commit: fullCommit}})
	if err == nil || !strings.Contains(err.Error(), "create cache folder") {
		t.Fatalf("cache folder is a file: got %v", err)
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

// victimState returns the HEAD commit and the short status of the repository
// in dir. It runs git with [testutil.GitEnv], so that no GIT_ variable of the
// caller moves it from dir.
func victimState(t *testing.T, dir string) string {
	t.Helper()

	out := make([]string, 0, 2)

	for _, args := range [][]string{{"rev-parse", "HEAD"}, {"status", "--porcelain"}} {
		cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // fixed git, test arguments
		cmd.Dir = dir
		cmd.Env = testutil.GitEnv()

		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}

		out = append(out, strings.TrimSpace(string(b)))
	}

	return strings.Join(out, "\n")
}

// Not parallel: t.Setenv changes the environment.
func TestFetchIgnoresCallerRepository(t *testing.T) {
	const gitDir, dotGit = "GIT_DIR", ".git"

	for _, tc := range []struct {
		name string
		env  map[string]string
	}{
		{"git dir", map[string]string{gitDir: dotGit}},
		{"git dir and work tree", map[string]string{gitDir: dotGit, "GIT_WORK_TREE": "."}},
		{"index file", map[string]string{gitDir: dotGit, "GIT_INDEX_FILE": dotGit + "/index"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			url, commit := newRepo(t)

			// The victim shares history with the library and has one more
			// commit, so a checkout of the library commit would succeed in it.
			victim := filepath.Join(t.TempDir(), "victim")

			clone := exec.CommandContext(t.Context(), "git", "clone", "-q", //nolint:gosec // test arguments
				strings.TrimPrefix(url, filePrefix), victim)
			clone.Env = testutil.GitEnv()

			out, err := clone.CombinedOutput()
			if err != nil {
				t.Fatalf("clone: %v\n%s", err, out)
			}

			testutil.Commit(t, filePrefix+victim, map[string]string{"v.txt": "victim\n"})

			before := victimState(t, victim)

			for k, v := range tc.env {
				t.Setenv(k, filepath.Join(victim, v))
			}

			cache := t.TempDir()

			err = gitcache.Fetch(t.Context(), cache, []gitcache.Item{{Name: "x", Git: url, Commit: commit}})
			if err != nil {
				t.Fatal(err)
			}

			after := victimState(t, victim)
			if after != before {
				t.Errorf("victim repository changed\nbefore:\n%s\nafter:\n%s", before, after)
			}

			_, err = os.Stat(filepath.Join(mustPath(t, cache, url, commit), "library.yaml"))
			if err != nil {
				t.Errorf("cache tree: %v", err)
			}
		})
	}
}

func TestListRefsAnnotatedTag(t *testing.T) {
	t.Parallel()

	dir := testutil.GitSource(t, map[string]string{"+head": ""}, "v1.0.0", "v1.1.0")
	url := filePrefix + dir
	testutil.Tag(t, url, "v2.0.0")

	tags, head, err := gitcache.ListRefs(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}

	tagCommit, kind, err := gitcache.Resolve(t.Context(), dir, "v2.0.0")
	if err != nil || kind != "tag" {
		t.Fatal(err, kind)
	}

	if len(tags) != 3 {
		t.Fatalf("tags %v, want 3", tags)
	}

	if tags["v2.0.0"] != tagCommit {
		t.Errorf("annotated tag %s, want the peeled commit %s", tags["v2.0.0"], tagCommit)
	}

	headCommit, _, err := gitcache.Resolve(t.Context(), dir, "main")
	if err != nil || head != headCommit || head == tags["v1.1.0"] {
		t.Errorf("head %s, want %s (err %v)", head, headCommit, err)
	}
}

func TestListRefsErrors(t *testing.T) {
	t.Parallel()

	_, _, err := gitcache.ListRefs(t.Context(), "-x")
	if !errors.Is(err, gitcache.ErrInvalid) {
		t.Errorf("dash URL: got %v", err)
	}

	none := filepath.Join(t.TempDir(), "none")

	_, _, err = gitcache.ListRefs(t.Context(), none)
	if err == nil || !strings.Contains(err.Error(), none) {
		t.Errorf("missing repository: got %v, want an error that names %s", err, none)
	}
}

func TestIsAncestor(t *testing.T) {
	t.Parallel()

	dir := testutil.GitSource(t, map[string]string{"+head": ""}, "v1.0.0")
	first, _, err := gitcache.Resolve(t.Context(), dir, "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}

	second, _, err := gitcache.Resolve(t.Context(), dir, "main")
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name     string
		a, d     string
		want, ok bool
	}{
		{"ancestor", first, second, true, true},
		{"not ancestor", second, first, false, true},
		{"unknown commit", fullCommit, second, false, false},
		{"unknown descendant", first, fullCommit, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			got, err := gitcache.IsAncestor(t.Context(), dir, c.a, c.d)
			if (err == nil) != c.ok || got != c.want {
				t.Errorf("got %v, %v", got, err)
			}

			var nf *gitcache.RefNotFoundError
			if !c.ok && (!errors.Is(err, gitcache.ErrRefNotFound) || !errors.As(err, &nf) ||
				nf.Ref != fullCommit || nf.URL != dir || !nf.Commit ||
				err.Error() != "ref "+fullCommit+" not found in "+dir) {
				t.Errorf("got %v, want a *RefNotFoundError for %s in %s", err, fullCommit, dir)
			}
		})
	}
}

func TestIsAncestorBadInput(t *testing.T) {
	t.Parallel()

	dir := testutil.GitSource(t, nil)

	_, err := gitcache.IsAncestor(t.Context(), "-x", fullCommit, fullCommit)
	if !errors.Is(err, gitcache.ErrInvalid) {
		t.Errorf("dash URL: got %v", err)
	}

	_, err = gitcache.IsAncestor(t.Context(), dir, "main", fullCommit)
	if !errors.Is(err, gitcache.ErrInvalid) {
		t.Errorf("short commit: got %v", err)
	}

	none := filepath.Join(t.TempDir(), "none")

	_, err = gitcache.IsAncestor(t.Context(), none, fullCommit, fullCommit)
	if err == nil || !strings.Contains(err.Error(), none) {
		t.Errorf("missing repository: got %v, want an error that names %s", err, none)
	}
}

func TestIsCommit(t *testing.T) {
	t.Parallel()

	for ref, want := range map[string]bool{
		fullCommit:                  true,
		"main":                      false,
		"":                          false,
		fullCommit[:39]:             false,
		strings.ToUpper(fullCommit): false,
		fullCommit[:39] + "g":       false,
	} {
		if got := gitcache.IsCommit(ref); got != want {
			t.Errorf("IsCommit(%q) = %v, want %v", ref, got, want)
		}
	}
}

func TestCommand(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cmd := gitcache.Command(t.Context(), dir, "--version")

	if cmd.Dir != dir || !slices.Contains(cmd.Env, "GIT_TERMINAL_PROMPT=0") {
		t.Fatalf("dir %s, env %q", cmd.Dir, cmd.Env)
	}

	out, err := cmd.Output()
	if err != nil || !strings.HasPrefix(string(out), "git version") {
		t.Errorf("output %q (%v)", out, err)
	}
}
