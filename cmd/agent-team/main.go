// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Command agent-team generates the configuration for a team of coding agents.
package main

import (
	"io"
	"os"
	"slices"

	"github.com/graphyard/agent-team/internal/version"
)

// usage lists the commands, one line each.
const usage = `usage: agent-team <command>

  lock       resolve library refs and write agent-team.lock
  update     re-resolve libraries, write the lock file and validate each team
  fetch      make sure each locked commit is in the cache
  validate   merge and check the schema without writing a session
  build      fetch, write the session folder and print its path
  explain    print the merged persona and the source of each value
  version    print the version
`

// isCommand reports whether name is a command other than version.
func isCommand(name string) bool {
	return slices.Contains([]string{"lock", "update", "fetch", "validate", "build", "explain"}, name)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// Exit codes of run.
const (
	exitFailure = 1
	exitUsage   = 2
)

// run executes the command in args and returns the exit code. A failed write
// to stdout or stderr gives exit code 1.
func run(args []string, stdout, stderr io.Writer) int {
	var (
		w    = stderr
		text string
		code int
	)
	switch {
	case len(args) == 0 || (args[0] != "version" && !isCommand(args[0])):
		text, code = usage, exitUsage
	case args[0] == "version":
		w, text, code = stdout, version.Version+"\n", 0
	default:
		text, code = "agent-team "+args[0]+": not implemented\n", exitFailure
	}
	_, err := io.WriteString(w, text)
	if err != nil {
		return exitFailure
	}
	return code
}
