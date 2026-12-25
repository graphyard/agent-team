// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The fake hc and claude behave as the probes of
// docs/10-research/50-start-stop-probes.md recorded it. Each answer is a file of
// testdata/hc, copied from an output of hc 0.1.23, with other values for the
// names and paths of the machine. Two answers have a part that no probe
// printed: first_message.sent true of hc run (Y4), and the kind not_found of hc
// get, whose exit code 3 is from the manual. runContract checks both on the
// real hc.
//
// A test gives the method run of a fake to a Host, so that the fake runs in the
// test process, also in a bubble of testing/synctest. With the name hc or
// claude, the test binary is the same fake as a process, which keeps its state
// in the folder of varFakeDir and starts real processes with the name
// herdr-core.

const (
	varFakeDir = "AT_FAKE_DIR"
	// fakeFault is a file in that folder with the name of a fault of the fake
	// process. Write it by hand for a control run of the live tests on the fake,
	// which must then fail.
	fakeFault = "fault"
	// fakeCoreLife ends a fake core that nobody stopped.
	fakeCoreLife = 10 * time.Minute

	statusIdle    = `{"app":"claude-code","state":"idle"}`
	statusWorking = `{"app":"claude-code","state":"working"}`
	statusDone    = `{"app":"claude-code","state":"done"}`
	statusTrust   = `{"app":"claude-code","kind":"permission","msg":"trust this folder","state":"blocked"}`
	statusError   = `{"app":"claude-code","state":"error"}`
	statusNull    = "null"

	// footer is the end of the screen of a member in the mode auto.
	footer = "auto mode on (shift+tab to cycle)"

	progCore = "herdr-core"
	argBG    = "--bg"
	argName  = "--name"
	argCWD   = "--cwd"
	keyName  = "name"
	// The lines of calls that the tests compare.
	callVersion = "claude --version"
	callAuth    = "claude auth status"
	callStart   = "hc server start"
	callStop    = "hc server stop"
	callList    = "hc ls --json"
	// These are faults of a member.
	faultUnsent  = "unsent"
	faultFooter  = "footer"
	faultTrusted = "trusted"
	byeScreen    = "bye\n"
)

func TestMain(m *testing.M) {
	switch name := filepath.Base(os.Args[0]); name {
	case progHC, progClaude:
		// A program of start gets only the listed variables, and has a full path.
		if os.Getenv(varFakeDir) == "" {
			err := os.Setenv(varFakeDir, filepath.Dir(os.Args[0]))
			if err != nil {
				panic(err)
			}
		}
		os.Exit(fakeProcess(name, os.Args[1:]))
	case progCore:
		time.Sleep(fakeCoreLife)
	default:
		os.Exit(testutil.VerifyTestMain(m))
	}
}

// fakeTerm is one terminal of a fake core.
type fakeTerm struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	State   string `json:"state"`
	Exit    int    `json:"exit"`
	Status  string `json:"status"` // Status is the JSON value of the status.
	Screen  string `json:"screen"`
	Since   int64  `json:"since"` // Since is the time of the last change, in ms.
	Turn    int    `json:"turn"`
	Looks   int    `json:"looks"` // Looks counts the calls of hc get.
	// FirstMessage is the JSON value in hc run, or "".
	FirstMessage string `json:"first_message"`
}

// fakeCore is one core of a fake: its processes and its environment.
type fakeCore struct {
	Serve int        `json:"serve"`
	Hold  int        `json:"hold"`
	Env   []string   `json:"env"`
	Terms []fakeTerm `json:"terms"`
}

// fakeState is what a fake remembers between two calls.
type fakeState struct {
	Cores    map[string]*fakeCore `json:"cores"` // by HC_SESSION; a stopped core has no PID
	Links    map[string]fakeLink  `json:"links"` // the links of hc machine add, by name
	NextPID  int                  `json:"next_pid"`
	NextTerm int                  `json:"next_term"`
}

// fakeLink is a link from the core with the environment Env to the core Core.
type fakeLink struct {
	Core string   `json:"core"`
	Env  []string `json:"env"`
}

// fakeCall is one call of a program.
type fakeCall struct {
	line string // line is the name of the program and its arguments.
	env  []string
	dir  string // dir is the working folder.
}

