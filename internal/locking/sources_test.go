// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package locking_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	srcTool   = "tool"
	srcTE     = "te"
	srcRel    = "rel"
	v100      = "v1.0.0"
	v110      = "v1.1.0"
	v120      = "v1.2.0"
	platform  = "linux/amd64"
	relAsset  = "rel.tar.gz"
	patchFile = "patches/tool.patch"
	mainRef   = "main"
	libFile   = "library.yaml"
	moveRel   = "rel v1.0.0 → v1.1.0"
	moveTool  = "tool v1.0.0 → v1.2.0"
	warnTE    = "note: te has no releases: it stays at the locked commit until you run agent-team update"
)

// addPatch is a patch that adds the file NEW with the given line. It applies
// to each version of the tool source.
func addPatch(line string) string {
	return "diff --git a/NEW b/NEW\nnew file mode 100644\n--- /dev/null\n+++ b/NEW\n@@ -0,0 +1 @@\n+" + line + "\n"
}

// editPatch changes a.txt from "a" to "b".
const editPatch = "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-a\n+b\n"

// srcFixture holds the three sources of a fixture core: tool (git, releases
// track, tags v1.0.0 to v1.2.0, tested v1.0.0), te (git, branch track,
// tested the first commit, HEAD one commit later) and rel (release, tags
// v1.0.0 and v1.1.0, tested v1.0.0).
type srcFixture struct {
	toolURL, teURL, relURL string
	teFirst, teHead        string
	o                      locking.Options
	core                   fstest.MapFS
}

func newSources(t *testing.T) *srcFixture {
	t.Helper()
	f := &srcFixture{
		toolURL: testutil.GitSource(t, map[string]string{"a.txt": "a\n"}, v100, v110, v120),
		teURL:   testutil.GitSource(t, map[string]string{"b.txt": "b\n", "+head": ""}, v100),
		relURL:  testutil.GitSource(t, nil, v100, v110),
	}
	f.teFirst = commitOf(t, f.teURL, v100)
	f.teHead = commitOf(t, f.teURL, mainRef)
	srv := testutil.ReleaseServer(t, map[string]map[string][]byte{
		v100: {relAsset: tarGz(t, "1")},
		v110: {relAsset: tarGz(t, "2")},
		v120: {"other.tar.gz": tarGz(t, "3")},
	})
	f.o = locking.Options{Fetcher: sources.Fetcher{
		CacheDir: t.TempDir(), Platform: platform, Client: &http.Client{Transport: rewrite(srv)},
	}}
	f.core = fstest.MapFS{patchFile: {Data: []byte(addPatch("one"))}}
	f.setDecl("", "")
	f.o.Core = f.core
	return f
}

// setDecl writes the library.yaml of the fixture core. toolMin and toolTested
// replace the min and the tested version of tool when not empty.
func (f *srcFixture) setDecl(toolMin, toolTested string) {
	tested := v100
	if toolTested != "" {
		tested = toolTested
	}
	minLine := ""
	if toolMin != "" {
		minLine = "    min: " + toolMin + "\n"
	}
	f.core[libFile] = &fstest.MapFile{Data: []byte("name: core\nschema: 2\nsources:\n" +
		"  tool:\n    git: " + f.toolURL + "\n    tested: " + tested + "\n" + minLine +
		"    patches: [" + patchFile + "]\n" +
		"  te:\n    git: " + f.teURL + "\n    track: branch\n    tested: " + f.teFirst + "\n" +
		"  rel:\n    release: " + f.relURL + "\n    tested: v1.0.0\n" +
		"    assets: {" + platform + ": " + relAsset + "}\n    checksums: SHA256SUMS\n")}
}

// rewrite is a transport that sends each request for a release file to the
// release server at its URL, so that the release URL can be a git repository
// for the tags.
type rewrite string

func (srv rewrite) RoundTrip(r *http.Request) (*http.Response, error) {
	_, rest, _ := strings.Cut(r.URL.Path, "/releases/download/")
	u, err := url.Parse(string(srv) + "/releases/download/" + rest)
	if err != nil {
		return nil, fmt.Errorf("rewrite: %w", err)
	}
	r2 := r.Clone(r.Context())
	r2.URL, r2.Host = u, u.Host
	return http.DefaultTransport.RoundTrip(r2) //nolint:wrapcheck // a test transport
}

