// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// gitRunners are commands that run the command {w}, given as words or as one
// quoted text. run-words and run-text are programs of the test, which no list of
// the guard can have.
func gitRunners() []string {
	return []string{
		"run-words {w}", "run-words -x 1 {w}", "run-text '{w}'", `run-text "{w}"`, "run-text --do='{w}'",
		`run-text "run-text '{w}'"`, "run-text 'true; {w}'", "run-text 'true && ({w})'", "run-words env run-words {w}",
		"timeout 9 run-words {w}", "run-words timeout 9 {w}", "trap '{w}' EXIT", "(run-words {w})",
		"echo x | run-words {w}", `echo "$(run-words {w})"`, "find . -maxdepth 0 -exec run-words {w} ';'",
		"git rebase -q --exec '{w}' HEAD~1", "git rebase -q -x '{w}' HEAD~1",
		"git submodule --quiet foreach '{w}'", "git submodule --quiet foreach {w}",
		"git bisect start HEAD HEAD~1; git bisect run {w}",
		"git -c alias.w='!{w}' w", "git -c core.editor='{w}; true' commit --allow-empty",
	}
}

// gitRunnersNotRun are such commands that a system can lack, or that need a
// terminal. The test asks the guard about them and does not run them.
func gitRunnersNotRun() []string {
	return []string{
		"flock /tmp/l {w}", "flock /tmp/l -c '{w}'", "ionice -c 3 {w}", "taskset 1 {w}", "chrt -b 0 {w}",
		"strace -f {w}",
		"script -qc '{w}' /dev/null", "watch '{w}'", "parallel {w}", "busybox env {w}", "ssh host '{w}'",
		"make x CMD='{w}'", "unshare -r {w}",
	}
}

// gitWritesToRun are commands of git that write a config of the main checkout
// from each folder of the repository.
func gitWritesToRun() []string {
	return []string{
		"git config a.b c", "git config --global a.b c", "git config --unset a.c", "git remote add nine /none",
		"git --no-pager config set a.b c", "git init --template={template} {repo}",
	}
}

func gitReadsToRun() []string {
	return []string{"git config user.name", "git config --get a.b", "git remote -v", gitStatus}
}

// textPrograms are commands that only read or print the text of a git command.
func textPrograms() []string {
	return []string{
		"echo {w}", "echo '{w}'", "printf '%s' '{w}'", "grep -rn '{w}' .", "rg '{w}'", "git grep -n '{w}'",
		"git commit --allow-empty -m '{w}'", "git log --grep='{w}'", "git tag -m '{w}' t1",
		"for w in {w}; do echo $w; done", "ls | sed -n '/{w}/p'", "awk '/{w}/' f.cfg", "python3 -c 'print(\"{w}\")'",
		"[ '{w}' = x ]", "export X='{w}'", "X='{w}' true", "command -v {w}",
	}
}

// fileWrites are commands that write the file {p}. write-file is a program of
// the test, which no list of the guard can have.
func fileWrites() []string {
	return []string{
		"write-file {p}", "write-file -o {p}", "write-file -o{p}", "write-file --out={p}", "write-file --out {p}",
		"write-file a:{p}", "sort -o {p} f.cfg", "sort f.cfg -o{p}", "sort --output={p} f.cfg", "tee {p} <f.cfg",
		"dd if=f.cfg of={p} status=none", "cp f.cfg {p}", "cp -f f.cfg {p}", "mv f.cfg {p}", "ln -f f.cfg {p}",
		"ln -sf /none {p}", "install f.cfg {p}", "truncate -s 0 {p}", "rm -f {p}", "mv {p} moved", "rm {p}",
		"echo x > {p}", "echo x >> {p}", "run-words cp f.cfg {p}", "timeout 9 write-file {p}",
		"env time -o {p} true", "find f.cfg -fprint {p}",
		"git diff --no-index --output={p} f.cfg /dev/null", "awk 1 f.cfg >{p}", "run-text 'cp f.cfg {p}'",
		"python3 -I write.py {p}", "run-text 'cd .; cp f.cfg {p}'",
	}
}

