// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	goldenID  = "golden"
	extName   = "ext"
	lead      = "lead"
	tester    = "tester"
	dirPerm   = 0o750
	filePerm  = 0o600
	execPerm  = 0o750
	maxBuild  = 200 * time.Millisecond
	rootMark  = "$ROOT"
	cacheMark = "$CACHE"
	fiveTeam  = "five"
	pluginRun = "plugins/review/scripts/run.sh"
	leadPatch = "personas/lead.yaml"
	emptyJSON = "{}\n"
	capC1     = "capabilities/c1.yaml"
)

// fixedNow is the clock of the golden tests.
func fixedNow() time.Time {
	return time.Date(2026, time.December, 9, 15, 30, 0, 0, time.FixedZone("x", 3600))
}

// newProject writes project.yaml with the libraries libs and the files
// (path below .agent-team to content) into a new project at root.
func newProject(tb testing.TB, root string, libs []project.LibSpec, files map[string]string) *project.Project {
	tb.Helper()
	var b strings.Builder
	fmt.Fprint(&b, "libraries:")
	if len(libs) == 0 {
		fmt.Fprint(&b, " []")
	}
	fmt.Fprint(&b, "\n")
	for _, l := range libs {
		fmt.Fprintf(&b, "  - {name: %s, git: %q, ref: %s}\n", l.Name, l.Git, l.Ref)
	}
	writeFile(tb, filepath.Join(root, project.DirName, "project.yaml"), b.String())
	for name, content := range files {
		writeFile(tb, filepath.Join(root, project.DirName, name), content)
	}
	p, err := project.Find(root)
	if err != nil {
		tb.Fatal(err)
	}
	return p
}

// open locks p and opens its environment with the cache cache.
func open(tb testing.TB, p *project.Project, cache string) *resolve.Env {
	tb.Helper()
	ctx := context.Background()
	res, err := locking.Lock(ctx, p, nil, locking.Options{Fetcher: sources.Fetcher{CacheDir: cache}})
	if err != nil {
		tb.Fatal(err)
	}
	env, err := resolve.Open(ctx, p, res.Lock, locking.Options{Fetcher: sources.Fetcher{CacheDir: cache}})
	if err != nil {
		tb.Fatal(err)
	}
	return env
}

func writeFile(tb testing.TB, path, content string) {
	tb.Helper()
	err := os.MkdirAll(filepath.Dir(path), dirPerm)
	if err == nil {
		err = os.WriteFile(path, []byte(content), filePerm)
	}
	if err != nil {
		tb.Fatal(err)
	}
}

// build runs Build and fails t on an error.
func build(tb testing.TB, env *resolve.Env, o session.Options) string {
	tb.Helper()
	dir, err := session.Build(context.Background(), env, o)
	if err != nil {
		tb.Fatal(err)
	}
	return dir
}

// sessionsDir returns the sessions folder of p.
func sessionsDir(p *project.Project) string {
	return filepath.Join(p.Dir, "sessions")
}

func TestGoldenCoreOnly(t *testing.T) {
	t.Parallel()
	root, cache := t.TempDir(), t.TempDir()
	p := newProject(t, root, nil, nil)
	env := open(t, p, cache)
	dir := build(t, env, session.Options{ID: goldenID, Now: fixedNow})
	if want := filepath.Join(sessionsDir(p), goldenID); dir != want {
		t.Fatalf("dir = %s, want %s", dir, want)
	}
	checkState(t, dir)
	replace := map[string]string{root: rootMark, cache: cacheMark}
	plugins := pluginDirs(t, env, dir, "")
	checkOutputs(t, dir, plugins, replace)
	checkPluginHashes(t, dir, plugins)
	listPlugins(t, dir, plugins)
	testutil.AssertGoldenTree(t, filepath.Join("testdata", "golden", "core-only"), dir, replace)
}

// TestGoldenSources builds the default team of the fixture core of
// [testutil.SourceCore]: a plugin from a git source, an MCP server from a
// release source, and a source that no member uses.
func TestGoldenSources(t *testing.T) {
	t.Parallel()
	root, cache := t.TempDir(), t.TempDir()
	p := newProject(t, root, nil, nil)
	core := testutil.SourceCore(t, nil)
	o := locking.Options{Core: core, Fetcher: sources.Fetcher{CacheDir: cache, Platform: "linux/amd64"}}
	res, err := locking.Lock(t.Context(), p, nil, o)
	if err != nil {
		t.Fatal(err)
	}
	// Build prepares the sources again in an empty cache.
	err = os.RemoveAll(cache)
	if err != nil {
		t.Fatal(err)
	}
	env, err := resolve.Open(t.Context(), p, res.Lock, o)
	if err != nil {
		t.Fatal(err)
	}
	dir := build(t, env, session.Options{ID: goldenID, Now: fixedNow})
	// The core declares the URLs of the test repository and server, so its
	// hash changes from run to run.
	replace := map[string]string{root: rootMark, cache: cacheMark, res.Lock.Core.ContentHash: "sha256:<core>"}
	plugins := pluginDirs(t, env, dir, "")
	if want := []string{"machines/local/plugins/source/tool"}; !slices.Equal(plugins, want) {
		t.Fatalf("plugins = %v, want %v", plugins, want)
	}
	checkOutputs(t, dir, plugins, replace)
	checkPluginHashes(t, dir, plugins)
	listPlugins(t, dir, plugins)
	testutil.AssertGoldenTree(t, filepath.Join("testdata", "golden", "sources"), dir, replace)
}

// manifestToolSource is the part of a manifest.json source that the tests
// read.
type manifestToolSource struct {
	Name        string `json:"name"`
	AssetSHA256 string `json:"asset_sha256"`
}

