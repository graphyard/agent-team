// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session_test

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/judge"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	programVar = "AGENT_TEAM_PROGRAM="
	stubJudge  = "judge"
	// oddFolder has a name that env reads as a variable.
	oddFolder = "a=b"
	usualPath = ":/usr/bin:/bin"
	// textFolder has a claude that is a text with no "#!" line.
	textFolder = "text"
	// judgeOff starts the log of a member with no judge.
	judgeOff = "the judge is off: "
	aToken   = judge.TokenVar + "=made-up-word"
	// served is the log of the service of a member with the judge on, and CLAUDE is its claude.
	served = "PID unset judge serve --parent PID --claude CLAUDE FOLDER\n"
	// relativeClaude has its claude in a relative folder of the PATH.
	relativeClaude = "claude, relative"
)

// shells returns the shells that run a launch script: sh, and bash, because the sh of macOS is a bash.
func shells() []string { return []string{"sh", "bash"} }

// TestMain runs the tests, or agent-team judge ask <folder> -- <arguments> when the
// arguments are those of the stand-in.
func TestMain(m *testing.M) {
	if len(os.Args) > 4 && os.Args[1] == stubJudge && os.Args[2] == "ask" {
		err := judge.Ask(&judge.AskOptions{
			Dir: os.Args[3], Args: os.Args[5:], Environ: os.Environ(), Stdin: os.Stdin, Stdout: os.Stdout,
			Stderr: os.Stderr,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "agent-team:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	m.Run()
}

// judgeCase is one start of a member with a judge.
type judgeCase struct {
	path    string // path is the PATH.
	program string // program is the entry with AGENT_TEAM_PROGRAM, or "".
	claude  string // claude is the program that the member runs, or "" for none.
	log     string // log is the text of the log, when a log can be there.
	left    string // left is the PATH that a wrapper gives to claude, or "" for path.
	shown   string // shown is a text that the terminal shows.
}

// judgeCases returns the rows of the table of faults of the launch script.
func judgeCases(t *testing.T) map[string]judgeCase {
	t.Helper()
	base, stub := t.TempDir(), testutil.Testdata(t, stubJudge)
	odd, blocked := filepath.Join(base, oddFolder), filepath.Join(base, "blocked")
	err := errors.Join(os.Mkdir(blocked, dirPerm), os.Symlink(stub, odd),
		os.WriteFile(filepath.Join(blocked, "claude"), nil, filePerm))
	if err != nil {
		t.Fatal(err)
	}
	own, program := filepath.Join(stub, "claude"), programVar+filepath.Join(stub, "agent-team")
	const (
		claudeOff  = judgeOff + "the path of claude is not usable\n"
		programOff = judgeOff + "AGENT_TEAM_PROGRAM has no usable path\n"
	)
	usual := stubPath(t, stubJudge)
	cases := map[string]judgeCase{
		"usual":               {usual, program, own, served, "", ""},
		"claude, a file":      {blocked + ":" + usual, program, own, served, "", ""},
		"claude, with =":      {odd + usualPath, program, filepath.Join(odd, "claude"), claudeOff, "", ""},
		relativeClaude:        {"rel" + usualPath, program, "rel/claude", claudeOff, "", ""},
		"claude, none":        {"/usr/bin:/bin", program, "", judgeOff + "there is no claude to run\n", "", ""},
		"claude, only a file": {blocked + usualPath, program, "", judgeOff + "there is no claude to run\n", "", ""},
		"program, none":       {usual, "", own, programOff, "", ""},
		"program, relative":   {usual, programVar + "rel/agent-team", own, programOff, "", ""},
		"program, with =":     {usual, programVar + odd + "/agent-team", own, programOff, "", ""},
		"program, gone":       {usual, programVar + "/gone/x", own, judgeOff + "/gone/x is not there\n", "", ""},
		"program, no command": {usual, programVar + stub + "/old", own, "unknown command \"judge serve\"\n", "", ""},
		"no log":              {usual, program, own, served, "", ""},
		"no log, no program":  {usual, "", own, programOff, "", ""},
		noToken:               {usual, program, own, judgeOff + "there is no token\n", "", ""},
		blankToken:            {usual, program, own, judgeOff + "there is no token\n", "", ""},
	}
	wrap := filepath.Join(stub, "wrap")
	for name, left := range map[string]string{"exec": usual, "child": usual, "skip": wrap + "/skip:" + usual} {
		dir := filepath.Join(wrap, name)
		log := strings.Replace(served, "CLAUDE", dir+"/claude", 1)
		cases["wrapper, "+name] = judgeCase{dir + ":" + usual, program, own, log, left, ""}
	}
	const wayOut = "put the folder of the real claude first on the PATH\n"
	served1 := strings.Replace(served, "CLAUDE", wrap+"/exec/claude", 1)
	text, broken := filepath.Join(stub, textFolder), filepath.Join(stub, "broken")
	cases["wrapper, then a text"] = judgeCase{
		wrap + "/exec:" + text + ":" + usual, program, text + "/claude", served1, text + ":" + usual, "",
	}
	cases["wrapper, then one that cannot run"] = judgeCase{
		wrap + "/exec:" + broken + ":" + usual, program, own, served1, broken + ":" + usual,
		"agent-team: passed over " + broken + "/claude: no such file or directory\n",
	}
	cases["wrapper with its own login"] = judgeCase{
		wrap + "/login:" + usual, program, "", "", "",
		"agent-team: refused: this claude only passes on the one model call of TokenEconomizer. " +
			"If claude is a wrapper, " + wayOut,
	}
	cases["wrapper with a clean environment"] = judgeCase{
		wrap + "/clean:" + usual, program, "", "", "",
		"AGENT_TEAM_PROGRAM: is not set: start the team with agent-team start. If claude is a wrapper, " + wayOut,
	}
	cases[oldList] = cases["wrapper, skip"]
	cases["wrapper, no next claude"] = judgeCase{
		wrap + "/exec" + usualPath, program, "", "", "",
		"agent-team: there is no other claude on the PATH: " + wayOut,
	}
	return cases
}

// The cases in which more than the rows of judgeCases differs.
const (
	noToken    = "no token"
	blankToken = "a blank token"
	inChild    = "wrapper, child"
	// oldList is a start from a member, which has a list of its own.
	oldList = "wrapper, with an old list"
)

// TestLaunchJudge runs the launch script of a member with a judge, in each row of
// the table of faults (section 9.2 of the generator design). The member always
// starts when there is a real claude, with its arguments and with no other variable.
// The parent of the service is the member, or the wrapper that started the member as
// its child.
func TestLaunchJudge(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	compared := testutil.CountCases(t, 48)
	cases := judgeCases(t)
	for _, shell := range shells() {
		for name, c := range cases {
			t.Run(shell+", "+name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				c.run(t, shell, name, judgeFolder(t, name))
			})
		}
	}
}

// noMember reports whether a wrapper runs and no claude behind it.
func (c *judgeCase) noMember() bool { return c.claude == "" && strings.Contains(c.path, "/wrap/") }

// judgeFolder makes the judge folder for the case name and returns its path. A case
// with no log gets the path of a folder that is not there.
func judgeFolder(t *testing.T, name string) string {
	t.Helper()
	base := filepath.Join(t.TempDir(), "it's a base")
	folder := filepath.Join(base, stubJudge)
	err := errors.Join(os.MkdirAll(folder, dirPerm),
		os.Symlink(testutil.Testdata(t, stubJudge, "bin"), filepath.Join(folder, "bin")),
		os.WriteFile(filepath.Join(folder, "stand-in"), session.StandInScript(folder), filePerm),
		os.Symlink(testutil.Testdata(t, stubJudge), filepath.Join(base, "rel")))
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(name, "no log") {
		return filepath.Join(base, "gone")
	}
	return folder
}

// run starts the member of the case c with its name in shell with the folder of the
// judge folder, and compares what it and the service print. With no folder there can
// be no log.
func (c *judgeCase) run(t *testing.T, shell, name, folder string) {
	t.Helper()
	if c.noMember() {
		noWait(t, folder)
	}
	log := filepath.Join(folder, "log")
	wait := log
	_, gone := os.Stat(folder)
	if gone != nil {
		wait = ""
	}
	args := []string{"--model", "it's", "-p"}
	cmd := launchCommand(t, shell, folder, args)
	if name == relativeClaude {
		c.usePrinted(t, shell, cmd.Dir)
	}
	cmd.Env = c.environ(name, wait)
	var got, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &got, &errOut
	err := toEnd(t, cmd)
	pids, rest, _ := strings.Cut(got.String(), "\n")
	pid, parent, _ := strings.Cut(pids, " ")
	if name == inChild {
		pid = parent
	}
	path := cmp.Or(c.left, c.path)
	if !strings.HasPrefix(c.log, judgeOff) {
		path = folder + "/bin:" + path
	}
	want := strings.Join(slices.Concat([]string{c.claude, path, "unset"}, args), "\n") + "\n"
	if c.claude == "" {
		want = ""
	}
	if rest != want || (err == nil) != (c.claude != "") {
		t.Errorf("the member: %v, printed\n%q\nwant\n%q\nstandard error:\n%s", err, rest, want, &errOut)
	}
	runs := strings.Count(c.path, "/wrap/")
	if n := strings.Count(errOut.String(), "the wrapper runs\n"); n != runs {
		t.Errorf("the wrapper runs %d times, want %d", n, runs)
	}
	shown := c.shown
	switch {
	case c.noMember():
	case gone != nil:
		shown = log
	default:
		c.compareLog(t, pid, folder)
	}
	if !strings.Contains(errOut.String(), shown) {
		t.Errorf("the terminal shows %q, want an error with %s", &errOut, shown)
	}
}

// usePrinted changes the row of a claude in a relative folder of the PATH by what shell prints for it in the
// folder dir. dash prints the relative path, which turns the judge off. A bash with the name sh prints the full
// path, which the launch script can use.
func (c *judgeCase) usePrinted(t *testing.T, shell, dir string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), shell, "-c", "command -v claude")
	cmd.Dir, cmd.Env = dir, []string{"PATH=" + c.path}
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	physical, err := filepath.EvalSymlinks(dir) // The folder as the shell names it.
	if err != nil {
		t.Fatal(err)
	}
	switch found := strings.TrimSuffix(string(out), "\n"); found {
	case c.claude:
	case filepath.Join(physical, c.claude):
		c.claude, c.log = found, served
	default:
		t.Fatalf("%s prints %q for the claude in a relative folder of the PATH", shell, found)
	}
}