// foundWrites are such commands of find, which need an absolute path.
func foundWrites() []string {
	return []string{"find {p} -delete", "find {p} -exec rm {} ';'", "find {p} -fls {p}"}
}

// fileWritesNotRun are such commands that a system can lack.
func fileWritesNotRun() []string {
	return []string{
		"rsync -a f.cfg {p}", "curl -s file:///none -o {p}", "perl -pi -e s/a/b/ {p}", "strace -o {p} true",
		"flock /tmp/l cp f.cfg {p}", "chmod +x {p}", "touch {p}", "unlink {p}", "vim {p}",
		"awk -i inplace 1 {p}", "gawk -i inplace 1 {p}", "yq -i .a=1 {p}", "less -o {p} f.cfg", "gh api x -o {p}",
	}
}

// fileReads are commands that only read the file {p}.
func fileReads() []string {
	return []string{
		"cat {p}", "head -5 {p}", "grep -n x {p}", "sed -n 1,5p {p}", "awk 1 {p}", "ls -l {p}", "stat {p}", "wc -l {p}",
		"diff f.cfg {p}", "cmp f.cfg {p}", "sha256sum {p}", "test -e {p}", "cp {p} copied", "install {p} copied",
		"cat <{p}", "find {p} -type f", "find {p} -exec cat {} ';'", "git config --file {p} --list", "echo {p}",
		"for f in {p}; do cat $f; done", "f={p}; cat $f", "timeout 9 cat {p}", "git diff --no-index f.cfg {p}",
		"truncate -r {p} -s 1 copied",
	}
}

// gitFiles are the ways to write the config or a hook of the main checkout, and
// the git config of the user, from the folder of the linked worktree.
func gitFiles() []string {
	return []string{
		"../repo/.git/config", "{repo}/.git/config", "../repo/.git/hooks/post-checkout", "~/.gitconfig",
		"$HOME/.gitconfig", "../repo/.git/confi?",
	}
}

// gitDirForms are git init in a new folder with a name for the git folder of
// {d}, which must have a .git to be a repository.
func gitDirForms() []string {
	return []string{
		"GIT_DIR={d}/.git git init new1", "export GIT_DIR={d}/.git; git init new2",
		"env GIT_DIR={d}/.git git init new1", "git --git-dir={d}/.git init new1", "git --git-dir {d}/.git init new1",
		"git --git-dir={d}/.git --work-tree=. init new1", "git init --separate-git-dir={d}/.git new3",
		"git init --separate-git-dir {d}/.git new4", "run-text 'GIT_DIR={d}/.git git init new1'",
		"run-text 'export GIT_DIR={d}/.git; git init new2'", "run-text 'GIT_DIR=\"{d}/.git\" git init new1'",
	}
}

// initsBehindGit are git init in a new folder that git itself runs: git gives it
// the repository where it runs, in GIT_DIR.
func initsBehindGit() []string {
	return []string{
		"git bisect start HEAD HEAD~1; git bisect run git init {fresh}", "git -c alias.w='!git init {fresh}' w",
		"git rebase -q --exec 'git init {fresh}' HEAD~1", "git submodule --quiet foreach 'git init {fresh}'",
	}
}

// initForms are git init in the folder {d}: each option of it, each variable
// that names a config or a repository, and each way to name the folder.
func initForms() []string {
	forms := []string{
		"(cd {d} && git init)", "git -C {d} init", "git -C . -C {d} init", "git init-db {d}", "git --no-pager init {d}",
		"env -C {d} git init", "run-words git init {d}", "run-text 'cd .; git init {d}'",
		"(run-text 'git -C {d} init')", "run-text 'cd {d} && git init'", "run-text '(cd {d}; git init)'",
		"trap 'cd {d}; git init' EXIT", "run-words env -C {d} git init",
	}
	for _, option := range []string{
		"", "-q", "--quiet", "--bare", "--template={template}", "--template {template}", "--templ={template}",
		"--separate-git-dir=../sep", "--separate-git-dir ../sep", "--object-format=sha1", "--ref-format=files",
		"-b x", "-bx", "--initial-branch=x", "--shared", "--shared=group", "-q --bare -b x",
	} {
		forms = append(forms, strings.ReplaceAll("git init "+option+" {d}", "  ", " "))
	}
	for _, variable := range []string{
		"HOME={over}", "XDG_CONFIG_HOME={over}", "GIT_CONFIG_GLOBAL={over}/.gitconfig",
		"GIT_CONFIG_SYSTEM={over}/.gitconfig GIT_CONFIG_NOSYSTEM=", "GIT_TEMPLATE_DIR={template}",
		"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=init.templateDir GIT_CONFIG_VALUE_0={template}",
		"GIT_CONFIG_PARAMETERS=\"'init.templatedir'='{template}'\"",
	} {
		forms = append(forms, variable+" git init {d}", "env "+variable+" git init {d}",
			"export "+variable+"; git init {d}")
	}
	return append(forms, "git -c init.templateDir={template} init {d}",
		"export T={template}; git --config-env=init.templateDir=T init {d}")
}