// tarGz returns an archive with the file rel/bin.
func tarGz(t *testing.T, content string) []byte {
	t.Helper()
	const name = "rel/bin"
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg})
	if err == nil {
		_, err = tw.Write([]byte(content))
	}
	err = errors.Join(err, tw.Close(), gz.Close())
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func commitOf(t *testing.T, gitURL, ref string) string {
	t.Helper()
	c, _, err := gitcache.Resolve(t.Context(), gitURL, ref)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// gitIn runs git in the repository dir.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	//nolint:gosec // a test runs git with its own arguments
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = testutil.GitEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func (f *srcFixture) lock(t *testing.T, p *project.Project, old *project.Lock) *locking.Result {
	t.Helper()
	res, err := locking.Lock(t.Context(), p, old, f.o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (f *srcFixture) update(t *testing.T, p *project.Project, old *project.Lock, names ...string) *locking.Result {
	t.Helper()
	res, err := locking.Update(t.Context(), p, old, f.o, names)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func source(t *testing.T, l *project.Lock, name string) project.LockedSource {
	t.Helper()
	s, ok := l.Source(name)
	if !ok {
		t.Fatalf("no source %s in %+v", name, l.Sources)
	}
	return s
}

// prepared reports whether the cache folder of the locked source exists.
func (f *srcFixture) prepared(t *testing.T, res *locking.Result, name string) bool {
	t.Helper()
	s := source(t, res.Lock, name)
	core := res.Libs[0]
	dir, err := f.o.Fetcher.Dir(core.Sources[name],
		sources.Resolved{Version: s.Version, Commit: s.Commit, Assets: s.Assets}, core.Root)
	if err != nil {
		t.Fatal(err)
	}
	_, err = os.Stat(dir)
	return err == nil
}

func pins(kv ...string) *project.Project {
	p := &project.Project{Pins: map[string]string{}}
	for i := 0; i+1 < len(kv); i += 2 {
		p.Pins[kv[i]] = kv[i+1]
	}
	return p
}

func TestLockUsesTested(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	res := f.lock(t, pins(), nil)
	core := res.Libs[0]
	recipes, err := core.Recipes()
	if err != nil {
		t.Fatal(err)
	}
	want := []project.LockedSource{
		{
			Name: srcRel, Kind: sources.KindRelease, URL: f.relURL, Track: sources.TrackReleases, Version: v100,
			Assets: map[string]string{platform: sha(tarGz(t, "1"))}, Recipe: recipes[srcRel],
		},
		{
			Name: srcTE, Kind: sources.KindGit, URL: f.teURL, Track: sources.TrackBranch, Commit: f.teFirst,
			Recipe: recipes[srcTE],
		},
		{
			Name: srcTool, Kind: sources.KindGit, URL: f.toolURL, Track: sources.TrackReleases, Version: v100,
			Commit: commitOf(t, f.toolURL, v100), Recipe: recipes[srcTool],
		},
	}
	if !reflect.DeepEqual(res.Lock.Sources, want) {
		t.Fatalf("sources\n got %+v\nwant %+v", res.Lock.Sources, want)
	}
	hash, err := library.HashOf(f.core)
	if err != nil || res.Lock.Core.ContentHash != hash || core.ContentHash != hash {
		t.Errorf("core hash %q, want %q", res.Lock.Core.ContentHash, hash)
	}
	for _, n := range []string{srcRel, srcTE, srcTool} {
		if !f.prepared(t, res, n) {
			t.Errorf("%s not prepared", n)
		}
	}
	if len(res.Moves) != 0 {
		t.Errorf("moves %v", res.Moves)
	}
}

func TestLockUsesPin(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	res := f.lock(t, pins(srcTool, v110, srcTE, f.teHead), nil)
	tool, te := source(t, res.Lock, srcTool), source(t, res.Lock, srcTE)
	if tool.Version != v110 || !tool.Pinned || te.Commit != f.teHead || !te.Pinned {
		t.Fatalf("tool %+v, te %+v", tool, te)
	}
	if rel := source(t, res.Lock, srcRel); rel.Pinned || rel.Version != v100 {
		t.Fatalf("rel %+v", rel)
	}

	cases := []struct {
		name string
		p    *project.Project
		is   error
		msg  string
	}{
		{"branch", pins(srcTool, mainRef), sources.ErrPin, "tool: pin main is a branch; pin a tag or a commit"},
		{"unknown", pins("nope", v100), sources.ErrUnknownSource, "unknown source nope. Sources: rel, te, tool"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := locking.Lock(t.Context(), c.p, nil, f.o)
			if !errors.Is(err, c.is) || err.Error() != c.msg {
				t.Fatalf("got %v, want %q", err, c.msg)
			}
		})
	}
}

func TestLockKeepsLocked(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	first := f.update(t, pins(), f.lock(t, pins(), nil).Lock)
	second := f.lock(t, pins(), first.Lock)
	if !reflect.DeepEqual(second.Lock.Sources, first.Lock.Sources) {
		t.Fatalf("lock moved sources\n got %+v\nwant %+v", second.Lock.Sources, first.Lock.Sources)
	}
	if source(t, second.Lock, srcTool).Version != v120 {
		t.Fatalf("tool %+v", source(t, second.Lock, srcTool))
	}
}

func TestLockRecipeChanged(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	first := f.update(t, pins(), f.lock(t, pins(), nil).Lock)
	f.core[patchFile] = &fstest.MapFile{Data: []byte(addPatch("two"))}
	second := f.lock(t, pins(), first.Lock)
	tool := source(t, second.Lock, srcTool)
	if tool.Version != v100 || tool.Recipe == source(t, first.Lock, srcTool).Recipe {
		t.Fatalf("tool %+v", tool)
	}
	if !f.prepared(t, second, srcTool) {
		t.Error("tool not prepared")
	}
	// The move back to the tested version is reported.
	if want := []string{"tool v1.2.0 → v1.0.0 (tested version)"}; !reflect.DeepEqual(second.Moves, want) {
		t.Errorf("moves %q, want %q", second.Moves, want)
	}
	// The other sources keep their versions.
	if rel := source(t, second.Lock, srcRel); rel.Version != v110 {
		t.Fatalf("rel %+v", rel)
	}
}

// A new tested version that is newer than the locked one moves the source
// forward, with no line: only a move back is reported.
func TestLockForwardNoLine(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	first := f.lock(t, pins(), nil)
	f.setDecl("", v110)
	second := f.lock(t, pins(), first.Lock)
	if tool := source(t, second.Lock, srcTool); tool.Version != v110 {
		t.Fatalf("tool %+v", tool)
	}
	if len(second.Moves) != 0 {
		t.Errorf("moves %q, want none", second.Moves)
	}
}

func TestLockPinChanged(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	first := f.lock(t, pins(srcTool, v110), nil)
	second := f.lock(t, pins(srcTool, v120), first.Lock)
	if tool := source(t, second.Lock, srcTool); tool.Version != v120 || !tool.Pinned {
		t.Fatalf("pin changed: %+v", tool)
	}
	third := f.lock(t, pins(), second.Lock)
	if tool := source(t, third.Lock, srcTool); tool.Version != v100 || tool.Pinned {
		t.Fatalf("pin removed: %+v", tool)
	}
	// A pin is the user's choice: lock reports no move for it.
	for i, res := range []*locking.Result{first, second} {
		if len(res.Moves) != 0 {
			t.Errorf("lock %d: moves %q, want none", i+1, res.Moves)
		}
	}
	// Removing the pin goes back to the tested version, and that is reported.
	if want := []string{"tool v1.2.0 → v1.0.0 (tested version)"}; !reflect.DeepEqual(third.Moves, want) {
		t.Errorf("pin removed: moves %q, want %q", third.Moves, want)
	}
}

func TestLockSchema1AddsSources(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	p := &project.Project{Dir: t.TempDir()}
	err := os.WriteFile(filepath.Join(p.Dir, "agent-team.lock"),
		[]byte("schema: 1\ncore: {version: 0.1.0, content_hash: old}\nlibraries: []\n"), filePerm)
	if err != nil {
		t.Fatal(err)
	}
	old, err := project.ReadLock(p)
	if err != nil || len(old.Sources) != 0 {
		t.Fatalf("schema 1 lock %+v, %v", old, err)
	}
	res := f.lock(t, p, old)
	if len(res.Lock.Sources) != 3 || source(t, res.Lock, srcTool).Version != v100 ||
		source(t, res.Lock, srcTE).Commit != f.teFirst || source(t, res.Lock, srcRel).Version != v100 {
		t.Fatalf("sources %+v", res.Lock.Sources)
	}
	err = project.WriteLock(p, res.Lock)
	if err != nil {
		t.Fatal(err)
	}
	l, err := project.ReadLock(p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = resolve.Open(t.Context(), p, l, f.o)
	if err != nil {
		t.Fatalf("open after lock: %v", err)
	}
}

func TestPinBelowRaisedMin(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(srcTool, v100), nil).Lock
	f.setDecl(v110, v110)
	_, err := locking.Lock(t.Context(), pins(srcTool, v100), old, f.o)
	var be *sources.BelowMinError
	if !errors.Is(err, sources.ErrBelowMin) || !errors.As(err, &be) ||
		err.Error() != "tool: version v1.0.0 is below the minimum v1.1.0" {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateSources(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(), nil).Lock
	res := f.update(t, pins(), old)
	want := []string{
		moveRel,
		"te " + f.teFirst[:7] + " → " + f.teHead[:7] + " (branch)",
		moveTool,
	}
	if !reflect.DeepEqual(res.Moves, want) {
		t.Fatalf("moves\n got %q\nwant %q", res.Moves, want)
	}
	for _, n := range []string{srcRel, srcTE, srcTool} {
		if !f.prepared(t, res, n) {
			t.Errorf("%s not prepared", n)
		}
	}
	if rel := source(t, res.Lock, srcRel); rel.Assets[platform] != sha(tarGz(t, "2")) {
		t.Errorf("rel %+v", rel)
	}

	t.Run("pinned", func(t *testing.T) {
		t.Parallel()
		p := pins(srcTool, v110)
		got := f.update(t, p, f.lock(t, p, nil).Lock, srcTool)
		if !reflect.DeepEqual(got.Moves, []string{"tool pinned"}) || source(t, got.Lock, srcTool).Version != v110 {
			t.Fatalf("moves %q, tool %+v", got.Moves, source(t, got.Lock, srcTool))
		}
	})

	t.Run("pinned not named", func(t *testing.T) {
		t.Parallel()
		p := pins(srcTool, v110)
		got := f.update(t, p, f.lock(t, p, nil).Lock)
		want := []string{moveRel, "te " + f.teFirst[:7] + " → " + f.teHead[:7] + " (branch)"}
		if !reflect.DeepEqual(got.Moves, want) || source(t, got.Lock, srcTool).Version != v110 {
			t.Fatalf("moves %q, tool %+v", got.Moves, source(t, got.Lock, srcTool))
		}
	})

	t.Run("nothing new", func(t *testing.T) {
		t.Parallel()
		again := f.update(t, pins(), res.Lock)
		if len(again.Moves) != 0 || !reflect.DeepEqual(again.Lock.Sources, res.Lock.Sources) {
			t.Fatalf("moves %q", again.Moves)
		}
	})
}

func TestUpdateNeverBack(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.update(t, pins(), f.lock(t, pins(), nil).Lock).Lock
	gitIn(t, f.toolURL, "tag", "-d", v120)
	res := f.update(t, pins(), old)
	if tool := source(t, res.Lock, srcTool); tool.Version != v120 {
		t.Fatalf("tool %+v", tool)
	}
	w := "warning: tool: newest v1.1.0 is older than the locked v1.2.0; kept v1.2.0"
	if !strings.Contains(strings.Join(res.Warnings, "\n"), w) || len(res.Moves) != 0 {
		t.Fatalf("warnings %q, moves %q", res.Warnings, res.Moves)
	}
}

// When the declaration changed, update goes to the newest version even when
// it is older than the locked one, and the move line says so.
func TestUpdateOlderAfterDeclChange(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.update(t, pins(), f.lock(t, pins(), nil).Lock).Lock
	gitIn(t, f.toolURL, "tag", "-d", v120)
	f.core[patchFile] = &fstest.MapFile{Data: []byte(addPatch("two"))}
	res := f.update(t, pins(), old)
	if tool := source(t, res.Lock, srcTool); tool.Version != v110 {
		t.Fatalf("tool %+v", tool)
	}
	if want := "tool v1.2.0 → v1.1.0 (older than locked)"; !slices.Contains(res.Moves, want) {
		t.Errorf("moves %q, want %q", res.Moves, want)
	}
}

func TestUpdateMissingAsset(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(), nil).Lock
	gitIn(t, f.relURL, "tag", v120)
	res := f.update(t, pins(), old, srcRel)
	if rel := source(t, res.Lock, srcRel); rel.Version != v110 || rel.Assets[platform] != sha(tarGz(t, "2")) {
		t.Fatalf("rel %+v", rel)
	}
	want := []string{
		"warning: rel: v1.2.0 has no archive for linux/amd64; skipped",
		warnTE,
	}
	if !reflect.DeepEqual(res.Warnings, want) || !reflect.DeepEqual(res.Moves, []string{moveRel}) {
		t.Fatalf("warnings %q, moves %q", res.Warnings, res.Moves)
	}
}

// TestUpdateIncompleteRelease pushes release tags whose release files are not
// uploaded yet. update goes down to the newest complete release, at most 3
// tags; when it finds none, it keeps the locked version.
func TestUpdateIncompleteRelease(t *testing.T) {
	t.Parallel()
	const v130, v140 = "v1.3.0", "v1.4.0"
	te := func(f *srcFixture) string { return "te " + f.teFirst[:7] + " → " + f.teHead[:7] + " (branch)" }
	notFound := func(f *srcFixture, tag string) string {
		return "warning: rel: GET " + f.relURL + "/releases/download/" + tag + "/SHA256SUMS: 404 Not Found; skipped"
	}
	cases := []struct {
		name     string
		tags     []string
		version  string
		warnings func(f *srcFixture) []string
		moves    func(f *srcFixture) []string
	}{
		{
			"no checksum file",
			[]string{v130},
			v110,
			func(f *srcFixture) []string { return []string{notFound(f, v130)} },
			func(f *srcFixture) []string {
				return []string{moveRel, te(f), moveTool}
			},
		},
		{
			"two skipped",
			[]string{v120, v130},
			v110,
			func(f *srcFixture) []string {
				return []string{notFound(f, v130), "warning: rel: v1.2.0 has no archive for linux/amd64; skipped"}
			},
			func(f *srcFixture) []string {
				return []string{moveRel, te(f), moveTool}
			},
		},
		{
			"three incomplete",
			[]string{v120, v130, v140},
			v100,
			func(*srcFixture) []string {
				return []string{"warning: rel: no complete release in v1.4.0, v1.3.0, v1.2.0; kept v1.0.0"}
			},
			func(f *srcFixture) []string { return []string{te(f), moveTool} },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newSources(t)
			old := f.lock(t, pins(), nil).Lock
			for _, tag := range c.tags {
				gitIn(t, f.relURL, "tag", tag)
			}
			res, err := locking.Update(t.Context(), pins(), old, f.o, nil)
			if err != nil {
				t.Fatalf("update of all sources: %v", err)
			}
			if rel := source(t, res.Lock, srcRel); rel.Version != c.version {
				t.Errorf("rel %+v, want %s", rel, c.version)
			}
			want := append(c.warnings(f), warnTE)
			if !reflect.DeepEqual(res.Warnings, want) {
				t.Errorf("warnings\n got %q\nwant %q", res.Warnings, want)
			}
			if !reflect.DeepEqual(res.Moves, c.moves(f)) {
				t.Errorf("moves\n got %q\nwant %q", res.Moves, c.moves(f))
			}
		})
	}
}

func TestUpdatePatchFails(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	f.core[patchFile] = &fstest.MapFile{Data: []byte(editPatch)}
	old := f.lock(t, pins(), nil).Lock
	testutil.Commit(t, "file://"+f.toolURL, map[string]string{"a.txt": "changed\n"})
	gitIn(t, f.toolURL, "tag", "v2.0.0")
	res, err := locking.Update(t.Context(), pins(), old, f.o, []string{srcTool})
	var pe *sources.PatchError
	if res != nil || !errors.Is(err, sources.ErrPatch) || !errors.As(err, &pe) || pe.Locked != v100 {
		t.Fatalf("got %v, %v", res, err)
	}
	want := "tool: patch patches/tool.patch does not apply to v2.0.0; pin the source in project.yaml to keep v1.0.0"
	if err.Error() != want {
		t.Errorf("message %q, want %q", err, want)
	}
}

// TestUpdateAddEntryGone moves a source to a version that lacks an entry of
// add. update fails, so that the caller keeps the lock file.
func TestUpdateAddEntryGone(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	gitURL := testutil.GitSource(t, map[string]string{
		"plugin/a.txt": "a\n", "skills/one/SKILL.md": "one\n",
	}, v100)
	f.core[libFile] = &fstest.MapFile{Data: []byte("name: core\nschema: 2\nsources:\n" +
		"  tool:\n    git: " + gitURL + "\n    tested: " + v100 + "\n    path: plugin\n    add: [skills/one]\n")}
	old := f.lock(t, pins(), nil).Lock
	gitIn(t, gitURL, "rm", "-q", "-r", "skills/one")
	gitIn(t, gitURL, "commit", "-q", "-m", "remove the skill")
	gitIn(t, gitURL, "tag", "v2.0.0")

	res, err := locking.Update(t.Context(), pins(), old, f.o, []string{srcTool})
	if res != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, %v", res, err)
	}
	if msg := err.Error(); !strings.HasPrefix(msg, srcTool+": ") || !strings.Contains(msg, "skills/one") {
		t.Errorf("message %q does not name the source and the entry", msg)
	}
}

func TestUpdateUnreachable(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(), nil).Lock
	err := os.RemoveAll(f.toolURL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = locking.Update(t.Context(), pins(), old, f.o, []string{srcTool})
	if err == nil || !strings.HasPrefix(err.Error(), "tool: ") || !strings.Contains(err.Error(), f.toolURL) {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateNamesSource(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(), nil).Lock
	res := f.update(t, pins(), old, srcTE)
	want := []string{"te " + f.teFirst[:7] + " → " + f.teHead[:7] + " (branch)"}
	if !reflect.DeepEqual(res.Moves, want) {
		t.Fatalf("moves %q", res.Moves)
	}
	if tool := source(t, res.Lock, srcTool); tool.Version != v100 {
		t.Fatalf("tool %+v", tool)
	}

	_, err := locking.Update(t.Context(), pins(), old, f.o, []string{"zzz"})
	var ue *locking.UnknownLibraryError
	if !errors.Is(err, locking.ErrUnknownLibrary) || !errors.As(err, &ue) ||
		err.Error() != "unknown library or source zzz. Names: rel, te, tool" {
		t.Fatalf("got %v", err)
	}
}

func TestBranchTrackWarning(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	w := warnTE
	cases := []struct {
		name string
		p    *project.Project
		want []string
	}{
		{"branch", pins(), []string{w}},
		{"pinned", pins(srcTE, f.teFirst), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := f.lock(t, c.p, nil)
			if !reflect.DeepEqual(res.Warnings, c.want) {
				t.Fatalf("lock warnings %q", res.Warnings)
			}
			res = f.update(t, c.p, res.Lock)
			if !reflect.DeepEqual(res.Warnings, c.want) {
				t.Fatalf("update warnings %q", res.Warnings)
			}
		})
	}
}

func TestFetchEnsuresSources(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	res := f.lock(t, pins(), nil)
	err := os.RemoveAll(filepath.Join(f.o.Fetcher.CacheDir, "sources"))
	if err == nil {
		err = os.RemoveAll(filepath.Join(f.o.Fetcher.CacheDir, "releases"))
	}
	if err != nil {
		t.Fatal(err)
	}
	err = locking.Fetch(t.Context(), pins(), res.Lock, f.o)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{srcRel, srcTE, srcTool} {
		if !f.prepared(t, res, n) {
			t.Errorf("%s not prepared", n)
		}
	}
	err = locking.Fetch(t.Context(), pins(), nil, f.o)
	if err != nil {
		t.Errorf("nil lock: %v", err)
	}
	gone := *res.Lock
	gone.Sources = append(slices.Clone(gone.Sources), project.LockedSource{Name: "gone"})
	err = locking.Fetch(t.Context(), pins(), &gone, f.o)
	if !errors.Is(err, sources.ErrUnknownSource) {
		t.Errorf("unknown source: %v", err)
	}
}

// TestFetchChecksLock gives fetch a lock that is stale for the core or for
// project.yaml. fetch reports it, as build does, and prepares nothing.
func TestFetchChecksLock(t *testing.T) {
	t.Parallel()
	bad := "diff --git a/zzz b/zzz\n--- a/zzz\n+++ b/zzz\n@@ -1 +1 @@\n-x\n+y\n"
	cases := []struct {
		name  string
		p     *project.Project
		patch string
		is    error
	}{
		{"core changed", pins(), bad, project.ErrCoreChanged},
		{"pin changed", pins(srcTool, v110), "", project.ErrStaleLock},
		{"nil project", nil, "", project.ErrNilArgument},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newSources(t)
			res := f.lock(t, pins(), nil)
			err := os.RemoveAll(filepath.Join(f.o.Fetcher.CacheDir, "sources"))
			if err != nil {
				t.Fatal(err)
			}
			if c.patch != "" {
				f.core[patchFile] = &fstest.MapFile{Data: []byte(c.patch)}
			}
			err = locking.Fetch(t.Context(), c.p, res.Lock, f.o)
			if !errors.Is(err, c.is) {
				t.Fatalf("got %v, want %v", err, c.is)
			}
			if f.prepared(t, res, srcTool) {
				t.Error("fetch prepared tool from a stale lock")
			}
		})
	}
}

