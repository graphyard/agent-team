// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"cmp"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/teamcore"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	taskFlag   = "--task"
	prefixFlag = "--hc-prefix"
	envFlag    = "--print-env"
	dashes     = "--"
	mySession  = "mine"
	runRecord  = `{"schema":1,"core":"c-mine","members":{"reviewer":"t1"}}`
)

// builtTeam is a built session: its folder, and the run of a command that works
// next to it.
type builtTeam struct {
	dir  string
	exec func(args ...string) result
	// proc is the folder of the processes, and root the one of the project.
	proc, root string
	// from returns exec for the working folder dir.
	from func(dir string) func(args ...string) result
}

// builtSession builds the session "mine" of the fixture, with a proc folder and
// the environment vars for its commands.
func builtSession(t *testing.T, vars ...string) *builtTeam {
	t.Helper()
	f := lockedFixture(t)
	dir := strings.TrimSpace(f.mustOK(t, nameBuild, idFlag, mySession))
	b := &builtTeam{dir: dir, root: f.root, proc: filepath.Join(f.root, "proc")}
	b.core(t, 5, "serve", "c-mine", dir)
	b.from = func(folder string) func(args ...string) result {
		return func(args ...string) result {
			var out, errb bytes.Buffer
			code := run(context.Background(), args, &out, &errb, environment{
				dir:  folder,
				host: &teamcore.Host{Environ: vars, Proc: b.proc, Stdin: strings.NewReader("input")},
			})
			return result{code, out.String(), errb.String()}
		}
	}
	b.exec = b.from(filepath.Dir(dir))
	return b
}

// core adds a process of the core name with the folders of the session folder
// dir.
func (b *builtTeam) core(t *testing.T, pid int, role, name, dir string) {
	t.Helper()
	folder := filepath.Join(b.proc, strconv.Itoa(pid))
	write(t, filepath.Join(folder, "cmdline"), "/bin/herdr-core\x00"+role+"\x00")
	write(t, filepath.Join(folder, "environ"),
		"HC_SESSION="+name+"\x00XDG_CONFIG_HOME="+filepath.Join(dir, "herdr", "config")+"\x00")
}

// TestTeamCommandUsage checks each error in the command line.
func TestTeamCommandUsage(t *testing.T) {
	t.Parallel()
	cases := [][]string{
		{nameStart},
		{nameStart, "s", extra},
		{nameStart, "s", taskFlag, "f"},
		{nameStart, "--app", "s"},
		{nameStop, "s", extra},
		{nameStop, "--keep", "s"},
		{nameStatus, "s", extra},
		{nameHC},
		{nameHC, "s"},
		{nameHC, "s", dashes},
		{nameHC, "s", "ls"},
		{nameHC, "s", "ls", dashes},
		{nameHC, "ls"},
		{nameHC, dashes},
		{nameHC, "s", extra, dashes, "ls"},
		{nameHC, envFlag, "s", extra},
		{nameHC, envFlag, "s", dashes, "ls"},
	}
	compared := testutil.CountCases(t, 17)
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			defer compared()
			var out, errb bytes.Buffer
			code := run(context.Background(), args, &out, &errb, environment{})
			want := "\nusage: agent-team " + specs()[args[0]].synopsis + "\n"
			if code != 2 || out.Len() > 0 || !strings.HasSuffix(errb.String(), want) {
				t.Errorf("code %d, stdout %q, stderr %q; want 2 and the usage line", code, &out, &errb)
			}
		})
	}
}

