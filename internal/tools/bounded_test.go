// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	boundedScript = repoRoot + "/scripts/bounded.sh"

	// Each run that does not start its command says didNotRun at its end. When
	// systemd-run is there, noScope or noGroup is before it.
	didNotRun = ", and the command did not run"
	noScope   = "systemd made no scope with these limits"
	noGroup   = "the scope got no group for the command"

	// beforeCommand is in the message of a signal that comes before the command, and
	// noneIsLeft is the end of each message of a signal.
	beforeCommand = " before the command ran"
	noneIsLeft    = ", and no process is left"

	// lateAfter is the longest time from a signal to the end of the script. It has room
	// for a busy machine, and it is half of the time limit of the runs that get a signal.
	lateAfter = 30 * time.Second

	// Two limits on the memory. The second one is easy to reach.
	enough = "256M"
	small  = "64M"

	// The programs of the script for which a test has a stand-in more than one time.
	systemdRun = "systemd-run"
	makeDir    = "mkdir"

	// noteGroup is shell code that writes the scope of the command into the file
	// group of its folder.
	noteGroup = `while IFS=: read -r id _ path; do echo "$path"; done </proc/self/cgroup >group; `
)

var errNoManager = errors.New("the system has no user manager of systemd")

// runtimeDir is the folder in which systemd-run finds the manager of the user.
func runtimeDir() string {
	return "/run/user/" + strconv.Itoa(os.Getuid())
}

// systemctl is a command to the manager of the user that has its socket in the folder
// dir.
func systemctl(t *testing.T, dir string, args ...string) *exec.Cmd {
	t.Helper()

	//nolint:gosec // The arguments are of this file, or the name of a unit of the script.
	cmd := exec.CommandContext(t.Context(), "systemctl", append([]string{"--user"}, args...)...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "XDG_RUNTIME_DIR=" + dir}

	return cmd
}

// userManager returns an error when no manager of the user answers in the folder
// dir. It does not use the script.
func userManager(t *testing.T, dir string) error {
	t.Helper()

	out, err := systemctl(t, dir, "show-environment").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %w: %s", errNoManager, err, out)
	}

	return nil
}

// TestUserManager checks the reason of the skip of the live cases: a folder with
// no manager gives it, and a system on which the manager has its socket does not.
func TestUserManager(t *testing.T) {
	t.Parallel()

	err := userManager(t, t.TempDir())
	if !errors.Is(err, errNoManager) {
		t.Errorf("an empty folder: err = %v, want %v", err, errNoManager)
	}

	_, err = os.Stat(runtimeDir() + "/systemd/private")
	if err != nil {
		t.Skipf("no socket of a manager: %v", err)
	}

	err = userManager(t, runtimeDir())
	if err != nil {
		t.Errorf("the socket of the manager is there: %v", err)
	}
}

// needManager skips a test that needs a scope.
func needManager(t *testing.T) {
	t.Helper()

	err := userManager(t, runtimeDir())
	if err != nil {
		t.Skip(err)
	}
}

