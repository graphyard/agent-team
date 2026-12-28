// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	messagesScript = repoRoot + "/scripts/check-messages.sh"
	sameKindScript = repoRoot + "/scripts/same-kind.sh"

	// cleanMessage is a commit message that the check accepts.
	cleanMessage = "Add the task file templates\n\nThe lead writes each brief from its template.\n"

	// The texts that the check names in its error output.
	wantAttribution = "attribution"
	wantProcess     = "process word"
	wantUsage       = "usage"
	wantConflicts   = "git commit --no-edit --cleanup=strip removes"

	// Lines of a commit message that the check refuses. git writes the second one
	// after a conflict.
	trailerLine   = "Co-Authored-By: A Tool <noreply@example.org>"
	conflictsLine = "# Conflicts:"
)

// result is the exit code and the output of a command.
type result struct {
	code   int
	stdout string
	stderr string
}

// runIn runs the command in dir with a clean environment for git, and returns
// its result. It fails the test when the command cannot start.
func runIn(t *testing.T, dir, name string, args ...string) result {
	t.Helper()

	return runWithInput(t, dir, "", name, args...)
}

// gitConfig is the entry of an environment that gives git the configuration of
// testutil.GitEnv, which turns off the automatic maintenance.
func gitConfig(t *testing.T) string {
	t.Helper()

	return "GIT_CONFIG_GLOBAL=" + absPath(t, repoRoot+"/internal/testutil/testdata/gitconfig")
}

// scriptEnv is the environment of git and of the scripts in dir. It holds no
// GIT_ variable of the caller.
func scriptEnv(t *testing.T, dir string) []string {
	t.Helper()

	return []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + dir, gitConfig(t), "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=A", "GIT_AUTHOR_EMAIL=a@example.org", "GIT_COMMITTER_NAME=A",
		"GIT_COMMITTER_EMAIL=a@example.org", "LC_ALL=C",
	}
}

// runWithInput is runIn with input on the standard input.
func runWithInput(t *testing.T, dir, input, name string, args ...string) result {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), name, args...) //nolint:gosec // The tests name each command.
	cmd.Dir = dir
	cmd.Env = scriptEnv(t, dir)

	var stdout, stderr bytes.Buffer

	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(input), &stdout, &stderr

	code := 0

	var exitErr *exec.ExitError

	err := cmd.Run()

	switch {
	case errors.As(err, &exitErr):
		code = exitErr.ExitCode()
	case err != nil:
		t.Fatalf("%s %v: %v", name, args, err)
	default:
	}

	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// git runs git in dir and fails the test when it fails.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()

	r := runIn(t, dir, "git", args...)
	if r.code != 0 {
		t.Fatalf("git %v: exit %d\n%s", args, r.code, r.stderr)
	}

	return strings.TrimSpace(r.stdout)
}

// TestGitMaintenanceIsOff asks git for the setting in each environment that this
// module gives it. A test of testutil shows that the setting is sufficient.
func TestGitMaintenanceIsOff(t *testing.T) {
	t.Parallel()

	args := []string{"config", "maintenance.auto"}
	if got := git(t, t.TempDir(), args...); got != "false" {
		t.Errorf("scriptEnv: maintenance.auto = %q, want false", got)
	}

	if got := newFixture(t).git(t, args...); got != "false" {
		t.Errorf("fixture: maintenance.auto = %q, want false", got)
	}
}

// newRepo returns a new repository on the branch main.
func newRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")

	return dir
}

// commitMessage makes an empty commit with the message exactly as given.
func commitMessage(t *testing.T, dir, message string) {
	t.Helper()

	file := filepath.Join(t.TempDir(), "message")
	writeFile(t, file, message, 0o600)
	git(t, dir, "commit", "-q", "--allow-empty", "--cleanup=verbatim", "-F", file)
}

// runScript runs the script with sh in dir.
func runScript(t *testing.T, dir, script string, args ...string) result {
	t.Helper()

	return runIn(t, dir, "sh", append([]string{absPath(t, script)}, args...)...)
}

// messageCase is a run of the commit message check.
type messageCase struct {
	name     string
	messages []string // the messages of the commits after the base
	merge    bool     // make a merge commit instead of the messages
	base     string   // the base argument; "" means the first commit
	wantCode int
	wantErr  string // text that stderr has when the check fails
}

// pass is a case whose messages the check accepts.
func pass(name string, messages ...string) messageCase {
	return messageCase{name: name, messages: messages}
}

