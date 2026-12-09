// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// recorder is a testing.TB that records the messages of Errorf and Fatalf.
// Fatalf ends the goroutine, as testing.T does. Other methods of testing.TB
// panic.
type recorder struct {
	testing.TB

	errors, fatals []string
}

func (*recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.fatals = append(r.fatals, fmt.Sprintf(format, args...))
	runtime.Goexit()
}

// assertGolden calls AssertGolden with a recorder in a new goroutine, so that
// a Fatalf ends only that goroutine.
func assertGolden(path string, got []byte) *recorder {
	r := &recorder{}
	done := make(chan struct{})

	go func() {
		defer close(done)

		testutil.AssertGolden(r, path, got)
	}()

	<-done

	return r
}

// Values of the AssertGolden tests.
const (
	twoLines   = "a\nb\n"
	diffLine2  = "first difference at line 2"
	goldenPerm = 0o600
)

func TestAssertGolden(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		want       string
		got        string
		wantErrors []string
	}{
		{name: "equal", want: twoLines, got: twoLines},
		{
			name: "second line differs", want: twoLines, got: "a\nc\n",
			wantErrors: []string{diffLine2, " got: c", "want: b"},
		},
		{
			name: "extra line", want: "a\n", got: twoLines,
			wantErrors: []string{diffLine2, " got: b"},
		},
		{
			name: "extra line with no final newline", want: "a", got: "a\nb",
			wantErrors: []string{diffLine2, " got: b"},
		},
		{
			name: "missing line", want: twoLines, got: "a\n",
			wantErrors: []string{diffLine2, "want: b"},
		},
		{
			name: "carriage return", want: "a\n", got: "a\r\n",
			wantErrors: []string{"first difference at line 1"},
		},
		{name: "empty and nil", want: "", got: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "golden.txt")

			err := os.WriteFile(path, []byte(tt.want), goldenPerm)
			if err != nil {
				t.Fatal(err)
			}

			checkGolden(t, path, assertGolden(path, []byte(tt.got)), tt.wantErrors)
		})
	}
}

// checkGolden checks that r has no Fatalf, and no Errorf when wantErrors is
// empty. Otherwise r has one Errorf that names path and contains each of
// wantErrors.
func checkGolden(t *testing.T, path string, r *recorder, wantErrors []string) {
	t.Helper()

	if len(r.fatals) != 0 {
		t.Fatalf("Fatalf = %q, want none", r.fatals)
	}

	if len(wantErrors) == 0 {
		if len(r.errors) != 0 {
			t.Errorf("Errorf = %q, want none", r.errors)
		}

		return
	}

	if len(r.errors) != 1 || !strings.Contains(r.errors[0], path+" differs") {
		t.Fatalf("Errorf = %q, want one error that names %s", r.errors, path)
	}

	for _, want := range wantErrors {
		if !strings.Contains(r.errors[0], want) {
			t.Errorf("Errorf = %q, want it to contain %q", r.errors[0], want)
		}
	}
}

func TestAssertGoldenMissingFile(t *testing.T) {
	t.Parallel()

	r := assertGolden(filepath.Join(t.TempDir(), "none.txt"), []byte("x"))
	if len(r.fatals) != 1 || !strings.Contains(r.fatals[0], "AGENT_TEAM_UPDATE_GOLDEN=1") || len(r.errors) != 0 {
		t.Errorf("Fatalf = %q, Errorf = %q, want one Fatalf that names AGENT_TEAM_UPDATE_GOLDEN=1", r.fatals, r.errors)
	}
}

// TestAssertGoldenUpdate is not parallel: t.Setenv changes the environment of
// the process.
func TestAssertGoldenUpdate(t *testing.T) {
	t.Setenv("AGENT_TEAM_UPDATE_GOLDEN", "1")

	path := filepath.Join(t.TempDir(), "new", "golden.txt")

	r := assertGolden(path, []byte("new\n"))
	if len(r.fatals) != 0 || len(r.errors) != 0 {
		t.Fatalf("Fatalf = %q, Errorf = %q, want none", r.fatals, r.errors)
	}

	data, err := os.ReadFile(path) //nolint:gosec // G304: a file in the temporary directory of the test.
	if err != nil || string(data) != "new\n" {
		t.Fatalf("golden = %q, %v, want %q", data, err, "new\n")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	if info.Mode().Perm() != goldenPerm {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
}
