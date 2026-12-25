// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/testutil"
)

// running returns a team that runs, with the calls of the start forgotten.
func running(t *testing.T) *team {
	t.Helper()
	tm := twoMembers(t)
	tm.check(tm.start(StartOptions{}))
	tm.fake.calls = nil
	tm.out.Reset()
	return tm
}

func (tm *team) stop() error { return tm.host.Stop(tm.t.Context(), tm.dir) }

// cores returns the PIDs of the processes that the test sees.
func (tm *team) cores() []string {
	tm.t.Helper()
	entries, err := os.ReadDir(tm.host.Proc)
	tm.check(err)
	pids := make([]string, 0, len(entries))
	for _, e := range entries {
		pids = append(pids, e.Name())
	}
	return pids
}

func TestStopCallsNoHCAfterServerStop(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := running(t)
		tm.set(handedToken)
		tm.check(tm.stop())
		if got := tm.fake.lines(); !slices.Equal(got, []string{callStop}) {
			t.Errorf("calls %q, want only hc server stop", got)
		}
		if got := tm.cores(); len(got) > 0 {
			t.Errorf("processes %v, want none", got)
		}
		env := tm.fake.calls[0].env
		if value(env, varSession) != coreName || value(env, varConfigHome) != tm.configHome() ||
			strings.Contains(strings.Join(env, "\n"), token) {
			t.Errorf("environment of the stop: %q", env)
		}
		want := "stopped " + coreName + "\nkept " + tm.dir + "\nkept " + tm.configDir() + "\n"
		if tm.out.String() != want || !tm.exists(filepath.Join(tm.dir, "manifest.json")) {
			t.Errorf("stdout %q, want %q, and the folder", &tm.out, want)
		}

		// A second stop has nothing to end, and calls no hc.
		tm.out.Reset()
		tm.host.Environ = without(tm.host.Environ, func(n string) bool { return n == varPath })
		begin := time.Now()
		tm.check(tm.stop())
		if took := time.Since(begin); took > 0 || len(tm.fake.lines()) != 1 {
			t.Errorf("the second stop took %v, after the calls %q", took, tm.fake.lines())
		}
		hasParts(t, outName, tm.out.String(), coreName+" was not running\n")
	})
}

// TestStopNeverStarted stops a session that has no record.
func TestStopNeverStarted(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.check(tm.stop())
	if want := "the core of " + sessionID + " was not running\nkept " + tm.dir + "\n"; tm.out.String() != want {
		t.Errorf("stdout %q, want %q", &tm.out, want)
	}
	if len(tm.fake.lines()) > 0 {
		t.Errorf("calls %q", tm.fake.lines())
	}
}

func TestStopOtherCore(t *testing.T) {
	t.Parallel()
	tm := running(t)
	tm.fake.stop(coreName)
	tm.addCore(9, roleServe, coreName, otherConfig)
	tm.failed(tm.stop(), coreName, "9", "/other/config")
	if len(tm.fake.lines()) > 0 || !slices.Equal(tm.cores(), []string{"9"}) {
		t.Errorf("calls %q, processes %v; want no call, and the other core", tm.fake.lines(), tm.cores())
	}
}

