// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const (
	fixtureDate = "2026-01-01T00:00:00Z"
	filePrefix  = "file://"
	cFlag       = "-c"
	failFormat  = "testutil: %v"
)

// WithoutGitVars returns a copy of environ without the entries whose names
// start with GIT_, for example GIT_DIR, GIT_WORK_TREE and GIT_CONFIG_COUNT. A
// git command with this environment does not take its repository or its
// configuration from a GIT_ variable of the caller. A nil environ gives nil. It
// is safe for concurrent use.
func WithoutGitVars(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(kv string) bool { return strings.HasPrefix(kv, "GIT_") })
}

// GitEnv returns an environment for a git command of a test: the environment of
// the process through [WithoutGitVars], with settings that ignore the git
// configuration files of the user and fix the author, the committer and the
// dates, so that the commit hashes do not depend on them. The file
// testdata/gitconfig of this package takes the place of the configuration of the
// user and turns off the automatic maintenance of git. Do not use GitEnv for a
// git command of the product: a test then cannot see that the product starts the
// maintenance. It is safe for concurrent use.
func GitEnv() []string {
	// The path is absolute, because git runs in other folders.
	_, source, _, _ := runtime.Caller(0) //nolint:dogsled // only the file is of use

	return append(WithoutGitVars(os.Environ()),
		"GIT_CONFIG_GLOBAL="+filepath.Join(filepath.Dir(source), "testdata", "gitconfig"),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_AUTHOR_DATE="+fixtureDate,
		"GIT_COMMITTER_DATE="+fixtureDate,
	)
}

// GitCommand returns a git command of a test that runs in dir with the
// environment of [GitEnv]. An empty dir is the working folder. A test uses it in
// place of [Git] when git can fail. It is safe for concurrent use.
func GitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // git is fixed; the tests give args
	cmd.Dir = dir
	cmd.Env = GitEnv()

	return cmd
}

// Git runs git with args in dir and returns its trimmed output. The git
// configuration and the repository variables of the user do not apply. Git
// fails tb if git fails.
func Git(tb testing.TB, dir string, args ...string) string {
	tb.Helper()

	full := append([]string{
		cFlag, "user.name=Test", cFlag, "user.email=test@example.invalid",
		cFlag, "commit.gpgsign=false", cFlag, "tag.gpgsign=false",
	}, args...)

	out, err := GitCommand(tb.Context(), dir, full...).CombinedOutput()
	if err != nil {
		tb.Fatalf("testutil: git %s: %v\n%s", strings.Join(args, " "), err, out)
	}

	return strings.TrimSpace(string(out))
}

// repoDir returns the folder of a repository that [GitRepo] made.
func repoDir(t *testing.T, url string) string {
	t.Helper()

	dir, ok := strings.CutPrefix(url, filePrefix)
	if !ok {
		t.Fatalf("testutil: %q is not a file:// URL", url)
	}

	return dir
}

// GitRepo copies the folder src into a new temporary git repository and
// commits it on the branch main. The author, committer, e-mail address and
// dates are fixed, so the commit hash does not change between runs. It returns
// the file:// URL of the repository and the hash of the commit. The git
// configuration of the user does not apply. GitRepo fails t on an error.
func GitRepo(t *testing.T, src string) (url, commit string) { //nolint:nonamedreturns // names document the results
	t.Helper()

	dir := t.TempDir()
	CopyTree(t, src, dir)
	Git(t, dir, "init", "-q", "-b", "main")
	Git(t, dir, "add", "-A")
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", "initial")

	return filePrefix + dir, Git(t, dir, "rev-parse", "HEAD")
}

// Tag creates the annotated tag name on the current commit of the repository
// at url. It fails t on an error.
func Tag(t *testing.T, url, name string) {
	t.Helper()
	Git(t, repoDir(t, url), "tag", "-a", "-m", name, name)
}

// Branch creates the branch name on the current commit of the repository at
// url. It fails t on an error.
func Branch(t *testing.T, url, name string) {
	t.Helper()
	Git(t, repoDir(t, url), "branch", name)
}

