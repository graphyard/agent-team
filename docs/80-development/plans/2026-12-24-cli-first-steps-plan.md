# Plan: help, a first step, and errors that say what to do next

Date: 2026-12-24. Item: [B-246](../backlog/done/B-246.md). Branch: `task/2026-12-24-cli-first-steps`, start tip
`3859010e`. The code starts after `start` and `stop` are on `main`. This plan reads them on their branch at
`37d29ac3`, which is not finished: the help of `start`, `status`, `hc` and `stop`, message rows 6 and 23, and
the steps after the build in the quick start come from there, and are compared again after the rebase.

There is no product code here. A line "Tried on" names a throwaway program in `outputs/data-developer/` of the
task folder. They ran on Linux with git 2.53.0 and Go 1.27.5. T1 to T6 are the criteria of the task.

## 1. The help

One table in the new file `cmd/agent-team/help.go` has each command: its name, group, line, text, flags and
arguments. A flag has a name, the word for its value, and a text. `parse` registers the flags of this table
with the package `flag`, and the usage line, the top help and the help of a command are made from it. So no
second list exists: the constant `usage`, the field `synopsis` and the special case of `version` go.

| Form | Prints | Stream | Exit |
|---|---|---|---|
| `agent-team help`, `--help`, `-h` | the top help | stdout | 0 (today 2) |
| `help <command>`, `--help <command>`, `<command> --help`, `<command> -h`, also with other arguments | the help of the command | stdout | 0 (today 2) |
| `help task`, `task --help` | the help of the two commands of `task` | stdout | 0 (today 2) |
| `agent-team` | the top help | stderr | 2 |
| `help <wrong name>`, `<wrong name>`, `task`, `task <wrong name>` | message row 1 or 2 | stderr | 2 |
| `hc <session> -- --help` | what `hc` prints: the word is after `--` | of `hc` | of `hc` |

A command reads its words from the left. So `build --bogus --help` is an error about `--bogus`, and in
`build --id -h` the word `-h` is the value of `--id`, as in each program with the package `flag`. A failed
write of the help exits 1.

The texts, as the model prints them (`help.out`), with at most 80 characters in a line. In the help of a
command, the empty lines after the usage line and before the rows are left out here.

```text
agent-team runs a team of coding agents in a git repository.

usage: agent-team <command> [flags] [arguments]

Set up a project:
  init          write .agent-team/project.yaml and run lock
  lock          pin each library and tool to one version
  update        move libraries and tools to their newest versions
  fetch         download what the lock file names

Look at a team:
  validate      check a team and the templates of the task files
  explain       print what one member gets, or list the members

Run a team:
  build         write the session folder of a team and print its path
  start         start the team of a session folder
  status        print the state of each member of a running team
  hc            run one hc command on a running team
  stop          end a running team

Task folders (the lead of a team runs these):
  task check    check the files of a task folder
  task cleanup  archive a finished task and remove its folder

Other:
  help          print this text, or the help of a command
  version       print the version

First steps: agent-team init, then agent-team build. Each one names the next.
The flags of a command: agent-team help <command>. A flag can stand before or
after the arguments. After --, each word is an argument.
usage: agent-team init
Run it once, in the root of your git repository. It writes
.agent-team/project.yaml, and then does what lock does. It never writes over
project.yaml or agent-team.lock. lock adds its lines to .agent-team/.gitignore.
If the lock fails, run init again: it goes on where it stopped.
usage: agent-team lock
Writes .agent-team/agent-team.lock. Entries that did not change keep their
version. Run it after a change of project.yaml, and when a command tells you to.
The first run downloads the tools.
usage: agent-team update [<name>...]
Moves the named libraries and tools, or all of them, and checks each team with
the new versions. If a team fails, the lock file does not change. A tool that
project.yaml pins does not move.
  <name>  a library of project.yaml, or a tool source
usage: agent-team fetch
Puts each locked library and tool in the cache. build does this too. Use fetch
before you work with no network.
usage: agent-team validate [--team T]
Merges the files of the team and checks them, and checks the task file templates
of the project. It writes no session. Prints "ok <team>".
  --team T  the team. Default: the one of project.yaml, or core:default
usage: agent-team explain [--team T] [--member M]
Prints the merged persona of a member, its effective configuration and the files
that they come from. Without --member, it lists the members of the team.
  --team T    the team. Default: the one of project.yaml, or core:default
  --member M  the name of the member
usage: agent-team build [--team T] [--session-file F] [--id ID]
Fetches what the lock file names, and writes a new folder in
.agent-team/sessions/ with the configuration of each member. stdout has only the
path of the folder.
  --team T          the team. Default: the one of project.yaml, or core:default
  --session-file F  a YAML file with changes for this session only
  --id ID           the folder name: lowercase letters, digits and hyphens
usage: agent-team start [--task F] [--hc-prefix P] <session>
Starts a herdr core for the session and each member in it, and returns when each
member is ready. The members need a token in CLAUDE_CODE_OAUTH_TOKEN, also when
you are logged in: claude setup-token makes one.
  --task F       a file: the lead gets its text as the first message
  --hc-prefix P  the start of the core name. Without it: agent-team-
  <session>      the path that build printed
usage: agent-team status [<session>]
Prints one line for each member, and the screen of each one that waits for you,
failed or ended.
  <session>  the path that build printed. Default: the team that runs.
             On macOS, name the session
usage: agent-team hc [--print-env] [<session>] [-- <args>]
Runs hc on the core of the team, and ends with its exit code. Each word after --
goes to hc with no change. Examples, to open the lead (ctrl+\ detaches) and to
send it a message:
  agent-team hc <session> -- attach lead
  agent-team hc <session> -- send lead "Fix the typo."
  --print-env  print the environment of the core, for use in a subshell
  <session>    the path that build printed. Default: the team that runs.
               On macOS, name the session
usage: agent-team stop [<session>]
Ends each member and the herdr core. The session folder stays. Run it in a
terminal outside the team, and close the window of the herdr app first.
  <session>  the path that build printed. Default: the team that runs.
             On macOS, name the session
usage: agent-team task check [--landing] <task folder> [<file>...]
Checks each task file, and prints each problem. Exits 1 if there is one. The
templates are those of the project where you run it, not of the task folder.
  --landing  check only if the findings and the status let the task land
  <file>     the name of a task file, with no folder. Without it: each file
usage: agent-team task cleanup [--apply] [--keep-branch] <task folder>
Prints what goes, and why it may go. With --apply, it copies the task files to
the archive, and removes the task folder, its worktrees and its branch. It
refuses when something has no copy.
  --apply        do it, and do not only print it
  --keep-branch  keep a branch that did not land
usage: agent-team help [<command>]
agent-team <command> --help prints the same text.
usage: agent-team version
Prints the version of agent-team, which is also that of its built-in library.
```