// boundedCommand is a run of the script in a new folder, with the environment of
// scripts/clean-env.sh, which has no XDG_RUNTIME_DIR.
func boundedCommand(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()

	//nolint:gosec // The test runs the script of this repository.
	cmd := exec.CommandContext(t.Context(), "/bin/sh", append([]string{absPath(t, boundedScript)}, args...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + cmd.Dir, "TMPDIR=" + cmd.Dir}

	return cmd
}

// assertNoneLeft fails t unless the scope that the command noted has no process,
// and systemd has no unit of it. It looks at the group itself.
func assertNoneLeft(t *testing.T, dir string) {
	t.Helper()
	assertScopeGone(t, scopeGroup(t, dir), dir)
}

// scopeGroup returns the group of the scope of the command that noted its group in the
// folder dir.
func scopeGroup(t *testing.T, dir string) string {
	t.Helper()

	noted := strings.TrimSpace(readText(t, filepath.Join(dir, "group")))

	group, below := strings.CutSuffix(noted, "/command")
	if !below || !strings.HasSuffix(group, ".scope") || !strings.Contains(group, "/bounded-") {
		t.Fatalf("the command ran in the group %q, want its group in a scope of the script", noted)
	}

	return group
}

// assertScopeGone fails t unless the group of a scope has no process, systemd has no
// unit of it, and the folder of its run has no report.
func assertScopeGone(t *testing.T, group, dir string) {
	t.Helper()

	// The scope has groups below it, and populated counts their processes too.
	if left := readText(t, "/sys/fs/cgroup"+group+"/cgroup.events"); strings.Contains(left, "populated 1") {
		t.Errorf("the scope %s still has processes", group)
	}

	// A busy systemd needs a moment to forget a scope that the script stopped. A scope
	// that starts later is active or failed in the end. systemd answers before it does its
	// waiting jobs, so many questions without a pause would keep the scope there.
	const forgets = "LoadState=loaded\nActiveState=inactive\n"

	state := forgets
	for begin := time.Now(); state == forgets && time.Since(begin) < lateAfter; {
		show := systemctl(t, runtimeDir(), "show", "-p", "LoadState", "-p", "ActiveState", filepath.Base(group))

		out, err := show.CombinedOutput()
		if err != nil {
			t.Fatalf("ask systemd about the scope: %v: %s", err, out)
		}

		state = string(out)
		if state == forgets {
			time.Sleep(200 * time.Millisecond)
		}
	}

	if state != "LoadState=not-found\nActiveState=inactive\n" {
		t.Errorf("systemd says %q about the scope, want not-found", state)
	}

	reports, err := filepath.Glob(filepath.Join(dir, "tmp.*"))
	if err != nil || len(reports) != 0 {
		t.Errorf("the script left the files %q, %v", reports, err)
	}
}

// boundedCase is a run of a shell command below the limits.
type boundedCase struct {
	name, memory, processes, seconds, code string
	status                                 int
	// want is a pattern of the whole output.
	want string
}

// The parts of the output that boundedCases wants.
const (
	numbers = `peak of the memory: \d+ MB, peak of the processes: \d+` + "\n"
	timeUp  = `(Terminated\n)?bounded: exit 143, peak of the memory: \d+ MB, peak of the processes: unknown` +
		"\nbounded: the limit on the time, 1 seconds, was reached, and each process was killed\n"
	noHits   = `bounded: the limit on the memory was reached 0 times, the limit on the processes 0 times` + "\n"
	noneLeft = "bounded: processes left behind and killed: 0\n"
	plain    = numbers + noHits + noneLeft

	noNumbers = "peak of the memory: unknown, peak of the processes: unknown\n" +
		"bounded: the limit on the memory was reached unknown times, the limit on the processes unknown times\n" +
		"bounded: processes left behind and killed: unknown\n"
)

func boundedCases() []boundedCase {
	return []boundedCase{
		{"passes", enough, "50", "60", "echo out", 0, "out\nbounded: exit 0, " + plain},
		{"fails", enough, "50", "60", "exit 7", 7, "bounded: exit 7, " + plain},
		{
			"no such command", enough, "50", "60", "exec no-such-command", 127,
			".*not found\nbounded: exit 127, " + plain,
		},
		{"input", enough, "50", "60", "cat", 0, "the input\nbounded: exit 0, " + plain},
		// A shell cannot trap a signal that it got as ignored.
		{
			"signals are not ignored", enough, "50", "60",
			`for s in INT QUIT TERM; do trap "echo $s" $s; kill -$s $$; done`, 0,
			"INT\nQUIT\nTERM\nbounded: exit 0, " + plain,
		},
		// The end of a terminal sends HUP to the process group. The run goes on when
		// its caller ignores HUP.
		{
			"a hangup below nohup", enough, "50", "60", "kill -HUP 0; echo went on; exit 5", 5,
			"went on\nbounded: exit 5, " + plain,
		},
		{
			"the clean environment stays clean", enough, "50", "60", `echo "[${XDG_RUNTIME_DIR-}]"`, 0,
			"\\[\\]\nbounded: exit 0, " + plain,
		},
		{
			// The shell and the sleep are small, so only a kill of the whole group
			// ends them: the shell does not exit with 9.
			"memory", small, "50", "60", "sleep 600 & python3 -c 'x = bytearray(256 * 1024 * 1024)'; exit 9", 137,
			"(Killed\n)?bounded: exit 137, " + numbers +
				"bounded: the limit on the memory, 64M, was reached, and each process of the command was killed\n" +
				"bounded: the limit on the processes was reached 0 times\n",
		},
		{
			"no part that reports", enough, "50", "60", "kill -KILL $PPID; exec sleep 600", 137,
			"(Killed\n)?bounded: exit 137, " + noNumbers,
		},
		{
			"no report", enough, "50", "60", "chmod 400 tmp.*; exit 4", 4,
			".*Permission denied\nbounded: exit 4, " + noNumbers,
		},
		// The part that reports ends with TERM. If it ignored TERM, systemd would wait
		// 90 seconds and then kill it, which gives 137.
		{
			"time", enough, "50", "1", "trap '' TERM; sleep 600 & while :; do sleep 600; done", 143,
			timeUp,
		},
		// The folder has only the file of this run.
		{
			"time, and the report is gone", enough, "50", "1",
			`rm -- "${TMPDIR:?}"/tmp.*; exec sleep 600`, 143, timeUp,
		},
		{
			"a report that cannot be read", enough, "50", "60",
			`chmod 0 "${TMPDIR:?}"/tmp.*; exit 4`, 4,
			".*Permission denied\nbounded: exit 4, " + noNumbers,
		},
		{
			"processes", enough, "6", "60", "for i in 1 2 3 4 5 6 7 8; do sleep 600 & done", 2,
			"(?s:.*)bounded: exit 2, " + numbers +
				"bounded: the limit on the memory was reached 0 times, the limit on the processes [1-9]\\d* times\n" +
				"bounded: processes left behind and killed: 4\n",
		},
		{
			"processes left behind", enough, "50", "60", "sleep 600 & sleep 600 & exit 3", 3,
			"bounded: exit 3, " + numbers + noHits + "bounded: processes left behind and killed: 2\n",
		},
		// The command can make groups below its own, and a name can start with a dot.
		{
			"processes left in groups below", enough, "50", "60",
			`g=/sys/fs/cgroup$(cat group); mkdir -p "$g/a/b" "$g/c" "$g/.d" "$g/..e"; ` +
				`for d in . a a/b c .d ..e; do sleep 600 & echo $! >"$g/$d/cgroup.procs"; done; exit 3`, 3,
			"bounded: exit 3, " + numbers + noHits + "bounded: processes left behind and killed: 6\n",
		},
	}
}

// TestBounded runs the script with a real scope. Its caller ignores the signals, as
// nohup and a shell do for a command in the background.
func TestBounded(t *testing.T) {
	t.Parallel()
	needManager(t)

	compared := countCases(t, 16)

	for _, c := range boundedCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			cmd := boundedCommand(t, c.memory, c.processes, c.seconds, "/bin/dash", "-c", noteGroup+c.code)
			cmd.Args = append([]string{"sh", "-c", `trap '' HUP INT QUIT TERM; exec "$0" "$@"`}, cmd.Args...)
			// A case sends a signal to its process group, so the test is not in it.
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			cmd.Stdin = strings.NewReader("the input\n")
			keepResult(t, cmd)

			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil {
				t.Fatalf("run the script: %v", err)
			}

			if got := cmd.ProcessState.ExitCode(); got != c.status {
				t.Errorf("exit %d, want %d", got, c.status)
			}

			if !regexp.MustCompile("^" + c.want + "$").Match(out) {
				t.Errorf("the output is\n%s\nwant\n%s", out, c.want)
			}

			// GNOME shows an alert for a scope with the result oom-kill.
			want := "Result=success\n"
			if strings.Contains(c.want, "the limit on the time") {
				want = "Result=timeout\n"
			}

			if result := readText(t, filepath.Join(cmd.Dir, "result")); result != want {
				t.Errorf("systemd has %q for the scope, want %q", result, want)
			}

			assertNoneLeft(t, cmd.Dir)
		})
	}
}

