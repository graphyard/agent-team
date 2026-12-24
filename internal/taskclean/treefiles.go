// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// checkFiles compares each file of the worktree with the commit and with the
// list of the rebuilt files.
func (c *cleanup) checkFiles(p *plan, t *tree) error {
	changed, err := c.changes(p, t)
	if err != nil {
		return err
	}
	err = c.readCommit(t)
	if err != nil {
		return err
	}
	t.takeLink()
	t.putIgnoreLast()
	rebuilt, err := c.listOthers(t, "--ignored", c.fromList())
	if err != nil {
		return err
	}
	untracked, err := c.listOthers(t, "--exclude-standard")
	if err != nil {
		return err
	}
	tracked, others := c.sortFiles(p, t, func(rel string) bool {
		return rebuilt.has(rel) && (inIndexFolder(rel) || !untracked.has(rel))
	})
	changed = append(changed, t.sortOthers(others, untracked, changed)...)
	if len(changed) > 0 {
		p.refusef(ruleChanged, "%s has changes: %v", t.path, some(changed))
	}
	for _, e := range topmost(t.entry.children, func(e *entry) bool { return e.unnamed }) {
		p.refusef(ruleIgnored, "%s is ignored by git, and rebuilt_files of %s does not name it. "+
			"An old checkout can be the cause", c.task.abs(e.path)+e.slash(), c.projectFile())
	}
	t.files = len(tracked)
	t.rebuilt = topmost(t.entry.children, func(e *entry) bool { return e.rebuilt })
	return c.compareBytes(p, t, tracked)
}

// sortFiles marks each file of the worktree that a rebuild makes again, as
// isRebuilt says for its path, and refuses what is no file and no link. It
// returns the files of the commit, and the other files.
//
//nolint:nonamedreturns // the names tell the two lists apart
func (c *cleanup) sortFiles(p *plan, t *tree, isRebuilt func(rel string) bool) (tracked, others []*entry) {
	t.entry.walk(func(e *entry) {
		rel := t.rel(e)
		_, inCommit := t.blobs[rel]
		switch {
		case e.isDir():
			c.checkWritable(p, e)
		case inCommit && (e.info.Mode().IsRegular() || isLink(e)):
			tracked = append(tracked, e)
		case !e.info.Mode().IsRegular() && !isLink(e):
			refuseKind(p, c.task, e.path, e.info.Mode())
		case isRebuilt(rel):
			e.rebuilt = true
		default:
			others = append(others, e)
		}
	})
	return tracked, others
}

// sortOthers returns the paths of others that are in untracked, and marks each
// other one that git ignores. A new file that is staged is in changed.
func (t *tree) sortOthers(others []*entry, untracked names, changed []string) []string {
	var found []string
	for _, e := range others {
		rel := t.rel(e)
		isUntracked := untracked.has(rel)
		e.unnamed = !isUntracked && !slices.Contains(changed, rel)
		if isUntracked {
			found = append(found, rel)
		}
	}
	return found
}

func isLink(e *entry) bool { return e.info.Mode().Type() == os.ModeSymlink }

// takeLink takes the .git file out of the manifest. It goes after all other
// files.
func (t *tree) takeLink() {
	t.entry.children = slices.DeleteFunc(t.entry.children, func(e *entry) bool {
		if e.name != dotGit {
			return false
		}
		t.link = e
		return true
	})
}

// putIgnoreLast puts the file .gitignore at the end of each folder. So the walk
// removes it after each file that it can ignore, and after a stop git still says
// the same about the files that are left.
func (t *tree) putIgnoreLast() {
	t.entry.walk(func(e *entry) {
		i := slices.IndexFunc(e.children, func(child *entry) bool { return child.name == ".gitignore" })
		if i >= 0 {
			last := e.children[i]
			e.children = append(slices.Delete(e.children, i, i+1), last)
		}
	})
}

// topmost returns the entries below which is reports true for each file.
func topmost(entries []*entry, is func(*entry) bool) []*entry {
	var top []*entry
	for _, e := range entries {
		all := e.holdsFile()
		e.walk(func(below *entry) { all = all && (below.isDir() || is(below)) })
		if all {
			top = append(top, e)
		} else {
			top = append(top, topmost(e.children, is)...)
		}
	}
	return top
}

// changes returns the files of the worktree that git status names. A file that
// only the folder lacks is no change when a record names the worktree: an
// earlier run removed it.
func (c *cleanup) changes(p *plan, t *tree) ([]string, error) {
	out, err := c.gitOf(t, "--no-optional-locks", "status", "--porcelain", nulEnds, "--no-renames",
		"--untracked-files=no")
	if err != nil {
		return nil, err
	}
	started := slices.ContainsFunc(p.recorded, func(r recorded) bool { return r.worktree == t.path })
	var changed []string
	for _, part := range parts(out) {
		const state = len("XY ")
		if len(part) < state || started && strings.HasPrefix(part, " D ") {
			continue
		}
		changed = append(changed, part[state:])
	}
	return changed, nil
}

