// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/session"
)

// Errors of the look for the running team.
var (
	errNoTeam    = errors.New("no team")
	errManyTeams = errors.New("more than one team")
	errNoLook    = errors.New("cannot look for the team on this system: name the session")
)

// RunningTeam returns the session folder of the one team that runs in the project with
// the root folder root. It knows a team by the folders in the environment of its
// core or of the holder of its terminals, not by a name. It returns an error
// when no team of the project runs, when more than one runs, and when a core
// cannot be read, because that one can be a second team. The error lists the
// folders of the teams. The folder can be gone or not valid: the command that
// uses it says so.
func (h *Host) RunningTeam(root string) (string, error) {
	h = h.withDefaults()
	all, err := cores(h.Proc)
	if errors.Is(err, errNoProc) {
		return "", errNoLook
	}
	if err != nil {
		return "", err
	}
	sessions := sessionsOf(root)
	var here, others runningTeams
	for _, c := range all {
		if c.unreadable {
			return "", c.refusal(coreUnreadable)
		}
		dir := session.DirOf(c.config)
		parent := filepath.Dir(dir)
		switch {
		case dir == "":
		case sameFolder(parent, sessions):
			here = here.with(filepath.Join(sessions, filepath.Base(dir)), c.name)
		case filepath.Base(parent) == project.SessionsDir && filepath.Base(filepath.Dir(parent)) == project.DirName:
			others = others.with(dir, c.name)
		default:
		}
	}
	switch {
	case len(here) == 1:
		return here[0].dir, nil
	case len(here) > 1:
		return "", fmt.Errorf("%w of %s runs: name the session%v", errManyTeams, root, here)
	case len(others) > 0:
		return "", fmt.Errorf("%w of %s runs\nother projects:%v", errNoTeam, root, others)
	default:
		return "", fmt.Errorf("%w of %s runs", errNoTeam, root)
	}
}

// sessionsOf returns the folder of the sessions of the project with the root folder
// root.
func sessionsOf(root string) string {
	return filepath.Join(root, project.DirName, project.SessionsDir)
}

// Sessions returns a text for a person with the sessions of the project with the
// root folder root: one line for each, the newest build last, with its folder as a
// shell word, and a mark when its core or the holder of its terminals runs. The folders that
// [session.Open] refuses stand before them: one line with the count of the ones of
// an older agent-team, and one line for each other folder. With no session, the text names the
// command that makes one. It returns an error when it cannot read the folder of
// the sessions. A core that cannot be read, or a system with no processes to read,
// only takes the mark away: the text starts and ends nothing.
func (h *Host) Sessions(root string) (string, error) {
	h = h.withDefaults()
	all, refused, err := session.List(sessionsOf(root))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	others := slices.DeleteFunc(slices.Clone(refused), func(r error) bool { return errors.Is(r, session.ErrOlder) })
	switch older := len(refused) - len(others); older {
	case 0:
	case 1:
		sayf(&b, "1 session of an older agent-team needs a new build\n")
	default:
		sayf(&b, "%d sessions of an older agent-team need a new build\n", older)
	}
	if len(others) > 0 {
		sayf(&b, "start refuses these folders:\n")
	}
	for _, r := range others {
		sayf(&b, "%v\n", r)
	}
	if len(all) == 0 {
		sayf(&b, "no session of %s to start. Make one: agent-team build", root)
		return b.String(), nil
	}
	running, _ := cores(h.Proc) //nolint:errcheck // The doc comment has the reason.
	sayf(&b, "sessions of %s, the newest last:", root)
	for _, s := range all {
		built, runs := "build time not known", ""
		if !s.Built.IsZero() {
			built = "built " + s.Built.Format(time.DateTime+" MST")
		}
		if slices.ContainsFunc(running, func(c core) bool { return sameFolder(c.config, s.ConfigHome) }) {
			runs = ", runs"
		}
		sayf(&b, "\n%s (team %s, %s%s)", herdr.ShellQuote(filepath.Join(sessionsOf(root), s.ID)), s.Team, built, runs)
	}
	return b.String(), nil
}

// runningTeam is the session folder of a core that runs, and the core name.
type runningTeam struct{ dir, core string }

// runningTeams holds each session folder one time.
type runningTeams []runningTeam

// String returns one line for each team, with a line end before it. A folder
// that is no session has no name of a team.
func (r runningTeams) String() string {
	var b strings.Builder
	for _, t := range r {
		team := ""
		s, err := session.Open(t.dir)
		if err == nil {
			team = "team " + s.Team + ", "
		}
		sayf(&b, "\n%s (%score %s)", t.dir, team, t.core)
	}
	return b.String()
}

// with returns r with the folder dir, unless another process of its core is
// there.
func (r runningTeams) with(dir, name string) runningTeams {
	if slices.ContainsFunc(r, func(t runningTeam) bool { return t.dir == dir }) {
		return r
	}
	return append(r, runningTeam{dir, name})
}
