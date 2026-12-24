// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/session"
)

// HC runs hc with args on the core of the session folder dir, with the streams
// of h, and returns its exit code. It returns an error, and starts nothing,
// when the core does not run: hc would start an empty one. The error matches
// [session.ErrFolder] for a dir that is no session. An end of ctx interrupts
// hc. A nil ctx never ends.
func (h *Host) HC(ctx context.Context, dir string, args []string) (int, error) {
	h = h.withDefaults()
	c, _, err := h.connect(dir)
	if err != nil {
		return 1, err
	}
	return h.run(orBackground(ctx), &program{
		path: c.hc, args: args, env: c.env, stdin: h.Stdin, stdout: h.Stdout, stderr: h.Stderr,
	})
}

// connect returns the connection to the core of the session folder dir, and the
// record of its start. It returns an error unless that core runs.
func (h *Host) connect(dir string) (*connection, record, error) {
	s, last, err := started(dir)
	if err != nil {
		return nil, record{}, err
	}
	pid, err := h.runningCore(s, last.Core)
	if err != nil {
		return nil, record{}, err
	}
	hc, err := h.find(progHC)
	if err != nil {
		return nil, record{}, err
	}
	return &connection{h, s, last.Core, hc, coreEnv(h.Environ, s, last.Core), pid}, last, nil
}

// runningCore returns the PID of the core name of s. It returns an error unless
// that core runs, because each call of hc would start an empty one. Without a
// process folder nobody knows, and the PID is 0.
func (h *Host) runningCore(s *session.Session, name string) (int, error) {
	state, c, err := findCore(h.Proc, name, s.ConfigHome)
	switch {
	case errors.Is(err, errNoProc):
		return 0, nil
	case err != nil:
		return 0, err
	case state == coreDown:
		return 0, fmt.Errorf("%w: agent-team start %s", errNoCore, herdr.ShellQuote(s.Dir))
	case state != coreOurs:
		return 0, c.refusal(state)
	default:
		return c.pid, nil
	}
}

// PrintEnv prints shell lines that make hc and herdr-app use the core of the
// session folder dir. They also take the token of the caller away: no shell of
// the app needs it. The core need not run. PrintEnv returns an error when the
// session never started, and one that matches [session.ErrFolder] for a dir that
// is no session.
func (h *Host) PrintEnv(dir string) error {
	h = h.withDefaults()
	s, last, err := started(dir)
	if err != nil {
		return err
	}
	// The output goes to eval, so a name that is no shell name stays out.
	valid := regexp.MustCompile(`^` + prefixHC + `[A-Za-z0-9_]+$`)
	var unset []string
	for _, kv := range h.Environ {
		n, _, _ := strings.Cut(kv, "=")
		if n == varToken || (valid.MatchString(n) && n != varSession) {
			unset = append(unset, n)
		}
	}
	drop := ""
	if len(unset) > 0 {
		slices.Sort(unset)
		drop = "unset " + strings.Join(slices.Compact(unset), " ") + "\n"
	}
	_, err = fmt.Fprintf(h.Stdout, "%sexport %s\nexport %s\nexport %s\n", drop,
		entry(varSession, herdr.ShellQuote(last.Core)), entry(varConfigHome, herdr.ShellQuote(s.ConfigHome)),
		entry(varStateHome, herdr.ShellQuote(s.StateHome)))
	if err != nil {
		return fmt.Errorf("print the environment: %w", err)
	}
	return nil
}

// started opens the session folder dir and returns the record of its last start.
func started(dir string) (*session.Session, record, error) {
	s, err := session.Open(dir)
	if err != nil {
		return nil, record{}, err
	}
	last, err := readRecord(s)
	if err != nil {
		return nil, record{}, err
	}
	return s, last, nil
}