// readCommit reads the files of the commit.
func (c *cleanup) readCommit(t *tree) error {
	out, err := c.gitOf(t, "ls-tree", "-r", nulEnds, t.commit)
	if err != nil {
		return err
	}
	t.blobs = map[string]blob{}
	for _, part := range parts(out) {
		// "<mode> <type> <id><tab><path>"
		head, path, _ := strings.Cut(part, "\t")
		mode, rest, _ := strings.Cut(head, " ")
		_, id, _ := strings.Cut(rest, " ")
		t.blobs[path] = blob{mode: mode, id: id}
	}
	return nil
}

// names are the paths of an output of git ls-files. A path that ends in "/" is
// a repository, and has each path below it.
type names map[string]bool

func (n names) has(path string) bool {
	if n[path] {
		return true
	}
	for dir := path; dir != "."; dir = filepath.Dir(dir) {
		if n[dir+"/"] {
			return true
		}
	}
	return false
}

// listOthers returns the files that are not in the index, and which the given
// options select.
func (c *cleanup) listOthers(t *tree, options ...string) (names, error) {
	out, err := c.gitOf(t, append([]string{"ls-files", nulEnds, "--others"}, options...)...)
	list := names{}
	for _, part := range parts(out) {
		list[part] = true
	}
	return list, err
}

// compareBytes refuses each file that git cannot make again from the commit. It
// does not ask git whether a file changed, because git can be told not to look.
func (c *cleanup) compareBytes(p *plan, t *tree, files []*entry) error {
	sums, err := c.blobSums(t, files)
	if err != nil {
		return err
	}
	for i, e := range files {
		path := c.task.abs(e.path)
		e.sum, err = content(c.task, e.path, e)
		if err != nil {
			p.refusef(ruleUnreadable, "cannot read %s: %v", path, cause(err))
			continue
		}
		if e.sum == sums[i] && (!isLink(e) || t.blobs[t.rel(e)].mode == linkMode) {
			continue
		}
		made, err := c.filtered(t, t.rel(e))
		failed, ok := errors.AsType[*gitError](err)
		switch {
		case ok && failed != nil:
			p.refusef(ruleBytes, "the filter of %s fails: %v", path, plain(failed.cause()))
		case err != nil:
			return err
		case isLink(e) || made != e.sum:
			const text = "git cannot make %s again: its filter changes it, or git does not see a change"
			p.refusef(ruleBytes, text, path)
		default:
		}
	}
	return nil
}

// content returns the SHA-256 of the file e, or of the target of the link e. The
// name is its path in dir.
func content(dir *folder, name string, e *entry) (string, error) {
	if !isLink(e) {
		return dir.hash(name, e.info)
	}
	target, err := dir.dir.Readlink(name)
	if err != nil {
		return "", err //nolint:wrapcheck // the callers name the path
	}
	return sumOf(strings.NewReader(target))
}

// blobSums returns the SHA-256 of the blob of each file.
func (c *cleanup) blobSums(t *tree, files []*entry) ([]string, error) {
	ids := make([]string, 0, len(files)+1)
	for _, e := range files {
		ids = append(ids, t.blobs[t.rel(e)].id)
	}
	// The last line needs a line end too.
	ids = append(ids, "")
	sums := make([]string, 0, len(files))
	_, err := c.run(&gitRun{
		dir: t.path, args: []string{"cat-file", "--batch"}, in: strings.NewReader(strings.Join(ids, "\n")),
		out: func(r io.Reader) error {
			from := bufio.NewReader(r)
			for range files {
				sum, err := blobSum(from)
				if err != nil {
					return err
				}
				sums = append(sums, sum)
			}
			return nil
		},
	})
	return sums, err
}

// blobSum reads one blob of git cat-file --batch: a line "<id> blob <size>", the
// bytes and a line end.
func blobSum(from *bufio.Reader) (string, error) {
	head, err := from.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read a blob: %w", err)
	}
	size, err := strconv.Atoi(line(head[strings.LastIndex(head, " ")+1:]))
	if err != nil {
		return "", fmt.Errorf("read a blob: %s: %w", quote(line(head)), err)
	}
	sum, err := sumOf(io.LimitReader(from, int64(size)))
	if err == nil {
		// It fails when the blob is cut.
		_, err = from.Discard(1)
	}
	return sum, err //nolint:wrapcheck // run wraps it
}

// filtered returns the SHA-256 of what a checkout writes for a file of the
// commit. The attributes come from the commit, because the cleanup also removes
// .gitattributes.
func (c *cleanup) filtered(t *tree, path string) (string, error) {
	var sum string
	_, err := c.run(&gitRun{
		dir:  t.path,
		args: []string{"--attr-source=" + t.commit, "cat-file", "--filters", t.commit + ":" + path},
		out: func(r io.Reader) error {
			var err error
			sum, err = sumOf(r)
			return err
		},
	})
	return sum, err
}
