// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	// marked is the made-up word that stands in place of a token.
	marked = "marked-QWERTZ-token"
	// sixBlanks are the blanks of [:space:].
	sixBlanks = " \t\n\v\f\r"
	// varLimits gives limits to the test binary in its role as agent-team.
	varLimits = "JUDGE_TEST_LIMITS"
	limitForm = "%d %d %d %d %d %d"
	fakeName  = "claude"
	recordDir = "record"
	hang      = "hang"
	fail      = "fail"
	login     = "login"
	judgeDir  = "judge"
	settle    = time.Minute // settle only counts for a test that fails.
	testPerm  = 0o700
	testFile  = 0o600
)

// TestMain runs the tests, or the two commands of the package when the arguments
// are those of agent-team judge. A service changes the working folder, the umask
// and the session of its process, so a test gives it one of its own.
func TestMain(m *testing.M) {
	if len(os.Args) > 3 && os.Args[1] == judgeDir {
		err := agentTeam(os.Args[2], os.Args[3:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "agent-team:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(testutil.VerifyTestMain(m))
}

// agentTeam is agent-team judge with the limits of varLimits.
func agentTeam(name string, args []string) error {
	l := defaultLimits()
	if v := os.Getenv(varLimits); v != "" {
		_, err := fmt.Sscanf(v, limitForm, &l.text, &l.answer, &l.read, &l.call, &l.ask, &l.hourly)
		if err != nil {
			return fmt.Errorf("limits: %w", err)
		}
	}
	if name == "ask" {
		return askWithin(&AskOptions{args[0], args[1:], os.Environ(), os.Stdin, os.Stdout, os.Stderr}, l)
	}
	// The form is --parent PID --claude PATH <folder>.
	parent, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("parent: %w", err)
	}
	return serveWithin(context.Background(), &ServeOptions{args[4], args[3], parent, os.Environ(), os.Stdout}, l)
}

// fixed is the call of the plugin with a path of its own.
func fixed() []string {
	return []string{
		"-p", "--output-format", "json", "--max-turns", "1", "--tools", "", "--strict-mcp-config", "--mcp-config",
		"/x/mcp.json", "--model", "haiku", "--no-session-persistence", "--safe-mode",
	}
}

// member is a process that started a service, as the launch script does it.
type member struct {
	t              *testing.T
	dir, home, tmp string
	token          string // token is the value of TokenVar.
	limits         limits
	cmd            *exec.Cmd
	groups         []int // groups are the groups of the calls.
}

// newMember makes the folders of a member. sub is the path of its judge folder
// below a temporary folder.
func newMember(t *testing.T, sub string) *member {
	t.Helper()
	base := t.TempDir()
	m := &member{
		t: t, dir: filepath.Join(base, sub), home: filepath.Join(base, "home"), tmp: filepath.Join(base, "tmp"),
		token: marked, limits: defaultLimits(),
	}
	for _, d := range []string{m.dir, m.home, m.tmp} {
		m.check(os.MkdirAll(d, testPerm))
	}
	return m
}

func (m *member) check(err error) {
	m.t.Helper()
	if err != nil {
		m.t.Fatal(err)
	}
}

// environ is the environment of the member with the token.
func (m *member) environ() []string {
	l := m.limits
	return []string{
		"PATH=/usr/bin:/bin", "HOME=" + m.home, "TMPDIR=" + m.tmp, "LANG=C", "LC_ALL=C", "TERM=dumb",
		"HTTPS_PROXY=http://127.0.0.1:9", "GH_TOKEN=other", "CLAUDE_CONFIG_DIR=/of/the/session",
		TokenVar + "=" + m.token,
		"GOCOVERDIR=" + coverDir(),
		varLimits + "=" + fmt.Sprintf(limitForm, l.text, l.answer, l.read, l.call, l.ask, l.hourly),
	}
}

// coverDir returns the folder in which a test with coverage collects its counts, so
// that those of its children are in them too. Without coverage it is "".
func coverDir() string {
	f := flag.Lookup("test.gocoverdir")
	if f == nil {
		return ""
	}
	return f.Value.String()
}

// start starts the member, and waits until its service runs. The member has a
// group of its own, as in a terminal. The cleanup ends each process of the test
// and checks that none is left.
func (m *member) start() *member {
	m.t.Helper()
	const script = `"$1" judge serve --parent "$$" --claude "$2" "$3" </dev/null >>"$3/log" 2>&1 & exec sleep 600`
	before := len(m.services())
	//nolint:gosec,noctx // G204: the test binary and the fake. The cleanup ends it.
	m.cmd = exec.Command("sh", "-c", script, "sh", os.Args[0], testutil.Testdata(m.t, fakeName), m.dir)
	m.cmd.Env, m.cmd.SysProcAttr = m.environ(), &syscall.SysProcAttr{Setpgid: true}
	m.check(m.cmd.Start())
	cmd := m.cmd
	m.t.Cleanup(func() { m.clean(cmd) })
	if !until(func() bool { return len(m.services()) > before }) {
		m.t.Fatalf("no service, log:\n%s", m.read(m.dir, "log"))
	}
	return m
}

// clean ends the member cmd and each process that the test knows. A service that
// does not end with its member is an error, and is killed.
func (m *member) clean(cmd *exec.Cmd) {
	for _, g := range append(slices.Clone(m.groups), cmd.Process.Pid) {
		_ = syscall.Kill(-g, syscall.SIGKILL) //nolint:errcheck // It can be gone.
	}
	_ = cmd.Wait() //nolint:errcheck // A signal ended it.
	for _, p := range append(m.services(), m.groups...) {
		if until(func() bool { return !runs(m.t, p) }) {
			continue
		}
		m.t.Errorf("process %d stayed", p)
		_ = syscall.Kill(p, syscall.SIGKILL) //nolint:errcheck // It can be gone now.
		if !until(func() bool { return !runs(m.t, p) }) {
			m.t.Errorf("process %d is left", p)
		}
	}
}

// services returns the PID of each service that wrote its first line to the log.
func (m *member) services() []int {
	var pids []int
	for line := range strings.Lines(m.read(m.dir, "log")) {
		_, rest, ok := strings.Cut(line, "the judge is on: PID ")
		pid, err := strconv.Atoi(strings.TrimSpace(rest))
		if ok && err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

// service returns the PID of the last service.
func (m *member) service() int {
	pids := m.services()
	if len(pids) == 0 {
		return 0
	}
	return pids[len(pids)-1]
}

// read returns the file of the path elem, or "" when it is not there.
func (m *member) read(elem ...string) string {
	data, err := os.ReadFile(filepath.Join(elem...)) //nolint:gosec // G304: a file of the test.
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		m.t.Error(err)
	}
	return string(data)
}

// record returns a file that the fake wrote.
func (m *member) record(name string) string { return m.read(m.home, recordDir, name) }

// turn makes the file name, which chooses the end of the fake, and returns a function
// that removes it. An empty name is the usual end.
func (m *member) turn(name string) func() {
	m.t.Helper()
	if name == "" {
		return func() {}
	}
	file := filepath.Join(m.home, name)
	m.check(os.WriteFile(file, nil, testFile))
	return func() { m.check(os.Remove(file)) }
}

// answer is the end of a stand-in.
type answer struct {
	code     int
	out, err string
}

// asking returns the command of a stand-in of the member, with the text as its
// input. It has the environment of a hook, which has no token.
func (m *member) asking(text string, args ...string) *exec.Cmd {
	//nolint:gosec,noctx // G204: the test binary. It ends with its service.
	cmd := exec.Command(os.Args[0], append([]string{judgeDir, "ask", m.dir}, args...)...)
	cmd.Env = slices.DeleteFunc(m.environ(), func(kv string) bool { return strings.HasPrefix(kv, TokenVar) })
	cmd.Stdin = strings.NewReader(text)
	return cmd
}

// ask runs a stand-in to its end.
func (m *member) ask(text string, args ...string) answer {
	m.t.Helper()
	return m.finish(m.asking(text, args...))
}

// finish runs the stand-in cmd to its end.
func (m *member) finish(cmd *exec.Cmd) answer {
	m.t.Helper()
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		m.t.Fatal(err)
	}
	return answer{cmd.ProcessState.ExitCode(), out.String(), errOut.String()}
}

// openCall is a call that does not end.
type openCall struct {
	group int           // group is the group of its processes.
	wait  func() string // wait returns the text of the stand-in after its end.
}

// kill ends the call, and returns the text of the stand-in.
func (o openCall) kill() string {
	_ = syscall.Kill(-o.group, syscall.SIGKILL) //nolint:errcheck // The text tells it.
	return o.wait()
}

// hangs starts a call that does not end. The next calls do end.
func (m *member) hangs() openCall {
	m.t.Helper()
	back := m.turn(hang)
	defer back()
	var errOut strings.Builder
	cmd := m.asking("a text", fixed()...)
	cmd.Stderr = &errOut
	m.check(cmd.Start())
	wait := func() string {
		_ = cmd.Wait() //nolint:errcheck // The text tells it.
		return errOut.String()
	}
	if !until(func() bool { return m.record("pid") != "" }) {
		_ = cmd.Process.Kill() //nolint:errcheck // The test fails.
		m.t.Fatalf("the fake did not start: %s\n%s", wait(), m.read(m.dir, "log"))
	}
	group, err := strconv.Atoi(strings.TrimSpace(m.record("pid")))
	m.check(err)
	m.groups = append(m.groups, group)
	return openCall{group, wait}
}

// calls returns the folders of calls of the member.
func (m *member) calls() []string {
	m.t.Helper()
	found, err := filepath.Glob(filepath.Join(m.dir, "call-*"))
	m.check(err)
	return found
}

// until waits until what is true, and reports whether it got true.
func until(what func() bool) bool {
	for end := time.Now().Add(settle); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if what() {
			return true
		}
	}
	return what()
}

// runs reports whether the process pid runs. A dead one whose parent did not
// wait for it does not run. It fails tb when ps gives no answer: ps ends with
// exit code 1 for a process that is gone.
func runs(tb testing.TB, pid int) bool {
	tb.Helper()
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	//nolint:gosec,noctx // G204: a number.
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	exit, ended := errors.AsType[*exec.ExitError](err)
	if err != nil && (!ended || exit.ExitCode() != 1) {
		tb.Errorf("ps gave no answer for the process %d: %v", pid, err)
	}
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}

// TestRunsReportsAFailedPs gives runs a PATH with no ps. It fails, and gives no answer of its
// own: a test that waits for the end of a process does not pass on it.
func TestRunsReportsAFailedPs(t *testing.T) {
	t.Parallel()
	const name, path = "TestRunsReportsAFailedPs", "PATH"
	if testutil.ChildValue(path) != "" {
		runs(t, os.Getpid())
		return
	}
	out, passed := testutil.RunChild(t, "^"+name+"$", path, t.TempDir())
	if passed || !strings.Contains(out, "ps gave no answer") {
		t.Errorf("the child passes: %t, want a failure that says that ps gave no answer:\n%s", passed, out)
	}
}

// groupRuns reports whether the group has a process.
func groupRuns(group int) bool { return syscall.Kill(-group, 0) == nil }
