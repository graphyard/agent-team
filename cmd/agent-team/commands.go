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
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/locking"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/session"
	"github.com/graphyard/agent-team/internal/sources"
	"github.com/graphyard/agent-team/internal/taskclean"
	"github.com/graphyard/agent-team/internal/taskfile"
	"github.com/graphyard/agent-team/internal/teamcore"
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
	nameStart    = "start"
	nameStop     = "stop"
	nameHC       = "hc"
	nameStatus   = "status"
	// nameTask is the first word of the commands of two words.
	nameTask        = "task"
	nameTaskCheck   = nameTask + " check"
	nameTaskCleanup = nameTask + " cleanup"

	flagTeam        = "team"
	flagSessionFile = "session-file"
	flagID          = "id"
	flagMember      = "member"
	flagLanding     = "landing"
	flagApply       = "apply"
	flagKeepBranch  = "keep-branch"
	flagTask        = "task"
	flagHCPrefix    = "hc-prefix"
	flagPrintEnv    = "print-env"
)

// Errors that the commands return.
var (
	errUnexpectedArg = errors.New("unexpected argument")
	errMemberNeeded  = errors.New("--member is required")
	errNoMember      = errors.New("no such member")
	errFolderNeeded  = errors.New("a task folder is required")
	errFileHasSlash  = errors.New("a <file> is the name of a task file, with no /: the command finds its folder")
	errFlagAfter     = errors.New("a flag goes before the task folder")
	errLandingFile   = errors.New("--landing takes no <file>")
	errOneSession    = errors.New("give one session folder, after the flags")
	errHCArgs        = errors.New("give the arguments of hc after --")
	errEnvArgs       = errors.New("--print-env takes no arguments of hc")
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
	task, hcPrefix                string
	rest                          []string
	landing, apply, keepBranch    bool
	printEnv                      bool
	// passed holds the arguments after the first "--" of a spec with passes.
	passed []string
}

