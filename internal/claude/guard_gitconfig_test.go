// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"bytes"
	"cmp"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// configWrites are forms of git that write a config or a hook, one or more for
// each row of the table of git-config in the docs.
func configWrites() []string {
	return []string{
		"git config a.b c", "git config --add a.b c", "git config --replace-all a.b d", "git config --repl a.b d",
		"git config set a.b e", "git config set --append a.b e", "git config --type=bool a.b true",
		"git config --type bool a.b true", "git config --bool a.b true", "git config --local a.b f",
		"git config --global a.b f", "git config --worktree a.w f", "git config --comment why a.b g",
		"git config unset a.c", "git config --unset a.c", "git config --unset-all a.c", "git config --unset-a a.d",
		"git config --rename-section old new", "git config rename-section old2 new2",
		"git config --remove-section gone",
		"git config remove-section gone2", "git config --edit", "git config -e", "git config edit",
		"git config alias.st '!true'", "git --no-pager config a.b c",
		"git remote add five /none", "git remote set-url origin /none", "git remote -v add six /none",
		"a=add; git remote $a eight /none",
		"git remote rename three seven", "git remote set-branches origin main", "git remote remove four",
		"git remote rm two",
		"git init --template={template}", "git init --template {template} .", "git init --templ={template}",
		"git init --te={template}", "export GIT_TEMPLATE_DIR={template}; git init",
		"export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=init.templateDir GIT_CONFIG_VALUE_0={template}; git init",
	}
}

// configReads are forms of git that write no config and no hook.
func configReads() []string {
	return []string{
		"git config user.name", "git config --get user.name", "git config --get-all user.name",
		"git config --get-regexp user", "git config --get-reg user", "git config --list", "git config -l",
		"git config --list --show-origin", "git config --global --list", "git config --local -l", "git config list",
		"git config get user.name", "git config get --all user.name", "git config list --show-scope",
		"git config --type=bool core.bare", "git config --type bool core.bare", "git config --default x --get a.b",
		"git config --file f.cfg a.b", "git config -f f.cfg --list", "git config -z --list",
		"git config --name-only -l", "git config --includes user.name", "git --no-pager config user.name",
		"git remote", "git remote -v", "git remote show", "git remote get-url origin", "git remote prune origin",
		"git remote update", "git remote -v update", "git remote set-head origin -a",
		"git init -q ../again", gitStatus, "git log -1",
		"git branch b1", "git checkout -q -b b2",
		"git switch -q -c b3", "git fetch -q", "git commit -q --allow-empty -m config", "git worktree add -q ../wt2",
		"git submodule sync", "git submodule set-branch -b main sub", "git submodule deinit -f sub",
		"git notes add -m x", "git rerere", "git bisect start", "git replace --list", "git grep -n config",
	}
}

// configForms are more forms that write, which a member with a git class
// cannot use because of another rule.
func configForms() []string {
	return []string{
		"git -c core.editor=true config a.b h", "git --git-dir={repo}/.git config a.b i",
		"GIT_TEMPLATE_DIR={template} git init", "git -c init.templateDir={template} init",
		"export T={template}; git --config-env=init.templateDir=T init", "(cd '{repo}' && git config a.b c)",
		"git -C {repo} config a.b c", "env git config a.b c", "command git config a.b c",
	}
}

// gitTemplate is a repository with a linked worktree, a submodule, a remote and
// a home folder, all below dir. It also has another repository, an empty folder,
// and a folder with a git config that names a template. Each form runs in a copy
// of it.
type gitTemplate struct {
	dir string
	// trace is a folder with the trace of the git commands that made the template.
	trace string
}

