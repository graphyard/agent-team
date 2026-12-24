// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

var (
	errCoreEnded = errors.New("the core ended")
	errList      = errors.New("hc ls failed")
)

// memberReport is what status prints of a member: a fixed word, the time since
// when, a detail and the screen. Each but the word can be "".
type memberReport struct{ name, word, since, detail, screen string }

// Status prints one line for each member of the team of the session folder dir:
// a word for its state, since when, and a detail. Then it prints the screen of
// each member that waits, failed or ended. It only looks: it sends nothing,
// presses no key and writes no file. No text that it prints has a token.
//
// Status returns an error that matches [session.ErrFolder] for a dir that is no
// session. It also returns an error when the team does not run, or when its core
// ends during the look. A member that waits or that ended is no error. An end of
// ctx ends the look. A nil ctx never ends.
func (h *Host) Status(ctx context.Context, dir string) error {
	return h.masked(func(h *Host) error { return h.teamStatus(orBackground(ctx), dir) })
}

// teamStatus is Status with streams that mask the token.
func (h *Host) teamStatus(ctx context.Context, dir string) error {
	s, last, err := started(dir)
	if err != nil {
		return err
	}
	pid, err := h.runningCore(s, last.Core)
	if err != nil {
		return err
	}
	hc, err := h.find(progHC)
	if err != nil {
		return err
	}
	c := &connection{Host: h, s: s, core: last.Core, hc: hc, env: coreEnv(h.Environ, s, last.Core), pid: pid}
	live, err := c.live(ctx)
	if err != nil {
		return err
	}
	reports := make([]memberReport, 0, len(s.Members))
	for _, m := range s.Members {
		// The address of the record is old after somebody started the member again.
		var r memberReport
		r, err = c.report(ctx, cmp.Or(live[m.Name], last.Members[m.Name]))
		if err != nil {
			return err
		}
		r.name = m.Name
		reports = append(reports, r)
	}
	_, err = fmt.Fprint(h.Stdout, table(reports))
	if err != nil {
		return fmt.Errorf("print the status: %w", err)
	}
	return nil
}

// look runs hc on the core, and returns an error when the core that ran before
// is gone: the answer is then the one of a new, empty core.
func (c *connection) look(ctx context.Context, args ...string) (answer, error) {
	a := c.ask(ctx, c.hc, c.env, args...)
	if ctx.Err() != nil {
		return a, errInterrupted
	}
	if c.coreEnded() {
		return a, fmt.Errorf("%w: %s", errCoreEnded, c.core)
	}
	return a, nil
}

// live returns the addresses of the live terminals by their names. A name is
// there one time.
func (c *connection) live(ctx context.Context) (map[string]string, error) {
	a, err := c.look(ctx, "ls", "--json")
	if err != nil {
		return nil, err
	}
	var list terminals
	err = json.Unmarshal([]byte(a.stdout), &list)
	if a.code != 0 || err != nil {
		return nil, fmt.Errorf("%w with exit code %d: %s", errList, a.code, a.text())
	}
	found := map[string]string{}
	for _, t := range list.Terminals {
		if t.State == stateLive {
			found[t.Name] = t.Address
		}
	}
	return found, nil
}

// report looks at the terminal with the address, "" for a member that has none.
func (c *connection) report(ctx context.Context, address string) (memberReport, error) {
	if address == "" {
		return memberReport{word: "not started"}, nil
	}
	a, err := c.look(ctx, "get", "--json", address)
	if err != nil {
		return memberReport{}, err
	}
	if a.code == exitNotFound {
		return memberReport{word: wordGone}, nil
	}
	r := memberReport{word: wordUnknown, detail: oneLine(a.text())}
	var t terminal
	err = json.Unmarshal([]byte(a.stdout), &t)
	if a.code == 0 && err == nil {
		r = t.report()
	}
	if slices.Contains([]string{stateIdle, stateWorking, stateDone}, r.word) {
		return r, nil
	}
	screen, err := c.look(ctx, "read", "--lines", "0", address)
	if err != nil {
		return memberReport{}, err
	}
	r.screen = trimScreen(screen.stdout)
	return r, nil
}

const (
	// wordGone is the word for a terminal that hc does not know.
	wordGone = "gone"
	// wordUnknown is the word for each answer of hc that has no word of its own.
	wordUnknown = "unknown"
)

// report returns the word, the time and the detail for t.
func (t *terminal) report() memberReport {
	switch t.State {
	case stateFinished:
		return memberReport{word: "ended", since: clock(t.FinishedMS), detail: t.end()}
	case stateLive:
	default:
		return memberReport{word: wordUnknown, detail: "state " + t.State}
	}
	r := t.live()
	r.since = clock(t.StatusMS)
	if t.Turn != nil && *t.Turn == 0 {
		// A new process, also one that somebody started again: it has no work yet.
		r.detail = strings.TrimPrefix(r.detail+", no turn yet", ", ")
	}
	return r
}

// live returns the word and the detail of a program that runs.
func (t *terminal) live() memberReport {
	var s status
	var all map[string]any
	if len(t.Status) == 0 || string(t.Status) == "null" {
		return memberReport{word: "no status"}
	}
	err := errors.Join(json.Unmarshal(t.Status, &s), json.Unmarshal(t.Status, &all))
	switch {
	case err != nil:
	case s.State == stateBlocked:
		return memberReport{word: s.State, detail: oneLine(strings.Trim(s.Kind+": "+s.Msg, ": "))}
	case s.State == stateError:
		var details []string
		for _, key := range slices.Sorted(maps.Keys(all)) {
			if key != "app" && key != "state" {
				details = append(details, fmt.Sprintf("%s: %v", key, all[key]))
			}
		}
		return memberReport{word: s.State, detail: oneLine(strings.Join(details, ", "))}
	case s.App == appClaude && slices.Contains([]string{stateIdle, stateWorking, stateDone}, s.State):
		return memberReport{word: s.State}
	default:
	}
	return memberReport{word: wordUnknown, detail: oneLine(string(t.Status))}
}

// clock returns the local time of ms, with the day when it is not today, or ""
// for nil.
func clock(ms *int64) string {
	if ms == nil {
		return ""
	}
	at := time.UnixMilli(*ms)
	if at.Format(time.DateOnly) == time.Now().Format(time.DateOnly) {
		return "since " + at.Format(time.TimeOnly)
	}
	return "since " + at.Format(time.DateTime)
}

// oneLine returns text with one blank in place of each run of blanks and line
// ends.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// table returns one line for each report, in columns, and then the screens.
func table(reports []memberReport) string {
	const gap = 2
	var name, word, since int
	for _, r := range reports {
		name, word = max(name, len(r.name)+gap), max(word, len(r.word)+gap)
		if r.since != "" { // A column with no time takes no place.
			since = max(since, len(r.since)+gap)
		}
	}
	var b strings.Builder
	var screens sharedTexts
	for _, r := range reports {
		line := fmt.Sprintf("%-*s%-*s%-*s%s", name, r.name, word, r.word, since, r.since, r.detail)
		sayf(&b, "%s\n", strings.TrimRight(line, " "))
		if r.screen != "" {
			screens.add(r.screen, r.name)
		}
	}
	for _, text := range screens.texts {
		sayf(&b, "\n== %s\n%s", strings.Join(screens.names[text], ", "), text)
	}
	return b.String()
}
