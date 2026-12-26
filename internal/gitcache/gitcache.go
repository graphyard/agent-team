// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package gitcache resolves git refs to commits and keeps a cache of library
// trees, one folder for each commit.
package gitcache

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"
)

const (
	// Kinds of ref that [Resolve] returns.
	kindCommit = "commit"
	kindTag    = "tag"
	kindBranch = "branch"

	dirPerm          = 0o750
	localKeyBytes    = 8 // 16 hex digits
	tempPrefix       = ".tmp-"
	tagPrefix        = "refs/tags/"
	headPrefix       = "refs/heads/"
	peeledSuffix     = "^{}"
	sep              = "/"
	endOpts          = "--"
	allowedProtocols = "file:git:http:https:ssh"
	hostGroup        = 1
	pathGroup        = 2
)

// ErrRefNotFound matches a [RefNotFoundError].
var ErrRefNotFound = errors.New("ref not found")

// ErrInvalid matches an [InvalidError].
var ErrInvalid = errors.New("invalid git URL or commit")

// RefNotFoundError reports that a repository has no tag, branch or commit
// named Ref. It matches [ErrRefNotFound]. It is safe for concurrent reads.
type RefNotFoundError struct {
	Ref, URL string
	// Commit is true when Ref is a full commit that no branch or tag of the
	// repository reaches, as [IsAncestor] reports it.
	Commit bool
}

// Error returns "ref <ref> not found in <url>". When Commit is false it adds
// " (use a tag, a branch, or a full 40-character commit)".
func (e *RefNotFoundError) Error() string {
	msg := "ref " + e.Ref + " not found in " + e.URL
	if e.Commit {
		return msg
	}
	return msg + " (use a tag, a branch, or a full 40-character commit)"
}

// Is reports whether target is [ErrRefNotFound].
func (*RefNotFoundError) Is(target error) bool { return target == ErrRefNotFound }

// InvalidError reports a git URL or a commit that cannot name a cache folder.
// Value is the bad URL or commit. It matches [ErrInvalid]. It is safe for
// concurrent reads.
type InvalidError struct {
	Value, Reason string
}

// Error returns the message of the error.
func (e *InvalidError) Error() string {
	return "gitcache: " + e.Reason + ": " + strconv.Quote(e.Value)
}

// Is reports whether target is [ErrInvalid].
func (*InvalidError) Is(target error) bool { return target == ErrInvalid }

var (
	commitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)
	scpRE    = regexp.MustCompile(`^(?:[^@/:]+@)?([^@/:]+):(.+)$`)
)

// Repo is the repository of a library of a project. The zero value names none. It is safe
// for concurrent reads.
type Repo struct {
	Git string // Git is the value of git: as the user wrote it.
	URL string // URL is what git gets: Git, or the absolute path that Git stands for.
}

// String returns Git, and behind it URL in parentheses when it is another text.
func (r Repo) String() string {
	if r.URL == r.Git {
		return r.Git
	}
	return r.Git + " (" + r.URL + ")"
}

// Locate returns the repository that gitURL names in a project with the folder root. A
// relative path counts from root with its links resolved, as git reads it in that folder.
// As in git, a name is a path when it has no colon, or a slash before the first one.
// Each other name stays as it is. An empty name, or one that starts with "-", returns an
// [*InvalidError]. A root that is not there, or a folder before a ".." that is not there,
// returns an error that matches [os.ErrNotExist]. It is safe for concurrent use.
func Locate(root, gitURL string) (Repo, error) {
	err := checkURL(gitURL)
	if err != nil {
		return Repo{}, err
	}
	first, _, colon := strings.Cut(gitURL, ":")
	if filepath.IsAbs(gitURL) || colon && !strings.Contains(first, sep) {
		return Repo{Git: gitURL, URL: gitURL}, nil
	}
	dir, err := filepath.EvalSymlinks(root)
	if err != nil {
		return Repo{}, fmt.Errorf("%s: folder of the project: %w", gitURL, err)
	}
	repo := Repo{Git: gitURL, URL: dir + sep + gitURL}
	// The parent of a link is the parent of its target, and Clean does not know the links.
	up := strings.LastIndex(repo.URL+sep, "/../")
	if up >= 0 {
		up += len("/..")
		dir, err = filepath.EvalSymlinks(repo.URL[:up])
		if err != nil {
			return Repo{}, fmt.Errorf("%s: %w", repo, err)
		}
		repo.URL = dir + repo.URL[up:]
	}
	repo.URL = filepath.Clean(repo.URL)
	return repo, nil
}

