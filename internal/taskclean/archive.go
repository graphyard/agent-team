// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	archiveName = "archive"
	partName    = "cleanup.part"
	// folderMode is the mode of a new folder of the archive.
	folderMode = 0o750
	// writable is the part of the mode that each copy has.
	writable = 0o600
)

// openArchive opens the archive of the task. An archive that is not there is no
// error: c.archive stays nil.
func (c *cleanup) openArchive() error {
	if c.archive != nil {
		return nil
	}
	parent, err := c.archiveFolder(c.work, archiveName)
	if parent == nil {
		return err
	}
	defer parent.close()
	c.archive, err = c.archiveFolder(parent, c.id)
	return err
}

// archiveFolder opens the folder name of dir. It returns nil when the folder is
// not there. An entry that is no folder is a [*RefusedError].
func (c *cleanup) archiveFolder(dir *folder, name string) (*folder, error) {
	info, err := dir.dir.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // the doc comment says what nil means
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", quote(dir.abs(name)), cause(err))
	}
	if !info.IsDir() {
		return nil, refusalf(ruleArchiveFolder, noArchiveFolder, dir.abs(name))
	}
	err = c.before(stepOpen, dir.abs(name))
	if err != nil {
		return nil, err
	}
	return dir.open(name, info)
}

// makeArchive makes the folder of the archive when it is not there.
func (c *cleanup) makeArchive() error {
	if c.archive != nil {
		return nil
	}
	parent, err := c.makeFolder(c.work, archiveName)
	if err != nil {
		return err
	}
	defer parent.close()
	c.archive, err = c.makeFolder(parent, c.id)
	return err
}

// makeFolder opens the folder name of dir, and makes it when it is not there.
func (c *cleanup) makeFolder(dir *folder, name string) (*folder, error) {
	err := dir.dir.Mkdir(name, folderMode)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf("make %s: %w", quote(dir.abs(name)), cause(err))
	}
	made, err := c.archiveFolder(dir, name)
	if errors.Is(err, ErrRefused) || err == nil && made == nil {
		return nil, &StoppedError{Path: dir.abs(name), Reason: "it is no folder"}
	}
	return made, err
}

// checkArchive compares the entries below e with the archive, and marks the
// files that have a copy.
func (c *cleanup) checkArchive(p *plan, e *entry) {
	for _, child := range e.children {
		info, err := c.archive.dir.Lstat(child.path)
		path := c.archive.abs(child.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			p.refusef(ruleUnreadable, "cannot read %s: %v", path, cause(err))
		case child.isDir() && !info.IsDir():
			p.refusef(ruleArchiveFolder, noArchiveFolder, path)
		case child.isDir():
			c.checkArchive(p, child)
		case !info.Mode().IsRegular():
			p.refusef(ruleArchiveFile, noArchiveFile, path)
		default:
			c.checkCopy(p, child)
		}
	}
}

// checkCopy compares the file e with the file of the archive with its name.
func (c *cleanup) checkCopy(p *plan, e *entry) {
	sum, err := c.archive.hash(e.path, nil)
	switch {
	case err != nil:
		p.refusef(ruleUnreadable, "cannot read %s: %v", c.archive.abs(e.path), cause(err))
	case sum != e.sum:
		p.refusef(ruleOtherCopy, "the archive has another %s", e.path)
	default:
		e.archived = true
	}
}

// checkPart looks at a part file that a stopped run left.
func (c *cleanup) checkPart(p *plan) {
	info, err := c.archive.dir.Lstat(partName)
	if err == nil && !info.Mode().IsRegular() {
		p.refusef(ruleArchiveFile, noArchiveFile, c.archive.abs(partName))
	}
}

// dropPart removes the part file, when there is one. It takes only the name: a
// copy that has another link to the same file stays.
func (c *cleanup) dropPart() error {
	path := c.archive.abs(partName)
	err := c.before(stepPart, path)
	if err != nil {
		return err
	}
	err = removeName(c.archive.dir, partName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", quote(path), cause(err))
	}
	return nil
}

// writePart writes a new part file with write, and syncs it. It never opens a
// part file that is there, because that file can be a link to a copy.
func (c *cleanup) writePart(mode fs.FileMode, write func(io.Writer) error) error {
	part, err := c.archive.dir.OpenFile(partName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err == nil {
		err = write(part)
		if err == nil {
			err = c.hooks.Sync(part)
		}
		err = errors.Join(err, part.Close())
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", quote(c.archive.abs(partName)), err)
	}
	return nil
}

// linkPart gives the part file the name path in the archive. It returns an
// error that matches [fs.ErrExist] when the name is there.
func (c *cleanup) linkPart(path string) error {
	err := c.before(stepLink, c.archive.abs(path))
	if err != nil {
		return err
	}
	err = c.archive.dir.Link(partName, path)
	if err != nil {
		return fmt.Errorf("write %s: %w", quote(c.archive.abs(path)), err)
	}
	return c.dropPart()
}

// copyFiles copies each file below e that has no copy to the archive. A nil e has
// no file.
func (c *cleanup) copyFiles(e *entry) error {
	if e == nil {
		return nil
	}
	for _, child := range e.children {
		var err error
		if child.isDir() {
			err = c.copyFiles(child)
		} else if !child.archived {
			err = c.copyFile(child)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// copyFile copies the file e to the archive. It reads the copy again, so the
// copy has the content that the check saw before it gets its name.
func (c *cleanup) copyFile(e *entry) error {
	err := c.before(stepCopy, c.task.abs(e.path))
	if err != nil {
		return err
	}
	if parent := filepath.Dir(e.path); parent != "." {
		err = c.archive.dir.MkdirAll(parent, folderMode)
		if err != nil {
			return fmt.Errorf("make %s: %w", quote(c.archive.abs(parent)), cause(err))
		}
	}
	err = c.writePart(e.info.Mode().Perm()|writable, func(w io.Writer) error {
		file, openErr := c.task.dir.Open(e.path)
		if openErr != nil {
			return openErr //nolint:wrapcheck // the error names the path
		}
		defer file.Close() //nolint:errcheck // the file is only read
		_, copyErr := io.Copy(w, file)
		return copyErr //nolint:wrapcheck // the error names the path
	})
	if err != nil {
		return err
	}
	sum, err := c.archive.hash(partName, nil)
	if err != nil || sum != e.sum {
		return &StoppedError{Path: c.task.abs(e.path), Reason: differs}
	}
	return c.linkPart(e.path)
}

// syncFolders writes the names in the archive to the disk: those of the work
// root, of archive/, and of each folder of the manifest root.
func (c *cleanup) syncFolders(root *entry) error {
	err := errors.Join(c.syncFolder(c.work, "."), c.syncFolder(c.work, archiveName))
	if root == nil {
		return errors.Join(err, c.syncFolder(c.archive, "."))
	}

	root.walk(func(e *entry) {
		if err == nil && e.isDir() {
			err = c.syncFolder(c.archive, filepath.Clean(e.path))
		}
	})
	return err
}

// syncFolder syncs the folder path of dir. A folder that is not there is fine:
// an empty folder is not in the archive.
func (c *cleanup) syncFolder(dir *folder, path string) error {
	opened, err := dir.dir.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = errors.Join(c.hooks.Sync(opened), opened.Close())
	}
	if err != nil {
		return fmt.Errorf("sync the archive: %w", err)
	}
	return nil
}