// TestCoreFolder checks how the commands compare the folder of a core with the
// one of the session.
func TestCoreFolder(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 4)
	// byHand is a core that a person started through a link to our folder.
	byHand := func(t *testing.T) *team {
		t.Helper()
		tm := twoMembers(t)
		link := filepath.Join(t.TempDir(), "link")
		tm.check(os.Symlink(tm.configHome(), link))
		tm.fake.start("by-hand", []string{"HC_SESSION=by-hand", "XDG_CONFIG_HOME=" + link})
		return tm
	}
	t.Run("a link, start", func(t *testing.T) {
		t.Parallel()
		defer compared()
		tm := byHand(t)
		tm.failed(tm.start(StartOptions{}), "by-hand")
	})
	t.Run("a link, stop", func(t *testing.T) {
		t.Parallel()
		defer compared()
		synctest.Test(t, func(t *testing.T) {
			tm := byHand(t)
			tm.check(tm.stop())
			hasParts(t, outName, tm.out.String(), "stopped by-hand\n")
			if len(tm.cores()) > 0 {
				t.Errorf("processes %v, want none", tm.cores())
			}
		})
	})
	t.Run("our folder is gone", func(t *testing.T) {
		t.Parallel()
		defer compared()
		synctest.Test(t, func(t *testing.T) {
			tm := running(t)
			tm.check(os.RemoveAll(tm.configHome()))
			tm.check(tm.stop())
			if len(tm.cores()) > 0 {
				t.Errorf("processes %v, want none", tm.cores())
			}
		})
	})
	t.Run("another folder is gone", func(t *testing.T) {
		t.Parallel()
		defer compared()
		tm := running(t)
		tm.fake.stop(coreName)
		gone := filepath.Join(t.TempDir(), "gone")
		tm.addCore(9, roleServe, coreName, gone)
		tm.failed(tm.stop(), "another core has the name "+coreName)
		if len(tm.cores()) != 1 || len(tm.fake.lines()) > 0 {
			t.Errorf("processes %v, want the other core", tm.cores())
		}
	})
}

func TestStopRefuses(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 4)
	for name, c := range map[string]struct {
		prepare func(tm *team)
		want    string // want is in the error; "" is a stop.
	}{
		"own terminal": {
			func(tm *team) { tm.set("HC_SESSION=" + coreName) }, "run stop from a terminal outside the team",
		},
		"open window": {
			func(tm *team) { tm.process(8, "herdr-app", "", "HC_SESSION="+coreName) }, "PID 8): close the window first",
		},
		noRead: {func(tm *team) { tm.unreadable(8) }, "cannot read the environment of herdr-core (PID 8)"},
		"another window": {
			func(tm *team) {
				tm.process(8, "herdr-app", "", "HC_SESSION=agent-team-viewer")
				tm.set("HC_SESSION=other")
			}, "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				tm := running(t)
				c.prepare(tm)
				err := tm.stop()
				if c.want == "" {
					tm.check(err)
					return
				}
				tm.failed(err, c.want)
				if len(tm.fake.lines()) > 0 || tm.core().Serve == 0 {
					t.Errorf("calls %q, want none and a core that runs", tm.fake.lines())
				}
			})
		})
	}
}

// TestStopMasksToken checks that an error of hc server stop is printed with no
// token, also when the caller has none.
func TestStopMasksToken(t *testing.T) {
	t.Parallel()
	tm := running(t)
	tm.host.Environ = without(tm.host.Environ, func(n string) bool { return n == varToken })
	tm.host.Proc = filepath.Join(t.TempDir(), "none")
	tm.fake.answer = answers(callStop, "", "no core for "+token+" here\n", 1)
	tm.failed(tm.stop(), "no core for "+tokenMark+" here")
	noToken(t, token, map[string]string{outName: tm.out.String(), errName: tm.err.String()})
	hasParts(t, errName, tm.err.String(), tokenMark)
}

// parent writes the parent of the process pid with the program name prog.
func (tm *team) parent(pid int, prog string, ppid int) {
	tm.t.Helper()
	tm.write(filepath.Join(tm.host.Proc, strconv.Itoa(pid), "stat"),
		fmt.Sprintf("%d (%s) S %d %d 0 34816 0 4194304 100\n", pid, prog, ppid, pid))
}

