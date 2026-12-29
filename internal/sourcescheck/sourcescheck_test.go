// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

//go:build sourcescheck

// Package sourcescheck_test checks the real sources of the core library. It
// fetches and prepares each source at its tested version and at the newest
// version of its track, and runs the tools: the TokenEconomizer SessionStart
// hook, the judge of its loop guard in a member, the te toolprune refusal, the
// file modes of the plugins, the content
// of the copy of superpowers, and codegraph --version. A failure at the tested
// version fails the test. A failure at the newest version is a warning line in
// the log: an update would fail. The tests need the network, git and python3.
package sourcescheck_test

import (
	"bytes"
	"cmp"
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
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/testutil"
)

// errCheck is the error of a failed check.
var errCheck = errors.New("check failed")

const (
	plainEnglish    = "plain-english"
	tokenEconomizer = "tokeneconomizer"
	codegraph       = "codegraph"
	superpowers     = "superpowers"
	execMode        = 0o755
	plainMode       = 0o644
)

// checkFunc checks the prepared copy or the unpacked release dir of a
// source at the version r.
type checkFunc func(t *testing.T, lib *library.Library, dir string, r sources.Resolved) error

// checks holds the checks of each core source.
var checks = map[string][]checkFunc{ //nolint:gochecknoglobals // a fixed table of the test
	plainEnglish: {checkModes(map[string]fs.FileMode{
		"scripts/build-plugin-archive.sh": execMode,
		"scripts/check-output-style.sh":   execMode,
		"scripts/check-plugin-bundle.sh":  execMode,
		"scripts/sync-plugin-skill.sh":    execMode,
		".claude-plugin/plugin.json":      plainMode,
	})},
	tokenEconomizer: {
		checkModes(map[string]fs.FileMode{
			"scripts/te":                         execMode,
			"scripts/te-hook":                    execMode,
			"hooks/hooks.json":                   plainMode,
			"lib/tokeneconomizer/plugin/hook.py": plainMode,
		}),
		checkToolpruneCommandsLeftOut,
		checkHookRuns,
		checkToolpruneOff("apply", nil),
		checkToolpruneOff("restore", []string{"toolprune", "apply", "Read"}),
	},
	codegraph: {checkCodegraphVersion},
	superpowers: {
		checkEntries(".", ".claude-plugin", "LICENSE", "marketplace.json", "plugin.json", "skills"),
		checkEntries("skills", "systematic-debugging", "test-driven-development", "verification-before-completion"),
		checkNoComponent,
		checkModes(map[string]fs.FileMode{"skills/systematic-debugging/find-polluter.sh": execMode}),
	},
}

// pickFunc chooses the version of a source.
type pickFunc func(ctx context.Context, s sources.Spec) (sources.Resolved, error)

// reportFunc reports a failure of a check in the subtest t.
type reportFunc func(t *testing.T, format string, args ...any)

// TestSources checks each core source at its tested version, then at the
// newest version of its track.
//
//nolint:tparallel // The newest run comes after the tested run; see bothVersions.
func TestSources(t *testing.T) {
	t.Parallel()
	lib, err := library.Core(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(maps.Keys(lib.Sources))
	want := []string{codegraph, plainEnglish, superpowers, tokenEconomizer}
	if !slices.Equal(names, want) {
		t.Fatalf("core sources %v, want checks for exactly %v", names, want)
	}
	bothVersions(t, checks)
}

// bothVersions runs the checks of the table for each of its sources, at the tested
// version and then at the newest one. Both runs share one cache.
func bothVersions(t *testing.T, table map[string][]checkFunc) {
	t.Helper()
	cache := t.TempDir()
	lib, err := library.Core(cache)
	if err != nil {
		t.Fatal(err)
	}
	f := &sources.Fetcher{CacheDir: cache}
	tested := func(ctx context.Context, s sources.Spec) (sources.Resolved, error) { return f.Resolve(ctx, s, "") }
	warn := func(t *testing.T, format string, args ...any) {
		t.Helper()
		t.Logf("warning: "+format, args...)
	}
	// The newest run comes after the tested run, so that a version that both
	// use is fetched once. So the two groups are not parallel; the sources in
	// each group are.
	t.Run("tested", func(t *testing.T) {
		runAll(t, lib, f, table, tested, (*testing.T).Errorf)
	})
	t.Run("newest", func(t *testing.T) {
		runAll(t, lib, f, table, f.Newest, warn)
	})
}

// runAll runs the checks of each source in table, in parallel subtests. pick
// chooses the version, and report gets each failure.
func runAll(
	t *testing.T, lib *library.Library, f *sources.Fetcher, table map[string][]checkFunc, pick pickFunc,
	report reportFunc,
) {
	t.Helper()
	for name, own := range table {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			errs := checkSource(t, lib, f, name, own, pick)
			for _, err := range errs {
				report(t, "%v", err)
			}
		})
	}
}