// TestBoundedClosedInput runs the script with a closed input, which is an empty input
// for the command.
func TestBoundedClosedInput(t *testing.T) {
	t.Parallel()
	needManager(t)

	cmd := boundedCommand(t, enough, "50", "60", "sh", "-c", "cat && echo out; exit 7")
	cmd.Args = append([]string{"sh", "-c", `exec "$0" "$@" <&-`}, cmd.Args...)
	assertRan(t, cmd)
}

// TestBoundedSignal ends the script with a signal while its command runs.
func TestBoundedSignal(t *testing.T) {
	t.Parallel()
	needManager(t)

	compared := countCases(t, 3)

	for _, signal := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			t.Parallel()
			defer compared()

			cmd := boundedCommand(t, enough, "50", "60", "sh", "-c",
				noteGroup+"trap '' HUP INT TERM; sleep 600 >/dev/null 2>&1 & echo ready; "+
					"exec sleep 600 >/dev/null 2>&1")

			stderr := signalWhenReady(t, cmd, signal)

			if got := cmd.ProcessState.ExitCode(); got != 128+int(signal) {
				t.Errorf("exit %d, want %d", got, 128+int(signal))
			}

			if !strings.Contains(stderr, "bounded: stopped by ") || strings.Contains(stderr, beforeCommand) {
				t.Errorf("the output %q does not name the signal, or says that the command did not run", stderr)
			}

			assertNoneLeft(t, cmd.Dir)
		})
	}
}