// refuse is a case whose messages the check refuses with the error text want.
func refuse(name, want string, messages ...string) messageCase {
	return messageCase{name: name, messages: messages, wantCode: 1, wantErr: want}
}

// wantRefused fails the test unless r is exit 1, with no standard output and
// the error text want on standard error.
func wantRefused(t *testing.T, r result, want string) {
	t.Helper()

	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, want) {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 1 and stderr with %q", r.code, r.stdout, r.stderr, want)
	}
}

// badBase is a case with a clean commit and a base that is not a commit.
func badBase(name, base string) messageCase {
	return messageCase{name: name, messages: []string{cleanMessage}, base: base, wantCode: 1, wantErr: "not a commit"}
}

// messageCases are the runs of TestCheckMessagesScript.
func messageCases() []messageCase {
	long := strings.Repeat("x", 300_000)

	return []messageCase{
		pass("clean", cleanMessage, "Fix the parser\n"),
		pass("a trailer name in a sentence", "Remove the Co-Authored-By: trailer\n"),
		pass("a rule word without a number", "Add the round files and a step list\n"),
		pass("CRLF clean", "Add x\r\n\r\nMore text\r\n"),
		pass("long clean", "Add x\n\n"+long+"\n"),
		refuse("trailer", wantAttribution, "Add x\n\n"+trailerLine+"\n"),
		refuse("trailer in lower case", wantAttribution, "Add x\n\nco-authored-by: a\n"),
		refuse("trailer in upper case", wantAttribution, "Add x\n\nCO-AUTHORED-BY: A\n"),
		refuse("generated with", "Generated with", "Add x\n\nGenerated with a tool\n"),
		refuse("generated with in upper case", "Generated with", "Add x\n\nGENERATED WITH a tool\n"),
		refuse("wave", wantProcess, "Fix wave 7\n"),
		refuse("round", wantProcess, "Apply Round 3 fixes\n"),
		refuse("slice", wantProcess, "Add the parser of slice 2\n"),
		refuse("phase", wantProcess, "Phase-4 cleanup\n"),
		refuse("batch", wantProcess, "Apply batch 12\n"),
		refuse("stage", wantProcess, "Stage 3: add the text\n"),
		refuse("owner decision ID", wantProcess, "Apply T-44\n"),
		pass("a step with a number", "Add step 3\n"),
		pass("a step of a document", "Step 1 of the coding workflow asks for a red run\n"),
		pass("a lesson ID", "Set the lesson I-77 to backported\n"),
		pass("a trial lesson ID", "Set the lesson L-20261216-e03781 to backported\n"),
		refuse("CRLF trailer", wantAttribution, "Add x\r\n\r\n"+trailerLine+"\r\n"),
		refuse("CR only trailer", wantAttribution, "Add x\r"+trailerLine+"\r"),
		refuse("long with trailer", wantAttribution, "Add x\n\n"+long+"\n"+trailerLine+"\n"),
		refuse("conflicts line", wantConflicts, "Add x\n\n"+conflictsLine+"\n#\tfile\n"),
		pass("the same message with no conflicts line", "Add x\n\n#\tfile\n"),
		refuse("CRLF conflicts line", wantConflicts, "Add x\r\n\r\n"+conflictsLine+"\r\n"),
		pass("the conflicts line inside a line", "Refuse a message with "+conflictsLine+"\n"),
		pass("a line that starts with the conflicts line", "Add x\n\n"+conflictsLine+" two lines\n"),
		refuse("second commit fails", wantProcess, cleanMessage, "Fix wave 7\n"),
		{name: "merge commit", merge: true, wantCode: 1, wantErr: "merge"},
		refuse("no commit", "no commit"),
		badBase("base is not a commit", "nothing"),
		// For a negated name, git prints "^<id>" and exits 0.
		badBase("base is a negated name", "^HEAD"),
	}
}

// messageRepo is a repository and the commit before the commits to check.
type messageRepo struct {
	dir  string
	base string
}

// startRepo makes a repository with one start commit, the base.
func startRepo(t *testing.T) messageRepo {
	t.Helper()

	dir := newRepo(t)
	commitMessage(t, dir, "Start the repository\n")

	return messageRepo{dir: dir, base: git(t, dir, "rev-parse", "HEAD")}
}

