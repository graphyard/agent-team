// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"syscall"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/taskfile"
)

// changeFolder is the right to remove entries of a folder: W_OK and X_OK of
// access(2).
const changeFolder = 2 | 1

var (
	taskID    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-[a-z0-9-]+$`)
	briefName = regexp.MustCompile(`^brief-.*\.md$`)
)

// open looks up the project and the work root, and opens the task folder. It
// refuses a path that is no task folder of the project.
func (c *cleanup) open() error {
	from, err := filepath.EvalSymlinks(c.opts.From)
	if err != nil {
		return fmt.Errorf("find the working folder: %w", err)
	}
	typed := filepath.Clean(c.opts.Dir)
	if !filepath.IsAbs(typed) {
		typed = filepath.Join(c.opts.From, typed)
	}
	c.id = filepath.Base(typed)
	target, err := filepath.EvalSymlinks(typed)
	if err == nil && taskID.MatchString(c.id) && library.Within(target, from) {
		// The project is looked up from the working folder, so no other check
		// makes sense from here.
		const text = "the working folder %s goes away: run cd to the main checkout of the project first"
		return refusal(ruleShell, text, from)
	}
	c.project, err = project.Find(c.opts.From)
	if err != nil {
		return err
	}
	var p plan
	root, found := c.workRoot(filepath.Dir(typed))
	if !found {
		want := filepath.Join(resolve.WorkRoot(c.opts.DataDir, c.project.Root, ""), "<team>", "<task id>")
		p.refusef(ruleWorkRoot, "%s is not in a work root of this project: want %s", typed, want)
	}
	if !taskID.MatchString(c.id) {
		p.refusef(ruleTaskID, "%s is not a task ID", c.id)
	}
	err = p.refused()
	if err != nil {
		return err
	}
	c.path = filepath.Join(root, c.id)
	c.archivePath = filepath.Join(root, archiveName, c.id)
	c.work, err = openFolder(root)
	if errors.Is(err, fs.ErrNotExist) {
		return c.noFolder()
	}
	if err != nil {
		return err
	}
	return c.openTask()
}

// workRoot returns the folder parent with its links resolved, and whether it is
// the work root of a team of the project. A work root that is not there is
// returned as typed.
func (c *cleanup) workRoot(parent string) (string, bool) {
	want := resolve.WorkRoot(c.opts.DataDir, c.project.Root, filepath.Base(parent))
	root, err := filepath.EvalSymlinks(parent)
	if errors.Is(err, fs.ErrNotExist) {
		return parent, parent == want
	}
	if err != nil {
		return "", false
	}
	want, err = filepath.EvalSymlinks(want)
	return root, err == nil && root == want
}

// openTask opens the task folder through the handle of the work root. A folder
// that is not there is no error: c.task stays nil.
func (c *cleanup) openTask() error {
	// A disk that ignores case finds a folder with another name.
	var names *library.Set
	err := names.WithReadDir(c.hooks.ReadDir).Exact(c.work.path, c.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the work root: %w", err)
	}
	info, err := c.work.dir.Lstat(c.id)
	if err != nil {
		return fmt.Errorf("read %s: %w", quote(c.path), cause(err))
	}
	if !info.IsDir() {
		var p plan
		refuseKind(&p, c.work, c.id, info.Mode())
		return p.refused()
	}
	err = c.before(stepOpen, c.path)
	if err != nil {
		return err
	}
	c.info = info
	c.task, err = c.work.open(c.id, info)
	return err
}

// refuseKind refuses the entry name of dir, which is no folder, and which is a
// file only in the place of the task folder.
func refuseKind(p *plan, dir *folder, name string, mode fs.FileMode) {
	path := dir.abs(name)
	switch {
	case mode&fs.ModeSymlink != 0:
		target, err := dir.dir.Readlink(name)
		if err != nil {
			target = "an unknown place"
		}
		p.refusef(ruleKind, "%s is a link to %s", path, target)
	case mode.IsRegular():
		p.refusef(ruleKind, "%s is a file", path)
	case mode&fs.ModeNamedPipe != 0:
		p.refusef(ruleKind, "%s is a named pipe", path)
	case mode&fs.ModeSocket != 0:
		p.refusef(ruleKind, "%s is a socket", path)
	default:
		p.refusef(ruleKind, "%s is a device", path)
	}
}

// check makes the manifest of the task folder and compares it with the archive.
// It changes nothing. All refusals come in one [*RefusedError].
func (c *cleanup) check() (*plan, error) {
	p := &plan{}
	err := p.collect(c.openArchive())
	if err != nil {
		return nil, err
	}
	if c.archive != nil {
		c.checkPart(p)
		err = c.readRecords(p)
		if err != nil {
			return nil, err
		}
	}
	if c.task != nil {
		err = c.checkTask(p)
	} else if p.records == 0 && len(p.refusals) == 0 {
		err = c.noFolder()
	}
	if err != nil {
		return nil, err
	}
	err = p.refused()
	return p, err
}

// noFolder refuses an ID with no folder and no record. An archive with no record
// can come from a cleanup by hand.
func (c *cleanup) noFolder() error {
	const text = "there is no folder %s, and no record of its cleanup"
	if c.archive == nil {
		return refusal(ruleNoFolder, text, c.path)
	}
	var p plan
	p.refusef(ruleNoFolder, text+": %s is there, so somebody may have cleaned up by hand", c.path, c.archive.path)
	return p.refused()
}

// checkTask makes the manifest of the task folder.
func (c *cleanup) checkTask(p *plan) error {
	err := c.work.lookAgain(c.id, c.info)
	if err != nil {
		return err
	}
	p.root = &entry{name: c.id, info: c.info, children: scan(p, c.task, "")}
	for _, e := range p.root.children {
		if e.name == taskfile.WorktreesDir && e.isDir() {
			c.checkWritable(p, e)
			p.worktreesDir, p.worktrees, e.children = e, e.children, nil
		}
	}
	c.checkMounts(p)
	c.checkNames(p)
	if syscall.Access(c.work.path, changeFolder) != nil {
		p.refusef(ruleReadOnly, readOnly, c.work.path)
	}
	p.root.walk(func(e *entry) { c.checkEntry(p, e) })
	c.checkWorktrees(p)
	if c.archive != nil {
		c.checkArchive(p, p.root)
	}
	return nil
}

// checkMounts refuses each mount at or below the task folder.
func (c *cleanup) checkMounts(p *plan) {
	mounts, err := c.hooks.Mounts()
	if err != nil {
		p.refusef(ruleMountList, "cannot read the list of mounts: %v", err)
	}
	for _, mount := range mounts {
		if library.Within(c.path, mount) {
			p.refusef(ruleMount, "%s is a mount", mount)
		}
	}
}

// checkNames refuses a folder with no brief, which is no task folder, and a
// file with a name that the archive uses.
func (c *cleanup) checkNames(p *plan) {
	isTask := p.records > 0
	for _, e := range p.root.children {
		isTask = isTask || e.name == taskfile.TaskBriefName || isBrief(e) ||
			e.name == taskfile.BriefsDir && slices.ContainsFunc(e.children, isBrief)
		if e.name == partName || recordName.MatchString(e.name) {
			p.refusef(ruleArchiveName, "%s has a name that the archive uses: rename it", c.task.abs(e.path))
		}
	}
	if !isTask {
		p.refusef(ruleRunFolder, "%s has no task-brief.md and no brief: it is no task folder", c.id)
	}
}

func isBrief(e *entry) bool { return briefName.MatchString(e.name) }

// checkEntry checks an entry of the manifest that is not in a worktree, and
// takes the hash of a file.
func (c *cleanup) checkEntry(p *plan, e *entry) {
	switch {
	case e.isDir():
		c.checkWritable(p, e)
	case e.info.Mode().IsRegular():
		sum, err := c.task.hash(e.path, e.info)
		if err != nil {
			p.refusef(ruleUnreadable, "cannot read %s: %v", c.task.abs(e.path), cause(err))
		}
		e.sum = sum
	default:
		refuseKind(p, c.task, e.path, e.info.Mode())
	}
}

const readOnly = "cannot remove files in %s: it is read-only"

// checkWritable refuses a folder whose entries cannot be removed.
func (c *cleanup) checkWritable(p *plan, e *entry) {
	path := c.task.abs(e.path)
	if len(e.children) > 0 && syscall.Access(path, changeFolder) != nil {
		p.refusef(ruleReadOnly, readOnly, path)
	}
}

// checkWorktrees refuses each entry of worktrees/ that holds a file.
func (c *cleanup) checkWorktrees(p *plan) {
	for _, e := range p.worktrees {
		if e.holdsFile() {
			p.refusef(ruleNoWorktree, "%s is no worktree that git knows", c.task.abs(e.path))
		}
	}
}