// checkSource prepares the source name at the version of pick and runs the checks
// own. It returns one error for each failure.
func checkSource(
	t *testing.T, lib *library.Library, f *sources.Fetcher, name string, own []checkFunc, pick pickFunc,
) []error {
	t.Helper()
	s := lib.Sources[name]
	r, err := pick(t.Context(), s)
	if err != nil {
		return []error{fmt.Errorf("%s: %w", name, err)}
	}
	label := cmp.Or(r.Version, r.Commit)
	// Newest skips a release that is not complete; the log shows that a lower
	// tag was checked.
	for _, skip := range r.Skipped {
		t.Logf("%s: skipped: %v", name, skip)
	}
	dir, err := f.Ensure(t.Context(), s, r, lib.Root)
	if err != nil {
		return []error{fmt.Errorf("%s %s: %w", name, label, err)}
	}
	var errs []error
	for _, check := range own {
		err := check(t, lib, dir, r)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s: %w", name, label, err))
		}
	}
	if len(own) == 0 {
		errs = append(errs, fmt.Errorf("%w: %s has no check", errCheck, name))
	}
	t.Logf("%s %s: %d checks in %s", name, label, len(own), dir)
	return errs
}

// checkModes returns a check that each file of want has its mode.
func checkModes(want map[string]fs.FileMode) checkFunc {
	return func(_ *testing.T, _ *library.Library, dir string, _ sources.Resolved) error {
		var errs []error
		for rel, mode := range want {
			info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if info.Mode().Perm() != mode {
				errs = append(errs, fmt.Errorf("%w: %s has mode %v, want %v", errCheck, rel, info.Mode().Perm(), mode))
			}
		}
		return errors.Join(errs...)
	}
}

// checkEntries returns a check that the folder rel of the copy holds exactly
// the entries of want, which is sorted.
func checkEntries(rel string, want ...string) checkFunc {
	return func(_ *testing.T, _ *library.Library, dir string, _ sources.Resolved) error {
		entries, err := os.ReadDir(filepath.Join(dir, rel))
		if err != nil {
			return err //nolint:wrapcheck // the error names the folder
		}
		got := make([]string, 0, len(entries))
		for _, e := range entries {
			got = append(got, e.Name())
		}
		if !slices.Equal(got, want) {
			return fmt.Errorf("%w: folder %s holds %q, want %q", errCheck, rel, got, want)
		}
		return nil
	}
}

// checkNoComponent checks that the plugin manifest of the copy has none of the
// keys agents, commands, hooks and mcpServers, each of which declares a
// component. Another key passes.
func checkNoComponent(_ *testing.T, _ *library.Library, dir string, _ sources.Resolved) error {
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, ".claude-plugin", "plugin.json")))
	if err != nil {
		return err //nolint:wrapcheck // the error names the file
	}
	var manifest map[string]json.RawMessage
	err = json.Unmarshal(data, &manifest)
	if err != nil {
		return fmt.Errorf("plugin manifest: %w", err)
	}
	var errs []error
	for _, key := range []string{"agents", "commands", "hooks", "mcpServers"} {
		if _, ok := manifest[key]; ok {
			errs = append(errs, fmt.Errorf("%w: the plugin manifest declares %s", errCheck, key))
		}
	}
	return errors.Join(errs...)
}

// checkToolpruneCommandsLeftOut checks that no slash command of the copy
// runs "te toolprune apply", which writes the repository's
// .claude/settings.local.json whatever TE_TOOLPRUNE says.
func checkToolpruneCommandsLeftOut(_ *testing.T, _ *library.Library, dir string, _ sources.Resolved) error {
	cmds := filepath.Join(dir, "slash-commands")
	entries, err := os.ReadDir(cmds)
	if err != nil || len(entries) == 0 {
		return fmt.Errorf("slash-commands: %d entries, %w", len(entries), err)
	}
	var errs []error
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Clean(filepath.Join(cmds, e.Name())))
		if err != nil {
			errs = append(errs, err)
		} else if strings.Contains(string(data), "toolprune apply") {
			errs = append(errs, fmt.Errorf("%w: slash-commands/%s runs te toolprune apply", errCheck, e.Name()))
		}
	}
	return errors.Join(errs...)
}

