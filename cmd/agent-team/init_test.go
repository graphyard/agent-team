// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	nextBuild   = "Next: agent-team build\n"
	projectText = "# The agent-team project of this repository. " +
		"Commit this file, agent-team.lock and .gitignore.\nschema: 2\n"
	ownFile    = project.DirName + "/project.yaml"
	ownLock    = project.DirName + "/agent-team.lock"
	ownIgnore  = project.DirName + "/.gitignore"
	schemaLine = "schema: 2\n"
)

// nextLine returns what the command line args writes to stderr when it ends well and
// has printed stdout.
func nextLine(stdout string, args ...string) string {
	if len(args) == 0 {
		return ""
	}
	switch args[0] {
	case nameLock, nameInit:
		return nextBuild
	case nameBuild:
		return "Next: agent-team start " + herdr.ShellQuote(strings.TrimSuffix(stdout, "\n")) + "\n"
	default:
		return ""
	}
}

// emptyRepo returns an empty git repository with the built-in library core.
func emptyRepo(t *testing.T, core fs.FS) fixture {
	t.Helper()
	f := fixture{root: t.TempDir(), cache: t.TempDir(), core: core}
	testutil.Git(t, f.root, "init", "-q")
	return f
}

// tree returns each path below root, but not those of git, with the content of a
// file, or with what a folder or a link is.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(strings.TrimPrefix(path, root), string(filepath.Separator))
		switch {
		case d.Name() == ".git" && d.IsDir():
			return filepath.SkipDir
		case d.Type().IsRegular():
			found[filepath.ToSlash(name)] = readFile(t, path)
		default:
			found[filepath.ToSlash(name)] = d.Type().String()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// initCase is a run of init. prepare changes the empty repository f and returns the
// folder below its root in which init runs.
type initCase struct {
	name    string
	prepare func(t *testing.T, f *fixture) string
	// err is the start of the error, with ROOT for the root of the repository; ""
	// is a run that ends well.
	err string
	// added names the files that the run adds, below the folder. It changes no other
	// file.
	added []string
}

// files is a prepare that writes the files of a map and stays in the root.
func files(content map[string]string) func(t *testing.T, f *fixture) string {
	return func(t *testing.T, f *fixture) string {
		t.Helper()
		for name, text := range content {
			write(t, filepath.Join(f.root, filepath.FromSlash(name)), text)
		}
		return ""
	}
}

// linked is a prepare that makes name a link to target.
func linked(name, target string) func(t *testing.T, f *fixture) string {
	return func(t *testing.T, f *fixture) string {
		t.Helper()
		write(t, filepath.Join(f.root, "other", "file"), "x\n")
		path := filepath.Join(f.root, filepath.FromSlash(name))
		err := os.MkdirAll(filepath.Dir(path), dirPerm)
		if err == nil {
			err = os.Symlink(target, path)
		}
		if err != nil {
			t.Fatal(err)
		}
		return ""
	}
}

// folder is a prepare that makes the folder name and runs init in from.
func folder(name, from string) func(t *testing.T, f *fixture) string {
	return func(t *testing.T, f *fixture) string {
		t.Helper()
		err := os.MkdirAll(filepath.Join(f.root, filepath.FromSlash(name)), dirPerm)
		if err != nil {
			t.Fatal(err)
		}
		return from
	}
}

// goodCases are the folders in which init ends well.
func goodCases() []initCase {
	all := []string{ownFile, ownLock, ownIgnore}
	return []initCase{
		{"an empty repository", files(nil), "", all},
		{"a linked worktree", func(t *testing.T, f *fixture) string {
			t.Helper()
			testutil.Git(t, f.root, "commit", "-q", "--allow-empty", "-m", "first")
			testutil.Git(t, f.root, "worktree", "add", "-q", "linked")
			return "linked"
		}, "", all},
		{"a nested repository", func(t *testing.T, f *fixture) string {
			t.Helper()
			testutil.Git(t, f.root, "init", "-q", "nested")
			return "nested"
		}, "", all},
		{"a folder with no project.yaml", folder(project.DirName, ""), "", all},
		{
			"a project with no lock file", files(map[string]string{ownFile: schemaLine}),
			"",
			[]string{ownLock, ownIgnore},
		},
		{
			"a temporary file of a run that ended early", files(map[string]string{ownFile + ".tmp-1": ""}),
			"", all,
		},
		{"a project and a lock file of another library", func(t *testing.T, f *fixture) string {
			t.Helper()
			write(t, f.inProject("project.yaml"), schemaLine)
			f.mustOK(t, nameLock)
			lock := readFile(t, f.inProject("agent-team.lock"))
			write(t, f.inProject("agent-team.lock"), strings.Replace(lock, "sha256:", "sha256:00", 1))
			return ""
		}, "", nil},
		{"a lock file with no project.yaml", func(t *testing.T, f *fixture) string {
			t.Helper()
			write(t, f.inProject("project.yaml"), schemaLine)
			f.mustOK(t, nameLock)
			remove(t, f.inProject("project.yaml"))
			return ""
		}, "", []string{ownFile}},
	}
}

// refusedCases are the folders in which init changes nothing.
func refusedCases() []initCase {
	const (
		changesNothing = ": init changes nothing here\n"
		noGit          = "init needs the root of a git repository, and git says: fatal: "
	)
	return []initCase{
		{
			"an empty project.yaml", files(map[string]string{ownFile: ""}),
			"ROOT/" + ownFile + " has no settings: write the line schema: 2 in it\n", nil,
		},
		{
			"a project.yaml that is not valid", files(map[string]string{ownFile: "bad: 1\n"}),
			"ROOT/" + ownFile + ": ", nil,
		},
		{"the folder is a link", linked(project.DirName, "other"), "ROOT/.agent-team is a link" + changesNothing, nil},
		{
			"the folder is a file", files(map[string]string{project.DirName: "x\n"}),
			"ROOT/.agent-team is no folder" + changesNothing, nil,
		},
		{
			"project.yaml is a link", linked(ownFile, "../other/file"),
			"ROOT/" + ownFile + " is a link" + changesNothing, nil,
		},
		{"project.yaml is a folder", folder(ownFile, ""), "ROOT/" + ownFile + " is no file" + changesNothing, nil},
		{
			"the lock file is a link to nothing", linked(ownLock, "nothing"),
			"ROOT/" + ownLock + " is a link" + changesNothing, nil,
		},
		{"the lock file is a folder", folder(ownLock, ""), "ROOT/" + ownLock + " is no file" + changesNothing, nil},
		{
			"a subfolder", folder("sub", "sub"),
			"this is a subfolder of the repository ROOT: run agent-team init there\n", nil,
		},
		{"a bare repository", func(t *testing.T, f *fixture) string {
			t.Helper()
			testutil.Git(t, f.root, "init", "-q", "--bare", "bare")
			return "bare"
		}, noGit, nil},
		{"the folder of git", func(*testing.T, *fixture) string { return ".git" }, noGit, nil},
		{"no repository", func(t *testing.T, f *fixture) string {
			t.Helper()
			f.root = t.TempDir()
			return ""
		}, noGit, nil},
		{"below a project", func(t *testing.T, f *fixture) string {
			t.Helper()
			write(t, f.inProject("project.yaml"), schemaLine)
			testutil.Git(t, f.root, "init", "-q", "nested")
			return "nested"
		}, "this folder is below the project ROOT, and its commands use that one. For a project of its own, " +
			"write .agent-team/project.yaml here with the line schema: 2, then run agent-team init\n", nil},
		{"a read-only folder", func(t *testing.T, f *fixture) string {
			t.Helper()
			skipRoot(t)
			chmod(t, f.root, 0o500, dirPerm)
			return ""
		}, "mkdir ROOT/.agent-team: permission denied\n", nil},
		{"a read-only .agent-team", func(t *testing.T, f *fixture) string {
			t.Helper()
			skipRoot(t)
			from := folder(project.DirName, "")(t, f)
			chmod(t, filepath.Join(f.root, project.DirName), 0o500, dirPerm)
			return from
		}, "ROOT/" + ownFile + ": open ", nil},
	}
}

// withAdded returns the files before, with the names that init adds in the folder
// from. A lock file has the content that is there after the run.
func withAdded(t *testing.T, before, after map[string]string, from string, added []string) map[string]string {
	t.Helper()
	want := maps.Clone(before)
	for _, name := range added {
		path := filepath.ToSlash(filepath.Join(from, name))
		switch name {
		case ownFile:
			want[path] = projectText
		case ownIgnore:
			want[path] = newIgnore
		default:
			want[path] = after[path]
			if !strings.Contains(after[path], "content_hash: ") {
				t.Errorf("%s is no lock file: %q", path, after[path])
			}
		}
		want[filepath.ToSlash(filepath.Dir(path))] = fs.ModeDir.String()
	}
	return want
}

// TestInit runs init two times in each folder, and compares each file before and
// after each run. The second run says the same and changes nothing.
func TestInit(t *testing.T) {
	t.Parallel()
	core := testutil.FixtureCore(t)
	compared := testutil.CountCases(t, 23)
	for _, c := range append(goodCases(), refusedCases()...) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := emptyRepo(t, core)
			from := c.prepare(t, &f)
			top := f.root
			f.root = filepath.Join(top, from)
			before := tree(t, top)
			checkInit(t, f.exec(nameInit), c.err, top)
			first := tree(t, top)
			if want := withAdded(t, before, first, from, c.added); !maps.Equal(first, want) {
				t.Errorf("the files are %v, want %v", first, want)
			}
			checkInit(t, f.exec(nameInit), c.err, top)
			if second := tree(t, top); !maps.Equal(second, first) {
				t.Errorf("the second run gives %v, want %v", second, first)
			}
		})
	}
}