// TestManifestPlatformDefault checks that an environment without a platform
// records the checksum of the archive of the running platform.
func TestManifestPlatformDefault(t *testing.T) {
	t.Parallel()
	root, cache := t.TempDir(), t.TempDir()
	p := newProject(t, root, nil, nil)
	o := locking.Options{Core: testutil.SourceCore(t, nil), Fetcher: sources.Fetcher{CacheDir: cache}}
	res, err := locking.Lock(t.Context(), p, nil, o)
	if err != nil {
		t.Fatal(err)
	}
	env, err := resolve.Open(t.Context(), p, res.Lock, o)
	if err != nil {
		t.Fatal(err)
	}
	env.Platform = ""
	dir := build(t, env, session.Options{ID: goldenID, Now: fixedNow})
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Sources []manifestToolSource `json:"sources"`
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		t.Fatal(err)
	}
	rel, _ := res.Lock.Source("rel")
	want := rel.Assets[runtime.GOOS+"/"+runtime.GOARCH]
	if len(m.Sources) != 2 || m.Sources[0].Name != "rel" || want == "" || m.Sources[0].AssetSHA256 != want {
		t.Fatalf("sources = %+v, want rel with asset_sha256 %s", m.Sources, want)
	}
}

// checkState checks that the herdr state folder exists and is empty.
func checkState(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, "herdr", "state"))
	if err != nil || len(entries) != 0 {
		t.Errorf("herdr/state: %v, %d entries; want an empty folder", err, len(entries))
	}
}

func TestGoldenLayered(t *testing.T) {
	t.Parallel()
	url, commit := testutil.GitRepo(t, filepath.Join("testdata", extName))
	root, cache := t.TempDir(), t.TempDir()
	p := newProject(t, root, []project.LibSpec{{Name: extName, Git: url, Ref: "main"}}, map[string]string{
		leadPatch:            "patches: core:personas/lead\nenv: {GREETING: \"it's here\"}\nbudget_usd: 3\n",
		"teams/default.yaml": "patches: core:teams/default\nmembers:\n  tester: {persona: \"ext:personas/tester\"}\n",
	})
	writeFile(t, filepath.Join(root, "extra.md"), "Focus on {{session.dir}}.\n")
	writeFile(t, filepath.Join(root, "session.yaml"),
		"members:\n  reviewer: null\n  lead:\n    with:\n      prompt:\n        - include: ./extra.md\n")
	env := open(t, p, cache)

	libDir, err := gitcache.Path(cache, url, commit)
	if err != nil {
		t.Fatal(err)
	}
	// The modes of a git checkout follow the umask; fix them, since the
	// plugin listing in the golden tree records them.
	err = os.Chmod(filepath.Join(libDir, filepath.FromSlash(pluginRun)), execPerm)
	if err == nil {
		err = os.Chmod(filepath.Join(libDir, "plugins", "review", "plugin.json"), filePerm)
	}
	if err != nil {
		t.Fatal(err)
	}
	key, err := gitcache.Key(url)
	if err != nil {
		t.Fatal(err)
	}

	dir := build(t, env, session.Options{
		ID: goldenID, Now: fixedNow, SessionFile: filepath.Join(root, "session.yaml"),
	})
	info, err := os.Stat(filepath.Join(dir, "machines", "local", "plugins", extName, "review", "scripts", "run.sh"))
	if err != nil || info.Mode().Perm() != execPerm {
		t.Errorf("copied plugin file: %v, %v; want mode %v", info, err, fs.FileMode(execPerm))
	}
	replace := map[string]string{
		root:                               rootMark,
		cache:                              cacheMark,
		strings.TrimPrefix(url, "file://"): "$GIT",
		key:                                "$KEY",
	}
	plugins := pluginDirs(t, env, dir, filepath.Join(root, "session.yaml"))
	checkOutputs(t, dir, plugins, replace)
	checkPluginHashes(t, dir, plugins)
	checkEffective(t, dir)
	listPlugins(t, dir, plugins)
	testutil.AssertGoldenTree(t, filepath.Join("testdata", "golden", "layered"), dir, replace)
}

// effectiveMember is the part of a manifest member that checkEffective reads.
type effectiveMember struct {
	Effective effectiveRecord `json:"effective"`
}

// effectiveRecord is the effective configuration of a manifest member.
type effectiveRecord struct {
	Capabilities []string                   `json:"capabilities"`
	Tools        effectiveTools             `json:"tools"`
	Env          map[string]string          `json:"env"`
	MCPServers   map[string]json.RawMessage `json:"mcp_servers"`
}

// effectiveTools holds the allow rules of an effective configuration.
type effectiveTools struct {
	Allow []string `json:"allow"`
}

// checkEffective checks that manifest.json in dir records the effective
// configuration of the member tester: its capabilities with the core tools
// last, its tool rules as passed to Claude, its launch env and the
// MCP servers of its capabilities.
func checkEffective(t *testing.T, dir string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Members map[string]effectiveMember `json:"members"`
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		t.Fatal(err)
	}
	eff := m.Members[tester].Effective
	want := []string{"review", "core:plain-english", "core:tokeneconomizer", "core:codegraph"}
	if !slices.Equal(eff.Capabilities, want) {
		t.Errorf("effective capabilities = %v, want %v", eff.Capabilities, want)
	}
	want = []string{"Glob", "Grep", "Read", "mcp__codegraph__codegraph_explore", "mcp__graph__explore"}
	if !slices.Equal(eff.Tools.Allow, want) {
		t.Errorf("effective allow = %v, want %v", eff.Tools.Allow, want)
	}
	if eff.Env["REVIEW_HOME"] != filepath.Join(dir, "review") || eff.Env["DISABLE_AUTOUPDATER"] != "1" {
		t.Errorf("effective env = %v", eff.Env)
	}
	_, graph := eff.MCPServers["graph"]
	if _, core := eff.MCPServers["codegraph"]; !graph || !core || len(eff.MCPServers) != 2 {
		t.Errorf("effective mcp_servers = %v", eff.MCPServers)
	}
}

