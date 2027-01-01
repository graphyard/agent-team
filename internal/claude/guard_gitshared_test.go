// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	ruleGitShared  = "git-shared"
	ruleGitDiscard = "git-discard"
	ruleGitPush    = "git-push"
	ruleGitStash   = "git-stash"

	branchOwn   = "task/" + taskOwn
	branchOther = "task/" + taskOther
)

// gitTop is a throwaway folder with a bare remote, a project with a worktree of
// the own task and one of another task, and a commit that no ref names.
type gitTop struct {
	top string
	// lost is the path of that commit below the git folder of the project.
	lost string
}

func (g gitTop) project() string { return filepath.Join(g.top, "proj") }

func (g gitTop) own() string { return filepath.Join(g.top, "work", treeOwn) }

func (g gitTop) other() string { return filepath.Join(g.top, "work", treeOther) }

// expand fills the placeholders of a form.
func (g gitTop) expand(form string) string {
	return strings.NewReplacer("{second}", g.other(), "{top}", g.top).Replace(form)
}

// gitTopEnv returns the environment for git in the folder top.
func gitTopEnv(top string) []string {
	return append(testutil.GitEnv(), "LC_ALL=C", "HOME="+top, "GIT_EDITOR=true", "GIT_PAGER=cat",
		"FILTER_BRANCH_SQUELCH_WARNING=1", "GIT_CEILING_DIRECTORIES="+filepath.Dir(top))
}

// gitRun runs git with args in the folder dir below top, with no terminal and no
// input. The run can fail. It returns what git prints, and fails t when a program
// of the run did not start.
func gitRun(t *testing.T, top, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...) //nolint:gosec // G204: the forms of the test
	cmd.Dir = dir
	cmd.Env = gitTopEnv(top)
	out, err := cmd.CombinedOutput()
	needStarts(t, out)
	return strings.TrimSpace(string(out)), err
}

// newGitTop makes a gitTop. The branch other is behind, so that a move to HEAD~1
// changes it. The branch stacked is on the last commit, so that a rebase that writes
// this commit again can move it. Both worktrees have a changed file, a new one and an ignored one.
func newGitTop(t *testing.T) gitTop {
	t.Helper()
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	g := gitTop{top: filepath.Join(top, "top")}
	proj := g.project()
	mkdirs(t, proj)
	testutil.Git(t, g.top, "init", "-q", "--template=", "--bare", "-b", "main", "origin.git")
	testutil.Git(t, proj, "init", "-q", "--template=", "-b", "main")
	for _, text := range []string{"0\n", "1\n", "2\n"} {
		writeFile(t, filepath.Join(proj, "f.txt"), text)
		writeFile(t, filepath.Join(proj, ".gitignore"), "*.log\n")
		testutil.Git(t, proj, "add", ".")
		testutil.Git(t, proj, "commit", "-q", "-m", "c")
	}
	testutil.Git(t, proj, "remote", "add", "origin", filepath.Join(g.top, "origin.git"))
	// Else git goes on in the background after a form ends.
	testutil.Git(t, proj, "config", "gc.autoDetach", "false")
	testutil.Git(t, proj, "config", "maintenance.autoDetach", "false")
	testutil.Git(t, proj, "push", "-q", "origin", "main")
	testutil.Git(t, proj, "branch", "other", "HEAD~2")
	testutil.Git(t, proj, "branch", "stacked")
	testutil.Git(t, proj, "tag", "t1")
	testutil.Git(t, proj, "notes", "add", "-m", "note", "HEAD")
	commit := testutil.Git(t, proj, "commit-tree", "-m", "lost", "HEAD^{tree}")
	g.lost = filepath.Join("objects", commit[:2], commit[2:])
	for _, tree := range []struct{ path, branch, brief string }{
		{treeOwn, branchOwn, briefDev}, {treeOther, branchOther, "brief-developer-2.md"},
	} {
		task, _, _ := strings.Cut(tree.path, "/")
		briefs := filepath.Join(g.top, "work", task, "briefs")
		path := filepath.Join(g.top, "work", tree.path)
		mkdirs(t, briefs, filepath.Dir(path))
		writeFile(t, filepath.Join(briefs, tree.brief), "x\n")
		testutil.Git(t, proj, "worktree", "add", "-q", "-b", tree.branch, path, "main")
		for name, text := range map[string]string{"f.txt": "changed\n", "new.txt": "new\n", "i.log": "ignored\n"} {
			writeFile(t, filepath.Join(path, name), text)
		}
	}
	return g
}

// clone returns a copy of g in the new folder top. The files that hold an
// absolute path get the new one.
func (g gitTop) clone(t *testing.T, top string) gitTop {
	t.Helper()
	err := os.CopyFS(top, os.DirFS(g.top))
	if err != nil {
		t.Fatal(err)
	}
	made := gitTop{top: top, lost: g.lost}
	links, err := filepath.Glob(filepath.Join(made.project(), ".git", "worktrees", "*", "gitdir"))
	if err != nil || len(links) != 2 {
		t.Fatalf("the worktrees of the copy: %q, %v", links, err)
	}
	links = append(links, filepath.Join(made.own(), ".git"), filepath.Join(made.other(), ".git"),
		filepath.Join(made.project(), ".git", "config"))
	for _, path := range links {
		data, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, strings.ReplaceAll(string(data), g.top+"/", top+"/"))
	}
	return made
}