// TestPassEnvRefusals checks that lock, validate and build refuse a name in
// pass_env that start or the launch sets, or that would pass a login, and that
// the session of a build has the other names, sorted.
func TestPassEnvRefusals(t *testing.T) {
	t.Parallel()
	const caller = "a login or a setting of the Claude session or the core of the caller"
	const sets = "sets it for each member"
	file := func(f fixture) string { return filepath.Join(f.root, project.DirName, "project.yaml") }
	compared := testutil.CountCases(t, 37)
	for names, want := range map[string]string{
		"HC_X":                       "pass_env has HC_X: it is " + caller,
		"CLAUDE_X":                   "pass_env has CLAUDE_X: it is " + caller,
		"ANTHROPIC_X":                "pass_env has ANTHROPIC_X: it is " + caller,
		"AI_AGENT":                   "pass_env has AI_AGENT: it is " + caller,
		"GIT_CONFIG_X":               "pass_env has GIT_CONFIG_X: agent-team " + sets,
		"XDG_CONFIG_HOME":            "pass_env has XDG_CONFIG_HOME: agent-team " + sets,
		"XDG_STATE_HOME":             "pass_env has XDG_STATE_HOME: agent-team " + sets,
		"AGENT_TEAM_USER_CLAUDE_DIR": "pass_env has AGENT_TEAM_USER_CLAUDE_DIR: agent-team " + sets,
		"AGENT_TEAM_MEMBER_ENV":      "pass_env has AGENT_TEAM_MEMBER_ENV: agent-team " + sets,
		"DISABLE_AUTOUPDATER":        "pass_env has DISABLE_AUTOUPDATER: agent-team " + sets,
		"A=B":                        "/pass_env/0",
		"A, A":                       "/pass_env",
	} {
		for _, command := range []string{nameLock, nameValidate, nameBuild} {
			t.Run(names+" "+command, func(t *testing.T) {
				t.Parallel()
				defer compared()
				f := newFixture(t, "v1")
				write(t, file(f), readFile(t, file(f))+"pass_env: ["+names+"]\n")
				r := f.exec(command)
				if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, file(f)) ||
					!strings.Contains(r.stderr, want) {
					t.Errorf("%+v, want code 1 with the file and %q", r, want)
				}
			})
		}
	}
	t.Run("names that pass", func(t *testing.T) {
		t.Parallel()
		defer compared()
		f := newFixture(t, "v1")
		write(t, file(f), readFile(t, file(f))+"pass_env: [SSH_AUTH_SOCK, HCX]\n")
		f.mustOK(t, nameLock)
		s, err := session.Open(strings.TrimSpace(f.mustOK(t, nameBuild)))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"HCX", "SSH_AUTH_SOCK"}; !slices.Equal(s.PassEnv, want) {
			t.Errorf("PassEnv = %q, want %q", s.PassEnv, want)
		}
	})
}

// TestStartCommand checks that the command passes its flags on: each error comes
// from the check of the flag, and the folder is relative to the working folder.
func TestStartCommand(t *testing.T) {
	t.Parallel()
	// A long value: the command masks it in each message, also in a path.
	const login = "CLAUDE_CODE_OAUTH_TOKEN=QWERTZUIOPYXCVBNMLKJ"
	b := builtSession(t, login, "HOME=/none")
	dir := b.dir
	compared := testutil.CountCases(t, 4)
	for name, c := range map[string]struct {
		args []string
		want string
	}{
		"session": {
			[]string{nameStart, "none"}, filepath.Join(filepath.Dir(dir), "none") + " is not a session folder\n",
		},
		"prefix": {[]string{nameStart, prefixFlag, "A", mySession}, `"A"`},
		"task":   {[]string{nameStart, taskFlag, "no-task", mySession}, filepath.Join(filepath.Dir(dir), "no-task")},
		"no hc":  {[]string{nameStart, mySession}, "hc is not on the PATH\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			r := b.exec(c.args...)
			if r.code != 1 || r.stdout != "" || !strings.HasPrefix(r.stderr, "agent-team: ") ||
				!strings.Contains(r.stderr, c.want) {
				t.Errorf("%+v, want code 1 with %q", r, c.want)
			}
		})
	}
}

func TestStopCommand(t *testing.T) {
	t.Parallel()
	b := builtSession(t)
	dir := b.dir
	write(t, filepath.Join(dir, "run.json"), `{"schema":1,"core":"c-other"}`)
	// The core of the folder has another name than the record.
	r := b.exec(nameStop, mySession)
	if r.code != 1 || r.stderr != "agent-team: hc is not on the PATH\n" {
		t.Errorf("%+v, want an error on hc", r)
	}
	err := os.Remove(filepath.Join(filepath.Dir(dir), "..", "..", "proc", "5", "cmdline"))
	if err != nil {
		t.Fatal(err)
	}
	r = b.exec(nameStop, dir)
	if r.code != 0 || r.stderr != "" || !strings.HasPrefix(r.stdout, "c-other was not running\nkept "+dir+"\n") {
		t.Errorf("%+v, want code 0 and the folder", r)
	}
}

