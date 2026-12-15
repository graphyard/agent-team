// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// countCases returns the function that a case calls after it compared its
// result. The test fails when the number of calls is not want.
func countCases(t *testing.T, want int32) func() {
	t.Helper()

	var compared atomic.Int32

	t.Cleanup(func() {
		if got := compared.Load(); got != want {
			t.Errorf("compared %d cases, want %d", got, want)
		}
	})

	return func() { compared.Add(1) }
}

const (
	fileA     = "a/a.go"
	nameError = "Error"
)

// funcReport is the output of go tool cover -func for two files of the test
// module, with its tab characters and its total line.
const funcReport = "example.com/m/a/a.go:10:\tF\t100.0%\n" +
	"example.com/m/a/a.go:20:\tError\t0.0%\n" +
	"example.com/m/main.go:5:\tmain\t0.0%\n\n" +
	"total:\t\t(statements)\t50.0%\n"

func TestParseFuncs(t *testing.T) {
	t.Parallel()

	got, err := parseFuncs(strings.NewReader(funcReport), testModule)
	if err != nil {
		t.Fatal(err)
	}

	want := []funcCover{
		{file: fileA, name: "F", percent: 100},
		{file: fileA, name: nameError, percent: 0},
		{file: "main.go", name: "main", percent: 0},
	}
	if !slices.Equal(got, want) {
		t.Errorf("parseFuncs = %v, want %v", got, want)
	}

	bad := []string{
		"example.com/m/a/a.go:10:\tF\n",
		"example.com/m/a/a.go:10:\tF\t100.0%\textra\n",
		"example.com/m/a/a.go:10:\tF\t100.0\n",
		"example.com/m/a/a.go:10:\tF\tx%\n",
		"example.com/other/a.go:10:\tF\t100.0%\n",
		"example.com/m/a/a.go\tF\t100.0%\n",
	}
	compared := countCases(t, 6)

	for _, text := range bad {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			defer compared()

			_, err := parseFuncs(strings.NewReader(text), testModule)
			if !errors.Is(err, errMalformedFuncLine) {
				t.Errorf("parseFuncs(%q) error = %v, want errMalformedFuncLine", text, err)
			}
		})
	}
}

func TestCheckFuncs(t *testing.T) {
	t.Parallel()

	covered := funcCover{file: fileA, name: "F", percent: 100}
	zero := funcCover{file: fileA, name: nameError, percent: 0}
	allowZero := AllowedFunc{File: fileA, Function: nameError, Reason: "only the process can call it"}

	tests := []struct {
		name  string
		funcs []funcCover
		allow []AllowedFunc
		want  []string
	}{
		{name: "all covered", funcs: []funcCover{covered}},
		{
			name:  "a function at 0.0 percent",
			funcs: []funcCover{covered, zero},
			want:  []string{"a/a.go: Error has 0.0% coverage"},
		},
		{
			name:  "an allowed function at 0.0 percent",
			funcs: []funcCover{covered, zero},
			allow: []AllowedFunc{allowZero},
		},
		{
			name:  "an entry with no reason",
			funcs: []funcCover{zero},
			allow: []AllowedFunc{{File: fileA, Function: nameError, Reason: " "}},
			want:  []string{"a/a.go: Error has no reason"},
		},
		{
			name:  "an entry that names no function",
			funcs: []funcCover{covered},
			allow: []AllowedFunc{{File: fileA, Function: "Gone", Reason: "r"}},
			want:  []string{"a/a.go: Gone names no function"},
		},
		{
			name:  "an entry for a function that a test covers",
			funcs: []funcCover{covered},
			allow: []AllowedFunc{{File: fileA, Function: "F", Reason: "r"}},
			want:  []string{"a/a.go: F is covered by a test"},
		},
		{
			// The entry names the function of another file.
			name:  "an entry for the same name in another file",
			funcs: []funcCover{zero, {file: "b/b.go", name: nameError, percent: 50}},
			allow: []AllowedFunc{{File: "b/b.go", Function: nameError, Reason: "r"}},
			want:  []string{"a/a.go: Error has 0.0% coverage", "b/b.go: Error is covered by a test"},
		},
		{
			// One name, two methods of a file: the entry covers both.
			name:  "two functions of one name",
			funcs: []funcCover{zero, {file: fileA, name: nameError, percent: 100}},
			allow: []AllowedFunc{allowZero},
		},
		{name: "no function", want: []string{"nothing was checked"}},
	}
	compared := countCases(t, 9)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			assertMessages(t, checkFuncs(tt.funcs, tt.allow), tt.want)
		})
	}
}

func TestRunFuncs(t *testing.T) {
	t.Parallel()

	const (
		allowMain = `{"file": "main.go", "function": "main", "reason": "the process starts it"}`
		allowErr  = `{"file": "a/a.go", "function": "Error", "reason": "a test cannot reach it"}`
	)

	tests := []struct {
		name    string
		report  string
		allow   string
		wantErr error
	}{
		{
			name:   "every 0.0 percent function is allowed",
			report: funcReport,
			allow:  "[" + allowMain + "," + allowErr + "]",
		},
		{
			name:    "a function that no entry names",
			report:  funcReport,
			allow:   "[" + allowMain + "]",
			wantErr: errFuncCoverage,
		},
		{name: "an empty report", report: "total:\t(statements)\t0.0%\n", allow: "[]", wantErr: errFuncCoverage},
		{name: "a report that does not parse", report: "x\n", allow: "[]", wantErr: errMalformedFuncLine},
		{name: "an allow list that does not parse", report: funcReport, allow: "{", wantErr: errAllowList},
	}
	compared := countCases(t, 5)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			dir := t.TempDir()
			report, allow := filepath.Join(dir, "funcs.txt"), filepath.Join(dir, "allow.json")

			for path, text := range map[string]string{report: tt.report, allow: tt.allow} {
				err := os.WriteFile(path, []byte(text), 0o600)
				if err != nil {
					t.Fatal(err)
				}
			}

			err := run(&options{funcs: report, allow: allow, module: testModule})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("run error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
