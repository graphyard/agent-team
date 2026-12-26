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
	developer = "developer"
	reviewer  = "reviewer"
	adversary = "adversarial-reviewer"
	tester    = "tester"
	dirPerm   = 0o750
	filePerm  = 0o600
	execPerm  = 0o750
	maxBuild  = 200 * time.Millisecond
	rootMark  = "$ROOT"
	cacheMark = "$CACHE"
	workMark  = "$WORK"
	coreMark  = "sha256:<core>"
	fiveTeam  = "five"
	pluginRun = "plugins/review/scripts/run.sh"
	leadPatch = "personas/lead.yaml"
	emptyJSON = "{}\n"
	capC1     = "capabilities/c1.yaml"
	mainRef   = "main"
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

// open locks p and opens its environment with the cache folder in cache and
// the core of [testutil.FixtureCore], for the platform linux/amd64.
func open(tb testing.TB, p *project.Project, cache string) *resolve.Env {
	tb.Helper()
	return openCore(tb, p, cache, testutil.FixtureCore(tb))
}

// openCore is open with the core library core.
func openCore(tb testing.TB, p *project.Project, cache string, core fs.FS) *resolve.Env {
	tb.Helper()
	ctx := context.Background()
	o := locking.Options{Core: core, Fetcher: sources.Fetcher{CacheDir: cache, Platform: "linux/amd64"}}
	res, err := locking.Lock(ctx, p, nil, o)
	if err != nil {
		tb.Fatal(err)
	}
	env, err := resolve.Open(ctx, p, res.Lock, o)
	if err != nil {
		tb.Fatal(err)
	}
	useTempData(tb, env)
	return env
}

// useTempData gives env a known data folder, which keeps the work root off
// the real one.
func useTempData(tb testing.TB, env *resolve.Env) {
	tb.Helper()
	env.DataDir = tb.TempDir()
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
	replace := coreReplace(t, env, map[string]string{root: rootMark, cache: cacheMark})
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
	useTempData(t, env)
	dir := build(t, env, session.Options{ID: goldenID, Now: fixedNow})
	// The core declares the URLs of the test repository and server, so its
	// hash changes from run to run.
	replace := coreReplace(t, env, map[string]string{root: rootMark, cache: cacheMark})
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

// TestCodegraphTelemetryOff checks CODEGRAPH_TELEMETRY in the manifest and
// the launch script of each member: the value of the core tool codegraph
// replaces the value of a persona, and a member without the tool gets none.
func TestCodegraphTelemetryOff(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, map[string]string{
		// GREETING shows that the patch with the persona value applies.
		leadPatch: "patches: core:personas/lead\nenv: {CODEGRAPH_TELEMETRY: \"1\", GREETING: hi}\n",
		"personas/developer.yaml": "patches: core:personas/developer\n" +
			"core_tools: {codegraph: false}\n",
	})
	dir := build(t, open(t, p, t.TempDir()), session.Options{ID: goldenID, Now: fixedNow})
	members := manifestMembers(t, dir)
	if got := members[lead].Effective.Env["GREETING"]; got != "hi" {
		t.Fatalf("lead GREETING = %q, want the value of the persona patch", got)
	}
	got := map[string]string{}
	for name, member := range members {
		script, rerr := os.ReadFile(filepath.Clean(filepath.Join(dir, "machines", "local", name, "launch")))
		if rerr != nil {
			t.Fatal(rerr)
		}
		exports := slices.DeleteFunc(strings.Split(string(script), "\n"), func(line string) bool {
			return !strings.HasPrefix(line, "export CODEGRAPH_TELEMETRY=")
		})
		value, set := member.Effective.Env["CODEGRAPH_TELEMETRY"]
		got[name] = fmt.Sprintf("manifest %t %q, launch %q", set, value, exports)
	}
	const off = `manifest true "0", launch ["export CODEGRAPH_TELEMETRY='0'"]`
	want := map[string]string{
		lead: off, reviewer: off, adversary: off, developer: `manifest false "", launch []`,
	}
	if !maps.Equal(got, want) {
		t.Errorf("CODEGRAPH_TELEMETRY = %v, want %v", got, want)
	}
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
	p := newProject(t, root, []project.LibSpec{{Name: extName, Git: url, Ref: mainRef}}, map[string]string{
		leadPatch:            "patches: core:personas/lead\nenv: {GREETING: \"it's here\"}\nbudget_usd: 3\n",
		"teams/default.yaml": "patches: core:teams/default\nmembers:\n  tester: {persona: \"ext:personas/tester\"}\n",
	})
	writeFile(t, filepath.Join(root, "extra.md"), "Focus on {{session.dir}}.\n")
	writeFile(t, filepath.Join(root, "session.yaml"),
		"members:\n  reviewer: null\n  lead:\n    with:\n      prompt: |\n        {{include \"./extra.md\"}}\n")
	env := open(t, p, cache)

	libDir, err := gitcache.Path(cache, url, commit)
	if err != nil {
		t.Fatal(err)
	}
	// The modes of a git checkout follow the umask; fix them, since the
	// plugin listing in the golden tree records them.
	err = os.Chmod(filepath.Join(libDir, filepath.FromSlash(pluginRun)), execPerm) //nolint:gosec // G302: a script runs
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
	replace := coreReplace(t, env, map[string]string{
		root:                               rootMark,
		cache:                              cacheMark,
		strings.TrimPrefix(url, "file://"): "$GIT",
		key:                                "$KEY",
	})
	plugins := pluginDirs(t, env, dir, filepath.Join(root, "session.yaml"))
	checkOutputs(t, dir, plugins, replace)
	checkPluginHashes(t, dir, plugins)
	checkEffective(t, dir)
	listPlugins(t, dir, plugins)
	testutil.AssertGoldenTree(t, filepath.Join("testdata", "golden", "layered"), dir, replace)
}