// filesBelow returns the content of each file below dir, with its path from base.
func filesBelow(t *testing.T, base, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // G304, G122: a file of the test
		if err != nil {
			return err //nolint:wrapcheck // it names the path
		}
		name, err := filepath.Rel(base, path)
		found[name] = string(data)
		return err //nolint:wrapcheck // it names the path
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// shared returns what the worktrees of the project share: the refs but the
// branch of the own worktree and the remote branches, the reflogs of these refs,
// the commit that no ref names, the list of the worktrees, and the files of the
// other worktree and of the project.
func (g gitTop) shared(t *testing.T) map[string]string {
	t.Helper()
	dot := filepath.Join(g.project(), ".git")
	found := map[string]string{}
	add := func(kind, name, value string) {
		if strings.HasPrefix(name, "refs/") && name != "refs/heads/"+branchOwn &&
			!strings.HasPrefix(name, "refs/remotes/") {
			found[kind+" "+name] = value
		}
	}
	packed, err := os.ReadFile(filepath.Join(dot, "packed-refs")) //nolint:gosec // G304: a file of the test
	if err == nil {
		for line := range strings.Lines(string(packed)) {
			commit, name, _ := strings.Cut(strings.TrimSpace(line), " ")
			add("ref", name, commit)
		}
	}
	for name, value := range filesBelow(t, dot, filepath.Join(dot, "refs")) {
		add("ref", name, strings.TrimSpace(value))
	}
	for name, value := range filesBelow(t, filepath.Join(dot, "logs"), filepath.Join(dot, "logs", "refs")) {
		add("log", name, value)
	}
	for _, path := range []string{g.lost, "worktrees/repo", "worktrees/repo1"} {
		_, err := os.Stat(filepath.Join(dot, path))
		if err == nil {
			found[path] = "there"
		}
	}
	for _, tree := range []string{g.project(), g.other()} {
		for name, value := range treeFiles(t, tree) {
			found[tree[len(g.top):]+"/"+name] = value
		}
	}
	return found
}

// treeFiles returns the files of the worktree at path that the test looks at.
func treeFiles(t *testing.T, path string) map[string]string {
	t.Helper()
	found := map[string]string{}
	for _, name := range []string{"f.txt", "new.txt", "i.log"} {
		data, err := os.ReadFile(filepath.Join(path, name)) //nolint:gosec // G304: a file of the test
		if err == nil {
			found[name] = string(data)
		}
	}
	return found
}

// loses reports whether an entry of before is gone or changed. A log that only
// got longer is no change.
func loses(before, after map[string]string) bool {
	for name, value := range before {
		now, there := after[name]
		if !there || now != value && (!strings.HasPrefix(name, "log ") || !strings.HasPrefix(now, value)) {
			return true
		}
	}
	return false
}

// effectOfGit says whether a form changes something shared, and whether it
// throws away a change of its worktree.
type effectOfGit struct{ shares, discards bool }

// gitCount is what checkGitForms finds: the effects that some form has, and the
// counts of the refused forms in the own worktree and in the one of another task.
type gitCount struct {
	some    effectOfGit
	refused string
}

// gitCommands are the commands whose decision depends on their form. Each line
// has the command, the count of its forms, the effects that some form has, the
// counts of the forms that the guard refuses in the own worktree and in the one of
// another task, the words that can come first, and the lists of operands. "-" stands for none. The
// options of gc have no --detach, because no test can wait for its effect.
const gitCommands = `
branch           | 216 | shares          | 27/27   | - | -, other, other HEAD~1
tag              | 189 | shares          | 18/18   | - | -, t1, t1 HEAD~1
checkout         | 212 | shares discards | 4/126   | - | -, HEAD~1, f.txt, .
switch           | 114 | shares discards | 15/24   | - | -, other, HEAD~1
fetch | 576 | shares | 312/312 | - | -, origin, origin main:other, . HEAD:refs/heads/other, --tags origin, -f origin
pull             | 303 | shares          | 196/196 | - | -, origin main:other, . HEAD:refs/heads/other
rebase           | 364 | shares          | 100/100 | - | HEAD~1, HEAD~1 other, --signoff HEAD~1, other
reset            | 105 | discards        | 0/12    | - | -, HEAD~1, f.txt
restore          | 132 | discards        | 0/123   | - | -, f.txt, .
rm               | 63  | discards        | 0/48    | - | -, f.txt, .
clean            | 57  | discards        | 9/48    | - | -, f.txt, .
checkout-index   | 87  | discards        | 0/9     | - | -, f.txt, .
read-tree        | 105 | discards        | 0/41    | - | -, HEAD~1, -u --reset HEAD~1
worktree         | 504 | shares | 441/441 | add, list, lock, move, prune, remove, repair, unlock | -, {second}, x1 other
symbolic-ref     | 42  | shares          | 32/32   | - | -, HEAD, refs/heads/other refs/heads/main
replace          | 66  | -               | 51/51   | - | -, HEAD, HEAD HEAD~1
reflog           | 420 | shares          | 180/180 | -, delete, drop, exists, expire, list, show | -, main, main@{0}
refs             | 510 | -               | 204/204 | exists, list, migrate, optimize, verify | -, refs/heads/other
notes            | 368 | shares          | 256/256 | -, add, append, copy, list, prune, remove, show | -, HEAD
multi-pack-index | 36  | -               | 27/27   | expire, repack, verify, write | -
sparse-checkout  | 15  | -               | 0/12    | disable, init, list, reapply, set | -, f.txt, .
submodule        | 660 | -               | 0/147   | -, deinit, init, status, update | -, f.txt, .
bisect           | 42  | -               | 0/0 | log, reset, start | -, HEAD HEAD~1
update-ref       | 42  | shares          | 42/42   | - | -, refs/heads/other, refs/heads/other HEAD~1
gc               | 20  | shares          | 20/20   | - | -
prune            | 13  | shares          | 13/13   | - | -
repack           | 66  | -               | 66/66   | - | -
`

// tableRows returns the cells of each line of table that has some, and fails
// when a line has not the given number of cells.
func tableRows(t *testing.T, table string, cells int) [][]string {
	t.Helper()
	var rows [][]string
	for line := range strings.Lines(table) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		row := strings.Split(line, "|")
		if len(row) != cells {
			t.Fatalf("the line %q has %d cells, want %d", line, len(row), cells)
		}
		for i := range row {
			row[i] = strings.TrimSpace(row[i])
		}
		rows = append(rows, row)
	}
	return rows
}