// buildMessageRepo adds a commit for each message to a start repository.
func buildMessageRepo(t *testing.T, messages []string) messageRepo {
	t.Helper()

	repo := startRepo(t)
	for _, m := range messages {
		commitMessage(t, repo.dir, m)
	}

	return repo
}

// buildMergeRepo adds two branches and a merge commit to a start repository.
// The two branches have commits with different messages, because two equal
// commits would have one id, and the merge would do nothing.
func buildMergeRepo(t *testing.T) messageRepo {
	t.Helper()

	repo := startRepo(t)
	git(t, repo.dir, "switch", "-q", "-c", "side")
	commitMessage(t, repo.dir, "Add the side file\n")
	git(t, repo.dir, "switch", "-q", "main")
	commitMessage(t, repo.dir, cleanMessage)
	git(t, repo.dir, "merge", "-q", "--no-ff", "-m", "Merge the side branch", "side")

	return repo
}

// TestCheckMessagesScript checks A18 and C25 against git: the script exits 0
// for clean messages and 1 for each attribution trailer, "Generated with" line,
// process word and conflicts line, in each letter case and line end, for a merge
// commit, for a base that is not a commit and when it checked no commit. When it passes, it
// checked as many commits as git lists.
func TestCheckMessagesScript(t *testing.T) {
	t.Parallel()

	const wantCases = 34

	cases := messageCases()
	compared := countCases(t, wantCases)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			repo := buildMessageRepo(t, c.messages)
			if c.merge {
				repo = buildMergeRepo(t)
			}

			base := repo.base
			if c.base != "" {
				base = c.base
			}

			r := runScript(t, repo.dir, messagesScript, base)
			if c.wantCode == 1 {
				wantRefused(t, r, c.wantErr)

				return
			}

			listed := git(t, repo.dir, "rev-list", "--count", base+"..HEAD")
			want := "check-messages: checked " + listed + " commits\n"

			if r.code != 0 || listed == "0" || r.stdout != want {
				t.Errorf("exit %d, stdout %q, want exit 0 and %q; stderr %q", r.code, r.stdout, want, r.stderr)
			}
		})
	}
}

// TestCheckMessagesAfterAConflict lets git write the message of a rebase with a
// conflict, and removes the line with the command that the script names.
func TestCheckMessagesAfterAConflict(t *testing.T) {
	t.Parallel()

	dir := newRepo(t)
	file := filepath.Join(dir, "file")

	commit := func(text, message string) {
		writeFile(t, file, text, 0o600)
		git(t, dir, "add", "file")
		git(t, dir, "commit", "-q", "-m", message)
	}

	commit("one\n", "Start the repository")
	git(t, dir, "switch", "-q", "-c", "side")
	commit("side\n", "Change the file")
	git(t, dir, "switch", "-q", "main")
	commit("main\n", "Change the file in another way")
	git(t, dir, "switch", "-q", "side")

	if r := runIn(t, dir, "git", "rebase", "main"); r.code == 0 {
		t.Fatal("the rebase has no conflict")
	}

	writeFile(t, file, "both\n", 0o600)
	git(t, dir, "add", "file")
	git(t, dir, "commit", "-q", "--no-edit")
	wantRefused(t, runScript(t, dir, messagesScript, "main"), wantConflicts)

	git(t, dir, "commit", "-q", "--amend", "--no-edit", "--cleanup=strip")

	if r := runScript(t, dir, messagesScript, "main"); r.code != 0 {
		t.Errorf("after the command of the script: exit %d, stderr %q", r.code, r.stderr)
	}
}

// TestCheckMessagesScriptUsage checks the arguments and the folder: no base,
// two bases, an empty base and a folder that is not a repository exit 1 with a
// message.
func TestCheckMessagesScriptUsage(t *testing.T) {
	t.Parallel()

	repo := buildMessageRepo(t, []string{cleanMessage})
	dir, base := repo.dir, repo.base
	cases := []struct {
		name string
		dir  string
		args []string
		want string
	}{
		{"no base", dir, nil, wantUsage},
		{"two bases", dir, []string{base, base}, wantUsage},
		{"empty base", dir, []string{""}, wantUsage},
		{"not a repository", t.TempDir(), []string{"HEAD"}, "check-messages: not a git repository"},
	}
	compared := countCases(t, 4)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			wantRefused(t, runScript(t, c.dir, messagesScript, c.args...), c.want)
		})
	}
}