// checkInit checks the outcome of a run of init below top: the error want, or the
// next command.
func checkInit(t *testing.T, r result, want, top string) {
	t.Helper()
	if want == "" {
		if r != (result{0, "", nextBuild}) {
			t.Errorf("%+v, want exit 0 and the next command", r)
		}
		return
	}
	resolved, err := filepath.EvalSymlinks(top)
	if err != nil {
		t.Fatal(err)
	}
	want = "agent-team: " + strings.ReplaceAll(want, "ROOT", top)
	// git gives the root with each link resolved.
	stderr := strings.ReplaceAll(r.stderr, "repository "+resolved, "repository "+top)
	if r.code != 1 || r.stdout != "" || !strings.HasPrefix(stderr, want) ||
		(strings.HasSuffix(want, "\n") && stderr != want) {
		t.Errorf("%+v, want exit 1 and %q", r, want)
	}
}

// TestInitKeepsIgnoreLines checks that the lines of a user stay in .gitignore.
func TestInitKeepsIgnoreLines(t *testing.T) {
	t.Parallel()
	f := emptyRepo(t, testutil.FixtureCore(t))
	write(t, f.inProject(".gitignore"), "/mine/\n")
	f.mustOK(t, nameInit)
	if got := readFile(t, f.inProject(".gitignore")); got != "/mine/\n"+newIgnore {
		t.Errorf(".gitignore is %q", got)
	}
}