// TestStopFindsOwnTerminal checks that stop refuses in a terminal of the core,
// which the chain of parents shows. A member has a private HC_SESSION, so the
// variable decides only when the chain cannot be read.
func TestStopFindsOwnTerminal(t *testing.T) {
	t.Parallel()
	const shell, claude, another = 501, 502, 503
	self := os.Getpid()
	below := func(tm *team, prog string, ancestor int) {
		tm.set(varSession + "=" + private(dev))
		tm.parent(self, "agent-team", shell)
		tm.parent(shell, prog, claude)
		tm.parent(claude, progClaude, ancestor)
		tm.parent(ancestor, progCore, 1)
		tm.parent(1, "init", 0)
	}
	compared := testutil.CountCases(t, 6)
	for name, c := range map[string]struct {
		prepare func(tm *team)
		stops   bool
	}{
		"the holder": {func(tm *team) { below(tm, "sh", tm.core().Hold) }, false},
		"the core":   {func(tm *team) { below(tm, "sh", tm.core().Serve) }, false},
		"the holder of another core": {
			func(tm *team) {
				tm.addCore(another, roleHold, "other", otherConfig)
				below(tm, "sh", another)
			}, true,
		},
		"a program name with a parenthesis": {func(tm *team) { below(tm, "a) b (c", tm.core().Hold) }, false},
		"a file of the chain is missing": {
			func(tm *team) {
				tm.set(varSession + "=" + coreName)
				tm.parent(self, "agent-team", shell)
			}, false,
		},
		noProc: {
			func(tm *team) {
				tm.set(varSession + "=" + coreName)
				tm.host.Proc = filepath.Join(tm.t.TempDir(), "none")
			}, false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				tm := running(t)
				c.prepare(tm)
				err := tm.stop()
				if c.stops {
					tm.check(err)
					return
				}
				tm.failed(err, "run stop from a terminal outside the team")
				if len(tm.fake.lines()) > 0 || tm.core().Serve == 0 {
					t.Errorf("calls %q, want none and a core that runs", tm.fake.lines())
				}
			})
		})
	}
}

// privateCase is a stop of a team with cores that members started.
type privateCase struct {
	prepare func(tm *team)
	stops   []string // stops are the names of the cores that hc server stop gets.
	homes   []string // homes are the XDG folders of the last stop.
	stays   int      // stays is the number of cores that run after it.
	fails   []string // fails is in the error; nil is a stop.
}

// privateCases returns the cases of TestStopEndsPrivateCores by their names.
func privateCases() map[string]privateCase {
	plain := func(tm *team, name string) { tm.fake.start(name, []string{varSession + "=" + name}) }
	// The folders of the user, as a member has them when its script sets them.
	folders := []string{varConfigHome + "=/u/config", varStateHome + "=/u/state"}
	return map[string]privateCase{
		"one": {func(tm *team) { plain(tm, private(dev)) }, []string{coreName, private(dev)}, nil, 0, nil},
		"two": {
			func(tm *team) {
				plain(tm, private(dev))
				tm.fake.start(private(lead), append([]string{varSession + "=" + private(lead)}, folders...))
			}, []string{coreName, private(dev), private(lead)}, folders, 0, nil,
		},
		"started during the stop": {
			func(tm *team) {
				tm.fake.answer = func(_ string, p *program) (int, bool) {
					if value(p.env, varSession) == coreName {
						plain(tm, private(dev))
					}
					return 0, false
				}
			}, []string{coreName, private(dev)}, nil, 0, nil,
		},
		"it stays": {
			func(tm *team) {
				plain(tm, private(dev))
				tm.fake.answer = func(_ string, p *program) (int, bool) {
					return 0, value(p.env, varSession) != coreName
				}
			},
			[]string{coreName, private(dev)},
			nil, 1,
			[]string{private(dev), "still runs (PID ", "agent-team stop '", sessionID + "'"},
		},
		"of another session": {
			func(tm *team) { plain(tm, "t-"+dev+"-zz99") }, []string{coreName}, nil, 1, nil,
		},
	}
}

// check compares the calls and the output of a stop that gave err.
func (c *privateCase) check(tm *team, err error) {
	tm.t.Helper()
	if c.fails == nil {
		tm.check(err)
		want := append(make([]string, 0, len(c.stops)+1), "stopped "+c.stops[0])
		for _, name := range c.stops[1:] {
			want = append(want, "stopped "+name+" (a core that a member started)")
		}
		hasParts(tm.t, outName, tm.out.String(), strings.Join(append(want, "kept "+tm.dir), "\n")+"\n")
	} else {
		tm.failed(err, c.fails...)
	}
	stops := make([]string, 0, len(tm.fake.calls))
	var homes []string
	for _, call := range tm.fake.calls {
		if call.line != callStop {
			tm.t.Errorf("call %q", call.line)
		}
		stops = append(stops, value(call.env, varSession))
		homes = slices.DeleteFunc(slices.Clone(call.env), func(kv string) bool {
			return !strings.HasPrefix(kv, varConfigHome+"=") && !strings.HasPrefix(kv, varStateHome+"=")
		})
	}
	if !slices.Equal(stops, c.stops) {
		tm.t.Errorf("stops %q, want %q", stops, c.stops)
	}
	if len(c.stops) > 1 && !slices.Equal(homes, c.homes) {
		tm.t.Errorf("the last stop has the folders %q, want %q", homes, c.homes)
	}
	if len(tm.cores()) != c.stays {
		tm.t.Errorf("processes %v, want %d", tm.cores(), c.stays)
	}
}