// TestBoundedSignalBeforeTheCommand ends the script with a signal while systemd still
// makes the scope, while the scope has no process yet, and while the scope still makes
// its groups. A stand-in waits there.
func TestBoundedSignalBeforeTheCommand(t *testing.T) {
	t.Parallel()
	needManager(t)

	const wait = "echo ready; exec sleep 600 >/dev/null 2>&1"

	cases := []struct{ name, program, code string }{
		{"no scope", systemdRun, wait},
		{"an empty scope", systemdRun, emptyScope + wait},
		{"no group", makeDir, wait},
	}
	compared := countCases(t, 9)

	for _, c := range cases {
		for _, signal := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
			t.Run(c.name+" "+signal.String(), func(t *testing.T) {
				t.Parallel()
				defer compared()

				cmd := boundedCommand(t, enough, "50", "60", "touch", "ran")
				standIn(t, cmd, c.program, c.code)

				stderr := signalWhenReady(t, cmd, signal)
				assertEnd(t, cmd, stderr, 128+int(signal), beforeCommand+noneIsLeft)
			})
		}
	}
}

// gaveUp starts the line that emptyScope prints when it waited too long.
const gaveUp = "the stand-in gave up: "

// emptyScope is the code of a systemd-run that ends before it is in its scope: systemd
// gets a process that has ended, for which its parent did not wait. The scope is then
// active and has no process. The process lives for a moment, so that its parent is
// already the sleep when it ends. The shell can else collect it, and it is then gone.
// The code looks with a pause (see assertScopeGone), and gives up after 20 seconds.
const emptyScope = `wait_for() {
	end=$(($(date +%s) + 20))
	until "$1"; do
		[ "$(date +%s)" -lt "$end" ] || { echo "` + gaveUp + `$2"; kill "$!"; exit 1; }
		sleep 0.2
	done
}
has_ended() { [ -s ended ] && read -r ended <ended && grep -qs '^State:.Z' "/proc/$ended/status"; }
is_active() { [ "$(systemctl --user show -p ActiveState --value "$unit")" = active ]; }
for arg; do case $arg in --unit=*) unit=${arg#--unit=};; esac; done
sh -c 'sleep 0.5 & echo $! >ended; exec sleep 600' >/dev/null 2>&1 &
wait_for has_ended "the ended process is not there"
busctl --user call org.freedesktop.systemd1 /org/freedesktop/systemd1 org.freedesktop.systemd1.Manager \
	StartTransientUnit 'ssa(sv)a(sa(sv))' "$unit" fail 2 PIDs au 1 "$ended" RuntimeMaxUSec t 60000000 0 >/dev/null
wait_for is_active "the scope is not active"
kill "$!"
`