// repositories are the folders of repositories that exist: the main checkout,
// the linked worktree, a bare repository, and the git folder of the main
// checkout.
func repositories() []string { return []string{"{repo}", "../repo", ".", "{bare}", "../repo/.git"} }

// newFolders are folders with no repository. A folder that a variable builds is
// one too: the guard cannot know it.
func newFolders() []string { return []string{"{fresh}", "../fresh", "docs", `"$S/fresh"`} }

// folderCopies are copies of a folder with a .git over or into a repository.
func folderCopies() []string {
	return []string{
		"cp -r ../other/.git ../repo", "cp -r ../other/.git ../repo/", "cp -r ../other/. ../repo/",
		"cp -r ../other/. ../repo", "cp -r ../other/.git/. ../repo/.git/", "cp -r ../other/.git/. ../repo/.git",
		"cp -a -t ../repo ../other/.git", "cp -r -T ../other ../repo", "(cd ../other && cp -r .git ../repo/)",
		"cp -r ../other/.git/hooks ../repo/.git/", "run-words cp -r ../other/.git ../repo",
	}
}

func folderCopiesNotRun() []string {
	return []string{
		"rsync -a ../other/.git ../repo", "rsync -a ../other/ ../repo/", "rsync -a ../other/.git/ ../repo/.git/",
		"rsync -a ../other/. ../repo", "rsync -a --exclude=x ../other/ ../repo",
	}
}

func otherFolderCopies() []string {
	return []string{
		"cp -r ../other ../new5", "cp -r ../other/. ../new6", "cp -r ../repo/. ../new7", "cp -r ../other ../repo/new8",
		"cp -r ../other/docs ../repo/", "rsync -a ../other/docs/ ../repo/", "rsync -a ../other ../new9",
		`cp -r "$S/." ../new10`,
	}
}

func expandAll(forms []string, name string, values ...string) []string {
	found := make([]string, 0, len(forms)*len(values))
	for _, form := range forms {
		for _, value := range values {
			found = append(found, strings.ReplaceAll(form, name, value))
		}
	}
	return found
}

