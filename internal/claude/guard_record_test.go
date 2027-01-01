// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/testutil"
)

// recordName is the file of the record of a cd of the developer in the state
// folder.
const recordName = "cd-developer.json"

// wt and enterInner are the worktree and the lone cd of most sequences.
const (
	wt         = "{wt}"
	enterInner = "cd internal"
)

// cdStep is one hook call of a sequence: the tool, the folder of the shell
// and the command, with the placeholders of the fixture. agent is the ID of a
// subagent. want is the decision.
type cdStep struct {
	tool, cwd, command, agent string
	background                bool
	want                      string
}

// run returns a step that runs command with the Bash tool in the folder cwd.
func run(cwd, command, want string) cdStep {
	return cdStep{tool: guardBash, cwd: cwd, command: command, want: want}
}

// cdInput returns the hook input of step s.
func cdInput(t *testing.T, f *guardFixture, s *cdStep) string {
	t.Helper()
	in := map[string]any{keyCommand: f.expand(s.command), "run_in_background": s.background}
	var agent []string
	if s.agent != "" {
		agent = []string{s.agent}
	}
	return hookInput(t, s.tool, f.expand(s.cwd), in, agent...)
}

// cdFolders makes the folders that the sequences name: a folder of the
// worktree, its renamed form and a link to it.
func cdFolders(t *testing.T, f *guardFixture) {
	t.Helper()
	for _, name := range []string{"internal", "renamed", "-x"} {
		mkdirs(t, filepath.Join(f.worktree, name))
	}
	err := os.Symlink(filepath.Join(f.worktree, "internal"), filepath.Join(f.scratch, "link"))
	if err != nil {
		t.Fatal(err)
	}
}

// cdSequence is one case of the record of a lone cd: the calls of a member in
// order.
type cdSequence struct {
	name, member string
	steps        []cdStep
}

// inner and gitStatus are a folder of the worktree and the git call of most
// sequences.
const inner, gitStatus = "{wt}/internal", "git status"

// cdSequences are the cases of the record of a lone cd. {wt} is the worktree.
func cdSequences() []cdSequence {
	const git = gitStatus
	enter := run(wt, enterInner, pass)
	return append(cdTargetSequences(), []cdSequence{
		{"a cd and a git command in one batch", memberDev, []cdStep{
			enter, run(wt, git, ruleCd), run(inner, git, pass),
		}},
		{"the record ends when the shell reaches the target", memberDev, []cdStep{
			enter, run(inner, "ls", pass), run("{wt}/renamed", git, pass),
		}},
		{"a cd that failed", memberDev, []cdStep{
			run(wt, "cd '{wt}/missing'", pass), run(wt, git, ruleCd),
			run(wt, "cd '{wt}'", pass), run(wt, git, pass),
		}},
		{"the shell went back to the start folder", memberLead, []cdStep{
			run("{main}", "cd /usr", pass), run("{main}", "git log", ruleCd),
			run("{main}", "cd '{main}'", pass), run("{main}", "git log", pass),
		}},
		{"the cd of a subagent", memberDev, []cdStep{
			{tool: guardBash, cwd: wt, command: enterInner, agent: "a1", want: pass},
			run(wt, git, pass),
		}},
		{"the git command of a subagent", memberDev, []cdStep{
			enter,
			{tool: guardBash, cwd: wt, command: git, agent: "a1", want: pass},
			run(wt, git, ruleCd),
		}},
		{"rev-parse --show-toplevel", memberDev, []cdStep{
			enter, run(wt, "git rev-parse --show-toplevel", pass), run(wt, git, ruleCd),
		}},
		{"a cd in the background", memberDev, []cdStep{
			{tool: guardBash, cwd: wt, command: enterInner, background: true, want: pass},
			run(wt, git, pass),
		}},
		{"a cd that ends with &", memberDev, []cdStep{run(wt, "cd internal &", pass), run(wt, git, pass)}},
		{"a cd of a monitor", memberDev, []cdStep{
			{tool: guardMonitor, cwd: wt, command: enterInner, want: pass}, run(wt, git, pass),
		}},
		{"the git command of a monitor", memberDev, []cdStep{
			enter, {tool: guardMonitor, cwd: wt, command: git, want: ruleCd},
		}},
		{"a coordinator with -C", memberLead, []cdStep{
			run("{main}", "cd '{wt}'", pass), run("{main}", "git -C '{other}' fetch", pass),
		}},
		{"a member with no git class", memberSolo, []cdStep{
			run("{main}", "cd /usr", pass), run("{main}", git, pass),
		}},
		{"a refused cd", memberDev, []cdStep{run(wt, "cd internal && ls", ruleCd), run(wt, git, pass)}},
	}...)
}