// Item is a library to put in the cache. Name is only for error messages. Git
// is the URL of the repository and Commit is the full 40-character hash. The
// zero value is not valid. It is safe for concurrent reads.
type Item struct {
	Name, Git, Commit string
}

// gitCommand makes a git command that never asks for a password on a terminal
// and that does not run the helper of a protocol such as ext::. Its
// environment comes from [childEnv].
func gitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // git is fixed; the caller gives the arguments
	cmd.Dir = dir
	cmd.Env = childEnv(os.Environ())

	return cmd
}

// Command makes a git command that runs in dir with the environment of the
// cache: it keeps only the GIT_ variables for authentication and transport,
// never asks for a password on a terminal, and allows only the protocols file,
// git, http, https and ssh. An empty dir runs git in the working folder. The
// caller adds to Env and runs the command. It is safe for concurrent use.
func Command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	return gitCommand(ctx, dir, args...)
}

// childEnv returns the environment of a git child process. It keeps each
// variable whose name does not start with GIT_, for example HOME,
// SSH_AUTH_SOCK and the proxy variables. Of the GIT_ variables it keeps only
// those for authentication and transport: GIT_ASKPASS, and the names that
// start with GIT_SSH, GIT_SSL_, GIT_PROXY_ or GIT_HTTP_. It drops every other
// GIT_ variable, for example GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE,
// GIT_OBJECT_DIRECTORY, GIT_COMMON_DIR, GIT_NAMESPACE, GIT_TEMPLATE_DIR and
// GIT_CONFIG*, so that git works only in the folder that the cache gives it.
// Then it appends GIT_TERMINAL_PROMPT=0 and GIT_ALLOW_PROTOCOL. A nil environ
// gives only these two variables.
func childEnv(environ []string) []string {
	var env []string

	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, "GIT_") || keepGitVar(name) {
			env = append(env, kv)
		}
	}

	return append(env, "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL="+allowedProtocols)
}

// keepGitVar reports whether the GIT_ variable name is for authentication or
// transport.
func keepGitVar(name string) bool {
	if name == "GIT_ASKPASS" {
		return true
	}

	for _, prefix := range []string{"GIT_SSH", "GIT_SSL_", "GIT_PROXY_", "GIT_HTTP_"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}

// runGit runs git and returns its standard output. A failure returns an error
// that holds the standard error output of git.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	return runCommand(gitCommand(ctx, dir, args...))
}

// runCommand runs the git command cmd and returns its standard output. A
// failure returns an error that holds the standard error output of git.
func runCommand(cmd *exec.Cmd) (string, error) {
	args := cmd.Args[1:]

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}

// Resolve turns ref into a commit. A full 40-character hash returns
// (ref, "commit") without network access. Otherwise Resolve runs
// git ls-remote on gitURL and returns the commit of the tag (kind "tag"; an
// annotated tag gives the commit that it points to), or else of the branch
// (kind "branch"). A URL that starts with "-" returns an
// [*InvalidError]. If nothing matches it returns a [*RefNotFoundError]. If git
// fails it returns an error with the output of git. It is safe for concurrent
// use.
func Resolve(
	ctx context.Context, gitURL, ref string,
) (commit, kind string, err error) { //nolint:nonamedreturns // the names document the results
	if IsCommit(ref) {
		return ref, kindCommit, nil
	}

	err = checkURL(gitURL)
	if err != nil {
		return "", "", err
	}

	out, err := runGit(ctx, "", "ls-remote", endOpts, gitURL,
		tagPrefix+ref, tagPrefix+ref+peeledSuffix, headPrefix+ref)
	if err != nil {
		return "", "", err
	}

	var tag, peeled, branch string

	for line := range strings.SplitSeq(out, "\n") {
		hash, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}

		switch name {
		case tagPrefix + ref + peeledSuffix:
			peeled = hash
		case tagPrefix + ref:
			tag = hash
		case headPrefix + ref:
			branch = hash
		default:
		}
	}

	switch {
	case peeled != "":
		return peeled, kindTag, nil
	case tag != "":
		return tag, kindTag, nil
	case branch != "":
		return branch, kindBranch, nil
	}

	return "", "", &RefNotFoundError{Ref: ref, URL: gitURL}
}

// IsCommit reports whether ref is a full 40-character commit hash in lowercase
// hex. It is safe for concurrent use.
func IsCommit(ref string) bool { return commitRE.MatchString(ref) }