// TestBoundedEmptyScope checks that the script does not wait for the time limit when
// systemd-run ends before it is in its scope, and the script gets no signal.
func TestBoundedEmptyScope(t *testing.T) {
	t.Parallel()
	needManager(t)

	cmd := boundedCommand(t, enough, "50", "60", "touch", "ran")
	standIn(t, cmd, systemdRun, emptyScope+
		`echo "$(systemctl --user show -p ControlGroup --value "$unit")/command" >group; exit 137`)

	begin := time.Now()

	out, _ := cmd.CombinedOutput() //nolint:errcheck // The exit code is checked.
	if strings.Contains(string(out), gaveUp) {
		t.Fatalf("the script printed %q", out)
	}

	assertEnd(t, cmd, string(out), 1, noScope+didNotRun)

	if took := time.Since(begin); took > lateAfter {
		t.Errorf("the script ended after %v, want at most %v", took, lateAfter)
	}

	assertNoneLeft(t, cmd.Dir)
}

// TestBoundedSignalSweep sends a signal at 108 moments, from the first program behind
// the traps of the script to a time when the command runs. A run in twelve waits for
// the command, and so measures the time that the other runs divide. A loaded machine
// changes that time, so the test measures it again. It forces no order: it judges each
// run by the state that the script removed with its report.
func TestBoundedSignalSweep(t *testing.T) {
	t.Parallel()
	needManager(t)

	const (
		signals = 3
		rounds  = 3  // for each signal
		runs    = 12 // for each round, and the first one measures the time
	)

	compared := countCases(t, 108)

	for i, signal := range []struct {
		name   string
		number syscall.Signal
	}{{"HUP", syscall.SIGHUP}, {"INT", syscall.SIGINT}, {"TERM", syscall.SIGTERM}} {
		t.Run(signal.name, func(t *testing.T) {
			t.Parallel()

			var (
				needs, longest time.Duration
				parent         string
			)

			ends := map[string]int{}

			for n := range rounds * runs {
				s := newSweepRun(t)

				round, run := n/runs, n%runs
				if run == 0 {
					begin := time.Now()

					assertLine(t, s.lines, "started\n")

					needs = time.Since(begin)
					parent = filepath.Dir(scopeGroup(t, s.cmd.Dir))
				} else {
					// Each signal and each round has moments of its own, up to 1.09 of the time.
					moment := ((run-1)*rounds+round)*signals + i
					time.Sleep(needs * time.Duration(moment) / (signals * rounds * (runs - 2)))
				}

				longest = max(longest, endBySignal(t, s.cmd, signal.number))
				ends[s.judge(t, parent, signal.name, 128+int(signal.number))]++

				compared()
			}

			t.Logf("%v, the longest end took %v", ends, longest)

			if ends[sweepBefore] == 0 || ends[sweepRan] == 0 {
				t.Errorf("the ends are %v, want some before the command and some while it runs", ends)
			}
		})
	}
}

// The ends of a run of the sweep. The command starts a moment after the script says that
// it did, and sweepStarted is the end between the two.
const (
	sweepBefore  = "before the command"
	sweepStarted = "at the start of the command"
	sweepRan     = "while the command ran"
)

// sweepRun is a run of the script that has set its traps.
type sweepRun struct {
	cmd    *exec.Cmd
	lines  *bufio.Reader
	stderr *strings.Builder
}

