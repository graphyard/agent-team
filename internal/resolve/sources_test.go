// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	srcPlatform = "linux/amd64"
	srcTool     = "tool"
	srcRel      = "rel"
	srcSpare    = "spare-x"
	leadFile    = "personas/lead.yaml"
	toolCap     = "capabilities/tool.yaml"
	defaultFile = "teams/default.yaml"
	leadHead    = "provider: claude\nmodel: {name: sonnet, effort: medium}\npermission_mode: manual\n"
	// mineTeam gives the member lead the project capability mine.
	mineTeam = "patches: core:teams/default\nmembers:\n  lead: {with: {capabilities: [mine]}}\n"
)

// srcProject is a project without libraries on the fixture core of
// [testutil.SourceCore], and its lock.
type srcProject struct {
	p    *project.Project
	lock *project.Lock
	core fstest.MapFS
}

// newSrcProject locks a project on the fixture core with extra files, and
// writes the project files (path below .agent-team to content).
func newSrcProject(t *testing.T, extra, files map[string]string) srcProject {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, project.DirName)
	writeFile(t, filepath.Join(dir, "project.yaml"), "libraries: []\n")
	for name, content := range files {
		writeFile(t, filepath.Join(dir, name), content)
	}
	core := testutil.SourceCore(t, extra)
	p := &project.Project{Root: root, Dir: dir}
	res, err := locking.Lock(t.Context(), p, nil, srcOpts(core, t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	return srcProject{p: p, lock: res.Lock, core: core}
}

func srcOpts(core fstest.MapFS, cache string) locking.Options {
	return locking.Options{Core: core, Fetcher: sources.Fetcher{CacheDir: cache, Platform: srcPlatform}}
}

// open opens the project with a new cache and returns the environment and
// the cache.
//
//nolint:nonamedreturns // the names document the results
func (sp srcProject) open(t *testing.T) (env *resolve.Env, cache string) {
	t.Helper()
	cache = t.TempDir()
	env, err := resolve.Open(t.Context(), sp.p, sp.lock, srcOpts(sp.core, cache))
	if err != nil {
		t.Fatal(err)
	}
	return env, cache
}

// leadOf resolves the default team of env and returns its member lead.
func leadOf(t *testing.T, env *resolve.Env) *resolve.Member {
	t.Helper()
	team, err := env.Team("", "", vars())
	if err != nil {
		t.Fatal(err)
	}
	return member(t, team, lead)
}

// relDir is the folder of the release source rel in cache.
func relDir(cache string) string {
	return filepath.Join(cache, "releases", srcRel, "v1.0.0-linux-amd64")
}

func TestSourcePlugin(t *testing.T) {
	t.Parallel()
	env, cache := newSrcProject(t, nil, nil).open(t)
	m := leadOf(t, env)
	dir := env.Sources[srcTool]
	if !strings.HasPrefix(dir, filepath.Join(cache, "sources", srcTool)+string(filepath.Separator)) {
		t.Fatalf("source dir = %q, want a folder in %s", dir, cache)
	}
	want := []resolve.Plugin{{Library: pluginSource, Path: srcTool, Abs: dir}}
	if !reflect.DeepEqual(m.Plugins, want) {
		t.Errorf("plugins = %+v, want %+v", m.Plugins, want)
	}
	// Open prepared each locked source, also the one that no member uses.
	for _, p := range []string{
		filepath.Join(env.Sources[srcTool], "plugin.json"),
		filepath.Join(env.Sources[srcSpare], "plugin.json"),
		filepath.Join(relDir(cache), "bin", srcRel),
	} {
		_, err := os.Stat(p)
		if err != nil {
			t.Errorf("not prepared: %v", err)
		}
	}
	if got := m.ToolSources; !reflect.DeepEqual(got, []string{srcRel, srcTool}) {
		t.Errorf("tool sources = %v, want [rel tool]", got)
	}
}

func TestSourceVariable(t *testing.T) {
	t.Parallel()
	sp := newSrcProject(t, map[string]string{
		toolCap: "claude:\n  plugins: [source:tool]\nmcp_servers:\n" +
			"  tool: {command: \"{{source.tool}}/bin/tool\"}\n",
		leadFile: leadHead + "capabilities: [tool, rel]\nprompt: \"Tool at {{ source.tool }}.\"\n",
	}, nil)
	env, cache := sp.open(t)
	m := leadOf(t, env)
	if got, want := m.MCPServers[srcTool].Command, env.Sources[srcTool]+"/bin/tool"; got != want {
		t.Errorf("tool command = %q, want %q", got, want)
	}
	if got, want := m.MCPServers[srcRel].Command, relDir(cache)+"/bin/rel"; got != want {
		t.Errorf("rel command = %q, want %q", got, want)
	}
	if got, want := personaPrompt(t, m), "Tool at "+env.Sources[srcTool]+".\n"; got != want {
		t.Errorf("prompt = %q, want %q", got, want)
	}
}

func TestSourceUsedByVariableOnly(t *testing.T) {
	t.Parallel()
	sp := newSrcProject(t, map[string]string{
		leadFile: leadHead + "capabilities: [rel]\nprompt: \"Spare at {{source.spare-x}}.\"\n",
	}, nil)
	env, _ := sp.open(t)
	m := leadOf(t, env)
	if got := m.ToolSources; !reflect.DeepEqual(got, []string{srcRel, srcSpare}) {
		t.Errorf("tool sources = %v, want [rel spare-x]", got)
	}
	if got, want := personaPrompt(t, m), "Spare at "+env.Sources[srcSpare]+".\n"; got != want {
		t.Errorf("prompt = %q, want %q", got, want)
	}
}

func TestUnknownSourcePlugin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		extra, files map[string]string
		want         string
	}{
		{
			libCore,
			map[string]string{toolCap: "claude:\n  plugins: [source:nope]\n"},
			nil,
			"member lead: core:capabilities/tool.yaml: unknown source nope. Sources: rel, spare-x, tool",
		},
		{
			// A capability refers only to the sources of its own library.
			libProject, nil,
			map[string]string{
				"capabilities/mine.yaml": "claude:\n  plugins: [source:tool]\n",
				defaultFile:              mineTeam,
			},
			"member lead: project:capabilities/mine.yaml: unknown source tool. Sources: none",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env, _ := newSrcProject(t, tt.extra, tt.files).open(t)
			_, err := env.Team("", "", vars())
			var ue *sources.UnknownSourceError
			if !errors.Is(err, sources.ErrUnknownSource) || !errors.As(err, &ue) || err.Error() != tt.want {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestReleaseSourcePlugin(t *testing.T) {
	t.Parallel()
	env, _ := newSrcProject(t, map[string]string{
		toolCap: "claude:\n  plugins: [source:rel]\n",
	}, nil).open(t)
	_, err := env.Team("", "", vars())
	var re *resolve.ReleasePluginError
	want := "member lead: core:capabilities/tool.yaml: source rel is a release; use {{source.rel}}"
	if !errors.Is(err, resolve.ErrReleasePlugin) || !errors.As(err, &re) || re.Source != srcRel ||
		re.File != "core:capabilities/tool.yaml" || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestReleasePluginErrorNil(t *testing.T) {
	t.Parallel()
	var e *resolve.ReleasePluginError
	if got := e.Error(); got != resolve.ErrReleasePlugin.Error() {
		t.Fatalf("nil Error() = %q, want %q", got, resolve.ErrReleasePlugin.Error())
	}
}

func TestUnknownSourceVariable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		extra, files map[string]string
		variable     string
	}{
		{
			"undeclared",
			map[string]string{"capabilities/rel.yaml": "mcp_servers:\n  rel: {command: \"{{source.nope}}/x\"}\n"},
			nil, "source.nope",
		},
		{
			// A capability refers only to the sources of its own library.
			"project capability", nil,
			map[string]string{
				"capabilities/mine.yaml": "mcp_servers:\n  mine: {command: \"{{source.rel}}/bin/rel\"}\n",
				defaultFile:              mineTeam,
			},
			"source.rel",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env, _ := newSrcProject(t, tt.extra, tt.files).open(t)
			_, err := env.Team("", "", vars())
			var ve *resolve.UnknownVariableError
			if !errors.Is(err, resolve.ErrUnknownVariable) || !errors.As(err, &ve) || ve.Name != tt.variable {
				t.Fatalf("err = %v, want unknown variable %s", err, tt.variable)
			}
		})
	}
}

func TestOpenNoPrepare(t *testing.T) {
	t.Parallel()
	sp := newSrcProject(t, nil, nil)
	cache := t.TempDir()
	env, err := resolve.OpenNoPrepare(t.Context(), sp.p, sp.lock, srcOpts(sp.core, cache))
	if err != nil {
		t.Fatal(err)
	}
	m := leadOf(t, env)
	if got, want := m.MCPServers[srcRel].Command, relDir(cache)+"/bin/rel"; got != want {
		t.Errorf("rel command = %q, want %q", got, want)
	}
	if got := m.Plugins[0].Abs; !strings.HasPrefix(got, filepath.Join(cache, "sources", srcTool)) {
		t.Errorf("plugin = %q", got)
	}
	testutil.CheckNoSources(t, cache)
}

func TestOpenStaleSourceLock(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		open func(context.Context, *project.Project, *project.Lock, locking.Options) (*resolve.Env, error)
		// sameCore records the changed core in the lock, so that only the
		// recipe of tool differs.
		sameCore bool
		want     error
	}{
		{"core changed/Open", resolve.Open, false, project.ErrCoreChanged},
		{"core changed/OpenNoPrepare", resolve.OpenNoPrepare, false, project.ErrCoreChanged},
		{"recipe changed/Open", resolve.Open, true, project.ErrStaleLock},
		{"recipe changed/OpenNoPrepare", resolve.OpenNoPrepare, true, project.ErrStaleLock},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := newSrcProject(t, nil, nil)
			// The core now declares tool at another URL.
			testutil.MoveSource(t, sp.core, srcTool, testutil.GitSource(t, map[string]string{"x": "x\n"}, "v1.0.0"))
			if tt.sameCore {
				hash, err := library.HashOf(sp.core)
				if err != nil {
					t.Fatal(err)
				}
				sp.lock.Core.ContentHash = hash
			}
			cache := t.TempDir()
			_, err := tt.open(t.Context(), sp.p, sp.lock, srcOpts(sp.core, cache))
			var se *project.StaleLockError
			if !errors.Is(err, tt.want) ||
				tt.sameCore && (!errors.As(err, &se) || se.Source != srcTool || se.Kind != project.StaleRecipe) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			testutil.CheckNoSources(t, cache)
		})
	}
}

func TestOpenNoPrepareNil(t *testing.T) {
	t.Parallel()
	p, l, o := &project.Project{}, &project.Lock{}, cacheOpts(t, t.TempDir())
	_, noProject := resolve.OpenNoPrepare(t.Context(), nil, l, o)
	_, noLock := resolve.OpenNoPrepare(t.Context(), p, nil, o)
	_, noContext := resolve.OpenNoPrepare(nil, p, l, o) //nolint:staticcheck // the nil context is the case
	for i, err := range []error{noProject, noLock, noContext} {
		if !errors.Is(err, resolve.ErrNilArgument) {
			t.Errorf("case %d: a nil argument: %v, want ErrNilArgument", i, err)
		}
	}
}
