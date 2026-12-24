// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
)

// TestDeviceIsRefused makes the one device that Linux lets each user make.
func TestDeviceIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t, taskFiles())
	err := syscall.Mknod(filepath.Join(w.task, "outputs", "x"), syscall.S_IFCHR|0o600, 0)
	if err != nil {
		t.Skipf("this system makes no device: %v", err)
	}
	checkRefused(t, w, &refusal{rules: []int{6}, texts: "/outputs/x is a device"}, w.options(), taskclean.Hooks{})
}

// findmnt is the part of the output of findmnt --json that the test reads.
type findmnt struct {
	Filesystems []map[string]string `json:"filesystems"`
}

// TestMountsAgreeWithFindmnt asks another tool for the list.
func TestMountsAgreeWithFindmnt(t *testing.T) {
	t.Parallel()
	program, err := exec.LookPath("findmnt")
	if err != nil {
		t.Skip("findmnt is not installed")
	}
	var got, want []string
	// Another program can mount or unmount between the two reads.
	for range 5 {
		//nolint:gosec // the program is findmnt
		cmd := exec.CommandContext(t.Context(), program, "--json", "--list", "--output", "TARGET")
		out, runErr := cmd.Output()
		check(t, runErr)
		var list findmnt
		check(t, json.Unmarshal(out, &list))
		want = make([]string, 0, len(list.Filesystems))
		for _, f := range list.Filesystems {
			want = append(want, f["target"])
		}
		got, err = taskclean.Mounts()
		check(t, err)
		slices.Sort(got)
		slices.Sort(want)
		if len(want) > 0 && slices.Equal(got, want) {
			return
		}
	}
	t.Errorf("the mounts are %q, and findmnt has %q", got, want)
}
