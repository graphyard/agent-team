// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Command agent-team generates the configuration for a team of coding agents.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/graphyard/agent-team/internal/teamcore"
	"github.com/graphyard/agent-team/internal/version"
)

// usage lists the commands and their flags, one line each.
const usage = `usage: agent-team <command>

  lock                                                  resolve library refs and tool sources and write agent-team.lock
  update [name...]                                      move libraries and sources, validate each team, write the lock
  fetch                                                 make sure each locked commit and source is in the cache
  validate [--team T]                                   merge and check the schema without writing a session
  build [--team T] [--session-file F] [--id ID]         fetch, write the session folder and print its path
  explain [--team T] --member M                         print the merged persona and the files that contributed to it
  start [--task F] [--hc-prefix P] <session>            start the team of a session folder and wait until it is ready
  stop [<session>]                                      end the team of a session folder and its herdr core
  status [<session>]                                    print the state of each member of a running team
  hc [--print-env] [<session>] [-- <args>]              run hc on the core of a session, or print its environment
  task check [--landing] <task folder> [<file>...]      check the task files of a task folder against the templates
  task cleanup [--apply] [--keep-branch] <task folder>  print what the cleanup of a task does; do it with --apply
  version                                               print the version
`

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
		return emit(stderr, exitUsage, usage)
	}
	name, rest := args[0], args[1:]
	if name == nameTask && len(rest) > 0 {
		// "task check" is one command of two words, as is each command of task.
		name, rest = name+" "+rest[0], rest[1:]
	}
	if name == nameVersion {
		if len(rest) > 0 {
			return emit(stderr, exitUsage, "agent-team version: takes no arguments\n"+usage)
		}
		return emit(stdout, 0, version.Version+"\n")
	}
	s, ok := specs()[name]
	if !ok {
		return emit(stderr, exitUsage, "agent-team: "+unknown(name)+"\n"+usage)
	}
	c, err := s.parse(rest)
	if err == nil {
		c.ctx, c.stdout, c.stderr, c.env = ctx, stdout, stderr, e
		err = s.run(c)
	}
	var ue *usageError
	var exit *exitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ue):
		return emit(stderr, exitUsage, fmt.Sprintf("agent-team %s: %v\nusage: agent-team %s\n", name, err, s.synopsis))
	case errors.As(err, &exit):
		return exit.code
	default:
		return emit(stderr, exitFailure, fmt.Sprintf("agent-team: %v\n", err))
	}
}

// unknown says that name is no command. For the first word task, it names the
// commands of task.
func unknown(name string) string {
	first, _, _ := strings.Cut(name, " ")
	if first != nameTask {
		return fmt.Sprintf("unknown command %q", name)
	}
	var commands []string
	for command := range specs() {
		if strings.HasPrefix(command, nameTask+" ") {
			commands = append(commands, strconv.Quote(command))
		}
	}
	slices.Sort(commands)
	return fmt.Sprintf("%q is no command: the commands of task are %s", name, strings.Join(commands, " and "))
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