// memberEnv returns the env of the tokeneconomizer capability of lib, with
// the team state folder stateDir.
func memberEnv(lib *library.Library, stateDir string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(lib.Root, "capabilities", tokenEconomizer+".yaml"))
	if err != nil {
		return nil, err //nolint:wrapcheck // the error names the file
	}
	var c struct {
		Env map[string]string `yaml:"env"`
	}
	err = yaml.Unmarshal(data, &c)
	if err != nil || len(c.Env) == 0 {
		return nil, fmt.Errorf("capability %s: env %v: %w", tokenEconomizer, c.Env, err)
	}
	for k, v := range c.Env {
		c.Env[k] = strings.ReplaceAll(v, "{{team.state_dir}}", stateDir)
	}
	return c.Env, nil
}

// toolEnv returns the PATH and the HOME of the programs of TokenEconomizer: the
// folder first, when it is not "", then the one of python3 and those of the system.
func toolEnv(first, home string) ([]string, error) {
	python, err := exec.LookPath("python3")
	if err != nil {
		return nil, fmt.Errorf("TokenEconomizer needs python3: %w", err)
	}
	path := filepath.Dir(python) + ":/usr/bin:/bin"
	if first != "" {
		path = first + ":" + path
	}
	return []string{"PATH=" + path, "HOME=" + home}, nil
}

// notWritten returns an error for each of files that TokenEconomizer wrote into its
// state teHome.
func notWritten(teHome string, files ...string) error {
	var errs []error
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(teHome, file)) //nolint:gosec // G304: a test folder
		if !errors.Is(err, fs.ErrNotExist) {
			//nolint:errorlint // err can be nil
			errs = append(errs, fmt.Errorf("%w: the plugin wrote %s: %v\n%s", errCheck, file, err, data))
		}
	}
	return errors.Join(errs...)
}

// command makes a command for the script name of the TokenEconomizer copy
// dir, with the member env of lib, the HOME home and the values extra.
func command(t *testing.T, lib *library.Library, dir, home, name string, extra ...string) (*exec.Cmd, error) {
	t.Helper()
	env, err := toolEnv("", home)
	if err != nil {
		return nil, err
	}
	own, err := memberEnv(lib, t.TempDir())
	if err != nil {
		return nil, err
	}
	//nolint:gosec // G204: a script of the prepared copy
	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "scripts", name))
	env = append(env, "CLAUDE_PLUGIN_ROOT="+dir, "TE_FOLD_SYNC=1", "TE_JUDGE_SYNC=1")
	for k, v := range own {
		env = append(env, k+"="+v)
	}
	cmd.Env = slices.Concat(env, extra)
	return cmd, nil
}

// checkHookRuns runs the SessionStart hook of the copy with the member env.
// A hook that cannot import its package also prints {} and exits 0, so the
// check reads the state files that only a working hook writes. TE_FOLD_SYNC
// and TE_JUDGE_SYNC make TokenEconomizer do its background work inline, so
// that no process outlives the hook.
func checkHookRuns(t *testing.T, lib *library.Library, dir string, _ sources.Resolved) error {
	t.Helper()
	repo, home, teHome := t.TempDir(), t.TempDir(), t.TempDir()
	before, err := treeHash(dir)
	if err != nil {
		return err
	}
	cmd, err := command(t, lib, dir, home, "te-hook")
	if err != nil {
		return err
	}
	cmd.Env = append(cmd.Env, "TOKENECONOMIZER_HOME="+teHome)
	cmd.Dir = repo
	cmd.Stdin = strings.NewReader(fmt.Sprintf(
		`{"hook_event_name":"SessionStart","session_id":"s1","source":"startup","cwd":%q}`, repo))
	out, err := cmd.Output()
	if err != nil || !json.Valid(out) {
		return fmt.Errorf("te-hook: %w, output %q", err, out)
	}
	var errs []error
	state, err := filepath.Glob(filepath.Join(teHome, "repos", "*", "repo.json"))
	if err != nil || len(state) != 1 {
		errs = append(errs, fmt.Errorf("hook state files %v, %w; want one repos/*/repo.json", state, err))
	}
	errs = append(errs, notWritten(teHome, "errors.log"))
	after, err := treeHash(dir)
	if err != nil || after != before {
		errs = append(errs, fmt.Errorf("the hook changed the copy: %w", err))
	}
	written, err := os.ReadDir(home)
	if err != nil || len(written) != 0 {
		errs = append(errs, fmt.Errorf("the hook wrote into HOME: %v, %w", written, err))
	}
	return errors.Join(errs...)
}