// TestStopEndsPrivateCores checks the cores that members started with their
// private names: stop ends each one after the core of the team, with the
// folders of that core.
func TestStopEndsPrivateCores(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 5)
	for name, c := range privateCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				tm := running(t)
				c.prepare(tm)
				c.check(tm, tm.stop())
			})
		})
	}
}

// comeBack makes the fake start the core pid with the environment vars again,
// at the time after its stop.
func (tm *team) comeBack(pid int, after time.Duration, vars []string) {
	tm.fake.answer = func(line string, _ *program) (int, bool) {
		if line != callStop {
			return 0, false
		}
		tm.fake.stop(coreName)
		back := func() { tm.process(pid, progCore, roleServe, vars...) }
		if after == 0 {
			back()
		} else {
			time.AfterFunc(after, back)
		}
		return 0, true
	}
}

// TestStopCoreComesBack checks a core that starts again after the stop, and one
// that does not end.
func TestStopCoreComesBack(t *testing.T) {
	t.Parallel()
	const pid = 4242
	compared := testutil.CountCases(t, 5)
	for name, c := range map[string]struct {
		after time.Duration // after is the time from the stop to the new core.
		vars  func(tm *team) []string
		want  []string // want is in the error; nil is a stop.
	}{
		"our folder": {
			3 * time.Second, func(tm *team) []string {
				return []string{"HC_SESSION=" + coreName, "XDG_CONFIG_HOME=" + tm.configHome(), "XDG_STATE_HOME=/s"}
			}, []string{coreName + " runs again (PID 4242, config ", "hc machine rm"},
		},
		"another folder": {
			3 * time.Second, func(*team) []string {
				return []string{"HC_SESSION=" + coreName, "XDG_CONFIG_HOME=/o/con fig", "XDG_STATE_HOME=/o/state"}
			}, []string{
				coreName + " runs again (PID 4242, config /o/con fig)",
				"HC_SESSION='" + coreName + "' XDG_CONFIG_HOME='/o/con fig' XDG_STATE_HOME='/o/state' hc server stop",
			},
		},
		"at once": {
			0, func(tm *team) []string {
				return []string{"HC_SESSION=" + coreName, "XDG_CONFIG_HOME=" + tm.configHome()}
			}, []string{coreName + " runs again (PID 4242"},
		},
		"too late to see": {
			6 * time.Second, func(tm *team) []string {
				return []string{"HC_SESSION=" + coreName, "XDG_CONFIG_HOME=" + tm.configHome()}
			}, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			synctest.Test(t, func(t *testing.T) {
				tm := running(t)
				tm.comeBack(pid, c.after, c.vars(tm))
				err := tm.stop()
				if c.want == nil {
					tm.check(err)
					time.Sleep(c.after) // the new core comes before the test ends
				} else {
					tm.failed(err, c.want...)
				}
				if !tm.exists(filepath.Join(tm.dir, "manifest.json")) {
					t.Error("the session folder is gone")
				}
			})
		})
	}
	t.Run("it does not end", func(t *testing.T) {
		t.Parallel()
		defer compared()
		synctest.Test(t, func(t *testing.T) {
			tm := running(t)
			tm.fake.answer = answers(callStop, "", "no answer\n", 1)
			begin := time.Now()
			pid := strconv.Itoa(tm.core().Serve)
			tm.failed(tm.stop(), coreName+" still runs (PID "+pid, tm.configHome())
			if took := time.Since(begin); took < 10*time.Second || took > 11*time.Second {
				t.Errorf("took %v, want 10 seconds", took)
			}
			hasParts(t, errName, tm.err.String(), "no answer")
		})
	})
}

