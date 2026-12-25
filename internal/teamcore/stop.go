// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/session"
)

const (
	// endLimit is the time that a core gets to end. A core with two terminals
	// needed 0.2 seconds on an idle machine.
	endLimit = 10 * time.Second
	// backLimit is the time in which stop looks for a core that comes back. A
	// link of another core starts it again within seconds.
	backLimit = 5 * time.Second
	// endPoll is the time between two looks at the processes.
	endPoll = 100 * time.Millisecond
)

// Errors of stop.
var (
	errOwnTerminal = errors.New("this is a terminal of the team: run stop from a terminal outside the team")
	errWindow      = errors.New("a window of the herdr app is open on the core")
	errStillRuns   = errors.New("the core still runs")
	errRunsAgain   = errors.New("the core started again")
	errNotSure     = errors.New("this system has no /proc, so stop cannot confirm the end of the core")
)

// Stop ends the core of the session folder dir and each member in it, and
// checks that the processes of the core are gone. Then it ends each core that a
// member started with its private name. The session folder and the
// Claude config of the session stay, and Stop prints their paths. A core that
// does not run is no error.
//
// Stop returns an error that matches [session.ErrFolder] for a dir that is no
// session. It ends nothing and returns an error when the name of the core
// belongs to a core with other folders, when the caller is a terminal of the
// core, or when a window of the herdr app is open on it. It also returns an
// error when the core still runs after 10 seconds, or when it comes back. On a
// system with no process folder, Stop cannot look: it returns an error when hc does
// not accept the stop, and else prints a warning. An end of ctx ends the wait. A nil
// ctx never ends.
func (h *Host) Stop(ctx context.Context, dir string) error {
	return h.masked(func(h *Host) error { return h.stopTeam(orBackground(ctx), dir) })
}

// stopTeam is Stop with streams that mask the token.
func (h *Host) stopTeam(ctx context.Context, dir string) error {
	s, err := session.Open(dir)
	if err != nil {
		return err
	}
	s, unlock, err := lock(s)
	if err != nil {
		return err
	}
	defer unlock()
	last, err := readRecord(s)
	if err != nil && !errors.Is(err, errNotStarted) {
		return err
	}
	state, c, err := findCore(h.Proc, last.Core, s.ConfigHome)
	if errors.Is(err, errNoProc) {
		return h.stopBlind(ctx, s, last.Core)
	}
	if err != nil {
		return err
	}
	line, err := h.endTeam(ctx, s, last.Core, state, c)
	if err != nil {
		return err
	}
	private, err := h.endPrivate(ctx, s)
	if err != nil {
		return err
	}
	return h.printStop(s, line+private)
}

// printStop prints lines, which say what ended, and then what stays of s.
func (h *Host) printStop(s *session.Session, lines string) error {
	lines += "kept " + s.Dir + "\n"
	_, err := os.Lstat(claudeConfigDir(s))
	if err == nil {
		lines += "kept " + claudeConfigDir(s) + "\n"
	}
	_, err = io.WriteString(h.Stdout, lines)
	if err != nil {
		return fmt.Errorf("print the result: %w", err)
	}
	return nil
}

// endTeam ends the core c, which findCore gave with state for the core name of
// s, unless it is of another team. It returns the line about it.
func (h *Host) endTeam(ctx context.Context, s *session.Session, name string, state coreState, c core) (string, error) {
	switch {
	case state == coreDown && name == "":
		return "the core of " + s.ID + " was not running\n", nil
	case state == coreDown:
		return name + " was not running\n", nil
	case state == coreNameTaken, state == coreUnreadable:
		return "", c.refusal(state)
	default:
		return "stopped " + c.name + "\n", h.end(ctx, s, c)
	}
}

// inTerminal reports whether this process runs in a terminal of the core name of
// s: one of its parents is a process of a core with the folder of s. A member
// has a HC_SESSION of its own, so the variable decides only when the chain of
// parents cannot be read.
func (h *Host) inTerminal(s *session.Session, name string) bool {
	all, err := cores(h.Proc)
	for pid := os.Getpid(); err == nil && pid > 1; {
		pid, err = parent(h.Proc, pid)
		if slices.ContainsFunc(all, func(c core) bool { return c.pid == pid && sameFolder(c.config, s.ConfigHome) }) {
			return true
		}
	}
	return err != nil && value(h.Environ, varSession) == name
}

// end ends the core c of s. After hc server stop it calls hc no more, because
// each other call starts the core again.
func (h *Host) end(ctx context.Context, s *session.Session, c core) error {
	if h.inTerminal(s, c.name) {
		return errOwnTerminal
	}
	before, err := h.window(c.name)
	if err != nil {
		return err
	}
	if c.serve {
		_, err := h.serverStop(ctx, coreEnv(h.Environ, s, c.name))
		if err != nil {
			return err
		}
	}
	return h.waitEnd(ctx, s, c.name, before)
}

// serverStop runs hc server stop with env. It prints the answer of a stop that
// failed, which does not decide: only the processes tell whether a core ended.
func (h *Host) serverStop(ctx context.Context, env []string) (answer, error) {
	hc, err := h.find(progHC)
	if err != nil {
		return answer{}, err
	}
	a := h.ask(ctx, hc, env, cmdServer, "stop")
	if a.code != 0 {
		sayf(h.Stderr, "hc server stop: exit code %d: %s\n", a.code, a.text())
	}
	return a, nil
}

