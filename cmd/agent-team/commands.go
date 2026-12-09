// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/session"
)

// Command and flag names.
const (
	nameLock     = "lock"
	nameUpdate   = "update"
	nameFetch    = "fetch"
	nameValidate = "validate"
	nameBuild    = "build"
	nameExplain  = "explain"
	nameVersion  = "version"

	flagTeam        = "team"
	flagSessionFile = "session-file"
	flagID          = "id"
	flagMember      = "member"
)

// Errors that the commands return.
var (
	errUnexpectedArg = errors.New("unexpected argument")
	errMemberNeeded  = errors.New("--member is required")
	errNoMember      = errors.New("no such member")
)

// usageError is an error in the command line. run prints the usage line of
// the command and exits with code 2.
type usageError struct{ err error }

func (u *usageError) Error() string { return u.err.Error() }
func (u *usageError) Unwrap() error { return u.err }

// call holds the parsed command line and the streams of one command.
type call struct {
	ctx            context.Context //nolint:containedctx // a call lives for one command
	stdout, stderr io.Writer
	env            environment

	team, sessionFile, id, member string
	rest                          []string
}

// spec describes one command.
type spec struct {
	synopsis   string
	flags      []string
	positional bool
	run        func(c *call) error
}

// specs returns the commands other than version, by name.
func specs() map[string]spec {
	return map[string]spec{
		nameLock:     {synopsis: nameLock, run: cmdLock},
		nameUpdate:   {synopsis: "update [name...]", positional: true, run: cmdUpdate},
		nameFetch:    {synopsis: nameFetch, run: cmdFetch},
		nameValidate: {synopsis: "validate [--team T]", flags: []string{flagTeam}, run: cmdValidate},
		nameBuild: {
			synopsis: "build [--team T] [--session-file F] [--id ID]",
			flags:    []string{flagTeam, flagSessionFile, flagID}, run: cmdBuild,
		},
		nameExplain: {
			synopsis: "explain [--team T] --member M",
			flags:    []string{flagTeam, flagMember}, run: cmdExplain,
		},
	}
}

// parse reads the flags and arguments of the command.
func (s spec) parse(args []string) (*call, error) {
	c := &call{}
	fs := flag.NewFlagSet("agent-team", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	targets := map[string]*string{
		flagTeam: &c.team, flagSessionFile: &c.sessionFile, flagID: &c.id, flagMember: &c.member,
	}
	for _, n := range s.flags {
		fs.StringVar(targets[n], n, "", "")
	}
	err := fs.Parse(args)
	if err != nil {
		return nil, &usageError{err}
	}
	c.rest = fs.Args()
	if len(c.rest) > 0 && !s.positional {
		return nil, &usageError{fmt.Errorf("%w %q", errUnexpectedArg, c.rest[0])}
	}
	return c, nil
}

// findProject finds the project and the cache folder.
func (e environment) findProject() (*project.Project, string, error) {
	dir := e.dir
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, "", fmt.Errorf("working folder: %w", err)
		}
		dir = wd
	}
	p, err := project.Find(dir)
	if err != nil {
		return nil, "", fmt.Errorf("project: %w", err)
	}
	cache := e.cacheDir
	if cache == "" {
		cache, err = library.CacheDir()
		if err != nil {
			return nil, "", fmt.Errorf("cache folder: %w", err)
		}
	}
	return p, cache, nil
}

// readLock reads the lock file of p.
func readLock(p *project.Project) (*project.Lock, error) {
	l, err := project.ReadLock(p)
	if err != nil {
		return nil, fmt.Errorf("lock: %w", err)
	}
	return l, nil
}

// open finds the project, reads its required lock and opens the environment.
func (e environment) open(ctx context.Context) (*resolve.Env, error) {
	p, cache, err := e.findProject()
	if err != nil {
		return nil, err
	}
	l, err := readLock(p)
	if err != nil {
		return nil, err
	}
	env, err := resolve.Open(ctx, p, l, cache)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	return env, nil
}