// coreReplace adds to replace the content hash of the core of env, the
// name of its cache folder and the work root of the default team. The
// fixture core of [testutil.FixtureCore] declares the URLs of local
// fixtures, and the data folder is new for each test, so all three change
// from run to run.
func coreReplace(tb testing.TB, env *resolve.Env, replace map[string]string) map[string]string {
	tb.Helper()
	core, err := env.Libs.Get("core")
	if err != nil {
		tb.Fatal(err)
	}
	replace[env.Lock.Core.ContentHash] = coreMark
	replace[filepath.Base(core.Root)] = "<core>"
	replace[resolve.WorkRoot(env.DataDir, env.Project.Root, "default")] = workMark
	return replace
}

// effectiveMember is the part of a manifest member that the tests of the
// effective configuration read.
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

// manifestMembers returns the members of manifest.json in dir.
func manifestMembers(t *testing.T, dir string) map[string]effectiveMember {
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
	return m.Members
}

// checkEffective checks that manifest.json in dir records the effective
// configuration of the member tester: its capabilities with the core tools
// last, its tool rules as passed to Claude, its launch env and the
// MCP servers of its capabilities.
func checkEffective(t *testing.T, dir string) {
	t.Helper()
	eff := manifestMembers(t, dir)[tester].Effective
	want := []string{"review", "core:plain-english", "core:tokeneconomizer", "core:codegraph"}
	if !slices.Equal(eff.Capabilities, want) {
		t.Errorf("effective capabilities = %v, want %v", eff.Capabilities, want)
	}
	want = []string{
		"Bash(git diff:*)", "Bash(git log:*)", "Bash(git rev-parse:*)", "Bash(git show:*)",
		"Bash(git status:*)", "Bash(git worktree list:*)",
		"Glob", "Grep", "Read", "Skill(plain-english:simple-english)", "mcp__codegraph__codegraph_explore",
		"mcp__graph__explore",
	}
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
// herdr/members.json, the copies of the task file templates (which
// checkTemplateCopies checks) and the files in the plugin folders plugins. The hash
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
		TaskTemplates []manifestTemplate `json:"task_templates"`
	}
	err = json.Unmarshal(data, &m)
	if err != nil {
		t.Fatal(err)
	}
	listed := append([]string{"herdr/config/herdr-core/config.toml", "herdr/members.json", "manifest.json"},
		checkTemplateCopies(t, dir, m.TaskTemplates)...)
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
		o, err := claude.Map(m, claude.Paths{})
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
	err = os.Chmod(filepath.Join(dir, "scripts", "run.sh"), execPerm) //nolint:gosec // G302: a script runs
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
		"personas/base.yaml": "patches: core:personas/base\ncapabilities: [c1]\n",
		// The list of lead replaces the list of base, so it names c1 too.
		"personas/lead.yaml":   "patches: core:personas/lead\ncapabilities: [superpowers, c1]\n",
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
		"machines/local/plugins/project/one/p",
		"machines/local/plugins/source/plain-english",
		"machines/local/plugins/source/superpowers",
		"machines/local/plugins/source/tokeneconomizer",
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

