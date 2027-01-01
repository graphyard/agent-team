// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

// commandLine returns the command line of the process pid, or "" for none.
func commandLine(t *testing.T, pid int) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), //nolint:gosec // G204: a number.
		"ps", "-ww", "-o", "args=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// self is the PID of the member, and the number of its group.
func (m *member) self() int { return m.cmd.Process.Pid }

// TestServeEnds ends a member and its service in each way, while the service is
// idle and while a call runs. No process of the service and of its call stays. The
// test knows each process by its PID, and the call by the number of its group.
func TestServeEnds(t *testing.T) {
	t.Parallel()
	ends := map[string]struct {
		do    func(*member) error
		stays bool // stays tells that the member goes on.
	}{
		"the member ends":       {func(m *member) error { return syscall.Kill(m.self(), syscall.SIGTERM) }, false},
		"the member is killed":  {func(m *member) error { return syscall.Kill(m.self(), syscall.SIGKILL) }, false},
		"the terminal closes":   {func(m *member) error { return syscall.Kill(-m.self(), syscall.SIGHUP) }, false},
		"the service is killed": {func(m *member) error { return syscall.Kill(m.service(), syscall.SIGKILL) }, true},
		"both at one moment": {func(m *member) error {
			return errors.Join(syscall.Kill(m.service(), syscall.SIGKILL), syscall.Kill(m.self(), syscall.SIGKILL))
		}, false},
	}
	compared := testutil.CountCases(t, 10)
	for name, end := range ends {
		t.Run(name+", idle", func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir).start()
			m.check(end.do(m))
			m.ended(end.stays)
		})
		t.Run(name+", in a call", func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir).start()
			open := m.hangs()
			if !groupRuns(open.group) {
				t.Fatal("the group of the call does not run before the end")
			}
			m.check(end.do(m))
			m.ended(end.stays)
			if !until(func() bool { return !groupRuns(open.group) }) {
				t.Error("the group of the call stays")
			}
			if text := open.wait(); text == "" || signedOut().MatchString(text) {
				t.Errorf("the stand-in says %q", text)
			}
		})
	}
}

// ended checks that the service ends, and that the member goes on or not.
//
//nolint:revive // stays is what the test wants and controls nothing else.
func (m *member) ended(stays bool) {
	m.t.Helper()
	if !until(func() bool { return !runs(m.t, m.service()) }) {
		m.t.Error("the service stays")
	}
	if !until(func() bool { return runs(m.t, m.self()) == stays }) {
		m.t.Errorf("the member runs: %t, want %t", !stays, stays)
	}
}

// TestServeSurvivesAStop stops the group of the member, as ctrl+z in its terminal
// does. The service is in a session of its own, so it still answers.
func TestServeSurvivesAStop(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir).start()
	m.check(syscall.Kill(-m.cmd.Process.Pid, syscall.SIGSTOP))
	if got := m.ask(aText, fixed()...); got.code != 0 {
		t.Errorf("answer %+v of a stopped member", got)
	}
}

// TestServeAgain starts the member again while the old service still runs. The new
// service answers, also after the old one ended.
func TestServeAgain(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir).start()
	old, first := m.service(), m.cmd.Process.Pid
	m.start()
	m.check(syscall.Kill(first, syscall.SIGKILL))
	if !until(func() bool { return !runs(m.t, old) }) {
		t.Fatal("the old service stays")
	}
	if got := m.ask(aText, fixed()...); got.code != 0 || m.service() == old || !runs(m.t, m.service()) {
		t.Errorf("answer %+v, services %v; want an answer of the new one", got, m.services())
	}
}

// TestServeSeesAnOldEnd starts a service whose parent is not the member that it
// names, as when the member ended before the first look. It ends at once.
func TestServeSeesAnOldEnd(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir)
	//nolint:gosec // G204: the test binary and the fake.
	cmd := exec.CommandContext(t.Context(), os.Args[0], judgeDir, "serve", "--parent", "1", "--claude",
		testutil.Testdata(t, fakeName), m.dir)
	cmd.Env = m.environ()
	begin := time.Now()
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "the judge ends: the member ended") || time.Since(begin) > settle {
		t.Errorf("%v after %v, want the end of the service:\n%s", err, time.Since(begin), out)
	}
}