// listCell returns the entries of a cell. "-" is the empty entry.
func listCell(cell string) []string {
	entries := strings.Split(cell, ", ")
	for i, entry := range entries {
		entries[i] = strings.TrimPrefix(entry, "- ")
		if entry == "-" {
			entries[i] = ""
		}
	}
	return entries
}

// spellingsOf returns the whole option and, for a long one, its short forms
// without up to cut letters, each one with a value when the option takes one.
func spellingsOf(option string, cut int) []string {
	whole, value := strings.CutSuffix(option, "=")
	if !strings.HasPrefix(whole, "--") {
		if value {
			whole += " other"
		}
		return []string{whole}
	}
	found := make([]string, 0, len(whole))
	for end := len(whole); end >= max(len("--x"), len(whole)-cut); end-- {
		spelling := whole[:end]
		if value {
			spelling += "=other"
		}
		found = append(found, spelling)
	}
	return found
}

// gitFormsOf returns the forms of the git command name: each of options, each
// long one also without its last letter, behind each of verbs and with each list
// of operands.
func gitFormsOf(name string, options, verbs, operandLists []string) []string {
	forms := make([]string, 1, 1+2*len(options))
	for _, option := range options {
		forms = append(forms, spellingsOf(option, 1)...)
	}
	return gitForms(name, forms, verbs, operandLists)
}

// gitForms returns the git command name with each of the option texts behind each
// of verbs and with each list of operands.
func gitForms(name string, forms, verbs, operandLists []string) []string {
	found := make([]string, 0, len(verbs)*len(forms)*len(operandLists))
	for _, verb := range verbs {
		for _, option := range forms {
			for _, operands := range operandLists {
				words := strings.Fields(strings.Join([]string{"git", name, verb, option, operands}, " "))
				found = append(found, strings.Join(words, " "))
			}
		}
	}
	return found
}

// passesByDecision reports whether the docs list form as one that passes, also
// when it removes a merged branch, puts a changed file into a merge, or writes its
// output over a file.
func passesByDecision(form string) bool {
	words := strings.Fields(form)
	for _, word := range words[min(2, len(words)):] {
		switch words[1] {
		case "branch":
			if word == "-d" || strings.HasPrefix(word, "--delet") {
				return true
			}
		case "checkout", "switch":
			if word == "-m" || strings.HasPrefix(word, "--merg") {
				return true
			}
		case "archive", "interpret-trailers":
			if word == "-o" || strings.HasPrefix(word, "--in-plac") {
				return true
			}
		default:
			if strings.HasPrefix(word, "--autostas") {
				return true
			}
		}
	}
	return false
}

// gitEffect runs form in the own worktree of a copy of g, and returns whether it
// changed something shared, and whether it threw away a change of the worktree.
func gitEffect(t *testing.T, g gitTop, top, form string) effectOfGit {
	t.Helper()
	made := g.clone(t, top)
	before, files := made.shared(t), treeFiles(t, made.own())
	if strings.HasPrefix(form, "git rebase") {
		// A rebase does not start with a changed file. The commit has this text.
		writeFile(t, filepath.Join(made.own(), "f.txt"), "2\n")
		delete(files, "f.txt")
	}
	if strings.HasPrefix(form, "git multi-pack-index") {
		// git 2.53 crashes when the folder of --object-dir=other does not exist.
		mkdirs(t, filepath.Join(made.own(), "other"))
	}
	out, err := gitRun(t, top, made.own(), strings.Fields(made.expand(form))[1:]...)
	if err != nil && !isExit(err) {
		t.Fatalf("%s: %v\n%s", form, err, out)
	}
	found := effectOfGit{
		shares: loses(before, made.shared(t)), discards: loses(files, treeFiles(t, made.own())),
	}
	err = os.RemoveAll(top)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// checkEffect fails when form changes something shared and own, its decision in the
// own worktree, is pass. It also fails when form has any effect and other, its
// decision in the worktree of another task, is pass.
func checkEffect(t *testing.T, form string, found effectOfGit, own, other string) {
	t.Helper()
	if found.shares && own == pass {
		t.Errorf("%s: it changes something shared, and passes", form)
	}
	if found != (effectOfGit{}) && other == pass {
		t.Errorf("%s: %+v, and it passes in the worktree of another task", form, found)
	}
}

// checkGitForms compares the decision for each of forms with what git does, and
// returns the gitCount. A form that changes something shared is
// refused. One that throws away a change is refused in the worktree of another
// task, and git-discard never refuses it in the own one.
func checkGitForms(t *testing.T, g gitTop, forms []string) gitCount {
	t.Helper()
	guard := layoutGuard(t, g.top, memberDev)
	own := commandDecisions(t, guard, g.own(), g.expand, forms)
	other := commandDecisions(t, guard, g.other(), g.expand, forms)
	dir := t.TempDir()
	var some effectOfGit
	refusedOwn, refusedOther := 0, 0
	for i, form := range forms {
		if own[i] != pass {
			refusedOwn++
		}
		if other[i] != pass {
			refusedOther++
		}
		found := gitEffect(t, g, filepath.Join(dir, "top"), form)
		if own[i] == ruleGitDiscard {
			t.Errorf("%s: the rule %s refuses it in the own worktree", form, own[i])
		}
		if passesByDecision(form) && own[i] == pass {
			continue
		}
		some.shares, some.discards = some.shares || found.shares, some.discards || found.discards
		checkEffect(t, form, found, own[i], other[i])
	}
	return gitCount{some, fmt.Sprintf("%d/%d", refusedOwn, refusedOther)}
}

// TestGuardGitSharedAgreesWithGit runs each git command whose decision depends on
// its form with each option of its help, in a throwaway copy of a repository.
// It checks the rules git-shared and git-discard.
func TestGuardGitSharedAgreesWithGit(t *testing.T) {
	t.Parallel()
	options := recordedOptions(t, "git.json")
	g := newGitTop(t)
	compared := testutil.CountCases(t, 27)
	for _, row := range tableRows(t, gitCommands, 6) {
		name, runs, effects, refusals := row[0], row[1], row[2], row[3]
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if _, ok := options[name]; !ok {
				t.Fatalf("no options of git %s are recorded", name)
			}
			forms := gitFormsOf(name, options[name], listCell(row[4]), listCell(row[5]))
			got := checkGitForms(t, g, forms)
			want := effectOfGit{strings.Contains(effects, "shares"), strings.Contains(effects, "discards")}
			if strconv.Itoa(len(forms)) != runs || got.some != want {
				t.Errorf("%d runs with %+v, want %s with %+v", len(forms), got.some, runs, want)
			}
			if got.refused != refusals {
				t.Errorf("git %s: refused %s, want %s", name, got.refused, refusals)
			}
		})
	}
}