// TestHCCommand checks that the command passes the arguments, the streams and
// the exit code of a program with the name hc.
func TestHCCommand(t *testing.T) {
	t.Parallel()
	bin := t.TempDir()
	const script = "#!/bin/sh\necho \"$*\"\n/bin/cat\necho no >&2\nexit 9\n"
	err := os.WriteFile(filepath.Join(bin, nameHC), []byte(script), 0o700) //nolint:gosec // G306: a program
	if err != nil {
		t.Fatal(err)
	}
	b := builtSession(t, "PATH="+bin, "HC_SCOPE=x")
	dir, command := b.dir, b.exec
	r := command(nameHC, mySession, dashes, "ls", "--all")
	if r.code != 1 || !strings.Contains(r.stderr, "run agent-team start") {
		t.Errorf("%+v, want an error for a team that never started", r)
	}
	write(t, filepath.Join(dir, "run.json"), runRecord)
	r = command(nameHC, mySession, dashes, "ls", "--all")
	if want := (result{9, "ls --all\ninput", "no\n"}); r != want {
		t.Errorf("%+v, want %+v", r, want)
	}
	// Without the folder, and with an argument of hc that has the name of a flag
	// of the command.
	for _, folder := range [][]string{{}, {mySession}} {
		r = command(slices.Concat([]string{nameHC}, folder, []string{dashes, "ls", envFlag})...)
		if want := (result{9, "ls --print-env\ninput", "no\n"}); r != want {
			t.Errorf("%q: %+v, want %+v", folder, r, want)
		}
	}
	for _, folder := range [][]string{{}, {dir}} {
		r = command(append([]string{nameHC, envFlag}, folder...)...)
		if r.code != 0 || !strings.HasPrefix(r.stdout, "unset HC_SCOPE\nexport HC_SESSION='c-mine'\n") {
			t.Errorf("%q: %+v, want the environment", folder, r)
		}
	}
}

// TestStatusCommand checks that status finds the team and names its folder, and
// that a member that ended is no failure of the command.
func TestStatusCommand(t *testing.T) {
	t.Parallel()
	bin := t.TempDir()
	const script = `#!/bin/sh
case $1 in
ls) echo '{"terminals":[],"hidden_finished":1}' ;;
get) echo '{"state":"finished","exit_code":4,"finished_ms":null,"status":null}' ;;
*) echo bye ;;
esac
`
	err := os.WriteFile(filepath.Join(bin, nameHC), []byte(script), 0o700) //nolint:gosec // G306: a program
	if err != nil {
		t.Fatal(err)
	}
	b := builtSession(t, "PATH="+bin)
	write(t, filepath.Join(b.dir, "run.json"), runRecord)
	r := b.exec(nameStatus)
	if r.code != 0 || r.stderr != "" || !strings.HasPrefix(r.stdout, "session: "+b.dir+"\n") {
		t.Errorf("%+v, want code 0 and the folder first", r)
	}
	for _, part := range []string{
		"\nlead                  not started\n", "\nreviewer              ended        exit code 4\n",
		"\n== reviewer\nbye\n",
	} {
		if !strings.Contains(r.stdout, part) {
			t.Errorf("stdout has no %q:\n%s", part, r.stdout)
		}
	}
	given := b.exec(nameStatus, b.dir)
	if "session: "+b.dir+"\n"+given.stdout != r.stdout {
		t.Errorf("with the folder: %+v, want the same lines after the first", given)
	}
}

// findCase is a set of running cores for a command without a session.
type findCase struct {
	// prepare changes the cores, and returns the working folder and the end of
	// the error; "" is the error of the session b.dir, which was found.
	prepare func(t *testing.T, b *builtTeam) (string, string)
}

// findCases returns the cases of TestFindSession by their names. The core of the
// team c-mine runs before each one.
func findCases() map[string]findCase {
	stopMine := func(t *testing.T, b *builtTeam) {
		t.Helper()
		remove(t, filepath.Join(b.proc, "5", "cmdline"))
	}
	none := func(root string) string { return "no team of " + root + " runs\n" }
	return map[string]findCase{
		"one": {func(_ *testing.T, b *builtTeam) (string, string) { return b.root, "" }},
		"none": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			stopMine(t, b)
			return b.root, none(b.root)
		}},
		"two": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			other := filepath.Join(filepath.Dir(b.dir), "other")
			b.core(t, 6, "hold", "c-other", other)
			return b.root, "more than one team of " + b.root + " runs: name the session\n" +
				b.dir + " (team default, core c-mine)\n" + other + " (core c-other)\n"
		}},
		"of another project": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			stopMine(t, b)
			other := filepath.Join(t.TempDir(), project.DirName, "sessions", "theirs")
			b.core(t, 6, "serve", "c-theirs", other)
			// A core that a person made in another folder is no team.
			b.core(t, 7, "serve", "c-hand", t.TempDir())
			return b.root, none(b.root) + "other projects:\n" + other + " (core c-theirs)\n"
		}},
		"unreadable": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			skipRoot(t)
			b.core(t, 6, "serve", "c-x", "/x")
			write(t, filepath.Join(b.proc, "6", "status"), "Uid:\t"+strconv.Itoa(os.Getuid())+"\t0\t0\t0\n")
			chmod(t, filepath.Join(b.proc, "6", "environ"), 0, filePerm)
			return b.root, "cannot read the environment of herdr-core (PID 6), so its team is not known\n"
		}},
		"the folder is gone": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			stopMine(t, b)
			gone := filepath.Join(filepath.Dir(b.dir), "gone")
			b.core(t, 6, "serve", "c-gone", gone)
			return b.root, gone + " is not a session folder\n"
		}},
		"no process folder": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			b.proc = filepath.Join(t.TempDir(), "none")
			return b.root, "cannot look for the team on this system: name the session\n"
		}},
		"through a link": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			link := filepath.Join(t.TempDir(), "link")
			err := os.Symlink(b.root, link)
			if err != nil {
				t.Fatal(err)
			}
			rel, err := filepath.Rel(b.root, b.dir)
			if err != nil {
				t.Fatal(err)
			}
			b.core(t, 5, "serve", "c-mine", filepath.Join(link, rel))
			return b.root, ""
		}},
		"from a worktree": {func(t *testing.T, b *builtTeam) (string, string) {
			t.Helper()
			tree := t.TempDir()
			write(t, filepath.Join(tree, project.DirName, "project.yaml"), "default_team: project:teams/dev\n")
			return tree, none(tree) + "other projects:\n" + b.dir + " (team default, core c-mine)\n"
		}},
	}
}