// TestCheckMessagesScriptFailedReads checks that a command that fails does not
// pass a message with an attribution line: a git log that cannot run and a grep
// that fails exit 1 with a message.
func TestCheckMessagesScriptFailedReads(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// run breaks one command and runs the script.
		run  func(*testing.T, messageRepo) result
		want string
	}{
		{"git log fails", runWithBrokenLog, "check-messages: cannot read the message of "},
		{"grep fails", runWithBrokenGrep, "check-messages: grep failed on the message of "},
	}
	compared := countCases(t, 2)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			repo := buildMessageRepo(t, []string{"Add x\n\n" + trailerLine + "\n"})
			wantRefused(t, c.run(t, repo), c.want)
		})
	}
}

// runWithBrokenLog sets a date format that git log refuses, and runs the message
// check.
func runWithBrokenLog(t *testing.T, repo messageRepo) result {
	t.Helper()

	git(t, repo.dir, "config", "log.date", "nothing")

	return runScript(t, repo.dir, messagesScript, repo.base)
}

// runWithBrokenGrep runs the message check with a grep that exits 2 first on the
// PATH.
func runWithBrokenGrep(t *testing.T, repo messageRepo) result {
	t.Helper()

	bin := t.TempDir()
	writeFile(t, filepath.Join(bin, "grep"), "#!/bin/sh\nexit 2\n", 0o700)

	return runIn(t, repo.dir, "env", "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"sh", absPath(t, messagesScript), repo.base)
}

// sameKindFiles are the tracked files of the fixture repository of the
// same-kind search.
func sameKindFiles() map[string]string {
	return map[string]string{
		"one.md":     "alpha\nthe same kind of case\nomega\n",
		"two.md":     "first\nsecond\nthe same\nkind spans two lines\nSAME   KIND again\n",
		"a b.md":     "a name with a space has the Same Kind\n",
		"none.md":    "nothing here\n",
		"binary.bin": "same kind\x00\x01\x02 same kind\n",
	}
}

// documentedSearch runs the command of the search that the definition of done
// gave before the script, with the pattern in P, in dir. It cannot take a file
// name with a space, and it reads a binary file, so the files of both are left
// out.
func documentedSearch(t *testing.T, dir, pattern string) []string {
	t.Helper()

	const command = `perl -0777 -ne 'BEGIN{$r=qr/$ENV{P}/i} while(/$r/g){$l=1+(substr($_,0,$-[0])=~tr/\n//);` +
		`print "$ARGV:$l\n"}' $(git ls-files -- . ':!*.bin' ':!a b.md')`
	cmd := exec.CommandContext(t.Context(), "sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = append(scriptEnv(t, dir), "P="+pattern)

	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("documented search: %v", err)
	}

	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
}

// sameLines reports whether a and b hold the same lines, in any order. An
// empty output is no line.
func sameLines(a, b []string) bool {
	count := map[string]int{}

	for _, s := range a {
		if s != "" {
			count[s]++
		}
	}

	for _, s := range b {
		if s != "" {
			count[s]--
		}
	}

	for _, n := range count {
		if n != 0 {
			return false
		}
	}

	return true
}

// TestSameKindScript checks A19 and C26: the script prints file:line for each
// hit of the joined-line search over the tracked files, the same hits as Perl
// prints for the same pattern (the files that Perl cannot take apart), and it
// skips a binary file and an untracked file. With no tracked file it does not
// search its standard input.
func TestSameKindScript(t *testing.T) {
	t.Parallel()

	t.Run("no tracked file", func(t *testing.T) {
		t.Parallel()

		r := runWithInput(t, newRepo(t), "same kind\n", "sh", absPath(t, sameKindScript), "same")
		if r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Errorf("exit %d, stdout %q, stderr %q; want 0 and no output", r.code, r.stdout, r.stderr)
		}
	})

	dir := newRepo(t)

	for name, text := range sameKindFiles() {
		writeFile(t, filepath.Join(dir, name), text, 0o600)
	}

	writeFile(t, filepath.Join(dir, "untracked.md"), "same kind\n", 0o600)
	git(t, dir, "add", "one.md", "two.md", "a b.md", "none.md", "binary.bin")

	cases := []struct {
		name    string
		pattern string
		want    []string
	}{
		{"hits in three files", `same\s+kind`, []string{"a b.md:1", "one.md:2", "two.md:3", "two.md:5"}},
		{"one space", `Same Kind`, []string{"a b.md:1", "one.md:2"}},
		{"no hit", `absent\s+words`, nil},
		{"the line of the first word", `kind\s+spans`, []string{"two.md:4"}},
		{"a hit on the last line", `again`, []string{"two.md:5"}},
	}
	compared := countCases(t, 5)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			r := runScript(t, dir, sameKindScript, c.pattern)
			if r.code != 0 || r.stderr != "" {
				t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
			}

			got := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
			if !sameLines(got, c.want) {
				t.Errorf("hits %q, want %q", got, c.want)
			}

			// The documented command cannot take the file name with a space.
			got = slices.DeleteFunc(got, func(line string) bool { return strings.HasPrefix(line, "a b.md:") })

			if perl := documentedSearch(t, dir, c.pattern); !sameLines(got, perl) {
				t.Errorf("hits %q, perl prints %q", got, perl)
			}
		})
	}
}