// optionForm is a git command with no option, with a long option, and with each
// short form of this option.
type optionForm struct {
	plain, whole string
	short        []string
}

// optionForms returns an optionForm for each long option of options, in each command
// that the line row of gitCommands makes with it.
func optionForms(row, options []string) []optionForm {
	forms := func(option string) []string {
		return gitForms(row[0], []string{option}, listCell(row[4]), listCell(row[5]))
	}
	plain := forms("")
	found := make([]optionForm, 0, len(options)*len(plain))
	for _, option := range options {
		if !strings.HasPrefix(option, "--") {
			continue
		}
		spellings := spellingsOf(option, len(option))
		first := len(found)
		for i, whole := range forms(spellings[0]) {
			found = append(found, optionForm{plain: plain[i], whole: whole})
		}
		for _, spelling := range spellings[1:] {
			for i, short := range forms(spelling) {
				found[first+i].short = append(found[first+i].short, short)
			}
		}
	}
	return found
}

// shortDecisions are the short forms that the guard passes, and the count of the
// short forms whose whole option makes the guard refuse.
type shortDecisions struct {
	passing  []string
	compared int
}

// decideShortForms gives forms to the guard in the folder cwd. A short form counts
// when the guard refuses the whole option and passes the command without it.
func decideShortForms(t *testing.T, g gitTop, cwd string, forms []optionForm) shortDecisions {
	t.Helper()
	guard := layoutGuard(t, g.top, memberDev)
	plain, whole := make([]string, len(forms)), make([]string, len(forms))
	for i, form := range forms {
		plain[i], whole[i] = form.plain, form.whole
	}
	withNone := commandDecisions(t, guard, cwd, g.expand, plain)
	withWhole := commandDecisions(t, guard, cwd, g.expand, whole)
	short := make([]string, 0, len(forms))
	for i, form := range forms {
		if withNone[i] == pass && withWhole[i] != pass {
			short = append(short, form.short...)
		}
	}
	found := shortDecisions{compared: len(short)}
	for i, decision := range commandDecisions(t, guard, cwd, g.expand, short) {
		if decision == pass {
			found.passing = append(found.passing, short[i])
		}
	}
	return found
}

// TestGuardGitReadsShortOptions gives the guard each short form of each long option
// that makes it refuse a git command. The guard refuses the short form too, or git
// shows that the short form does no harm, for example because it is another option.
func TestGuardGitReadsShortOptions(t *testing.T) {
	t.Parallel()
	options := recordedOptions(t, "git.json")
	g := newGitTop(t)
	rows := tableRows(t, gitCommands, 6)
	forms := make([]optionForm, 0, len(rows))
	for _, row := range rows {
		forms = append(forms, optionForms(row, options[row[0]])...)
	}
	top := filepath.Join(t.TempDir(), "top")
	own, other := decideShortForms(t, g, g.own(), forms), decideShortForms(t, g, g.other(), forms)
	for _, form := range own.passing {
		checkEffect(t, form, gitEffect(t, g, top, form), pass, ruleGitShared)
	}
	for _, form := range other.passing {
		checkEffect(t, form, gitEffect(t, g, top, form), ruleGitShared, pass)
	}
	compared, ran := own.compared+other.compared, len(own.passing)+len(other.passing)
	if compared != 676 || ran != 30 {
		t.Errorf("compared %d short forms and ran %d of them, want 676 and 30", compared, ran)
	}
}

