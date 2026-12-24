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
	s, name, err := started(dir)
	if err != nil {
		return 1, err
	}
	state, c, err := findCore(h.Proc, name, s.ConfigHome)
	switch {
	case errors.Is(err, errNoProc): // Only a look at the processes can tell it.
	case err != nil:
		return 1, err
	case state == coreDown:
		return 1, fmt.Errorf("%w: %s. Run agent-team start", errNoCore, name)
	case state != coreOurs:
		return 1, c.refusal(state)
	default:
	}
	hc, err := h.find(progHC)
	if err != nil {
		return 1, err
	}
	return h.run(orBackground(ctx), &program{
		path: hc, args: args, env: coreEnv(h.Environ, s, name), stdin: h.Stdin, stdout: h.Stdout, stderr: h.Stderr,
	})
}

// PrintEnv prints shell lines that make hc and herdr-app use the core of the
// session folder dir. The core need not run. PrintEnv returns an error when the
// session never started, and one that matches [session.ErrFolder] for a dir that
// is no session.
func (h *Host) PrintEnv(dir string) error {
	h = h.withDefaults()
	s, name, err := started(dir)
	if err != nil {
		return err
	}
	// The output goes to eval, so a name that is no shell name stays out.
	valid := regexp.MustCompile(`^` + prefixHC + `[A-Za-z0-9_]+$`)
	var unset []string
	for _, kv := range h.Environ {
		n, _, _ := strings.Cut(kv, "=")
		if valid.MatchString(n) && n != varSession {
			unset = append(unset, n)
		}
	}
	drop := ""
	if len(unset) > 0 {
		slices.Sort(unset)
		drop = "unset " + strings.Join(slices.Compact(unset), " ") + "\n"
	}
	_, err = fmt.Fprintf(h.Stdout, "%sexport %s\nexport %s\nexport %s\n", drop,
		entry(varSession, herdr.ShellQuote(name)), entry(varConfigHome, herdr.ShellQuote(s.ConfigHome)),
		entry(varStateHome, herdr.ShellQuote(s.StateHome)))
	if err != nil {
		return fmt.Errorf("print the environment: %w", err)
	}
	return nil
}

// started opens the session folder dir and returns the name of the core that
// its last start wrote.
func started(dir string) (*session.Session, string, error) {
	s, err := session.Open(dir)
	if err != nil {
		return nil, "", err
	}
	last, err := readRecord(s)
	if err != nil {
		return nil, "", err
	}
	return s, last.Core, nil
}
