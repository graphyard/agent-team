# agent-team

<!-- PROPOSAL. Written for the state after landing A of S2a1.
     [S2a1-A] / [S2a1-B] / [S2a1-C] = needs that landing of the start-stop task.
     [not built] = no plan has it yet. Remove the marks when the code lands. -->

agent-team runs a team of coding agents in your git repository. You give
a task to one agent, the lead. The lead plans the work, gives it to a
developer, and has reviewers check it before the change lands.

Each agent is a **member** with a fixed role, model and set of rules (a
**persona**). The members run in Claude Code, in terminals that
[herdr](https://github.com/ogulcancelik/herdr) v2 manages. Claude Code is
the only provider today.

**What works today:** agent-team builds the configuration of a team, and
starts and stops the team **[S2a1-A]**. You talk to the lead in its
terminal. There is no status view yet, and no command that sets up a
project.

## Quick start

Do [the quick start](docs/quickstart.md) for each step with its output and
its failures. The short form, in bash, in the root of your project:

```bash
echo '{}' > .agent-team/project.yaml       # after: mkdir -p .agent-team
agent-team lock                            # pin the versions; needs the network
dir=$(agent-team build)                    # write the session folder
claude setup-token                         # one time: a token for the members
read -rs CLAUDE_CODE_OAUTH_TOKEN && export CLAUDE_CODE_OAUTH_TOKEN
agent-team start "$dir"                    # [S2a1-A]
agent-team hc "$dir" -- attach lead        # [S2a1-A] talk to the lead; ctrl+\ detaches
agent-team stop "$dir"                     # [S2a1-A]
```

## Prerequisites

- Linux or macOS. On macOS, `stop` cannot confirm that the team ended.
- Go 1.27, to install agent-team.
- git 2.38 or later.
- `hc`, the command of herdr v2.
- `claude`, the Claude Code command, and a Claude subscription.
- `python3`. The tools of the members need it.
- `jq`. Only the step that makes the code index uses it.
- bash 3.2 or later.

- `codegraph` on `PATH`. The `codegraph` shell commands of the members
  use it ([Core tools](docs/20-config-generator.md#77-core-tools)).

agent-team downloads the other member tools itself
([Third-party code](#third-party-code)).

## Install

```bash
git clone https://github.com/graphyard/agent-team.git
cd agent-team
go install ./cmd/agent-team
```

`go install` puts the binary in `$GOBIN`, or in `$(go env GOPATH)/bin`.
Make sure that this folder is on your `PATH`. The members run
`agent-team` too, so a binary in another place is not sufficient.

The repository is private and has no tags. To install by module path, set
`GOPRIVATE=github.com/graphyard/agent-team` first.

## Words

| Word | Meaning |
|---|---|
| project | Your git repository, with a `.agent-team/` folder |
| persona | The role, model, tools and rules of one agent |
| member | One agent of a team. It runs one persona. |
| lead | The member that you talk to |
| library | A git repository that holds personas and teams |
| built-in library | The library inside the `agent-team` binary. Its references start with `core:`. |
| session folder | The folder that `build` writes. It holds the configuration of one team start. |
| work folder | A folder outside the repository where the members keep task files and git worktrees |
| landing | A reviewed change that the lead puts on your default branch |

## Commands

Run each command in the project, or in a folder below it.
`agent-team help` shows this list **[not built]**.

| Command | What it does |
|---|---|
| `agent-team lock` | Pins each library and tool to an exact version. Writes `agent-team.lock`. |
| `agent-team update [name...]` | Moves the named libraries and tools (or all) to their newest versions. Checks each team first. |
| `agent-team fetch` | Downloads what the lock file pins. `build` does this too. |
| `agent-team validate [--team T]` | Checks a team. Writes nothing in the project. |
| `agent-team explain [--team T] --member M` | Prints the full configuration of one member, and the files that it comes from |
| `agent-team build [--team T] [--session-file F] [--id ID]` | Writes a session folder and prints its path |
| `agent-team start [--task FILE] [--hc-prefix P] <session>` | **[S2a1-A]** Starts the team of a session folder. Returns when each member is ready. |
| `agent-team hc <session> -- <args>` | **[S2a1-A]** Runs one `hc` command on the team, for example `attach`, `send`, `read`, `ls` |
| `agent-team hc --print-env <session>` | **[S2a1-A]** Prints the environment of the team for `eval` |
| `agent-team stop [--keep] <session>` | **[S2a1-A]** Stops the team. **[S2a1-B]** Removes the session folder, unless `--keep` is given. |
| `agent-team task check [--landing] <task folder> [<file>...]` | Checks the task files of the team. The lead runs it. |
| `agent-team version` | Prints the version |

Without `--team`, a command uses `default_team` of `project.yaml`, or else
`core:teams/default`. Put each flag before `<session>`.

`<session>` is the path that `build` printed. Exit codes: 0 is success,
1 is a failure or a refusal, 2 is a wrong command line. `hc` gives the
code of `hc`.

## Run a team

### 1. Set up the project

The project needs `.agent-team/project.yaml`. The smallest content is
`{}`. An empty file fails. Then run `agent-team lock`.

Run `lock` again in these cases:

- You changed `project.yaml`.
- A command tells you to, for example with `core changed` after an
  upgrade of agent-team.

The first `lock` on a computer needs network access. Commit
`project.yaml` and `agent-team.lock`. agent-team writes
`.agent-team/.gitignore` for the generated folders.

### 2. Build

```bash
dir=$(agent-team build)
```

The members search code with codegraph. If the project has no
`.codegraph/` index, make one, and add `.codegraph/` to `.gitignore`:

```bash
"$(jq -r '.mcpServers.codegraph.command' "$dir/machines/local/lead/claude/mcp.json")" init
```

codegraph collects anonymous usage data by default. Its `telemetry off`
command turns that off for your user
([Core tools](docs/20-config-generator.md#77-core-tools)).

### 3. Start **[S2a1-A]**

Make a token for the members one time, then start the team:

```bash
claude setup-token                 # prints a token that is valid for one year
read -rs CLAUDE_CODE_OAUTH_TOKEN   # paste the token; it does not show
export CLAUDE_CODE_OAUTH_TOKEN
agent-team start "$dir"
```

- **Why a token.** The members do not use your Claude config or your
  login. Each session has a Claude config of its own.
- **Keep the token like a password.** Do not put it in a file of a
  repository. Each new shell needs it.
- **`start` does not check the token.** A wrong or expired token shows in
  the first turn of a member.
- **Another login stops `start`.** If your shell or the project settings
  have `ANTHROPIC_API_KEY` or another login, `start` refuses and names
  it. Run `env -u ANTHROPIC_API_KEY agent-team start "$dir"`.
- **`start` answers no dialog.** If a member shows a dialog, `start`
  prints the member and its screen, and fails. The team still runs.
  Attach to the member and answer, or stop the team.
- With `--task <file>`, the lead gets the text of the file as its first
  message.

The team runs in a herdr core of its own. It does not touch your default
core or your herdr config.

### 4. Work with the team **[S2a1-A]**

```bash
agent-team hc "$dir" -- send lead "Review the open changes."
agent-team hc "$dir" -- attach lead    # ctrl+\ detaches
agent-team hc "$dir" -- read lead      # show the screen, no attach
agent-team hc "$dir" -- ls             # list the members
```

You talk to the lead. Do not pass a brief or a report from one member to
another: the members send these to each other
([Messages between members](docs/35-member-messages.md)).

What to expect from the lead:

1. At the start of a task, it asks you its open questions in one batch.
2. It then decides open points itself, and records each decision.
3. It asks you again only for a change of safety or scope, or for input
   that only you have.
4. Before a landing, it shows you its decisions and the open findings,
   and waits for your answer.

The task files and git worktrees are in the work folder,
`~/.local/share/agent-team/work/<project name and hash>/<team name>/`
([Team workflow](docs/30-team-workflow.md#5-the-work-folder)).

Do not press ctrl+c two times in a member: it ends Claude. If your
terminal takes ctrl+\, close the terminal tab to detach.

Members do not load your user `CLAUDE.md`. Put rules for the team in the
`CLAUDE.md` of the project.

### 5. Stop **[S2a1-A]**

If a herdr app window of the team is open, close it first.

```bash
agent-team stop "$dir"
```

Run `stop` from a terminal that is not a pane of the team. The
transcripts stay in `.agent-team/state/<team>/claude/<session id>/`.
Remove that folder when you do not need them.

**[S2a1-B]** `stop` removes the session folder. Use `--keep` to keep it.

### Watch the team in the herdr app

**[S2a1-C]** `agent-team start --app "$dir"` opens one window for all
your teams. Run it again to open a closed window, or to add a running
team.

Until landing C, start the app with the environment of the team, in a
subshell:

```bash
apphome=$(mktemp -d /tmp/herdr-app.XXXXXX)
(eval "$(agent-team hc --print-env "$dir")"; HERDR_APP_HOME="$apphome" herdr-app)
```

Do not `eval` these lines in your own shell: `git` and `gh` then read
the wrong config. The steps that show each member in the window are in
[docs/40-orchestrator.md](docs/40-orchestrator.md).

## Change the team

To change a persona or a team, add a file in the project layer
(`.agent-team/personas/`, `.agent-team/teams/`). Then stop the team,
build again, and start the new session.

| Aim | Where |
|---|---|
| See what a member gets | `agent-team explain --member lead` |
| Add or remove a member | A team patch, for example `.agent-team/teams/default.yaml` with `patches: core:teams/default` ([Team](docs/20-config-generator.md#74-team)) |
| Change a model or a rule of a persona | A persona patch ([Persona](docs/20-config-generator.md#73-persona)) |
| Change a review limit, or write your own reviewer or lead | [Protocols](docs/20-config-generator.md#79-protocols) |
| Use personas of another repository | `libraries:` in `project.yaml` ([Project files](docs/20-config-generator.md#72-project-files)) |

## Safety

Each member runs in the `auto` permission mode of Claude Code. It does
not ask you before an edit or a shell command.

- Each persona has deny rules. For example, a developer cannot edit a
  file in the main checkout with a file tool.
- A hook, the guard, refuses some other actions: an edit of a Claude
  config folder, git in a folder that the member may not use, and some
  commands that destroy work.
- **These rules are a guard and not a security boundary.** A shell
  command can still write a file that the file tools cannot
  ([ADR 0035](docs/90-decisions/0035-auto-mode-and-named-deny-rules.md)).
- The members get the environment of the shell that runs `start`, with
  the token. Start the team from a shell that holds no secret that the
  team does not need.

To make each member ask before each change, use the `manual` mode: add
`.agent-team/personas/claude.yaml` with the two lines
`patches: core:personas/claude` and `permission_mode: manual`
([The guard and the member boundary](docs/20-config-generator.md#the-guard-and-the-member-boundary)).

## Project layout

```text
<project>/.agent-team/
  project.yaml       # you write it: libraries, default team
  agent-team.lock    # generated: exact versions. Commit it.
  personas/ teams/ fragments/ protocols/ capabilities/ plugins/ task-templates/   # your changes
  .gitignore         # generated
  sessions/          # generated: one folder for each build
  state/             # generated: tool state and transcripts of each team
```

Downloads are in `<user cache>/agent-team/`: `~/.cache` on Linux,
`~/Library/Caches` on macOS. A build never downloads a version that is
not in the lock file.

## Third-party code

The `agent-team` binary holds no third-party code. `lock` and `build`
download these tool sources into the cache
([docs/25-tool-sources.md](docs/25-tool-sources.md)):

| Source | Repository | Licence |
|---|---|---|
| plain-english | `github.com/b1rdmania/claude-plain-english-skill` | MIT, Copyright (c) 2025-2026 b1rdmania; it includes `AminBlg/SimpleEnglish`, MIT, Copyright (c) 2026 AminBlg |
| tokeneconomizer | `github.com/microsoft/TokenEconomizer` | MIT, Copyright (c) 2026 Microsoft |
| codegraph | `github.com/colbymchenry/codegraph` | MIT. The archive also holds a Node.js runtime and npm packages, each with its own licence. |
| superpowers | `github.com/obra/superpowers` | MIT, Copyright (c) 2025 Jesse Vincent |

What agent-team takes from each source, and the one patch, are in
[docs/25-tool-sources.md](docs/25-tool-sources.md). Each copy keeps the
licence files of its repository.

## More

- [Overview](docs/05-overview.md): the aims and the document map.
- [Configuration generator](docs/20-config-generator.md): each file format.
- [Team workflow](docs/30-team-workflow.md): how the team works on a task.
- [CLAUDE.md](CLAUDE.md): the build, lint and test commands.
