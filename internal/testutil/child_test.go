// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const childEnv = "TESTUTIL_CHILD"

func TestRunChild(t *testing.T) {
	t.Parallel()

	switch testutil.ChildValue(childEnv) {
	case "pass":
		return
	case "fail":
		t.Fatal("child fails")
	default: // the parent
	}

	tests := []struct {
		value    string
		wantPass bool
		wantOut  string
	}{
		{value: "pass", wantPass: true, wantOut: "PASS"},
		{value: "fail", wantPass: false, wantOut: "--- FAIL: TestRunChild"},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Parallel()

			out, passed := testutil.RunChild(t, "^TestRunChild$", childEnv, tt.value)
			if passed != tt.wantPass || !strings.Contains(out, tt.wantOut) {
				t.Errorf("RunChild(%s) = passed %v, output:\n%s\nwant passed %v and %q",
					tt.value, passed, out, tt.wantPass, tt.wantOut)
			}
		})
	}
}

func TestRequireChildFails(t *testing.T) {
	t.Parallel()

	if testutil.ChildValue(childEnv) == "fail-sub" {
		t.Run("sub", func(t *testing.T) {
			t.Parallel()
			t.Fatal("the wanted message")
		})

		return
	}

	testutil.RequireChildFails(t, "TestRequireChildFails", "sub", childEnv, "fail-sub", "the wanted message")
}

// TestCountCases checks that the returned function counts the cases, and that
// a wrong count fails the test.
func TestCountCases(t *testing.T) {
	t.Parallel()

	const wrong = "wrong-count"
	if testutil.ChildValue(childEnv) == wrong {
		t.Run("sub", func(t *testing.T) {
			t.Parallel()
			testutil.CountCases(t, 2)()
		})

		return
	}

	t.Run("right count", func(t *testing.T) {
		t.Parallel()
		compared := testutil.CountCases(t, 2)
		compared()
		compared()
	})

	testutil.RequireChildFails(t, "TestCountCases", "sub", childEnv, wrong, "compared 1 cases, want 2")
}

// TestChildValueIgnoresAnInheritedValue is not parallel, because it uses t.Setenv.
func TestChildValueIgnoresAnInheritedValue(t *testing.T) {
	t.Setenv(childEnv, "fail")

	if got := testutil.ChildValue(childEnv); got != "" {
		t.Errorf("ChildValue with an inherited value = %q, want \"\"", got)
	}
}