func TestOptionsZero(t *testing.T) {
	t.Parallel()
	// A zero Core is the embedded core library. Its first source in name
	// order is codegraph, a release source. The canceled context stops the
	// lock before it reaches the network.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	o := locking.Options{Fetcher: sources.Fetcher{CacheDir: t.TempDir()}}
	_, err := locking.Lock(ctx, &project.Project{}, nil, o)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "codegraph") {
		t.Fatalf("err = %v, want the canceled lock of the embedded source codegraph", err)
	}
}

func TestUpdateAfterPinRemoved(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(srcTool, v110), nil).Lock
	res := f.update(t, pins(), old, srcTool)
	if tool := source(t, res.Lock, srcTool); tool.Version != v120 || tool.Pinned {
		t.Fatalf("tool %+v", tool)
	}
	if want := []string{"tool v1.1.0 → v1.2.0"}; !reflect.DeepEqual(res.Moves, want) {
		t.Fatalf("moves %q", res.Moves)
	}
}

// TestUpdateBranchReset resets the branch of te, so that the locked commit is
// gone from the remote. update keeps the locked commit and warns.
func TestUpdateBranchReset(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.update(t, pins(), f.lock(t, pins(), nil).Lock, srcTE).Lock
	if s := source(t, old, srcTE); s.Commit != f.teHead {
		t.Fatalf("setup: te %+v", s)
	}
	gitIn(t, f.teURL, "reset", "--hard", f.teFirst)
	gitIn(t, f.teURL, "reflog", "expire", "--expire=now", "--all")
	gitIn(t, f.teURL, "gc", "--prune=now", "--quiet")
	res, err := locking.Update(t.Context(), pins(), old, f.o, nil)
	if err != nil {
		t.Fatalf("update after a branch reset: %v", err)
	}
	if te := source(t, res.Lock, srcTE); te.Commit != f.teHead {
		t.Errorf("te %+v, want the locked commit %s", te, f.teHead)
	}
	want := []string{
		warnTE,
		"warning: te: the branch history changed; kept " + f.teHead[:7],
	}
	if !reflect.DeepEqual(res.Warnings, want) {
		t.Errorf("warnings %q, want %q", res.Warnings, want)
	}
	if moves := []string{moveRel, moveTool}; !reflect.DeepEqual(res.Moves, moves) {
		t.Errorf("moves %q, want %q", res.Moves, moves)
	}
}

