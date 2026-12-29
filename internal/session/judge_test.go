// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package session_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	programVar = "AGENT_TEAM_PROGRAM="
	stubJudge  = "judge"
	// oddFolder has a name that env reads as a variable.
	oddFolder = "a=b"
	usualPath = ":/usr/bin:/bin"
	// judgeOff starts the log of a member with no judge.
	judgeOff = "the judge is off: "
)

// judgeCase is one start of a member with a judge.
type judgeCase struct {
	path    string // path is the PATH.
	program string // program is the entry with AGENT_TEAM_PROGRAM, or "".
	claude  string // claude is the program that the member runs, or "" for none.
	log     string // log is the text of the log.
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
		served     = "PID unset judge serve --parent PID --claude CLAUDE FOLDER\n"
	)
	usual := stubPath(t, stubJudge)
	return map[string]judgeCase{
		"usual":               {usual, program, own, served},
		"claude, a file":      {blocked + ":" + usual, program, own, served},
		"claude, with =":      {odd + usualPath, program, filepath.Join(odd, "claude"), claudeOff},
		"claude, relative":    {"rel" + usualPath, program, "rel/claude", claudeOff},
		"claude, none":        {"/usr/bin:/bin", program, "", judgeOff + "there is no claude to run\n"},
		"program, none":       {usual, "", own, programOff},
		"program, relative":   {usual, programVar + "rel/agent-team", own, programOff},
		"program, with =":     {usual, programVar + odd + "/agent-team", own, programOff},
		"program, gone":       {usual, programVar + "/gone/x", own, judgeOff + "/gone/x is not there\n"},
		"program, no command": {usual, programVar + stub + "/old", own, "unknown command \"judge serve\"\n"},
		"no log":              {usual, program, own, ""},
	}
}

// TestLaunchJudge runs the launch script of a member with a judge, in each row of
// the table of faults (section 9.2 of the generator design). The member always
// starts when there is a claude, with its arguments and with no other variable.
// The service has the member as its parent.
func TestLaunchJudge(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 22)
	cases := judgeCases(t)
	for _, shell := range []string{"sh", "bash"} {
		for name, c := range cases {
			t.Run(shell+", "+name, func(t *testing.T) {
				t.Parallel()
				defer compared()
				base := filepath.Join(t.TempDir(), "it's a base")
				folder := filepath.Join(base, stubJudge)
				err := errors.Join(os.MkdirAll(folder, dirPerm),
					os.Symlink(testutil.Testdata(t, stubJudge), filepath.Join(base, "rel")))
				if err != nil {
					t.Fatal(err)
				}
				if name == "no log" {
					folder = filepath.Join(base, "gone")
				}
				c.run(t, shell, base, folder)
			})
		}
	}
}

// run starts the member of c in shell with the folder of the judge folder, and
// compares what it and the service print.
func (c *judgeCase) run(t *testing.T, shell, base, folder string) {
	t.Helper()
	args := []string{"--model", "it's", "-p"}
	out := &claude.Output{Args: args}
	script, err := session.WriteLaunchWithJudge("s1", "dev", "t-dev-s1", folder, out)
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(folder, "log")
	env := []string{"PATH=" + c.path}
	if c.program != "" {
		env = append(env, c.program)
	}
	if c.log != "" {
		env = append(env, "WAIT="+log)
	}
	cmd := exec.CommandContext(t.Context(), shell, "-c", string(script)) //nolint:gosec // a script of the test.
	cmd.Dir, cmd.Env = base, slices.Concat(env, []string{"SSH_AUTH_SOCK=/dropped", session.MemberEnv(env, nil)})
	got, err := cmd.Output()
	pid, rest, _ := strings.Cut(string(got), "\n")
	path := c.path
	if !strings.HasPrefix(c.log, judgeOff) {
		path = folder + "/bin:" + path
	}
	want := strings.Join(slices.Concat([]string{c.claude, path, "unset"}, args), "\n") + "\n"
	if c.claude == "" {
		want = ""
	}
	if rest != want || (err == nil) != (c.claude != "") {
		t.Errorf("the member: %v, printed\n%q\nwant\n%q", err, rest, want)
	}
	text, err := os.ReadFile(log) //nolint:gosec // G304: a file of the test.
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	want = strings.NewReplacer("PID", pid, "CLAUDE", c.claude, "FOLDER", folder).Replace(c.log)
	if string(text) != want {
		t.Errorf("the log has\n%q\nwant\n%q", text, want)
	}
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