// runLaunch checks the launch script of member lead of the session in dir
// with sh -n, runs it with the claude stub and the XDG and git config
// variables set, and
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
	paths := claude.Paths{SessionDir: dir, MemberDir: memberDir, Root: env.Project.Root, WorkRoot: team.WorkRoot}
	out, err := claude.Map(team.Members[idx], paths)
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
		"PATH=" + stubPath(t, "stub"),
		"XDG_CONFIG_HOME=/tmp/config", "XDG_STATE_HOME=/tmp/state",
		"GIT_CONFIG_PARAMETERS='safe.bareRepository'='all'",
		"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=safe.bareRepository", "GIT_CONFIG_VALUE_0=all",
	}
	cmd.Env = append(cmd.Env, session.MemberEnv(cmd.Env[:1], nil))
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("launch: %v", err)
	}
	want := slices.Concat(out.Args, []string{
		"XDG_CONFIG_HOME=unset", "XDG_STATE_HOME=unset", "DISABLE_AUTOUPDATER=1", "GREETING=" + greeting,
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=safe.bareRepository", "GIT_CONFIG_VALUE_0=explicit",
		"GIT_CONFIG_PARAMETERS=",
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
	runHookCommand(t, env, dir, "quotes")
}

// TestBuildRootBadChar checks that the build of a team with messages
// refuses a project root with a "[", a glob character of the Edit rules,
// and writes no session.
func TestBuildRootBadChar(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "a[b")
	p := newProject(t, root, nil, nil)
	env := open(t, p, t.TempDir())
	_, err := session.Build(t.Context(), env, session.Options{ID: "bracket"})
	var re *resolve.RootCharError
	if !errors.As(err, &re) || re.Root != root || re.Char != '[' {
		t.Fatalf("err = %v, want a RootCharError for %s", err, root)
	}
	_, err = os.Stat(filepath.Join(sessionsDir(p), "bracket"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("session folder: %v, want none", err)
	}
}

// runHookCommand runs the SendMessage hook command of the settings.json of
// member lead of the session in dir with sh -c, as Claude Code runs it, and
// checks that the hook file has mode 0600 and allows a message to the
// first recipient of lead and denies one to lead itself.
func runHookCommand(t *testing.T, env *resolve.Env, dir, sessionID string) {
	t.Helper()
	team, err := env.Team("", "", resolve.Vars{SessionID: sessionID, SessionDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	m := team.Members[slices.IndexFunc(team.Members, func(m *resolve.Member) bool { return m.Name == lead })]
	if len(m.Recipients) == 0 {
		t.Fatal("lead has no recipients")
	}
	claudeDir := filepath.Join(dir, "machines", "local", lead, "claude")
	info, err := os.Stat(filepath.Join(claudeDir, "hooks", "send-message.py"))
	if err != nil || info.Mode().Perm() != filePerm {
		t.Fatalf("hook: %v, %v; want mode 0600", info, err)
	}
	data, err := os.ReadFile(filepath.Clean(filepath.Join(claudeDir, "settings.json")))
	if err != nil {
		t.Fatal(err)
	}
	type hook struct {
		Command string `json:"command"`
	}
	type entry struct {
		Matcher string `json:"matcher"`
		Hooks   []hook `json:"hooks"`
	}
	var s struct {
		Hooks map[string][]entry `json:"hooks"`
	}
	err = json.Unmarshal(data, &s)
	if err != nil {
		t.Fatalf("settings %s: %v", data, err)
	}
	command := ""
	for _, entry := range s.Hooks["PreToolUse"] {
		if entry.Matcher == "SendMessage" && len(entry.Hooks) == 1 {
			command = entry.Hooks[0].Command
		}
	}
	if command == "" {
		t.Fatalf("settings %s: no SendMessage hook", data)
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("the hook needs python3: %v", err)
	}
	for to, want := range map[string]string{m.Recipients[0]: "allow", m.SessionName: "deny"} {
		cmd := exec.CommandContext(t.Context(), "sh", "-c", command)
		cmd.Env = []string{"PATH=" + filepath.Dir(python) + ":/usr/bin:/bin"}
		cmd.Stdin = strings.NewReader(`{"tool_input": {"type": "message", "recipient_kind": "name", ` +
			`"to": "` + to + `", "recipient": "` + to + `"}}`)
		got, err := cmd.Output()
		if err != nil || !strings.Contains(string(got), `"permissionDecision": "`+want+`"`) {
			t.Errorf("hook to %s: %s, %v; want %s", to, got, err, want)
		}
	}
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
	if !errors.Is(err, session.ErrExists) || !errors.As(err, &ee) || ee.Dir != dir ||
		err.Error() != "the session folder "+dir+" already exists: use another --id" {
		t.Fatalf("err = %v, want an error with the folder %s", err, dir)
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
				!strings.HasPrefix(err.Error(), `invalid session id "`+id+`": use 1 to 63 lowercase letters`) {
				t.Fatalf("err = %v, want invalid session id %q", err, id)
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
			name:  "bad task template",
			files: map[string]string{"task-templates/report.md": "# Report\n\nVERDICT: done\n"},
			is:    resolve.ErrTaskTemplateFields,
			want:  "lacks the field SUMMARY of core:task-templates/report.md",
		},
		{
			name: "missing fragment",
			files: map[string]string{
				leadPatch: "patches: core:personas/lead\nprompt: |\n  {{include \"fragments/none.md\"}}\n",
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
			name: "project folder read-only",
			setup: func(t *testing.T, p *project.Project) {
				t.Helper()
				// Build writes .gitignore first; a complete one needs no write.
				writeFile(t, filepath.Join(p.Dir, ".gitignore"), "/sessions/\n/state/\n")
				chmod(t, p.Dir, 0o500)
			},
			is:   fs.ErrPermission,
			want: "sessions folder: ",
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
		cerr := os.Chmod(dir, dirPerm) //nolint:gosec // G302: a folder needs the x bit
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

// TestBuildNameFromSessionFile checks a session with no --id whose session file names
// the team: the new ID has that name, and a member can use the folder of the session.
func TestBuildNameFromSessionFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	p := newProject(t, root, nil, nil)
	file := filepath.Join(root, "session.yaml")
	writeFile(t, file, "name: other\nmembers:\n  lead: {with: {env: {PLACE: \"{{session.dir}}\"}}}\n")
	dir := build(t, open(t, p, t.TempDir()), session.Options{SessionFile: file, Now: fixedNow})
	if !strings.HasPrefix(filepath.Base(dir), "other-") {
		t.Errorf("the session is %s, want the name of the session file at the start", filepath.Base(dir))
	}
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
	if want := `"PLACE": "` + dir + `"`; err != nil || !strings.Contains(string(data), want) {
		t.Errorf("the manifest lacks %s, %v", want, err)
	}
}

// TestBuildResolvesOnce checks that Build resolves the team with the variables of the
// session only. The model of a member is the session ID here, so a resolution with
// empty variables gives a persona that the schema refuses.
func TestBuildResolvesOnce(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 2)
	for _, id := range []string{"", "given"} {
		t.Run("id "+id, func(t *testing.T) {
			t.Parallel()
			defer compared()
			p := newProject(t, t.TempDir(), nil, map[string]string{
				"personas/claude.yaml": "patches: core:personas/claude\nmodel: {name: \"{{session.id}}\"}\n",
			})
			dir := build(t, open(t, p, t.TempDir()), session.Options{ID: id, Now: fixedNow})
			data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "manifest.json")))
			if err != nil {
				t.Fatal(err)
			}
			want := regexp.MustCompile(`"name": "` + filepath.Base(dir) + `"`)
			if n := len(want.FindAll(data, -1)); n == 0 || id != "" && filepath.Base(dir) != id {
				t.Errorf("the manifest of %s has the ID as a model %d times", dir, n)
			}
		})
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

// TestBuildUnder200ms measures the build without the race detector, which adds
// several times the time of the build:
//
//	go test -count=1 -run '^TestBuildUnder200ms$' ./internal/session/
//
// With -race it can fail on a busy machine. The flag -short skips it.
//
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
				"personas/claude.yaml": "patches: core:personas/claude\n" + tt.patch,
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

// manifestTrust is the part of manifest.json that
// TestTrustPathsHoldWorkdirsOnly reads.
type manifestTrust struct {
	TrustPaths []string `json:"trust_paths"`
}

// TestTrustPathsHoldWorkdirsOnly checks that trust_paths holds the working
// folder of each member and not the work root of the team, with and
// without a data folder: the members get the work root through
// additionalDirectories, which needs no trust (ADR 0016).
func TestTrustPathsHoldWorkdirsOnly(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		empty bool
	}{{"data folder", false}, {"no data folder", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			// The persona does not use {{team.work_dir}}, so the team also
			// builds without a data folder.
			p := newProject(t, root, nil, map[string]string{
				"teams/solo.yaml": "name: solo\nmembers:\n  solo: {persona: solo}\n",
				"personas/solo.yaml": "provider: claude\nmodel: {name: sonnet, effort: low}\n" +
					"permission_mode: manual\nprompt: Solo.\n",
			})
			env := open(t, p, t.TempDir())
			work := resolve.WorkRoot(env.DataDir, env.Project.Root, "solo")
			if tc.empty {
				env.DataDir = ""
			}
			dir := build(t, env, session.Options{ID: "trust", Team: "solo", Now: fixedNow})
			data, err := os.ReadFile(filepath.Join(dir, "manifest.json")) //nolint:gosec // dir is a test folder.
			if err != nil {
				t.Fatal(err)
			}
			var m manifestTrust
			err = json.Unmarshal(data, &m)
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{root}; !slices.Equal(m.TrustPaths, want) {
				t.Errorf("trust_paths = %q, want %q (not the work root %q)", m.TrustPaths, want, work)
			}
		})
	}
}

// TestManifestHub checks that manifest.json has the hub of the team, and an
// empty hub for a team with no messages, and that session_dir is the session
// folder.
func TestManifestHub(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"teams/solo.yaml": "name: solo\nmembers:\n  solo: {persona: solo}\n",
		"personas/solo.yaml": "provider: claude\nmodel: {name: sonnet, effort: low}\n" +
			"permission_mode: manual\nprompt: Solo.\n",
	}
	compared := testutil.CountCases(t, 2)
	for _, tc := range []struct{ name, team, hub string }{
		{"messages", "", lead}, // not the first name of the team
		{"no messages", "solo", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			env := open(t, newProject(t, t.TempDir(), nil, files), t.TempDir())
			dir := build(t, env, session.Options{ID: "hub", Team: tc.team, Now: fixedNow})
			data, err := os.ReadFile(filepath.Join(dir, "manifest.json")) //nolint:gosec // dir is a test folder.
			if err != nil {
				t.Fatal(err)
			}
			var m struct {
				Hub        *string `json:"hub"`
				SessionDir string  `json:"session_dir"`
			}
			err = json.Unmarshal(data, &m)
			if err != nil {
				t.Fatal(err)
			}
			if m.Hub == nil || *m.Hub != tc.hub {
				t.Errorf("hub = %v, want %q", m.Hub, tc.hub)
			}
			if m.SessionDir != dir {
				t.Errorf("session_dir = %q, want %q", m.SessionDir, dir)
			}
		})
	}
}