// endPrivate ends the cores that members of s started with their private names,
// when the core of the team is gone and no member can start one any more. It
// returns one line for each core that ended.
func (h *Host) endPrivate(ctx context.Context, s *session.Session) (string, error) {
	tick := time.NewTicker(endPoll)
	defer tick.Stop()
	limit, asked := time.Now().Add(endLimit), map[int]bool{}
	var lines strings.Builder
	for {
		cores, err := h.privateCores(s)
		if err != nil || len(cores) == 0 {
			return lines.String(), err
		}
		for _, c := range cores {
			if !c.serve || asked[c.pid] {
				continue
			}
			asked[c.pid] = true
			_, err = h.serverStop(ctx, c.ownEnv(h.Environ))
			if err != nil {
				return "", err
			}
			sayf(&lines, "stopped %s (a core that a member started)\n", c.name)
		}
		if !time.Now().Before(limit) {
			return "", fmt.Errorf("%w: %s, which a member started, still runs (PID %d). The team is gone. "+
				"Try again: agent-team stop %s", errStillRuns, cores[0].name, cores[0].pid, herdr.ShellQuote(s.Dir))
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			return "", fmt.Errorf("wait for the end of %s: %w", cores[0].name, errInterrupted)
		}
	}
}

// privateCores returns the running cores with the private name of a member of s.
func (h *Host) privateCores(s *session.Session) ([]core, error) {
	all, err := cores(h.Proc)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(c core) bool {
		return !slices.ContainsFunc(s.Members, func(m session.Member) bool { return m.HCSession == c.name })
	}), nil
}

// ownEnv returns env for hc on the core c, with the XDG folders of its process.
// A folder that the process does not have stays out: an empty value names no
// folder.
func (c core) ownEnv(env []string) []string {
	env = append(withoutCore(env), entry(varSession, c.name))
	if c.config != "" {
		env = append(env, entry(varConfigHome, c.config))
	}
	if c.state != "" {
		env = append(env, entry(varStateHome, c.state))
	}
	return env
}

// window returns the PIDs of herdr that are there before the stop. It returns an error
// when one of them is a window of the herdr app on the core name: an open window
// starts the core again.
func (h *Host) window(name string) (map[int]bool, error) {
	all, err := herdrProcesses(h.Proc)
	if err != nil {
		return nil, err
	}
	pids := make(map[int]bool, len(all))
	for _, p := range all {
		pids[p.PID] = true
		if p.program() == "herdr-app" && value(p.Env, varSession) == name {
			return nil, fmt.Errorf("%w (PID %d): close the window first", errWindow, p.PID)
		}
	}
	return pids, nil
}

// waitEnd waits until no process of a core has the folder of s or the name, and
// then looks for a core that comes back. The PIDs of before are those of the
// core that ends.
func (h *Host) waitEnd(ctx context.Context, s *session.Session, name string, before map[int]bool) error {
	tick := time.NewTicker(endPoll)
	defer tick.Stop()
	limit, gone := time.Now().Add(endLimit), false
	for {
		state, c, err := findCore(h.Proc, name, s.ConfigHome)
		if err != nil {
			return err
		}
		late := !time.Now().Before(limit)
		switch {
		case state == coreDown:
			if gone && late {
				return nil
			}
			if !gone {
				gone, limit = true, time.Now().Add(backLimit)
			}
		case state == coreUnreadable:
			return c.refusal(state)
		case gone || !before[c.pid]:
			return c.runsAgain()
		case late:
			return fmt.Errorf("%w: %s still runs (%v)", errStillRuns, c.name, c)
		default:
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			return fmt.Errorf("wait for the end of %s: %w", name, errInterrupted)
		}
	}
}

// runsAgain returns the error for a core that came back, with the way to end it.
func (c core) runsAgain() error {
	return fmt.Errorf(`%w: %s runs again (%v).
Another herdr core has a link to it, or an app window is open on it.
Remove the link there (hc machine rm <its name>), then end this core:
  %s %s %s hc server stop`, errRunsAgain, c.name, c, entry(varSession, herdr.ShellQuote(c.name)),
		entry(varConfigHome, herdr.ShellQuote(c.config)), entry(varStateHome, herdr.ShellQuote(c.state)))
}

// stopBlind ends the core name on a system that does not show its processes. Only
// hc can say there that the core took the stop. When it does, stopBlind warns that
// nothing looked at the end, and returns no error.
func (h *Host) stopBlind(ctx context.Context, s *session.Session, name string) error {
	if name == "" {
		return errNotStarted
	}
	if value(h.Environ, varSession) == name {
		return errOwnTerminal
	}
	a, err := h.serverStop(ctx, coreEnv(h.Environ, s, name))
	if err != nil {
		return err
	}
	if a.code == 0 {
		sayf(h.Stderr, "warning: %v, and it cannot see a core that a member started\n", errNotSure)
		return h.printStop(s, fmt.Sprintln("stopped", name))
	}
	return fmt.Errorf("%w %s: hc server stop had exit code %d: %s\nit cannot see a core that a member started\nkept %s",
		errNotSure, name, a.code, a.text(), s.Dir)
}
