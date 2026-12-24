// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// nulEnds is the option of git for an output with a NUL after each part.
const nulEnds = "-z"

// gitError reports a git command that failed.
type gitError struct {
	// name is the command of git, and dir the folder where it ran.
	name, dir string
	// text is what git wrote to its error output.
	text string
	err  error
}

func (e *gitError) Error() string {
	return "git " + e.name + " in " + quote(e.dir) + ": " + e.cause()
}

func (e *gitError) Unwrap() error { return e.err }

// cause returns the text of git, or the error of the start.
func (e *gitError) cause() string {
	if e.text != "" {
		return e.text
	}
	return e.err.Error()
}

// saysNo reports whether err is the exit code 1, with which git answers "no".
func saysNo(err error) bool {
	exit, ok := errors.AsType[*exec.ExitError](err)
	return ok && exit.ExitCode() == 1
}

// gitRun is one git command.
type gitRun struct {
	dir  string
	args []string
	in   io.Reader
	// out reads the output while git runs. With nil, git returns it.
	out func(io.Reader) error
	// ends makes the command end its work also after ctrl+c.
	ends bool
}

// run runs a git command and returns its output. A command that fails gives a
// [*gitError].
func (c *cleanup) run(r *gitRun) (string, error) {
	ctx := c.ctx
	if r.ends {
		ctx = context.WithoutCancel(ctx)
	}
	cmd := c.hooks.Git(ctx, r.dir, r.args...)
	// Without it, git finds a repository above the work root for a folder in
	// worktrees/ that is in no repository.
	cmd.Env = append(cmd.Env, "GIT_CEILING_DIRECTORIES="+c.worktreesPath())
	cmd.Stdin = r.in
	if r.ends {
		// ctrl+c goes to the process group of the terminal.
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	}
	var out, text bytes.Buffer
	cmd.Stderr = &text
	read := r.out
	if read == nil {
		read = func(from io.Reader) error {
			_, err := out.ReadFrom(from)
			return err //nolint:wrapcheck // the end of this function wraps it
		}
	}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("start git: %w", err)
	}
	err = cmd.Start()
	if err == nil {
		err = read(pipe)
		// git ends when it cannot write any more.
		err = errors.Join(err, pipe.Close(), cmd.Wait())
	}
	if ctx.Err() != nil {
		return "", fmt.Errorf("stopped git: %w", ctx.Err())
	}
	if err != nil {
		return "", &gitError{name: commandOf(r.args), dir: r.dir, text: strings.TrimSpace(text.String()), err: err}
	}
	return out.String(), nil
}

// git runs git in dir and returns its output.
func (c *cleanup) git(dir string, args ...string) (string, error) {
	return c.run(&gitRun{dir: dir, args: args})
}

// commandOf returns the first argument that is no option.
func commandOf(args []string) string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

// parts returns the parts of an output of git with -z.
func parts(out string) []string {
	if out == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
}

// line returns an output of one line.
func line(out string) string { return strings.TrimSuffix(out, "\n") }

// resolved returns path with its links resolved, as git writes it. Of a path
// that is gone, it resolves the folder above it.
func resolved(path string) string {
	full, err := filepath.EvalSymlinks(path)
	if err == nil {
		return full
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err == nil {
		return filepath.Join(dir, filepath.Base(path))
	}
	return filepath.Clean(path)
}