// fake is a fake hc and a fake claude.
type fake struct {
	mu    sync.Mutex
	proc  string // proc is the folder for the processes; "" starts real ones.
	bin   string // bin is the folder of the program herdr-core, with no proc.
	state fakeState
	calls []fakeCall

	// ready changes a terminal that a member started, before hc run answers.
	ready func(term *fakeTerm, task string)
	// answer replaces the answer to a call. Its bool is false for a call that
	// it leaves to the fake.
	answer func(line string, p *program) (int, bool)
	// turnLooks is the number of looks at a member that works after which its
	// turn ends; 0 is never.
	turnLooks int
	// work does the task of a member, after the fake process wrote its state.
	work func()
}

func newFake(proc string) *fake {
	return &fake{proc: proc, state: fakeState{
		Cores: map[string]*fakeCore{}, Links: map[string]fakeLink{}, NextPID: 1000,
	}}
}

// recorded returns the file name of testdata/hc.
func recorded(name string) string {
	data, err := os.ReadFile(filepath.Join(testdata(), name)) //nolint:gosec // G304: a recorded answer.
	if err != nil {
		panic(err)
	}
	return string(data)
}

// testdata returns the folder of the recorded answers. A fake process runs in
// another working folder, so its folder has a link to them.
func testdata() string {
	if dir := os.Getenv(varFakeDir); dir != "" {
		return filepath.Join(dir, "testdata")
	}
	return filepath.Join("testdata", progHC)
}

// with returns the JSON object of the file name of testdata/hc with the values
// of set, by the names of set in its order: name, JSON value, name, ...
func with(name string, set ...string) string {
	var doc map[string]json.RawMessage
	err := json.Unmarshal([]byte(recorded(name)), &doc)
	if err != nil {
		panic(err)
	}
	for pair := range slices.Chunk(set, 2) {
		doc[pair[0]] = json.RawMessage(pair[1])
	}
	out, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return string(out) + "\n"
}

// run is the run of a Host.
func (f *fake) run(ctx context.Context, p *program) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ctx.Err() != nil {
		return 1, fmt.Errorf("the fake: %w", ctx.Err())
	}
	line := strings.Join(append([]string{filepath.Base(p.path)}, p.args...), " ")
	f.calls = append(f.calls, fakeCall{line, slices.Clone(p.env), p.dir})
	if p.stdout == nil {
		p.stdout = io.Discard
	}
	if p.stderr == nil {
		p.stderr = io.Discard
	}
	if f.answer != nil {
		code, ok := f.answer(line, p)
		if ok {
			return code, nil
		}
	}
	switch {
	case line == callAuth:
		return authStatus(p), nil
	case strings.HasPrefix(line, progClaude+" "):
		sayf(p.stdout, "2.1.358 (Claude Code)\n")
		return 0, nil
	default:
		return f.hc(p), nil
	}
}