// noWait makes the file with which the service in folder does not wait for the member.
func noWait(t *testing.T, folder string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(filepath.Dir(folder), "started"), nil, filePerm)
	if err != nil {
		t.Fatal(err)
	}
}

// launchCommand returns the launch script in shell for a member with the judge folder and
// the arguments args of claude.
func launchCommand(t *testing.T, shell, folder string, args []string) *exec.Cmd {
	t.Helper()
	script, err := session.WriteLaunchWithJudge("s1", "dev", "t-dev-s1", folder, &claude.Output{Args: args})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), shell, "-c", string(script)) //nolint:gosec // a script of the test.
	cmd.Dir = filepath.Dir(folder)
	return cmd
}

// firstEnd is the end of a member whose first claude on the PATH is a file that is no
// usual program.
type firstEnd struct {
	code  int
	ran   string // ran is the folder of the claude that ran, or "" for none.
	shown string // shown is in the error of the terminal, or "" for no error.
}

// TestLaunchFirstClaude starts a member whose first claude on the PATH cannot run, is
// empty or is a text with no "#!" line. The second one works. With the judge on, env
// gets the path of the first one. With the judge off, env gets the name, and passes over
// a claude whose interpreter is gone.
func TestLaunchFirstClaude(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	stub := testutil.Testdata(t, stubJudge)
	// env gives a file with an unknown format to this shell.
	//nolint:gosec // G204: a file of the test.
	byShell := exec.CommandContext(t.Context(), "/bin/sh", filepath.Join(stub, "binary", "claude"))
	err := byShell.Run()
	exit, ok := errors.AsType[*exec.ExitError](err)
	if !ok || !exit.Exited() {
		t.Fatalf("a shell runs the binary of another format, or gives no answer: %v", err)
	}
	refused := firstEnd{byShell.ProcessState.ExitCode(), "", "binary/claude"}
	byText := firstEnd{0, filepath.Join(stub, textFolder), ""}
	compared := testutil.CountCases(t, 16)
	for first, c := range map[string]struct{ on, off firstEnd }{
		"broken":   {firstEnd{127, "", "No such file or directory"}, firstEnd{0, stub, ""}},
		"nothing":  {},
		textFolder: {byText, byText},
		"binary":   {refused, refused},
	} {
		for judged, want := range map[string]firstEnd{"judge on": c.on, noToken: c.off} {
			for _, shell := range shells() {
				t.Run(strings.Join([]string{first, judged, shell}, ", "), func(t *testing.T) {
					t.Parallel()
					defer compared()
					want.compare(t, shell, judged, filepath.Join(stub, first))
				})
			}
		}
	}
}