// TestSameKindScriptNames checks that the script takes each file name as it is:
// no name runs a command, opens another file or is read as a switch of Perl. A
// name with a newline is printed as it is, so its hit is on two lines.
func TestSameKindScriptNames(t *testing.T) {
	t.Parallel()

	// Each name has a meaning to a two-argument open or to the command line.
	names := []string{
		"touch ran|", "|touch ran", ">kept.md", "<kept.md", " lead.md", "trail.md ",
		"-", "--version", "two\nlines.md",
	}
	compared := countCases(t, 9)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			dir := newRepo(t)
			writeFile(t, filepath.Join(dir, name), "same kind\n", 0o600)
			writeFile(t, filepath.Join(dir, "kept.md"), "kept\n", 0o600)
			git(t, dir, "add", ".")

			r := runScript(t, dir, sameKindScript, "same")
			if r.code != 0 || r.stdout != name+":1\n" || r.stderr != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want 0, the hit of %q and no error",
					r.code, r.stdout, r.stderr, name)
			}

			if kept := readText(t, filepath.Join(dir, "kept.md")); kept != "kept\n" {
				t.Errorf("kept.md holds %q, want its own text", kept)
			}

			_, err := os.Lstat(filepath.Join(dir, "ran"))
			if !errors.Is(err, os.ErrNotExist) {
				t.Errorf("a file name ran as a command: %v", err)
			}
		})
	}
}

// TestSameKindScriptSubfolder checks that a run from a subfolder searches the
// whole repository.
func TestSameKindScriptSubfolder(t *testing.T) {
	t.Parallel()

	dir := twoFileRepo(t)
	// The untracked file makes the subfolder.
	writeFile(t, filepath.Join(dir, "sub", "untracked.md"), "same kind\n", 0o600)

	r := runScript(t, filepath.Join(dir, "sub"), sameKindScript, "same")
	if r.code != 0 || r.stdout != "a.md:1\nb.md:1\n" || r.stderr != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want 0 and the hits of the whole repository",
			r.code, r.stdout, r.stderr)
	}
}

// wantNoWorkTree is the refusal of the same-kind search where git has no work
// tree.
const wantNoWorkTree = "same-kind: not in the work tree of a git repository"

// TestSameKindScriptNoList checks that the script exits 1 with a message where
// it has no list of files: outside a repository, inside the git folder and with
// an index that git cannot read.
func TestSameKindScriptNoList(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// folder returns the folder to run the script in.
		folder func(*testing.T) string
		want   string
	}{
		{"outside a repository", (*testing.T).TempDir, wantNoWorkTree},
		{"inside the git folder", func(t *testing.T) string {
			t.Helper()

			return filepath.Join(twoFileRepo(t), ".git")
		}, wantNoWorkTree},
		{"a broken index", brokenIndex, "same-kind: git cannot list the files"},
	}
	compared := countCases(t, 3)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			wantRefused(t, runScript(t, c.folder(t), sameKindScript, "same"), c.want)
		})
	}
}

// brokenIndex returns a repository whose index git cannot read.
func brokenIndex(t *testing.T) string {
	t.Helper()

	dir := twoFileRepo(t)
	writeFile(t, filepath.Join(dir, ".git", "index"), "x", 0o600)

	return dir
}

// twoFileRepo returns a repository with the tracked files a.md and b.md, which
// hold the words that the pattern "same" hits.
func twoFileRepo(t *testing.T) string {
	t.Helper()

	dir := newRepo(t)
	writeFile(t, filepath.Join(dir, "a.md"), "same kind\n", 0o600)
	writeFile(t, filepath.Join(dir, "b.md"), "same kind\n", 0o600)
	git(t, dir, "add", "a.md", "b.md")

	return dir
}

