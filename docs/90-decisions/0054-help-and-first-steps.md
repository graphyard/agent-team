# ADR 0054: Help, a first step and the next step on the command line

- Status: Accepted
- Date: 2026-12-25
- Amends: [ADR 0037](0037-task-file-templates.md) (a flag after the task folder),
  [ADR 0049](0049-merge-gate-in-core.md) (the restart of a member),
  [ADR 0053](0053-start-and-stop.md) (the exit code of `stop` with no `/proc`)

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
- **The quick start gives the first task in the terminal of the lead**, which `attach` opens after `start`. The
  lead asks its questions there in any case.
- **The user restarts one member** with the steps in [A small task](../07-user-guide.md#a-small-task). They run
  the member with its arguments from `members.json`, because `agent-team start` uses the same ones. `jq` quotes
  the arguments and the shell reads them into an array, so an argument with a blank stays one argument, in bash
  and in zsh. The lead still cannot restart a member.

## Rejected alternatives

| Rejected | Reason |
|---|---|
| A framework for the command line | A new dependency for one table and one loop |
| Help texts next to the flags, in a second list | The two differ after the first change that forgets one |
| `init` in a subfolder writes to the root, or makes a project there | A write to a place that the user did not name |
| `init <folder>` | `init` works in the current folder, as the other commands do. One way to name the place is enough |
| `init` follows a link | A write to a place that the user did not name. A lock file that is a link would become a file. A user with such a layout makes the files by hand, one time |
| `init` replaces a folder or a file of another kind that has the name of one of its paths | It can hold work of the user |
| `init` removes `project.yaml` when `lock` fails | The file is good, and most often only the network is missing. The next run needs only the lock |
| `init` in a folder outside a git repository | The members work in git worktrees, and a task lands with a push. So a team outside a repository can do no task |
| `init` below another project prints only a note | Each command there would use another project from then on. This also holds when the project file above is not valid |
| `init` also renews an old lock file | A new built-in library is accepted only by `lock`, as a step that the user chooses |
| `{}` as the first content of `project.yaml` | A key that a user adds below it is lost with no message |
| `--team default` always means the built-in team | A project with a team of this name gets another team than today |
| The built-in library wins over an extension library | The user sees no sign that the other team was meant |
| The next command on stdout | `dir=$(agent-team build)` gets two lines |
| The program ignores the signal of a pipe that nobody reads | `lock` ended this way before. After `build`, the session is complete and its path is on stdout, so little is won |
| A flag only before the arguments | A user who adds a flag at the end gets an error for a command whose meaning is clear |
| A flag also after `--` | `hc` has flags of its own, and a file name can start with a dash |
| `explain` with no `--member` stays an error | No command listed the members, so a user had to know a name before the first call |
| `explain --member ""` lists the members too | A script with an empty variable gets another output and no error |
| "Core library" in the texts for a user | "Core" is also the herdr core of a team, which the same user starts and stops |
| The first task with `agent-team hc "$dir" -- send lead` | `send` can fail right after `start` (`B-265`) |
| The first task with `agent-team start --task <file>` | A new user has no task file yet |
| An error cuts its list of names at a limit | A cut list can hide the wanted name |
| A table of the commands in the README | `agent-team help` and [Commands](../20-config-generator.md#10-commands) have both the commands and their meaning. One line names the two |
| `stop` with no `/proc` exits 1 | On macOS each stop is a failure for a caller, also a good one |
| The rename of `core:` | Each project file and lock file has it |

## Rationale

A new user had no way to the first session but the README: the help was an error, and no command made the
project file. A person reads the end of an error first, so the next step stands there. The warning of `stop`
says what was not checked, and a caller that must know it reads stderr.

## Related

- [User guide](../07-user-guide.md), [Glossary](../08-glossary.md)
- [Commands](../20-config-generator.md#10-commands), [Project files](../20-config-generator.md#72-project-files)
- [Plan of this change](../80-development/plans/2026-12-24-cli-first-steps-plan.md)

## Notes

- 2026-12-25: The steps to restart one member with their amendment of ADR 0049, and the rejected rows on the limit of a list and on a table of the commands, came after the landing: they were decided with this change and not recorded, by commit `11c68d64` ("Give the ADRs and the start probes their missing records").
- 2026-12-25: The reason against a first task with `send` is gone: `start` now waits until a member accepts a message, by [ADR 0056](0056-ready-accepts-a-message.md). The quick start stays as it is, for the other reason in "Decision": the lead asks its questions in its terminal.