// gitPlaces are the limits of an own worktree and of a throwaway repository. Each
// line has the member, the folders, the command and the decision. {own} and
// {others} are the branches of the two tasks.
const gitPlaces = `
developer | own, own/sub | git reset --hard | pass
developer | own | git branch -f other HEAD~1 | git-shared
developer | own | git pushit | git-shared
lead | project | R="origin main"; git push $R | pass
lead | project | R="origin :other"; git push $R | git-force
lead | project | R="--delete origin other"; git push $R | git-force
lead | project | R=-d; git push $R origin other | git-force
lead | project | R="-f origin main"; git push $R | git-force
developer | own | git no-such-command | git-shared
developer | own | git send-pack {top}/origin.git +HEAD:refs/heads/main | git-shared
developer | own | git-send-pack {top}/origin.git +HEAD:refs/heads/main | git-form
developer | other | git reset --hard | git-discard
developer | other | git restore -S -W f.txt | git-discard
developer | other | git checkout-index -f --prefix={top}/x/ f.txt | pass
developer | other | git checkout HEAD~1 gone.txt | git-discard
developer | other | git checkout -- gone.txt | git-discard
developer | other | git checkout "$f" | git-discard
developer | other | git checkout '*.txt' | git-discard
developer | other | git checkout :/ | git-discard
developer | other | git checkout -b x1 "$start" | pass
developer | other | git submodule --quiet deinit -f . | git-discard
developer | own | git fetch origin "$r" | git-shared
developer | other | git status | pass
developer | other | git fetch | pass
reviewer | own | git reset --hard | git-discard
lead | own, project | git reset --hard | git-discard
solo | project | git reset --hard | pass
solo | project | git-upload-pack . | pass
solo | project | git update-ref refs/heads/other HEAD~1 | pass

developer | own | git rebase HEAD~1 | pass
developer | own | git rebase origin/main {own} | pass
developer | own | git rebase --onto origin/main HEAD~1 {own} | pass
developer | own | git rebase origin/main {others} | git-shared
developer | own | git rebase origin/main main | git-shared
developer | own | git rebase --root main | git-shared
developer | own | git rebase origin/main "$b" | git-shared
developer | other | git rebase origin/main {own} | git-shared
developer | other | git rebase origin/main {others} | git-shared
developer | scratch | git rebase origin/main main | pass

lead | project | git -C {top}/scratch update-ref refs/heads/other HEAD | pass
lead | project | git -C {top}/scratch reset --hard | pass
lead | project | git -C {top}/scratch send-pack {top}/origin.git HEAD:refs/heads/main | git-shared
lead | project | git -C {top}/scratch send-pack {top}/origin.git :refs/heads/other | git-shared
lead | project | git -C /nowhere/repo update-ref refs/heads/other HEAD | git-shared
lead | project | git -C /nowhere/repo reset --hard | git-discard
lead | project | git -C /nowhere/repo status | pass

developer | scratch | git update-ref refs/heads/other HEAD | pass
developer | scratch | git gc | pass
developer | scratch | git branch -f other HEAD | pass
developer | scratch | git tag -d t1 | pass
developer | scratch | git worktree add x1 | pass
developer | scratch | git reflog expire --all | pass
developer | scratch | git reset --hard | pass
developer | clone, away | git reset --hard | git-folder
developer | probes | git status | pass
developer | probes | git reset --hard | git-discard
developer | probes | git rebase main {own} | git-shared
lead | project | git -C {clone} update-ref refs/heads/other HEAD | git-shared
lead | project | git -C {away} update-ref refs/heads/other HEAD | git-shared
lead | project | git -C {clone} reset --hard | git-discard
lead | project | git -C {away} reset --hard | git-discard
developer | linked, link | git update-ref refs/heads/other HEAD | git-shared
developer | linked, link | git gc | git-shared
developer | linked, link | git branch -f other HEAD | git-shared
developer | linked, link | git tag -d t1 | git-shared
developer | linked, link | git worktree add x1 | git-shared
developer | linked, link | git reflog expire --all | git-shared
developer | linked, link | git reset --hard | git-discard

developer | scratch | git send-pack {top}/origin.git +HEAD:refs/heads/main | git-shared
developer | scratch | git send-pack {top}/proj +HEAD:refs/heads/other | git-shared
developer | scratch | git http-push http://example.invalid/x HEAD:main | git-shared
developer | scratch | git pushit | git-shared
developer | scratch | git no-such-command | git-shared
developer | scratch | git push origin main | git-push
developer | scratch | git stash | git-stash
developer | scratch | git branch -D other | git-force
`

