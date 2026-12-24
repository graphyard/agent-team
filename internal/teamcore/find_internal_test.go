// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// TestRunningTeam checks the folder and the errors of RunningTeam. The commands
// that use it are in TestFindSession of cmd/agent-team.
func TestRunningTeam(t *testing.T) {
	t.Parallel()
	config := func(root, id string) string {
		return filepath.Join(root, ".agent-team", "sessions", id, "herdr", "config")
	}
	compared := testutil.CountCases(t, 7)
	for name, c := range map[string]struct {
		prepare func(tm *team)
		want    []string // want is in the error; nil is the folder of the team.
	}{
		"one": {func(*team) {}, nil},
		"only its holder": {func(tm *team) {
			tm.fake.end(tm.core().Serve)
		}, nil},
		"two": {func(tm *team) {
			tm.addCore(900, roleServe, "c-two", config(tm.root, "two"))
		}, []string{
			"more than one team of ", "\n", sessionID + " (team t, core " + coreName + ")", "two (core c-two)",
		}},
		"another project": {func(tm *team) {
			tm.fake.stop(coreName)
			tm.addCore(900, roleServe, "c-other", config("/other", "two"))
			tm.addCore(899, roleServe, "c-hand", "/by-hand/herdr/config") // It is no session.
		}, []string{"no team of ", "other projects:\n/other/.agent-team/sessions/two (core c-other)"}},
		"unreadable": {func(tm *team) { tm.unreadable(900) }, []string{"PID 900", "its team is not known"}},
		"no system":  {func(tm *team) { tm.host.Proc = "/none" }, []string{"name the session"}},
		"no folder": {
			func(tm *team) { tm.host.Proc = filepath.Join(tm.dir, "manifest.json") }, []string{"read the processes"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			c.prepare(tm)
			dir, err := tm.host.RunningTeam(tm.root)
			if c.want != nil {
				tm.failed(err, c.want...)
				return
			}
			if err != nil || dir != tm.dir {
				t.Errorf("RunningTeam = %q, %v; want %q", dir, err, tm.dir)
			}
		})
	}
}
