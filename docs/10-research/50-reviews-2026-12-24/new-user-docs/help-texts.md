# Help texts and error messages (proposal)

Paths are relative to the repository root, at main `4e78abfc`.
Marks: **[S2a1-A/B/C]** = the command comes with that landing of the
start-stop task. **[not built]** = no plan has it.

## 1. Behaviour of help

Today (run with a scratch binary): `agent-team --help`, `-h` and `help`
print `agent-team: unknown command "--help"` with exit 2
(`cmd/agent-team/main.go:78-80`). `agent-team build --help` prints
`agent-team build: flag: help requested` with exit 2
(`cmd/agent-team/commands.go:123-126`, `main.go:91`).

Proposed rules:

1. `agent-team help`, `--help` and `-h` print the top help on stdout. Exit 0.
2. `agent-team help <command>`, `<command> --help` and `<command> -h`
   print the help of the command on stdout. Exit 0.
3. `agent-team` with no argument prints the top help on stderr. Exit 2 (as today).
4. A usage error prints the error, the usage line, and
   `Run "agent-team help <command>" for the flags.` on stderr. Exit 2.
5. `agent-team task` with no or an unknown second word prints the help of `task`.

## 2. Top help

Replaces the constant `usage` (`cmd/agent-team/main.go:21-31`).

```text
agent-team runs a team of coding agents in a git repository.

Usage: agent-team <command> [flags] [arguments]

Set up a project:
  lock         Pin each library and tool to an exact version
  update       Move libraries and tools to their newest versions
  fetch        Download what the lock file pins

Look at a team:
  validate     Check a team. Write nothing in the project.
  explain      Print the full configuration of one member

Run a team:
  build        Write a session folder and print its path
  start        Start the team of a session folder
  hc           Run one hc command on a running team
  stop         Stop the team of a session folder

Other:
  task check   Check the task files of a task folder
  version      Print the version
  help         Show help for a command

First steps:   agent-team lock, then agent-team build, then agent-team start <session>
More help:     agent-team help <command>
```

`start`, `hc` and `stop` are **[S2a1-A]**. Before landing A, leave out
these 3 lines and end "First steps" at `build`.

## 3. Help of each command

### lock

```text
Usage: agent-team lock

Pin each library and tool of the project to an exact version, and write
.agent-team/agent-team.lock. Entries that did not change keep their version.

Run it after you create or change .agent-team/project.yaml, and when
another command tells you to. The first run needs network access.
```

### update

```text
Usage: agent-team update [name...]

Move the named libraries and tools to their newest versions. With no
name, move all. Check each team with the new versions, then write the
lock file. If a team fails, the lock file does not change.

  name    A library name from project.yaml, or a tool source
          (codegraph, plain-english, superpowers, tokeneconomizer)
```

### fetch

```text
Usage: agent-team fetch

Download each library and tool that the lock file pins into the cache.
"build" does this too. Use "fetch" before you work with no network.
```

### validate

```text
Usage: agent-team validate [--team T]

Check that a team and the task file templates of the project are valid.
Write nothing in the project. Print "ok <team>" on success.

  --team T    The team, for example core:teams/default or teams/review.
              Default: default_team of project.yaml, else core:teams/default.
```

### explain

```text
Usage: agent-team explain [--team T] --member M

Print what one member gets: its merged persona, its effective
configuration, and each file that contributed. The output is long.

  --member M  The name of the member, for example lead (required)
  --team T    The team. Default: as for "validate".
```

### build

```text
Usage: agent-team build [--team T] [--session-file F] [--id ID]

Download what the lock file pins, write a new session folder in
.agent-team/sessions/, and print its path. A session folder holds the
configuration of one team start.

  --team T          The team. Default: as for "validate".
  --session-file F  A YAML file with changes for this session only
  --id ID           The name of the session folder: 1 to 63 lowercase
                    letters, digits and hyphens, with no hyphen first.
                    Default: the team name, the time and 4 characters.

Next: agent-team start <path>
```

The line `Next:` is **[S2a1-A]**. The rule for `--id` is that of
`session.ValidID` (`internal/session/session.go:230-233`). After landing A,
a team name of more than 28 characters gives a core name that `hc` refuses
(plan, section 2).

### start **[S2a1-A]**

```text
Usage: agent-team start [--task FILE] [--hc-prefix P] <session>

Start the team of a session folder in a herdr core of its own. Return
when each member is ready, after at most 120 seconds.

  <session>         The path that "agent-team build" printed
  --task FILE       Give the text of FILE to the lead as its first message
  --hc-prefix P     The start of the core name. Default: agent-team-

Before the first start, make a token for the members:
  claude setup-token
  read -rs CLAUDE_CODE_OAUTH_TOKEN && export CLAUDE_CODE_OAUTH_TOKEN
The team cannot share your Claude login. "start" does not check the token.

If a member shows a dialog, "start" prints its screen and exits 1. The
team still runs. Attach to the member and answer, or stop the team.
```

`--app` **[S2a1-C]** adds the line:
`--app  Open the herdr app window and show the team in it`.

### hc **[S2a1-A]**

```text
Usage: agent-team hc <session> -- <hc arguments>
       agent-team hc --print-env <session>

Run one hc command on the team of a session folder. Exit with the code
of hc.

  <session>      The path that "agent-team build" printed
  --print-env    Print the environment of the team as shell lines.
                 Use them only in a subshell: git and gh read XDG_CONFIG_HOME.

Examples:
  agent-team hc <session> -- ls                    list the members
  agent-team hc <session> -- attach lead           open the lead (ctrl+\ detaches)
  agent-team hc <session> -- read lead             show the screen of the lead
  agent-team hc <session> -- send lead "<text>"    send a message to the lead
```