// checkToolpruneOff returns a check that with TE_TOOLPRUNE "off", as the
// member env sets it, te toolprune action exits non-zero, says that tool
// pruning is off, and leaves the repository's .claude/settings.local.json
// as it was. A non-empty seed first runs te with those arguments and
// TE_TOOLPRUNE "auto", which writes a deny rule.
func checkToolpruneOff(action string, seed []string) checkFunc {
	return func(t *testing.T, lib *library.Library, dir string, _ sources.Resolved) error {
		t.Helper()
		url, _ := testutil.GitRepo(t, t.TempDir())
		repo, home := strings.TrimPrefix(url, "file://"), t.TempDir()
		settings := filepath.Join(repo, ".claude", "settings.local.json")
		if len(seed) > 0 {
			out, err := runTE(t, lib, dir, repo, home, "auto", seed...)
			if err != nil {
				return fmt.Errorf("toolprune %s: seed: %w\n%s", action, err, out)
			}
		}
		before, beforeErr := os.ReadFile(filepath.Clean(settings))
		if (len(seed) > 0) != (beforeErr == nil) {
			return fmt.Errorf("toolprune %s: settings before: %w", action, beforeErr)
		}
		out, err := runTE(t, lib, dir, repo, home, "off", "toolprune", action, "Read")
		var errs []error
		if err == nil || !strings.Contains(string(out), "tool pruning is off") {
			//nolint:errorlint // err can be nil
			errs = append(errs, fmt.Errorf("%w: te toolprune %s: %v, want a refusal:\n%s", errCheck, action, err, out))
		}
		after, afterErr := os.ReadFile(filepath.Clean(settings))
		if !bytes.Equal(before, after) || (beforeErr == nil) != (afterErr == nil) {
			//nolint:errorlint // the errors can be nil
			errs = append(errs, fmt.Errorf(
				"%w: toolprune %s: settings.local.json changed:\nbefore %q (%v)\nafter %q (%v)",
				errCheck, action, before, beforeErr, after, afterErr))
		}
		return errors.Join(errs...)
	}
}

// runTE runs scripts/te of the copy dir in repo with the member env, the
// HOME home and the TE_TOOLPRUNE value toolprune.
func runTE(t *testing.T, lib *library.Library, dir, repo, home, toolprune string, args ...string) ([]byte, error) {
	t.Helper()
	cmd, err := command(t, lib, dir, home, "te", "TE_TOOLPRUNE="+toolprune)
	if err != nil {
		return nil, err
	}
	cmd.Args = append(cmd.Args, append([]string{"--host", "claude", "--cwd", repo}, args...)...)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("te %v: %w", args, err)
	}
	return out, nil
}

// checkCodegraphVersion runs bin/codegraph --version of the unpacked
// release, with a new HOME and no update check, and compares the output with
// the version.
func checkCodegraphVersion(t *testing.T, _ *library.Library, dir string, r sources.Resolved) error {
	t.Helper()
	//nolint:gosec // G204: the program of the unpacked release
	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "bin", "codegraph"), "--version")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir(), "CODEGRAPH_NO_UPDATE_CHECK=1"}
	out, err := cmd.Output()
	got := strings.TrimSpace(string(out))
	if err != nil || got != strings.TrimPrefix(r.Version, "v") {
		//nolint:errorlint // err can be nil
		return fmt.Errorf("%w: codegraph --version: %q, %v; want %s", errCheck, got, err, r.Version)
	}
	return nil
}

// treeHash returns a hash of the paths, modes and contents of the files
// below dir.
func treeHash(dir string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err //nolint:wrapcheck // wrapped below
		}
		_, _ = h.Write([]byte(p + " " + info.Mode().String() + "\n"))
		if d.Type().IsRegular() {
			data, err := os.ReadFile(filepath.Clean(p)) //nolint:gosec // G122: a cache folder of the test
			if err != nil {
				return err //nolint:wrapcheck // wrapped below
			}
			_, _ = h.Write(data)
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("hash %s: %w", dir, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