## 2. A flag before or after the arguments

The rule for each command: **the first `--` ends the flags. Before it, a flag can stand anywhere.** After it,
each word is an argument, and for `hc` each word goes to `hc` with no change. `parse` cuts at the first `--`,
then calls `FlagSet.Parse` again after each argument. The command word itself stays first:
`agent-team --apply task cleanup` is an unknown command, so the guard and the rule
`Bash(agent-team task cleanup*)`, which read the first words, see what they see today.

Tried on: `cliproto/main.go forms`, 71 command lines (`forms.out`). It is a model of `parse` only: no command
runs. The cases that the brief names:

| Command line | Result |
|---|---|
| `start S --task F`, `start --task F S`, `start S --task=F`; `task cleanup D --apply` | the task `F` and the session `S`; the switch is on |
| `task cleanup D --apply=x` | exit 2: `the flag --apply takes no value` |
| `task check D -- -a.md`, `task check -- -D -a.md` | the names with a dash are arguments |
| `task check D -a.md` | exit 2: `unknown flag --a.md` (today: a flag goes before the task folder) |
| `build --id --` | exit 2: `the flag --id needs a value`. `--id=--` gives the value `--` |
| `hc S -- send lead -- --print-env`; `hc S --print-env` | `hc` gets `send lead -- --print-env`; the switch is on (today an error) |
| `hc S ls --all` | exit 2: `unknown flag --all`, with the usage line that shows `-- <args>` |

Two forms change their meaning: a value that is exactly `--` now needs the form with `=`, and
`task cleanup D --apply` removes the task, where it was an error (CQ-1).

## 3. `agent-team init`

`init` takes no argument and works in the current folder. It asks git with one call of `gitcache.Command`,
`git rev-parse --show-toplevel --show-prefix`: the folder is the root when the prefix is empty. That helper
drops `GIT_DIR`, with which plain git takes a subfolder for the root (`initgo.out`).

It makes `project.yaml` with its text in one step: it writes a temporary file in `.agent-team/`, gives it the
name with `os.Link`, and removes the temporary name. The link fails when the name is there. Then `init` reads
that file and goes on. If the file system refuses links, `init` makes the file with `O_CREATE|O_EXCL`. It
calls the function of `lock` only when there is no lock file. Before it writes, `init` looks at `.agent-team`,
`project.yaml` and `agent-team.lock`, and refuses a link. This look gives no protection against a change at
the same time.

The file has a comment that says to commit it with the lock file, and the line `schema: 2`, below which a user
adds keys. After `{}`, keys are lost: tried on `{}` and `default_team: nope`, `validate` exits 0 (`team.out`).