### stop **[S2a1-A]**

```text
Usage: agent-team stop [--keep] <session>

Stop the team of a session folder. The transcripts of the members stay
in .agent-team/state/<team>/claude/.

  <session>   The path that "agent-team build" printed
  --keep      Keep the session folder                      [S2a1-B]

Close the herdr app window of the team first. Run "stop" from a terminal
that is not a pane of the team.
```

### task check

```text
Usage: agent-team task check [--landing] <task folder> [<file>...]

Check the task files of a task folder against the templates of the
project in the current folder. Print each problem. Exit 1 if there is
a problem. The lead of a team runs this command.

  <task folder>  A task folder in the work folder of the team
  <file>         The name of one task file, with no folder. Default: all.
  --landing      Check only if the findings let the task land

Put --landing before the task folder.
```

### version

```text
Usage: agent-team version

Print the version of agent-team.
```

### init **[not built]**

A draft, if the lead takes `init` into a task:

```text
Usage: agent-team init

Create .agent-team/project.yaml in the current folder, with the default
team, then run "agent-team lock". Refuse if the file exists.

Next: agent-team build
```

## 4. Error messages

`<…>` is a value. Each new text names the cause first and the next step
last. Rows 1 to 14 are in code today. Rows 15 to 22 are from the S2a1
plan (`docs/80-development/plans/2026-12-23-start-stop-plan.md` in the
task worktree); the code can differ.

| # | Source | Old text | New text |
|---|---|---|---|
| 1 | `cmd/agent-team/main.go:80` | `agent-team: unknown command "--help"` + usage, exit 2 | The top help on stdout, exit 0 (section 1) |
| 2 | `cmd/agent-team/commands.go:123-126`, printed at `main.go:91` | `agent-team build: flag: help requested` | The help of the command on stdout, exit 0 |
| 3 | `cmd/agent-team/commands.go:123-126` (text of the Go `flag` package) | `agent-team validate: flag provided but not defined: -bogus` | `agent-team validate: unknown flag --bogus` + the usage line |
| 4 | `cmd/agent-team/main.go:68-80` | `agent-team: unknown command "task"` | `agent-team task: add a subcommand: task check` |
| 5 | `internal/project/project.go:33`, `:158` | `no .agent-team/project.yaml found from <folder>` | `<folder> is not in an agent-team project. Go to your project, or create .agent-team/project.yaml with the content {}` |
| 6 | `internal/project/project.go:150` (the text is from the schema check) | `<path>/project.yaml: /: got null, want object` | `<path>/project.yaml is empty. The smallest valid content is {}` |
| 7 | `internal/project/lock.go:57` | `core changed (0.1.0 → 0.1.0); run agent-team lock to accept` | `the built-in library of this agent-team is not the locked one (locked <version> <hash>, now <version> <hash>). Run agent-team lock to accept it` |
| 8 | `internal/locking/sources.go:90` | `warning: tokeneconomizer: track branch; agent-team update will move it` | `note: tokeneconomizer has no releases. It stays at the locked commit until you run agent-team update` |
| 9 | `internal/library/library.go:21` (seen as `project:teams/default not found`) | `project:teams/default not found` | `no team teams/default in the project. Teams: <list>. Did you mean core:teams/default?` |
| 10 | `cmd/agent-team/commands.go:52`, `:430` | `no such member: "nobody" in team core:teams/default` | `team core:teams/default has no member "nobody". Members: adversarial-reviewer, developer, lead, reviewer` |
| 11 | `internal/session/session.go:63` | `invalid session id Bad ID` | `"Bad ID" is not a valid --id. Use 1 to 63 lowercase letters, digits and hyphens, with no hyphen first` |
| 12 | `internal/session/session.go:78` | `session x already exists` | `the session folder <path> exists. Use another --id` |
| 13 | `internal/locking/errors.go:36` | `unknown library or source nope` | `"nope" is not a library or a tool source. Names: <list>` |
| 14 | `cmd/agent-team/commands.go:55`, `:312` | `a flag goes before the task folder: "--landing"` | Accept the flag in each position. Else: `put --landing before the task folder` |
| 15 | plan, section 2 | `<path> is not a session folder` | `<path> is not a session folder. Give the path that agent-team build printed (.agent-team/sessions/<id>)` |
| 16 | plan, section 2 | The name `CLAUDE_CODE_OAUTH_TOKEN`, and `claude setup-token` | `CLAUDE_CODE_OAUTH_TOKEN is not set. The team cannot share your Claude login. Run claude setup-token, then export the token in this shell` |
| 17 | plan, section 3.1 | `the team runs already` | `the team runs already.` + the attach and stop lines of the success output |
| 18 | plan, section 4.1, step 4 | `a core ran already` | `a herdr core with the name <name> ran before the start. Run agent-team stop <session>, then start again` |
| 19 | plan, section 4.3 | `the team did not start: run agent-team start` | `this session has no start record. Run agent-team start <session>` |
| 20 | plan, section 2, "The lock" | (text not fixed in the plan) | `another start or stop of this session runs. Wait until it ends` |
| 21 | plan, section 5, macOS | `stop` exits 1 and says that it cannot confirm the end | `sent the stop to <core>. This system has no check for the end of a core.` The exit code is an owner decision (notes.md). |
| 22 | plan, section 4.1, output | (no line) | Add to the success output: `the token was not checked. A wrong token shows in the first turn of a member` |

Kept as models: `no agent-team.lock; run agent-team lock`
(`internal/project/lock.go:28`), `built by an older agent-team: build
again`, `close the window first`, and `--task needs a hub: set
messages.hub in the team, and build again` (plan).
