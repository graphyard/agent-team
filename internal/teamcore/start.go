// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/judge"
	"github.com/graphyard/agent-team/internal/session"
)

const (
	defaultPrefix = "agent-team-"
	// maxTask is the longest task in bytes: it is one argument of hc, and Linux
	// allows 128 KiB for one.
	maxTask = 100 << 10

	lockFile   = "run.lock"
	recordFile = "run.json"
	// recordSchema is the schema version of run.json.
	recordSchema = 1
)

// Errors of start and of the files of a run.
var (
	errPrefix      = errors.New("the prefix of the core name has only a-z, 0-9 and -")
	errTask        = errors.New("cannot use the task file")
	errNoHub       = errors.New("--task needs a hub: set messages.hub in the team, and build again")
	errLocked      = errors.New("another agent-team command has the session: wait for its end, or end it with ctrl+c")
	errServer      = errors.New("hc server start failed")
	errCameBack    = errors.New("terminals of an earlier start of this session came back")
	errOutput      = errors.New("the output of hc server start does not fit")
	errNotReady    = errors.New("members are not ready")
	errRecord      = errors.New("cannot use the record of the start")
	errNotStarted  = errors.New("the team did not start: run agent-team start")
	errInterrupted = errors.New("interrupted")
)

// StartOptions holds the options of [Host.Start]. The zero value starts with no
// task. A StartOptions is safe for concurrent reads.
type StartOptions struct {
	// Prefix starts the name of the core, before the session ID; "" is
	// "agent-team-".
	Prefix string
	// TaskFile is the file with the first message of the hub, or of the only
	// member; "" is no task.
	TaskFile string
}

// record is run.json: what the other commands need to know of a start.
type record struct {
	Schema int    `json:"schema"`
	Core   string `json:"core"`
	// Members holds the address of the terminal of each member that hc run
	// started. It is old for a member that somebody started again.
	Members map[string]string `json:"members"`
}

// connection is the way to the core of a session with hc.
type connection struct {
	*Host

	s    *session.Session
	core string   // core is the name of the core.
	hc   string   // hc is the path of the program.
	env  []string // env is the environment for hc, without the token.
	pid  int      // pid is the PID of the core.
}

// run is one start of a session.
type run struct {
	connection

	version string // version is the version of hc.
	// claudeVersion is the version of claude.
	claudeVersion string
	members       []*member
	attach        *member // attach is the member to attach to: the hub, or the first one.
	ended         bool    // ended tells that the core with this PID ended during the start.
}

// plan is what the checks of a start give.
type plan struct {
	claude string
	trust  []string
	vars   string // vars tells the user which variables the members get.
}

// Start starts the core of the session folder dir and each of its members, and
// waits until each one is ready for a message. The members log in with the
// token in CLAUDE_CODE_OAUTH_TOKEN, and use a Claude config of the session. On
// success it prints how to attach to the team and how to stop it.
//
// Start returns an error that matches [session.ErrFolder] for a dir that is no
// session. It also returns an error, before it starts the core, when the members
// would use another login, or when the core runs. It does not know whether the
// token is valid. The members get only listed
// variables of the caller and those of pass_env, also when their terminals have
// more, and Start prints their names. When a
// member is not ready after two minutes, or shows a dialog, Start prints its
// screen and returns an error. It never ends what it started, and it presses no
// key in a member. No text that it prints has the token. An end of ctx ends the
// wait. A nil ctx never ends.
func (h *Host) Start(ctx context.Context, dir string, o StartOptions) error {
	return h.masked(func(h *Host) error { return h.startTeam(orBackground(ctx), dir, o) })
}

// startTeam is Start with streams that mask the token.
func (h *Host) startTeam(ctx context.Context, dir string, o StartOptions) error {
	s, err := session.Open(dir)
	if err != nil {
		return err
	}
	task, err := readTask(o.TaskFile)
	if err != nil {
		return err
	}
	// The first check refuses before the lock writes a file. The second one uses
	// the session as it is after the lock.
	_, err = (&run{Host: h, s: s}).check(o.Prefix, task)
	if err != nil {
		return err
	}
	s, unlock, err := lock(s)
	if err != nil {
		return err
	}
	defer unlock()
	r := &run{Host: h, s: s}
	p, err := r.check(o.Prefix, task)
	if err != nil {
		return err
	}
	state, c, err := findCore(h.Proc, r.core, s.ConfigHome)
	if err == nil {
		err = c.refusal(state)
	}
	if errors.Is(err, errRuns) {
		return fmt.Errorf("%w\n%s", err, r.next())
	}
	if err != nil && !errors.Is(err, errNoProc) {
		return err
	}
	err = r.writeConfig(ctx, p.trust, p.claude)
	if err != nil {
		return err
	}
	err = r.checkLogin(ctx, p.claude, p.trust)
	if err != nil {
		return err
	}
	r.liftPauses()
	// The record comes before the core, so that stop and hc know the name of
	// the core also after a crash.
	err = r.record()
	if err != nil {
		return err
	}
	err = r.serve(ctx)
	if err != nil {
		return err
	}
	sayf(h.Stdout, "core %s (hc %s)\nClaude config %s\n%s", r.core, r.version, claudeConfigDir(s), p.vars)
	if r.runMembers(ctx) {
		r.wait(ctx)
	}
	return r.report(ctx)
}