// TestStopHolderOnly checks that stop waits for a holder with no core, calls no
// hc for it, and then fails.
func TestStopHolderOnly(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := running(t)
		tm.fake.end(tm.core().Serve)
		tm.failed(tm.stop(), "still runs (PID "+strconv.Itoa(tm.core().Hold))
		if len(tm.fake.lines()) > 0 {
			t.Errorf("calls %q", tm.fake.lines())
		}
	})
}

// TestStopInterrupted ends the context while stop waits for a core that does not
// end.
func TestStopInterrupted(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := running(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		tm.fake.answer = func(line string, _ *program) (int, bool) {
			cancel()
			return 0, line == callStop
		}
		tm.failed(tm.host.Stop(ctx, tm.dir), "wait for the end of "+coreName+": interrupted")
	})
}

// noDisk is a stream that takes nothing.
type noDisk struct{}

func (noDisk) Write([]byte) (int, error) { return 0, errNoDisk }

var errNoDisk = errors.New("no space")

// TestOutputFails checks that a command fails when it cannot print its result.
func TestOutputFails(t *testing.T) {
	t.Parallel()
	for name, command := range map[string]func(tm *team) error{
		"a start":   func(tm *team) error { return tm.start(StartOptions{}) },
		"stop":      func(tm *team) error { return tm.stop() },
		"print-env": func(tm *team) error { return tm.host.PrintEnv(tm.dir) },
		"a status":  func(tm *team) error { return tm.status() },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				tm := running(t)
				if name == "a start" {
					tm.check(tm.stop())
				}
				tm.host.Stdout = noDisk{}
				tm.failed(command(tm), errNoDisk.Error())
			})
		})
	}
}

// TestNoHC checks stop and hc on a core that runs, when hc is not on the PATH.
func TestNoHC(t *testing.T) {
	t.Parallel()
	const want = "hc is not on the PATH"
	tm := running(t)
	tm.check(os.Remove(filepath.Join(value(tm.host.Environ, varPath), progHC)))
	tm.failed(tm.stop(), want)
	_, err := tm.host.HC(t.Context(), tm.dir, []string{"ls"})
	tm.failed(err, want)
	if tm.core().Serve == 0 || len(tm.fake.lines()) > 0 {
		t.Errorf("calls %q, want none and a core that runs", tm.fake.lines())
	}
	tm.host.Proc = filepath.Join(t.TempDir(), "none")
	tm.failed(tm.stop(), want)
}

// TestBadProcFolder checks that no command goes on when it cannot read the
// process folder: it is there, so it is no system without one.
func TestBadProcFolder(t *testing.T) {
	t.Parallel()
	tm := running(t)
	tm.host.Proc = filepath.Join(tm.dir, "manifest.json")
	const want = "read the processes"
	tm.failed(tm.stop(), want)
	tm.failed(tm.start(StartOptions{}), want)
	_, err := tm.host.HC(t.Context(), tm.dir, []string{"ls"})
	tm.failed(err, want)
	if len(tm.fake.lines()) > 0 {
		t.Errorf("calls %q, want none", tm.fake.lines())
	}
}

// TestRelativePath checks that a relative folder of the PATH finds no program:
// it would name another one in each working folder.
func TestRelativePath(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	wd, err := os.Getwd()
	tm.check(err)
	bin, err := filepath.Rel(wd, value(tm.host.Environ, varPath))
	tm.check(err)
	tm.host.Environ = without(tm.host.Environ, func(n string) bool { return n == varPath })
	tm.set(varPath + "=" + bin)
	tm.refused(tm.start(StartOptions{}), "hc is not on the PATH")
}

// TestConfigFolderFails checks a file in the place of the folder claude.
func TestConfigFolderFails(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	tm.write(filepath.Dir(tm.configDir()), "")
	tm.failed(tm.start(StartOptions{}), "make the Claude config")
	if tm.exists(filepath.Join(tm.dir, recordFile)) || len(tm.fake.lines()) > 0 {
		t.Errorf("calls %q, want no record and no call", tm.fake.lines())
	}
}