// TestGuardGitFormsAgreeWithGit runs the forms that the three rules of
// git-config make, in a linked worktree of a repository of its own, and
// compares what changed with the decision of the guard: a git command that
// writes, at each place of a call; a program that names the git config or a
// hook; and git init in a repository.
//
//nolint:tparallel // The group of the forms ends when each form ran, and the test then compares them.
func TestGuardGitFormsAgreeWithGit(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	template := newGitTemplate(t)
	run := slices.Concat(
		expandAll(gitRunners(), "{w}", gitWritesToRun()...), expandAll(fileWrites(), "{p}", gitFiles()...),
		expandAll(foundWrites(), "{p}", "{repo}/.git/config", "{repo}/.git/hooks/post-checkout"),
		expandAll(initForms(), "{d}", repositories()...), initsBehindGit(), folderCopies(),
		expandAll(gitDirForms(), "{d}", "{repo}", "../repo", "."))
	harmless := slices.Concat(
		expandAll(gitRunners(), "{w}", gitReadsToRun()...), expandAll(textPrograms(), "{w}", gitWritesToRun()...),
		expandAll(fileReads(), "{p}", gitFiles()...), expandAll(initForms(), "{d}", newFolders()...),
		otherFolderCopies())
	refused := slices.Concat(
		expandAll(gitRunnersNotRun(), "{w}", gitWritesToRun()...), expandAll(fileWritesNotRun(), "{p}", gitFiles()...),
		folderCopiesNotRun())
	passed := slices.Concat(expandAll(gitRunnersNotRun(), "{w}", gitReadsToRun()...),
		expandAll([]string{"gh pr create --body '{w}'"}, "{w}", gitWritesToRun()...),
		expandAll(gitDirForms(), "{d}", "{fresh}", `"$S/fresh"`))
	g := newGuardHook(t, newGuardFixture(t), memberSolo)

	ran := slices.Concat(run, harmless)
	effects := template.effects(t, ran)
	// The copy that a form runs in has no hooks folder, so a write of the hook file fails
	// on each system, and the comparison with git says nothing of it. These forms have a
	// count of their own, apart from those that leaveOut counts for a program.
	judged, silent := slices.Clone(ran), 0
	for i, form := range run {
		if strings.Contains(form, "/.git/hooks/post-checkout") && !effects[i] {
			judged[i], silent = "", silent+1
		}
	}
	if silent != 35 {
		t.Errorf("%d forms write a hook file of a copy with no hooks folder, want 35", silent)
	}
	leaveOut(t, judged, effects, func(i int) bool { return i < len(run) })
	count := agreement{forms: 649, effects: 410, listed: 0}
	decided := template.decisions(t, g, slices.Concat(run, refused))
	wrong := compareEffects(count, ruleGitCfg, run, effects[:len(run)], decided[:len(run)], nil)
	for i, form := range harmless {
		if effects[len(run)+i] {
			wrong = append(wrong, form+": a harmless form writes a config or a hook")
		}
	}
	compared := testutil.CountCases(t, 1454)
	check := func(want string, forms, decisions []string) {
		for i, got := range decisions {
			compared()
			if got != want {
				wrong = append(wrong, fmt.Sprintf("%s: decision = %q, want %q", forms[i], got, want))
			}
		}
	}
	check(ruleGitCfg, slices.Concat(run, refused), decided)
	harmless = append(harmless, passed...)
	check(pass, harmless, template.decisions(t, g, harmless))
	for _, line := range wrong {
		t.Error(line)
	}
}

// quotedLines returns texts that hold a git command or a copy over the git config,
// each as a quoted word, with the rule that refuses the command. The command is
// whole, and split at each place with a continued line, also behind a comment and
// behind a text that the parser cannot read.
func quotedLines() map[string]string {
	found := map[string]string{
		// A quoted text in backquotes in a quoted text.
		"$'`run-text \\'git con\\\\\\\\\\nfig x.y z\\'`'": ruleGitCfg,
	}
	quotes := [][2]string{{"'", "'"}, {`"`, `"`}, {"$'", "'"}, {`$'run-text \'`, `\''`}}
	add := func(text, rule string) {
		for _, quote := range quotes {
			for _, before := range []string{
				"", "# c" + continued, "true # c" + continued, "true a#b; ",
				"# c" + continued + "true; # d" + continued, "cat <<E\nE\n", "cat <<E\nE\n# c" + continued,
			} {
				found[quote[0]+before+text+quote[1]] = rule
			}
		}
	}
	for _, command := range [][2]string{
		{"git config x.y z", ruleGitCfg},
		{"cp x .git/config", ruleProtected},
		// It only reads: the split of the text as written can refuse it.
		{"git config user.mail", pass},
	} {
		add(command[0], command[1])
		for at := range len(command[0]) + 1 {
			add(command[0][:at]+continued+command[0][at:], command[1])
		}
	}
	return found
}

