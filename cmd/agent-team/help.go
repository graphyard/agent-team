// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/graphyard/agent-team/internal/version"
)

// command describes one command. Its flags, its usage line and its help come
// from here.
type command struct {
	name string
	// line says what the command does in the top help, and about in its own.
	line, about string
	flags       []option
	// args are the arguments in the usage line; "" is a command that takes none.
	args string
	// argRows explain the arguments that need it.
	argRows []row
	// passes tells that the arguments after the first "--" go to another
	// program.
	passes bool
	run    func(c *call) error
}

// option is a flag of a command. One of text and on is set: where the value
// goes, or that the flag is there.
type option struct {
	name string
	// value is the word for the value in the help; "" is a flag that takes none.
	value, help string
	required    bool // required tells that the command needs a value for it.
	text        func(c *call) *string
	on          func(c *call) *bool
}

// row is a line of the help with two columns.
type row struct{ name, text string }

// group holds the commands below one title of the top help.
type group struct {
	title    string
	commands []command
}

// groups returns each command, in the order of the top help.
func groups() []group {
	return []group{
		{"Set up a project", setUpCommands()},
		{"Look at a team", lookCommands()},
		{"Run a team", runCommands()},
		{"Task folders (the lead of a team runs these)", taskCommands()},
		{"Other", otherCommands()},
		{"Started by the generated files", judgeCommands()},
	}
}

// find returns the command name, or nil.
func find(name string) *command {
	for _, g := range groups() {
		for i := range g.commands {
			if g.commands[i].name == name {
				return &g.commands[i]
			}
		}
	}
	return nil
}

func setUpCommands() []command {
	return []command{
		{
			name: nameInit, line: "write .agent-team/project.yaml and run lock", run: cmdInit,
			about: `Run it once, in the root of your git repository. It writes
.agent-team/project.yaml, and then does what lock does. It never writes over
project.yaml or agent-team.lock. lock adds its lines to .agent-team/.gitignore.
If the lock fails, correct the error and run init again: it goes on where it
stopped.`,
		},
		{
			name: nameLock, line: "pin each library and tool to one version", run: cmdLock,
			about: `Writes .agent-team/agent-team.lock. Entries that did not change keep their
version. Run it after a change of project.yaml, and when a command tells you to.
The first run downloads the tools. It checks each team and the templates of the
task files. If one fails, the lock file does not change.`,
		},
		{
			name: nameUpdate, line: "move libraries and tools to their newest versions", run: cmdUpdate,
			about: `Moves the named libraries and tools, or all of them. It checks each team and the
templates of the task files with the new versions. If one fails, the lock file
does not change. A tool that project.yaml pins does not move.`,
			args: "[<name>...]", argRows: []row{{"<name>", "a library of project.yaml, or a tool source"}},
		},
		{
			name: nameFetch, line: "download what the lock file names", run: cmdFetch,
			about: `Puts each locked library and tool in the cache. build does this too. Use fetch
before you work with no network.`,
		},
	}
}

// writesNothing is the end of the help of each command that only looks at a project.
const writesNothing = `It writes nothing in the project. It downloads a locked library that is not in
the cache.`

func lookCommands() []command {
	return []command{
		{
			name: nameValidate, line: "check a team and the templates of the task files", run: cmdValidate,
			about: `Merges the files of the team and checks them, and checks the task file templates
of the project. Prints "ok <team>".
` + writesNothing,
			flags: []option{teamOption()},
		},
		{
			name: nameExplain, line: "print what one member gets, or list the members", run: cmdExplain,
			about: `Prints the merged persona of a member, its effective configuration and the files
that they come from. Without --member, it lists the members of the team.
` + writesNothing,
			flags: []option{teamOption(), {
				name: flagMember, value: "M", help: "the name of the member",
				text: func(c *call) *string { return &c.member },
			}},
		},
	}
}

