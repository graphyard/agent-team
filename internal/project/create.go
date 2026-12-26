// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const newProjectNote = "# The agent-team project of this repository. " +
	"Commit this file, agent-team.lock and .gitignore.\n"

// ErrNotCreated matches the error that [Create] returns for a path that is a link,
// or that is no folder or no file where the project needs one.
var ErrNotCreated = errors.New("init changes nothing here")

// ErrBelowProject matches the error that [Create] returns for a folder below
// another project.
var ErrBelowProject = errors.New("this folder is below the project")

// Create makes .agent-team/project.yaml in root, the absolute path of a folder,
// and .agent-team, when they are not there. It never writes over a project file,
// and a second call at the same time uses the file of the first one. Before it
// writes, it looks at the folder, the project file and the lock file: a link, or a
// path of another kind, gives an error that matches [ErrNotCreated]. A root with no
// project file of its own below another project gives an error that matches
// [ErrBelowProject]. The look does not protect against a change of a path while
// Create runs. Safe for concurrent use.
func Create(root string) error {
	p := &Project{Dir: filepath.Join(root, DirName)}
	file := filepath.Join(p.Dir, projectFile)
	_, err := look(p.Dir, fs.ModeDir)
	if err != nil {
		return err
	}
	_, err = look(lockPath(p), 0)
	if err != nil {
		return err
	}
	found, err := look(file, 0)
	if err != nil || found {
		return err
	}
	err = checkAbove(root)
	if err != nil {
		return err
	}
	err = os.Mkdir(p.Dir, dirMode) //nolint:gosec // G301: a folder of the repository, as git makes it
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w", err)
	}
	return newFile(file, []byte(newProjectNote+firstSetting()+"\n"), os.Link)
}

// checkAbove returns an error when root is below another project. It starts above
// root, because another run can make the project of root at the same time.
func checkAbove(root string) error {
	above, err := Find(filepath.Dir(root))
	if err == nil {
		return fmt.Errorf("%w %s, and its commands use that one. For a project of its own, "+
			"write .agent-team/project.yaml here with the line %s, then run agent-team init",
			ErrBelowProject, above.Root, firstSetting())
	}
	if !errors.Is(err, ErrNoProject) {
		return err
	}
	return nil
}

// look reports whether path is there. A path whose type is not want, [fs.ModeDir]
// or 0 for a regular file, gives an error that matches [ErrNotCreated].
func look(path string, want fs.FileMode) (bool, error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf(errFmt, path, err)
	case info.Mode().Type() == want:
		return true, nil
	case info.Mode().Type() == fs.ModeSymlink:
		return false, fmt.Errorf("%s is a link: %w", path, ErrNotCreated)
	case want == fs.ModeDir:
		return false, fmt.Errorf("%s is no folder: %w", path, ErrNotCreated)
	default:
		return false, fmt.Errorf("%s is no file: %w", path, ErrNotCreated)
	}
}

// newFile makes file with data, and keeps a file that is there. It writes a
// temporary file and gives it the name with link ([os.Link]), so that the file is
// there only with all its data. In a file system with no links, it writes the file
// itself.
func newFile(file string, data []byte, link func(from, to string) error) error {
	name, err := writeTemp(file, data, lockMode)
	if err != nil {
		return err
	}
	err = link(name, file)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		var f *os.File
		f, err = os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, lockMode) //nolint:gosec // the project file
		if err == nil {
			err = fill(f, data, lockMode)
		}
	}
	if errors.Is(err, fs.ErrExist) {
		err = nil
	}
	err = errors.Join(err, os.Remove(name))
	if err != nil {
		return fmt.Errorf(errFmt, file, err)
	}
	return nil
}
