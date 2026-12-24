// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// indexFolder is the folder of the code search, which agent-team makes again.
const indexFolder = ".codegraph/"

// inIndexFolder reports whether the path rel of a worktree is below an index of
// the code search. Such a file needs no line in .gitignore.
func inIndexFolder(rel string) bool { return strings.Contains("/"+rel, "/"+indexFolder) }

// makeList writes the list of the rebuilt files to a temporary file, and
// refuses a list that names each file: git must not name the list itself.
func (c *cleanup) makeList(p *plan) error {
	if c.listDir != nil {
		return nil
	}
	err := c.writeList()
	if err != nil {
		return fmt.Errorf("write the list of the rebuilt files: %w", err)
	}
	out, err := c.git(c.listDir.path, gitDirFlag+p.trees[0].repo.common, "--work-tree="+c.listDir.path,
		"ls-files", nulEnds, "--others", c.fromList())
	if err != nil {
		return err
	}
	if !slices.Contains(parts(out), c.listName) {
		p.refusef(ruleEachFile, "rebuilt_files of %s names each file", c.projectFile())
	}
	return nil
}

// fromList is the option of git ls-files that names the list.
func (c *cleanup) fromList() string { return "--exclude-from=" + c.listDir.abs(c.listName) }

// writeList writes the list to a file in a folder of a new temporary folder. The
// names of both are random.
func (c *cleanup) writeList() error {
	path, err := os.MkdirTemp(c.hooks.TempDir, "agent-team-")
	if err != nil {
		return err //nolint:wrapcheck // makeList wraps it
	}
	dir, err := openFolder(path)
	if err != nil {
		return err
	}
	c.listDir, c.listName = dir, filepath.Join(letters(), letters())
	folderErr := dir.dir.Mkdir(filepath.Dir(c.listName), folderMode)
	file, err := dir.dir.OpenFile(c.listName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, writable)
	if err == nil {
		patterns := append([]string{indexFolder}, c.project.RebuiltFiles...)
		_, err = file.WriteString(strings.Join(patterns, "\n") + "\n")
		err = errors.Join(err, file.Close())
	}
	return errors.Join(folderErr, err)
}

// projectFile returns the path of the file with the key rebuilt_files.
func (c *cleanup) projectFile() string {
	return filepath.Join(c.project.Dir, "project.yaml")
}

// dropList removes the temporary file of makeList and its two folders. What the
// system does not remove stays in the folder for temporary files.
func (c *cleanup) dropList() {
	if c.listDir == nil {
		return
	}
	defer c.listDir.close()
	parent, err := openFolder(filepath.Dir(c.listDir.path))
	if err != nil {
		return
	}
	defer parent.close()
	for _, name := range []string{c.listName, filepath.Dir(c.listName), "."} {
		_ = removeName(parent.dir, filepath.Join(filepath.Base(c.listDir.path), name)) //nolint:errcheck // see above
	}
}

// letters returns a name of random small letters.
func letters() string {
	return strings.Map(func(r rune) rune {
		if r < 'A' {
			return r - '2' + 'a'
		}
		return r - 'A' + 'a'
	}, rand.Text())
}
