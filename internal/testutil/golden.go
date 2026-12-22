// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

const (
	// updateGoldenEnv is the environment variable that makes AssertGolden
	// write the golden files.
	updateGoldenEnv = "AGENT_TEAM_UPDATE_GOLDEN"

	goldenDirPerm  = 0o750
	goldenFilePerm = 0o600
)

// AssertGolden compares got with the file at path. If the environment variable
// AGENT_TEAM_UPDATE_GOLDEN is "1", it writes got to path first. Otherwise it
// only reads the file. It fails tb if the file cannot be read, and reports an
// error that names the first different line if the bytes differ.
func AssertGolden(tb testing.TB, path string, got []byte) {
	tb.Helper()

	if os.Getenv(updateGoldenEnv) == "1" {
		err := os.MkdirAll(filepath.Dir(path), goldenDirPerm)
		if err == nil {
			err = os.WriteFile(path, got, goldenFilePerm)
		}

		if err != nil {
			tb.Fatalf("testutil: write golden %s: %v", path, err)
		}
	}

	want, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		tb.Fatalf("testutil: read golden %s: %v (set %s=1 to write it)", path, err, updateGoldenEnv)
	}

	if !bytes.Equal(got, want) {
		tb.Errorf("testutil: %s differs: %s", path, diffSummary(got, want))
	}
}

// diffSummary describes the first line where got and want differ.
func diffSummary(got, want []byte) string {
	gotLines := bytes.Split(got, []byte("\n"))
	wantLines := bytes.Split(want, []byte("\n"))

	for i := range max(len(gotLines), len(wantLines)) {
		var g, w []byte
		if i < len(gotLines) {
			g = gotLines[i]
		}

		if i < len(wantLines) {
			w = wantLines[i]
		}

		if !bytes.Equal(g, w) {
			return "first difference at line " + strconv.Itoa(i+1) + "\n got: " + string(g) + "\nwant: " + string(w)
		}
	}

	return "same lines, different bytes"
}
