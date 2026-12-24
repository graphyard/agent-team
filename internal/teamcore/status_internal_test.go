// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

func (tm *team) status() error { return tm.host.Status(tm.t.Context(), tm.dir) }

// term returns the last terminal of the member name in the fake.
func (tm *team) term(name string) *fakeTerm {
	tm.t.Helper()
	terms := tm.core().Terms
	for i := range slices.Backward(terms) {
		if terms[i].Name == name {
			return &terms[i]
		}
	}
	tm.t.Fatalf("no terminal of %s in %+v", name, terms)
	return &fakeTerm{}
}

// statusCase is one state of the member developer.
type statusCase struct {
	prepare func(tm *team, term *fakeTerm)
	line    string // line is the text after the name, with one blank between two fields.
	screen  string // screen is the printed screen, or "".
}

// statusCases returns the cases of TestStatus by their names. The time of the
// last change of the member is now, which is at.
func statusCases(at string) map[string]statusCase {
	const shown = "the screen\n"
	shows := func(status string) func(*team, *fakeTerm) {
		return func(_ *team, term *fakeTerm) { term.Status, term.Screen, term.Turn = status, shown, 2 }
	}
	gone := func(tm *team, _ *fakeTerm) {
		tm.core().Terms = slices.DeleteFunc(tm.core().Terms, func(t fakeTerm) bool { return t.Name == dev })
	}
	return map[string]statusCase{
		stateIdle:    {prepare: shows(statusIdle), line: "idle since " + at},
		stateWorking: {prepare: shows(statusWorking), line: "working since " + at},
		stateDone:    {prepare: shows(statusDone), line: "done since " + at},
		"blocked": {
			prepare: shows(statusTrust), line: "blocked since " + at + " permission: trust this folder", screen: shown,
		},
		stateError: {
			prepare: shows(`{"app":"claude-code","state":"error","kind":"api","msg":"overloaded"}`),
			line:    "error since " + at + " kind: api, msg: overloaded", screen: shown,
		},
		"no status": {prepare: shows(statusNull), line: "no status", screen: shown},
		"ended": {
			prepare: func(_ *team, term *fakeTerm) { term.State, term.Exit, term.Screen = stateFinished, 7, byeScreen },
			line:    "ended since " + at + " exit code 7", screen: byeScreen,
		},
		wordGone: {prepare: gone, line: wordGone},
		"unknown": {
			prepare: shows(`{"app":"another","state":"idle"}`),
			line:    `unknown since ` + at + ` {"app":"another","state":"idle"}`, screen: shown,
		},
		"a state of a later version": {
			// It is not live, so the look goes to the address of the record.
			prepare: func(_ *team, term *fakeTerm) { term.State, term.Screen = "paused", shown },
			line:    "unknown state paused", screen: shown,
		},
		"no turn yet": {
			prepare: func(_ *team, term *fakeTerm) { term.Status, term.Screen = statusTrust, shown },
			line:    "blocked since " + at + " permission: trust this folder, no turn yet", screen: shown,
		},
		"started again": {
			prepare: func(tm *team, term *fakeTerm) {
				term.State = stateFinished
				tm.core().Terms = append(tm.core().Terms, fakeTerm{
					Address: "t9", Name: dev, State: stateLive, Status: statusWorking, Since: term.Since,
				})
				// hc hides an ended terminal by default. A list that has one gives no wrong word.
				tm.fake.answer = answers(callList, fmt.Sprintf(`{"terminals":[
					{"address":"t9","name":%q,"state":"live"},{"address":%q,"name":%q,"state":"finished"}]}`,
					dev, term.Address, dev), "", 0)
			}, line: "working since " + at + " no turn yet",
		},
		"a start that stopped before it": {
			prepare: func(tm *team, _ *fakeTerm) {
				gone(tm, nil)
				tm.writeJSON(filepath.Join(tm.dir, recordFile),
					map[string]any{keySchema: 1, "core": coreName, members: map[string]string{lead: "t1"}})
			}, line: "not started",
		},
		"an earlier day": {
			prepare: func(_ *team, term *fakeTerm) {
				term.Turn, term.Since = 2, time.Now().Add(-48*time.Hour).UnixMilli()
			}, line: "idle since " + time.Now().Add(-48*time.Hour).Format(time.DateTime),
		},
	}
}

// check compares the output of a status, and the calls of it.
func (c *statusCase) check(tm *team, at string) {
	tm.t.Helper()
	tm.check(tm.status())
	want := dev + " " + c.line + "\n" + lead + " idle since " + at + " no turn yet\n"
	if c.screen != "" {
		want += "\n== " + dev + "\n" + strings.TrimRight(c.screen, "\n") + "\n"
	}
	got, blanks := tm.out.String(), regexp.MustCompile(` +`)
	if blanks.ReplaceAllString(got, " ") != blanks.ReplaceAllString(want, " ") {
		tm.t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
	for _, call := range tm.fake.calls {
		if call.line != callList && !strings.HasPrefix(call.line, "hc get --json t") &&
			!strings.HasPrefix(call.line, "hc read --lines 0 t") {
			tm.t.Errorf("call %q", call.line)
		}
		tm.checkEnv(call)
	}
}

// TestStatus checks each word with its time, its detail and its screen, and
// that status only looks.
func TestStatus(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 14)
	names := slices.Collect(maps.Keys(statusCases("")))
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				at := time.Now().Format(time.TimeOnly)
				c := statusCases(at)[name]
				tm := running(t)
				c.prepare(tm, tm.term(dev))
				c.check(tm, at)
			})
		})
	}
}

