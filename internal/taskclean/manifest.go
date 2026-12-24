// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"io/fs"
	"path/filepath"
	"slices"
)

// entry is one file, link or folder of the manifest: what the check saw.
type entry struct {
	name string
	// path is the path below the task folder, and "" for the task folder.
	path string
	info fs.FileInfo
	// sum is the SHA-256 of a file, and "" for a file that nobody compares.
	sum string
	// archived tells that the archive has a copy. rebuilt tells that a rebuild
	// makes the file of a worktree again, and unnamed that git ignores it and no
	// list names it.
	archived, rebuilt, unnamed bool

	children []*entry
}

func (e *entry) isDir() bool { return e.info.IsDir() }

// slash returns the end of the text of the path: "/" for a folder.
func (e *entry) slash() string {
	if e.isDir() {
		return "/"
	}
	return ""
}

// walk calls visit for e and for each entry below it. A nil entry has none.
func (e *entry) walk(visit func(*entry)) {
	if e == nil {
		return
	}
	visit(e)
	for _, child := range e.children {
		child.walk(visit)
	}
}

// holdsFile reports whether e is no folder, or has something below it that is
// no folder.
func (e *entry) holdsFile() bool {
	return !e.isDir() || slices.ContainsFunc(e.children, (*entry).holdsFile)
}

// scan returns the entries of the folder dir, whose path below the task folder
// is path. It adds a refusal for each entry that it cannot read.
func scan(p *plan, dir *folder, path string) []*entry {
	list, err := fs.ReadDir(dir.dir.FS(), ".")
	if err != nil {
		p.refusef(ruleUnreadable, "cannot read %s: %v", dir.path, cause(err))
		return nil
	}
	entries := make([]*entry, 0, len(list))
	for _, item := range list {
		e, err := scanEntry(p, dir, item.Name(), filepath.Join(path, item.Name()))
		if err != nil {
			p.refusef(ruleUnreadable, "cannot read %s: %v", dir.abs(item.Name()), cause(err))
			continue
		}
		entries = append(entries, e)
	}
	return entries
}

// scanEntry returns the entry name of the folder dir, with everything below it.
func scanEntry(p *plan, dir *folder, name, path string) (*entry, error) {
	info, err := dir.dir.Lstat(name)
	if err != nil {
		return nil, err //nolint:wrapcheck // scan names the path
	}
	e := &entry{name: name, path: path, info: info}
	if !e.isDir() {
		return e, nil
	}
	child, err := dir.open(name, info)
	if err != nil {
		return nil, err
	}
	defer child.close()
	e.children = scan(p, child, path)
	return e, nil
}