// checkModeFiles checks that the launch script and settings.json of the
// member folder dir have the permission mode mode, and that the settings turn
// the animations off, which keep hc from a message to a new member (ADR 0056).
func checkModeFiles(t *testing.T, dir, mode string) {
	t.Helper()
	const settings = "claude/settings.json"
	for _, c := range []struct{ file, want string }{
		{"launch", "'--permission-mode' '" + mode + "'"},
		{settings, `"defaultMode": "` + mode + `"`},
		{settings, `"prefersReducedMotion": true`},
	} {
		got, err := os.ReadFile(filepath.Join(dir, c.file)) //nolint:gosec // dir is a test folder.
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(got), c.want) {
			t.Errorf("%s has no %s", filepath.Join(dir, c.file), c.want)
		}
	}
}

// TestPermissionModeOfCoreClaude checks that the core persona claude sets the
// auto mode (ADR 0035), and that a project patch of claude that sets the
// manual mode reaches each member: the launch script passes
// --permission-mode and settings.json has defaultMode.
func TestPermissionModeOfCoreClaude(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, patch, mode string }{
		{"core default", "", "auto"},
		{"manual patch", "patches: core:personas/claude\npermission_mode: manual\n", "manual"},
	}
	compared := testutil.CountCases(t, 2)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{}
			if tt.patch != "" {
				files["personas/claude.yaml"] = tt.patch
			}
			env := open(t, newProject(t, t.TempDir(), nil, files), t.TempDir())
			dir := build(t, env, session.Options{ID: "mode", Now: fixedNow})
			for _, name := range []string{lead, developer, reviewer, adversary} {
				checkModeFiles(t, filepath.Join(dir, "machines", "local", name), tt.mode)
			}
			compared()
		})
	}
}