// checkOutputs checks that each output hash in manifest.json in dir is the
// hash of its file, and that the outputs are exactly the files of the
// session except manifest.json, herdr/config/herdr-core/config.toml,
// herdr/members.json and the files in the plugin folders plugins. The hash
// of a file that holds a key of replace changes from run to run;
// checkOutputs adds it to replace, so that the golden comparison masks it.
func checkOutputs(t *testing.T, dir string, plugins []string, replace map[string]string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Members map[string]struct {
			Outputs map[string]string `json:"outputs"`
		} `json:"members"`
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		t.Fatal(err)
	}
	listed := []string{"herdr/config/herdr-core/config.toml", "herdr/members.json", "manifest.json"}
	for _, mm := range m.Members {
		for rel, hash := range mm.Outputs {
			listed = append(listed, rel)
			content, rerr := os.ReadFile(filepath.Clean(filepath.Join(dir, filepath.FromSlash(rel))))
			if rerr != nil {
				t.Fatal(rerr)
			}
			sum := sha256.Sum256(content)
			if want := "sha256:" + hex.EncodeToString(sum[:]); hash != want {
				t.Errorf("output %s: hash %s, want %s", rel, hash, want)
			}
			for k := range replace {
				if strings.Contains(string(content), k) {
					replace[hash] = "sha256:<varies>"
				}
			}
		}
	}
	files := slices.DeleteFunc(sessionFiles(t, dir), func(f string) bool { return inPlugins(f, plugins) })
	slices.Sort(listed)
	slices.Sort(files)
	if !slices.Equal(listed, files) {
		t.Errorf("manifest outputs and the fixed files\n%v\ndiffer from the session files\n%v", listed, files)
	}
}

// checkPluginHashes checks that manifest.json in dir records one hash for
// each plugin folder of plugins, and no other: the SHA-256 of its
// pluginListing.
func checkPluginHashes(t *testing.T, dir string, plugins []string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Plugins map[string]string `json:"plugins"`
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(m.Plugins)); len(plugins) == 0 || !slices.Equal(got, plugins) {
		t.Fatalf("manifest plugins %v, want %v", got, plugins)
	}
	for _, rel := range plugins {
		listing, err := pluginListing(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(listing))
		if want := "sha256:" + hex.EncodeToString(sum[:]); m.Plugins[rel] != want {
			t.Errorf("plugin %s: hash %s, want %s", rel, m.Plugins[rel], want)
		}
	}
}