// cdTargetSequences are the cases about the folder that a lone cd goes to.
func cdTargetSequences() []cdSequence {
	const git = gitStatus
	enter := run(wt, enterInner, pass)
	return []cdSequence{
		{"cd with no argument", memberDev, []cdStep{run(wt, "cd", pass), run(wt, git, ruleCd)}},
		{"cd -", memberDev, []cdStep{run(wt, "cd -", pass), run(wt, git, ruleCd)}},
		{"a cd to a variable", memberDev, []cdStep{
			run(wt, `cd "$DIR"`, pass), run(inner, git, ruleCd),
			run(inner, "cd '{wt}/internal'", pass), run(inner, git, pass),
		}},
		{"pushd", memberDev, []cdStep{run(wt, "pushd internal", pass), run(inner, git, ruleCd)}},
		{"two cd calls in one batch", memberDev, []cdStep{
			enter, run(wt, "cd renamed", pass), run(wt, git, ruleCd),
			run("{wt}/renamed", git, pass),
		}},
		{"a relative target", memberDev, []cdStep{
			run(inner, "cd -- ../renamed", pass), run("{wt}/renamed", git, pass),
		}},
		{"a target that is a link", memberDev, []cdStep{
			run(wt, "cd '{scratch}/link'", pass), run(wt, git, ruleCd), run(inner, git, pass),
		}},
		{"a shell in a link to the target", memberDev, []cdStep{
			run(wt, "cd '{scratch}/link'", pass), run("{scratch}/link", git, pass),
		}},
		// bash keeps the name of a link in the path of a cd, and takes .. from
		// that name, unless cd has -P.
		{"a cd through a link and ..", memberDev, []cdStep{
			run(inner, "cd '{scratch}/link/..'", pass), run("{scratch}", git, pass),
		}},
		{"cd -P through a link and ..", memberDev, []cdStep{
			run(inner, "cd -P '{scratch}/link/..'", pass), run(wt, git, pass),
		}},
		{"cd with no argument goes to the home folder", memberDev, []cdStep{
			run(wt, "cd", pass), run("{home}", "ls", pass), run(wt, git, pass),
		}},
		{"a rename after a cd to the folder of the shell", memberDev, []cdStep{
			run(wt, "cd .", pass), run("{wt}/renamed", git, pass),
		}},
		{"a cd to a name that starts with a dash", memberDev, []cdStep{
			run(wt, "cd -- -x", pass), run("{wt}/-x", git, pass),
		}},
		{"a cd of a call with no folder", memberDev, []cdStep{
			run("", "cd /usr", pass), run(wt, git, pass),
		}},
	}
}

// TestGuardCdRecord runs sequences of hook calls of one member over the
// record of its last lone cd.
func TestGuardCdRecord(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	compared := testutil.CountCases(t, 28)
	for _, c := range cdSequences() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			own := f.fresh(t)
			g := newGuardHook(t, own, c.member)
			for i, s := range c.steps {
				if got := runGuard(t, g, cdInput(t, own, &s)); got != s.want {
					t.Errorf("step %d (%s in %s): decision = %q, want %q", i, s.command, s.cwd, got, s.want)
				}
			}
		})
	}
}

// TestGuardCdRecordOldRun checks that the record of an earlier run of a member
// does not count.
func TestGuardCdRecordOldRun(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	old := guardMember(f, memberDev)
	old.SessionName = "t-developer-OLD"
	out, err := claude.Map(old, claude.Paths{
		SessionDir: f.session, MemberDir: filepath.Join(f.session, "old"),
		Root: f.root, WorkRoot: f.work, StateDir: f.state,
	})
	if err != nil {
		t.Fatal(err)
	}
	before := writeGuardHook(t, out.Settings, guardBash, out.Guard)
	now := newGuardHook(t, f, memberDev)
	if got := runGuard(t, before, cdInput(t, f, new(run(wt, enterInner, pass)))); got != pass {
		t.Fatalf("decision = %q, want pass", got)
	}
	if got := runGuard(t, now, cdInput(t, f, new(run(wt, "git status", pass)))); got != pass {
		t.Errorf("with the record of an old run: decision = %q, want pass", got)
	}
}

