# agent-team

agent-team generates the configuration for a team of coding agents that runs
on [herdr](https://github.com/ogulcancelik/herdr) v2. A team is built from
personas in libraries (git repositories), a project layer and an optional
session file. `agent-team build` writes a session folder with the herdr
config, one launch script for each member and `manifest.json`. Claude Code is
the only provider today.

The design is in [docs/20-config-generator.md](docs/20-config-generator.md).

## Prerequisites

- Go 1.27.
- git 2.38 or later. The launch script of each member sets
  `safe.bareRepository=explicit`, which older git ignores.
- `hc`, the command of herdr v2.
- `claude`, the Claude Code command, on `PATH`. Each member needs it.
- `agent-team`, on `PATH`, in a version that has `agent-team task check`
  ([Install](#install)). The team lead runs that command on the task files.
- `codegraph`, on `PATH`. The `codegraph` commands of members use it. They
  are checked with the version that agent-team was tested with, `v1.6.7`
  ([Core tools](docs/20-config-generator.md#77-core-tools)).
- `jq`. The steps that make a codegraph index and that use the herdr app need it.
- `python3`. The core tools need it.
- bash. The steps run in bash 3.2 or later.

## Install

Clone the repository, then install from the clone:

```bash
git clone https://github.com/graphyard/agent-team.git
cd agent-team
go install ./cmd/agent-team
```

Without a clone, you can install by the module path:

```bash
go install github.com/graphyard/agent-team/cmd/agent-team@latest
```

This form needs read access to the repository. Today the repository is
private and has no tags. For a private repository, set
`GOPRIVATE=github.com/graphyard/agent-team`, so that `go` does not use the
public module proxy and checksum database for it (`go help private`).

`go install` puts the binary in `$GOBIN`. If `GOBIN` is not set, it puts the
binary in the `bin` folder of `go env GOPATH`. Make sure that this folder is
on your `PATH`.

## Commands

Run the commands from inside the project, or from a folder below it.

| Command | What it does |
|---|---|
| `agent-team init` | Writes `.agent-team/project.yaml` in the root of a git repository, and does what `lock` does |
| `agent-team lock` | Resolves new or changed library refs (and a changed core) to commits, checks `requires:`, and writes `agent-team.lock`. It also pins each new or changed tool source to its version in `project.yaml`, or else to the version that agent-team was tested with. Locked entries that did not change are kept. Prints a line when a tool source goes back to an older version, for example `codegraph v1.6.9 → v1.6.8 (tested version)`. |
| `agent-team update [<name>...]` | Moves the named libraries and tool sources (all if none) to their newest versions, validates every team, then writes the lock file. If a team fails, the lock file does not change. Prints one line for each tool source that moved, for example `codegraph v1.6.7 → v1.6.8`. |
| `agent-team fetch` | Checks that the lock file is current, puts each locked commit in the cache, and prepares each locked tool source |
| `agent-team validate [--team T]` | Merges and checks the schema without writing a session |
| `agent-team build [--team T] [--session-file F] [--id ID]` | Fetches, writes the session folder and prints its path |
| `agent-team explain [--team T] [--member M]` | Without `--member`, prints the name of each member of the team. With it, prints the merged persona, then the files that contributed to it |
| `agent-team start [--task F] [--hc-prefix P] <session>` | Starts the herdr core and the members of a session, and returns when each member is ready. The hub gets the text of the file `F` |
| `agent-team stop [<session>]` | Ends the team and its core. The session folder stays |
| `agent-team status [<session>]` | Prints the state of each member, and the screen of each one that waits |
| `agent-team hc [--print-env] [<session>] [-- <args>]` | Runs `hc` against the core of a session, or prints its environment |
| `agent-team task check [--landing] <task folder> [<file>...]` | Checks the task files of a task folder (`task-brief.md`, `findings.md`, `status.md`, `log.md`, and each brief, report, review and verdict) against the task file templates and the rules for the files of the lead, and prints each problem. With `--landing`, it checks only `findings.md` and `status.md`, and refuses a finding that is not ready for a landing. Exit 1 if there is a problem |
| `agent-team task cleanup [--apply] [--keep-branch] <task folder>` | Prints what the cleanup of a finished task removes, and why it may go. With `--apply`, it copies the task files to `archive/` of the work folder, and removes the task folder, its worktrees and its branch. It removes nothing that has no copy in the archive, at the remote or by a rebuild. `--keep-branch` keeps a branch that did not land. Exit 1 if it refuses |
| `agent-team help [<command>]` | Prints the list of the commands, or the help of one command |
| `agent-team version` | Prints the version |

Libraries are cached in `<user cache>/agent-team/libs/`. `<user cache>` is
`$XDG_CACHE_HOME`, or `~/.cache` when it is not set, on Linux, and
`~/Library/Caches` on macOS. A commit that is in the cache needs no network
access. A build never fetches a ref that is not in the lock file. Run
`update` to move a locked library.

`build` also prepares the tool sources of the lock in the same cache:
`sources/` holds the prepared copies, `releases/` the unpacked release
archives, and `downloads/` the downloaded archives. The first `lock`
or `build` on a computer downloads codegraph, so it needs network access.

## Run a team under herdr

Each team runs in its own herdr core, so it does not touch your default core
or your herdr config. Run these steps in bash, from the root of the project.

1. Set up the project. It needs a `.agent-team/project.yaml`. The smallest
   file is one line, and the core library needs no entry in it:

   ```yaml
   {}
   ```

   An empty file fails. Then run `agent-team lock` in the project. It writes
   `.agent-team/agent-team.lock` and needs network access the first time.
   Run it again in these cases:

   - you changed the libraries or the `sources` pins in `project.yaml`;
   - a command fails and says to run it, for example with `the
     built-in library changed` after an upgrade of agent-team.

   The members of a team share a work folder outside the repository,
   `<data home>/agent-team/work/<home id>/<team name>/`. `<data home>` is
   `$XDG_DATA_HOME`, as the build sees it, or `~/.local/share` when that
   variable is not set or is not an absolute path. `<home id>` is the name of
   the project folder and a short hash of its path. The work folder holds one
   folder for each task, with the briefs, reports, reviews, log and git
   worktrees of the task
   ([Team workflow](docs/30-team-workflow.md#5-the-work-folder)). The lead
   runs `agent-team task cleanup` when the task ends. The command keeps a copy of
   each file in `archive/` of the work folder, and removes the task folder, its
   worktrees and its branch. It refuses when something has no copy. In
   `project.yaml`, the list `rebuilt_files` names the files that git ignores and
   that a rebuild makes again, for example `bin/`.

2. Build the session and keep its path:

   ```bash
   dir=$(agent-team build --team core:teams/default)
   ```

   A project layer can patch a core team, for example to add members.
   `--team core:teams/default` takes these patches too.

   The members search code with codegraph, which needs a `.codegraph/` index
   in the project. If the project has none, make one with the cached
   codegraph. codegraph collects anonymous usage data by default, and its
   `telemetry off` command turns that off for each codegraph of your user
   (the setting is in `~/.codegraph/`). Which codegraph the members run, and
   their usage data, are in
   [Core tools](docs/20-config-generator.md#77-core-tools). The MCP
   configuration of each member names the cached binary:

   ```bash
   "$(jq -r '.mcpServers.codegraph.command' "$dir/machines/local/lead/claude/mcp.json")" init
   ```

   Add `.codegraph/` to the `.gitignore` of the project, because Git shows the
   folder as untracked without it, and a worktree with a copy of the index is
   then not clean.

3. Make a token for the members, one time, with your Claude subscription. Then start the team:

   ```bash
   claude setup-token                 # prints a token that lives for one year
   read -rs CLAUDE_CODE_OAUTH_TOKEN   # paste the token: it does not show
   export CLAUDE_CODE_OAUTH_TOKEN
   agent-team start "$dir"
   ```

   Keep the token like a password, and in no file of a repository. Each new
   shell needs it. The members need it also when you are logged in: each
   session has a Claude config of its own, and that has no login. `start`,
   `stop` and `status` print `<token>` in its place. `agent-team hc` prints
   what `hc` prints, also a token that a screen shows. `start` does
   not check the token: a wrong or expired one shows at the first turn of a
   member. `start` refuses when the project settings have another login, such
   as an API key, and names it.

   The command returns when each member is ready. The members get only listed
   variables, such as `PATH` and `HOME`, and `start` prints their names. When
   they need another one, such as `SSH_AUTH_SOCK` for a fetch, a push or a task
   cleanup with a remote over SSH, add its name to
   [`pass_env`](docs/20-config-generator.md#72-project-files) in
   `.agent-team/project.yaml` and build again. With `--task <file>`, the hub of
   the team (`messages.hub`, here `lead`) gets the text of the file as its first
   message.

   The members do not use your Claude config. Each session has one of its own,
   which trusts the working folders of the build, so no trust prompt comes for
   them. `start` answers no dialog: it prints the member and its screen, and
   fails. The core still runs. Attach to the member and answer, or stop the
   team.

4. See the team, attach to a member (ctrl+\ detaches), or send it a message.
   In a folder of the project, `status`, `hc` and `stop` find the team that
   runs. When more than one runs, name the session folder:
   `agent-team status "$dir"`.

   ```bash
   agent-team status
   agent-team hc -- attach lead
   agent-team hc -- send lead "Review the open changes."
   ```

   In a team with `messages`, such as the core team `default`, the members
   hand off briefs, reports and reviews to each other by message
   ([Messages between members](docs/35-member-messages.md)). You talk to
   the lead. You do not pass a brief or a report from one member to
   another.

   Do not press ctrl+c twice in a member: it ends Claude. If your terminal
   takes ctrl+\, close the terminal tab or window to detach; the member
   keeps running in the core. `agent-team hc -- read lead` shows the
   screen of a member without an attach.

   Each member runs in the `auto` permission mode. In this mode Claude Code
   enforces the deny rules of each persona and does not enforce its allow
   rules. So each persona denies the paths that its prompt forbids and that
   a pattern can name: for example, the developer and the reviewers cannot
   edit a file in the main checkout, the developer cannot edit a brief or a
   review, and no member can edit your `~/.claude/` folder or your shell
   start files. The lead has no main checkout rule for now. A
   member that tries one of these edits with a file tool is refused. A hook,
   the guard, also refuses the edit of your Claude config folder
   and of those of the sessions, git in a folder that the member may not use, and some commands that
   destroy work
   ([the guard and the member boundary](docs/20-config-generator.md#the-guard-and-the-member-boundary)). These deny rules are a
   guard, not a security boundary: a shell command can still write a file
   that the file tools cannot
   ([ADR 0035](docs/90-decisions/0035-auto-mode-and-named-deny-rules.md)).
   The guard also refuses a member that reads the environment of a process or
   a login file, writes a git config, or runs `hc`. A script that a member
   runs can still do each of these.
   Each member runs git without `-C`, and the lead too.

   To run each member in the `manual` mode, add a project patch, for
   example `.agent-team/personas/claude.yaml` with the two lines
   `patches: core:personas/claude` and `permission_mode: manual`. In the
   `manual` mode, a member asks you before each edit outside its allow rules
   and before each shell command, except the read-only commands that Claude
   Code knows, such as `ls` and `cd`, and the read-only git commands
   (`git status`, `git log`, `git diff`, `git show`, `git rev-parse`,
   `git worktree list`), in the member's working folders. These run without
   a question only in their plain form. Commands that change something, such
   as `git fetch`, `git worktree add` and `git push`, ask. The developer
   edits files in the task worktrees and writes its report without a
   question; an edit of another file, also in the main checkout, asks.

   A member that asks waits until you answer. Answer in its pane, after
   `agent-team hc -- attach <member>`, or in the [herdr app](#watch-the-team-in-the-herdr-app).
   For example, in the `manual` mode, for a shell command that reaches a
   folder outside the project, the dialog has these options:

   1. `Yes`
   2. `Yes, and always allow access to <folder> from this project`
   3. `Yes, and switch to auto mode`
   4. `No`

   `Yes, and always allow access to <folder> from this project` saves a rule
   for the project, so each member of the project gets it, not only the
   member that asked. `Yes, and switch to auto mode` moves that member to the
   `auto` mode, which is the default of the core team.

   Members do not load your user `CLAUDE.md`. Put rules that the team must
   follow in the project `CLAUDE.md`.

5. Stop the team. Close the window of the herdr app first: an open window
   starts the core again, and then `stop` fails and says so.

   ```bash
   agent-team stop
   ```

   To change a persona, stop the team, build again and start the new session.
   The transcripts stay in `.agent-team/state/<team>/claude/<session id>/`.
   Remove that folder when you do not need them.

### Watch the team in the herdr app

The herdr app shows the team when it runs with the environment of the team
core. It also needs its own folder, `HERDR_APP_HOME`. The app
opens a Unix socket in that folder, and the path of the socket must be shorter
than about 108 bytes, so a folder in the session folder is too long. `mktemp`
makes a short folder that only you can read. Define a function, and
start the app:

```bash
apphome=$(mktemp -d /tmp/herdr-app.XXXXXX)
app() (
  eval "$(agent-team hc --print-env "$dir")"
  HERDR_APP_HOME="$apphome" herdr-app "$@"
)
app &
```

Run the `app` commands in the same shell. Another `mktemp` makes another
folder, and `app do` then does not find the window.

The folder holds the whole home of the app, about 9 MB, and it stays after
the app quits. To keep the settings of the app, set `apphome` to the same
folder at the next start. Else you can delete the folder after the app quits.
A system can clear `/tmp` at a restart, so a kept folder can be gone.

The window shows a member only when the member has the label
`herdr.space=<space id>`. Make a space on the project folder, then label each
member:

```bash
space=$(app do space.new --name agent-team --folder "$PWD" | jq -r .space)
while read -r name; do
  agent-team hc "$dir" -- label "$name" "herdr.space=$space"
done < <(jq -r '.members[].name' "$dir/herdr/members.json")
```

`agent-team hc "$dir" -- get <member>` shows the label, and `ls` does not. The
new space also opens a shell terminal.

`app do space.close --id "$space" --confirmed true` closes the space and ends
its terminals. Do not close a space that has members in it.

## Protocols

A protocol is one contract between the members of a team, such as the brief
and the report, the review round, or the merge verdict. Its file `protocols/<name>.md` has one
section for each role of the contract. A persona takes a role when its prompt
includes the section of that role. When a role needs another role, `build`
fails for a team with no member that takes it.

The core personas include their roles. A reviewer persona of your project
that does not extend the core reviewer includes its role of each protocol
itself. Without them, the persona does not get the rules for its review file,
for the review of a plan, and for a change that no test can run:

```yaml
# .agent-team/personas/security-reviewer.yaml
extends: core:personas/claude
model: {name: opus, effort: high}
prompt: |
  Review the change for security defects.

  {{include "core:protocols/review-round.md#reviewer"}}

  {{include "core:protocols/task-design.md#reviewer"}}

  {{include "core:protocols/red-run-exception.md#reviewer"}}
```

A persona that writes a report, a review or a verdict lists design choices. When
it does not extend a core persona with that rule, include the rule too:
`{{include "core:fragments/recorded-reasons.md"}}`. For a reviewer, include
`core:fragments/design-quality.md`, which holds that rule, and
`core:fragments/review-rubric.md`, which ranks a finding.

The review round has limits: the lead takes the open findings to you after 3
rounds of a reviewer for the plan, or 3 rounds for the code. To change a
limit, add the file `.agent-team/protocols/review-round.md`:

```markdown
---
limits: {code_rounds: 5}
---
```

[Protocols](docs/20-config-generator.md#79-protocols) has the file format and
the rules of the merge.

The default team has an adversarial reviewer. The lead lands a task only after its
`merge` verdict on the whole task branch. After 2 `no merge` verdicts in a row, the
lead asks you before each further one. To change the number, set
`limits: {no_merge_verdicts: 3}` in `.agent-team/protocols/merge-verdict.md`. To
work without this member, take it away in `.agent-team/teams/default.yaml`:

```yaml
patches: core:teams/default
members:
  adversarial-reviewer: null
```

A review of the whole task branch is then the check before a landing.

At the start of a task, the lead asks you the open questions of the design in one
batch. After that, it decides each open point itself and writes the decision in
`log.md`. It asks you again only when a decision changes the safety or the scope of
the task or an earlier decision of yours, when only you can give the input, or when
another rule tells it to ask. Before a landing, it gives you the list of its decisions
and of the P2 findings.

If your project has its own lead persona that does not extend `core:personas/lead`,
`build` can fail with an error that has the text `needs a member with the role lead`.
Include the section `lead` of each core protocol in that persona:

```yaml
# .agent-team/personas/my-lead.yaml
extends: core:personas/claude
prompt: |
  Lead the team.

  {{include "core:protocols/brief-report.md#lead"}}

  {{include "core:protocols/task-design.md#lead"}}

  {{include "core:protocols/review-round.md#lead"}}

  {{include "core:protocols/merge-verdict.md#lead"}}

  {{include "core:protocols/red-run-exception.md#lead"}}
```

These sections name each other. So include all of them also when the team has no
adversarial reviewer or no reviewer.

## Project layout

```text
<project>/.agent-team/
  project.yaml            # libraries to use, default team
  agent-team.lock         # generated: exact commit for each library
  personas/ teams/ fragments/ protocols/ capabilities/ plugins/ task-templates/   # project layer
  .gitignore              # generated: ignores sessions/ and state/
  sessions/               # generated output
  state/                  # generated: tool state for each team
```

`agent-team lock`, `update` and `build` write `.agent-team/.gitignore`, so
that git ignores `sessions/` and `state/`. If the file exists, agent-team
adds only the entries that are missing, after a comment line.

## Third-party code

The `agent-team` binary holds no third-party code. The core tools come from
tool sources, which the core library declares in `library/library.yaml`.
`agent-team lock` records the version of each source in `agent-team.lock`,
and `agent-team fetch` and `agent-team build` put it in the cache. The
design is in [docs/25-tool-sources.md](docs/25-tool-sources.md).

| Source | Repository | Kind | Licence |
|---|---|---|---|
| plain-english | `github.com/b1rdmania/claude-plain-english-skill` | git, tagged releases | MIT, Copyright (c) 2025-2026 b1rdmania; it includes `AminBlg/SimpleEnglish`, MIT, Copyright (c) 2026 AminBlg |
| tokeneconomizer | `github.com/microsoft/TokenEconomizer` | git, default branch | MIT, Copyright (c) 2026 Microsoft |
| codegraph | `github.com/colbymchenry/codegraph` | release archive for each platform | MIT. The archive also holds a Node.js runtime and npm packages, each with its own licence. |
| superpowers | `github.com/obra/superpowers` | git, tagged releases | MIT, Copyright (c) 2025 Jesse Vincent |

agent-team takes three skills of superpowers (`test-driven-development`,
`systematic-debugging` and `verification-before-completion`), its plugin
manifest files and its license, and no hook.

agent-team changes the TokenEconomizer copy with one patch,
[library/patches/tokeneconomizer/toolprune-off.patch](library/patches/tokeneconomizer/toolprune-off.patch):
`te toolprune apply` and `te toolprune restore` refuse when tool pruning is
off. It also leaves out the `toolprune` and `untool` slash commands of
TokenEconomizer, and the `.github/` folder of plain-english. Each prepared
copy keeps the licence files of its repository.

## Development

See [CLAUDE.md](CLAUDE.md) for the build, lint and test commands.