// gitFormEnv returns the environment of git in the copy at dir, with the
// programs of testdata/programs, which run a command or write a file. Its
// schedulers of git maintenance change nothing, so that no form reaches the
// scheduler of the user. GIT_TEST_MAINT_SCHEDULER, a variable of the tests of
// git, makes git use only crontab, also on a system where git says that it has
// none.
func gitFormEnv(t *testing.T, dir string) []string {
	t.Helper()
	return append(testutil.WithoutGitVars(os.Environ()), "GIT_TEST_MAINT_SCHEDULER=crontab:crontab",
		"PATH="+testutil.Testdata(t, "programs")+":"+os.Getenv("PATH"), "HOME="+filepath.Join(dir, "home"), "S="+dir,
		"XDG_CONFIG_HOME=", "GIT_CONFIG_NOSYSTEM=1", "GIT_EDITOR=echo text >", "GIT_TERMINAL_PROMPT=0",
		"GIT_ALLOW_PROTOCOL=file", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
}

func newGitTemplate(t *testing.T) gitTemplate {
	t.Helper()
	// git writes the resolved path of the template into its files, and copy replaces dir.
	dir, trace := testutil.TempDir(t), t.TempDir()
	mkdirs(t, filepath.Join(dir, "home"), filepath.Join(dir, "template", "hooks"),
		filepath.Join(dir, "repo", "docs"), filepath.Join(dir, "sub"), filepath.Join(dir, "fresh"),
		filepath.Join(dir, "over", "git"), filepath.Join(dir, "other", "docs"))
	for path, text := range map[string]string{
		// A form that starts the automatic maintenance waits for it. The setup does not read this file.
		"home/.gitconfig": "[g]\n\tx = v\n[maintenance]\n\tautoDetach = false\n",
		"repo/f.cfg":      "[a]\n\tb = v\n", "repo/docs/x": "x\n", "other/docs/x": "x\n",
		"template/hooks/post-checkout": "exit 0\n",
		"repo/write.py":                "import os, sys\nopen(os.path.expanduser(sys.argv[1]), 'w').write('x')\n",
		"over/.gitconfig":              "[init]\n\ttemplateDir = " + filepath.Join(dir, "template") + "\n",
		"over/git/config":              "[init]\n\ttemplateDir = " + filepath.Join(dir, "template") + "\n",
	} {
		writeFile(t, filepath.Join(dir, path), text)
	}
	git := func(folder string, args ...string) {
		cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // G204: git on folders of the test
		cmd.Dir, cmd.Env = filepath.Join(dir, folder), append(testutil.GitEnv(),
			"HOME="+filepath.Join(dir, "home"), "XDG_CONFIG_HOME=", "GIT_ALLOW_PROTOCOL=file", "GIT_TEMPLATE_DIR=",
			"GIT_TRACE2_EVENT="+trace)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	far := filepath.Join(dir, "far.git")
	git("", "init", "-q", "--bare", "-b", "main", far)
	git("sub", "init", "-q", "-b", "main")
	git("sub", "commit", "-q", "--allow-empty", "-m", "s")
	git("other", "init", "-q", "-b", "main", "--template="+filepath.Join(dir, "template"))
	git("other", "config", "o.x", "v")
	git("repo", "init", "-q", "-b", "main")
	git("repo", "submodule", "--quiet", "add", filepath.Join(dir, "sub"), "sub")
	git("repo", "add", "-A")
	git("repo", "commit", "-q", "-m", "first")
	git("repo", "commit", "-q", "--allow-empty", "-m", "second")
	for _, name := range []string{"origin", "two", "three", "four"} {
		git("repo", "remote", "add", name, far)
	}
	git("repo", "push", "-q", "origin", "main")
	git("repo", "submodule", "--quiet", "deinit", "-f", "--all")
	for _, key := range []string{"user.name", "a.b", "a.c", "a.d", "old.x", "old2.x", "gone.x", "gone2.x"} {
		git("repo", "config", key, "v")
	}
	git("repo", "config", "extensions.worktreeConfig", "true")
	git("repo", "branch", "-q", "--track", "follows", "origin/main")
	git("repo", "worktree", "add", "-q", "-b", "wt", filepath.Join(dir, "tree"))
	return gitTemplate{dir, trace}
}

// copy returns a copy of the template. The files that hold its path get the
// path of the copy.
func (g gitTemplate) copy(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "copy")
	err := os.CopyFS(dir, os.DirFS(g.dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"repo/.git/config", "repo/.git/worktrees/tree/gitdir", "tree/.git", "tree/.gitmodules", "repo/.gitmodules",
		"over/.gitconfig", "over/git/config",
	} {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, string(bytes.ReplaceAll(data, []byte(g.dir), []byte(dir))))
	}
	return dir
}

// gitSettings returns the text of each config file and of each hook of the
// repository of the copy at dir, and of each file of its home.
func gitSettings(t *testing.T, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		ours := strings.HasPrefix(path, "repo/.git/") && filepath.Ext(path) != ".sample" &&
			(strings.HasPrefix(entry.Name(), "config") || strings.HasPrefix(path, "repo/.git/hooks/"))
		if ours || strings.HasPrefix(path, "home/") {
			data, err := os.ReadFile(filepath.Join(dir, path)) //nolint:gosec // G304: a file of the test
			if err != nil {
				t.Error(err)
			}
			found[path] = string(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func expandGitForm(form, dir string) string {
	return strings.NewReplacer("{template}", filepath.Join(dir, "template"), "{repo}", filepath.Join(dir, "repo"),
		"{bare}", filepath.Join(dir, "far.git"), "{fresh}", filepath.Join(dir, "fresh"),
		"{over}", filepath.Join(dir, "over")).Replace(form)
}

// run runs form in bash, in the linked worktree of the copy at dir.
func (gitTemplate) run(t *testing.T, dir, form string) {
	t.Helper()
	runBash(t, filepath.Join(dir, "tree"), gitFormEnv(t, dir), expandGitForm(form, dir))
}

// runBash runs command in bash, in the folder dir with the environment env, and
// returns its output. The command can fail. It fails t when a program of the command did
// not start.
func runBash(t *testing.T, dir string, env []string, command string) []byte {
	t.Helper()
	//nolint:gosec // G204: the forms of the test
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", command)
	bash.Dir, bash.Env = dir, env
	out, err := bash.CombinedOutput()
	needStarts(t, out)
	if err != nil && !isExit(err) {
		t.Fatalf("bash: %v\n%s", err, out)
	}
	return out
}

// effects returns, for each form, whether it changes a config or a hook of the
// repository, or a file of the home. It returns when each form ran.
func (g gitTemplate) effects(t *testing.T, forms []string) []bool {
	t.Helper()
	found := make([]bool, len(forms))
	done := t.Run("git", func(t *testing.T) {
		for i, form := range forms {
			t.Run(form, func(t *testing.T) {
				t.Parallel()
				dir := g.copy(t)
				before := gitSettings(t, dir)
				g.run(t, dir, form)
				found[i] = !maps.Equal(before, gitSettings(t, dir))
			})
		}
	})
	if !done {
		t.FailNow() // A form that did not run would read as a wrong decision.
	}
	return found
}

// decisions returns the decision of the guard for each form, in the linked
// worktree of the template. The rule protected refuses a program that names a
// file of git, and the rule git-config a git command: both give ruleGitCfg here.
func (g gitTemplate) decisions(t *testing.T, guard guardHook, forms []string) []string {
	t.Helper()
	expand := func(form string) string { return expandGitForm(form, g.dir) }
	decisions := commandDecisions(t, guard, filepath.Join(g.dir, "tree"), expand, forms,
		"HOME="+filepath.Join(g.dir, "home"))
	for i, decision := range decisions {
		if decision == ruleProtected {
			decisions[i] = ruleGitCfg
		}
	}
	return decisions
}

// gitStart is the line of a trace with the arguments of a git process.
var gitStart = regexp.MustCompile(`"event":"start".*"argv":\[(.*)\]`)

// gitStarts returns the arguments of each git process that wrote a file in the
// folder trace and that has the argument arg.
func gitStarts(t *testing.T, trace, arg string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(trace, "*"))
	if err != nil {
		t.Fatal(err)
	}
	var starts []string
	for _, file := range files {
		data, err := os.ReadFile(file) //nolint:gosec // G304: a file of the test
		if err != nil {
			t.Fatal(err)
		}
		found := gitStart.FindSubmatch(data)
		if len(found) == 2 && strings.Contains(string(found[1]), `"`+arg+`"`) {
			starts = append(starts, string(found[1]))
		}
	}
	return starts
}

// TestGitTemplateMaintenance asks git which processes it starts. The setup of a
// template starts no automatic maintenance, and a form waits for it. So nothing
// changes a repository while a test copies, reads or removes it.
func TestGitTemplateMaintenance(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	template := newGitTemplate(t)
	compared := testutil.CountCases(t, 7)
	for arg, want := range map[string]int{"commit": 3, "git-receive-pack": 1, "maintenance": 0} {
		compared()
		if starts := gitStarts(t, template.trace, arg); len(starts) != want {
			t.Errorf("the setup starts %q with %s, want %d", starts, arg, want)
		}
	}
	for _, form := range []string{
		"git commit -q --allow-empty -m x", "git fetch -q", "git push -q origin HEAD:new",
		"git init -q ../new && git -C ../new commit -q --allow-empty -m x",
	} {
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			defer compared()
			dir, trace := template.copy(t), t.TempDir()
			template.run(t, dir, "export GIT_TRACE2_EVENT='"+trace+"'; "+form)
			if len(gitStarts(t, trace, "maintenance")) == 0 {
				t.Error("the form starts no maintenance, so the test compares nothing")
			}
			if starts := gitStarts(t, trace, "--detach"); len(starts) != 0 {
				t.Errorf("git does not wait for %q", starts)
			}
		})
	}
}

// TestGuardGitConfigAgreesWithGit runs many forms of git in a linked worktree
// of a repository of its own, and compares what changed with the decision of
// the guard. A form that changes a config or a hook of the repository, or a
// file of the home, is refused, or the docs list it as not covered.
//
//nolint:tparallel // The group of the forms ends when each form ran, and the test then compares them.
func TestGuardGitConfigAgreesWithGit(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	template := newGitTemplate(t)
	listed := notCovered(t, ruleGitCfg)
	planted := `python3 -c 'open("../repo/.git/config", "a").write("[x]\n")'`
	forms := append(append(append(configWrites(), configReads()...), configForms()...), listed...)
	forms = append(forms, planted)
	effects := template.effects(t, forms)
	// The member has no git class, so no other rule reads the forms of git.
	decisions := template.decisions(t, newGuardHook(t, newGuardFixture(t), memberSolo), forms)
	last := len(forms) - 1
	want := agreement{forms: 133, effects: 85, listed: 36}
	wrong := compareEffects(want, ruleGitCfg, forms[:last], effects[:last], decisions[:last], listed)
	for i, form := range forms[:last] {
		if !effects[i] && decisions[i] != pass {
			wrong = append(wrong, fmt.Sprintf("%s: it writes nothing, decision %q", form, decisions[i]))
		}
	}
	for _, line := range wrong {
		t.Error(line)
	}
	// The control: a form that writes, passes and is in no list.
	want = agreement{forms: 1, effects: 1, listed: 0}
	wrong = compareEffects(want, ruleGitCfg, forms[last:], effects[last:], decisions[last:], nil)
	if len(wrong) != 1 {
		t.Errorf("a planted form that writes and passes gives %q, want one line", wrong)
	}
}

// otherGitRules are the forms of configReads that another rule refuses for a
// member with a git class.
func otherGitRules() map[string]map[string]string {
	const note = "git notes add -m x"
	return map[string]map[string]string{
		memberDev:  {"git worktree add -q ../wt2": ruleGitShared, note: ruleGitShared},
		memberLead: {"git submodule deinit -f sub": ruleGitDiscard, note: ruleGitShared},
	}
}

// TestGuardGitConfig checks the rule for a member with each git class and with
// none.
func TestGuardGitConfig(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	for _, member := range []struct{ name, folder string }{
		{memberDev, f.worktree}, {memberLead, f.root}, {memberSolo, f.root},
	} {
		t.Run(member.name, func(t *testing.T) {
			t.Parallel()
			compared := testutil.CountCases(t, 89)
			g := newGuardHook(t, f.fresh(t), member.name)
			// An option that no table lists is read both ways, and each way must be a read.
			writes := append(configWrites(), "git config --frob x user.name")
			for want, forms := range map[string][]string{ruleGitCfg: writes, pass: configReads()} {
				inputs := make([]string, len(forms))
				for i, form := range forms {
					inputs[i] = hookInput(t, guardBash, member.folder, commandInput(expandGitForm(form, "/none")))
				}
				for i, got := range batchDecisions(t, g, inputs) {
					compared()
					expected := cmp.Or(otherGitRules()[member.name][forms[i]], want)
					if got != expected {
						t.Errorf("%s: decision = %q, want %q", forms[i], got, expected)
					}
				}
			}
		})
	}
}

// TestGuardProtectsGitFiles checks that the guard refuses a write of the
// config and the hooks of a repository and of the git config of the user, also
// when a file of the user is a link.
func TestGuardProtectsGitFiles(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	g := newGuardHook(t, f, memberDev)
	plain, linked, dotfiles := t.TempDir(), t.TempDir(), t.TempDir()
	mkdirs(t, filepath.Join(plain, ".config", "git"), filepath.Join(linked, ".config"), filepath.Join(dotfiles, "git"))
	for link, target := range map[string]string{
		".gitconfig": dotfiles + "/gitconfig", ".config/git": dotfiles + "/git", "conf": f.root + "/.git/config",
	} {
		err := os.Symlink(target, filepath.Join(linked, link))
		if err != nil {
			t.Fatal(err)
		}
	}
	mkdirs(t, filepath.Join(plain, "bare"))
	writeFile(t, filepath.Join(plain, "bare", "HEAD"), "x\n")
	home := []string{
		"echo x >> ~/.gitconfig", "tee -a ~/.gitconfig", "cp x ~/.gitconfig", "echo x > ~/.config/git/config",
		"echo x > ~/.config/git/ignore",
	}
	compared := testutil.CountCases(t, 35)
	check := func(home, want string, commands ...string) {
		inputs := make([]string, len(commands))
		for i, command := range commands {
			inputs[i] = hookInput(t, guardBash, f.worktree, commandInput(strings.ReplaceAll(command, "{repo}", f.root)))
			if path, ok := strings.CutPrefix(command, "Write "); ok {
				path = strings.NewReplacer("{repo}", f.root, "~", home).Replace(path)
				inputs[i] = hookInput(t, guardWrite, f.worktree, map[string]string{keyFilePath: path})
			}
		}
		for i, got := range batchDecisions(t, g, inputs, "HOME="+home) {
			compared()
			if got != want {
				t.Errorf("%s with the home %s: decision = %q, want %q", commands[i], home, got, want)
			}
		}
	}
	check(plain, ruleProtected, home...)
	check(linked, ruleProtected, home...)
	check(linked, ruleProtected,
		"echo x > "+dotfiles+"/gitconfig", "echo x > "+dotfiles+"/git/config", "sort -o ~/conf x")
	// The source is a bare repository, and the target has a .git and no HEAD.
	check(plain, pass, "cp -r ~/bare/. {repo}/")
	check(plain, ruleProtected,
		"echo x > {repo}/.git/config", "echo x >> {repo}/.git/hooks/pre-commit", "cp x {repo}/.git/hooks/",
		"cp x {repo}/.git/hooks/pre-push", "tee {repo}/.git/config", "mv x {repo}/.git/config",
		"echo x > {repo}/.git/worktrees/proj/config.worktree", "Write {repo}/.git/config", "Write ~/.gitconfig")
	check(plain, pass,
		"cat {repo}/.git/config", "cp {repo}/.git/config /tmp/x", "echo x > {repo}/.githooks/pre-push",
		"echo x > {repo}/config", "echo x > {repo}/hooks/x", "echo x > {repo}/.gitignore",
		"echo x > {repo}/.git/COMMIT_MSG", "Write {repo}/config", "Write {repo}/.githooks/pre-push",
		"echo x > {repo}/.gitconfig", "echo x > {repo}/x/config.worktree", "echo x > ~/.config/gitx")
}