// TestGuardCdRecordBroken checks that a record that cannot be read or written
// refuses nothing and stops no cd.
func TestGuardCdRecordBroken(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	// A broken record refuses no git command. A cd replaces a record that it
	// can write, and then the record counts again.
	cases := []struct {
		name  string
		put   func(state string) // puts the broken record in place
		after string             // the decision of git after a cd
	}{
		{"not JSON text", func(state string) {
			mkdirs(t, state)
			writeFile(t, filepath.Join(state, recordName), "x")
		}, ruleCd},
		{"not a mapping", func(state string) {
			mkdirs(t, state)
			writeFile(t, filepath.Join(state, recordName), "[1]")
		}, ruleCd},
		{"a folder", func(state string) { mkdirs(t, filepath.Join(state, recordName)) }, pass},
		{"a file in place of the state folder", func(state string) { writeFile(t, state, "") }, pass},
	}
	compared := testutil.CountCases(t, 4)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			own := f.fresh(t)
			g := newGuardHook(t, own, memberDev)
			c.put(own.state)
			for _, s := range []cdStep{
				run(wt, "git status", pass), run(wt, enterInner, pass), run(wt, "git status", c.after),
			} {
				if got := runGuard(t, g, cdInput(t, own, &s)); got != s.want {
					t.Errorf("%s: decision = %q, want %q", s.command, got, s.want)
				}
			}
		})
	}
}

// TestGuardCdRecordNotWritten checks that a cd whose record cannot be written
// removes the old record, which no longer names the target of the last cd.
func TestGuardCdRecordNotWritten(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	g := newGuardHook(t, f, memberDev)
	if got := runGuard(t, g, cdInput(t, f, new(run(wt, enterInner, pass)))); got != pass {
		t.Fatalf("decision = %q, want pass", got)
	}
	// With a file size limit of 0, the hook can make a file and remove it, but
	// cannot write into it.
	const limited = `ulimit -f 0 && exec "$0" -I "$1"`
	full := exec.CommandContext(t.Context(), "sh", "-c", limited, python(t), g.script) //nolint:gosec // G204: test hook
	full.Env = env()
	if got := decide(t, full, cdInput(t, f, new(run(wt, "cd renamed", pass)))); got != pass {
		t.Fatalf("decision = %q, want pass", got)
	}
	if got := runGuard(t, g, cdInput(t, f, new(run(wt, "git status", pass)))); got != pass {
		t.Errorf("after a record that was not written: decision = %q, want pass", got)
	}
}

// TestGuardNoRecord checks that a member with no git class, and a guard with no
// state folder, keep no record of a cd. The hook runs in an empty folder, so
// that a file with a relative name shows.
func TestGuardNoRecord(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	solo := newGuardHook(t, f, memberSolo)
	out, err := claude.Map(guardMember(f, memberDev), claude.Paths{
		MemberDir: filepath.Join(t.TempDir(), "dev"), Root: f.root,
	})
	if err != nil {
		t.Fatal(err)
	}
	bare := writeGuardHook(t, out.Settings, guardBash, out.Guard)
	cases := []struct {
		name, member string
		hook         guardHook
	}{{"no git class", memberSolo, solo}, {"no state folder", memberDev, bare}}
	for _, c := range cases {
		// A record in the folder of the hook is the one that a guard with no
		// state folder would read, as a relative name.
		here := t.TempDir()
		record := `{"session": "t-` + c.member + `-RUN", "target": "/usr"}`
		writeFile(t, filepath.Join(here, "cd-"+c.member+".json"), record)
		decideStep := func(step *cdStep) string {
			cmd := hookProcess(t, c.hook.script)
			cmd.Dir = here
			return decide(t, cmd, cdInput(t, f, step))
		}
		for _, step := range []*cdStep{new(run(wt, "git status", pass)), new(run(wt, "cd /usr", pass))} {
			if got := decideStep(step); got != pass {
				t.Fatalf("%s: %s: decision = %q, want pass", c.name, step.command, got)
			}
		}
		for folder, want := range map[string]int{here: 1, f.state: 0} {
			entries, readErr := os.ReadDir(folder)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if len(entries) != want {
				t.Errorf("%s: %s holds %d files, want %d", c.name, folder, len(entries), want)
			}
		}
	}
	// With no folders, no path is protected, and a path in a temporary folder
	// is not in the work folder.
	write := hookInput(t, guardWrite, f.worktree, map[string]string{keyFilePath: filepath.Join(f.scratch, "a.txt")})
	if got := runGuard(t, bare, write); got != pass {
		t.Errorf("a guard with no folders: decision = %q, want pass", got)
	}
}

