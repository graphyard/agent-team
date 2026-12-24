// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/taskfile"
)

const (
	// The command and two keys of git worktree list.
	worktreeWord = "worktree"
	branchWord   = "branch"

	branchPrefix = "refs/heads/"
	remotePrefix = "refs/remotes/"
	origin       = "origin"
	dotGit       = ".git"
	gitDirFlag   = "--git-dir="
	// maxListed is the most files or commits that a refusal lists.
	maxListed = 20
)

// repository is one repository of the task.
type repository struct {
	// common is the git folder that all worktrees share, and dir the folder
	// where git runs: the main checkout, or common when there is none.
	common, dir string
	// listed are the worktrees that git knows. The first one is the main
	// checkout.
	listed []listedTree
	// remote and main name the default branch of the remote. Both are "" when
	// the cleanup has no need of them, or cannot know them.
	remote, main string
	// asked tells that the remote answered, or that no answer is needed. When it
	// is false, the plan has the refusal.
	asked bool
}

// landing returns the name of the default branch, and tracking its ref here.
func (r *repository) landing() string { return r.remote + "/" + r.main }

func (r *repository) tracking() string { return remotePrefix + r.landing() }

// listedTree is one entry of git worktree list.
type listedTree struct {
	path, commit, ref string
	locked            bool
	reason            string
}

// branch is the branch task/<id> of a repository.
type branch struct {
	repo   *repository
	commit string
	// kept tells that the branch stays, because it did not land.
	kept bool
}

// branchName returns the name of the branch of the task.
func (c *cleanup) branchName() string { return "task/" + c.id }

// checkGit checks each repository, worktree and branch of the task.
func (c *cleanup) checkGit(p *plan) error {
	repos, err := c.repositories(p)
	if err != nil {
		return err
	}
	for _, r := range repos {
		c.placeTrees(p, r)
	}
	c.checkUnknown(p, repos)
	if slices.ContainsFunc(p.trees, func(t *tree) bool { return t.full }) {
		err = p.collect(c.makeList(p))
		if err != nil {
			return err
		}
	}
	for _, r := range repos {
		err = p.collect(c.checkRepository(p, r))
		if err != nil {
			return err
		}
	}
	return nil
}

// gitFolders returns the folders in which the cleanup asks git: the project, each
// entry of worktrees/ with a file, and the repositories of the records.
func (c *cleanup) gitFolders(p *plan) []string {
	var folders []string
	if p.root != nil && hasGit(c.project.Root) {
		folders = append(folders, c.project.Root)
	}
	for _, e := range p.worktrees {
		if e.isDir() && e.holdsFile() {
			folders = append(folders, c.task.abs(e.path))
		}
	}
	for _, r := range p.recorded {
		info, err := os.Stat(r.repository)
		if err == nil && info.IsDir() {
			folders = append(folders, r.repository)
		}
	}
	return folders
}

// repositories returns the repositories of the task.
func (c *cleanup) repositories(p *plan) ([]*repository, error) {
	var repos []*repository
	for _, dir := range c.gitFolders(p) {
		common, err := c.commonOf(p, dir)
		if errors.Is(err, exec.ErrNotFound) {
			return nil, refusalf(ruleNoGit, "git is not on PATH")
		}
		known := slices.ContainsFunc(repos, func(r *repository) bool { return r.common == common })
		if err == nil && common != "" && !known {
			var repo *repository
			repo, err = c.repositoryOf(common)
			repos = append(repos, repo)
		}
		err = p.collect(err)
		if err != nil {
			return nil, err
		}
	}
	return repos, nil
}