// TestStopBadRecord checks a record that stop cannot read: it ends nothing.
func TestStopBadRecord(t *testing.T) {
	t.Parallel()
	tm := running(t)
	file := filepath.Join(tm.dir, recordFile)
	tm.check(os.Remove(file))
	tm.check(os.Mkdir(file, 0o750))
	tm.failed(tm.stop(), "run.json")
	if tm.core().Serve == 0 || len(tm.fake.lines()) > 0 {
		t.Errorf("calls %q, want none and a core that runs", tm.fake.lines())
	}
}

// TestInterruptProgram checks that the end of the context sends an interrupt,
// so that hc can end by itself.
func TestInterruptProgram(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	file := testutil.Testdata(t, "programs", "wait-for-interrupt")
	code, err := runProgram(ctx, &program{path: file, stdout: cancelWriter(cancel)})
	if code != 5 || err != nil {
		t.Errorf("runProgram = %d, %v; want the exit code 5 of the trap", code, err)
	}
}

// cancelWriter is a stream that ends a context at the first output.
type cancelWriter context.CancelFunc

func (w cancelWriter) Write(p []byte) (int, error) {
	w()
	return len(p), nil
}

// TestStartAfterStop checks that the folder of a stopped session starts again, with
// each member.
func TestStartAfterStop(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		tm := running(t)
		tm.check(tm.stop())
		tm.out.Reset()
		tm.check(tm.start(StartOptions{}))
		hasParts(t, "stdout", tm.out.String(), "core "+coreName, "ready lead\n", "ready developer\n")
		if tm.core().Serve == 0 {
			t.Error("no core runs")
		}
	})
}

// TestStopOnNoProc checks a system with no process folder: an hc that accepts the
// stop, one that does not, and the refusals.
func TestStopOnNoProc(t *testing.T) {
	t.Parallel()
	tm := running(t)
	tm.host.Proc = filepath.Join(t.TempDir(), "none")
	tm.check(tm.stop())
	if want := "stopped " + coreName + "\nkept " + tm.dir + "\nkept " + tm.configDir() + "\n"; tm.out.String() != want {
		t.Errorf("stdout %q, want %q", &tm.out, want)
	}
	const warning = "warning: this system has no /proc, so stop cannot confirm the end of the core, " +
		"and it cannot see a core that a member started\n"
	if tm.err.String() != warning {
		t.Errorf("stderr %q, want %q", &tm.err, warning)
	}
	tm.out.Reset()
	tm.err.Reset()
	accepts := tm.fake.answer
	tm.fake.answer = answers(callStop, "", "no answer\n", 1)
	tm.failed(tm.stop(), "this system has no /proc, so stop cannot confirm the end of the core "+coreName+
		": hc server stop had exit code 1: no answer", "kept "+tm.dir)
	if want := "hc server stop: exit code 1: no answer\n"; tm.out.Len() > 0 || tm.err.String() != want {
		t.Errorf("stdout %q, stderr %q, want only %q", &tm.out, &tm.err, want)
	}
	tm.fake.answer = accepts
	if !slices.Equal(tm.fake.lines(), []string{callStop, callStop}) {
		t.Errorf("calls %q, want hc server stop", tm.fake.lines())
	}
	_, err := tm.host.HC(t.Context(), tm.dir, []string{"version"})
	tm.check(err)
	calls := len(tm.fake.lines())
	tm.set("HC_SESSION=" + coreName)
	tm.failed(tm.stop(), "run stop from a terminal outside the team")
	tm.check(os.Remove(filepath.Join(tm.dir, recordFile)))
	tm.failed(tm.stop(), "the team did not start")
	if len(tm.fake.lines()) != calls {
		t.Errorf("calls %q, want no new one", tm.fake.lines())
	}
}