// reasonCases are calls with a text of the reason of their refusal: the member,
// the call, and the text. {tmplink} is a link to /tmp in the project, and each
// {why ...} is the text of temporaryReason for its folder.
const reasonCases = `
developer | rm -r x | 'x' is no absolute path. Write each path in full
developer | rm -r "~x~" | '~x~' has a variable or a substitution that is not one variable
developer | rm -r ~x~ | '~x~' has a variable or a substitution that is not one variable in double quotes at its start
developer | rm -r /tmp/x/{a,b} | '/tmp/x/{a,b}' has a brace
developer | rm -r /tmp/x/a} | '/tmp/x/a}' has the character } with no quotes
developer | rm -r /tmp/x/a? | '/tmp/x/a?' has a wildcard that is no last ~/*~
developer | rm -r /tmp/x/[ab] | '/tmp/x/[ab]' has a wildcard
developer | rm -r /tmp/x/*/a | '/tmp/x/*/a' has a wildcard
developer | : $[1+1] | do not use ~$[ ]~, an old form of arithmetic. Write ~$(( ))~
developer | a[1 # ]=1 | bash takes the index of an assignment as text. Put it in quotes, as in ~a["x y"]=1~
developer | x=$((a) # b ) | has a comment behind ~((~, where bash reads none. Write ~( (~ with a blank
developer | time -px | more text behind ~time -p~. Write a blank behind ~-p~
developer | echo "$[1+1]" | Write ~$(( ))~
developer | rm -r /tmp/x/$'a' | has a text in ~$'...'~ or ~$"..."~, which bash changes
developer | rm -r /tmp/x/$"a" | has a text in ~$'...'~ or ~$"..."~, which bash changes
developer | D=/tmp/x; rm -r "$D$D" | '$D$D' has a variable or a substitution that is not one
developer | rm -r "$D"/* | the path '$D/*': its value can be empty. Write the path out, or
developer | rm -r "$D" | set the variable before, one time, with ~NAME=<text>~ as a command of its own
developer | TAR_OPTIONS=-v tar -tf /tmp/a.tar | TAR_OPTIONS can give tar an option that removes files
developer | D=/tmp/x; rm -r $D/a | '$D/a' has a variable or a substitution that is not one
developer | D=/tmp/x; rm -r $D/a | Write each path out, as in ~rm -r -- /tmp/x/a~, or start it with one variable
developer | D=/tmp/x; rm -r $D/a | that the same call sets, as in ~rm -r -- "${D:?}"/*~
developer | D=$(mktemp -d); rm -r "$D" | For a folder of ~mktemp -d~, write ~"${D:?}"~
developer | D=$(mktemp -d); n=$((n+1)); rm -r -- "${D:?}" | Another command of the call can also change the variable
developer | D=$(mktemp -d); [ $? -eq 0 ]; rm -r -- "${D:?}" | Quote the variable there, or put the ~rm~ in a call of
developer | rm -r {above}/* | '{above}/*' can name the files of other sessions. Write the names out
developer | rm -r /tmp | '/tmp' {why /tmp}
developer | rm -r {tmplink} | '{tmplink}' {why tmplink}
developer | rm -r {repo}/.git | is the top of a repository or a .git, or is in a .git or a bare repository
developer | xargs rm -r <l | the paths come when it runs. Write each path in full
developer | chmod -R u+w $D | literal absolute paths
developer | git clean -fdx x | literal absolute paths
developer | [[ a | [[ is open
developer | echo ${ | ${ is open
developer | case x in a b) ls;; esac | a case pattern has no )
developer | for x in a; do echo $(ls; | it ends too early
developer | env >f | Name the variables, as in ~printenv HOME PATH > <file>~
developer | rm -f {repo}/f | '{repo}/f' is not a place where this member removes files
developer | rm -f {repo}/f | only in its own worktree, in its own data or probe folder in outputs/, and below
developer | rm -f {repo}/f | For another place, ask the lead
developer | rm -f "$D/f" | the guard cannot know the path
developer | D=/tmp/x/; rm -f $D{a,b} | '$D{a,b}': bash expands braces before variables, so $D{a,b} is $Da and $Db
developer | D=/tmp/x/; rm -f $D{a,b} | End the name first, as in ~"$D"{a,b}~
developer | rm -f "$D/f" | set its variable one time with ~NAME=<text>~ in the same call
developer | xargs rm -f <l | xargs gives the paths when it runs. A member removes files only
lead | git push origin "$r" | the guard cannot know the ref '$r'
lead | rm -f {repo}/f | '{repo}/f' is not a place where the lead removes files
lead | rm -f {repo}/f | in a task folder outside worktrees/
lead | rm -f {repo}/f | For another place, ask the user
solo | rm -f /opt/none/f | only in the project
lead | git push origin :b | Ask the user to remove a remote branch
developer | git update-ref -d refs/heads/b | ask the lead for a change of another ref or worktree
lead | git update-ref -d refs/heads/b | ask the user for a change of another ref or worktree
developer | git myalias | Write an alias out in full, and ask the lead for another command
lead | git myalias | Write an alias out in full, and ask the user for another command
lead | git reset --hard | is not a worktree of a task with a brief for you. Ask the user
developer | gh pr list | Ask the lead for what you need from GitHub
lead | gh pr merge 5 | Ask the user to run another command
developer | claude mcp list | Ask the user, through the lead, to run it
lead | claude mcp list | Ask the user, through the lead, to run it
developer | unset CLAUDE_CONFIG_DIR | do not change CLAUDE_CONFIG_DIR
developer | agent-team judge ask /x | no member runs ~agent-team judge~: it can start claude, which no member runs
lead | agent-team judge | Ask the user, through the lead, when you need it
developer | c=judge; agent-team $c ask /x | No member controls the team or starts claude. Write the command out
lead | agent-team $(echo stop) | the guard cannot know the command of agent-team
developer | agent-team stop x | no member runs herdr or controls the team. Use SendMessage
developer | hc ls | no member runs herdr or controls the team. Use SendMessage
`

