// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

// The problems that the readers of the lesson files and the item files share,
// and that their tests look for.
const (
	problemBOM       = "byte order mark"
	problemNoNewline = "no newline at the end"
	problemIDName    = "does not equal the file name"
	problemCase      = "differs only in case"
	problemCycle     = "a cycle of merges"
)

// checkTextForm returns a problem when text starts with a byte order mark, has a
// carriage return, or does not end with a line end.
func checkTextForm(text string) string {
	switch {
	case strings.HasPrefix(text, string(rune(0xfeff))):
		return problemBOM
	case strings.Contains(text, "\r"):
		return "carriage return: use LF line ends"
	case !strings.HasSuffix(text, "\n"):
		return problemNoNewline
	default:
		return ""
	}
}

// idReader reads a folder of files that are named <ID>.md, and its optional
// subfolders. The lesson files and the item files have this layout, so one
// reader serves both (docs/80-development/60-backlog-and-indexes.md, section 2).
type idReader struct {
	fsys fs.FS
	dir  string
	// seen maps the lower-case ID of each file to its name, across the folders.
	seen     map[string]string
	problems []string
	// file reads the file name, in the subfolder sub ("" for dir itself), whose
	// name without .md is id and whose text is text. It returns its problems.
	file func(sub, name, id, text string) []string
}

// readIDFolders reads the .md files of dir and of its subfolders subs with file.
// An entry of dir that is not a file, not a .md file or not one of subs is a
// problem, and so is one ID in two files, also in two folders, and two names that
// differ only in case. A missing subfolder is an empty one, and a subfolder that
// is a file or a link is a problem. It returns the problems.
func readIDFolders(fsys fs.FS, dir string, subs []string, file func(sub, name, id, text string) []string) []string {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return []string{err.Error()}
	}
	r := idReader{fsys: fsys, dir: dir, seen: map[string]string{}, file: file}
	r.readEntries("", entries, subs)
	for _, sub := range subs {
		i := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return e.Name() == sub })
		if i < 0 {
			continue
		}
		name := path.Join(dir, sub)
		if !entries[i].IsDir() {
			r.problems = append(r.problems, name+": not a folder")
			continue
		}
		subEntries, err := fs.ReadDir(fsys, name)
		if err != nil {
			r.problems = append(r.problems, err.Error())
			continue
		}
		r.readEntries(sub, subEntries, nil)
	}
	return r.problems
}

// readEntries reads the entries of the folder sub of dir ("" for dir itself),
// and skips the entries that are in skip, which readIDFolders reads as folders.
func (r *idReader) readEntries(sub string, entries []fs.DirEntry, skip []string) {
	for _, e := range entries {
		if slices.Contains(skip, e.Name()) {
			continue
		}
		name := path.Join(r.dir, sub, e.Name())
		id, isMarkdown := strings.CutSuffix(e.Name(), ".md")
		switch {
		case !e.Type().IsRegular():
			r.problems = append(r.problems, name+": not a regular file")
		case !isMarkdown:
			r.problems = append(r.problems, name+": not a .md file")
		default:
			r.readFile(sub, name, id)
		}
	}
}

// readFile reads the file name, whose name without .md is id, with r.file.
func (r *idReader) readFile(sub, name, id string) {
	if other, ok := r.seen[strings.ToLower(id)]; ok {
		if strings.TrimSuffix(path.Base(other), ".md") == id {
			r.problems = append(r.problems, name+": "+id+" is also in "+other)
		} else {
			r.problems = append(r.problems, name+": "+problemCase+" from "+other)
		}
		return
	}
	r.seen[strings.ToLower(id)] = name
	b, err := fs.ReadFile(r.fsys, name)
	if err != nil {
		r.problems = append(r.problems, err.Error())
		return
	}
	r.problems = append(r.problems, r.file(sub, name, id, string(b))...)
}
