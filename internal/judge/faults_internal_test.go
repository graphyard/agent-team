// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestServeCannotStart runs a service that cannot use its folder. It ends with the
// reason, and removes nothing that it cannot replace.
func TestServeCannotStart(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3)
	for name, c := range map[string]struct {
		prepare func(m *member)
		want    string
	}{
		"no folder":   {func(m *member) { m.check(os.Remove(m.dir)) }, "chdir "},
		"no new file": {(*member).readOnly, "the socket: "},
		"a socket before": {func(m *member) {
			m.check(os.WriteFile(filepath.Join(m.dir, socketFile), nil, testFile))
			m.readOnly()
		}, "remove an old file: "},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := newMember(t, judgeDir)
			c.prepare(m)
			//nolint:gosec // G204: the test binary and the fake.
			cmd := exec.CommandContext(t.Context(), os.Args[0], judgeDir, "serve", "--parent",
				strconv.Itoa(os.Getpid()), "--claude", testutil.Testdata(t, fakeName), m.dir)
			cmd.Env = m.environ()
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.HasPrefix(string(out), "agent-team: the judge is off: "+c.want) {
				t.Errorf("%v, printed %q; want an end with %q", err, out, c.want)
			}
		})
	}
}

// readOnly takes the right to write from the judge folder until the end of the test.
func (m *member) readOnly() {
	m.t.Helper()
	const mode = 0o500
	m.check(os.Chmod(m.dir, mode))                             //nolint:gosec // G302: a folder needs its x bit.
	m.t.Cleanup(func() { m.check(os.Chmod(m.dir, testPerm)) }) //nolint:gosec // G302: as above.
}

// TestCallWithNoWorkFolder removes the folder for temporary files. The call does not
// start, and nothing of it stays.
func TestCallWithNoWorkFolder(t *testing.T) {
	t.Parallel()
	m := newMember(t, judgeDir).start()
	m.check(os.Remove(m.tmp))
	if got := m.ask(aText, fixed()...); got != (answer{1, "", "agent-team: claude did not start\n"}) {
		t.Errorf("%+v, want no start", got)
	}
	if left := m.calls(); len(left) > 0 || m.record("calls") != "" {
		t.Errorf("left %v after the calls %q, want nothing", left, m.record("calls"))
	}
}

// TestAskFails checks the stand-in with streams, a folder and a claude that fail.
func TestAskFails(t *testing.T) {
	t.Parallel()
	closed, out := io.Pipe()
	failing := t.TempDir()
	err := errors.Join(closed.Close(), os.Symlink("/bin/false", filepath.Join(failing, fakeName)))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		o    *AskOptions
		want string
	}{
		{nil, refusal},
		{&AskOptions{Args: []string{"-x"}, Environ: []string{TokenVar + "=" + sixBlanks}}, refusal},
		{&AskOptions{Args: fixed(), Stdin: iotest.ErrReader(iotest.ErrTimeout)}, "read the text: timeout"},
		{&AskOptions{Args: fixed(), Dir: "/gone"}, errNoService.Error() + " /gone"},
		{&AskOptions{Args: []string{helpCall}, Stdout: out}, "write: io: read/write on closed pipe"},
		{
			&AskOptions{
				Args: []string{versionCall}, Environ: []string{pathVar + testutil.Testdata(t, pathFolder, broken)},
			},
			noOther,
		},
		{
			// The first folder has no claude, and the claude of the second one fails.
			&AskOptions{Args: []string{versionCall}, Environ: []string{pathVar + t.TempDir() + ":" + failing}},
			filepath.Join(failing, fakeName) + " --version: exit status 1",
		},
	} {
		err := Ask(c.o)
		if err == nil || err.Error() != c.want {
			t.Errorf("Ask(%+v) = %v, want %q", c.o, err, c.want)
		}
	}
	bad := Ask(&AskOptions{Args: []string{helpCall}})
	if bad != nil {
		t.Errorf("--help with no output: %v", bad)
	}
}

// TestWithReplaces checks that a variable is in the environment one time. A program
// that gets it two times can read the old value.
func TestWithReplaces(t *testing.T) {
	t.Parallel()
	env := []string{"A=1", "AB=2", "A=3"}
	got := with(env, "A", []string{"/x", "/y"})
	if !slices.Equal(got, []string{"AB=2", "A=/x:/y"}) || env[0] != "A=1" {
		t.Errorf("%q from %q", got, env)
	}
}
