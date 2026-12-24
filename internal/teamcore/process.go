// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// errNoProc marks a system that has no folder with its processes, such as
// macOS.
var errNoProc = errors.New("no process folder")

// errNoParent marks a process whose stat file has no parent.
var errNoParent = errors.New("no parent of the process")

// Process is a running process. The zero value is no process. A Process is safe
// for concurrent reads.
type Process struct {
	PID  int      // PID is the process ID.
	Args []string // Args holds the program and its arguments.
	Env  []string // Env is the environment at the start of the program.
	// Unreadable tells that this user owns the process, and that its
	// environment cannot be read. Env is empty then.
	Unreadable bool
}

// Processes returns the processes of the folder proc, which has the form of
// /proc on Linux, in the order of their IDs. It leaves out a process that ended
// and one of another user, whose environment cannot be read. It returns an
// error when it cannot read the folder. Safe for concurrent use.
func Processes(proc string) ([]Process, error) {
	return scan(proc, func(*Process) bool { return true })
}

// herdrProcesses returns the processes of [Processes] that are a core, a holder
// or a window of herdr. The wait of stop calls it each 100 ms, and it does not
// read the environment of the other programs.
func herdrProcesses(proc string) ([]Process, error) {
	return scan(proc, func(p *Process) bool { return p.program() == "herdr-app" || p.role() != "" })
}

// scan returns the processes of [Processes] that want accepts by their
// arguments.
func scan(proc string, want func(*Process) bool) ([]Process, error) {
	entries, err := os.ReadDir(proc)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", errNoProc, proc)
	}
	if err != nil {
		return nil, fmt.Errorf("read the processes: %w", err)
	}
	var found []Process
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		dir := filepath.Join(proc, e.Name())
		p := Process{PID: pid}
		p.Args, err = readList(filepath.Join(dir, "cmdline"))
		if err != nil || !want(&p) {
			continue
		}
		p.Env, err = readList(filepath.Join(dir, "environ"))
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH) {
			continue
		}
		if err != nil {
			p.Unreadable = own(filepath.Join(dir, "status"))
			if !p.Unreadable {
				continue
			}
		}
		found = append(found, p)
	}
	slices.SortFunc(found, func(a, b Process) int { return cmp.Compare(a.PID, b.PID) })
	return found, nil
}

// readList reads a proc file with one zero byte after each entry.
func readList(file string) ([]string, error) {
	data, err := os.ReadFile(file) //nolint:gosec // G304: a proc file.
	if err != nil {
		return nil, fmt.Errorf("read process: %w", err)
	}
	text := strings.TrimSuffix(string(data), "\x00")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\x00"), nil
}

// parent returns the PID of the parent of the process pid. The name of the
// program stands before it in parentheses, and can have blanks and parentheses
// itself.
func parent(proc string, pid int) (int, error) {
	data, err := os.ReadFile(filepath.Join(proc, strconv.Itoa(pid), "stat")) //nolint:gosec // G304: a proc file.
	if err != nil {
		return 0, fmt.Errorf("read process: %w", err)
	}
	fields := strings.Fields(string(data[bytes.LastIndexByte(data, ')')+1:]))
	const state = 1 // the state of the process stands before the parent
	if len(fields) <= state {
		return 0, fmt.Errorf("%w: %d", errNoParent, pid)
	}
	ppid, err := strconv.Atoi(fields[state])
	if err != nil {
		return 0, fmt.Errorf("%w: %d", errNoParent, pid)
	}
	return ppid, nil
}

// own reports whether the proc file status names this user as the one that runs
// the process. The owner of the proc folder does not tell it: it is root for a
// process that cannot be dumped.
func own(status string) bool {
	data, err := os.ReadFile(status) //nolint:gosec // G304: a proc file.
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(data)) {
		if ids, ok := strings.CutPrefix(line, "Uid:"); ok {
			fields := strings.Fields(ids)
			return len(fields) > 0 && fields[0] == strconv.Itoa(os.Getuid())
		}
	}
	return false
}

// The roles of a process of herdr-core: the core, and the holder of its
// terminals.
const (
	roleServe = "serve"
	roleHold  = "hold"
)

// program returns the name of the program of p, or "" when p has no arguments.
func (p *Process) program() string {
	if len(p.Args) == 0 {
		return ""
	}
	return filepath.Base(p.Args[0])
}