Tried on: `initmodel.py`, 18 folders with two runs each, and a kill and a second run at 7 points
(`initmodel.out`). Its git is real, and its lock is a stub that writes only the lock file. In it, no file that
was there changed. `initgo.out` has the real `lock` with the fixture core: 20 times two runs at one time. It
adds its lines to a `.gitignore` of the user. `gitroot.py` has 9 folders. "Next" is the line
`Next: agent-team build`.

| What is there | What it does and writes | A second run |
|---|---|---|
| The root, also of a linked worktree or of a nested repository, with no `.agent-team/` | Makes the folder, `project.yaml`, then the lock. Exit 0, Next | Changes nothing. Exit 0, Next |
| `.agent-team/` with no `project.yaml` | The same in the folder that is there | The same |
| `project.yaml` with no lock file | Keeps it and runs the lock. Exit 0, Next | The same |
| `project.yaml` and a lock file | Changes nothing. Exit 0, Next. It does not accept a new built-in library: `build` says so when the lock is old | The same |
| A lock file with no `project.yaml` | Writes `project.yaml`, keeps the lock. Exit 0, Next | The same |
| The lock fails, for example with no network | `project.yaml` stays. Exit 1, message row 22 | Goes on with the lock |
| `project.yaml` is empty, has only comments or `null`, or is not valid | Exit 1 with the error that each command gives (row 9) | The same |
| `.agent-team`, `project.yaml` or `agent-team.lock` is a link, or is not a folder or a file | Exit 1, row 20. Nothing written | The same |
| A subfolder of a repository | Exit 1, row 18, names the root. Nothing written | The same |
| No repository, a bare one, or a folder in `.git/` | Exit 1, row 19 with the text of git. Nothing written | The same |
| Below another project, with no own `project.yaml` | Exit 1, row 21, names the project. Nothing written | The same |
| A read-only folder | Exit 1 with the path and the error of the system. Nothing written | The same |
| The write of `project.yaml` fails | Removes the temporary file, exit 1. The folder stays | Goes on |
| A kill at any point | At most a temporary file stays in `.agent-team/`. With no links in the file system, `project.yaml` can stay empty | Goes on. For an empty file, row 9 says what to write |
| Two runs at one time | Each one uses the `project.yaml` that is there first, and both write the same lock file. Both exit 0, Next. With no links in the file system, one can end with row 9 | Changes nothing |

## 4. The team that a name means

A reference with a `:` means what it means today. The rule for a name with none, such as `default` or
`teams/default`, in `--team` and in `default_team`:

1. The team of the project, as today. A project file with `patches:` is no team of its own.
2. Else, the one library that has the team: the built-in one or an extension library.
3. Else, with more than one, an error that lists them (row 17).
4. Else, "no team", with the list of all teams (row 16).

Tried on: `overlay.py` with this rule in a copy of `team.go`, 24 forms before (`today.out`) and after
(`team.out`). The tests of the four packages that read a team pass with it (`team-suite.out`).

| Form | Today | New |
|---|---|---|
| none, `core:default`, `core:teams/default`, `core:teams/default.yaml`, `ext:only`, `ext:default` | the named team | the same |
| `dev`, `teams/dev`, `project:dev`, `project:teams/dev` | the team of the project | the same |
| `default`, only the built-in library has it, also with a project patch of it | not found | `core:teams/default`, with the patch |
| `default`, the project has a team of that name | the team of the project | the same |
| `default`, the built-in library and `ext` have it | not found | row 17 |
| `only`, one extension library has it | not found | `ext:teams/only` |
| `nope`, `core:nope`, `none:default`, `Dev`, `personas/lead` | not found | row 16 |
| `../x`, `:x`, `core:`, `core:personas/lead` | an error on the form or the file | the same |

## 5. The messages

Paths are on the start tip; `S:` is the branch of `start` and `stop`. `lib/`, `loc/`, `proj/`, `res/`, `ses/`,
`src/` and `cmd/` stand for `internal/library/`, `internal/locking/`, `internal/project/`,
`internal/resolve/`, `internal/session/`, `internal/sources/` and `cmd/agent-team/`. If a row says nothing
else, the text comes after `agent-team:` on stderr, with exit 1. No script, no prompt and no rule of the guard
reads one of these texts.

