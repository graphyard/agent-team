// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"syscall"
)

// apply does the cleanup when a new check gives the same plan as before.
func (c *cleanup) apply(text string) error {
	err := c.takeLock()
	if err != nil {
		return err
	}
	p, err := c.check()
	if err != nil {
		return err
	}
	if c.text(p) != text {
		return &StoppedError{Path: c.path, Reason: "the plan is not the one that this run printed"}
	}
	record, err := c.save(p)
	if err != nil {
		return err
	}
	err = c.removeTask(p)
	if err != nil {
		return err
	}
	err = c.writeResult(record)
	if err != nil {
		return err
	}
	return c.print("cleanup done: the archive is " + quote(c.archivePath) + "\n")
}

// takeLock locks the task folder. The system frees the lock when the process
// ends.
func (c *cleanup) takeLock() error {
	opened, err := c.task.dir.Open(".")
	if err != nil {
		return fmt.Errorf("lock the task: %w", err)
	}
	c.lock = opened
	err = syscall.Flock(int(opened.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return refusal(ruleSecondRun, "another cleanup of %s runs", c.id)
	}
	if err != nil {
		return fmt.Errorf("lock the task: %w", err)
	}
	return nil
}

// save copies the files to the archive, writes the record of this run and puts
// all of it on the disk. It returns the name of the record.
func (c *cleanup) save(p *plan) (string, error) {
	err := c.makeArchive()
	if err != nil {
		return "", err
	}
	err = c.dropPart()
	if err != nil {
		return "", err
	}
	err = c.copyFiles(p.root)
	if err != nil {
		return "", err
	}
	record, err := c.writeRecord(p)
	if err != nil {
		return "", err
	}
	return record, c.syncFolders(p.root)
}

// removeTask removes the empty folders of worktrees/, then the files of the task
// folder, and then its folders.
func (c *cleanup) removeTask(p *plan) error {
	if p.worktreesDir != nil {
		err := c.inFolder(c.task, p.worktreesDir, func(dir *folder) error {
			for _, e := range p.worktrees {
				err := c.removeFolders(dir, e)
				if err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	err := c.removeFiles(c.work, p.root, c.hasCopy)
	if err != nil {
		return err
	}
	return c.removeFolders(c.work, p.root)
}
