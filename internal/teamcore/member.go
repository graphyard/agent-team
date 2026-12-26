// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/session"
)

const (
	// readyLimit is the longest wait for all members.
	readyLimit = 2 * time.Minute
	// readyPoll is the time between two looks at the members.
	readyPoll = 250 * time.Millisecond
	// wordsLimit is the time that an idle member gets to show the words of its
	// mode while the last line of its screen stays the same. A member showed
	// them after 2.1 seconds.
	wordsLimit = 10 * time.Second
	// stillTime is the time that the screen of a member with no task stands still
	// before the member is ready. Members stood still for up to 1.1 seconds
	// before an animation began (ADR 0056).
	stillTime = 1500 * time.Millisecond
	// settledAge is the age at which a member with no task is ready also when its
	// screen moves: hc accepted each message to an idle member that began at this
	// age. For a member that works, nobody measured it (ADR 0056).
	settledAge = 6 * time.Second

	// exitNotFound is the exit code of hc for a terminal that is not there.
	exitNotFound = 3
	// appClaude is the name with which Claude Code reports its status.
	appClaude = "claude-code"
	modeAuto  = "auto"

	cmdServer = "server"
	cmdRun    = "run"
)

// member is one member of a start.
type member struct {
	session.Member

	task    string // task is the first message, or "".
	address string // address names the terminal in each call after hc run.
	ready   bool
	reason  string // reason tells why the member is not ready; "" while start waits.
	status  string // status is the last status that hc gave, as JSON.
	// started is the time at which hc run came back. The terminal is older.
	started time.Time
	shown   steady // shown is the screen while the member goes on.
	// line is the last line of the screen of an idle member without the words of
	// its mode.
	line steady
}

// steady is a text that was the same in each look since the time since.
type steady struct {
	text  string
	since time.Time
}

// held returns for how long the text is the same, with text in this look.
func (s *steady) held(text string) time.Duration {
	if s.since.IsZero() || text != s.text {
		s.text, s.since = text, time.Now()
	}
	return time.Since(s.since)
}

// unseen begins the times of the texts again, after a look that saw no screen.
func (m *member) unseen() { m.shown, m.line = steady{}, steady{} }

// settled reports whether the screen of m stands still, with screen in this
// look, or the terminal is old enough. An empty screen says nothing. ADR 0056
// tells for which members hc then accepted a message.
func (m *member) settled(screen string) bool {
	still := m.shown.held(screen) >= stillTime && strings.TrimSpace(screen) != ""
	return still || time.Since(m.started) >= settledAge
}

// terminal holds the fields of hc get --json that start reads.
type terminal struct {
	State    string          `json:"state"`
	ExitCode *int            `json:"exit_code"`
	Status   json.RawMessage `json:"status"`
	// StatusMS and FinishedMS are times in milliseconds: of the last change of
	// the status, and of the end of the program.
	StatusMS   *int64 `json:"status_ms"`
	FinishedMS *int64 `json:"finished_ms"`
	Turn       *int   `json:"turn"` // Turn counts the turns of the program.
}

// terminals holds the fields of hc ls --json that status reads.
type terminals struct {
	Terminals []listedTerminal `json:"terminals"`
}

// listedTerminal is one terminal of a list. One with a plain shell has no Name.
type listedTerminal struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	State   string `json:"state"`
}

// status is the report of the program in a terminal.
type status struct {
	App   string `json:"app"`
	State string `json:"state"`
	Kind  string `json:"kind"`
	Msg   string `json:"msg"`
}

// The states of a terminal.
const (
	stateLive     = "live"
	stateFinished = "finished"
)

// The states of a status of Claude Code.
const (
	stateIdle    = "idle"
	stateWorking = "working"
	stateDone    = "done"
	stateBlocked = "blocked"
	stateError   = "error"
)

// sharedTexts holds texts in the order of add, each one time, with the names of
// the members that share it.
type sharedTexts struct {
	texts []string
	names map[string][]string
}