// inPlugins reports whether the slash path rel is in one of the folders
// dirs.
func inPlugins(rel string, dirs []string) bool {
	for _, d := range dirs {
		if strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}

func TestInPlugins(t *testing.T) {
	t.Parallel()
	dirs := []string{"machines/local/plugins/ext/review"}
	tests := []struct {
		rel  string
		want bool
	}{
		{"machines/local/plugins/ext/review/plugin.json", true},
		{"machines/local/plugins/ext/review/scripts/run.sh", true},
		{"machines/local/plugins/ext/reviewer/plugin.json", false},
		{"machines/local/plugins/ext/review", false},
		{"machines/local/lead/launch", false},
	}
	for _, tt := range tests {
		t.Run(tt.rel, func(t *testing.T) {
			t.Parallel()
			if got := inPlugins(tt.rel, dirs); got != tt.want {
				t.Errorf("inPlugins(%q) = %v, want %v", tt.rel, got, tt.want)
			}
		})
	}
	if inPlugins("machines/local/plugins/ext/review/plugin.json", nil) {
		t.Error("a file counts as a plugin file with no plugin folder")
	}
}

// pluginDirs returns the plugin folders of the session in dir, relative to
// dir in slash form, sorted, as claude.Map gives them for each member of the
// default team of env with the session file sessionFile.
func pluginDirs(t *testing.T, env *resolve.Env, dir, sessionFile string) []string {
	t.Helper()
	team, err := env.Team("", sessionFile, resolve.Vars{SessionID: goldenID, SessionDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range team.Members {
		o, err := claude.Map(m, "")
		if err != nil {
			t.Fatal(err)
		}
		for rel := range o.Plugins {
			out = append(out, "machines/"+team.Machine+"/"+rel)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// listPlugins replaces each plugin folder of plugins in the session in dir
// with the file <folder>.listing that holds its pluginListing, so that a
// golden tree holds one listing for each plugin folder and not its files.
func listPlugins(t *testing.T, dir string, plugins []string) {
	t.Helper()
	for _, rel := range plugins {
		folder := filepath.Join(dir, filepath.FromSlash(rel))
		listing, err := pluginListing(folder)
		if err == nil {
			err = os.RemoveAll(folder)
		}
		if err == nil {
			err = os.WriteFile(folder+".listing", []byte(listing), filePerm)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// pluginListing returns one line for each file below dir, sorted by path:
// the slash path relative to dir, the mode in octal and the SHA-256 of the
// content in hex.
func pluginListing(dir string) (string, error) {
	fsys := os.DirFS(dir)
	var lines []string
	err := fs.WalkDir(fsys, ".", func(rel string, d fs.DirEntry, werr error) error {
		if werr != nil || d.IsDir() {
			return werr
		}
		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("listing: %w", err)
		}
		data, err := fs.ReadFile(fsys, rel)
		if err != nil {
			return fmt.Errorf("listing: %w", err)
		}
		lines = append(lines, fmt.Sprintf("%s %04o %x\n", rel, info.Mode().Perm(), sha256.Sum256(data)))
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("listing %s: %w", dir, err)
	}
	slices.Sort(lines)
	return strings.Join(lines, ""), nil
}

func TestPluginListingChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "plugin.json"), emptyJSON)
	writeFile(t, filepath.Join(dir, "scripts", "run.sh"), "#!/bin/sh\n")
	first, err := pluginListing(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(first, "\n"); n != 2 || !strings.Contains(first, "\nscripts/run.sh 0600 ") {
		t.Fatalf("listing has %d lines, want 2:\n%s", n, first)
	}
	writeFile(t, filepath.Join(dir, "scripts", "run.sh"), "#!/bin/sx\n")
	byte1, err := pluginListing(dir)
	if err != nil || byte1 == first {
		t.Fatalf("listing did not change with one byte of a file: %v\n%s", err, byte1)
	}
	err = os.Chmod(filepath.Join(dir, "scripts", "run.sh"), execPerm)
	if err != nil {
		t.Fatal(err)
	}
	mode, err := pluginListing(dir)
	if err != nil || mode == byte1 {
		t.Fatalf("listing did not change with the mode of a file: %v\n%s", err, mode)
	}
}

func TestPluginFolderPerMachine(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, map[string]string{
		"personas/base.yaml":   "patches: core:personas/base\ncapabilities: [c1]\n",
		capC1:                  "claude: {plugins: [plugins/one/p]}\n",
		"plugins/one/p/a.json": emptyJSON,
	})
	dir := build(t, open(t, p, t.TempDir()), session.Options{ID: "pm"})
	shared := filepath.Join(dir, "machines", "local", "plugins", "project", "one", "p")
	_, err := os.Stat(filepath.Join(shared, "a.json"))
	if err != nil {
		t.Fatalf("shared plugin folder: %v", err)
	}
	checkPluginHashes(t, dir, []string{
		"machines/local/plugins/core/plain-english",
		"machines/local/plugins/core/tokeneconomizer",
		"machines/local/plugins/project/one/p",
	})
	for _, m := range []string{lead, "reviewer"} {
		_, err = os.Stat(filepath.Join(dir, "machines", "local", m, "claude", "plugins"))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("member %s has its own plugin folder: %v", m, err)
		}
		launch, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "machines", "local", m, "launch")))
		if err != nil {
			t.Fatal(err)
		}
		want := herdr.ShellQuote("--plugin-dir") + " " + herdr.ShellQuote(shared)
		if !strings.Contains(string(launch), want) {
			t.Errorf("launch of %s lacks %s:\n%s", m, want, launch)
		}
	}
}

// sessionFiles returns the path of each file below dir, relative to dir,
// in slash form.
func sessionFiles(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil || d.IsDir() {
			return werr
		}
		rel, rerr := filepath.Rel(dir, path)
		if rerr != nil {
			return fmt.Errorf("rel: %w", rerr)
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// stub writes a claude stub into a new folder and returns the folder. The
// stub prints each argument on its own line, then the values of
// XDG_CONFIG_HOME, XDG_STATE_HOME, DISABLE_AUTOUPDATER and GREETING.
func stub(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\"\n" +
		"printf 'XDG_CONFIG_HOME=%s\\n' \"${XDG_CONFIG_HOME-unset}\"\n" +
		"printf 'XDG_STATE_HOME=%s\\n' \"${XDG_STATE_HOME-unset}\"\n" +
		"printf 'DISABLE_AUTOUPDATER=%s\\n' \"$DISABLE_AUTOUPDATER\"\n" +
		"printf 'GREETING=%s\\n' \"${GREETING-unset}\"\n"
	err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), execPerm)
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

// runLaunch checks the launch script of member lead of the session in dir
// with sh -n, runs it with the claude stub and the XDG variables set, and
// checks that the stub sees the args of the member and the environment
// want.
func runLaunch(t *testing.T, env *resolve.Env, dir, sessionID, greeting string) {
	t.Helper()
	team, err := env.Team("", "", resolve.Vars{SessionID: sessionID, SessionDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	memberDir := filepath.Join(dir, "machines", "local", lead)
	idx := slices.IndexFunc(team.Members, func(m *resolve.Member) bool { return m.Name == lead })
	out, err := claude.Map(team.Members[idx], memberDir)
	if err != nil {
		t.Fatal(err)
	}
	launch := filepath.Join(memberDir, "launch")
	info, err := os.Stat(launch)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("launch: %v, %v; want mode 0755", info, err)
	}
	check := exec.CommandContext(t.Context(), "sh", "-n", launch) //nolint:gosec // generated test script
	syntax, err := check.CombinedOutput()
	if err != nil {
		t.Fatalf("sh -n launch: %v\n%s", err, syntax)
	}
	cmd := exec.CommandContext(t.Context(), launch) //nolint:gosec // generated test script
	cmd.Env = []string{
		"PATH=" + stub(t) + ":/usr/bin:/bin",
		"XDG_CONFIG_HOME=/tmp/config", "XDG_STATE_HOME=/tmp/state",
	}
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("launch: %v", err)
	}
	want := slices.Concat(out.Args, []string{
		"XDG_CONFIG_HOME=unset", "XDG_STATE_HOME=unset", "DISABLE_AUTOUPDATER=1", "GREETING=" + greeting,
	})
	if g := strings.Split(strings.TrimSuffix(string(got), "\n"), "\n"); !slices.Equal(g, want) {
		t.Errorf("stub saw\n%q\nwant\n%q", g, want)
	}
}

func TestLaunchScriptRuns(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	env := open(t, p, t.TempDir())
	dir := build(t, env, session.Options{ID: "run"})
	runLaunch(t, env, dir, "run", "unset")
}

func TestPathWithSpacesAndQuotes(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "my repo", "it's")
	greeting := "it's \"$HOME\" `x` \\ here"
	p := newProject(t, root, nil, map[string]string{
		leadPatch: "patches: core:personas/lead\nenv: {GREETING: '" +
			strings.ReplaceAll(greeting, "'", "''") + "'}\n",
	})
	env := open(t, p, t.TempDir())
	dir := build(t, env, session.Options{ID: "quotes"})
	runLaunch(t, env, dir, "quotes", greeting)
}

func TestExistingSessionRejected(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	env := open(t, p, t.TempDir())
	dir := build(t, env, session.Options{ID: "s1", Now: fixedNow})
	before, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil {
		t.Fatal(err)
	}
	_, err = session.Build(context.Background(), env, session.Options{ID: "s1"})
	var ee *session.ExistsError
	if !errors.Is(err, session.ErrExists) || !errors.As(err, &ee) || ee.ID != "s1" ||
		err.Error() != "session s1 already exists" {
		t.Fatalf("err = %v, want session s1 already exists", err)
	}
	after, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil || !bytes.Equal(after, before) {
		t.Errorf("the existing session changed: %v", err)
	}
	checkOnly(t, p, "s1")
}

// checkOnly checks that the sessions folder of p holds exactly the entries
// names.
func checkOnly(t *testing.T, p *project.Project, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(sessionsDir(p))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	got := make([]string, 0, len(entries))
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, append([]string{}, names...)) {
		t.Errorf("sessions = %v, want %v", got, names)
	}
}

func TestInvalidID(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	env := open(t, p, t.TempDir())
	for _, id := range []string{"Bad", "-x", "a_b", "../x", "a.b", "a b", strings.Repeat("a", 64)} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			_, err := session.Build(context.Background(), env, session.Options{ID: id})
			var ie *session.InvalidIDError
			if !errors.Is(err, session.ErrInvalidID) || !errors.As(err, &ie) || ie.ID != id ||
				err.Error() != "invalid session id "+id {
				t.Fatalf("err = %v, want invalid session id %s", err, id)
			}
		})
	}
	t.Cleanup(func() { checkOnly(t, p) })
}

