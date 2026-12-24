// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/graphyard/agent-team/internal/taskfile"
)

// The kinds of the entries of a commit.
const (
	linkMode      = "120000"
	submoduleMode = "160000"
)

// tree is one worktree of the task.
type tree struct {
	listedTree

	repo *repository
	// name is the name of the folder in worktrees/, and entry its manifest, or
	// nil when the folder is gone. full tells that it holds a file: an earlier
	// run can have left empty folders.
	name  string
	entry *entry
	full  bool
	// link is the .git file, which the check takes out of entry.
	link *entry
	// admin is the folder of git for this worktree.
	admin string
	// blobs are the files of the commit, by their paths in the worktree.
	blobs map[string]blob
	// files counts the files of the commit in the folder, and holder names a
	// ref with the commit.
	files  int
	holder string
	// rebuilt are the topmost paths that a rebuild makes again.
	rebuilt []*entry
}

// blob is a file of a commit.
type blob struct{ mode, id string }

// rel returns the path of e in the worktree.
func (t *tree) rel(e *entry) string {
	return strings.TrimPrefix(e.path, filepath.Join(taskfile.WorktreesDir, t.name)+string(filepath.Separator))
}

// gitOf runs git for the worktree t. When t has no file, git reads only its
// folder in the repository.
func (c *cleanup) gitOf(t *tree, args ...string) (string, error) {
	if t.full {
		return c.git(t.path, args...)
	}
	return c.git(t.repo.dir, append([]string{gitDirFlag + t.admin}, args...)...)
}

// checkTree checks one worktree. It takes each file from the manifest that git
// or a rebuild can make again, and refuses each other one.
func (c *cleanup) checkTree(p *plan, t *tree) error {
	var err error
	t.admin, err = adminOf(t)
	if err != nil {
		return err
	}
	if t.locked {
		reason := ""
		if t.reason != "" {
			reason = ": " + quote(t.reason)
		}
		p.refusef(ruleLocked, "%s is locked%v", t.path, plain(reason))
	}
	if t.full && lacksGit(t.path) {
		p.refusef(ruleNoWorktree, noDotGit, t.path)
		return nil
	}
	err = c.checkOpenWork(p, t)
	if err != nil {
		return err
	}
	refused, err := c.checkSubmodules(p, t)
	if err != nil || refused {
		return err
	}
	if t.repo.asked {
		t.holder, err = c.holder(t.repo, t.commit)
		if err != nil {
			return err
		}
		if t.holder == "" {
			p.refusef(ruleNoHolder, "%s is at %s, which no branch holds", t.path, t.commit)
		}
	}
	if t.full {
		return c.checkFiles(p, t)
	}
	return c.checkIndex(p, t)
}

// adminOf returns the folder of git for the worktree t.
func adminOf(t *tree) (string, error) {
	all := filepath.Join(t.repo.common, "worktrees")
	list, err := os.ReadDir(all)
	for _, item := range list {
		admin := filepath.Join(all, item.Name())
		// A folder with no such file is of no worktree.
		data, readErr := os.ReadFile(filepath.Join(admin, "gitdir")) //nolint:gosec // a file of git
		target := line(string(data))
		if !filepath.IsAbs(target) {
			target = filepath.Join(admin, target)
		}
		if readErr == nil && resolved(filepath.Dir(target)) == t.path {
			return admin, nil
		}
	}
	return "", &gitError{name: worktreeWord, dir: t.path, err: errors.Join(errNoAdmin, err)}
}

var errNoAdmin = errors.New("the repository has no folder for this worktree")

// checkOpenWork refuses an open merge, rebase or the like, and a ref that only
// this worktree has.
func (c *cleanup) checkOpenWork(p *plan, t *tree) error {
	const text = "%s has an open %v"
	type state struct {
		entry string
		name  plain
	}
	for _, work := range []state{
		{"MERGE_HEAD", "merge"},
		{"rebase-merge", "rebase"},
		{"rebase-apply", "rebase or am"},
		{"sequencer", "list of cherry-picks or reverts"},
		{"BISECT_LOG", "bisect"},
	} {
		_, err := os.Lstat(filepath.Join(t.admin, work.entry))
		if err == nil {
			p.refusef(ruleOpenWork, text, t.path, work.name)
		}
	}
	// Only the ref format "files" has a file for each of these.
	for _, work := range []state{
		{"CHERRY_PICK_HEAD", "cherry-pick"},
		{"REVERT_HEAD", "revert"},
		{"MERGE_AUTOSTASH", "autostash of a merge"},
		{"NOTES_MERGE_PARTIAL", "merge of notes"},
	} {
		_, err := c.gitOf(t, "rev-parse", "--verify", "-q", work.entry)
		if err == nil {
			p.refusef(ruleOpenWork, text, t.path, work.name)
		} else if !saysNo(err) {
			return err
		}
	}
	out, err := c.gitOf(t, "for-each-ref", "--format=%(refname)", "refs/worktree/", "refs/bisect/", "refs/rewritten/")
	for ref := range strings.Lines(out) {
		p.refusef(ruleOpenWork, "%s has an open %s", t.path, line(ref))
	}
	return err
}

// checkSubmodules refuses a worktree with a submodule, and reports whether it
// did.
func (c *cleanup) checkSubmodules(p *plan, t *tree) (bool, error) {
	out, err := c.gitOf(t, "ls-files", "-s", nulEnds)
	if err != nil {
		return false, err
	}
	var names []string
	for _, part := range parts(out) {
		if head, path, _ := strings.Cut(part, "\t"); strings.HasPrefix(head, submoduleMode) {
			names = append(names, path)
		}
	}
	modules, _ := os.ReadDir(filepath.Join(t.admin, "modules")) //nolint:errcheck // no folder is no submodule
	for _, m := range modules {
		names = append(names, m.Name())
	}
	for _, name := range names {
		p.refusef(ruleSubmodule, "%s has the submodule %s", t.path, name)
	}
	return len(names) > 0, nil
}

// checkIndex refuses a worktree whose folder is gone, and whose index has a
// change that is in no commit.
func (c *cleanup) checkIndex(p *plan, t *tree) error {
	out, err := c.gitOf(t, "diff-index", "--cached", "--name-only", "--no-renames", nulEnds, t.commit)
	if changed := parts(out); len(changed) > 0 {
		p.refusef(ruleGoneFolder, "the folder %s is gone, and its index has changes: %v", t.path, some(changed))
	}
	return err
}