// authStatus is claude auth status: with no token (Q1), with the token (Q2),
// and with a key helper in the settings of the working folder (Q5).
func authStatus(p *program) int {
	settings, err := os.ReadFile(filepath.Join(p.dir, ".claude", "settings.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		panic(err)
	}
	code, set := 0, []string(nil)
	switch {
	case strings.Contains(string(settings), "apiKeyHelper"):
		set = []string{"authMethod", `"api_key_helper"`}
	case value(p.env, varToken) == "":
		code, set = 1, []string{"loggedIn", "false", "authMethod", `"none"`}
	default:
	}
	sayf(p.stdout, "%s", with("auth-status.json", set...))
	return code
}

// hc answers one call of hc. Each command but server stop starts a stopped
// core (U2).
func (f *fake) hc(p *program) int {
	name := value(p.env, varSession)
	if len(name) > 60 { // N9
		sayf(p.stderr, "%s", recorded("too-long.json"))
		return 2
	}
	core := f.state.Cores[name]
	if strings.Join(p.args, " ") == "server stop" {
		f.stop(name)
		for _, l := range f.state.Links {
			if l.Core == name { // V4: with the folders of the other core
				f.start(name, append(slices.Clone(l.Env), varSession+"="+name))
			}
		}
		sayf(p.stdout, "%s", recorded("server-stop.json"))
		return 0
	}
	if core == nil || core.Serve == 0 {
		core = f.start(name, p.env)
	}
	switch p.args[0] {
	case cmdServer:
		sayf(p.stdout, "%s", with("server-start.json", "pid", strconv.Itoa(core.Serve),
			"live", strconv.Itoa(core.live()), "finished", strconv.Itoa(len(core.Terms)-core.live())))
		return 0
	case cmdRun:
		return f.runTerm(core, p)
	case "get", "read":
		return f.show(core, p)
	case "ls":
		return core.list(p)
	case "machine":
		if p.args[1] == "rm" {
			delete(f.state.Links, p.args[2])
		} else { // add --via <line> --name <name> --session <core>
			f.state.Links[p.args[5]] = fakeLink{Core: p.args[7], Env: p.env}
		}
		return 0
	default:
		sayf(p.stderr, `{"error":{"kind":"usage","message":"the fake has no %s"}}`+"\n", p.args[0])
		return 2
	}
}

func (c *fakeCore) live() int {
	n := 0
	for i := range c.Terms {
		if c.Terms[i].State == stateLive {
			n++
		}
	}
	return n
}

// start starts the core name with the environment env. A second start keeps
// the finished terminals (N7).
func (f *fake) start(name string, env []string) *fakeCore {
	core := f.state.Cores[name]
	if core == nil {
		core = &fakeCore{}
		f.state.Cores[name] = core
	}
	core.Env = slices.Clone(env)
	core.Serve = f.process(roleServe, env)
	return core
}

// stop ends the core name and its programs.
func (f *fake) stop(name string) {
	core := f.state.Cores[name]
	if core == nil {
		return
	}
	for _, pid := range []int{core.Serve, core.Hold} {
		f.end(pid)
	}
	core.Serve, core.Hold = 0, 0
	for i := range core.Terms {
		core.Terms[i].State = stateFinished
	}
}

// process starts a process of a core with the environment env, and returns its
// PID.
func (f *fake) process(role string, env []string) int {
	if f.proc != "" {
		f.state.NextPID++
		writeProcess(f.proc, f.state.NextPID, []string{"/usr/bin/" + progCore, role}, env)
		return f.state.NextPID
	}
	//nolint:gosec,noctx // the test binary; it outlives this one
	cmd := exec.Command(filepath.Join(f.bin, progCore), role)
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // N4
	err := cmd.Start()
	if err != nil {
		panic(err)
	}
	return cmd.Process.Pid
}

// end ends the process pid of process.
func (f *fake) end(pid int) {
	if pid == 0 {
		return
	}
	var err error
	if f.proc != "" {
		err = os.RemoveAll(filepath.Join(f.proc, strconv.Itoa(pid)))
	} else {
		err = syscall.Kill(pid, syscall.SIGKILL)
	}
	if err != nil {
		panic(err)
	}
}

// writeProcess writes the process pid into the proc folder proc.
func writeProcess(proc string, pid int, args, env []string) {
	dir := filepath.Join(proc, strconv.Itoa(pid))
	err := os.MkdirAll(dir, 0o750)
	for name, list := range map[string][]string{"cmdline": args, "environ": env} {
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(list, "\x00")+"\x00"), filePerm)
		}
	}
	if err != nil {
		panic(err)
	}
}

// runTerm is hc run --bg. It answers before the program can report a status, but
// for a first message (X1, Y4).
func (f *fake) runTerm(core *fakeCore, p *program) int {
	term := fakeTerm{State: stateLive, Status: statusNull, Since: time.Now().UnixMilli()}
	cwd, rest := "", p.args[1:]
	for len(rest) > 0 && strings.HasPrefix(rest[0], "-") && rest[0] != "--" {
		switch rest[0] {
		case argBG, "--outlive-parent", "--no-notify", "--keep":
			rest = rest[1:]
			continue
		case argName:
			term.Name = rest[1]
		case argCWD:
			cwd = rest[1]
		default: // A flag that the fake does not need.
		}
		rest = rest[2:]
	}
	if core.Hold == 0 {
		core.Hold = f.process(roleHold, core.Env) // N1
	}
	f.state.NextTerm++
	term.Address = "t" + strconv.Itoa(f.state.NextTerm)
	if rest[0] == "--" {
		term.program(rest[1:])
	} else {
		task := strings.Join(rest[1:], " ")
		term.member(core.Env, cwd, task)
		if f.bin != "" && term.Status == statusWorking {
			f.work = func() { standIn(f.bin, terminalEnv(core.Env), term.Name, cwd, task) }
		}
		if f.ready != nil {
			f.ready(&term, task)
		}
	}
	core.Terms = append(core.Terms, term)
	set := []string{"address", strconv.Quote(term.Address), keyName, strconv.Quote(term.Name)}
	if term.FirstMessage != "" {
		set = append(set, "first_message", term.FirstMessage)
	}
	sayf(p.stdout, "%s", with("run.json", set...))
	return 0
}