// compare starts a member in shell with the folder first at the start of the PATH, and
// compares its end with e. The name judged is that of a case of environ, and the log
// must agree with it.
func (e *firstEnd) compare(t *testing.T, shell, judged, first string) {
	t.Helper()
	stub := testutil.Testdata(t, stubJudge)
	c := judgeCase{
		path: first + ":" + stubPath(t, stubJudge), program: programVar + filepath.Join(stub, "agent-team"),
	}
	folder := judgeFolder(t, judged)
	noWait(t, folder)
	log := filepath.Join(folder, "log")
	cmd := launchCommand(t, shell, folder, nil)
	cmd.Env = c.environ(judged, log)
	var got, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &got, &errOut
	err := toEnd(t, cmd)
	ran := ""
	if lines := strings.Split(got.String(), "\n"); len(lines) > 1 {
		ran = filepath.Dir(lines[1])
	}
	if code := cmd.ProcessState.ExitCode(); code != e.code || ran != e.ran {
		t.Errorf("%v: code %d, ran %q; want %+v", err, code, ran, *e)
	}
	if shown := errOut.String(); !strings.Contains(shown, e.shown) || (shown == "") != (e.shown == "") {
		t.Errorf("the terminal shows %q, want %q", shown, e.shown)
	}
	text, err := os.ReadFile(log) //nolint:gosec // G304: a file of the test.
	if off := strings.HasPrefix(string(text), judgeOff); err != nil || off != (judged == noToken) {
		t.Errorf("%s: %v, the log has %q", judged, err, text)
	}
}