func TestValidID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		id   string
		want bool
	}{
		{"a", true},
		{"0", true},
		{"default-20261209-153000-0a1b", true},
		{strings.Repeat("a", 63), true},
		{strings.Repeat("a", 64), false},
		{"", false},
		{"-a", false},
		{"A", false},
		{"a_b", false},
		{"a/b", false},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			t.Parallel()
			if got := session.ValidID(tt.id); got != tt.want {
				t.Errorf("ValidID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

// failCase is a build that fails.
type failCase struct {
	name   string
	files  map[string]string
	setup  func(t *testing.T, dir string)
	opts   session.Options // ID "f" when ID and Team are empty
	cancel bool            // cancel the context before the build
	is     error           // the error matches is, when set
	want   string
}

// pluginFiles returns project files that give member lead the capability
// c1 with the plugin folder plugins/one/p, and extra files.
func pluginFiles(extra map[string]string) map[string]string {
	files := map[string]string{
		leadPatch:              "patches: core:personas/lead\ncapabilities: [c1]\n",
		capC1:                  "claude: {plugins: [plugins/one/p]}\n",
		"plugins/one/p/a.json": emptyJSON,
	}
	maps.Copy(files, extra)
	return files
}

// inPlugin returns a setup that calls f with the path of name in the plugin
// folder plugins/one/p.
func inPlugin(name string, f func(path string) error) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) {
		t.Helper()
		err := f(filepath.Join(dir, "plugins", "one", "p", name))
		if err != nil {
			t.Fatal(err)
		}
	}
}

// twoMembers returns project files that give member lead the capability
// c1 and member reviewer c2, with the given plugin folders and files.
func twoMembers(c1Plugin, c2Plugin string, files map[string]string) map[string]string {
	out := map[string]string{
		leadPatch:                "patches: core:personas/lead\ncapabilities: [c1]\n",
		"personas/reviewer.yaml": "patches: core:personas/reviewer\ncapabilities: [c2]\n",
		capC1:                    "claude: {plugins: [" + c1Plugin + "]}\n",
		"capabilities/c2.yaml":   "claude: {plugins: [" + c2Plugin + "]}\n",
	}
	maps.Copy(out, files)
	return out
}

// copyClashCases are builds whose plugin copies on one machine clash.
func copyClashCases() []failCase {
	return []failCase{
		{
			name: "two plugin folders with one copy path on a machine",
			files: twoMembers("p", "plugins/p",
				map[string]string{"p/a.json": emptyJSON, "plugins/p/a.json": emptyJSON}),
			is:   claude.ErrPluginCollision,
			want: " both named machines/local/plugins/project/p",
		},
		{
			name: "a plugin copy inside the copy of another source folder",
			files: twoMembers("a", "plugins/a/b",
				map[string]string{"a/own.json": emptyJSON, "plugins/a/b/other.json": emptyJSON}),
			is:   claude.ErrPluginCollision,
			want: " both named machines/local/plugins/project/a/b",
		},
		{
			name: "a plugin copy around the copy of another source folder",
			files: twoMembers("plugins/a/b", "a",
				map[string]string{"a/own.json": emptyJSON, "plugins/a/b/other.json": emptyJSON}),
			is:   claude.ErrPluginCollision,
			want: " both named machines/local/plugins/project/a/b",
		},
	}
}

func failCases() []failCase {
	return append(copyClashCases(), []failCase{
		{name: "unknown team with the default ID", opts: session.Options{Team: "none"}, want: "none"},
		{name: "canceled", cancel: true, is: context.Canceled, want: "build: context canceled"},
		{
			name:  "unreadable plugin file",
			files: pluginFiles(nil),
			setup: inPlugin("a.json", func(path string) error { return os.Chmod(path, 0) }),
			is:    fs.ErrPermission,
			want:  "member lead: plugin p: plugin file: open ",
		},
		{
			name: "missing fragment",
			files: map[string]string{
				leadPatch: "patches: core:personas/lead\nprompt:\n  - include: fragments/none.md\n",
			},
			want: "none.md",
		},
		{
			name: "plugin collision",
			files: pluginFiles(map[string]string{
				leadPatch:              "patches: core:personas/lead\ncapabilities: [c1, c2]\n",
				"capabilities/c2.yaml": "claude: {plugins: [plugins/two/p]}\n",
				"plugins/two/p/a.json": emptyJSON,
			}),
			want: "both named p",
		},
		{
			name: "team herdr value out of range",
			files: map[string]string{
				"teams/default.yaml": "patches: core:teams/default\nherdr: {draft_wait: 10000000000.0}\n",
			},
			is:   herdr.ErrBadValue,
			want: "team herdr draft_wait must be ",
		},
		{
			name:  "herdr ready on two lines",
			files: map[string]string{leadPatch: "patches: core:personas/lead\nherdr: {ready: \"a\\nb\"}\n"},
			is:    herdr.ErrBadValue,
			want:  "member lead: persona herdr.ready must be ",
		},
		{
			name:  "env key not a shell name",
			files: map[string]string{leadPatch: "patches: core:personas/lead\nenv: {\"BAD KEY\": x}\n"},
			want:  "project:personas/lead.yaml: /env: additional properties 'BAD KEY' not allowed",
		},
		{
			name:  "unreadable plugin folder",
			files: pluginFiles(nil),
			setup: inPlugin("sub", func(path string) error { return os.Mkdir(path, 0) }),
			is:    fs.ErrPermission,
			want:  "member lead: plugin p: plugin folder ",
		},
		{
			name:  "symlink in plugin",
			files: pluginFiles(nil),
			setup: inPlugin("link", func(path string) error { return os.Symlink("a.json", path) }),
			is:    session.ErrPluginFile,
			want:  "/plugins/one/p/link is not a regular file or a folder",
		},
	}...)
}

func TestFailedBuildLeavesNothing(t *testing.T) {
	t.Parallel()
	for _, tt := range failCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newProject(t, t.TempDir(), nil, tt.files)
			if tt.setup != nil {
				tt.setup(t, p.Dir)
			}
			env := open(t, p, t.TempDir())
			ctx, cancel := context.WithCancel(t.Context())
			if tt.cancel {
				cancel()
			}
			defer cancel()
			if tt.opts.ID == "" && tt.opts.Team == "" {
				tt.opts.ID = "f"
			}
			_, err := session.Build(ctx, env, tt.opts)
			if err == nil || !strings.Contains(err.Error(), tt.want) || tt.is != nil && !errors.Is(err, tt.is) {
				t.Fatalf("err = %v, want %q matching %v", err, tt.want, tt.is)
			}
			checkOnly(t, p)
		})
	}
}

func TestSessionsFolderErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, p *project.Project)
		is    error
		want  string
	}{
		{
			name:  "sessions is a file",
			setup: func(t *testing.T, p *project.Project) { t.Helper(); writeFile(t, sessionsDir(p), "x\n") },
			is:    syscall.ENOTDIR,
			want:  "session f: ",
		},
		{
			name:  "project folder read-only",
			setup: func(t *testing.T, p *project.Project) { t.Helper(); chmod(t, p.Dir, 0o500) },
			is:    fs.ErrPermission,
			want:  "sessions folder: ",
		},
		{
			name: "sessions folder read-only",
			setup: func(t *testing.T, p *project.Project) {
				t.Helper()
				chmod(t, sessionsDir(p), 0o500)
			},
			is:   fs.ErrPermission,
			want: "session folder: ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newProject(t, t.TempDir(), nil, nil)
			env := open(t, p, t.TempDir())
			tt.setup(t, p)
			_, err := session.Build(context.Background(), env, session.Options{ID: "f"})
			if !errors.Is(err, tt.is) || !strings.HasPrefix(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q matching %v", err, tt.want, tt.is)
			}
		})
	}
}

// chmod makes the folder dir with mode perm, and restores its mode at the
// end of the test, so that the cleanup can remove it.
func chmod(t *testing.T, dir string, perm fs.FileMode) {
	t.Helper()
	err := os.MkdirAll(dir, dirPerm)
	if err == nil {
		err = os.Chmod(dir, perm)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cerr := os.Chmod(dir, dirPerm)
		if cerr != nil {
			t.Error(cerr)
		}
	})
}

func TestNilEnv(t *testing.T) {
	t.Parallel()
	for name, env := range map[string]*resolve.Env{"nil": nil, "zero": {}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := session.Build(context.Background(), env, session.Options{})
			if !errors.Is(err, resolve.ErrNilArgument) {
				t.Errorf("err = %v, want ErrNilArgument", err)
			}
		})
	}
}

func TestNewIDValid(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.December, 9, 16, 30, 5, 0, time.FixedZone("x", 3600))
	tests := []struct{ team, prefix string }{
		{"default", "default-20261209-153005-"},
		{"my_team", "my-team-20261209-153005-"},
		{strings.Repeat("t", 32), strings.Repeat("t", 32) + "-20261209-153005-"},
	}
	suffix := regexp.MustCompile(`^[0-9a-f]{4}$`)
	for _, tt := range tests {
		t.Run(tt.team, func(t *testing.T) {
			t.Parallel()
			id := session.NewID(tt.team, now)
			if !session.ValidID(id) || !strings.HasPrefix(id, tt.prefix) ||
				!suffix.MatchString(strings.TrimPrefix(id, tt.prefix)) {
				t.Errorf("NewID(%q) = %q, want a valid %s<4 hex>", tt.team, id, tt.prefix)
			}
		})
	}
}