// newSweepRun starts the script. The stand-in for date is the first program after the
// traps. It gives the name of the scope too. The one for rm keeps the state that the
// script had in its report.
func newSweepRun(t *testing.T) sweepRun {
	t.Helper()

	cmd := boundedCommand(t, enough, "50", "60", "sh", "-c",
		noteGroup+"echo started; exec sleep 600 >/dev/null 2>&1")
	standIn(t, cmd, "date", `echo ready >"/proc/$PPID/fd/1"; echo sweep`)
	standIn(t, cmd, "rm", `read -r state <"$3"; echo "$state" >state; exec "$real" "$@"`)

	lines, stderr := startUntilReady(t, cmd)

	return sweepRun{cmd: cmd, lines: lines, stderr: stderr}
}

// judge fails t unless the script exited with status, named the signal, said the truth
// about the command, and left nothing. It returns the end of the run. The scopes are in
// the group parent.
func (s sweepRun) judge(t *testing.T, parent, signal string, status int) string {
	t.Helper()

	var end, said string

	switch {
	case readText(t, filepath.Join(s.cmd.Dir, "group")) != "":
		end = sweepRan
	case readText(t, filepath.Join(s.cmd.Dir, "state")) == "started\n":
		end = sweepStarted
	default:
		end, said = sweepBefore, beforeCommand
	}

	want := "bounded: stopped by " + signal + said + noneIsLeft + "\n"

	if got := s.cmd.ProcessState.ExitCode(); got != status || s.stderr.String() != want {
		t.Errorf("%s: exit %d and %q, want exit %d and %q", end, got, s.stderr, status, want)
	}

	assertScopeGone(t, fmt.Sprintf("%s/bounded-%d-sweep.scope", parent, s.cmd.Process.Pid), s.cmd.Dir)

	return end
}

// signalWhenReady starts cmd, sends it the signal after its line "ready", and waits
// for its end. It returns the error output.
func signalWhenReady(t *testing.T, cmd *exec.Cmd, signal syscall.Signal) string {
	t.Helper()

	_, stderr := startUntilReady(t, cmd)
	endBySignal(t, cmd, signal)

	return stderr.String()
}

// startUntilReady starts cmd and waits for its line "ready". It returns the rest of the
// output, and the error output, which is complete after the end of cmd. The caller of
// the tests can ignore signals, as nohup does, and a shell cannot trap a signal that it
// got as ignored. So env sets them back, and then runs cmd in its own process.
func startUntilReady(t *testing.T, cmd *exec.Cmd) (*bufio.Reader, *strings.Builder) {
	t.Helper()

	env, err := exec.LookPath("env")
	if err != nil {
		t.Fatal(err)
	}

	cmd.Args = append([]string{env, "--default-signal=HUP,INT,TERM", cmd.Path}, cmd.Args[1:]...)
	cmd.Path = env

	stderr := &strings.Builder{}
	cmd.Stderr = stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	err = cmd.Start()
	if err != nil {
		t.Fatal(err)
	}

	lines := bufio.NewReader(stdout)
	assertLine(t, lines, "ready\n")

	return lines, stderr
}

// assertLine stops t unless want is the next line.
func assertLine(t *testing.T, lines *bufio.Reader, want string) {
	t.Helper()

	line, err := lines.ReadString('\n')
	if err != nil || line != want {
		t.Fatalf("the script printed %q, %v, want %q", line, err, want)
	}
}

// endBySignal sends the signal to cmd, waits for its end and returns the time that it
// took. It stops t when that is too long.
func endBySignal(t *testing.T, cmd *exec.Cmd, signal syscall.Signal) time.Duration {
	t.Helper()

	begin := time.Now()

	err := cmd.Process.Signal(signal)
	if err != nil {
		t.Fatal(err)
	}

	_ = cmd.Wait() //nolint:errcheck // The caller checks the exit code.

	took := time.Since(begin)
	if took > lateAfter {
		t.Fatalf("the script ended %v after the signal, want at most %v", took, lateAfter)
	}

	return took
}