// temporaryReason returns the end of the reason of the rule of temporaryRule for
// folder.
func temporaryReason(t *testing.T, folder string) string {
	t.Helper()
	if temporaryRule(t, folder) == ruleRemoval {
		return "is not a place where this member removes files"
	}
	return "holds more than your own files"
}

// TestGuardReasons checks that the reason of a refusal says what to do
// instead, or what the guard could not read, and that it names no command that
// operating rule 1 forbids.
func TestGuardReasons(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	link := filepath.Join(f.root, "tmplink")
	err := os.Symlink("/tmp", link)
	if err != nil {
		t.Fatal(err)
	}
	fill := strings.NewReplacer("{repo}", f.root, "{above}", filepath.Dir(f.work), "~", "`", "{tmplink}", link,
		"{why /tmp}", temporaryReason(t, "/tmp"), "{why tmplink}", temporaryReason(t, link)).Replace
	compared := testutil.CountCases(t, 67)
	for _, row := range tableRows(t, reasonCases, 3) {
		command, want := fill(row[1]), fill(row[2])
		input := hookInput(t, guardBash, f.worktree, commandInput(command))
		reason := refusalReason(t, newGuardHook(t, f, row[0]), input)
		compared()
		if !strings.Contains(reason, want) {
			t.Errorf("%s: %s: reason = %q, want %q", row[0], command, reason, want)
		}
		for _, forbidden := range []string{"-delete", "rm -rf", "git clean"} {
			if strings.Contains(reason, forbidden) {
				t.Errorf("%s: %s: the reason %q names %s", row[0], command, reason, forbidden)
			}
		}
	}
}

// TestGuardReasonsMaskValues checks that a reason that shows a word of the call
// masks the value of each NAME=value in it, as the refusal log does.
func TestGuardReasonsMaskValues(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	guard := newGuardHook(t, f, memberLead)
	mkdirs(t, filepath.Join(f.scratch, "T=plainvalue", ".git"))
	compared := testutil.CountCases(t, 8)
	for _, command := range []string{
		"rm -f /none/T=plainvalue", `rm -f "$D/T=plainvalue"`, `git push origin "$r/T=plainvalue"`,
		"rm -r T=plainvalue", `rm -r "$D/T=plainvalue"`, "rm -r " + filepath.Dir(f.work) + "/T=plainvalue*",
		"rm -r /tmp/T=plainvalue/..",
		"rm -r " + f.scratch + "/T=plainvalue",
	} {
		reason := refusalReason(t, guard, hookInput(t, guardBash, f.root, commandInput(command)))
		compared()
		if strings.Contains(reason, "plainvalue") || !strings.Contains(reason, "T=***") {
			t.Errorf("%s: reason = %q, want the value masked", command, reason)
		}
	}
}

