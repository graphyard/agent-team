// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/project"
)

var (
	errSubfolder = errors.New("this is a subfolder of the repository")
	errNoRepo    = errors.New("init needs the root of a git repository, and git says")
	errNoLockYet = errors.New("project.yaml is there and the lock file is not: " +
		"correct the error, then run agent-team init again")
)

// cmdInit makes the project file in the root of a git repository, and the lock file
// when there is none. A second run goes on where the first one stopped.
func cmdInit(c *call) error {
	dir, err := c.env.startDir()
	if err != nil {
		return err
	}
	err = checkRepoRoot(c.ctx, dir)
	if err != nil {
		return err
	}
	err = project.Create(dir)
	if err != nil {
		return err
	}
	p, err := project.Find(dir)
	if err != nil {
		return err
	}
	_, err = project.ReadLock(p)
	if errors.Is(err, project.ErrNoLock) {
		err = c.lock()
		if err != nil {
			err = fmt.Errorf("%w\n%w", err, errNoLockYet)
		}
	}
	if err != nil {
		return err
	}
	c.next(nameBuild)
	return nil
}

// checkRepoRoot returns an error when dir is not the root of the work tree of a git
// repository.
func checkRepoRoot(ctx context.Context, dir string) error {
	out, err := gitcache.Command(ctx, dir, "rev-parse", "--show-toplevel", "--show-prefix").Output()
	if err != nil {
		text := err.Error()
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			// git can say more than one line.
			text = strings.Join(strings.Fields(string(exit.Stderr)), " ")
		}
		return fmt.Errorf("%w: %s. Go to your repository, or run git init first",
			errNoRepo, strings.TrimSuffix(text, "."))
	}
	lines := strings.TrimSuffix(string(out), "\n")
	i := strings.LastIndex(lines, "\n")
	if lines[i+1:] != "" {
		return fmt.Errorf("%w %s: run agent-team init there", errSubfolder, lines[:max(i, 0)])
	}
	return nil
}