// TestHCPassesThrough runs a real program under the name hc.
func TestHCPassesThrough(t *testing.T) {
	t.Parallel()
	tm := running(t)
	tm.set(varPath+"="+testutil.Testdata(t, "programs"), "HC_SOCKET=/s")
	tm.host.run = nil
	tm.host.Stdin = strings.NewReader("the input\n")
	code, err := tm.host.HC(t.Context(), tm.dir, []string{"send", lead, "two words", "--force"})
	if err != nil || code != 7 {
		t.Errorf("HC = %d, %v; want 7", code, err)
	}
	if want := "arg <send>\narg <lead>\narg <two words>\narg <--force>\nthe input\n"; tm.out.String() != want {
		t.Errorf("stdout %q, want %q", &tm.out, want)
	}
	if want := coreName + " " + tm.configHome() + "\n"; tm.err.String() != want {
		t.Errorf("stderr %q, want %q", &tm.err, want)
	}
}

func TestHCStartsNoCore(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 5)
	for name, c := range map[string]struct {
		prepare func(tm *team)
		want    string
	}{
		"stopped": {func(tm *team) { tm.fake.stop(coreName) }, "the team does not run: agent-team start '"},
		"never started": {
			func(tm *team) { tm.check(os.Remove(filepath.Join(tm.dir, recordFile))) },
			"the team did not start: run agent-team start",
		},
		"a record with no schema": {
			func(tm *team) { tm.write(filepath.Join(tm.dir, recordFile), `{"core":"c"}`) }, recordFile,
		},
		"a record with no core": {
			func(tm *team) { tm.write(filepath.Join(tm.dir, recordFile), `{"schema":1}`) }, recordFile,
		},
		"another core": {func(tm *team) {
			tm.fake.stop(coreName)
			tm.addCore(9, roleServe, coreName, otherConfig)
		}, "/other"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := running(t)
			c.prepare(tm)
			before := tm.cores()
			_, err := tm.host.HC(t.Context(), tm.dir, []string{"ls"})
			tm.failed(err, c.want)
			if len(tm.fake.lines()) > 0 || !slices.Equal(tm.cores(), before) {
				t.Errorf("calls %q, processes %v, want none and %v", tm.fake.lines(), tm.cores(), before)
			}
		})
	}
}

// handedToken is a variable of a shell in the core of a team that start made: it
// has the token of the members too.
const handedToken = session.MemberEnvVar + "=export X='" + token + "'"

// TestPrintEnv evaluates the output in sh. A shell that uses it, such as one of
// the herdr app, does not get the token of the caller.
func TestPrintEnv(t *testing.T) {
	t.Parallel()
	tm := twoMembers(t)
	// A session below a folder whose name a shell would split and quote.
	odd := filepath.Join(t.TempDir(), "it's a $HOME folder")
	tm.check(os.Rename(tm.root, odd))
	tm.dir = strings.Replace(tm.dir, tm.root, odd, 1)
	tm.manifest("session_dir", tm.dir)
	tm.failed(tm.host.PrintEnv(tm.dir), "the team did not start")
	tm.write(filepath.Join(tm.dir, recordFile), `{"schema":1,"core":"`+coreName+`"}`)
	tm.out.Reset()
	caller := []string{
		"HC_SOCKET=/s", "HC_SCOPE=x", "HC_BAD;touch /tmp/x=1", "HC_SESSION=old", varToken + "=" + token, handedToken,
		"KEPT=1",
	}
	tm.set(caller...)
	tm.check(tm.host.PrintEnv(tm.dir))
	const unset = "unset AGENT_TEAM_MEMBER_ENV CLAUDE_CODE_OAUTH_TOKEN HC_SCOPE HC_SOCKET\n"
	if !strings.HasPrefix(tm.out.String(), unset+"export HC_SESSION=") {
		t.Errorf("output:\n%s", &tm.out)
	}
	script := tm.out.String() + `printf '%s\n' "$HC_SESSION" "$XDG_CONFIG_HOME" "$XDG_STATE_HOME" ` +
		`"${HC_SOCKET-none}${HC_SCOPE-none}${CLAUDE_CODE_OAUTH_TOKEN-none}${AGENT_TEAM_MEMBER_ENV-none}$KEPT"`
	cmd := exec.CommandContext(t.Context(), "sh", "-c", script) //nolint:gosec // G204: the output under test
	cmd.Env = caller
	got, err := cmd.Output()
	want := coreName + "\n" + tm.configHome() + "\n" + filepath.Join(tm.dir, "herdr", "state") + "\nnonenonenonenone1\n"
	if err != nil || string(got) != want {
		t.Errorf("sh read %q, %v; want %q", got, err, want)
	}
	if len(tm.fake.lines()) > 0 {
		t.Errorf("calls %q", tm.fake.lines())
	}
	plain := twoMembers(t)
	plain.host.Environ = without(plain.host.Environ, func(n string) bool { return n == varToken })
	plain.write(filepath.Join(plain.dir, "run.json"), `{"schema":1,"core":"c"}`)
	plain.check(plain.host.PrintEnv(plain.dir))
	if strings.Contains(plain.out.String(), "unset") {
		t.Errorf("no variable of herdr and no token, but the output is\n%s", &plain.out)
	}
}