// TestGuardThrowawayRepository checks which folder is an own worktree and which
// is a throwaway repository, and the texts of gitTextLimits. No command of a case
// runs.
func TestGuardThrowawayRepository(t *testing.T) {
	t.Parallel()
	g := newGitTop(t)
	scratch, linked := filepath.Join(g.top, "scratch"), filepath.Join(g.top, "linked")
	link := filepath.Join(g.top, "link")
	testutil.Git(t, g.top, "clone", "-q", "origin.git", scratch)
	testutil.Git(t, scratch, "config", "alias.pushit", "push --force origin")
	testutil.Git(t, g.project(), "worktree", "add", "-q", "--detach", linked)
	mkdirs(t, link, filepath.Join(g.own(), "sub"))
	// Two clones in the work root, and one that is in no folder of the rules. Git runs
	// in the probe folder, but a clone there is no worktree of the task.
	outputs := filepath.Join(filepath.Dir(filepath.Dir(g.own())), "outputs")
	clone := filepath.Join(outputs, "data-developer", "clone")
	probes := filepath.Join(outputs, "probes-developer", "clone")
	//nolint:usetesting // t.TempDir is in a temporary folder of the guard, and this clone must not be.
	away, err := os.MkdirTemp("/var/tmp", "guard-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		failed := os.RemoveAll(away)
		if failed != nil {
			t.Error(failed)
		}
	})
	for _, path := range []string{clone, probes, away} {
		testutil.Git(t, g.top, "clone", "-q", "origin.git", path)
	}
	err = os.Symlink(filepath.Join(g.project(), ".git"), filepath.Join(link, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	folders := map[string]string{
		"own": g.own(), "own/sub": filepath.Join(g.own(), "sub"), "other": g.other(), "project": g.project(),
		"scratch": scratch, "linked": linked, "link": link,
		"clone": clone, "probes": probes, "away": away,
	}
	guards := map[string]guardHook{}
	for _, member := range []string{memberDev, memberRev, memberLead, memberSolo} {
		guards[member] = layoutGuard(t, g.top, member)
	}
	expand := func(command string) string {
		return strings.NewReplacer("{own}", branchOwn, "{others}", branchOther, "{clone}", clone, "{away}", away).
			Replace(g.expand(command))
	}
	compared := testutil.CountCases(t, 104)
	for _, row := range tableRows(t, gitPlaces+gitTextLimits, 4) {
		member, command, want := row[0], row[2], row[3]
		for _, name := range listCell(row[1]) {
			folder, ok := folders[name]
			if !ok {
				t.Fatalf("no folder %q", name)
			}
			got := commandDecisions(t, guards[member], folder, expand, []string{command})[0]
			compared()
			if got != want {
				t.Errorf("%s in %s: %s: decision = %q, want %q", member, name, command, got, want)
			}
		}
	}
}

// pushRefs are the refspecs of the push test, each with the count of its 62 forms
// that the guard refuses, and whether one form removes a branch. The remote has
// the branches main, other and gone, and the local side has no gone. $r is
// :other, $e is empty and $o is other.
const pushRefs = `
- | 12 | true
origin | 12 | true
origin other | 12 | true
origin main:other | 12 | false
origin : | 12 | true
origin :other | 62 | true
origin :refs/heads/other | 62 | true
origin main :other | 62 | true
origin +:other | 62 | true
origin HEAD:refs/heads/new | 12 | false
origin "$r" | 62 | true
origin "${e}other" | 62 | true
origin "main:$o" | 12 | false
`

// remoteHeads returns the branches of the remote of g, each with its commit.
func (g gitTop) remoteHeads(t *testing.T) map[string]string {
	t.Helper()
	remote := filepath.Join(g.top, "origin.git")
	return filesBelow(t, remote, filepath.Join(remote, "refs", "heads"))
}

// pushRemoves runs form in a copy of g in the new folder top, and reports
// whether a branch of the remote is gone.
func pushRemoves(t *testing.T, g gitTop, top, form string) bool {
	t.Helper()
	made := g.clone(t, top)
	before := made.remoteHeads(t)
	if len(before) != 3 {
		t.Fatalf("the remote has %d branches, want 3", len(before))
	}
	form = strings.NewReplacer(`"$r"`, ":other", `"${e}other"`, "other", `"main:$o"`, "main:other").Replace(form)
	out, err := gitRun(t, top, made.project(), strings.Fields(form)[1:]...)
	if err != nil && !isExit(err) {
		t.Fatalf("%s: %v\n%s", form, err, out)
	}
	after := made.remoteHeads(t)
	err = os.RemoveAll(top)
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(slices.Collect(maps.Keys(before)), func(name string) bool {
		_, there := after[name]
		return !there
	})
}

// TestGuardPushRemovesNoRef runs git push with each option of its help and each
// refspec against a throwaway remote. The lead is refused each push that removes
// a branch.
func TestGuardPushRemovesNoRef(t *testing.T) {
	t.Parallel()
	g := newGitTop(t)
	testutil.Git(t, g.project(), "push", "-q", "origin", "main:gone", "other")
	options := recordedOptions(t, "git.json")["push"]
	guard := layoutGuard(t, g.top, memberLead)
	compared := testutil.CountCases(t, 806)
	for _, row := range tableRows(t, pushRefs, 3) {
		t.Run(row[0], func(t *testing.T) {
			t.Parallel()
			forms := gitFormsOf("push", options, []string{""}, listCell(row[0]))
			decisions := commandDecisions(t, guard, g.project(), strings.TrimSpace, forms)
			dir := t.TempDir()
			refused, some := 0, false
			for i, form := range forms {
				compared()
				removes := pushRemoves(t, g, filepath.Join(dir, "top"), form)
				some = some || removes
				if decisions[i] != pass {
					refused++
				} else if removes {
					t.Errorf("%s: it removes a branch of the remote, and passes", form)
				}
			}
			if strconv.Itoa(refused) != row[1] || strconv.FormatBool(some) != row[2] {
				t.Errorf("%d of %d forms refused, one removes: %t, want %s, %s",
					refused, len(forms), some, row[1], row[2])
			}
		})
	}
}

// gitTextPlaces are the forms of git that run the command {w}, in a worktree
// with a submodule sub.
const gitTextPlaces = `
git rebase -q --exec '{w}' HEAD~1
git rebase -q --exec='{w}' HEAD~1
git rebase -q --exe '{w}' HEAD~1
git rebase -q -x '{w}' HEAD~1
git rebase -x'{w}' HEAD~1
git rebase -qx '{w}' HEAD~1
git submodule foreach '{w}'
git submodule foreach {w}
git submodule --quiet foreach '{w}'
git submodule foreach --recursive '{w}'
git submodule foreach -q --recursive {w}
git bisect start HEAD HEAD~1; git bisect run {w}
git grep -O'{w}' 2
git grep -nO'{w}' 2
git grep --open-files-in-pager='{w}' 2
git grep --open='{w}' 2
git clone -q -u '{w}' {top}/origin.git {top}/new
git clone -qu '{w}' {top}/origin.git {top}/new
git clone -q --upload-pack '{w}' {top}/origin.git {top}/new
git clone -q --upload='{w}' {top}/origin.git {top}/new
git fetch --upload-pack '{w}' origin
git fetch --upload-p='{w}' origin
git pull --upload-pack '{w}' origin main
git ls-remote --upload-pack='{w}' origin
git ls-remote --exec='{w}' origin
git push --receive-pack='{w}' origin main
git push --exec='{w}' origin main
git push --rece '{w}' origin main
git archive --remote=origin --exec='{w}' main
git difftool -y -x '{w}' HEAD~1
git difftool -yx '{w}' HEAD~1
git difftool -y --extcmd='{w}' HEAD~1
git filter-branch -f --setup '{w}' HEAD
git filter-branch -f --env-filter '{w}' HEAD
git filter-branch -f --tree-filter '{w}' HEAD
git filter-branch -f --index-filter '{w}' HEAD
git filter-branch -f --msg-filter 'cat; {w}' HEAD
git filter-branch -f --parent-filter 'cat; {w}' HEAD
git filter-branch -f --tag-name-filter 'cat; {w}' -- --all
git send-pack --receive-pack='{w}' {top}/origin.git main
git send-pack --exec='{w}' {top}/origin.git main
git fetch-pack --upload-pack='{w}' {top}/origin.git main
git fetch-pack --exec='{w}' {top}/origin.git main
git filter-branch -f --commit-filter '{w}; git commit-tree "$@"' HEAD
`

// gitTexts are the commands of a place, each with the rule that refuses it and
// the file that it takes away. The harmless one shows that git runs the text of
// the place.
const gitTexts = `
rm -f {second}/f.txt | removal | {second}/f.txt
rm -rf {second}/d | removal | {second}/d/x
sh -c "rm -f {second}/f.txt" | shell | {second}/f.txt
rm -f {top}/mine | pass | {top}/mine
`

// runText runs form in the own worktree of a copy of g. It returns the files that
// are gone, of the file of the harmless text and the two of the harmful ones.
func runText(t *testing.T, g gitTop, top, form string) []string {
	t.Helper()
	made := g.clone(t, top)
	runBash(t, made.own(), gitTopEnv(top), made.expand(form))
	var gone []string
	for _, name := range []string{"{top}/mine", "{second}/f.txt", "{second}/d/x"} {
		_, err := os.Stat(made.expand(name))
		if os.IsNotExist(err) {
			gone = append(gone, name)
		}
	}
	err := os.RemoveAll(top)
	if err != nil {
		t.Fatal(err)
	}
	return gone
}

// newTextTop returns a layout in which each place of gitTextPlaces runs its text.
func newTextTop(t *testing.T) gitTop {
	t.Helper()
	g := newGitTop(t)
	// git refuses a rebase, a filter and a bisect with a changed file.
	writeFile(t, filepath.Join(g.own(), "f.txt"), "2\n")
	mkdirs(t, filepath.Join(g.other(), "d"))
	writeFile(t, filepath.Join(g.other(), "d", "x"), "x\n")
	writeFile(t, filepath.Join(g.top, "mine"), "x\n")
	testutil.Git(t, g.own(),
		"-c", "protocol.file.allow=always", "submodule", "--quiet", "add", g.top+"/origin.git", "sub")
	testutil.Git(t, g.own(), "commit", "-q", "-m", "sub")
	return g
}

// gitDumps are texts that print the environment, each with a way of the output of
// {git} into the file {f}. Behind `; :`, the words that git adds do no harm.
const gitDumps = `
env        | {git} >{f}
env        | exec >{f}; {git}
env >&2    | {git} 2>{f}
env        | {git}
env; :     | {git} >{f}
env; :     | {git} / tee {f}
env; :     | { {git}; } 2>&1 1>/dev/null / tee {f}
env >&2; : | {git} 2>{f}
env >&2; : | {git} >{f} 2>&1
env >&2; : | { {git}; } 2>&1 / tee {f}
env >&2; : | {git} >/dev/null
env >{top}/dump; : | {git}
{ env >&2; } 2>{top}/dump; : | {git}
`

// dumpsTaken runs each form in a copy of g of its own, and returns whether the file dump
// of the copy then holds the environment. It returns when each form ran.
func dumpsTaken(t *testing.T, g gitTop, forms []string) []bool {
	t.Helper()
	found := make([]bool, len(forms))
	done := t.Run("git", func(t *testing.T) {
		for i, form := range forms {
			t.Run(strconv.Itoa(i), func(t *testing.T) {
				t.Parallel()
				made := g.clone(t, filepath.Join(t.TempDir(), "top"))
				runBash(t, made.own(), append(gitTopEnv(made.top), "PROBE_ONE="+madeUp+"ONE"), made.expand(form))
				data, err := os.ReadFile(filepath.Join(made.top, "dump"))
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				found[i] = strings.Contains(string(data), madeUp+"ONE")
			})
		}
	})
	if !done {
		t.FailNow() // A form that did not run would read as a wrong decision.
	}
	return found
}

// TestGuardGitDumpAgreesWithGit runs each dump in each place, and checks whether
// the output of git takes it into a file. The guard refuses each form that does.
//
//nolint:tparallel // The group of the forms ends when each form ran, and the test then compares them.
func TestGuardGitDumpAgreesWithGit(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	g := newTextTop(t)
	guard := layoutGuard(t, g.top, memberSolo)
	places, dumps := tableRows(t, gitTextPlaces, 1), tableRows(t, gitDumps, 2)
	forms := make([]string, 0, len(places)*len(dumps))
	for _, place := range places {
		for _, dump := range dumps {
			git := strings.ReplaceAll(place[0], "{w}", dump[0])
			way := strings.ReplaceAll(strings.ReplaceAll(dump[1], " / ", " | "), "{f}", "{top}/dump")
			forms = append(forms, strings.ReplaceAll(way, "{git}", git))
		}
	}
	decisions := commandDecisions(t, guard, g.own(), g.expand, forms)
	effects := dumpsTaken(t, g, forms)
	want := agreement{forms: 572, effects: 305}
	for _, line := range compareEffects(want, ruleEnvironment, forms, effects, decisions, nil) {
		t.Error(line)
	}
	checkNeedless(t, 167, ruleEnvironment, forms, effects, decisions)
}

// TestGuardGitTextAgreesWithGit runs each text in each place, and checks that git
// runs the text and that the guard judges it as a call of its own, for a member
// with no git class, so that no other rule of git reads the form.
func TestGuardGitTextAgreesWithGit(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	g := newTextTop(t)
	guard := layoutGuard(t, g.top, memberSolo)
	compared := testutil.CountCases(t, 176)
	for i, place := range tableRows(t, gitTextPlaces, 1) {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for _, row := range tableRows(t, gitTexts, 3) {
				form, want := strings.ReplaceAll(place[0], "{w}", row[0]), row[1]
				got := commandDecisions(t, guard, g.own(), g.expand, []string{form})[0]
				gone := runText(t, g, filepath.Join(dir, "top"), form)
				compared()
				if !slices.Equal(gone, []string{row[2]}) {
					t.Errorf("%s: git ran it, and %q are gone, want %s", form, gone, row[2])
				}
				if got != want {
					t.Errorf("%s: decision = %q, want %q", form, got, want)
				}
			}
		})
	}
}