func TestUpdateLockedCommitUnknown(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(), nil).Lock
	unknown := strings.Repeat("0", 40)
	for i := range old.Sources {
		if old.Sources[i].Name == srcTE {
			old.Sources[i].Commit = unknown
		}
	}
	res, err := locking.Update(t.Context(), pins(), old, f.o, []string{srcTE})
	if err != nil {
		t.Fatal(err)
	}
	if te := source(t, res.Lock, srcTE); te.Commit != unknown || len(res.Moves) != 0 {
		t.Fatalf("te %+v, moves %q", te, res.Moves)
	}
	w := "warning: te: the branch history changed; kept 0000000"
	if !slices.Contains(res.Warnings, w) {
		t.Fatalf("warnings %q, want %q", res.Warnings, w)
	}
}

// TestUpdateLockedVersionInvalid gives update a locked release version that
// is not semver. The comparison with the newest version fails, and so does
// update.
func TestUpdateLockedVersionInvalid(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	old := f.lock(t, pins(), nil).Lock
	for i := range old.Sources {
		if old.Sources[i].Name == srcTool {
			old.Sources[i].Version = "junk"
		}
	}
	_, err := locking.Update(t.Context(), pins(), old, f.o, []string{srcTool})
	if !errors.Is(err, sources.ErrInvalidVersion) {
		t.Fatalf("got %v, want ErrInvalidVersion", err)
	}
}