func TestBuildDefaultID(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	dir := build(t, open(t, p, t.TempDir()), session.Options{Now: fixedNow})
	id := filepath.Base(dir)
	if !strings.HasPrefix(id, "default-20261209-143000-") || !session.ValidID(id) {
		t.Fatalf("id = %s, want default-20261209-143000-<4 hex>", id)
	}
	m, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if err != nil || !strings.Contains(string(m), `"session_id": "`+id+`"`) {
		t.Errorf("manifest does not name session %s: %v", id, err)
	}
}

// fiveMembers returns an environment with the five-member team "five" and a
// warm cache.
func fiveMembers(tb testing.TB) *resolve.Env {
	tb.Helper()
	var team strings.Builder
	fmt.Fprint(&team, "name: five\nmembers:\n")
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		fmt.Fprintf(&team, "  %s: {persona: core:personas/lead}\n", n)
	}
	p := newProject(tb, tb.TempDir(), nil, map[string]string{"teams/five.yaml": team.String()})
	return open(tb, p, tb.TempDir())
}

func BenchmarkBuildFiveMembers(b *testing.B) {
	env := fiveMembers(b)
	i := 0
	for b.Loop() {
		i++
		_, err := session.Build(context.Background(), env, session.Options{Team: fiveTeam, ID: fmt.Sprintf("b-%d", i)})
		if err != nil {
			b.Fatal(err)
		}
	}
}

//nolint:paralleltest // timing test: parallel siblings (python subprocesses, builds) distort the measurement
func TestBuildUnder200ms(t *testing.T) {
	if testing.Short() {
		t.Skip("timing test; skipped with -short")
	}
	env := fiveMembers(t)
	best := time.Duration(1<<63 - 1)
	for i := range 3 {
		start := time.Now()
		build(t, env, session.Options{Team: fiveTeam, ID: fmt.Sprintf("t-%d", i)})
		best = min(best, time.Since(start))
	}
	t.Logf("best build of five members: %v", best)
	if best >= maxBuild {
		t.Errorf("best build of five members took %v, want under %v", best, maxBuild)
	}
}

func TestModelRequiredAfterMerge(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, patch, want string
	}{
		{"model removed", "model: null\n", "missing property 'model'"},
		{"effort removed", "model: {effort: null}\n", "missing property 'effort'"},
		{"name removed", "model: {name: null}\n", "missing property 'name'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newProject(t, t.TempDir(), nil, map[string]string{
				"personas/base.yaml": "patches: core:personas/base\n" + tt.patch,
			})
			env := open(t, p, t.TempDir())
			_, err := session.Build(context.Background(), env, session.Options{ID: "nomodel", Now: fixedNow})
			if err == nil {
				t.Fatal("build without a model succeeded")
			}
			if !strings.Contains(err.Error(), "core:personas/") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want the persona and %q", err, tt.want)
			}
			checkOnly(t, p)
		})
	}
}

// corePlugin returns the folder of the core plugin name in the session in
// dir.
func corePlugin(dir, name string) string {
	return filepath.Join(dir, "machines", "local", "plugins", "core", name)
}

func TestCorePluginModes(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	dir := build(t, open(t, p, t.TempDir()), session.Options{ID: "modes"})
	// The files that are 100755 upstream are 0755; the others keep 0644.
	want := map[string]fs.FileMode{
		"tokeneconomizer/scripts/te":                         0o755,
		"tokeneconomizer/scripts/te-hook":                    0o755,
		"plain-english/scripts/build-plugin-archive.sh":      0o755,
		"plain-english/scripts/check-output-style.sh":        0o755,
		"plain-english/scripts/check-plugin-bundle.sh":       0o755,
		"plain-english/scripts/sync-plugin-skill.sh":         0o755,
		"tokeneconomizer/hooks/hooks.json":                   0o644,
		"tokeneconomizer/lib/tokeneconomizer/plugin/hook.py": 0o644,
		"plain-english/.claude-plugin/plugin.json":           0o644,
	}
	for rel, mode := range want {
		t.Run(rel, func(t *testing.T) {
			t.Parallel()
			info, err := os.Stat(corePlugin(dir, filepath.FromSlash(rel)))
			if err != nil || info.Mode().Perm() != mode {
				t.Errorf("%v, %v; want mode %v", info, err, mode)
			}
		})
	}
}

