// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestGuardWorkRoot checks how the guard finds the worktree roots that are
// broad paths, for a work root whose name holds glob characters, for a team
// with no work root, for a worktree root that is a link, and for a work root
// that holds no worktree.
func TestGuardWorkRoot(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	glob := filepath.Join(t.TempDir(), "w[1]")
	globRoot := filepath.Join(glob, "t1", "worktrees", "proj")
	linked := filepath.Join(f.work, "t3", "worktrees")
	target := t.TempDir()
	bare := filepath.Join(t.TempDir(), "bare-work")
	mkdirs(t, globRoot, linked, bare)
	err := os.Symlink(target, filepath.Join(linked, "proj"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, work, dir, path, want string }{
		{"a work root with glob characters", glob, f.work, globRoot, ruleDestructive},
		// The guard must not find roots below the folder of the hook instead.
		{"no work root", "", f.work, f.worktree, pass},
		{"a worktree root that is a link", f.work, f.work, filepath.Join(linked, "proj"), ruleDestructive},
		{"a worktree root of the fixture", f.work, f.work, f.worktree, ruleDestructive},
		// No worktree root holds this folder, so only the work root itself does.
		{"a work root that holds no worktree", bare, f.work, bare, ruleDestructive},
	}
	compared := testutil.CountCases(t, 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			own := f.fresh(t)
			own.work = c.work
			g := newGuardHook(t, own, memberDev)
			cmd := hookProcess(t, g.script)
			cmd.Dir = c.dir
			stdin := hookInput(t, guardBash, f.worktree, commandInput("rsync -a --delete /tmp/x/ '"+c.path+"'"))
			if got := decide(t, cmd, stdin); got != c.want {
				t.Errorf("decision = %q, want %q", got, c.want)
			}
		})
	}
}
