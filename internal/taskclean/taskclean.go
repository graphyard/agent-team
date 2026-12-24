// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package taskclean archives a finished task and removes its folder.
package taskclean

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/graphyard/agent-team/internal/gitcache"
	"github.com/graphyard/agent-team/internal/project"
)

// ErrNilArgument is the error that [Run] returns for a nil context or a nil
// writer.
var ErrNilArgument = errors.New("nil context or writer")

// ErrNoOptions is the error that [Run] returns when a path of the options is
// empty.
var ErrNoOptions = errors.New("the options need a task folder, a working folder and a data folder")

// ErrRefused matches the [*RefusedError] that [Run] returns.
var ErrRefused = errors.New("the cleanup is refused")

// ErrStopped matches the [*StoppedError] that [Run] returns.
var ErrStopped = errors.New("the cleanup stopped")

// Refusal is one reason why a cleanup does not start. The zero value names no
// rule. It is safe for concurrent reads.
type Refusal struct {
	// Rule is the number of the refusal in the table of the generator design,
	// section 10.2: 7 for R7.
	Rule int
	// Text names the path and what is wrong with it.
	Text string
}

// RefusedError reports each reason why a cleanup did not start. Nothing
// changed. It matches [ErrRefused]. It is safe for concurrent reads.
type RefusedError struct {
	// Refusals holds the reasons, in the order in which the checks ran.
	Refusals []Refusal
}

// Error returns one line for each refusal, after a first line that says that
// nothing changed.
func (e *RefusedError) Error() string {
	if e == nil {
		return ErrRefused.Error()
	}
	lines := append(make([]string, 0, 1+len(e.Refusals)), "the cleanup is refused, and nothing changed:")
	for _, r := range e.Refusals {
		lines = append(lines, "- "+r.Text)
	}
	return strings.Join(lines, "\n")
}

// Unwrap returns [ErrRefused].
func (*RefusedError) Unwrap() error { return ErrRefused }

// StoppedError reports a thing that changed after the check. The cleanup
// stopped before it removed that thing. It matches [ErrStopped]. It is safe for
// concurrent reads.
type StoppedError struct {
	// Path is the path that changed.
	Path string
	// Reason says what is different.
	Reason string
}

// Error returns "<path> changed since the check: <reason>".
func (e *StoppedError) Error() string {
	if e == nil {
		return ErrStopped.Error()
	}
	return quote(e.Path) + " changed since the check: " + e.Reason
}

// Unwrap returns [ErrStopped].
func (*StoppedError) Unwrap() error { return ErrStopped }

// Options says which task [Run] cleans up. The zero value names no task, and
// Run returns an error for it. It is safe for concurrent reads.
type Options struct {
	// Dir is the task folder. A relative path starts at From.
	Dir string
	// From is the working folder of the caller. The project is looked up from
	// here.
	From string
	// DataDir is the data folder of agent-team, which holds the work roots.
	DataDir string
	// Apply makes Run do the cleanup; false only prints the plan.
	Apply bool
	// KeepBranch keeps a branch with commits that did not land.
	KeepBranch bool
}

// The steps that call hooks.Before.
const (
	stepOpen   = "open"   // the task folder or a folder of the archive, between the look at it and its opening
	stepCopy   = "copy"   // a file, before its copy starts
	stepLink   = "link"   // an archived name, before it is made
	stepPart   = "part"   // cleanup.part, before its removal
	stepRecord = "record" // the record, before it is written
	stepEnter  = "enter"  // a folder, before the walk opens it
	stepRemove = "remove" // a file or a folder, before the last look at it
	stepHead   = "head"   // the .git file of a worktree, before the last look at its commit
	stepForget = "forget" // a worktree whose folder is gone, before git forgets it
	stepBranch = "branch" // a branch, before the last look at it
	stepResult = "result" // the record, before the line result
	stepDone   = "done"   // the record, after the line result
)

// hooks holds what a test changes. Each nil field is the real thing.
type hooks struct {
	// Before gets each step and its absolute path before the step runs. An
	// error stops the cleanup.
	Before func(step, path string) error
	// Sync writes a file or a folder to the disk.
	Sync func(f *os.File) error
	// Writer wraps the writer of a record.
	Writer func(step string, w io.Writer) io.Writer
	// Mounts lists the mount points of the system.
	Mounts func() ([]string, error)
	// ReadDir lists the work root.
	ReadDir func(dir string) ([]fs.DirEntry, error)
	// Git makes a git command that runs in dir.
	Git func(ctx context.Context, dir string, args ...string) *exec.Cmd
	// TempDir is the folder for a temporary folder; "" is the one of the system.
	TempDir string
}