// role returns the first argument of a process of herdr-core, and "" for another
// program.
func (p *Process) role() string {
	if len(p.Args) > 1 && p.program() == "herdr-core" {
		return p.Args[1]
	}
	return ""
}

// core is a process of a herdr core.
type core struct {
	pid           int
	serve         bool   // serve is false for the holder of the terminals.
	name          string // name is its HC_SESSION.
	config, state string // config and state are its XDG folders.
	unreadable    bool
}

// String returns the PID and the config folder for a message.
func (c core) String() string { return fmt.Sprintf("PID %d, config %s", c.pid, c.config) }

// coreState tells how the running cores relate to a session.
type coreState int

const (
	coreDown       coreState = iota // no process has the name or the folder
	coreOurs                        // a core with our name and our folder
	coreOtherName                   // a core with our folder and another name
	coreNameTaken                   // a core with our name and another folder
	coreHolderOnly                  // a holder with our folder, and no core
	coreUnreadable                  // a core that cannot be read
)

// cores returns each core and each holder that runs.
func cores(proc string) ([]core, error) {
	all, err := herdrProcesses(proc)
	if err != nil {
		return nil, err
	}
	found := make([]core, 0, len(all))
	for _, p := range all {
		role := p.role()
		if role != roleServe && role != roleHold {
			continue
		}
		found = append(found, core{
			pid: p.PID, serve: role == roleServe, unreadable: p.Unreadable,
			name: value(p.Env, varSession), config: value(p.Env, varConfigHome), state: value(p.Env, varStateHome),
		})
	}
	return found, nil
}

// findCore looks for the core name of the session folder with the config folder
// config. The name "" is not known. The first state in this order counts: a
// core that cannot be read, ours, another name, a name that is taken, a holder.
func findCore(proc, name, config string) (coreState, core, error) {
	all, err := cores(proc)
	if err != nil {
		return coreDown, core{}, err
	}
	found := make(map[coreState]core)
	for _, c := range all {
		s := c.stateFor(name, config)
		if _, there := found[s]; !there {
			found[s] = c
		}
	}
	for _, s := range []coreState{coreUnreadable, coreOurs, coreOtherName, coreNameTaken, coreHolderOnly} {
		if c, ok := found[s]; ok {
			return s, c, nil
		}
	}
	return coreDown, core{}, nil
}

// stateFor returns the state that c alone gives.
func (c core) stateFor(name, config string) coreState {
	named, folder := name != "" && c.name == name, sameFolder(c.config, config)
	switch {
	case c.unreadable:
		return coreUnreadable
	case folder && !c.serve:
		return coreHolderOnly
	case folder && named:
		return coreOurs
	case folder:
		return coreOtherName
	case named:
		return coreNameTaken
	default:
		return coreDown
	}
}

// sameFolder reports whether a and b are the same folder, also through a link.
// When one of them is gone, it compares the paths as text.
func sameFolder(a, b string) bool {
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	if aerr != nil || berr != nil {
		return a != "" && filepath.Clean(a) == filepath.Clean(b)
	}
	return os.SameFile(ai, bi)
}

// Errors of a core that a command does not touch.
var (
	errRuns       = errors.New("the team runs already")
	errNameTaken  = errors.New("another core has the name")
	errOtherName  = errors.New("a core with another name runs on this session")
	errHolder     = errors.New("a holder of terminals of this session runs with no core")
	errUnreadable = errors.New("cannot read the environment of herdr-core")
	errNoCore     = errors.New("the core does not run")
)

// refusal returns the error of a command that c in the state s stops. It is nil
// only for coreDown.
func (c core) refusal(s coreState) error {
	switch s {
	case coreDown:
		return nil
	case coreOurs:
		return fmt.Errorf("%w: %s (%v)", errRuns, c.name, c)
	case coreOtherName:
		return fmt.Errorf("%w: %s (%v)", errOtherName, c.name, c)
	case coreNameTaken:
		return fmt.Errorf("%w %s (%v)", errNameTaken, c.name, c)
	case coreHolderOnly:
		return fmt.Errorf("%w: %s (%v)", errHolder, c.name, c)
	case coreUnreadable:
		return fmt.Errorf("%w (PID %d), so its team is not known", errUnreadable, c.pid)
	default:
		return fmt.Errorf("%w (%v)", errUnreadable, c)
	}
}