func TestSourceErrors(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	badCore := locking.Options{Core: fstest.MapFS{libFile: {Data: []byte("name: [\n")}}, Fetcher: f.o.Fetcher}
	missingPatch := f.o
	missingPatch.Core = fstest.MapFS{libFile: {Data: []byte("name: core\nschema: 2\nsources:\n" +
		"  tool:\n    git: " + f.toolURL + "\n    tested: v1.0.0\n    patches: [none.patch]\n")}}
	badLib := *f.lock(t, pins(), nil).Lock
	badLib.Libraries = []project.LockedLib{
		{Name: "a", Git: filepath.Join(t.TempDir(), "none"), Commit: strings.Repeat("a", 40)},
	}
	cases := map[string]func() error{
		"lock core": func() error {
			_, err := locking.Lock(t.Context(), pins(), nil, badCore)
			return err
		},
		"update core": func() error {
			_, err := locking.Update(t.Context(), pins(), nil, badCore, nil)
			return err
		},
		"fetch core":    func() error { return locking.Fetch(t.Context(), pins(), &project.Lock{}, badCore) },
		"fetch library": func() error { return locking.Fetch(t.Context(), pins(), &badLib, f.o) },
		"missing patch": func() error {
			_, err := locking.Lock(t.Context(), pins(), nil, missingPatch)
			return err
		},
		"missing patch fetch": func() error {
			return locking.Fetch(t.Context(), pins(), &project.Lock{}, missingPatch)
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := call()
			if err == nil {
				t.Fatal("want error")
			}
			if strings.HasPrefix(name, "missing patch") && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestUnknownPinBeforeFetch(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	// Resolving or fetching this library fails, so the pin check must come
	// first.
	p := pins("nope", v100)
	p.Libraries = []project.LibSpec{{Name: "a", Git: filepath.Join(t.TempDir(), "none"), Ref: v100}}
	_, err := locking.Lock(t.Context(), p, nil, f.o)
	if !errors.Is(err, sources.ErrUnknownSource) || err.Error() != "unknown source nope. Sources: rel, te, tool" {
		t.Fatalf("got %v", err)
	}
	_, err = locking.Update(t.Context(), p, nil, f.o, nil)
	if !errors.Is(err, sources.ErrUnknownSource) {
		t.Fatalf("update: got %v", err)
	}
}

func TestSourceDirs(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	res := f.lock(t, pins(), nil)
	core := res.Libs[0]
	dirs, err := locking.SourceDirs(res.Lock, core, &f.o.Fetcher)
	if err != nil {
		t.Fatal(err)
	}
	ensured, err := locking.EnsureSources(t.Context(), res.Lock, core, &f.o.Fetcher)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dirs, ensured) || len(dirs) != 3 {
		t.Fatalf("SourceDirs = %v, EnsureSources = %v", dirs, ensured)
	}
	for name, dir := range ensured {
		_, err := os.Stat(dir)
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if want := filepath.Join(f.o.Fetcher.CacheDir, "releases", srcRel, "v1.0.0-linux-amd64"); dirs[srcRel] != want {
		t.Errorf("rel = %s, want %s", dirs[srcRel], want)
	}
}

func TestSourceDirsEdges(t *testing.T) {
	t.Parallel()
	f := newSources(t)
	res := f.lock(t, pins(), nil)
	core := res.Libs[0]
	unknown := &project.Lock{Sources: []project.LockedSource{{Name: "nope"}}}
	badCommit := &project.Lock{Sources: []project.LockedSource{{Name: srcTool, Version: v100, Commit: "short"}}}
	for _, tt := range []struct {
		name string
		l    *project.Lock
		core *library.Library
		is   error
	}{
		{"nil lock", nil, core, nil},
		{"nil core", res.Lock, nil, nil},
		{"unknown", unknown, core, sources.ErrUnknownSource},
		{"bad commit", badCommit, core, gitcache.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dirs, err := locking.SourceDirs(tt.l, tt.core, &f.o.Fetcher)
			ensured, eerr := locking.EnsureSources(t.Context(), tt.l, tt.core, &f.o.Fetcher)
			if tt.is == nil {
				if err != nil || eerr != nil || len(dirs) != 0 || len(ensured) != 0 {
					t.Fatalf("SourceDirs = %v, %v; EnsureSources = %v, %v", dirs, err, ensured, eerr)
				}
				return
			}
			if !errors.Is(err, tt.is) || !errors.Is(eerr, tt.is) {
				t.Fatalf("errors %v and %v, want %v", err, eerr, tt.is)
			}
		})
	}
}