// environ returns the environment of the launch script in the case c with its name.
// The member waits for the file wait; "" is none.
func (c *judgeCase) environ(name, wait string) []string {
	env := []string{"PATH=" + c.path, "ASK=" + os.Args[0], "WAIT=" + wait}
	switch name {
	case noToken:
	case blankToken:
		env = append(env, judge.TokenVar+"= \t\n\v\f\r")
	default:
		env = append(env, aToken)
	}
	if c.program != "" {
		env = append(env, c.program)
	}
	env = append(env, "SSH_AUTH_SOCK=/dropped", session.MemberEnv(env, nil))
	if name == oldList {
		env = append(env, judge.TriedVar+"=/of/the/caller")
	}
	return env
}

// compareLog compares the log in folder with that of c for the member pid.
func (c *judgeCase) compareLog(t *testing.T, pid, folder string) {
	t.Helper()
	log := filepath.Join(folder, "log")
	text, err := os.ReadFile(log) //nolint:gosec // G304: a file of the test.
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("PID", pid, "CLAUDE", c.claude, "FOLDER", folder).Replace(c.log)
	if string(text) != want {
		t.Errorf("the log has\n%q\nwant\n%q", text, want)
	}
}

// toEnd runs cmd and waits until each process that it started has ended: they all
// hold one end of a pipe. It returns the error of cmd.
func toEnd(t *testing.T, cmd *exec.Cmd) error {
	t.Helper()
	read, held, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close() //nolint:errcheck // Nothing is in it.
	cmd.ExtraFiles = []*os.File{held}
	err = cmd.Start()
	bad := held.Close()
	if err == nil {
		err = cmd.Wait()
	}
	_, open := io.Copy(io.Discard, read)
	if bad != nil || open != nil {
		t.Fatal(bad, open)
	}
	return err //nolint:wrapcheck // The test compares it with nil.
}