func runCommands() []command {
	const arg = "<session>"
	running := []row{{arg, `the path that build printed. Default: the team that runs.
On macOS, name the session`}}
	return []command{
		{
			name: nameBuild, line: "write the session folder of a team and print its path", run: cmdBuild,
			about: `Fetches what the lock file names, and writes a new folder in
.agent-team/sessions/ with the configuration of each member. stdout has only the
path of the folder.`,
			flags: []option{teamOption(), {
				name: flagSessionFile, value: "F", help: "a YAML file with changes for this session only",
				text: func(c *call) *string { return &c.sessionFile },
			}, {
				name: flagID, value: "ID", help: "the folder name: lowercase letters, digits and hyphens",
				text: func(c *call) *string { return &c.id },
			}},
		},
		{
			name: nameStart, line: "start the team of a session folder", run: cmdStart,
			about: `Starts a herdr core for the session and each member in it, and returns when each
member is ready. The members need a token in CLAUDE_CODE_OAUTH_TOKEN, also when
you are logged in: claude setup-token makes one.`,
			flags: []option{{
				name: flagTask, value: "F", help: "a file: the lead gets its text as the first message",
				text: func(c *call) *string { return &c.task },
			}, {
				name: flagHCPrefix, value: "P", help: "the start of the core name. Without it: agent-team-",
				text: func(c *call) *string { return &c.hcPrefix },
			}},
			args: arg, argRows: []row{{arg, `the path that build printed. With none, start lists the
sessions of the project and starts nothing`}},
		},
		{
			name: nameStatus, line: "print the state of each member of a running team", run: cmdStatus,
			about: `Prints one line for each member, and the screen of each one that waits for you,
failed or ended.`,
			args: "[<session>]", argRows: running,
		},
		{
			name: nameHC, line: "run one hc command on a running team", run: cmdHC,
			about: `Runs hc on the core of the team, and ends with its exit code. Each word after --
goes to hc with no change. Examples, to open the lead (ctrl+\ detaches) and to
send it a message:

  agent-team hc <session> -- attach lead
  agent-team hc <session> -- send lead "Fix the typo."`,
			flags: []option{{
				name: flagPrintEnv, help: "print the environment of the core, for use in a subshell",
				on: func(c *call) *bool { return &c.printEnv },
			}},
			args: "[<session>] [-- <args>]", argRows: running, passes: true,
		},
		{
			name: nameStop, line: "end a running team", run: cmdStop,
			about: `Ends each member and the herdr core. The session folder stays. Run it in a
terminal outside the team, and close the window of the herdr app first.`,
			args: "[<session>]", argRows: running,
		},
	}
}

func taskCommands() []command {
	return []command{
		{
			name: nameTaskCheck, line: "check the files of a task folder", run: cmdTaskCheck,
			about: `Checks each task file, and prints each problem. Exits 1 if there is one. The
templates are those of the project where you run it, not of the task folder.
` + writesNothing,
			flags: []option{{
				name: flagLanding, help: "check only if the findings and the status let the task land",
				on: func(c *call) *bool { return &c.landing },
			}},
			args:    "<task folder> [<file>...]",
			argRows: []row{{"<file>", "the name of a task file, with no folder. Without it: each file"}},
		},
		{
			name: nameTaskCleanup, line: "archive a finished task and remove its folder", run: cmdTaskCleanup,
			about: `Prints what goes, and why it may go. With --apply, it copies the task files to
the archive, and removes the task folder, its worktrees and its branch. It
refuses when something has no copy.`,
			flags: []option{{
				name: flagApply, help: "do it, and do not only print it",
				on: func(c *call) *bool { return &c.apply },
			}, {
				name: flagKeepBranch, help: "keep a branch that did not land",
				on: func(c *call) *bool { return &c.keepBranch },
			}},
			args: "<task folder>",
		},
	}
}

func otherCommands() []command {
	return []command{
		{
			name: nameHelp, line: "print this text, or the help of a command", run: cmdHelp,
			about: "agent-team <command> --help prints the same text.", args: "[<command>]",
		},
		{
			name: nameVersion, line: "print the version", run: cmdVersion,
			about: "Prints the version of agent-team, which is also that of its built-in library.",
		},
	}
}