// sessionVars returns the variables of a session that is not written.
func sessionVars(p *project.Project, id string) resolve.Vars {
	return resolve.Vars{SessionID: id, SessionDir: filepath.Join(p.Dir, "sessions", id)}
}

// writeLock writes the lock of res and then the warnings of res to stderr.
func (c *call) writeLock(p *project.Project, res *locking.Result) error {
	err := project.WriteLock(p, res.Lock)
	if err != nil {
		return fmt.Errorf("write lock: %w", err)
	}
	for _, w := range res.Warnings {
		emit(c.stderr, 0, w+"\n")
	}
	return nil
}

func cmdLock(c *call) error {
	p, cache, err := c.env.findProject()
	if err != nil {
		return err
	}
	old, err := project.ReadLock(p)
	if err != nil && !errors.Is(err, project.ErrNoLock) {
		return fmt.Errorf("lock: %w", err)
	}
	res, err := locking.Lock(c.ctx, p, old, cache)
	if err != nil {
		return fmt.Errorf("lock: %w", err)
	}
	return c.writeLock(p, res)
}

func cmdUpdate(c *call) error {
	p, cache, err := c.env.findProject()
	if err != nil {
		return err
	}
	old, err := readLock(p)
	if err != nil {
		return err
	}
	res, err := locking.Update(c.ctx, p, old, cache, c.rest)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	err = c.writeLock(p, res)
	if err != nil {
		return err
	}
	env, err := resolve.Open(c.ctx, p, res.Lock, cache)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	failed := false
	for _, ref := range env.Teams() {
		_, err = env.Team(ref, "", sessionVars(p, nameValidate))
		if err != nil {
			failed = true
			emit(c.stderr, 0, fmt.Sprintf("%s: %v\n", ref, err))
		}
	}
	if failed {
		return errReported
	}
	return nil
}

func cmdFetch(c *call) error {
	p, cache, err := c.env.findProject()
	if err != nil {
		return err
	}
	l, err := readLock(p)
	if err != nil {
		return err
	}
	items := make([]gitcache.Item, 0, len(l.Libraries))
	for _, lib := range l.Libraries {
		items = append(items, gitcache.Item{Name: lib.Name, Git: lib.Git, Commit: lib.Commit})
	}
	err = gitcache.Fetch(c.ctx, cache, items)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return nil
}

func cmdValidate(c *call) error {
	env, err := c.env.open(c.ctx)
	if err != nil {
		return err
	}
	t, err := env.Team(c.team, "", sessionVars(env.Project, nameValidate))
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return put(c.stdout, "ok "+t.Ref+"\n")
}

func cmdBuild(c *call) error {
	env, err := c.env.open(c.ctx)
	if err != nil {
		return err
	}
	file := c.sessionFile
	if file != "" && !filepath.IsAbs(file) {
		file = filepath.Join(c.env.dir, file)
	}
	dir, err := session.Build(c.ctx, env, session.Options{Team: c.team, SessionFile: file, ID: c.id})
	if err != nil {
		return fmt.Errorf("build: %w", err)
	}
	return put(c.stdout, dir+"\n")
}

func cmdExplain(c *call) error {
	if c.member == "" {
		return &usageError{errMemberNeeded}
	}
	env, err := c.env.open(c.ctx)
	if err != nil {
		return err
	}
	t, err := env.Team(c.team, "", sessionVars(env.Project, nameExplain))
	if err != nil {
		return fmt.Errorf("explain: %w", err)
	}
	for _, m := range t.Members {
		if m.Name != c.member {
			continue
		}
		persona, err := yaml.Marshal(m.Persona)
		if err != nil {
			return fmt.Errorf("explain: %w", err)
		}
		lines := []string{string(persona), "\nsources:\n"}
		for _, s := range m.Sources {
			name := s.Path
			if s.Library != "" {
				name = s.Library + ":" + s.Path
			}
			lines = append(lines, fmt.Sprintf("%s %s %s\n", name, s.Version, s.SHA256))
		}
		return put(c.stdout, strings.Join(lines, ""))
	}
	return fmt.Errorf("%w: %q in team %s", errNoMember, c.member, t.Ref)
}