// TestJudgeFolderMode checks the judge folder of a build: its mode, those of its
// program, and that the program runs agent-team with the folder and with each
// argument after "--". Without a path of agent-team the program fails and names
// the way to start.
func TestJudgeFolderMode(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "it's a repo")
	dir := build(t, open(t, newProject(t, root, nil, nil), t.TempDir()), session.Options{ID: "modes"})
	folder := filepath.Join(dir, "machines", "local", developer, "judge")
	compared := testutil.CountCases(t, 2)
	for name, want := range map[string]fs.FileMode{"": 0o700, "bin/claude": 0o755} {
		compared()
		info, err := os.Stat(filepath.Join(folder, name))
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("judge/%s: %v, %v; want the mode %v", name, info, err, want)
		}
	}
	ask := func(env ...string) (string, error) {
		//nolint:gosec // G204: a script of the build.
		cmd := exec.CommandContext(t.Context(), "sh", filepath.Join(folder, "bin", "claude"), "-p", "it's", "")
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	got, err := ask(programVar + testutil.Testdata(t, stubJudge, "agent-team"))
	if want := "judge\nask\n" + folder + "\n--\n-p\nit's\n\n"; err != nil || got != want {
		t.Errorf("the stand-in: %v, %q; want %q", err, got, want)
	}
	got, err = ask()
	if err == nil || !strings.Contains(got, "start the team with agent-team start") {
		t.Errorf("the stand-in with no program: %v, %q; want an error that names agent-team start", err, got)
	}
}

// TestNoJudgeWithoutTool checks that only a member with TokenEconomizer has a judge:
// its folder, its launch script and its state in the opened session.
func TestNoJudgeWithoutTool(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	p := newProject(t, root, nil, map[string]string{
		"personas/developer.yaml": "patches: core:personas/developer\ncore_tools: {tokeneconomizer: false}\n",
	})
	s, err := session.Open(build(t, open(t, p, t.TempDir()), session.Options{ID: "some"}))
	if err != nil {
		t.Fatal(err)
	}
	with, without := 0, 0
	for i := range s.Members {
		m := &s.Members[i]
		dir := filepath.Join(s.Dir, "machines", "local", m.Name)
		launch, err := os.ReadFile(filepath.Join(dir, "launch")) //nolint:gosec // G304: a file of the test.
		if err != nil {
			t.Fatal(err)
		}
		home := filepath.Join(s.StateDir, "tokeneconomizer")
		if m.Name == developer {
			without++
			home = ""
		} else {
			with++
		}
		_, err = os.Stat(filepath.Join(dir, "judge"))
		if has := home != ""; (err == nil) != has || strings.Contains(string(launch), "judge serve") != has {
			t.Errorf("%s: judge folder %v, launch\n%s\nwant a judge: %v", m.Name, err, launch, has)
		}
		if m.JudgeHome != home {
			t.Errorf("%s: JudgeHome = %q, want %q", m.Name, m.JudgeHome, home)
		}
	}
	if with != len(s.Members)-1 || without != 1 || with == 0 {
		t.Errorf("compared %d members with a judge and %d without", with, without)
	}
}