// program is a terminal with a program that reports no status. A shell that
// exits is one with the end of N5.
func (t *fakeTerm) program(argv []string) {
	script, isShell := strings.CutPrefix(strings.Join(argv, " "), "sh -c echo bye; exit ")
	if isShell {
		code, err := strconv.Atoi(script)
		if err != nil {
			panic(err)
		}
		t.State, t.Exit, t.Screen = stateFinished, code, byeScreen
	}
}

// member is a terminal with Claude Code, in a core with the environment env.
// It stops at a dialog unless the Claude config of the core has the three keys
// (Y1 to Y3).
func (t *fakeTerm) member(env []string, cwd, task string) {
	var config struct {
		Onboarded bool   `json:"hasCompletedOnboarding"` //nolint:tagliatelle // Claude's key.
		Version   string `json:"lastOnboardingVersion"`  //nolint:tagliatelle // Claude's key.
		Projects  map[string]struct {
			Trusted bool `json:"hasTrustDialogAccepted"` //nolint:tagliatelle // Claude's key.
		} `json:"projects"`
	}
	data, err := os.ReadFile(filepath.Join(value(env, varConfigDir), ".claude.json"))
	if err == nil {
		err = json.Unmarshal(data, &config)
	}
	target, rerr := filepath.EvalSymlinks(cwd)
	sent := `{"sent":true}`
	switch {
	case err != nil || !config.Onboarded || config.Version == "":
		t.Screen = "Let's get started. Choose the text style\n"
		sent = `{"sent":false,"reason":"the program reported no status"}`
	case rerr != nil || !config.Projects[target].Trusted:
		t.Status = statusTrust
		t.Screen = "│ Accessing workspace:\n│ " + target +
			"\n│ Is this a project you created or one you trust?\n│ ❯ No, exit\n"
		sent = `{"sent":false,"reason":"` + t.Address + ` is blocked (permission); typing would answer its dialog"}`
	case task != "":
		t.Status, t.Screen = statusWorking, recorded("screen-done.txt")
	default:
		t.Status, t.Screen = statusIdle, recorded("screen-idle.txt")
	}
	if task != "" {
		t.FirstMessage = sent
	}
}

// terminalEnv returns the environment of a terminal in a core with the
// environment env: herdr starts a core through the service manager of the user
// (LC5), so the terminal also has variables that nobody passed.
func terminalEnv(env []string) []string {
	return append(slices.Clone(env), sshSocket+"=/added/socket", "DISPLAY=:0", "AT_TMP_ADDED=x", "LANG=added",
		"TERM_PROGRAM=herdr")
}

// standIn runs the program member of the folder bin, when it is there. It does
// the task of the member name in the place of Claude Code, for a dry run of the
// live checks. It gets the launch script of the member, and the task on stdin.
func standIn(bin string, env []string, name, cwd, task string) {
	program := filepath.Join(bin, "member")
	_, err := os.Stat(program)
	if err != nil {
		return
	}
	folder := filepath.Dir(filepath.Dir(value(env, varConfigHome)))
	//nolint:gosec,noctx // a program of the test
	cmd := exec.Command(program, filepath.Join(folder, "machines", "local", name, "launch"))
	cmd.Env, cmd.Dir, cmd.Stdin, cmd.Stderr = env, cwd, strings.NewReader(task), os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake: the stand-in:", err)
	}
}

// list is hc ls --json: the live terminals. One with no name has no name in it.
func (c *fakeCore) list(p *program) int {
	var list struct {
		Terminals []map[string]any `json:"terminals"`
	}
	err := json.Unmarshal([]byte(recorded("ls.json")), &list)
	if err != nil {
		panic(err)
	}
	all := list.Terminals // a plain shell
	for i := range c.Terms {
		t := &c.Terms[i]
		if t.State != stateLive {
			continue
		}
		entry := maps.Clone(list.Terminals[0])
		entry["address"], entry["turn"], entry["status"] = t.Address, t.Turn, json.RawMessage(t.Status)
		if t.Name != "" {
			entry[keyName] = t.Name
		}
		all = append(all, entry)
	}
	terminals, err := json.Marshal(all)
	if err != nil {
		panic(err)
	}
	sayf(p.stdout, "%s", with("ls.json", "terminals", string(terminals),
		"hidden_finished", strconv.Itoa(len(c.Terms)-c.live())))
	return 0
}