// TestFindSession checks the session that a command uses when the command line
// names none: the one team of the project that runs.
func TestFindSession(t *testing.T) {
	t.Parallel()
	commands := map[string][]string{
		nameStop: {nameStop}, nameStatus: {nameStatus}, nameHC: {nameHC, dashes, "ls"},
	}
	compared := testutil.CountCases(t, 9*3)
	for name, c := range findCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := builtSession(t)
			write(t, filepath.Join(b.dir, "run.json"), runRecord)
			folder, want := c.prepare(t, b)
			for command, args := range commands {
				out := ""
				if want == "" || strings.HasSuffix(want, "gone is not a session folder\n") {
					found := cmp.Or(strings.TrimSuffix(want, " is not a session folder\n"), b.dir)
					if command != nameHC {
						out = "session: " + found + "\n"
					}
				}
				// The host of the test has no program hc.
				err := cmp.Or(want, "hc is not on the PATH\n")
				if r := b.from(folder)(args...); r != (result{1, out, "agent-team: " + err}) {
					t.Errorf("%s: %+v, want %q and the error %q", command, r, out, err)
				}
				compared()
			}
		})
	}
}

// TestFindSessionNeedsProject checks a command with no session in a folder of
// no project.
func TestFindSessionNeedsProject(t *testing.T) {
	t.Parallel()
	r := builtSession(t).from(t.TempDir())(nameStop)
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, project.DirName) {
		t.Errorf("stop outside a project: %+v, want an error that names %s", r, project.DirName)
	}
}

// TestExitError checks the text of an exit code, which no command prints.
func TestExitError(t *testing.T) {
	t.Parallel()
	if got := (&exitError{9}).Error(); got != "exit code 9" {
		t.Errorf("Error() = %q, want exit code 9", got)
	}
}

// TestCommandsInDocs checks that the usage text, the README and the design have
// the usage line of each command.
func TestCommandsInDocs(t *testing.T) {
	t.Parallel()
	names := make([]string, 0, len(specs()))
	for name := range specs() {
		names = append(names, name)
	}
	slices.Sort(names)
	pages := map[string]string{"usage": usage}
	for _, page := range []string{"README.md", "docs/20-config-generator.md"} {
		data, err := os.ReadFile(filepath.Join("..", "..", page)) //nolint:gosec // G304: a page of the repository.
		if err != nil {
			t.Fatal(err)
		}
		pages[page] = string(data)
	}
	compared := 0
	for _, name := range names {
		line := specs()[name].synopsis
		for page, text := range pages {
			compared++
			// The usage text pads the line. The pages have it as code in a table.
			form := "| `agent-team " + line + "` |"
			if page == "usage" {
				form = "\n  " + line + "  "
			}
			if !strings.Contains(text, form) {
				t.Errorf("%s has no %q", page, form)
			}
		}
	}
	if compared != 36 {
		t.Errorf("compared %d lines, want 36: 12 commands in 3 texts", compared)
	}
}

// TestSystemEnvironment checks that the program gives the environment and the
// stdin of its process to the commands.
func TestSystemEnvironment(t *testing.T) {
	t.Parallel()
	host := systemEnvironment().host
	if len(host.Environ) == 0 || !slices.Equal(host.Environ, os.Environ()) ||
		host.Stdin != os.Stdin || host.Proc != "" {
		t.Errorf("host %+v, want the environment and the stdin of the process", host)
	}
}