// checkURL rejects an empty URL and a URL that git would read as an option.
func checkURL(gitURL string) error {
	switch {
	case gitURL == "":
		return &InvalidError{Value: gitURL, Reason: "empty git URL"}
	case strings.HasPrefix(gitURL, "-"):
		return &InvalidError{Value: gitURL, Reason: "git URL starts with a dash"}
	default:
		return nil
	}
}

// Key returns the cache key of a repository URL. The forms git@host:o/r,
// ssh://git@host/o/r and https://host/o/r, each with or without ".git", give
// host/o/r. A file:// URL or a local path gives local/ and the first 16 hex
// digits of the SHA-256 of its absolute path. An empty URL, or a URL whose key
// would leave the cache folder, or a URL that starts with "-", returns an [*InvalidError]. It is safe for
// concurrent use.
func Key(gitURL string) (string, error) {
	err := checkURL(gitURL)
	if err != nil {
		return "", err
	}

	if strings.Contains(gitURL, "://") {
		u, err := url.Parse(gitURL)
		if err != nil {
			return "", &InvalidError{Value: gitURL, Reason: err.Error()}
		}

		if u.Scheme == "file" {
			return localKey(u.Path)
		}

		return remoteKey(gitURL, u.Hostname(), u.Path)
	}

	m := scpRE.FindStringSubmatch(gitURL)
	if m != nil && !filepath.IsAbs(gitURL) {
		return remoteKey(gitURL, m[hostGroup], m[pathGroup])
	}

	return localKey(gitURL)
}

func localKey(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", &InvalidError{Value: path, Reason: err.Error()}
	}

	sum := sha256.Sum256([]byte(abs))

	return "local" + sep + hex.EncodeToString(sum[:localKeyBytes]), nil
}

func remoteKey(gitURL, host, path string) (string, error) {
	key := host + sep + strings.TrimSuffix(strings.Trim(path, sep), ".git")

	for part := range strings.SplitSeq(key, sep) {
		if part == "" || part == "." || part == ".." {
			return "", &InvalidError{Value: gitURL, Reason: "no cache key for URL"}
		}
	}

	return key, nil
}

// Path returns the cache folder of a commit: <cacheDir>/libs/<key>/<commit>.
// It returns the error of [Key], and an [*InvalidError] for a commit that is
// not a full 40-character hash. It is safe for concurrent use.
func Path(cacheDir, gitURL, commit string) (string, error) {
	key, err := Key(gitURL)
	if err != nil {
		return "", err
	}

	if !IsCommit(commit) {
		return "", &InvalidError{Value: commit, Reason: "not a full 40-character commit"}
	}

	return filepath.Join(cacheDir, "libs", filepath.Join(strings.Split(key, sep)...), commit), nil
}

