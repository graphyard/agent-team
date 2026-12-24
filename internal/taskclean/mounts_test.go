// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskclean"
)

// TestMounts uses the real list of mounts, with a work root behind a link: the
// system lists the real path of a mount.
func TestMounts(t *testing.T) {
	t.Parallel()
	mounts, err := taskclean.Mounts()
	check(t, err)
	if len(mounts) == 0 || !strings.HasPrefix(mounts[0], "/") {
		t.Fatalf("the list of mounts is %q", mounts)
	}
	w := newWorld(t, taskFiles())
	check(t, os.Symlink("data", filepath.Join(w.base, "link")))
	opts := w.options()
	opts.DataDir = filepath.Join(w.base, "link")
	opts.Dir = strings.Replace(w.task, "/data/", "/link/", 1)
	mount := filepath.Join(w.task, "outputs", "data-developer")
	mounts = append(mounts, mount)
	_, err = w.cleanWith(t, opts, taskclean.Hooks{Mounts: func() ([]string, error) { return mounts, nil }})
	if err == nil || !strings.Contains(err.Error(), mount+" is a mount") {
		t.Errorf("err = %v, want the mount %s", err, mount)
	}
	if !exists(filepath.Join(w.task, dataFile)) {
		t.Error("a file is gone")
	}
}