// assertDidNotRun runs cmd, whose command makes the file ran, and fails t unless the
// script exits with status and prints want, and the command did not run.
func assertDidNotRun(t *testing.T, cmd *exec.Cmd, status int, want string) {
	t.Helper()

	out, _ := cmd.CombinedOutput() //nolint:errcheck // The exit code is checked.
	assertEnd(t, cmd, string(out), status, want)
}

// assertEnd fails t unless cmd, which printed out, exited with status and printed
// want, and its command, which makes the file ran, did not run.
func assertEnd(t *testing.T, cmd *exec.Cmd, out string, status int, want string) {
	t.Helper()

	if got := cmd.ProcessState.ExitCode(); got != status || !strings.Contains(out, want) {
		t.Errorf("exit %d and %q, want exit %d with %q", got, out, status, want)
	}

	_, err := os.Stat(filepath.Join(cmd.Dir, "ran"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the command ran: %v", err)
	}
}

// TestBoundedNoScope checks that the command does not run when there is no scope
// with the limits. The PATH holds the programs of the script, and in place of
// systemd-run a stand-in or nothing.
func TestBoundedNoScope(t *testing.T) {
	t.Parallel()

	// runs is a systemd-run that runs the command in no scope.
	const runs = `while [ "$1" != env ]; do shift; done; while [ "$1" != sh ]; do shift; done; exec "$@"`

	cases := []struct{ name, systemdRun, want string }{
		{"no systemd-run", "", "there is no systemd-run, so there is no limit"},
		{"systemd-run fails", "echo 'Failed to connect' >&2; exit 1", noScope},
		{"a run in another group", runs, noScope},
	}
	compared := countCases(t, 3)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			cmd := boundedCommand(t, small, "20", "20", "/bin/sh", "-c", ": >ran")
			bin := filepath.Join(cmd.Dir, "bin")
			cmd.Env = append(cmd.Env, "PATH="+bin)

			writeProgram(t, bin, "systemctl", "exit 1")

			if c.systemdRun != "" {
				writeProgram(t, bin, systemdRun, c.systemdRun)
			}

			for _, name := range []string{"sh", "id", "date", "mktemp", "rm", "env"} {
				err := linkProgram(t, bin, name)
				if err != nil {
					t.Fatal(err)
				}
			}

			assertDidNotRun(t, cmd, 1, c.want+didNotRun)
		})
	}
}