func judgeCommands() []command {
	const arg = "<folder>"
	return []command{
		{
			name: nameJudgeServe, line: "make the model call of the loop guard for one member", run: cmdJudgeServe,
			about: `The launch script of a member runs it. It waits for judge ask and runs claude
with one fixed call. It ends when the process PID is no longer its parent.`,
			flags: []option{{
				name: flagParent, value: "PID", help: "the process of the member", required: true,
				text: func(c *call) *string { return &c.parent },
			}, {
				name: flagClaude, value: "PATH", help: "the claude to run", required: true,
				text: func(c *call) *string { return &c.claude },
			}},
			args: arg, argRows: []row{{arg, "the judge folder of the member"}},
		},
		{
			name: nameJudgeAsk, line: "pass one text to judge serve", run: cmdJudgeAsk,
			about: `The program claude in the judge folder of a member runs it. It passes the text
on standard input to judge serve, when the arguments are those of the loop
guard. It refuses each other call but --version and --help. With the token of
a member in its environment, it runs the next claude on the PATH instead.`,
			args: arg + " [-- <argument>...]",
		},
	}
}

func teamOption() option {
	return option{
		name: flagTeam, value: "T", help: "the team. Default: the one of project.yaml, or core:default",
		text: func(c *call) *string { return &c.team },
	}
}

// nameError is a command line that names no command.
type nameError struct{ name string }

// Error returns two lines: what is wrong, and which help to read. For the first
// word of commands of two words, it names these commands.
func (e *nameError) Error() string {
	first, _, _ := strings.Cut(e.name, " ")
	commands := commandsOf(first)
	if len(commands) == 0 {
		return fmt.Sprintf("unknown command %q\nRun agent-team help for the commands.", e.name)
	}
	names := make([]string, 0, len(commands))
	for i := range commands {
		names = append(names, strconv.Quote(commands[i].name))
	}
	return fmt.Sprintf("%q is no command: the commands of %s are %s\nRun agent-team help %s.",
		e.name, first, strings.Join(names, " and "), first)
}

// commandsOf returns the commands of two words that start with the word first.
func commandsOf(first string) []command {
	var found []command
	for _, g := range groups() {
		for i := range g.commands {
			if words := strings.Fields(g.commands[i].name); len(words) > 1 && words[0] == first {
				found = append(found, g.commands[i])
			}
		}
	}
	return found
}

// isHelp reports whether arg is the flag for the help.
func isHelp(arg string) bool { return arg == "-h" || arg == "-help" || arg == "--help" }

// read finds the command of args and reads its flags and arguments. No args are
// the command help. It returns a *nameError for an unknown command, a
// *usageError for a wrong command line, which matches flag.ErrHelp when the command
// line asks for the help of the command.
func read(args []string) (*command, *call, error) {
	name, rest := nameHelp, args
	if len(args) > 0 {
		rest = args[1:]
		if !isHelp(args[0]) {
			name = args[0]
		}
	}
	if len(rest) > 0 && len(commandsOf(name)) > 0 {
		if isHelp(rest[0]) {
			name, rest = nameHelp, []string{name}
		} else {
			// "task check" is one command of two words.
			name, rest = fmt.Sprintf("%s %s", name, rest[0]), rest[1:]
		}
	}
	cmd := find(name)
	if cmd == nil {
		return &command{name: name}, nil, &nameError{name}
	}
	c, err := cmd.parse(rest)
	return cmd, c, err
}