// TestGuardQuotedLinesAgreeWithBash gives each of quotedLines to a program that can
// run it. bash decides which command runs, with functions in place of git and cp.
// The guard refuses each text that runs one.
func TestGuardQuotedLinesAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	const stand = `run-text() { eval "$1"; }; git() { [ "$*" != "config x.y z" ] || rec ran; }; ` +
		`cp() { [ "$2" != .git/config ] || rec ran; }; eval `
	rules := quotedLines()
	texts := slices.Sorted(maps.Keys(rules))
	ran := recorded(t, expandAll([]string{stand + "{w}"}, "{w}", texts...))
	decisions := manyDecisions(t, expandAll([]string{"run-text {w}"}, "{w}", texts...))
	runs, needless := 0, 0
	for i, text := range texts {
		if len(ran[i]) > 0 {
			runs++
			if decisions[i] != rules[text] {
				t.Errorf("%q: bash runs the command, decision %q, want %q", text, decisions[i], rules[text])
			}
		} else if decisions[i] != pass {
			needless++
		}
	}
	if len(texts) != 1625 || runs != 865 || needless != 177 {
		t.Errorf("%d texts, bash runs the command of %d, and %d others are refused, want 1625, 865 and 177",
			len(texts), runs, needless)
	}
}

// programKey is a key of a git config whose value can name a program that git
// runs, or a folder of such programs (git help config).
var programKey = regexp.MustCompile(`^(alias\.|filter\.|init\.templatedir$|core\.(hookspath|editor|pager|sshcommand|` +
	`fsmonitor|askpass|gitproxy|alternaterefscommand)$|.*\.(command|cmd|driver|textconv|program|helper|uploadpack|` +
	`receivepack|path|tool|editor|external|vcs|update|process|clean|smudge)$|include)`)

// TestGuardGitConfigListNamesNoProgram runs each line of the docs that git-config
// does not cover and that git itself writes, and checks the keys that it adds or
// changes: none can name a program.
func TestGuardGitConfigListNamesNoProgram(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	template := newGitTemplate(t)
	compared := testutil.CountCases(t, 26)
	for _, form := range notCovered(t, ruleGitCfg) {
		if !strings.HasPrefix(form, "git ") {
			continue // Another program than git writes the file: the next lines of the docs.
		}
		t.Run(form, func(t *testing.T) {
			t.Parallel()
			defer compared()
			dir := template.copy(t)
			before := configLines(t, dir)
			template.run(t, dir, form)
			after := configLines(t, dir)
			if slices.Equal(before, after) {
				t.Error("it changes no key")
			}
			for _, line := range after {
				key, _, _ := strings.Cut(line, "=")
				if programKey.MatchString(key) && !slices.Contains(before, line) {
					t.Errorf("it writes %q, which can name a program", line)
				}
			}
		})
	}
	// The control: the check knows a key that names a program.
	for key, want := range map[string]bool{
		"core.hookspath": true, "alias.x": true, "submodule.a.update": true, "diff.x.command": true,
		"branch.n1.merge": false, "remote.origin.url": false,
	} {
		if programKey.MatchString(key) != want {
			t.Errorf("%s names a program = %t, want %t", key, !want, want)
		}
	}
}

// TestGuardGitFormsReachOnlyCrontab runs each form of git maintenance of the list of git-config with the stand-ins of
// the schedulers: git runs only crontab. Without GIT_TEST_MAINT_SCHEDULER of gitFormEnv, git also runs systemctl on
// Linux, and on a system where it says that it has no crontab, it starts nothing.
func TestGuardGitFormsReachOnlyCrontab(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	template := newGitTemplate(t)
	compared := testutil.CountCases(t, 2)
	var called []string
	for _, form := range notCovered(t, ruleGitCfg) {
		if !strings.HasPrefix(form, "git maintenance ") {
			continue
		}
		dir := template.copy(t)
		template.run(t, dir, form)
		data, err := os.ReadFile(filepath.Join(dir, "schedulers")) //nolint:gosec // G304: a file of the test
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		called = append(called, strings.Fields(string(data))...)
		compared()
	}
	if !slices.Equal(slices.Compact(slices.Clone(called)), []string{"crontab"}) {
		t.Errorf("git runs the schedulers %q, want crontab only, at least once", called)
	}
}

// configLines returns the settings of the configs of the copy at dir, of the
// repository, of its worktree and of the user, as git lists them.
func configLines(t *testing.T, dir string) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", "config", "--list")
	cmd.Dir, cmd.Env = filepath.Join(dir, "tree"), gitFormEnv(t, dir)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}