// TestInitAfterFailedLock checks that project.yaml stays when the lock fails, and
// that the next run goes on.
func TestInitAfterFailedLock(t *testing.T) {
	t.Parallel()
	f := emptyRepo(t, testutil.FixtureCore(t))
	good := f.core
	broken := testutil.FixtureCore(t)
	testutil.AddSources(t, broken, "gone:\n  git: "+filepath.Join(t.TempDir(), "gone")+"\n  tested: v1.0.0\n")
	f.core = broken
	const end = "\nproject.yaml is there and the lock file is not: " +
		"correct the error, then run agent-team init again\n"
	for range 2 {
		r := f.exec(nameInit)
		if r.code != 1 || r.stdout != "" || !strings.HasPrefix(r.stderr, "agent-team: gone: ") ||
			!strings.HasSuffix(r.stderr, end) {
			t.Errorf("%+v, want the error of the lock and %q", r, end)
		}
		if got := readFile(t, f.inProject("project.yaml")); got != projectText {
			t.Errorf("project.yaml is %q", got)
		}
		wantAbsent(t, f.inProject("agent-team.lock"))
	}
	f.core = good
	f.mustOK(t, nameInit)
	readFile(t, f.inProject("agent-team.lock"))
}

// TestInitIgnoresGitDir checks that init reads the repository of its folder, also
// when GIT_DIR names one, as in a git hook.
func TestInitIgnoresGitDir(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	f := emptyRepo(t, testutil.FixtureCore(t))
	top := f.root
	folder("sub", "")(t, &f)
	t.Setenv("GIT_DIR", filepath.Join(top, ".git"))
	f.root = filepath.Join(top, "sub")
	checkInit(t, f.exec(nameInit), "this is a subfolder of the repository ROOT: run agent-team init there\n", top)
	wantAbsent(t, filepath.Join(f.root, project.DirName))
}

// TestInitNoGit checks the error when git is not on the PATH.
func TestInitNoGit(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	f := emptyRepo(t, testutil.FixtureCore(t))
	t.Setenv("PATH", t.TempDir())
	checkInit(t, f.exec(nameInit), "init needs the root of a git repository, and git says: exec: ", f.root)
	wantAbsent(t, filepath.Join(f.root, project.DirName))
}

