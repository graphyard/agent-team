// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// startsOf runs the git command cmd and returns the arguments of each git process
// that it starts, itself included, as git reports them. Each process writes a
// file of its own into the trace folder. It fails t when no process has the
// argument process, so that an empty trace does not pass.
func startsOf(t *testing.T, cmd *exec.Cmd, process string) [][]string {
	t.Helper()

	trace := t.TempDir()
	cmd.Env = append(cmd.Env, "GIT_TRACE2_EVENT="+trace)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%q: %v\n%s", cmd.Args, err, out)
	}

	files, err := readTree(trace)
	if err != nil {
		t.Fatal(err)
	}

	var starts [][]string

	for name, data := range files {
		for line := range strings.Lines(string(data)) {
			var event struct {
				Event string   `json:"event"`
				Argv  []string `json:"argv"`
			}

			err = json.Unmarshal([]byte(line), &event)
			if err != nil {
				t.Fatalf("trace %s: %v: %s", name, err, line)
			}

			if event.Event == "start" {
				starts = append(starts, event.Argv)
			}
		}
	}

	if !slices.ContainsFunc(starts, func(argv []string) bool { return slices.Contains(argv, process) }) {
		t.Errorf("the trace lacks %s: %q", process, starts)
	}

	return starts
}

// isMaintenance reports whether argv starts the maintenance of git, or the
// garbage collection that older versions start in its place.
func isMaintenance(argv []string) bool {
	return slices.Contains(argv, "maintenance") || slices.Contains(argv, "gc")
}

// newPushable returns a repository with the branches main and side, which both have
// a commit of their own, and a bare remote. In both repositories a command waits
// for its maintenance, so the trace of the command is complete when it ends.
func newPushable(t *testing.T) string {
	t.Helper()

	dir := filepath.Join(t.TempDir(), "repo")
	Git(t, ".", "init", "-q", "--bare", "-b", "main", dir+".git")
	Git(t, ".", "init", "-q", "-b", "main", dir)
	Git(t, dir, "config", "maintenance.autoDetach", "false")
	Git(t, dir+".git", "config", "maintenance.autoDetach", "false")
	Git(t, dir, "remote", "add", "origin", dir+".git")
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", "first")
	Git(t, dir, "checkout", "-q", "-b", "side")
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", "side")
	Git(t, dir, "checkout", "-q", "main")
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", "main")

	return dir
}

// TestGitStartsNoMaintenance asks git which processes a command of a test starts.
// As the control, each command also runs with no configuration file, and then it
// must start the maintenance.
func TestGitStartsNoMaintenance(t *testing.T) {
	t.Parallel()

	cases := []struct {
		// process is a word of the process that starts the maintenance.
		process string
		args    []string
	}{
		{"commit", []string{"commit", "-q", "--allow-empty", "-m", "x"}},
		{"merge", []string{"merge", "-q", "-m", "x", "side"}},
		{"fetch", []string{"fetch", "-q", "origin"}},
		// git gives the process that receives the push fewer variables.
		{"git-receive-pack", []string{"push", "-q", "origin", "main"}},
	}
	compared := CountCases(t, 8)

	for _, tc := range cases {
		for _, control := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s control=%v", tc.process, control), func(t *testing.T) {
				t.Parallel()

				cmd := GitCommand(t.Context(), newPushable(t), tc.args...)
				if control {
					cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull)
				}

				starts := startsOf(t, cmd, tc.process)

				compared()

				if got := slices.ContainsFunc(starts, isMaintenance); got != control {
					t.Errorf("starts the maintenance = %v, want %v: %q", got, control, starts)
				}
			})
		}
	}
}