func (s *sharedTexts) add(text, name string) {
	if s.names == nil {
		s.names = map[string][]string{}
	}
	if s.names[text] == nil {
		s.texts = append(s.texts, text)
	}
	s.names[text] = append(s.names[text], name)
}

// runOutput holds the fields of the output of hc run that start reads.
type runOutput struct {
	Address      string        `json:"address"`
	FirstMessage *firstMessage `json:"first_message"`
}

// firstMessage tells what became of the task.
type firstMessage struct {
	Sent   *bool  `json:"sent"`
	Reason string `json:"reason"`
}

// runMembers starts each member. It stops at the first one that does not start,
// and returns false then.
func (r *run) runMembers(ctx context.Context) bool {
	for i, m := range r.members {
		if r.runMember(ctx, m) {
			continue
		}
		for _, earlier := range r.members[:i] {
			if earlier.reason == "" {
				earlier.reason = "start did not look at it, because " + m.Name + " did not start"
			}
		}
		for _, later := range r.members[i+1:] {
			later.reason = "it did not start, because " + m.Name + " did not start"
		}
		return false
	}
	return true
}

// runMember starts m and reads what became of its task. It returns false when m
// did not start. The exit code of hc run does not decide: an output with an
// address is a start.
func (r *run) runMember(ctx context.Context, m *member) bool {
	args := append([]string{cmdRun, "--bg"}, m.Args...)
	if m.task != "" {
		args = append(args, m.task)
	}
	a := r.ask(ctx, r.hc, r.env, args...)
	var out runOutput
	err := json.Unmarshal([]byte(a.stdout), &out)
	if err != nil || out.Address == "" {
		m.reason = fmt.Sprintf("hc run gave no address, with exit code %d: %s", a.code, a.text())
		return false
	}
	m.address, m.started = out.Address, time.Now()
	err = r.record()
	if err != nil {
		m.reason = err.Error()
		return false
	}
	// hc get has only a message that was not sent, so this output is the one
	// place that tells it. The text can be in the prompt of the member, so start
	// never sends it again.
	first := out.FirstMessage
	switch {
	case m.task == "":
	case first == nil || first.Sent == nil:
		m.reason = "the output of hc " + r.version + " has no first_message.sent, so start does not know " +
			"whether the member got the task"
	case !*first.Sent:
		m.reason = "the task was not sent: " + first.Reason
	default:
	}
	return true
}

// wait looks at the members until each one is ready or has a reason why not in
// one round, or until the limit.
func (r *run) wait(ctx context.Context) {
	limited, cancel := context.WithTimeout(ctx, readyLimit)
	defer cancel()
	tick := time.NewTicker(readyPoll)
	defer tick.Stop()
	for !r.round(limited) {
		select {
		case <-tick.C:
		case <-limited.Done():
			reason := fmt.Sprintf("not ready after %v", readyLimit)
			if ctx.Err() != nil {
				reason = errInterrupted.Error()
			}
			for _, m := range r.pending() {
				if !m.ready {
					m.reason = reason
				}
			}
			return
		}
	}
}

// round looks at each member that has no reason, also at one that was ready: a
// screen that stood still can move again while start waits for another member.
// It reports whether the wait is over.
func (r *run) round(ctx context.Context) bool {
	over := true
	for _, m := range r.pending() {
		r.look(ctx, m)
		over = over && (m.ready || m.reason != "")
		if m.reason != "" && r.coreEnded() {
			r.end()
			return true
		}
	}
	return over
}

// end marks each member of a core that ended. Without an address, no later call
// of hc starts an empty core.
func (r *run) end() {
	r.ended = true
	for _, m := range r.members {
		m.address, m.ready, m.reason = "", false, "the core ended during the start"
	}
}

// pending returns the members that have no reason why they are not ready.
func (r *run) pending() []*member {
	return slices.DeleteFunc(slices.Clone(r.members), func(m *member) bool { return m.reason != "" })
}