// TestStatusExitCode checks the form of the output, and that a member that waits
// or ended is no error. Two members at the same screen share it.
func TestStatusExitCode(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := newTeam(t, "", memberSpec{name: dev}, memberSpec{name: lead}, memberSpec{name: "x"},
			memberSpec{name: "y"})
		tm.check(tm.start(StartOptions{}))
		tm.out.Reset()
		at := time.Now().Format(time.TimeOnly)
		tm.term(dev).State, tm.term(dev).Exit = stateFinished, 1
		for _, name := range []string{lead, "y"} {
			*tm.term(name) = fakeTerm{
				Address: tm.term(name).Address, Name: name, State: stateLive, Status: statusTrust,
				Since: tm.term(name).Since, Screen: "Is this a project you trust?\n", Turn: 1,
			}
		}
		tm.term(dev).Screen, tm.term("x").Turn = byeScreen, 3
		tm.check(tm.status())
		want := "developer  ended    since " + at + "  exit code 1\n" +
			"lead       blocked  since " + at + "  permission: trust this folder\n" +
			"x          idle     since " + at + "\n" +
			"y          blocked  since " + at + "  permission: trust this folder\n" +
			"\n== developer\nbye\n\n== lead, y\nIs this a project you trust?\n"
		if got := tm.out.String(); got != want {
			t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
		}
	})
}

// TestStatusRefuses checks the cores that status does not ask, and one that
// ends while it looks.
func TestStatusRefuses(t *testing.T) {
	t.Parallel()
	stopped := func(add func(tm *team)) func(tm *team) {
		return func(tm *team) {
			tm.fake.stop(coreName)
			add(tm)
		}
	}
	compared := testutil.CountCases(t, 7)
	for name, c := range map[string]struct {
		prepare func(tm *team)
		want    []string // want is in the error; nil is a look.
		calls   []string // calls are the calls of a look that fails.
	}{
		"down": {stopped(func(*team) {}), []string{"the team does not run: agent-team start '", sessionID + "'"}, nil},
		"other name": {
			stopped(func(tm *team) { tm.addCore(8, roleServe, "by-hand", tm.configHome()) }), []string{"by-hand"}, nil,
		},
		"name taken": {
			stopped(func(tm *team) { tm.addCore(8, roleServe, coreName, otherConfig) }), []string{otherConfig}, nil,
		},
		"holder only": {
			stopped(func(tm *team) { tm.addCore(8, roleHold, coreName, tm.configHome()) }), []string{"holder"}, nil,
		},
		noRead: {func(tm *team) { tm.unreadable(8) }, []string{"cannot read", "PID 8"}, nil},
		"the core ends": {func(tm *team) {
			tm.fake.answer = func(line string, _ *program) (int, bool) {
				if strings.HasPrefix(line, "hc get") {
					tm.fake.stop(coreName) // The answer to hc get starts an empty core.
					tm.core().Terms = nil
				}
				return 0, false
			}
		}, []string{"the core ended"}, []string{callList, "hc get --json t2"}},
		noProc: {func(tm *team) { tm.host.Proc = filepath.Join(tm.t.TempDir(), "none") }, nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			c.prepare(tm)
			err := tm.status()
			if c.want == nil {
				tm.check(err)
				hasParts(t, outName, tm.out.String(), dev+" ", lead+" ")
				return
			}
			tm.failed(err, c.want...)
			if !slices.Equal(tm.fake.lines(), c.calls) || tm.out.Len() > 0 {
				t.Errorf("calls %q and stdout %q, want %q and none", tm.fake.lines(), &tm.out, c.calls)
			}
		})
	}
}

// TestStatusFails checks an answer of hc that status cannot use, and an end by
// the user.
func TestStatusFails(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 5)
	for name, answer := range map[string]func(string, *program) (int, bool){
		"exit code 5: no list": answers("hc ls", "", "no list\n", 5),
		"exit code 0: {":       answers("hc ls", "{\n", "", 0),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			tm.fake.answer = answer
			tm.failed(tm.status(), "hc ls", name)
		})
	}
	t.Run("a look that fails", func(t *testing.T) {
		t.Parallel()
		defer compared()
		tm := running(t)
		tm.fake.answer = answers("hc get", "", "try\nagain\n", 1)
		tm.check(tm.status())
		hasParts(t, outName, tm.out.String(), dev+"  unknown  try again\n", lead+"       unknown  try again\n")
	})
	for _, last := range []string{"hc ls", "hc read"} {
		t.Run("ctrl+c at "+last, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			tm.term(dev).Status = statusTrust
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			tm.fake.answer = func(line string, _ *program) (int, bool) {
				if strings.HasPrefix(line, last) {
					cancel()
				}
				return 0, false
			}
			err := tm.host.Status(ctx, tm.dir)
			lines := tm.fake.lines()
			if !errors.Is(err, errInterrupted) || !strings.HasPrefix(lines[len(lines)-1], last) || tm.out.Len() > 0 {
				t.Errorf("Status = %v after %q with stdout %q, want errInterrupted", err, lines, &tm.out)
			}
		})
	}
}