// unreadableFile takes the right to read a.md from its owner.
func unreadableFile(t *testing.T, dir string) string {
	t.Helper()

	if os.Geteuid() == 0 {
		t.Skip("root reads a file of mode 0")
	}

	err := os.Chmod(filepath.Join(dir, "a.md"), 0)
	if err != nil {
		t.Fatal(err)
	}

	return "a.md"
}

// danglingLink adds a tracked link to a file that does not exist.
func danglingLink(t *testing.T, dir string) string {
	t.Helper()

	err := os.Symlink("nothing", filepath.Join(dir, "0.md"))
	if err != nil {
		t.Fatal(err)
	}

	git(t, dir, "add", "0.md")

	return "0.md"
}

// unsearchableFolder adds a tracked file in a folder and takes the right to
// search the folder from its owner.
func unsearchableFolder(t *testing.T, dir string) string {
	t.Helper()

	if os.Geteuid() == 0 {
		t.Skip("root searches a folder of mode 0")
	}

	name := addInFolder(t, dir)
	folder := filepath.Join(dir, "0dir")

	err := os.Chmod(folder, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Give the right back, so that the folder can be removed.
	t.Cleanup(func() {
		err := os.Chmod(folder, 0o700) //nolint:gosec // a folder needs the x bit
		if err != nil {
			t.Error(err)
		}
	})

	return name
}

// addInFolder adds the tracked file 0dir/c.md, which git lists first, and returns its name.
func addInFolder(t *testing.T, dir string) string {
	t.Helper()

	err := os.Mkdir(filepath.Join(dir, "0dir"), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(dir, "0dir", "c.md"), "same kind\n", 0o600)
	git(t, dir, "add", "0dir")

	return "0dir/c.md"
}

// TestSameKindScriptErrors checks the failures of the script: no pattern, two
// patterns, an empty pattern, a pattern that Perl rejects and a tracked file
// that cannot be opened (no right to read it or to search its folder, or a link
// to a missing file) exit 1 with a message on stderr. A tracked file that is
// deleted in the working tree, also with its folder, is no failure.
func TestSameKindScriptErrors(t *testing.T) {
	t.Parallel()

	dir := newRepo(t)
	writeFile(t, filepath.Join(dir, "one.md"), "same kind\n", 0o600)
	git(t, dir, "add", "one.md")

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no pattern", nil, wantUsage},
		{"two patterns", []string{"a", "b"}, wantUsage},
		{"empty pattern", []string{""}, wantUsage},
		{"a pattern that perl rejects", []string{"("}, "same-kind: perl rejects the pattern"},
	}
	compared := countCases(t, 8)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			wantRefused(t, runScript(t, dir, sameKindScript, c.args...), c.want)
		})
	}

	broken := []struct {
		name string
		// make changes the repository and returns the file that cannot be opened.
		make func(*testing.T, string) string
	}{
		{"a tracked file that cannot be read", unreadableFile},
		{"a tracked link to a missing file", danglingLink},
		{"a tracked file in a folder that cannot be searched", unsearchableFolder},
	}
	for _, c := range broken {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			dir := twoFileRepo(t)
			name := c.make(t, dir)

			r := runScript(t, dir, sameKindScript, "same")
			wantRefused(t, r, "same-kind: the search failed")

			if !strings.Contains(r.stderr, name) {
				t.Errorf("stderr %q does not name %q", r.stderr, name)
			}
		})
	}

	t.Run("a tracked file that is deleted", func(t *testing.T) {
		t.Parallel()
		defer compared()

		dir := twoFileRepo(t)
		addInFolder(t, dir)

		// a.md is removed, and a file takes the place of the folder of 0dir/c.md.
		for _, name := range []string{"a.md", filepath.Join("0dir", "c.md"), "0dir"} {
			err := os.Remove(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
		}

		writeFile(t, filepath.Join(dir, "0dir"), "x\n", 0o600)

		r := runScript(t, dir, sameKindScript, "same")
		if r.code != 0 || r.stdout != "b.md:1\n" || r.stderr != "" {
			t.Errorf("exit %d, stdout %q, stderr %q; want 0, the hit of b.md and no error", r.code, r.stdout, r.stderr)
		}
	})
}