// look reads the state of m once, and sets ready or reason when it decides. A
// look that the end of ctx cuts says nothing, so ready stays as it was.
func (r *run) look(ctx context.Context, m *member) {
	a := r.ask(ctx, r.hc, r.env, "get", "--json", m.address)
	if a.code == exitNotFound {
		m.address, m.ready, m.reason = "", false, "its terminal is gone"
		return
	}
	var t terminal
	err := json.Unmarshal([]byte(a.stdout), &t)
	if ctx.Err() != nil {
		return
	}
	ready := m.ready
	m.ready = false
	if a.code != 0 || err != nil {
		m.status = a.text() // The next look can work.
		m.unseen()
		return
	}
	m.status = string(t.Status)
	if t.State != stateLive {
		m.reason = "its program ended: " + t.end()
		return
	}
	r.judge(ctx, m, t.live().word)
	if ctx.Err() != nil {
		m.ready = ready
	}
}

// end tells how the program of t ended.
func (t *terminal) end() string {
	if t.ExitCode == nil {
		return "a signal"
	}
	return fmt.Sprintf("exit code %d", *t.ExitCode)
}

// coreEnded reports whether the core with the PID of c is gone. Each call of hc
// starts a core that is down, with the same name and folder, so only the PID
// tells it. Without a process folder nobody knows, and the answer is false.
func (c *connection) coreEnded() bool {
	state, now, err := findCore(c.Proc, c.core, c.s.ConfigHome)
	return err == nil && state != coreUnreadable && (state != coreOurs || now.pid != c.pid)
}

// judge sets ready or reason of m from the state of a program that runs. A
// program that reported no status gets neither. A member with no task can work
// too, and start must not fail for it, whoever wrote to it. A member with a task
// has its message already, so it does not have to settle.
func (r *run) judge(ctx context.Context, m *member, state string) {
	switch {
	case state == stateBlocked:
		m.reason = "it shows a dialog"
	case state == stateError:
		m.reason = "it reports an error"
	case goesOn(state):
		screen := r.read(ctx, m)
		// Before the words of the mode count, so that a screen without them is a
		// change too.
		settled := m.task != "" || m.settled(screen)
		missing := m.Mode == modeAuto && !showsAuto(screen)
		if missing && state == stateIdle {
			r.noWords(m, screen)
		} else {
			m.line = steady{}
		}
		m.ready = settled && !missing
	default:
		m.unseen()
	}
}

// noWords gives m a reason when its screen stands still without the words of
// the mode: a new version of Claude Code can have other words. Only the last
// line counts, where the words stand, because a banner above it can move.
func (r *run) noWords(m *member, screen string) {
	line := strings.TrimSpace(screen)
	if m.line.held(line[strings.LastIndexByte(line, '\n')+1:]) >= wordsLimit {
		m.reason = "it is idle, and its screen does not say \"auto mode on\". Is this a new version of Claude Code (" +
			r.claudeVersion + ")?"
	}
}

// read returns the screen of m as trimScreen gives it, or "" when hc did not
// give it.
func (r *run) read(ctx context.Context, m *member) string {
	a := r.ask(ctx, r.hc, r.env, "read", "--lines", "0", m.address)
	if a.code != 0 {
		return ""
	}
	return trimScreen(a.stdout)
}

// showsAuto reports whether the screen of a member says that the mode auto is
// on.
func showsAuto(screen string) bool { return regexp.MustCompile(`auto mode on\b`).MatchString(screen) }

// screen returns the last status and the screen of m for the report, or "" when
// there is no terminal to read.
func (r *run) screen(ctx context.Context, m *member) string {
	if m.address == "" {
		return ""
	}
	text := "status: " + m.status + "\n"
	if ctx.Err() == nil {
		text += r.read(ctx, m)
	}
	return text
}

// trimScreen returns a screen without the blanks at the line ends and the empty
// lines at its end, so that two equal screens are the same text.
func trimScreen(screen string) string {
	return regexp.MustCompile(` +\n`).ReplaceAllLiteralString(strings.TrimRight(screen, " \n")+"\n", "\n")
}