// leadEnv returns the launch env of member lead of the session in dir.
func leadEnv(t *testing.T, env *resolve.Env, dir, sessionID string) map[string]string {
	t.Helper()
	team, err := env.Team("", "", resolve.Vars{SessionID: sessionID, SessionDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	idx := slices.IndexFunc(team.Members, func(m *resolve.Member) bool { return m.Name == lead })
	out, err := claude.Map(team.Members[idx], filepath.Join(dir, "machines", "local", lead))
	if err != nil {
		t.Fatal(err)
	}
	return out.Env
}

// TestTokenEconomizerHookRuns runs the SessionStart hook of the session
// copy of TokenEconomizer with the env of member lead. A hook that cannot
// import its package also prints {} and exits 0, so the test checks the
// state files that only a working hook writes. TE_FOLD_SYNC and
// TE_JUDGE_SYNC make TokenEconomizer do its background work inline, so that
// no process outlives the hook.
func TestTokenEconomizerHookRuns(t *testing.T) {
	t.Parallel()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("TokenEconomizer needs python3: %v", err)
	}
	root := t.TempDir()
	env := open(t, newProject(t, root, nil, nil), t.TempDir())
	dir := build(t, env, session.Options{ID: "te"})
	memberEnv := leadEnv(t, env, dir, "te")
	teHome := memberEnv["TOKENECONOMIZER_HOME"]
	if want := filepath.Join(root, ".agent-team", "state", "default", "tokeneconomizer"); teHome != want {
		t.Fatalf("TOKENECONOMIZER_HOME = %q, want %q", teHome, want)
	}
	plugin := corePlugin(dir, "tokeneconomizer")
	before, err := pluginListing(plugin)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	hook := filepath.Join(plugin, "scripts", "te-hook")
	cmd := exec.CommandContext(t.Context(), hook) //nolint:gosec // G204: the plugin copy of the test session
	cmd.Dir = root
	cmd.Env = []string{
		"PATH=" + filepath.Dir(python) + ":/usr/bin:/bin", "HOME=" + home,
		"CLAUDE_PLUGIN_ROOT=" + plugin, "TE_FOLD_SYNC=1", "TE_JUDGE_SYNC=1",
	}
	for k, v := range memberEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Stdin = strings.NewReader(fmt.Sprintf(
		`{"hook_event_name":"SessionStart","session_id":"s1","source":"startup","cwd":%q}`, root))
	got, err := cmd.Output()
	if err != nil || !json.Valid(got) {
		t.Fatalf("te-hook: %v, output %q", err, got)
	}
	checkTEState(t, teHome)
	after, err := pluginListing(plugin)
	if err != nil || after != before {
		t.Errorf("the hook changed the plugin folder: %v\nbefore:\n%s\nafter:\n%s", err, before, after)
	}
	written, err := os.ReadDir(home)
	if err != nil || len(written) != 0 {
		t.Errorf("the hook wrote into HOME: %v, %v", written, err)
	}
}

// checkTEState checks that teHome holds the state of one repository and no
// errors.log.
func checkTEState(t *testing.T, teHome string) {
	t.Helper()
	state, err := filepath.Glob(filepath.Join(teHome, "repos", "*", "repo.json"))
	if err != nil || len(state) != 1 {
		t.Errorf("repo state files: %v, %v; want one repos/*/repo.json", state, err)
	}
	errLog, err := os.ReadFile(filepath.Clean(filepath.Join(teHome, "errors.log")))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("errors.log: %v\n%s", err, errLog)
	}
}

// runTE runs the te command of the TokenEconomizer copy plugin in the
// repository repo with the env memberEnv, the HOME home and the
// TE_TOOLPRUNE value toolprune, and returns its output and error.
func runTE(t *testing.T, plugin, repo, home string, memberEnv map[string]string, toolprune string,
	args ...string,
) ([]byte, error) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("TokenEconomizer needs python3: %v", err)
	}
	te := filepath.Join(plugin, "scripts", "te")
	//nolint:gosec // G204: the plugin copy of the test session
	cmd := exec.CommandContext(t.Context(), te, append([]string{"--host", "claude", "--cwd", repo}, args...)...)
	cmd.Dir = repo
	cmd.Env = []string{
		"PATH=" + filepath.Dir(python) + ":/usr/bin:/bin", "HOME=" + home,
		"TE_FOLD_SYNC=1", "TE_JUDGE_SYNC=1",
	}
	for k, v := range memberEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Env = append(cmd.Env, "TE_TOOLPRUNE="+toolprune)
	out, err := cmd.CombinedOutput()
	if err != nil && !errors.As(err, new(*exec.ExitError)) {
		t.Fatalf("te %v: %v", args, err)
	}
	if err != nil {
		return out, fmt.Errorf("te %v: %w", args, err)
	}
	return out, nil
}

// TestTokenEconomizerToolpruneOff checks that with TE_TOOLPRUNE "off", as
// the member env sets it, te toolprune apply and restore exit non-zero and
// leave the repository's .claude/settings.local.json as it was. The restore
// case first lets te write a deny rule with TE_TOOLPRUNE "auto".
func TestTokenEconomizerToolpruneOff(t *testing.T) {
	t.Parallel()
	tests := []struct {
		action string
		seed   []string
	}{{"apply", nil}, {"restore", []string{"toolprune", "apply", "Read"}}}
	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			t.Parallel()
			checkToolpruneOff(t, tt.action, tt.seed)
		})
	}
}

// checkToolpruneOff runs te toolprune action with the member env in a new
// git repository. A non-empty seed first runs te with those arguments and
// TE_TOOLPRUNE "auto", which writes a deny rule. It checks that te refuses and that the repository's
// .claude/settings.local.json does not change.
func checkToolpruneOff(t *testing.T, action string, seed []string) {
	t.Helper()
	url, _ := testutil.GitRepo(t, t.TempDir())
	root := strings.TrimPrefix(url, "file://")
	env := open(t, newProject(t, root, nil, nil), t.TempDir())
	dir := build(t, env, session.Options{ID: "tp"})
	memberEnv := leadEnv(t, env, dir, "tp")
	if memberEnv["TE_TOOLPRUNE"] != "off" {
		t.Fatalf("member TE_TOOLPRUNE = %q, want off", memberEnv["TE_TOOLPRUNE"])
	}
	plugin, home := corePlugin(dir, "tokeneconomizer"), t.TempDir()
	settings := filepath.Join(root, ".claude", "settings.local.json")
	if len(seed) > 0 {
		out, err := runTE(t, plugin, root, home, memberEnv, "auto", seed...)
		if err != nil {
			t.Fatalf("seed: %v\n%s", err, out)
		}
	}
	before, beforeErr := os.ReadFile(filepath.Clean(settings))
	if (len(seed) > 0) != (beforeErr == nil) {
		t.Fatalf("settings before: %v", beforeErr)
	}
	out, err := runTE(t, plugin, root, home, memberEnv, "off", "toolprune", action, "Read")
	if err == nil || !strings.Contains(string(out), "tool pruning is off") {
		t.Errorf("te toolprune %s: %v, want a refusal:\n%s", action, err, out)
	}
	after, afterErr := os.ReadFile(filepath.Clean(settings))
	if !bytes.Equal(before, after) || (beforeErr == nil) != (afterErr == nil) {
		t.Errorf("settings.local.json changed:\nbefore %q (%v)\nafter %q (%v)",
			before, beforeErr, after, afterErr)
	}
}