// liftPauses removes the pause that a judge with no login left in the state of
// TokenEconomizer. Here the login is there, and no hook of the new members runs. A
// file that stays is no reason to stop.
func (r *run) liftPauses() {
	var done []string
	for i := range r.s.Members {
		home := r.s.Members[i].JudgeHome
		if slices.Contains(done, home) {
			continue
		}
		done = append(done, home)
		lifted, err := judge.Lift(home)
		if err != nil {
			sayf(r.Stderr, "the pause of the judge stays: %v\n", err)
		}
		if lifted {
			sayf(r.Stdout, "lifted the pause of the judge\n")
		}
	}
}

// check does each check that needs no lock, and fills r. It writes nothing and
// runs nothing.
func (r *run) check(prefix, task string) (*plan, error) {
	if prefix == "" {
		prefix = defaultPrefix
	}
	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(prefix) {
		return nil, fmt.Errorf("%w: %q", errPrefix, prefix)
	}
	r.core = prefix + r.s.ID
	err := checkToken(r.Environ, r.s)
	if err != nil {
		return nil, err
	}
	user, err := userConfig(r.Environ)
	if err != nil {
		return nil, err
	}
	p := &plan{}
	p.trust, err = realPaths(r.s.TrustPaths)
	if err != nil {
		return nil, err
	}
	err = r.order(task)
	if err != nil {
		return nil, err
	}
	program, _ := os.Executable() //nolint:errcheck // With no path, the members have no judge, and its log says it.
	env := membersEnv(r.Environ, r.s, r.core, user, program)
	r.env, p.vars = env.vars, env.text
	r.hc, err = r.find(progHC)
	if err != nil {
		return nil, err
	}
	p.claude, err = r.find(progClaude)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// readTask reads the task file; "" is no task.
func readTask(file string) (string, error) {
	if file == "" {
		return "", nil
	}
	data, err := os.ReadFile(file) //nolint:gosec // G304: the user names the file.
	if err != nil {
		return "", fmt.Errorf("%w: %w", errTask, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return "", fmt.Errorf("%w: %s is empty", errTask, file)
	}
	if len(data) > maxTask {
		return "", fmt.Errorf("%w: %s is larger than 100 KiB", errTask, file)
	}
	return string(data), nil
}

// order puts the members into the order of their start, with the hub last, and
// gives the task to the hub or to the only member.
func (r *run) order(task string) error {
	var hub *member
	for _, m := range r.s.Members {
		next := &member{Member: m}
		if m.Name == r.s.Hub {
			hub = next
			continue
		}
		r.members = append(r.members, next)
	}
	if hub != nil {
		r.members = append(r.members, hub)
		r.attach = hub
	} else {
		r.attach = r.members[0]
	}
	if task == "" {
		return nil
	}
	if hub == nil && len(r.members) == 1 {
		hub = r.members[0]
	}
	if hub == nil {
		return errNoHub
	}
	hub.task = task
	return nil
}

// lock takes the lock of the session s, and returns the session as it is then
// and the function that frees the lock. It does not wait. It reads the folder
// again, because the command that had the lock can have changed it. The function
// frees the lock itself and does not only close the file: a program that starts
// at the same time has a copy of the open file until its exec, and the copy
// would keep the lock.
func lock(s *session.Session) (*session.Session, func(), error) {
	f, err := os.OpenFile(filepath.Join(s.Dir, lockFile), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, filePerm)
	if err != nil {
		return nil, nil, fmt.Errorf("lock the session: %w", err)
	}
	fd := int(f.Fd())
	unlock := func() {
		_ = syscall.Flock(fd, syscall.LOCK_UN) //nolint:errcheck // The end of the process frees it too.
		_ = f.Close()                          //nolint:errcheck // Nothing was written.
	}
	err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		err = fmt.Errorf("%w: %s", errLocked, s.Dir)
	}
	if err != nil {
		unlock()
		return nil, nil, err
	}
	now, err := session.Open(s.Dir)
	if err != nil {
		unlock()
		return nil, nil, err
	}
	return now, unlock, nil
}

// serve starts the core, which gets the token and what the launch scripts of the
// members need. The exit code does not tell
// whether the core ran before, and the output names the host and not the core.
// So the process with the PID of the output must be ours, with no terminal.
func (r *run) serve(ctx context.Context) error {
	env := r.withToken()
	env = append(env, session.MemberEnv(env, r.s.PassEnv))
	a := r.ask(ctx, r.hc, env, cmdServer, "start")
	if a.code != 0 {
		err := fmt.Errorf("%w with exit code %d: %s", errServer, a.code, a.text())
		if strings.Contains(a.stderr, "too long") {
			err = fmt.Errorf("%w\nuse a shorter --hc-prefix, or build with a shorter --id", err)
		}
		return err
	}
	var doc struct {
		PID     *int   `json:"pid"`
		Live    *int   `json:"live"`
		Version string `json:"version"`
	}
	err := json.Unmarshal([]byte(a.stdout), &doc)
	if err != nil || doc.PID == nil || doc.Live == nil {
		return fmt.Errorf("%w: no pid or no live, from hc %s: %s", errOutput, doc.Version, a.text())
	}
	r.version, r.pid = doc.Version, *doc.PID
	state, c, err := findCore(r.Proc, r.core, r.s.ConfigHome)
	if err != nil && !errors.Is(err, errNoProc) {
		return err
	}
	if err == nil && (state != coreOurs || c.pid != *doc.PID) {
		return fmt.Errorf("%w: PID %d is not the core %s of this session", errOutput, *doc.PID, r.core)
	}
	if *doc.Live != 0 {
		return fmt.Errorf("%d %w, for example because the herdr app kept them. Stop the team and build a new session",
			*doc.Live, errCameBack)
	}
	return nil
}

// report prints each ready member and the ways to go on. For the members that
// are not ready it prints the reason and the screen, and returns an error.
// Members that stopped at the same screen for the same reason share one text.
func (r *run) report(ctx context.Context) error {
	ready, failed := "", 0
	var reasons sharedTexts
	for _, m := range r.members {
		if m.ready {
			ready += "ready " + m.Name + "\n"
			continue
		}
		failed++
		reasons.add(m.reason+"\n"+r.screen(ctx, m), m.Name)
	}
	for _, text := range reasons.texts {
		names, verb := reasons.names[text], "is"
		if len(names) > 1 {
			verb = "are"
		}
		sayf(r.Stderr, "%s %s not ready: %s", strings.Join(names, ", "), verb, text)
	}
	if failed == 0 {
		_, err := fmt.Fprint(r.Stdout, ready+
			"the token was not checked: a wrong or expired one shows at the first turn\n"+r.next()+"\n")
		if err != nil {
			return fmt.Errorf("print the result: %w", err)
		}
		return nil
	}
	sayf(r.Stdout, "%s", ready)
	if r.ended {
		sayf(r.Stderr, "the core %s ended during the start, and hc can have started an empty one. End it:\n%s\n",
			r.core, r.stopLine())
	} else {
		sayf(r.Stderr, "the core %s runs. Look at the member and answer it, or stop the team:\n%s\n", r.core, r.next())
	}
	return fmt.Errorf("%d of %d %w", failed, len(r.members), errNotReady)
}

// next returns the commands to attach to the team and to stop it. The address
// names one terminal, and an old terminal can have the name of the member too.
func (r *run) next() string {
	return fmt.Sprintf("attach (ctrl+\\ detaches): agent-team hc %s -- attach %s\n%s",
		herdr.ShellQuote(r.s.Dir), cmp.Or(r.attach.address, r.attach.Name), r.stopLine())
}

// stopLine returns the command to stop the team.
func (r *run) stopLine() string { return "stop: agent-team stop " + herdr.ShellQuote(r.s.Dir) }

// record writes run.json with the members that have an address.
func (r *run) record() error {
	addresses := map[string]string{}
	for _, m := range r.members {
		if m.address != "" {
			addresses[m.Name] = m.address
		}
	}
	return writeJSON(filepath.Join(r.s.Dir, recordFile), record{recordSchema, r.core, addresses})
}

// readRecord returns the record of the last start of s.
func readRecord(s *session.Session) (record, error) {
	file := filepath.Join(s.Dir, recordFile)
	data, err := os.ReadFile(file) //nolint:gosec // G304: a file of the session folder.
	if errors.Is(err, os.ErrNotExist) {
		return record{}, errNotStarted
	}
	if err != nil {
		return record{}, fmt.Errorf("%w: %w", errRecord, err)
	}
	var r record
	err = json.Unmarshal(data, &r)
	if err != nil || r.Schema != recordSchema || r.Core == "" {
		return record{}, fmt.Errorf("%w: %s has no schema %d with a core", errRecord, file, recordSchema)
	}
	return r, nil
}
