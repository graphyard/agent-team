// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"fmt"
	"io/fs"
	"os"
)

// removeName removes the entry name of the folder dir. It is the one removal
// of the package. A folder must be empty.
func removeName(dir *os.Root, name string) error {
	return dir.Remove(name) //nolint:wrapcheck // the callers name the path
}

// compare returns an error when the file e of the folder dir is not what the
// check saw, or has no copy. A nil compare looks only at the identity.
type compare func(dir *folder, e *entry) error

// removeEntry removes the file, the link or the empty folder e of the folder
// dir, when it is still the one that the check saw.
func (c *cleanup) removeEntry(dir *folder, e *entry, unchanged compare) error {
	path := dir.abs(e.name)
	err := c.before(stepRemove, path)
	if err != nil {
		return err
	}
	err = dir.lookAgain(e.name, e.info)
	if err == nil && !e.isDir() && unchanged != nil {
		err = unchanged(dir, e)
	}
	if err != nil {
		return err
	}
	err = removeName(dir.dir, e.name)
	if err == nil {
		return nil
	}
	late := namesIn(dir, e)
	if len(late) > 0 {
		return &StoppedError{Path: path, Reason: "it has new entries: " + late.String()}
	}
	return fmt.Errorf("remove %s: %w", quote(path), cause(err))
}

// namesIn returns the names in the folder e of dir. It returns none for a file,
// and for a folder that it cannot read.
func namesIn(dir *folder, e *entry) some {
	child, err := dir.open(e.name, e.info)
	if err != nil {
		return nil
	}
	defer child.close()
	list, _ := fs.ReadDir(child.dir.FS(), ".") //nolint:errcheck // see the doc comment
	names := make(some, 0, len(list))
	for _, item := range list {
		names = append(names, item.Name())
	}
	return names
}

// inFolder calls act with the open folder e of dir. Nothing can change a part of
// a path in between, because act uses only the handle.
func (c *cleanup) inFolder(dir *folder, e *entry, act func(*folder) error) error {
	err := c.before(stepEnter, dir.abs(e.name))
	if err != nil {
		return err
	}
	child, err := dir.open(e.name, e.info)
	if err != nil {
		return err
	}
	defer child.close()
	return act(child)
}

// removeFiles removes the file or link e of the folder dir. For a folder, it
// removes each file and link below it, and the folders stay.
func (c *cleanup) removeFiles(dir *folder, e *entry, unchanged compare) error {
	if !e.isDir() {
		return c.removeEntry(dir, e, unchanged)
	}
	return c.inFolder(dir, e, func(child *folder) error {
		for _, below := range e.children {
			err := c.removeFiles(child, below, unchanged)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// removeFolders removes each folder below the folder e of dir, the deepest
// first, and then e.
func (c *cleanup) removeFolders(dir *folder, e *entry) error {
	err := c.inFolder(dir, e, func(child *folder) error {
		for _, below := range e.children {
			if !below.isDir() {
				continue
			}
			err := c.removeFolders(child, below)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.removeEntry(dir, e, nil)
}

// hasCopy returns an error when the file e, or its copy in the archive, has
// not the content that the check saw.
func (c *cleanup) hasCopy(dir *folder, e *entry) error {
	err := sameContent(dir, e)
	if err != nil {
		return err
	}
	sum, err := c.archive.hash(e.path, nil)
	if err != nil || sum != e.sum {
		return &StoppedError{Path: c.archive.abs(e.path), Reason: "it is no copy of the file of the task"}
	}
	return nil
}