// Fetch puts the tree of each item in the cache, in parallel. It skips an item
// whose folder exists. Otherwise it clones the repository into a temporary
// folder next to the target, checks out the commit, deletes .git and renames
// the folder into place. If another process placed the folder first, Fetch
// removes its own copy and succeeds. An error starts with the name of the item.
// A failed item leaves no folder at its path. A nil or empty items does
// nothing. It is safe for concurrent use.
func Fetch(ctx context.Context, cacheDir string, items []Item) error {
	g, ctx := errgroup.WithContext(ctx)

	for _, item := range items {
		g.Go(func() error {
			err := fetchOne(ctx, os.Environ(), cacheDir, item)
			if err != nil {
				return fmt.Errorf("%s: %w", item.Name, err)
			}

			return nil
		})
	}

	err := g.Wait()
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// exists reports whether path exists.
func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// fetchOne places the tree of item in the cache. environ is the environment
// of the git processes, os.Environ() outside tests.
func fetchOne(ctx context.Context, environ []string, cacheDir string, item Item) error {
	target, err := Path(cacheDir, item.Git, item.Commit)
	if err != nil {
		return err
	}

	if exists(target) {
		return nil
	}

	parent := filepath.Dir(target)

	err = os.MkdirAll(parent, dirPerm)
	if err != nil {
		return fmt.Errorf("create cache folder: %w", err)
	}

	tmp, err := os.MkdirTemp(parent, tempPrefix)
	if err != nil {
		return fmt.Errorf("create temporary folder: %w", err)
	}

	defer os.RemoveAll(tmp) //nolint:errcheck // the folder is already gone when the rename worked

	// The clone uses the network and keeps the configuration of the user, for
	// credentials and insteadOf. It writes no file of the work tree.
	clone := gitCommand(ctx, "", "clone", "--quiet", "--no-checkout", endOpts, item.Git, tmp)
	clone.Env = childEnv(environ)

	_, err = runCommand(clone)
	if err != nil {
		return err
	}

	// The checkout writes the files. It reads no system or global
	// configuration, so that the bytes in the cache do not depend on the
	// settings of the user, for example core.autocrlf.
	checkout := gitCommand(ctx, tmp, "-c", "core.autocrlf=false", "-c", "core.eol=lf",
		"checkout", "--quiet", "--detach", item.Commit)
	checkout.Env = append(childEnv(environ), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)

	_, err = runCommand(checkout)
	if err != nil {
		return err
	}

	err = os.RemoveAll(filepath.Join(tmp, ".git"))
	if err != nil {
		return fmt.Errorf("remove .git: %w", err)
	}

	err = os.Rename(tmp, target)
	if err != nil {
		if exists(target) {
			return nil // another fetch placed the folder first
		}

		return fmt.Errorf("place tree: %w", err)
	}

	return nil
}

// ListRefs reads the tags and the HEAD of the repository at gitURL with one
// git ls-remote call. tags maps each tag name to the commit that it points to;
// an annotated tag gives the commit that it peels to. head is the commit of
// HEAD, or empty when the repository has none. A URL that starts with "-"
// returns an [*InvalidError]. If git fails it returns an error with the output
// of git. It is safe for concurrent use.
func ListRefs(
	ctx context.Context, gitURL string,
) (tags map[string]string, head string, err error) { //nolint:nonamedreturns // the names document the results
	err = checkURL(gitURL)
	if err != nil {
		return nil, "", err
	}

	out, err := runGit(ctx, "", "ls-remote", endOpts, gitURL, "HEAD", tagPrefix+"*")
	if err != nil {
		return nil, "", err
	}

	tags = map[string]string{}
	peeled := map[string]string{}

	for line := range strings.SplitSeq(out, "\n") {
		hash, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}

		switch rest, isTag := strings.CutPrefix(name, tagPrefix); {
		case name == "HEAD":
			head = hash
		case !isTag:
		case strings.HasSuffix(rest, peeledSuffix):
			peeled[strings.TrimSuffix(rest, peeledSuffix)] = hash
		default:
			tags[rest] = hash
		}
	}

	maps.Copy(tags, peeled)

	return tags, head, nil
}

// IsAncestor reports whether the commit ancestor is the same as, or an
// ancestor of, the commit descendant in the repository at gitURL. Both are
// full 40-character hashes. It clones the history without file contents into a
// temporary folder and runs git merge-base --is-ancestor. A commit that is not
// a full hash returns an [*InvalidError]. A commit that no branch or tag of the
// repository reaches, for example after a reset of the branch, returns a
// [*RefNotFoundError] that matches [ErrRefNotFound], with Ref set to the
// commit and Commit set to true. It is safe for concurrent use.
func IsAncestor(ctx context.Context, gitURL, ancestor, descendant string) (bool, error) {
	err := checkURL(gitURL)
	if err != nil {
		return false, err
	}

	for _, c := range []string{ancestor, descendant} {
		if !IsCommit(c) {
			return false, &InvalidError{Value: c, Reason: "not a full 40-character commit"}
		}
	}

	tmp, err := os.MkdirTemp("", "agent-team-ancestor-")
	if err != nil {
		return false, fmt.Errorf("create temporary folder: %w", err)
	}

	defer os.RemoveAll(tmp) //nolint:errcheck // a leftover temporary folder is harmless

	_, err = runGit(ctx, "", "clone", "--quiet", "--bare", "--filter=blob:none", endOpts, gitURL, tmp)
	if err != nil {
		return false, err
	}

	// The clone has every commit that a ref reaches. A lookup of another
	// commit would start a fetch from the remote, so list them instead.
	out, err := runGit(ctx, tmp, "rev-list", "--all")
	if err != nil {
		return false, err
	}

	have := strings.Fields(out)
	for _, c := range []string{ancestor, descendant} {
		if !slices.Contains(have, c) {
			return false, &RefNotFoundError{Ref: c, URL: gitURL, Commit: true}
		}
	}

	cmd := gitCommand(ctx, tmp, "merge-base", "--is-ancestor", ancestor, descendant)

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	err = cmd.Run()

	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("git merge-base: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return true, nil
}