// Run checks the task folder of opts and writes the plan of its cleanup to out.
// With Apply it then checks again, copies each file to the archive, and removes
// the folder.
//
// It returns a [*RefusedError] with all reasons when the cleanup does not start,
// a [*StoppedError] for a thing that changed after the check, and the error of
// ctx when ctx ends. A nil ctx or out is [ErrNilArgument], and an empty path in
// opts [ErrNoOptions]. Each other error is one of the system. After an error, a
// new Run goes on. Safe for concurrent use: a second Run on the same task is
// refused.
func Run(ctx context.Context, out io.Writer, opts Options) error {
	return runWithHooks(ctx, out, opts, hooks{})
}

// cleanup is one run. It is not safe for concurrent use.
type cleanup struct {
	ctx   context.Context //nolint:containedctx // a cleanup lives for one run
	out   io.Writer
	opts  Options
	hooks hooks

	project *project.Project
	// id is the task ID, and path the task folder with its links resolved.
	id, path string
	// archivePath is the folder archive/<task ID>/ of the work root.
	archivePath string
	// work is the work root. task and archive are nil when there is no such
	// folder.
	work, task, archive *folder
	// info is what the first look at the task folder saw.
	info fs.FileInfo
	lock *os.File
	// listDir is the temporary folder of the list of the rebuilt files, or nil,
	// and listName the path of the list in it.
	listDir  *folder
	listName string
}

func runWithHooks(ctx context.Context, out io.Writer, opts Options, h hooks) error {
	if ctx == nil || out == nil {
		return ErrNilArgument
	}
	if opts.Dir == "" || opts.From == "" || opts.DataDir == "" {
		return ErrNoOptions
	}
	c := &cleanup{ctx: ctx, out: out, opts: opts, hooks: h.withDefaults()}
	defer c.close()
	err := c.open()
	if err != nil {
		return err
	}
	p, err := c.check() //nolint:contextcheck // c has ctx
	if err != nil {
		return err
	}
	text := c.text(p)
	if text == "" {
		return c.print("nothing to do: the archive is " + quote(c.archivePath) + "\n")
	}
	if !opts.Apply {
		return c.print(text + "to do this, run the command again with --apply\n")
	}
	err = c.print(text)
	if err != nil {
		return err
	}
	return c.apply(text) //nolint:contextcheck // c has ctx
}

// withDefaults returns h with the real thing in each nil field.
func (h hooks) withDefaults() hooks {
	if h.Before == nil {
		h.Before = func(string, string) error { return nil }
	}
	if h.Sync == nil {
		h.Sync = (*os.File).Sync
	}
	if h.Writer == nil {
		h.Writer = func(_ string, w io.Writer) io.Writer { return w }
	}
	if h.Mounts == nil {
		h.Mounts = systemMounts
	}
	if h.ReadDir == nil {
		h.ReadDir = os.ReadDir
	}
	if h.Git == nil {
		h.Git = gitcache.Command
	}
	return h
}

// before looks at the context, and then calls the hook of the step.
func (c *cleanup) before(step, path string) error {
	err := c.ctx.Err()
	if err != nil {
		return fmt.Errorf("stopped before %s: %w", path, err)
	}
	return c.hooks.Before(step, path)
}

func (c *cleanup) print(text string) error {
	_, err := io.WriteString(c.out, text)
	if err != nil {
		return fmt.Errorf("write the output: %w", err)
	}
	return nil
}

// close closes each handle and removes the temporary file.
func (c *cleanup) close() {
	c.dropList()
	c.task.close()
	c.archive.close()
	c.work.close()
	if c.lock != nil {
		// A child process of another goroutine can hold a copy of the handle until
		// its exec, so the close alone does not end the lock.
		_ = syscall.Flock(int(c.lock.Fd()), syscall.LOCK_UN) //nolint:errcheck // the end of the process ends it too
		_ = c.lock.Close()                                   //nolint:errcheck // the file is only a lock
	}
}