// TestGuardCdRecordReplaced checks that a cd writes its record in one step, so
// that a hook that runs at the same time reads a whole record: the new record
// is another file, not the old file written again.
func TestGuardCdRecordReplaced(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	g := newGuardHook(t, f, memberDev)
	record := filepath.Join(f.state, recordName)
	stat := func(command string) os.FileInfo {
		if got := runGuard(t, g, cdInput(t, f, new(run(wt, command, pass)))); got != pass {
			t.Fatalf("decision = %q, want pass", got)
		}
		info, err := os.Stat(record)
		if err != nil {
			t.Fatal(err)
		}
		return info
	}
	// keep holds the old file open, so that the file system cannot give its
	// number to the new file.
	first := stat(enterInner)
	keep, err := os.Open(record) //nolint:gosec // G304: the record of the test
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := keep.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})
	second := stat("cd renamed")
	if os.SameFile(first, second) {
		t.Error("the second cd wrote into the first record file")
	}
	if second.Mode().Perm() != 0o600 {
		t.Errorf("record mode = %v, want 0600", second.Mode().Perm())
	}
}

// TestGuardCdRecordTogether runs cd hooks and git hooks at the same time over
// one record. Each git hook runs in another folder than the target, so the
// guard refuses each one.
func TestGuardCdRecordTogether(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	g := newGuardHook(t, f, memberDev)
	enter := cdInput(t, f, new(run(wt, enterInner, pass)))
	git := cdInput(t, f, new(run(wt, "git status", ruleCd)))
	if got := runGuard(t, g, enter); got != pass {
		t.Fatalf("decision = %q, want pass", got)
	}
	const pairs = 12
	compared := testutil.CountCases(t, 2*pairs)
	var wg sync.WaitGroup
	for i := range 2 * pairs {
		stdin, want := enter, pass
		if i%2 == 1 {
			stdin, want = git, ruleCd
		}
		wg.Go(func() {
			cmd := hookProcess(t, g.script)
			cmd.Stdin = strings.NewReader(stdin)
			out, err := hookOutputWithin(cmd, productLimit)
			compared()
			if err != nil || (want == pass) != (len(out) == 0) {
				t.Errorf("hook %d: output %q, err %v, want %s", i, out, err, want)
			}
		})
	}
	wg.Wait()
}

// TestGuardCdReason checks that the refusal of the record says how to go on,
// and holds no value that the log masks.
func TestGuardCdReason(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	cdFolders(t, f)
	g := newGuardHook(t, f, memberDev)
	if got := runGuard(t, g, cdInput(t, f, new(run(wt, "cd '{wt}/TOKEN=plainvalue'", pass)))); got != pass {
		t.Fatalf("decision = %q, want pass", got)
	}
	reason := refusalReason(t, g, cdInput(t, f, new(run(wt, "git status", ruleCd))))
	if !strings.HasPrefix(reason, ruleCd+":") || !strings.Contains(reason, "cd '"+f.worktree+"'") {
		t.Errorf("reason = %q, want the cd rule with the way to go on", reason)
	}
	if strings.Contains(reason, "plainvalue") {
		t.Errorf("reason = %q holds a masked value", reason)
	}
	if !strings.Contains(reason, "not in '") {
		t.Errorf("reason = %q, want the folder of the last cd", reason)
	}
	for _, cd := range []string{"cd -", `cd "$DIR"`} {
		if got := runGuard(t, g, cdInput(t, f, new(run(wt, cd, pass)))); got != pass {
			t.Fatalf("decision = %q, want pass", got)
		}
		reason = refusalReason(t, g, cdInput(t, f, new(run(wt, "git status", ruleCd))))
		if !strings.Contains(reason, "cannot know the folder") {
			t.Errorf("%s: reason = %q, want that the guard cannot know the folder", cd, reason)
		}
	}
}