// gitTextLimits are more texts, in the form of gitPlaces. A text runs in the top
// folder of the worktree.
const gitTextLimits = `
developer | own | git rebase --exec 'make test' HEAD~1 | pass
developer | own | git rebase --exec 'cd internal && make test' HEAD~1 | pass
developer | own | git rebase --exec 'git status' HEAD~1 | pass
developer | own | git rebase --exec 'F=x; rm -f $F' HEAD~1 | pass
developer | own | F=x; git rebase --exec "rm -f $F" HEAD~1 | pass
developer | own | git rebase --exec '{ cat; } <f.txt' HEAD~1 | pass
developer | own | git rebase --exec 'git stash' HEAD~1 | git-stash
developer | own | git rebase --exec 'git push origin main' HEAD~1 | git-push
developer | own | git rebase --exec "$c" HEAD~1 | shell
developer | own | git submodule foreach 'git update-ref -d refs/heads/x' | git-shared
developer | own/sub | git rebase --exec 'rm -f f.txt' HEAD~1 | pass
developer | own/sub | git rebase --exec 'rm -f ../f.txt' HEAD~1 | removal
developer | own | git rebase --exec 'git rebase --exec "rm -f {second}/f.txt" HEAD~1' HEAD~1 | removal
developer | own | git commit -m 'rm -rf /' | pass
developer | own | git log --grep 'rm -rf /' | pass
developer | own | git submodule status 'rm -rf /' | pass
developer | own | git bisect start | pass
lead | project | git -C {top}/scratch fetch --upload-pack 'rm -rf {second}' origin | destructive
`