| # | Old text and place | New text | Readers of the old text |
|---|---|---|---|
| 1 | `unknown command "x"` and the usage, `cmd/main.go:86`, `:111` | The same first line, then `Run agent-team help for the commands.` Exit 2 | `cmd/main_test.go:126`, `:156` |
| 2 | `"task" is no command: the commands of task are ...` and the usage, `cmd/main.go:120` | The same first line, then `Run agent-team help task.` Exit 2 | `cmd/taskcleanup_test.go`, `TestTaskNeedsACommand`; `S:cmd/taskcheck_test.go:260`, `:261` |
| 3 | `flag provided but not defined: -x`, `flag needs an argument: -x`, `invalid boolean value ...`, from the package `flag` | `unknown flag --x`; `the flag --x needs a value`; `the flag --x takes no value`. The usage line stays below. Exit 2 | none has the text |
| 4 | `a flag goes before the task folder: "--x"`, `cmd/commands.go:59`, `:368` | Goes: the flag is accepted, or it is row 3 | `cmd/taskcheck_test.go:248`, `:249`; `cmd/taskcleanup_test.go:179`, `:181` |
| 5 | `takes no arguments` for `version`, `cmd/main.go:80` | `unexpected argument "x"`, as for each command. Exit 2 | none has the text |
| 6 | `give one session folder, after the flags`, `S:cmd/commands.go:66` | `give one session folder`. Exit 2 | none has the text |
| 7 | `--member is required`, exit 2, `cmd/commands.go:55` | With no `--member`, it goes: `explain` prints the name of each member on stdout, one on a line. Exit 0. With an empty value: `the flag --member needs a value`, exit 2 | `cmd/main_test.go:134` |
| 8 | `no .agent-team/project.yaml found from <folder>`, `proj/project.go:33`, `:163` | `no .agent-team/project.yaml found from <folder>: go to your project, or run agent-team init in the root of your git repository` | `cmd/main_test.go:227`, `cmd/taskcheck_test.go:300`, `proj/project_test.go:96` |
| 9 | `<file>: /: got null, want object` for `project.yaml`, `proj/project.go:156` | `<file> has no settings: write the line schema: 2 in it` | none for this file |
| 10 | `core changed (0.1.0 → 0.1.0); run agent-team lock to accept`, `proj/lock.go:57` | `the built-in library changed: the lock file has 0.1.0 (bd4dfffd), this agent-team has 0.1.0 (4c06fd0a). Run agent-team lock to accept it`. The 8 characters are the start of the content hash | `proj/project_test.go:377`, `cmd/main_test.go:779`, `README.md:99`, design section 7.2 |
| 11 | `<source>: the core declaration changed; run agent-team lock`, `proj/lock.go:99` | `<source>: its declaration in the built-in library changed; run agent-team lock` | `proj/project_test.go:580` |
| 12 | `warning: <source>: track branch; agent-team update will move it`, `loc/sources.go:90` | `note: <source> has no releases: it stays at the locked commit until you run agent-team update`. Exit 0. The warning for a library at a branch stays: the user chose it | `loc/sources_test.go:50`, `cmd/main_test.go:921`, design section 7.2, `docs/25-tool-sources.md:293` |
| 13 | `invalid session id Bad ID`, `ses/session.go:63` | `invalid session id "Bad ID": use 1 to 63 lowercase letters, digits and hyphens, and no hyphen first` | `ses/session_test.go:916`, `:917` |
| 14 | `session x already exists`, `ses/session.go:78` | `the session folder <path> already exists: use another --id` | `ses/session_test.go:879`, `:880` |
| 15 | `no such member: "x" in team <team>`, `cmd/commands.go:56`, `:484`; `unknown library or source x`, `loc/errors.go:36`; `unknown source x`, `src/version_errors.go:79` | The same text, then `. Members: a, b`, `. Names: a, b` or `. Sources: a, b` | `loc/locking_test.go:219`, `loc/sources_test.go:283`, `:662`, `:915`, `src/resolve_test.go:475`, `res/sources_test.go:171`, `:180`, design section 7.4, `docs/25-tool-sources.md:269` |
| 16 | `project:teams/x not found`, `library x: not found`, `lib/library.go:269`, from `res/team.go:198` | `no team "x". Teams: core:teams/default, project:teams/dev`, for a team only | `res/team_test.go:125`, `:159` |
| 17 | (new) | `more than one library has the team default: core:teams/default, ext:teams/default. Give the full name` | none |
| 18 | (new) | `this is a subfolder of the repository <root>: run agent-team init there` | none |
| 19 | (new) | `init needs the root of a git repository, and git says: <text>. Go to your repository, or run git init first` | none |
| 20 | (new) | `<path> is a link: init changes nothing here`, or `is no folder`, `is no file` | none |
| 21 | (new) | `this folder is below the project <folder>, and its commands use that one. For a project of its own, write .agent-team/project.yaml here with the line schema: 2, then run agent-team init` | none |
| 22 | (new) | `<error of the lock>`, then the line `project.yaml is there and the lock file is not: run agent-team init again` | none |
| 23 | `this system has no /proc, so stop cannot confirm the end of the core <core>: ...`, exit 1, `S:internal/teamcore/stop.go:298` | When the user names the session and `hc server stop` had the exit code 0: `stopped <core>` and the `kept` lines on stdout, `warning: this system has no /proc, so stop cannot confirm the end of the core, and it cannot see a core that a member started` on stderr, exit 0. Else as today | `S:internal/teamcore/stop_internal_test.go:641`, `S:docs/40-orchestrator.md:267`, `S:docs/90-decisions/0053-start-and-stop.md:104` |
| 24 | `data folder <path> has the character "*", which a tool rule cannot hold`, `res/workroot.go:83` | The same text, then `: set XDG_DATA_HOME to a folder with none of * ? [ ] \ , '` | `res/team_test.go:553`, `docs/30-team-workflow.md:199` (stays true) |
| 25 | `project root <path> has the character "*", which a tool rule cannot hold`, `res/workroot.go:205` | The same text, then `: rename or move the project, so that its path has none of * ? [ ] \` | `res/team_test.go:765`, `:805` |
| 26 | (no line) after `lock` and `init` | `Next: agent-team build` on stderr, exit 0 | `cmd/main_test.go`, `mustOK`: it wants an empty stderr |
| 27 | (no line) after `build` | `Next: agent-team start '<path>'` on stderr. stdout has only the path (CL-3) | the same |
| 28 | `core: ...`, `hash core library`, `create core cache`, `write core library`, `install core library`, `only the core library can declare sources`: `lib/core.go:85`, `:92`, `:148`, `:152`, `:179`, `:185`, `lib/library.go:34`, `loc/locking.go:127`, `loc/sources.go:336`, `:340`, `res/env.go:147`, `:151` | `built-in library` in place of `core` and `core library` (CQ-3) | `lib/sources_test.go:62` |

A list has all names, sorted, on one line, or `none`. It has no limit: a cut list can hide the wanted name.
One function, `sources.NameList`, writes it: `internal/library` imports `internal/sources`, whose errors
need the list too. A failed write of a `Next:` line changes no exit code, so that
`build 2>&-` works as today. `unknown core tool <name>` stays: it is about the key `core_tools`.

## 6. README, guide and glossary

The README starts with one sentence and then this section. "Install" stays below it, with the prerequisites.

````markdown
## Quick start

You need the programs of [Prerequisites](#prerequisites) and a Claude subscription. [Install](#install)
agent-team, and go to the root of your git repository. Then set up the project and build the default team:

```bash
agent-team init
dir=$(agent-team build)
```

Make a token for the team, one time. The team needs it also when you are logged in:

```bash
claude setup-token
```

Then run this line, paste the token and press Enter. The token does not show:

```bash
read -rs CLAUDE_CODE_OAUTH_TOKEN && export CLAUDE_CODE_OAUTH_TOKEN
```

Start the team, give the lead a task, and open its terminal, where it asks you its questions. ctrl+\ detaches:

```bash
agent-team start "$dir"
agent-team hc "$dir" -- send lead "Add a --version flag to the command line."
agent-team hc "$dir" -- attach lead
```

Stop the team when the work is done:

```bash
agent-team stop "$dir"
```

The [user guide](docs/07-user-guide.md) has each step in detail and [a small
task](docs/07-user-guide.md#a-small-task). The [glossary](docs/08-glossary.md) explains the words.
````

**How a test runs it.** `TestQuickStart` puts the test program on the `PATH` as `agent-team`: a `TestMain`
then runs `run` with the fixture core, so no network is used. The first block runs as written, in bash, in an
empty git repository, and must give a session folder. A test cannot run the other four: `claude setup-token`
opens a browser, and the rest needs herdr, a terminal or a real token. There it checks that each `agent-team`
line is accepted. The test also goes over each `bash` block of the README and of the guide, and compares their
number with a fixed one. It refuses a comment, because zsh gives its words to the command. It refuses a line
after one that reads the terminal (`claude setup-token`, `read`, `hc ... attach`), because that program gets
the line. And it refuses an `hc`, `status` or `stop` with no session, which fails on macOS. The owner runs all
blocks one time before the landing. Tried on: `shells.py` types each block of this plan into an interactive
bash and zsh on Linux. `agent-team` and `claude` are stubs that record their arguments, and the token is no
real one (`shells.out`). The old text fails there.

**What leaves the README**, with no change of its meaning, and "built-in library" for "core library":

| Part of the README | Goes to |
|---|---|
| The table of the commands, and the text on the caches | Nowhere: `agent-team help` and section 10 of the design have both. One line names them |
| "Run a team under herdr": project, build, code index, token, messages, permission modes, stop | `docs/07-user-guide.md`, "Run a team". It says: "On macOS, name the session in `status`, `hc` and `stop`: there, agent-team cannot look for the team that runs" |
| "Watch the team in the herdr app" | The guide, the same title |
| "Protocols" | The guide, "Change the team" |
| "Project layout" | The guide, the same title |
| (new) A small task, from the request to the landing: at most 40 lines, the facts come from the lead (CL-5), and the owner reads it before the landing (CQ-4) | The guide, "A small task" |
| Prerequisites, Install, Third-party code, Development | They stay. The new pages are at the top of `docs/`, as the others today: `B-250` moves them all |

**The glossary**, `docs/08-glossary.md`, linked from the README, the guide and `docs/05-overview.md`:

| Word | Meaning |
|---|---|
| built-in library | The personas, teams and rules inside the program `agent-team`. A reference to it starts with `core:`, and the design pages call it the core library |
| herdr core | The server process of herdr in which the members of one team run. It is not the built-in library |
| hub | The member that gets your messages and hands out the work. In the default team this is `lead`. The key is `messages.hub` |
| landing | The push of a finished task to the default branch. The verdict before it is `merge` or `no merge` |
| lock | `agent-team lock` pins each library and tool to one version, in the file `agent-team.lock`. `run.lock` in a session folder is another thing: it keeps two commands from working on one session |
| project | A folder with `.agent-team/project.yaml`, most often the root of a git repository |
| session | The folder that one `agent-team build` writes, with the configuration of each member. `HC_SESSION` is the name of a herdr core, and a conversation of Claude Code is a session of its own |
| session file | A YAML file with changes for one build (`--session-file`). It is not the session folder |
| state | `.agent-team/state/`: what the tools and the members keep between two sessions, such as transcripts |
| work folder | The folder outside the repository with one task folder for each task: briefs, reports and worktrees |

## 7. The text of ADR 0054

````markdown
# ADR 0054: Help, a first step and the next step on the command line

- Status: Accepted
- Date: 2026-12-25
- Amends: [ADR 0037](0037-task-file-templates.md) (a flag after the task folder), [ADR
  0053](0053-start-and-stop.md) (the exit code of `stop` with no `/proc`)

## Decision

- **`agent-team help [<command>]`**, `--help` and `-h` print the help on stdout and exit 0. The help, the
  usage line and the flags of a command come from one table in the code.
- **`agent-team init`** writes `.agent-team/project.yaml` in the root of a git repository, and runs `lock`
  when there is no lock file. It never writes over `project.yaml` or `agent-team.lock`, and refuses when one
  of them or `.agent-team` is a link. `lock` adds its lines to `.agent-team/.gitignore`. It refuses in a
  subfolder, outside a repository and below another project. A second run goes on where the first one stopped.
- **A flag stands before or after the arguments**, in each command. The first `--` ends the flags.
- **A team name with no library** means the team of the project, else the one library that has it. With more
  than one, it is an error.
- **`lock`, `init` and `build` name the next command**, on stderr. stdout of `build` has only the path.
- **Exit codes.** Each form of the help: 0, not 2. `explain` with no `--member` lists the members: 0, not 2;
  an empty name stays an error. `stop` with no `/proc`: 0 with a warning, not 1, when the user names the
  session and `hc` accepted the stop. A flag after the arguments: no usage error any more.
- **A text for a user says "built-in library"** for the core library. The prefix `core:` stays.

## Rejected alternatives

| Rejected | Reason |
|---|---|
| A framework for the command line | A new dependency for one table and one loop |
| Help texts next to the flags, in a second list | The two differ after the first change that forgets one |
| `init` in a subfolder writes to the root, or makes a project there | A write to a place that the user did not name |
| `init` in a folder outside a git repository | The members work in git worktrees, and a task lands with a push. So a team outside a repository can do no task |
| `init` below another project prints only a note | Each command there would use another project from then on |
| `init` also renews an old lock file | A new built-in library is accepted only by `lock`, as a step that the user chooses |
| `{}` as the first content of `project.yaml` | A key that a user adds below it is lost with no message |
| `--team default` always means the built-in team | A project with a team of this name gets another team than today |
| The built-in library wins over an extension library | The user sees no sign that the other team was meant |
| The next command on stdout | `dir=$(agent-team build)` gets two lines |
| `stop` with no `/proc` exits 1 | On macOS each stop is a failure for a caller, also a good one |
| The rename of `core:` | Each project file and lock file has it |

## Rationale

A new user had no way to the first session but the README: the help was an error, and no command made the
project file. A person reads the end of an error first, so the next step stands there. The warning of `stop`
says what was not checked, and a caller that must know it reads stderr.

## Related

- [Commands](../20-config-generator.md#10-commands), [Files](../20-config-generator.md#72-project-files)
- [User guide](../07-user-guide.md), [Glossary](../08-glossary.md)
````

## 8. The work, in order

Each commit starts with its failing tests, and has its docs. All of them come after the rebase (CL-1). The
help of W1 does not name `init`, a team by its name or a next command: those lines come with W3 and W4.

| # | Commit | Files | Tests that fail first | Serves |
|---|---|---|---|---|
| W1 | Help for each command, and a flag in each place | `cmd/agent-team/`: `help.go` (new), `main.go`, `commands.go`, the tests; design sections 10, 10.1, 10.2; ADR 0054, its index, the status lines of ADR 0037 and 0053 | `TestHelpForms`: each form of section 1, with exit code, stream and first line. `TestHelpHasEachFlag`: each of the 10 flags on each of the 15 commands, 150 cases: a command takes a flag if and only if its printed help has a row for it. `TestHelpWidth`: 80. `TestFlagsAnywhere`: the 71 forms. `TestCommandsInDocs`: each usage line is in design section 10. `TestExplainListsMembers`: row 7 with no flag, with `--member ""` and with `--member=` | T1, T5, T6 |
| W2 | Errors that name the next step and the names that exist | `internal/project`, `locking`, `session`, `resolve`, `sources`, `library`, their tests; `commands.go`; design sections 7.2, 7.4, `docs/25-tool-sources.md` | `TestErrorsNameTheNextStep`: the full text of rows 3 (3 texts), 8, 9 (5 contents), 10 (equal and other versions), 12, 13, 14, 24 and 25, 16 cases. `TestNamesInErrors`: row 15 with an empty list, one name and more | T3, T5 |
| W3 | A team by its name | `internal/resolve/team.go`, its test; design section 10 | `TestTeamByName`: the 24 forms of section 4, rows 16 and 17 | T5 |
| W4 | `init`, and the next command | `cmd/agent-team/init.go` (new), `commands.go`, `internal/project/project.go` (writes the file), the tests; design sections 7.2 and 10 | `TestInit`: each row of section 3 but the kill, with the real git, and each file before and after; also a subfolder with `GIT_DIR` set, two runs at one time, a lock file that is a link, and a `.gitignore` of the user, which keeps its lines. `TestFirstSteps`: from an empty repository, `init`, then only what `Next:` says, up to a built session whose last line names `start` with its folder. `TestNextStep`: both streams of `lock` and `build` | T2, T5 |
| W5 | `stop` ends with 0 when `hc` accepted the stop | `internal/teamcore/stop.go`, its test; `docs/40-orchestrator.md`, section 5.2 | `TestStopOnNoProc`: an `hc` that accepts the stop, and one that does not | T6 |
| W6 | A quick start, a guide and a glossary | `README.md`, `docs/05-overview.md`, `docs/07-user-guide.md`, `docs/08-glossary.md` (new), the readers of section 9, `B-246.md` to `done/`, the index | `TestQuickStart`: section 6, with one bad block for each thing that it refuses. `TestGlossaryIsLinked` | T4 |

## 9. The dependents

The five searches of the brief ran on the start tip: 1 the usage line and the rule for flags (9 hits), 2 the
messages (48), 3 "core library" (51), 4 `agent-team build` (17), 5 the item and `init` (8, one of them from
`e4a691f6`). A number after a file is its count of hits.

| Search | Files | Decision |
|---|---|---|
| 1 | `cmd/agent-team/commands.go` 3, `cmd/agent-team/main.go` 2, `cmd/agent-team/taskcleanup_test.go` 2 | change: rows 1, 3 and 4 |
| 1 | `cmd/agent-team/main_test.go` 1, `docs/80-development/plans/2026-12-23-backport-g4b-plan.md` 1 | keep: the first words of the usage line stay; an old plan |
| 2 | `cmd/agent-team/commands.go` 1, `cmd/agent-team/main.go` 1, `cmd/agent-team/main_test.go` 6, `cmd/agent-team/taskcheck_test.go` 1, `internal/project/project.go` 2, `internal/project/project_test.go` 2, `internal/session/session.go` 4, `internal/session/session_test.go` 4, `internal/locking/errors.go` 3, `internal/locking/sources.go` 1, `README.md` 1 | change: rows 1, 8, 10, 12 to 15. In `main_test.go`, `unknown command` stays as the first line |
| 2 | `internal/project/lock.go` 4 | change: `:51`, `:57`. Keep `:32`, the text of a nil error, and `:71`, a comment on a source |
| 2 | `internal/locking/locking_test.go` 2, `internal/locking/sources_test.go` 3 | change: `:219`; `:50`, `:662`. Keep `:336`, the warning for a library, and `:737`, the name of a case |
| 2 | `docs/20-config-generator.md` 3 | change: `:351`. Keep `:368` (a declaration) and `:1309` (a team) |
| 2 | `docs/80-development/backlog/B-246.md` 2, `internal/locking/locking.go` 1, `internal/resolve/sources_test.go` 2, `internal/resolve/team_test.go` 1, `docs/25-tool-sources.md` 1, `docs/80-development/backlog/B-021.md` 1, `docs/90-decisions/0002-core-tools.md` 1, `docs/90-decisions/0018-review-rules-in-core.md` 1 | keep: the item; the warning for a library at a branch; names of cases; the last four have another subject or are the record of their time |
| 3 | `README.md` 2 | change: "built-in library" |
| 3 | `internal/library/core.go` 8, `internal/library/library.go` 3 | change the messages of row 28 and the comment `library.go:63`. Keep the other comments |
| 3 | `cmd/agent-team/commands.go` 1, `cmd/agent-team/main.go` 1, `internal/library/ref.go` 1, `internal/locking/errors.go` 1, `internal/locking/locking.go` 5, `internal/locking/sources.go` 3, `internal/project/lock.go` 7, `internal/resolve/capability.go` 5, `internal/resolve/env.go` 6, `internal/resolve/tasktemplates.go` 1, `internal/session/manifest.go` 1, `internal/sources/spec.go` 1, `internal/testutil/sourcecore.go` 2, `internal/version/version.go` 1, `library/embed.go` 2 | keep: comments, and CQ-3 is for texts that a user sees |
| 4 | `README.md` 4 | change: the first text, the table and the steps leave the README. Keep `:448`, about the sources |
| 4 | `docs/20-config-generator.md` 3 | change: the row of the table. Keep the other two: `build` prints its path as before |
| 4 | `.claude/rules/docs.md` 1, `docs/35-member-messages.md` 1, `docs/40-orchestrator.md` 2, `docs/80-development/backlog/B-119.md` 1, `docs/80-development/backlog/B-122.md` 1, `docs/80-development/backlog/B-246.md` 1, `docs/90-decisions/0014-member-messages.md` 1, `docs/95-roadmap.md` 1, `internal/integration/integration_test.go` 1 | keep: they say what `build` writes, which does not change |
| 5 | `docs/80-development/40-backlog.md` 2, `docs/80-development/backlog/B-246.md` 3 | change: W6 closes the item and writes the index |
| 5 | `docs/80-development/backlog/B-247.md` 3 | keep: they say what is not in that item, and where the lost keys were found |

| Other dependents | Decision |
|---|---|
| More hits on the branch of `start` and `stop` (the five searches, and "cannot confirm"): `cmd/agent-team/commands.go:66`, `cmd/agent-team/taskcheck_test.go:260`, `:261`, the readers of row 23 | change |
| There: `cmd/agent-team/teamcommands_test.go:104` compares with `synopsis` | change: it takes the function for the usage line |
| There: `internal/claude/guard_herdr_test.go:46`; the plan of that branch (`:690`, `:1023`, `:1146`), `backlog/done/B-041.md` | keep: a case with `agent-team build` that the guard judges; records of their time |
| Tests that read the README: `internal/resolve/ownpersonas_test.go`, `internal/taskfile/pages_test.go`, `TestPagesGiveTaskCheck`, `TestCommandsInDocs` | change: the first reads the guide. The others drop the README: it has no command table any more |
| `TestReadmeNamesTestedCodegraph` | keep: the prerequisites stay |
| Links to "Protocols" of the README: `docs/30-team-workflow.md:1312`, `docs/90-decisions/0051-recorded-design-reasons.md:125` | change: to the guide |
| "The flags come before the folder": `docs/20-config-generator.md:2470`; ADR 0037, its line 167 | change; the ADR gets the note in its status line |
| The prompts and `scripts/check-commit.sh`, which run `task check`, `task cleanup`, `validate`, `explain` | keep: the exit code and stdout of these calls do not change |

## 10. Points that need a design of their own

- `agent-team start` with no folder, to build and start the default team. Until then, a user keeps `$dir`.
- `task check` with the templates of the project of the task folder. Until then, only its help says it.
- An error for text after `{}` in `project.yaml`, which is lost today (section 3): point 8 of `B-247`.

## Self-check

| Item (section 13.2) | Result |
|---|---|
| Each rule has one home | Flags, usage and help: the table of section 1. The behavior: design section 10. `init`: design section 7.2. The reasons: ADR 0054. The words: the glossary |
| Each task has a criterion and a test that fails first | The table of section 8. W5 changes a test that is there. The blocks of the quick start that a test cannot run are in section 6 |
| Each count is computed, not typed | `plancheck.py` compares the help with the output of the model, runs the five searches and compares the count of each file with section 9, and checks the 18, 24 and 71 cases, the length of the plan and of its lines (`plancheck.out`) |
| Each changed file and its dependents are listed | Sections 5, 8 and 9. No file below `library/` changes, so the lock file of this project stays |

The attack list, question a (a bad input with no message): `parse` ends its look at the first `--`. A flag
after it is an argument, so `task cleanup D -- --apply` gives `unexpected argument "--apply"` in the model. In
the program of today, `task check` with a name that is no task file ends with an error for that name. Nothing
ran on macOS, and no `hc` and no `claude` ran.