// TestSettingsTurnOffAutoModeSetup checks that the settings of each member
// turn off the skill auto-mode-setup, whose popup takes the input of a member
// (ADR 0053).
func TestSettingsTurnOffAutoModeSetup(t *testing.T) {
	t.Parallel()
	env := open(t, newProject(t, t.TempDir(), nil, nil), t.TempDir())
	dir := build(t, env, session.Options{ID: "popup", Now: fixedNow})
	compared := testutil.CountCases(t, 4)
	for _, name := range []string{lead, developer, reviewer, adversary} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			path := filepath.Join(dir, "machines", "local", name, "claude", "settings.json")
			data, err := os.ReadFile(path) //nolint:gosec // G304: dir is a test folder.
			if err != nil {
				t.Fatal(err)
			}
			var settings struct {
				SkillOverrides map[string]string `json:"skillOverrides"` //nolint:tagliatelle // Claude's key.
			}
			err = json.Unmarshal(data, &settings)
			if err != nil {
				t.Fatal(err)
			}
			if want := map[string]string{"auto-mode-setup": "off"}; !maps.Equal(settings.SkillOverrides, want) {
				t.Errorf("skillOverrides = %v, want %v", settings.SkillOverrides, want)
			}
		})
	}
}

func TestBuildGitignoreNotRegular(t *testing.T) {
	t.Parallel()
	p := newProject(t, t.TempDir(), nil, nil)
	env := open(t, p, t.TempDir())
	err := os.Mkdir(filepath.Join(p.Dir, ".gitignore"), dirPerm)
	if err != nil {
		t.Fatal(err)
	}
	_, err = session.Build(context.Background(), env, session.Options{ID: "f"})
	if !errors.Is(err, project.ErrNotRegular) {
		t.Fatalf("err = %v, want %v", err, project.ErrNotRegular)
	}
	_, err = os.Stat(sessionsDir(p))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("sessions folder: %v", err)
	}
}
