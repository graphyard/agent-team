// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"path/filepath"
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

// takeLock locks the task folder, or the archive when the folder is gone. The
// system frees the lock when the process ends.
func (c *cleanup) takeLock() error {
	dir := c.task
	if dir == nil {
		dir = c.archive
	}
	opened, err := dir.dir.Open(".")
	if err != nil {
		return fmt.Errorf("lock the task: %w", err)
	}
	c.lock = opened
	err = syscall.Flock(int(opened.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return refusalf(ruleSecondRun, "another cleanup of %s runs", c.id)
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

// removeTask removes the worktrees, then the branches, then the files of the
// task folder, and then its folders.
func (c *cleanup) removeTask(p *plan) error {
	for _, t := range p.trees {
		err := c.removeTree(p, t)
		if err != nil {
			return err
		}
	}
	for _, b := range p.branches {
		if b.kept {
			continue
		}
		err := c.removeBranch(b)
		if err != nil {
			return err
		}
	}
	if p.root == nil {
		return nil
	}
	for _, e := range p.notTrees() {
		err := c.inWorktrees(p, func(dir *folder) error { return c.removeFolders(dir, e) })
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

// inWorktrees calls act with the open folder worktrees/.
func (c *cleanup) inWorktrees(p *plan, act func(*folder) error) error {
	return c.inFolder(c.task, p.worktreesDir, act)
}

// removeTree removes the files of a worktree, its .git file, its folders and
// then its entry in the repository. The files do not go through git, because git
// removes ignored files and hidden changes with no word.
func (c *cleanup) removeTree(p *plan, t *tree) error {
	if t.entry != nil {
		err := c.inWorktrees(p, func(dir *folder) error { return c.removeTreeFolder(dir, t) })
		if err != nil {
			return err
		}
	}
	err := c.before(stepForget, t.path)
	if err != nil {
		return err
	}
	// The folder is gone, so git removes only its own entry.
	_, err = c.run(&gitRun{dir: t.repo.dir, args: []string{worktreeWord, "remove", t.path}, ends: true})
	return err
}

// removeTreeFolder removes the files of a worktree, then its .git file, and then
// its folders.
func (c *cleanup) removeTreeFolder(dir *folder, t *tree) error {
	if t.full {
		err := c.removeFiles(dir, t.entry, sameContent)
		if err == nil {
			err = c.removeLink(dir, t)
		}
		if err != nil {
			return err
		}
	}
	return c.removeFolders(dir, t.entry)
}

// sameContent returns an error when the file e has not the content that the
// check saw. Nobody compares a file that a rebuild makes again.
func sameContent(dir *folder, e *entry) error {
	if e.rebuilt {
		return nil
	}
	sum, err := content(dir, e.name, e)
	if err != nil || sum != e.sum {
		return &StoppedError{Path: dir.abs(e.name), Reason: differs}
	}
	return nil
}

// removeLink removes the .git file of a worktree, when the worktree still has
// the commit of the check. After that, nothing names a new commit of a worktree
// on no branch.
func (c *cleanup) removeLink(dir *folder, t *tree) error {
	return c.inFolder(dir, t.entry, func(child *folder) error {
		err := c.before(stepHead, child.abs(dotGit))
		if err != nil {
			return err
		}
		out, err := c.git(t.path, "rev-parse", "HEAD")
		if err != nil {
			return err
		}
		if commit := line(out); commit != t.commit {
			return &StoppedError{Path: t.path, Reason: "it is at commit " + short(commit)}
		}
		return c.removeEntry(child, t.link, nil)
	})
}

// removeBranch removes the branch, when it still has the commit of the check and
// nobody uses it.
func (c *cleanup) removeBranch(b *branch) error {
	ref := branchPrefix + c.branchName()
	err := c.before(stepBranch, filepath.Join(b.repo.common, ref))
	if err != nil {
		return err
	}
	listed, err := c.listTrees(b.repo)
	if err != nil {
		return err
	}
	if path := c.usedIn(listed); path != "" {
		return &StoppedError{Path: c.branchName(), Reason: "it is in use in " + quote(path)}
	}
	target, err := c.symbolic(b.repo)
	if err != nil {
		return err
	}
	if target != "" {
		reason := "it is only a name for " + quote(target) + " in " + quote(b.repo.dir)
		return &StoppedError{Path: c.branchName(), Reason: reason}
	}
	// git removes the ref only when it has this commit.
	_, err = c.run(&gitRun{
		dir: b.repo.dir, args: []string{"update-ref", "--no-deref", "-d", ref, b.commit}, ends: true,
	})
	return err
}