// parse reads the flags and arguments of the command. The first "--" ends the
// flags, and before it a flag stands before or after the arguments.
func (d *command) parse(args []string) (*call, error) {
	c := &call{}
	fs := flag.NewFlagSet("agent-team", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, f := range d.flags {
		if f.on != nil {
			fs.BoolVar(f.on(c), f.name, false, "")
		} else {
			fs.StringVar(f.text(c), f.name, "", "")
		}
	}
	// The flag package drops a "--" that comes first, so the cut is before it.
	var after []string
	if i := slices.Index(args, "--"); i >= 0 {
		args, after = args[:i], args[i+1:]
	}
	// Parse stops at each argument, so it goes on behind it.
	for {
		err := fs.Parse(args)
		if err != nil {
			return nil, &usageError{flagError(err)}
		}
		if fs.NArg() == 0 {
			break
		}
		c.rest, args = append(c.rest, fs.Arg(0)), fs.Args()[1:]
	}
	for _, f := range d.flags {
		if f.required && *f.text(c) == "" {
			return nil, &usageError{needsValue(f.name)}
		}
	}
	fs.Visit(func(f *flag.Flag) { c.given = append(c.given, f.Name) })
	if d.passes {
		c.passed = after
	} else {
		c.rest = append(c.rest, after...)
	}
	if len(c.rest) > 0 && d.args == "" {
		return nil, &usageError{fmt.Errorf("%w %q", errUnexpectedArg, c.rest[0])}
	}
	return c, nil
}

// flagError gives the errors of the package flag the two dashes of the help.
// That package has no error types, so the text decides.
func flagError(err error) error {
	text := err.Error()
	if name, ok := strings.CutPrefix(text, "flag provided but not defined: -"); ok {
		return fmt.Errorf("%w --%s", errUnknownFlag, name)
	}
	if name, ok := strings.CutPrefix(text, "flag needs an argument: -"); ok {
		return needsValue(name)
	}
	if strings.HasPrefix(text, "invalid boolean value ") {
		_, name, _ := strings.Cut(text, " for -")
		name, _, _ = strings.Cut(name, ":")
		return fmt.Errorf("the flag --%s %w", name, errNoValue)
	}
	return err
}

// needsValue is the error for the flag name with no value.
func needsValue(name string) error { return fmt.Errorf("the flag --%s %w", name, errValueNeeded) }

// show returns the flag as the help has it, for example "--team T".
func (o *option) show() string {
	if o.value == "" {
		return "--" + o.name
	}
	return fmt.Sprintf("--%s %s", o.name, o.value)
}

// usage returns the usage line of the command.
func (d *command) usage() string {
	parts := []string{"usage: agent-team", d.name}
	for i := range d.flags {
		form := d.flags[i].show()
		if !d.flags[i].required {
			form = "[" + form + "]"
		}
		parts = append(parts, form)
	}
	if d.args != "" {
		parts = append(parts, d.args)
	}
	return fmt.Sprintln(strings.Join(parts, " "))
}

// help returns the help of the command.
func (d *command) help() string {
	rows := make([]row, 0, len(d.flags)+len(d.argRows))
	for i := range d.flags {
		rows = append(rows, row{d.flags[i].show(), d.flags[i].help})
	}
	rows = append(rows, d.argRows...)
	text := fmt.Sprintf("%s\n%s\n", d.usage(), d.about)
	if len(rows) == 0 {
		return text
	}
	return fmt.Sprintf("%s\n%s", text, columns(rows))
}

// columns returns a line for each row. A text of more lines goes on in its
// column.
func columns(rows []row) string {
	width := 0
	for _, r := range rows {
		width = max(width, len(r.name))
	}
	var b strings.Builder
	indent := fmt.Sprintf("\n  %*s  ", width, "")
	for _, r := range rows {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, r.name, strings.ReplaceAll(r.text, "\n", indent))
	}
	return b.String()
}

// topHelp returns the help with a line for each command.
func topHelp() string {
	var rows []row
	groups := groups()
	for _, g := range groups {
		for i := range g.commands {
			rows = append(rows, row{g.commands[i].name, g.commands[i].line})
		}
	}
	// One table gives the columns, and the titles go between its lines.
	lines := strings.SplitAfter(columns(rows), "\n")
	var text strings.Builder
	for _, g := range groups {
		fmt.Fprintf(&text, "\n%s:\n%s", g.title, strings.Join(lines[:len(g.commands)], ""))
		lines = lines[len(g.commands):]
	}
	return `agent-team runs a team of coding agents in a git repository.

usage: agent-team <command> [flags] [arguments]
` + text.String() + `
First steps: agent-team init, then agent-team build. Each one names the next.
The flags of a command: agent-team help <command>. A flag can stand before or
after the arguments. After --, each word is an argument.
`
}

// cmdHelp prints the top help, the help of a command, or that of each command of a
// first word.
func cmdHelp(c *call) error {
	name := strings.Join(c.rest, " ")
	if name == "" {
		return put(c.stdout, topHelp())
	}
	if cmd := find(name); cmd != nil {
		return put(c.stdout, cmd.help())
	}
	commands := commandsOf(name)
	if len(commands) == 0 {
		return &nameError{name}
	}
	texts := make([]string, 0, len(commands))
	for i := range commands {
		texts = append(texts, commands[i].help())
	}
	return put(c.stdout, strings.Join(texts, "\n"))
}

func cmdVersion(c *call) error { return put(c.stdout, fmt.Sprintln(version.Version)) }