// spec describes one command.
type spec struct {
	synopsis   string
	flags      []string
	positional bool
	// passes tells that the arguments after the first "--" go to another
	// program.
	passes bool
	run    func(c *call) error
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
		nameStart: {
			synopsis: "start [--task F] [--hc-prefix P] <session>",
			flags:    []string{flagTask, flagHCPrefix}, positional: true, run: cmdStart,
		},
		nameStop:   {synopsis: "stop [<session>]", positional: true, run: cmdStop},
		nameStatus: {synopsis: "status [<session>]", positional: true, run: cmdStatus},
		nameHC: {
			synopsis: "hc [--print-env] [<session>] [-- <args>]",
			flags:    []string{flagPrintEnv}, positional: true, passes: true, run: cmdHC,
		},
		nameTaskCheck: {
			synopsis: nameTaskCheck + " [--landing] <task folder> [<file>...]",
			flags:    []string{flagLanding}, positional: true, run: cmdTaskCheck,
		},
		nameTaskCleanup: {
			synopsis: nameTaskCleanup + " [--apply] [--keep-branch] <task folder>",
			flags:    []string{flagApply, flagKeepBranch}, positional: true, run: cmdTaskCleanup,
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
		flagTask: &c.task, flagHCPrefix: &c.hcPrefix,
	}
	switches := map[string]*bool{
		flagLanding: &c.landing, flagApply: &c.apply, flagKeepBranch: &c.keepBranch, flagPrintEnv: &c.printEnv,
	}
	for _, n := range s.flags {
		if target, isSwitch := switches[n]; isSwitch {
			fs.BoolVar(target, n, false, "")
		} else {
			fs.StringVar(targets[n], n, "", "")
		}
	}
	// The flag package drops a "--" that comes first, so the cut is before it.
	if i := slices.Index(args, "--"); s.passes && i >= 0 {
		args, c.passed = args[:i], args[i+1:]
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

// startDir returns the folder where the search for the project starts.
func (e environment) startDir() (string, error) {
	if e.dir != "" {
		return e.dir, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("working folder: %w", err)
	}
	return dir, nil
}

// project finds the project of the working folder.
func (e environment) project() (*project.Project, error) {
	dir, err := e.startDir()
	if err != nil {
		return nil, err
	}
	return project.Find(dir)
}

// findProject finds the project and returns it with the options of
// locking: the core library and the cache folder.
func (e environment) findProject() (*project.Project, locking.Options, error) {
	p, err := e.project()
	if err != nil {
		return nil, locking.Options{}, err
	}
	cache := e.cacheDir
	if cache == "" {
		cache, err = library.CacheDir()
		if err != nil {
			return nil, locking.Options{}, err
		}
	}
	return p, locking.Options{Core: e.core, Fetcher: sources.Fetcher{CacheDir: cache}}, nil
}

// readLock reads the lock file of p.
func readLock(p *project.Project) (*project.Lock, error) {
	l, err := project.ReadLock(p)
	if err != nil {
		return nil, err
	}
	return l, nil
}

// opener opens the environment of a project: [resolve.Open] or
// [resolve.OpenNoFetch].
type opener func(context.Context, *project.Project, *project.Lock, locking.Options) (*resolve.Env, error)

// open finds the project, reads its required lock and opens the environment
// with openEnv.
func (e environment) open(ctx context.Context, openEnv opener) (*resolve.Env, error) {
	p, o, err := e.findProject()
	if err != nil {
		return nil, err
	}
	l, err := readLock(p)
	if err != nil {
		return nil, err
	}
	return openEnv(ctx, p, l, o)
}

// warn writes the warnings of res to stderr.
func (c *call) warn(res *locking.Result) {
	for _, w := range res.Warnings {
		emit(c.stderr, 0, w+"\n")
	}
}

// writeLock writes .gitignore in the project folder and the lock of res, and
// then prints the moves of res to stdout.
func (c *call) writeLock(p *project.Project, res *locking.Result) error {
	err := project.WriteGitignore(p)
	if err != nil {
		return err
	}
	err = project.WriteLock(p, res.Lock)
	if err != nil {
		return err
	}
	return c.printMoves(res)
}

// printMoves writes each move of res to stdout, one line each.
func (c *call) printMoves(res *locking.Result) error {
	for _, m := range res.Moves {
		err := put(c.stdout, fmt.Sprintln(m))
		if err != nil {
			return err
		}
	}
	return nil
}

func cmdLock(c *call) error {
	p, o, err := c.env.findProject()
	if err != nil {
		return err
	}
	old, err := project.ReadLock(p)
	if err != nil && !errors.Is(err, project.ErrNoLock) {
		return err
	}
	res, err := locking.Lock(c.ctx, p, old, o)
	if err != nil {
		return err
	}
	c.warn(res)
	return c.writeLock(p, res)
}

func cmdUpdate(c *call) error {
	p, o, err := c.env.findProject()
	if err != nil {
		return err
	}
	old, err := readLock(p)
	if err != nil {
		return err
	}
	res, err := locking.Update(c.ctx, p, old, o, c.rest)
	if err != nil {
		return err
	}
	c.warn(res)
	// Each team is checked against the new lock before it is written, so a
	// team that fails keeps the old lock file.
	env, err := resolve.OpenNoFetch(c.ctx, p, res.Lock, o)
	if err != nil {
		return err
	}
	failed := false
	for _, ref := range env.Teams() {
		_, err = env.Team(ref, "", resolve.PlaceholderVars())
		if err != nil {
			failed = true
			emit(c.stderr, 0, fmt.Sprintf("%s: %v\n", ref, err))
		}
	}
	if failed {
		emit(c.stderr, 0, "agent-team: lock file not changed\n")
		return &exitError{exitFailure}
	}
	return c.writeLock(p, res)
}

func cmdFetch(c *call) error {
	p, o, err := c.env.findProject()
	if err != nil {
		return err
	}
	l, err := readLock(p)
	if err != nil {
		return err
	}
	return locking.Fetch(c.ctx, p, l, o)
}

func cmdValidate(c *call) error {
	env, err := c.env.open(c.ctx, resolve.OpenNoFetch)
	if err != nil {
		return err
	}
	t, err := env.Team(c.team, "", resolve.PlaceholderVars())
	if err != nil {
		return err
	}
	_, err = resolve.TaskTemplates(env)
	if err != nil {
		return err
	}
	return put(c.stdout, "ok "+t.Ref+"\n")
}

// cmdTaskCheck checks the task files of a task folder against the templates in
// effect for the project, or with --landing its findings before a landing (section
// 10.1 of the design). It writes nothing.
func cmdTaskCheck(c *call) error {
	if len(c.rest) == 0 {
		return &usageError{errFolderNeeded}
	}
	folder, names := c.rest[0], c.rest[1:]
	if c.landing && len(names) > 0 {
		return &usageError{errLandingFile}
	}
	for _, name := range names {
		err := checkNoFlag(name)
		if err != nil {
			return err
		}
		if strings.ContainsRune(name, '/') {
			return &usageError{fmt.Errorf("%w: %q", errFileHasSlash, name)}
		}
	}
	folder = c.path(folder)
	env, err := c.env.open(c.ctx, resolve.OpenNoFetch)
	if err != nil {
		return err
	}
	found, err := resolve.TaskTemplates(env)
	if err != nil {
		return err
	}
	templates := make(map[string][]byte, len(found))
	for _, t := range found {
		templates[t.Name] = t.Data
	}
	var res *taskfile.Result
	if c.landing {
		res, err = taskfile.CheckLanding(folder, templates)
	} else {
		res, err = taskfile.Check(folder, names, templates)
	}
	if errors.Is(err, taskfile.ErrNoFiles) {
		return fmt.Errorf("%w in %s", err, folder)
	}
	if err != nil {
		return err
	}
	return c.printCheck(res)
}

// checkNoFlag refuses a flag among the arguments after the task folder. The flag
// package stops at the folder, so it does not see a later flag.
func checkNoFlag(arg string) error {
	if strings.HasPrefix(arg, "-") {
		return &usageError{fmt.Errorf("%w: %q", errFlagAfter, arg)}
	}
	return nil
}

// cmdTaskCleanup prints what the cleanup of a finished task does, and does it
// with --apply (section 10.2 of the design). It needs no lock file.
func cmdTaskCleanup(c *call) error {
	if len(c.rest) == 0 || c.rest[0] == "" {
		return &usageError{errFolderNeeded}
	}
	if len(c.rest) > 1 {
		err := checkNoFlag(c.rest[1])
		if err != nil {
			return err
		}
		return &usageError{fmt.Errorf("%w %q", errUnexpectedArg, c.rest[1])}
	}
	from, err := c.env.startDir()
	if err != nil {
		return err
	}
	data := c.env.dataDir
	if data == "" {
		data, err = library.DataDir()
		if err != nil {
			return err
		}
	}
	return taskclean.Run(c.ctx, c.stdout, taskclean.Options{
		Dir: c.rest[0], From: from, DataDir: data, Apply: c.apply, KeepBranch: c.keepBranch,
	})
}

// printCheck writes the notes and the problems of res to stderr, then the
// summary: to stdout when there is no problem, else to stderr.
func (c *call) printCheck(res *taskfile.Result) error {
	lines := make([]string, 0, len(res.Notes)+len(res.Problems))
	for _, n := range res.Notes {
		lines = append(lines, fmt.Sprintln(n))
	}
	for _, p := range res.Problems {
		lines = append(lines, fmt.Sprintln(p))
	}
	summary := fmt.Sprintf("checked %d files, %d problems\n", res.Checked, len(res.Problems))
	err := put(c.stderr, strings.Join(lines, ""))
	if err != nil {
		return err
	}
	if len(res.Problems) == 0 {
		return put(c.stdout, summary)
	}
	err = put(c.stderr, summary)
	if err != nil {
		return err
	}
	return &exitError{exitFailure}
}

func cmdBuild(c *call) error {
	env, err := c.env.open(c.ctx, resolve.Open)
	if err != nil {
		return err
	}
	dir, err := session.Build(c.ctx, env, session.Options{Team: c.team, SessionFile: c.path(c.sessionFile), ID: c.id})
	if err != nil {
		return err
	}
	return put(c.stdout, dir+"\n")
}

// path returns the path name of the command line, below the folder in which the
// command works. An empty name stays empty.
func (c *call) path(name string) string {
	if name == "" || filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(c.env.dir, name)
}

// host returns the system of the call with its streams.
func (c *call) host() *teamcore.Host {
	var h teamcore.Host
	if c.env.host != nil {
		h = *c.env.host
	}
	h.Stdout, h.Stderr = c.stdout, c.stderr
	return &h
}

// session returns the one session folder of the command line.
func (c *call) session() (string, error) {
	if len(c.rest) != 1 {
		return "", &usageError{errOneSession}
	}
	return c.path(c.rest[0]), nil
}

// sessionOrRunning returns the session folder of the command line, or the one of
// the team of the project that runs. For a folder that it found, it writes the
// line "session: <folder>" to say.
func (c *call) sessionOrRunning(say io.Writer) (string, error) {
	if len(c.rest) > 0 {
		return c.session()
	}
	p, err := c.env.project()
	if err != nil {
		return "", err
	}
	dir, err := c.host().RunningTeam(p.Root)
	if err != nil {
		return "", err
	}
	return dir, put(say, fmt.Sprintln("session:", dir))
}

func cmdStart(c *call) error {
	dir, err := c.session()
	if err != nil {
		return err
	}
	return c.host().Start(c.ctx, dir, teamcore.StartOptions{Prefix: c.hcPrefix, TaskFile: c.path(c.task)})
}

func cmdStop(c *call) error {
	dir, err := c.sessionOrRunning(c.stdout)
	if err != nil {
		return err
	}
	return c.host().Stop(c.ctx, dir)
}

func cmdStatus(c *call) error {
	dir, err := c.sessionOrRunning(c.stdout)
	if err != nil {
		return err
	}
	return c.host().Status(c.ctx, dir)
}

// cmdHC runs hc on the core of a session and ends with its exit code, or prints
// the environment for it.
func cmdHC(c *call) error {
	switch {
	case c.printEnv && len(c.passed) > 0:
		return &usageError{errEnvArgs}
	case !c.printEnv && len(c.passed) == 0:
		return &usageError{errHCArgs}
	default:
	}
	// The output can go into a program, so it has no line about the session.
	dir, err := c.sessionOrRunning(io.Discard)
	if err != nil {
		return err
	}
	if c.printEnv {
		return c.host().PrintEnv(dir)
	}
	code, err := c.host().HC(c.ctx, dir, c.passed)
	if err != nil {
		return err
	}
	if code != 0 {
		return &exitError{code}
	}
	return nil
}

func cmdExplain(c *call) error {
	if c.member == "" {
		return &usageError{errMemberNeeded}
	}
	env, err := c.env.open(c.ctx, resolve.OpenNoFetch)
	if err != nil {
		return err
	}
	vars := resolve.PlaceholderVars()
	t, err := env.Team(c.team, "", vars)
	if err != nil {
		return err
	}
	for _, m := range t.Members {
		if m.Name != c.member {
			continue
		}
		// The placeholder session folder, so that a rule for the session
		// folder shows {{session.dir}}. explain prints no Args, so it gives
		// no MemberDir.
		paths := claude.Paths{SessionDir: vars.SessionDir, Root: env.Project.Root, WorkRoot: t.WorkRoot}
		out, err := claude.Map(m, paths)
		if err != nil {
			return err
		}
		persona, perr := yaml.Marshal(m.Persona)
		effective, eerr := yaml.Marshal(map[string]any{"effective": out.Effective})
		err = errors.Join(perr, eerr)
		if err != nil {
			return fmt.Errorf("encode persona: %w", err)
		}
		lines := []string{fmt.Sprintf("%s\n%s\nsources:\n", persona, effective)}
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
