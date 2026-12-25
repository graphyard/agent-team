// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Command agent-team generates the configuration for a team of coding agents.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"syscall"

	"github.com/graphyard/agent-team/internal/teamcore"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr, systemEnvironment())
	stop()
	os.Exit(code)
}

// Exit codes of run.
const (
	exitFailure = 1
	exitUsage   = 2
)

// exitError ends a command with its code and no message: the command, or a
// program that it ran for the caller, has written its output already.
type exitError struct{ code int }

func (e *exitError) Error() string { return fmt.Sprintf("exit code %d", e.code) }

// environment holds the place a command works in. The zero value uses the
// working folder, and the cache folder and the data folder of the user.
type environment struct {
	// dir is the folder where the search for the project starts.
	dir string
	// cacheDir is the library cache folder.
	cacheDir string
	// dataDir is the data folder of agent-team. Only "task cleanup" reads it.
	dataDir string
	// core holds the files of the core library; nil is the embedded core
	// library. Tests set a fixture core here.
	core fs.FS
	// host is the system on which the commands for a running team work.
	host *teamcore.Host
}

// systemEnvironment returns the environment of this process.
func systemEnvironment() environment {
	return environment{host: &teamcore.Host{Environ: os.Environ(), Stdin: os.Stdin}}
}

// run executes the command in args and returns the exit code. A failed write
// to stdout or stderr gives exit code 1. Canceling ctx stops the command.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, e environment) int {
	if len(args) == 0 {
		return emit(stderr, exitUsage, topHelp())
	}
	cmd, c, err := read(args)
	if err == nil {
		c.ctx, c.stdout, c.stderr, c.env = ctx, stdout, stderr, e
		err = cmd.run(c)
	}
	var ne *nameError
	var ue *usageError
	var exit *exitError
	switch {
	case err == nil:
		return 0
	case errors.Is(err, flag.ErrHelp):
		return emit(stdout, 0, cmd.help())
	case errors.As(err, &ne):
		return emit(stderr, exitUsage, fmt.Sprintf("agent-team: %v\n", err))
	case errors.As(err, &ue):
		return emit(stderr, exitUsage, fmt.Sprintf("agent-team %s: %v\n%s", cmd.name, err, cmd.usage()))
	case errors.As(err, &exit):
		return exit.code
	default:
		return emit(stderr, exitFailure, fmt.Sprintf("agent-team: %v\n", err))
	}
}

// emit writes text to w and returns code, or exitFailure when the write fails.
func emit(w io.Writer, code int, text string) int {
	err := put(w, text)
	if err != nil {
		return exitFailure
	}
	return code
}

// put writes text to w.
func put(w io.Writer, text string) error {
	_, err := io.WriteString(w, text)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
