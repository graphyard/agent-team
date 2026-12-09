// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// childWaitDelay is the time that RunChild waits for the output of a child
// after the child is killed.
const childWaitDelay = time.Second

// parentSuffix is the suffix of the environment variable that holds the
// process ID of the parent of a child.
const parentSuffix = "_PARENT_PID"

// RunChild runs the tests that match the pattern run again in a child
// process of the test binary, with the environment variable env set to value.
// The test in the child calls [ChildValue] with env to know that it is the
// child. The child gets the time that is left before the deadline of t as its
// -test.timeout. RunChild returns the combined output of the child and
// whether the child passed. It fails t if the child process cannot start.
//
// Use it to show that a check fails: give the check a wrong input in the child,
// and assert that the child does not pass.
func RunChild(t *testing.T, run, env, value string) (string, bool) {
	t.Helper()

	deadline, _ := t.Deadline() // the zero time when t has no deadline

	cmd := childCommand(t.Context(), deadline, run, env, value)

	out, err := cmd.CombinedOutput()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("testutil: run child %s: %v", run, err)
	}

	return string(out), err == nil
}

// RequireChildFails runs the subtest named subtest of the top-level test
// named test in a child of [RunChild], with env set to value. It fails t
// unless the child fails that subtest, its output contains want, and it did
// not panic.
//
// Use it to show that a conformance suite rejects a wrong implementation:
// in the child, the test runs the suite on the implementation that value
// names.
func RequireChildFails(t *testing.T, test, subtest, env, value, want string) {
	t.Helper()

	out, passed := RunChild(t, "^"+test+"$/^"+subtest+"$", env, value)
	if !childFailed(out, passed, test+"/"+subtest, want) {
		t.Errorf("testutil: %s with %s=%s does not fail with %q; output:\n%s", test+"/"+subtest, env, value, want, out)
	}
}

// childFailed reports whether a child with the output out, that passed or
// not, failed the test name with a message that contains want, with no
// panic.
func childFailed(out string, passed bool, name, want string) bool {
	return !passed && strings.Contains(out, "--- FAIL: "+name) && strings.Contains(out, want) &&
		!strings.Contains(out, "panic:")
}

// ChildValue returns the value of the environment variable env in a child of
// [RunChild], or "" in any other process. A value of env that a process
// inherits from its own environment does not count, because RunChild also
// records the process ID of the parent.
func ChildValue(env string) string {
	if os.Getenv(env+parentSuffix) != strconv.Itoa(os.Getppid()) {
		return ""
	}

	return os.Getenv(env)
}

// childCommand returns the command that runs the tests that match the
// pattern run in a child, with env set to value. A deadline that is not zero
// gives the child the time that is left as its -test.timeout.
func childCommand(ctx context.Context, deadline time.Time, run, env, value string) *exec.Cmd {
	args := []string{"-test.run=" + run, "-test.count=1"}
	if !deadline.IsZero() {
		args = append(args, "-test.timeout="+time.Until(deadline).String())
	}

	//nolint:gosec // G204: the child is this test binary, with a pattern from the test.
	cmd := exec.CommandContext(ctx, os.Args[0], args...)
	cmd.Env = append(os.Environ(), env+"="+value, env+parentSuffix+"="+strconv.Itoa(os.Getpid()))
	cmd.WaitDelay = childWaitDelay

	return cmd
}
