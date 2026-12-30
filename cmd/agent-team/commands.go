// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/judge"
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
	nameInit     = "init"
	nameLock     = "lock"
	nameUpdate   = "update"
	nameFetch    = "fetch"
	nameValidate = "validate"
	nameBuild    = "build"
	nameExplain  = "explain"
	nameHelp     = "help"
	nameVersion  = "version"
	nameStart    = "start"
	nameStop     = "stop"
	nameHC       = "hc"
	nameStatus   = "status"
	// nameTask and nameJudge are the first words of the commands of two words.
	nameTask        = "task"
	nameTaskCheck   = nameTask + " check"
	nameTaskCleanup = nameTask + " cleanup"
	nameJudge       = "judge"
	nameJudgeServe  = nameJudge + " serve"
	nameJudgeAsk    = nameJudge + " ask"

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
	flagParent      = "parent"
	flagClaude      = "claude"
)

// Errors that the commands return.
var (
	errUnexpectedArg = errors.New("unexpected argument")
	errUnknownFlag   = errors.New("unknown flag")
	errValueNeeded   = errors.New("needs a value")
	errNoValue       = errors.New("takes no value")
	errNoMember      = errors.New("no such member")
	errFolderNeeded  = errors.New("a task folder is required")
	errFileHasSlash  = errors.New("a <file> is the name of a task file, with no /: the command finds its folder")
	errLandingFile   = errors.New("--landing takes no <file>")
	errOneSession    = errors.New("give one session folder")
	errHCArgs        = errors.New("give the arguments of hc after --")
	errEnvArgs       = errors.New("--print-env takes no arguments of hc")
	errNotChanged    = errors.New("lock file not changed")
	errJudgeFolder   = errors.New("a judge folder is required")
	errParent        = errors.New("the flag --parent needs the number of a process")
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
	parent, claude                string
	rest                          []string
	landing, apply, keepBranch    bool
	printEnv                      bool
	// given holds the names of the flags of the command line.
	given []string
	// passed holds the arguments after the first "--" of a command with passes.
	passed []string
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
// [resolve.OpenNoPrepare].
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

// checkLock checks with the lock l each team, the default team of the project and the
// task file templates. It prints each failure, and then returns errNotChanged.
func (c *call) checkLock(p *project.Project, l *project.Lock, o locking.Options) error {
	env, err := resolve.OpenNoPrepare(c.ctx, p, l, o)
	if err != nil {
		return err
	}
	failed := map[string]bool{}
	fail := func(what string, err error) {
		failed[err.Error()] = true
		emit(c.stderr, 0, fmt.Sprintf("%s%v\n", what, err))
	}
	for _, ref := range env.Teams() {
		_, err = env.Team(ref, "", resolve.PlaceholderVars())
		if err != nil {
			fail(ref+": ", err)
		}
	}
	// A default team that is there is one of these teams, and has its line.
	_, err = env.Team("", "", resolve.PlaceholderVars())
	if err != nil && !failed[err.Error()] {
		fail("default_team: ", err)
	}
	_, err = resolve.TaskTemplates(env)
	if err != nil {
		fail("", err)
	}
	if len(failed) > 0 {
		return errNotChanged
	}
	return nil
}

// writeLock checks the lock of res, writes .gitignore in the project folder and the
// lock, and then prints the moves of res to stdout. When the check fails, it writes no
// file.
func (c *call) writeLock(p *project.Project, res *locking.Result, o locking.Options) error {
	c.warn(res)
	err := c.checkLock(p, res.Lock, o)
	if err != nil {
		return err
	}
	err = project.WriteGitignore(p)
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

// next names the next command on stderr. A write that returns an error changes no
// exit code, because the command itself has done its work. A pipe that nobody reads
// returns no error: the program keeps the default of Go for stderr, so the signal
// ends it.
func (c *call) next(command string) {
	emit(c.stderr, 0, fmt.Sprintln("Next: agent-team", command))
}

func cmdLock(c *call) error {
	err := c.lock()
	if err != nil {
		return err
	}
	c.next(nameBuild)
	return nil
}

// lock resolves what is new or changed in the project and writes the lock file.
func (c *call) lock() error {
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
	return c.writeLock(p, res, o)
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
	return c.writeLock(p, res, o)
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
	env, err := c.env.open(c.ctx, resolve.OpenNoPrepare)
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
	return put(c.stdout, fmt.Sprintln("ok", t.Ref))
}

// cmdTaskCheck checks the task files of a task folder against the templates in
// effect for the project, or with --landing its findings before a landing (section
// 10.1 of the design). It writes nothing in the project and in the task folder.
func cmdTaskCheck(c *call) error {
	if len(c.rest) == 0 {
		return &usageError{errFolderNeeded}
	}
	folder, names := c.rest[0], c.rest[1:]
	if c.landing && len(names) > 0 {
		return &usageError{errLandingFile}
	}
	for _, name := range names {
		if strings.ContainsRune(name, '/') {
			return &usageError{fmt.Errorf("%w: %q", errFileHasSlash, name)}
		}
	}
	folder = c.path(folder)
	env, err := c.env.open(c.ctx, resolve.OpenNoPrepare)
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

// cmdTaskCleanup prints what the cleanup of a finished task does, and does it
// with --apply (section 10.2 of the design). It needs no lock file.
func cmdTaskCleanup(c *call) error {
	if len(c.rest) == 0 || c.rest[0] == "" {
		return &usageError{errFolderNeeded}
	}
	if len(c.rest) > 1 {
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
	err = put(c.stdout, dir+"\n")
	if err != nil {
		return err
	}
	c.next(nameStart + " " + herdr.ShellQuote(dir))
	return nil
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

// listSessions returns the error of a start with no session folder. It has the
// list of the sessions of the project, and it is a usage error, because nothing
// started.
func (c *call) listSessions() error {
	p, err := c.env.project()
	if err != nil {
		return err
	}
	list, err := c.host().Sessions(p.Root)
	if err != nil {
		return err
	}
	return &usageError{fmt.Errorf("%w\n%s", errOneSession, list)}
}

func cmdStart(c *call) error {
	// "$dir" is an empty name in a shell that does not have the path of the session.
	if len(c.rest) == 0 || len(c.rest) == 1 && c.rest[0] == "" {
		return c.listSessions()
	}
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

// cmdExplain prints what the member of --member gets. With no --member, it prints
// the name of each member of the team.
func cmdExplain(c *call) error {
	if c.member == "" && slices.Contains(c.given, flagMember) {
		return &usageError{needsValue(flagMember)}
	}
	env, err := c.env.open(c.ctx, resolve.OpenNoPrepare)
	if err != nil {
		return err
	}
	vars := resolve.PlaceholderVars()
	t, err := env.Team(c.team, "", vars)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(t.Members))
	for _, m := range t.Members {
		names = append(names, m.Name)
	}
	if c.member == "" {
		return put(c.stdout, fmt.Sprintln(strings.Join(names, "\n")))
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
	return fmt.Errorf("%w: %q in team %s. Members: %s", errNoMember, c.member, t.Ref, sources.NameList(names))
}

// cmdJudgeServe makes the model calls of the loop guard for one member, until the
// member ends. The launch script of the member runs it.
func cmdJudgeServe(c *call) error {
	parent, err := strconv.Atoi(c.parent)
	if err != nil || parent < 1 {
		return &usageError{errParent}
	}
	if len(c.rest) == 0 {
		return &usageError{errJudgeFolder}
	}
	if len(c.rest) > 1 {
		return &usageError{fmt.Errorf("%w %q", errUnexpectedArg, c.rest[1])}
	}
	return judge.Serve(c.ctx, &judge.ServeOptions{
		Dir: c.rest[0], Claude: c.claude, Parent: parent, Environ: c.host().Environ, Log: c.stdout,
	})
}

// cmdJudgeAsk is the program claude of the hooks of a member. The script in the
// judge folder of the member runs it.
func cmdJudgeAsk(c *call) error {
	if len(c.rest) == 0 {
		return &usageError{errJudgeFolder}
	}
	h := c.host()
	return judge.Ask(&judge.AskOptions{
		Dir: c.rest[0], Args: c.rest[1:], Environ: h.Environ, Stdin: h.Stdin, Stdout: c.stdout, Stderr: c.stderr,
	})
}