// TestProcessesOfOthers checks that a process that is not ours stays out.
func TestProcessesOfOthers(t *testing.T) {
	t.Parallel()
	proc := t.TempDir()
	writeProcess(proc, 7, []string{"b"}, nil)
	// The environment of 41 and 42 cannot be read, and they are not ours: 41 is
	// of another user, and 42 ended before the read of its status.
	for _, dir := range []string{"41", "42"} {
		err := os.MkdirAll(filepath.Join(proc, dir, "environ", "x"), 0o750)
		if err == nil {
			err = os.WriteFile(filepath.Join(proc, dir, "cmdline"), []byte("c\x00"), filePerm)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	status := fmt.Sprintf("Name:\tc\nUid:\t%d\t0\t0\t0\n", os.Getuid()+1)
	err := os.WriteFile(filepath.Join(proc, "41", "status"), []byte(status), filePerm)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Processes(proc)
	if err != nil || len(got) != 1 || got[0].PID != 7 {
		t.Errorf("Processes = %+v, %v; want only 7", got, err)
	}
}

// TestProcesses reads a proc folder.
func TestProcesses(t *testing.T) {
	t.Parallel()
	proc := t.TempDir()
	writeProcess(proc, 12, []string{"/bin/a", "x y"}, []string{"K=v", "L=1=2"})
	writeProcess(proc, 7, []string{"b"}, nil)
	for _, dir := range []string{"self", "40"} { // no number, and a process that ended
		err := os.Mkdir(filepath.Join(proc, dir), 0o750)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := Processes(proc)
	if err != nil || len(got) != 2 || got[0].PID != 7 || got[1].PID != 12 {
		t.Fatalf("Processes = %+v, %v; want 7 and 12", got, err)
	}
	if !slices.Equal(got[1].Args, []string{"/bin/a", "x y"}) || !slices.Equal(got[1].Env, []string{"K=v", "L=1=2"}) {
		t.Errorf("process %+v", got[1])
	}
	_, err = Processes(filepath.Join(proc, "none"))
	if !errors.Is(err, errNoProc) {
		t.Errorf("missing folder: %v, want errNoProc", err)
	}
	_, err = Processes(filepath.Join(proc, "12", "cmdline"))
	if err == nil || errors.Is(err, errNoProc) {
		t.Errorf("a file as the folder: %v, want another error", err)
	}
}

// TestZeroHost checks that a zero Host fails with an error.
func TestZeroHost(t *testing.T) {
	t.Parallel()
	var h Host
	_, err := h.HC(context.Background(), "", nil)
	for name, err := range map[string]error{
		"Start": h.Start(context.Background(), "", StartOptions{}), "Stop": h.Stop(context.Background(), ""),
		"HC": err, "PrintEnv": h.PrintEnv(""),
	} {
		if err == nil {
			t.Errorf("%s of a zero Host: no error", name)
		}
	}
	var out bytes.Buffer
	file := testutil.Testdata(t, "programs", "kill-itself")
	code, err := runProgram(context.Background(), &program{path: file, stdout: &out})
	if code == 0 || err == nil {
		t.Errorf("a program that a signal ended: %d, %v; want an error", code, err)
	}
}