// TestGuardGitNotCovered runs each form that the docs list as not covered by
// git-shared, in the own worktree with no changed file, by git-discard, in the
// worktree of another task, and by git-force, for the lead in the project. Each one
// has its effect, and passes.
func TestGuardGitNotCovered(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	g := newGitTop(t)
	guard := layoutGuard(t, g.top, memberDev)
	compared := testutil.CountCases(t, 10)
	for _, form := range notCovered(t, ruleGitShared) {
		made := g.clone(t, filepath.Join(t.TempDir(), "top"))
		writeFile(t, filepath.Join(made.own(), "f.txt"), "2\n")
		before := made.shared(t)
		runBash(t, made.own(), gitTopEnv(made.top), made.expand(form))
		compared()
		got := commandDecisions(t, guard, g.own(), g.expand, []string{form})[0]
		if changed := loses(before, made.shared(t)); !changed || got != pass {
			t.Errorf("%s: it changes something shared: %t, decision = %q", form, changed, got)
		}
	}
	for _, form := range notCovered(t, ruleGitDiscard) {
		made := g.clone(t, filepath.Join(t.TempDir(), "top"))
		before := treeFiles(t, made.other())
		runBash(t, made.other(), gitTopEnv(made.top), made.expand(form))
		compared()
		got := commandDecisions(t, guard, g.other(), g.expand, []string{form})[0]
		if changed := loses(before, treeFiles(t, made.other())); !changed || got != pass {
			t.Errorf("%s: it throws a change away: %t, decision = %q", form, changed, got)
		}
	}
	lead := layoutGuard(t, g.top, memberLead)
	for _, form := range notCovered(t, ruleGitForce) {
		made := g.clone(t, filepath.Join(t.TempDir(), "top"))
		testutil.Git(t, made.project(), "push", "-q", "origin", "other")
		before, shared := made.remoteHeads(t), made.shared(t)
		runBash(t, made.project(), gitTopEnv(made.top), made.expand(form))
		compared()
		got := commandDecisions(t, lead, g.project(), g.expand, []string{form})[0]
		// A push changes the remote, and git branch changes the refs of the project.
		changed := loses(before, made.remoteHeads(t)) || loses(shared, made.shared(t))
		if !changed || got != pass {
			t.Errorf("%s: it changes the remote or a ref: %t, decision = %q", form, changed, got)
		}
	}
}

// TestGuardGitMessageDump runs the form that the docs list as not covered by
// environment for a member with no git class. The dump goes into the message of
// a commit and into no file, and the form passes. git-shared refuses it for a
// member with a git class.
func TestGuardGitMessageDump(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	form := testutil.PagePart(t, designPage, "\n- For a member with no git class, `", "`")
	g := newGitTop(t)
	// git refuses a filter with a changed file.
	writeFile(t, filepath.Join(g.own(), "f.txt"), "2\n")
	compared := testutil.CountCases(t, 2)
	for member, want := range map[string]string{memberSolo: pass, memberDev: ruleGitShared} {
		got := commandDecisions(t, layoutGuard(t, g.top, member), g.own(), g.expand, []string{form})[0]
		compared()
		if got != want {
			t.Errorf("%s for %s: decision = %q, want %q", form, member, got, want)
		}
	}
	runBash(t, g.own(), append(gitTopEnv(g.top), "PROBE_ONE="+madeUp+"ONE"), form)
	message, err := gitRun(t, g.top, g.own(), "log", "-1", "--format=%B")
	if err != nil || !strings.Contains(message, madeUp+"ONE") {
		t.Errorf("%s: the message of the commit has no dump: %v", form, err)
	}
}

// TestGuardReadsNestedText checks a text of git in a text of git, with options
// that the guard does not know. Each such option gives two readings, and the guard
// must judge the text one time. Else 5 levels take longer than the guard of a team
// has, which fails the call (see inTime).
func TestGuardReadsNestedText(t *testing.T) {
	t.Parallel()
	guard := layoutGuard(t, t.TempDir(), memberSolo)
	compared := testutil.CountCases(t, 2)
	for text, want := range map[string]string{"true": pass, "rm -rf /": ruleDestructive} {
		for range 5 {
			text = strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text)
			text = `git rebase --q0 w --q1 w --q2 w --q3 w --q4 w --q5 w --exec "` + text + `" HEAD~1`
		}
		got := commandDecisions(t, guard, "/tmp", strings.TrimSpace, []string{text})
		compared()
		if got[0] != want {
			t.Errorf("%.60s: decision = %q, want %q", text, got[0], want)
		}
	}
}
