// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"fmt"
	"os"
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

// The ends of the line of the session of a team, when its core does not run and when
// it runs.
const (
	endStopped = "built 2026-01-02 10:00:00 UTC"
	endRuns    = endStopped + ", runs"
)

// listed returns the text of Sessions for the session of tm, whose line has the end
// end.
func (tm *team) listed(end string) string {
	return "sessions of " + tm.root + ", the newest last:\n'" + tm.dir + "' (team t, " + end + ")"
}

// unlisted returns the text of Sessions for a project with no session.
func (tm *team) unlisted() string {
	return "no session of " + tm.root + " to start. Make one: agent-team build"
}

// TestSessions checks the text of Sessions for a project with the one session of
// the fake, which runs, and that no program runs for it. The order of several
// sessions, and each kind of entry, are in TestStartLists of cmd/agent-team.
func TestSessions(t *testing.T) {
	t.Parallel()
	manifest := func(tm *team) string { return filepath.Join(tm.dir, "manifest.json") }
	compared := testutil.CountCases(t, 8)
	for name, prepare := range map[string]func(tm *team) string{
		"a core": func(tm *team) string { return tm.listed(endRuns) },
		"only its holder": func(tm *team) string {
			tm.fake.end(tm.core().Serve)
			return tm.listed(endRuns)
		},
		"no core": func(tm *team) string {
			tm.fake.stop(coreName)
			tm.addCore(900, roleServe, coreName, tm.configHome()+"-2") // Its name plays no part.
			return tm.listed(endStopped)
		},
		"another core that cannot be read": func(tm *team) string {
			tm.unreadable(900)
			return tm.listed(endRuns)
		},
		"no process folder": func(tm *team) string {
			tm.host.Proc = "/none"
			return tm.listed(endStopped)
		},
		"refused": func(tm *team) string {
			tm.write(manifest(tm), "")
			return "start refuses these folders:\n" + manifest(tm) + ": unexpected end of JSON input\n" + tm.unlisted()
		},
		"no session": func(tm *team) string {
			tm.check(os.Rename(filepath.Dir(tm.dir), filepath.Join(tm.root, "away")))
			return tm.unlisted()
		},
		"no folder": func(tm *team) string {
			tm.check(os.Rename(filepath.Dir(tm.dir), filepath.Join(tm.root, "away")))
			tm.write(filepath.Dir(tm.dir), "")
			return ""
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			want := prepare(tm)
			got, err := tm.host.Sessions(tm.root)
			if want == "" {
				tm.failed(err, "read the sessions: ", filepath.Dir(tm.dir))
			} else if err != nil {
				t.Error(err)
			}
			if got != want {
				t.Errorf("Sessions = %q\nwant %q", got, want)
			}
			if calls := tm.fake.lines(); len(calls) > 0 {
				t.Errorf("calls %q, want none", calls)
			}
		})
	}
}

// olderProject is a project with the count older of sessions of an older
// agent-team, with a broken folder, and with a session that start accepts.
type olderProject struct {
	older          int
	broken, usable bool
}

// prepare makes the project from tm and returns the text of Sessions for it.
func (p olderProject) prepare(tm *team) string {
	tm.t.Helper()
	sessions := filepath.Dir(tm.dir)
	want := []string{
		"",
		"1 session of an older agent-team needs a new build\n",
		"2 sessions of an older agent-team need a new build\n",
	}[p.older]
	for i := range p.older {
		tm.write(filepath.Join(sessions, fmt.Sprintf("old-%d", i), "manifest.json"), `{"schema": 1}`)
	}
	if p.broken {
		file := filepath.Join(sessions, "broken", "manifest.json")
		tm.write(file, "")
		want += "start refuses these folders:\n" + file + ": unexpected end of JSON input\n"
	}
	if p.usable {
		return want + tm.listed(endRuns)
	}
	tm.check(os.Rename(tm.dir, filepath.Join(tm.root, "away")))
	return want + tm.unlisted()
}

// TestSessionsOfOlder checks that the sessions of an older agent-team share one line
// with their count, before the folders that have another reason and before the
// sessions. Each wanted text names the command agent-team build one time at most.
func TestSessionsOfOlder(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 3*2*2)
	for i := range 3 * 2 * 2 {
		p := olderProject{older: i / 4, broken: i/2%2 == 1, usable: i%2 == 1}
		t.Run(fmt.Sprintf("%+v", p), func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			want := p.prepare(tm)
			got, err := tm.host.Sessions(tm.root)
			if err != nil || got != want {
				t.Errorf("Sessions = %q, %v\nwant %q", got, err, want)
			}
		})
	}
}