// standIn puts a stand-in for the program name first on the PATH of cmd. In its
// code, $real is the program.
func standIn(t *testing.T, cmd *exec.Cmd, name, code string) {
	t.Helper()

	path, err := exec.LookPath(name)
	if err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(cmd.Dir, "bin")
	writeProgram(t, bin, name, "real='"+path+"'\n"+code)
	cmd.Env = append(cmd.Env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// keepResult writes the result that systemd has for the scope of cmd into the file
// result of its folder. The script makes systemd forget the scope.
func keepResult(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	standIn(t, cmd, "systemctl", `case "$*" in *reset-failed*) `+
		`"$real" --user show -p Result "$3" >result;; esac; exec "$real" "$@"`)
}

// changeArg is the code of a systemd-run that runs the real one with one argument
// changed. The change is an arm of a case.
func changeArg(arm string) string {
	return `n=$#; while [ "$n" -gt 0 ]; do case $1 in ` + arm +
		`;; *) set -- "$@" "$1";; esac; shift; n=$((n - 1)); done; exec "$real" "$@"`
}

// leaveInGroup is the code of a mkdir that leaves a process in the group of the scope
// for the given seconds.
func leaveInGroup(seconds string) string {
	return `"$real" "$@" && { sleep ` + seconds + ` >/dev/null 2>&1 & }`
}

// TestBoundedBusyGroup checks that the command runs when the group of the scope still
// has a process for a moment, as after a mkdir that just ended. The script tries for
// much longer than the process stays.
func TestBoundedBusyGroup(t *testing.T) {
	t.Parallel()
	needManager(t)

	cmd := boundedCommand(t, enough, "50", "60", "sh", "-c", "echo out; exit 7")
	standIn(t, cmd, makeDir, leaveInGroup("0.3"))
	assertRan(t, cmd)
}

// assertRan runs cmd, whose command prints out and exits with 7, and fails t unless the
// command ran.
func assertRan(t *testing.T, cmd *exec.Cmd) {
	t.Helper()

	out, _ := cmd.CombinedOutput() //nolint:errcheck // The exit code is checked.
	if got := cmd.ProcessState.ExitCode(); got != 7 || !strings.HasPrefix(string(out), "out\nbounded: exit 7, ") {
		t.Errorf("exit %d and %q, want exit 7 and the output of the command", got, out)
	}
}

// TestBoundedWrongScope checks that the command does not run in a scope that has not
// each limit, which systemd makes when the system cannot set a limit, not in a scope
// that is not the one of the script, and not without a group of its own.
func TestBoundedWrongScope(t *testing.T) {
	t.Parallel()
	needManager(t)

	cases := []struct{ name, program, code, want string }{
		// The value infinity is no limit.
		{"no limit on the memory", systemdRun, changeArg(`MemoryMax=*) set -- "$@" MemoryMax=infinity`), noScope},
		{"no limit on the processes", systemdRun, changeArg(`TasksMax=*) set -- "$@" TasksMax=infinity`), noScope},
		{"another scope", systemdRun, changeArg(`--unit=*) set -- "$@" "--unit=bounded-other-$$.scope"`), noScope},
		{"no folder for the group", makeDir, "exit 1", noGroup},
		// The system refuses to give the memory to the groups below a group that has
		// a process.
		{"no memory for the group", makeDir, leaveInGroup("600"), noGroup},
	}
	compared := countCases(t, 5)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			cmd := boundedCommand(t, small, "20", "60", "touch", "ran")
			keepResult(t, cmd)
			standIn(t, cmd, c.program, c.code)
			assertDidNotRun(t, cmd, 1, c.want+didNotRun)

			// The script gives up, and does not wait for the time limit.
			result := readText(t, filepath.Join(cmd.Dir, "result"))
			if result != "Result=success\n" {
				t.Errorf("systemd has %q for the scope", result)
			}
		})
	}
}

// TestBoundedWaitsForTheResult gives the script a systemctl that says one time that
// the scope still ends, and has no result before the script asks again.
func TestBoundedWaitsForTheResult(t *testing.T) {
	t.Parallel()
	needManager(t)

	cmd := boundedCommand(t, enough, "50", "1", "sleep", "600")
	standIn(t, cmd, "systemctl", `case "$*" in`+
		` *ActiveState*) [ -e asked ] && : >settled; : >asked; [ -e settled ] || { echo deactivating; exit; };;`+
		` *'-p Result'*) [ -e settled ] || { echo success; exit; };; esac; exec "$real" "$@"`)

	out, _ := cmd.CombinedOutput() //nolint:errcheck // The output is checked.
	if !strings.Contains(string(out), "the limit on the time, 1 seconds, was reached") {
		t.Errorf("the output does not name the limit:\n%s", out)
	}
}

func TestBoundedArguments(t *testing.T) {
	t.Parallel()

	cases := [][]string{
		{},
		{small, "20", "20"},
		{"", "20", "20"},
		{"0", "20", "20"},
		{"64X", "20", "20"},
		{"50%", "20", "20"},
		{"infinity", "20", "20"},
		{small, "", "20"},
		{small, "0", "20"},
		{small, "1", "20"},
		{small, "infinity", "20"},
		{small, "20", ""},
		{small, "20", "0"},
		{small, "20", "10min"},
	}
	compared := countCases(t, 14)

	for i, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			defer compared()

			// The first two have too few arguments, and the others a bad limit.
			if i > 1 {
				args = append(args, "touch", "ran")
			}

			assertDidNotRun(t, boundedCommand(t, args...), 2, "usage: bounded.sh ")
		})
	}
}