// Commit writes files (relative path to content) into the repository at url,
// commits them on the current branch, and returns the hash of the new commit.
// It fails t on an error.
func Commit(t *testing.T, url string, files map[string]string) string {
	t.Helper()

	dir := repoDir(t, url)

	for name, content := range files {
		err := writeFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(content))
		if err != nil {
			t.Fatalf(failFormat, err)
		}
	}

	Git(t, dir, "add", "-A")
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", "update")

	return Git(t, dir, "rev-parse", "HEAD")
}

// CopyTree copies the files of the folder src into the folder dst. It creates
// dst and its subfolders. It does not copy the .git folder. It fails t on an
// error.
func CopyTree(t *testing.T, src, dst string) {
	t.Helper()

	files, err := readTree(src)
	if err != nil {
		t.Fatalf("testutil: copy %s: %v", src, err)
	}

	err = writeTree(dst, files)
	if err != nil {
		t.Fatalf(failFormat, err)
	}
}

// writeFile writes data to path and creates its folder.
func writeFile(path string, data []byte) error {
	err := os.MkdirAll(filepath.Dir(path), goldenDirPerm)
	if err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	err = os.WriteFile(path, data, goldenFilePerm)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

// readTree returns the regular files below root, keyed by slash-separated
// relative path. It skips .git folders.
func readTree(root string) (map[string][]byte, error) {
	files := map[string][]byte{}

	fsys := os.DirFS(root)

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}

		if !d.Type().IsRegular() {
			return nil
		}

		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err //nolint:wrapcheck // the caller wraps the error of the walk
		}

		files[path] = data

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read tree %s: %w", root, err)
	}

	return files, nil
}

// AssertGoldenTree compares the files below gotDir with the files below
// wantDir. Before it compares, it replaces each key of replace with its value
// in the content of each file in gotDir. It fails tb and lists the missing,
// extra and different files. If the environment variable
// AGENT_TEAM_UPDATE_GOLDEN is "1", it replaces wantDir with the files of gotDir
// first, as [AssertGolden] does.
func AssertGoldenTree(tb testing.TB, wantDir, gotDir string, replace map[string]string) {
	tb.Helper()

	got, err := readTree(gotDir)
	if err != nil {
		tb.Fatalf("testutil: read %s: %v", gotDir, err)
	}

	applyReplace(got, replace)

	if os.Getenv(updateGoldenEnv) == "1" {
		err = os.RemoveAll(wantDir)
		if err == nil {
			err = writeTree(wantDir, got)
		}

		if err != nil {
			tb.Fatalf("testutil: write golden %s: %v", wantDir, err)
		}
	}

	want, err := readTree(wantDir)
	if err != nil {
		tb.Fatalf("testutil: read golden %s: %v (set %s=1 to write it)", wantDir, err, updateGoldenEnv)
	}

	problems := compareTrees(want, got)

	if len(problems) > 0 {
		tb.Errorf("testutil: %s differs from %s:\n%s", gotDir, wantDir, strings.Join(problems, "\n"))
	}
}

// writeTree writes files below dir.
func writeTree(dir string, files map[string][]byte) error {
	for rel, data := range files {
		err := writeFile(filepath.Join(dir, filepath.FromSlash(rel)), data)
		if err != nil {
			return err
		}
	}

	return nil
}

func sortedKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}

// applyReplace replaces, in the content of each file, each key of replace with
// its value. It applies the keys in sorted order.
func applyReplace(files map[string][]byte, replace map[string]string) {
	keys := make([]string, 0, len(replace))
	for k := range replace {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	for rel, data := range files {
		for _, k := range keys {
			data = bytes.ReplaceAll(data, []byte(k), []byte(replace[k]))
		}

		files[rel] = data
	}
}

// compareTrees lists the files that are missing from got, different, or extra.
func compareTrees(want, got map[string][]byte) []string {
	var problems []string

	for _, rel := range sortedKeys(want) {
		switch data, ok := got[rel]; {
		case !ok:
			problems = append(problems, "missing: "+rel)
		case !bytes.Equal(data, want[rel]):
			problems = append(problems, "differs: "+rel+": "+diffSummary(data, want[rel]))
		default:
		}
	}

	for _, rel := range sortedKeys(got) {
		if _, ok := want[rel]; !ok {
			problems = append(problems, "extra: "+rel)
		}
	}

	return problems
}