// hasGit reports whether dir or a folder above it has an entry .git.
func hasGit(dir string) bool {
	for {
		if !lacksGit(dir) {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

// commonOf returns the git folder of the repository of the folder dir, or "" for
// an entry of worktrees/ that is in no repository.
func (c *cleanup) commonOf(p *plan, dir string) (string, error) {
	out, err := c.git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err == nil {
		return resolved(line(out)), nil
	}
	if filepath.Dir(dir) == c.worktreesPath() && lacksGit(dir) && !errors.Is(err, exec.ErrNotFound) {
		return "", nil // checkUnknown refuses the folder
	}
	p.broken = append(p.broken, dir)
	return "", err
}

// lacksGit reports whether dir has no entry .git.
func lacksGit(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, dotGit))
	return err != nil
}

// repositoryOf returns the repository with the git folder common.
func (c *cleanup) repositoryOf(common string) (*repository, error) {
	repo := &repository{common: common, dir: common}
	var err error
	repo.listed, err = c.listTrees(repo)
	if len(repo.listed) > 0 {
		info, statErr := os.Stat(repo.listed[0].path)
		if statErr == nil && info.IsDir() {
			repo.dir = repo.listed[0].path
		}
	}
	return repo, err
}

// listTrees returns the worktrees that git knows.
func (c *cleanup) listTrees(repo *repository) ([]listedTree, error) {
	out, err := c.git(repo.dir, worktreeWord, "list", "--porcelain", nulEnds)
	if err != nil {
		return nil, err
	}
	var list []listedTree
	for _, part := range parts(out) {
		key, value, _ := strings.Cut(part, " ")
		if key == worktreeWord {
			list = append(list, listedTree{path: resolved(value)})
		}
		if len(list) == 0 {
			continue
		}
		last := &list[len(list)-1]
		switch key {
		case "HEAD":
			last.commit = value
		case branchWord:
			last.ref = value
		case "locked":
			last.locked, last.reason = true, value
		default:
		}
	}
	return list, nil
}

func (c *cleanup) worktreesPath() string { return filepath.Join(c.path, taskfile.WorktreesDir) }

// linked returns the worktrees of the repository but the main checkout.
func (r *repository) linked() []listedTree { return r.listed[min(1, len(r.listed)):] }

// placeTrees finds the worktrees of the repository in worktrees/.
func (c *cleanup) placeTrees(p *plan, repo *repository) {
	for _, listed := range repo.linked() {
		if filepath.Dir(listed.path) != c.worktreesPath() {
			continue
		}
		t := &tree{listedTree: listed, repo: repo, name: filepath.Base(listed.path)}
		for _, e := range p.worktrees {
			if e.name == t.name && e.isDir() {
				t.entry, t.full = e, e.holdsFile()
			}
		}
		p.trees = append(p.trees, t)
	}
	slices.SortFunc(p.trees, func(a, b *tree) int { return strings.Compare(a.name, b.name) })
}

// checkUnknown refuses each entry of worktrees/ with a file that is no
// worktree, and each worktree in another place of the task folder. A .git file
// shows one of a repository that the cleanup does not know.
func (c *cleanup) checkUnknown(p *plan, repos []*repository) {
	for _, e := range p.notTrees() {
		path := c.task.abs(e.path)
		if !e.holdsFile() || slices.Contains(p.broken, path) {
			continue
		}
		text := "%s is no worktree that git knows"
		if e.isDir() && lacksGit(path) {
			text = noDotGit
		}
		p.refusef(ruleNoWorktree, text, path)
	}
	var outside []string
	for _, r := range repos {
		for _, listed := range r.linked() {
			if library.Within(c.path, listed.path) && filepath.Dir(listed.path) != c.worktreesPath() {
				outside = append(outside, listed.path)
			}
		}
	}
	p.root.walk(func(e *entry) {
		if e.name == dotGit && !e.isDir() {
			outside = append(outside, filepath.Dir(c.task.abs(e.path)))
		}
	})
	slices.Sort(outside)
	for _, path := range slices.Compact(outside) {
		p.refusef(ruleOutside, "%s is a worktree outside worktrees/", path)
	}
}

// checkRepository checks the branch and the worktrees of one repository. It asks
// the remote only when there is a commit to prove.
func (c *cleanup) checkRepository(p *plan, repo *repository) error {
	b, err := c.findBranch(p, repo)
	if err != nil {
		return err
	}
	var trees []*tree
	for _, t := range p.trees {
		if t.repo == repo {
			trees = append(trees, t)
		}
	}
	if b == nil && len(trees) == 0 {
		return nil
	}
	err = c.askRemote(repo)
	if c.opts.KeepBranch && isNoLanding(err) {
		// A branch that stays needs no landing.
		err = nil
	}
	repo.asked = err == nil
	err = p.collect(err)
	if err != nil {
		return err
	}
	for _, t := range trees {
		err = p.collect(c.checkTree(p, t))
		if err != nil {
			return err
		}
	}
	if b == nil || !repo.asked {
		return nil
	}
	return c.checkBranch(p, b)
}

// findBranch returns the branch of the task, or nil when there is none. Without
// a task folder, only a branch that a record names, and that was not kept, is of
// the task.
func (c *cleanup) findBranch(p *plan, repo *repository) (*branch, error) {
	if p.root == nil && !p.namesBranch(repo.common) {
		return nil, nil //nolint:nilnil // the doc comment says what nil means
	}
	target, err := c.symbolic(repo)
	if err != nil {
		return nil, err
	}
	if target != "" {
		p.refusef(ruleSymbolic, "%s in %s is only a name for %s", c.branchName(), repo.dir, target)
		return nil, nil //nolint:nilnil // the refusal says it
	}
	out, err := c.git(repo.dir, "rev-parse", "--verify", "-q", branchPrefix+c.branchName())
	if saysNo(err) {
		return nil, nil //nolint:nilnil // the doc comment says what nil means
	}
	return &branch{repo: repo, commit: line(out)}, err
}

// symbolic returns the ref that the branch of the task is a name for, or "".
func (c *cleanup) symbolic(repo *repository) (string, error) {
	out, err := c.git(repo.dir, "symbolic-ref", "-q", branchPrefix+c.branchName())
	if saysNo(err) {
		return "", nil
	}
	return line(out), err
}

// isNoLanding reports whether err says that there is no remote or no default
// branch. It is false when the remote did not answer.
func isNoLanding(err error) bool {
	refused, ok := errors.AsType[*RefusedError](err)
	return ok && refused != nil && slices.ContainsFunc(refused.Refusals, func(r Refusal) bool {
		return r.Rule == ruleNoRemote || r.Rule == ruleNoDefault
	})
}

// askRemote fetches the default branch of the remote. It refuses a repository
// with no such branch, and a remote that does not answer.
func (c *cleanup) askRemote(repo *repository) error {
	out, err := c.git(repo.dir, "remote")
	if err != nil {
		return err
	}
	remotes := strings.Fields(out)
	remote := origin
	if !slices.Contains(remotes, origin) {
		if len(remotes) != 1 {
			return refusalf(ruleNoRemote, "%s has no remote origin", repo.dir)
		}
		remote = remotes[0]
	}
	out, err = c.git(repo.dir, "ls-remote", "--symref", remote, "HEAD")
	if err != nil {
		return noFetch(repo, remote, err)
	}
	named, found := strings.CutPrefix(out, "ref: "+branchPrefix)
	if !found {
		return refusalf(ruleNoDefault, "the remote %s of %s names no default branch", remote, repo.dir)
	}
	ref, _, _ := strings.Cut(named, "\t")
	repo.remote, repo.main = remote, ref
	_, err = c.git(repo.dir, "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", "--no-auto-maintenance",
		"--no-recurse-submodules", remote, "+"+branchPrefix+ref+":"+repo.tracking())
	if err != nil {
		return noFetch(repo, remote, err)
	}
	return nil
}

// noFetch returns the refusal of a remote of repo that did not answer with err.
func noFetch(repo *repository, remote string, err error) error {
	failed, ok := errors.AsType[*gitError](err)
	if !ok || failed == nil {
		return err
	}
	return refusalf(ruleNoFetch, "cannot fetch from the remote %s of %s: %v", remote, repo.dir, plain(failed.cause()))
}

// landed reports whether the commit is in the default branch of the remote.
func (c *cleanup) landed(repo *repository, commit string) (bool, error) {
	if repo.remote == "" {
		return false, nil
	}
	_, err := c.git(repo.dir, "merge-base", "--is-ancestor", commit, repo.tracking())
	if saysNo(err) {
		return false, nil
	}
	return err == nil, err
}

// holder returns a name of the ref that holds the commit, or "". A branch of the
// task that goes has only commits that landed.
func (c *cleanup) holder(repo *repository, commit string) (string, error) {
	in, err := c.landed(repo, commit)
	if err != nil {
		return "", err
	}
	if in {
		return repo.landing(), nil
	}
	out, err := c.git(repo.dir, "for-each-ref", "--count=1", "--format=%(refname:short)", "--contains", commit,
		branchPrefix, "refs/tags/", remotePrefix)
	return line(out), err
}

// checkBranch decides whether the branch goes, and refuses a loss.
func (c *cleanup) checkBranch(p *plan, b *branch) error {
	in, err := c.landed(b.repo, b.commit)
	if err != nil {
		return err
	}
	if !in && !c.opts.KeepBranch {
		return c.refuseCommits(p, b)
	}
	b.kept = !in
	p.branches = append(p.branches, b)
	if b.kept {
		return nil
	}
	if path := c.usedIn(b.repo.listed); path != "" {
		p.refusef(ruleInUse, "%s is in use in %s", c.branchName(), path)
	}
	return nil
}

// usedIn returns the worktree outside the task folder that has the branch of the
// task, or "".
func (c *cleanup) usedIn(listed []listedTree) string {
	for _, t := range listed {
		if t.ref == branchPrefix+c.branchName() && !library.Within(c.path, t.path) {
			return t.path
		}
	}
	return ""
}

// refuseCommits refuses a branch with commits that did not land.
func (c *cleanup) refuseCommits(p *plan, b *branch) error {
	out, err := c.git(b.repo.dir, "log", nulEnds, "--format=%h %s", b.commit, "^"+b.repo.tracking())
	if err != nil {
		return err
	}
	commits := parts(out)
	p.refusef(ruleNotLanded, "%s in %s has %d commits that are not in %s: %v",
		c.branchName(), b.repo.dir, len(commits), b.repo.landing(), some(commits))
	return nil
}

// some is a list of names of which the text has the first ones and the count.
type some []string

func (s some) String() string {
	shown := make([]string, 0, maxListed)
	for _, name := range s[:min(len(s), maxListed)] {
		shown = append(shown, quote(name))
	}
	text := strings.Join(shown, ", ")
	if more := len(s) - len(shown); more > 0 {
		text += ", and " + strconv.Itoa(more) + " more"
	}
	return text
}

// plain is a text that refusef does not quote.
type plain string
