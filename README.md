# agent-team

agent-team generates the configuration for a team of coding agents that runs
on [herdr](https://github.com/ogulcancelik/herdr) v2. A team is built from
personas in libraries (git repositories), a project layer and an optional
session file. `agent-team build` writes a session folder with the herdr
config, one launch script for each member and `manifest.json`. Claude Code is
the only provider today.

The design is in [docs/20-config-generator.md](docs/20-config-generator.md).

## Install

```bash
go install ./cmd/agent-team
```

## Commands

Run the commands from inside the project, or from a folder below it.

| Command | What it does |
|---|---|
| `agent-team lock` | Resolves new or changed library refs (and a changed core) to commits, checks `requires:`, and writes `agent-team.lock`. It also pins each new or changed tool source to its version in `project.yaml`, or else to the version that agent-team was tested with. Locked entries that did not change are kept. Prints a line when a tool source goes back to an older version, for example `codegraph v1.6.9 → v1.6.8 (tested version)`. |
| `agent-team update [name...]` | Moves the named libraries and tool sources (all if none) to their newest versions, validates every team, then writes the lock file. If a team fails, the lock file does not change. Prints one line for each tool source that moved, for example `codegraph v1.6.7 → v1.6.8`. |
| `agent-team fetch` | Checks that the lock file is current, puts each locked commit in the cache, and prepares each locked tool source |
| `agent-team validate [--team T]` | Merges and checks the schema without writing a session |
| `agent-team build [--team T] [--session-file F] [--id ID]` | Fetches, writes the session folder and prints its path |
| `agent-team explain [--team T] --member M` | Prints the merged persona, then the files that contributed to it |
| `agent-team version` | Prints the version |

Libraries are cached in `~/.cache/agent-team/libs/`. A commit that is in the
cache needs no network access. A build never fetches a ref that is not in the
lock file. Run `update` to move a locked library, or `lock` after you change
`project.yaml`.

`build` also prepares the tool sources of the lock in the same cache:
`sources/` holds the prepared copies, `releases/` the unpacked release
archives, and `downloads/` the downloaded archives. The first build
downloads codegraph, so it needs network access.

## Run a team under herdr

agent-team does not start the team. Start it with `hc`, the herdr v2
command. Each team runs in its own herdr core, so it does not touch your
default core or your herdr config.

1. Build the session and keep its path:

   ```bash
   dir=$(agent-team build --team core:teams/default)
   ```

2. Define a shell function that runs `hc` against a private core and the
   herdr config of the session. Use a new `HC_SESSION` value for each team
   that runs at the same time:

   ```bash
   team() {
     HC_SESSION=agent-team-default \
     XDG_CONFIG_HOME="$dir/herdr/config" \
     XDG_STATE_HOME="$dir/herdr/state" \
     hc "$@"
   }
   ```

   Do not export these variables in your shell: `git` and `gh` then read the
   wrong config. Plain `hc` keeps using your default core.

3. Start the core, then start each member with its arguments from
   `herdr/members.json`:

   ```bash
   team server start
   while read -r args; do
     mapfile -t a < <(jq -r '.[]' <<<"$args")
     team run --bg "${a[@]}"
   done < <(jq -c '.members[].args' "$dir/herdr/members.json")
   ```

4. The first time, each member asks whether you trust the project folder,
   and waits until you answer. Claude Code saves your answer. The team work
   folder asks nothing: the build gives it in the member's settings
   ([ADR 0016](docs/90-decisions/0016-extra-folders-in-settings.md)).
   Attach to each member that waits and accept the prompt before you
   `send` to it: a `send` into a prompt presses keys there. Then watch or
   talk to a member:

   ```bash
   team ls
   team attach lead      # ctrl+\ detaches
   team send lead "Review the open changes."
   ```

   In a team with `messages`, such as the core team `default`, the members
   hand off briefs, reports, reviews and verdicts to each other by message
   ([Messages between members](docs/35-member-messages.md)). You talk to
   the lead. You do not pass a brief or a report from one member to
   another.

   Do not press ctrl+c twice in a member: it ends Claude. If your terminal
   takes ctrl+\, close the terminal tab or window to detach; the member
   keeps running in the core. `team read lead` shows the screen of a
   member without an attach.

   Each member runs in the `manual` permission mode. It asks you before
   each edit outside its allow rules and before each shell command, except
   the read-only commands that Claude Code knows, such as `ls` and `cd`,
   and the read-only git commands (`git status`, `git log`, `git diff`,
   `git show`, `git rev-parse`, `git worktree list`), in the member's
   working folders. These run without a question only in their plain
   form, so each member, also the lead, runs git without `-C`. Commands
   that change something, such as `git fetch`, `git worktree add` and
   `git push`, ask. The developer edits files in
   the task worktrees and writes its report without a question; an edit
   of another file, also in the main checkout, asks. To change the mode of each
   member, add a project patch, for example
   `.agent-team/personas/claude.yaml` with the two lines
   `patches: core:personas/claude` and `permission_mode: auto`.

   Members do not load your user `CLAUDE.md`. Put rules that the team must
   follow in the project `CLAUDE.md`.

5. Stop the team. Run `team server stop` last, because `team get` and
   `team server status` start a stopped core again.

   ```bash
   for name in $(jq -r '.members[].name' "$dir/herdr/members.json"); do
     team kill "$name"
   done
   team server stop
   ```

Each member needs `claude` on `PATH`. The core tools also need `python3`.
Use git 2.38 or later: the launch script sets `safe.bareRepository=explicit`,
which older git ignores.
codegraph comes from the cache, and it needs a `.codegraph/` index in the
project (`codegraph init`).

## Project layout

```text
<project>/.agent-team/
  project.yaml            # libraries to use, default team
  agent-team.lock         # generated: exact commit for each library
  personas/ teams/ fragments/ capabilities/ plugins/   # project layer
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

agent-team changes the TokenEconomizer copy with one patch,
[library/patches/tokeneconomizer/toolprune-off.patch](library/patches/tokeneconomizer/toolprune-off.patch):
`te toolprune apply` and `te toolprune restore` refuse when tool pruning is
off. It also leaves out the `toolprune` and `untool` slash commands of
TokenEconomizer, and the `.github/` folder of plain-english. Each prepared
copy keeps the licence files of its repository.

## Development

See [CLAUDE.md](CLAUDE.md) for the build, lint and test commands.