// show is hc get and hc read. The terminal is the last argument.
func (f *fake) show(c *fakeCore, p *program) int {
	want := p.args[len(p.args)-1]
	for i := range slices.Backward(c.Terms) {
		t := &c.Terms[i]
		if t.Address != want && t.Name != want {
			continue
		}
		if p.args[0] == "read" {
			sayf(p.stdout, "%s", t.Screen)
			return 0
		}
		t.Looks++
		if t.Looks == f.turnLooks && t.Status == statusWorking {
			t.Status, t.Since, t.Turn = statusDone, time.Now().UnixMilli(), t.Turn+1
		}
		exit, since, finished := statusNull, statusNull, statusNull
		if t.State == stateFinished {
			exit, finished = strconv.Itoa(t.Exit), strconv.FormatInt(t.Since, 10)
		} else if t.Status != statusNull {
			since = strconv.FormatInt(t.Since, 10)
		}
		first := statusNull // Y5: only a message that was not sent stays
		if strings.Contains(t.FirstMessage, "false") {
			first = t.FirstMessage
		}
		sayf(p.stdout, "%s", with("get-finished.json",
			"address", strconv.Quote(t.Address), keyName, strconv.Quote(t.Name), "state", strconv.Quote(t.State),
			"exit_code", exit, "status", t.Status, "first_message", first, "status_ms", since,
			"finished_ms", finished, "turn", strconv.Itoa(t.Turn)))
		return 0
	}
	sayf(p.stderr, `{"error":{"kind":"not_found","message":"no terminal %s"}}`+"\n", want)
	return exitNotFound
}

// lines returns the calls of the fake.
func (f *fake) lines() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	lines := make([]string, len(f.calls))
	for i, c := range f.calls {
		lines[i] = c.line
	}
	return lines
}

// fakeProcess is the fake as a process: hc or claude with args.
func fakeProcess(name string, args []string) int {
	dir := os.Getenv(varFakeDir)
	f := newFake("")
	f.bin = dir
	file := filepath.Join(dir, "state.json")
	data, err := os.ReadFile(file) //nolint:gosec // G304: a file of the test.
	if err == nil {
		err = json.Unmarshal(data, &f.state)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		panic(err)
	}
	fault, err := os.ReadFile(filepath.Join(dir, fakeFault)) //nolint:gosec // G304: a file of the test.
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		panic(err)
	}
	f.ready = faults(strings.TrimSpace(string(fault)))
	f.turnLooks = 8
	code, err := f.run(context.Background(), &program{
		path: name, args: args, env: os.Environ(), stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr,
	})
	if err == nil {
		data, err = json.Marshal(f.state)
	}
	if err == nil {
		err = os.WriteFile(file, data, filePerm) //nolint:gosec // G703: a file of the test.
	}
	if err != nil {
		panic(err)
	}
	if f.work != nil {
		f.work()
	}
	return code
}

// faults returns the change of a terminal for the fault name of a control run:
// "unsent" sends no first message, "footer" shows no mode, and "trusted" has no
// trust prompt.
func faults(name string) func(*fakeTerm, string) {
	return func(t *fakeTerm, task string) {
		if name == faultUnsent && task != "" {
			t.FirstMessage = `{"sent":false,"reason":"a fault of the fake"}`
		}
		if name == faultTrusted && t.Status == statusTrust {
			t.Status, t.Screen = statusIdle, recorded("screen-idle.txt")
		}
		if name == faultFooter {
			t.Screen = strings.ReplaceAll(t.Screen, "auto mode on", "")
		}
	}
}

// installFake puts the fake as the programs hc, claude and herdr-core into a new
// folder, and returns an environment with it as the PATH and as the folder of
// its state.
func installFake(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := filepath.Abs(filepath.Join("testdata", progHC))
	if err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{progHC: self, progClaude: self, progCore: self, "testdata": data} {
		err = os.Symlink(target, filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
	}
	// With -race, each process waits one second at its end unless GORACE says no.
	return []string{
		varPath + "=" + dir, varFakeDir + "=" + dir, varHome + "=" + t.TempDir(), "GORACE=atexit_sleep_ms=0",
	}
}