// TestInitGitText checks that an error of git with more lines is one sentence. The
// program git here prints what git 2.53 says when the search stops at another file
// system, which a test cannot make.
func TestInitGitText(t *testing.T) {
	// Not parallel: t.Setenv changes the environment.
	f := fixture{root: t.TempDir()}
	bin := t.TempDir()
	const text = "fatal: not a git repository (or any parent up to mount point /mnt)\n" +
		"Stopping at filesystem boundary (GIT_DISCOVERY_ACROSS_FILESYSTEM not set)."
	program := filepath.Join(bin, "git")
	write(t, program, "#!/bin/sh\nprintf '%s\\n' '"+text+"' >&2\nexit 128\n")
	err := os.Chmod(program, 0o700) //nolint:gosec // G302: a program of the test
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	said := strings.TrimSuffix(strings.ReplaceAll(text, "\n", " "), ".")
	checkInit(t, f.exec(nameInit), "init needs the root of a git repository, and git says: "+said+
		". Go to your repository, or run git init first\n", f.root)
}

// TestInitTwoAtOnce checks that two runs at one time both end well and leave one
// good project, with no temporary file.
func TestInitTwoAtOnce(t *testing.T) {
	t.Parallel()
	const rounds = 5
	core, good := testutil.FixtureCore(t), 0
	for range rounds {
		f := emptyRepo(t, core)
		var runs [2]result
		var wg sync.WaitGroup
		for i := range runs {
			wg.Go(func() { runs[i] = f.exec(nameInit) })
		}
		wg.Wait()
		want := result{0, "", nextBuild}
		if runs[0] == want && runs[1] == want && len(tree(t, f.root)) == 5 &&
			readFile(t, f.inProject("project.yaml")) == projectText && f.mustOK(t, nameValidate) != "" {
			good++
		} else {
			t.Errorf("%+v, %v", runs, tree(t, f.root))
		}
	}
	if good != rounds {
		t.Errorf("%d of %d rounds ended well", good, rounds)
	}
}

// TestInitNoArgument checks that init takes no argument, and that nothing is
// written then.
func TestInitNoArgument(t *testing.T) {
	t.Parallel()
	f := emptyRepo(t, testutil.FixtureCore(t))
	want := result{2, "", "agent-team init: unexpected argument \"x\"\nusage: agent-team init\n"}
	if r := f.exec(nameInit, "x"); r != want {
		t.Errorf("%+v, want %+v", r, want)
	}
	wantAbsent(t, filepath.Join(f.root, project.DirName))
}

// TestFirstSteps goes from an empty repository to a built session with only the
// commands that the output names.
func TestFirstSteps(t *testing.T) {
	t.Parallel()
	f := emptyRepo(t, testutil.FixtureCore(t))
	line, steps := nameInit, []string{}
	for !strings.HasPrefix(line, nameStart) {
		steps = append(steps, line)
		if len(steps) > 3 {
			t.Fatalf("no step names start: %v", steps)
		}
		r := f.exec(strings.Fields(line)...)
		next, ok := strings.CutPrefix(r.stderr, "Next: agent-team ")
		if r.code != 0 || !ok || strings.Count(r.stderr, "\n") != 1 {
			t.Fatalf("%s: %+v, want the next command", line, r)
		}
		line = strings.TrimSuffix(next, "\n")
	}
	if got := strings.Join(steps, ", then "); got != "init, then build" {
		t.Errorf("the steps are %s", got)
	}
	dir := strings.Trim(strings.TrimPrefix(line, nameStart+" "), "'")
	readFile(t, filepath.Join(dir, "manifest.json"))
}

// TestNextStep checks both streams of lock and build, a path with a quote, and that
// a failed write of the next command changes no exit code.
func TestNextStep(t *testing.T) {
	t.Parallel()
	f := emptyRepo(t, testutil.FixtureCore(t))
	root := filepath.Join(f.root, "it's")
	testutil.Git(t, f.root, "init", "-q", root)
	f.root = root
	write(t, f.inProject("project.yaml"), schemaLine)
	if r := f.exec(nameLock); r != (result{0, "", nextBuild}) {
		t.Errorf("lock: %+v", r)
	}
	r := f.exec(nameBuild, idFlag, mySession)
	dir := f.inProject(filepath.Join("sessions", mySession))
	if want := (result{0, dir + "\n", nextLine(dir, nameBuild)}); r != want {
		t.Errorf("build: %+v, want %+v", r, want)
	}
	var stdout strings.Builder
	env := environment{dir: f.root, cacheDir: f.cache, core: f.core}
	code := run(t.Context(), []string{nameBuild}, &stdout, failWriter{}, env)
	if code != 0 || strings.Count(stdout.String(), "\n") != 1 {
		t.Errorf("build with no stderr: exit %d, stdout %q", code, stdout.String())
	}
}
