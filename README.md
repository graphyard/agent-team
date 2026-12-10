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
| `agent-team lock` | Resolves new or changed library refs (and a changed core) to commits, checks `requires:`, and writes `agent-team.lock`. It also pins each new or changed tool source to its version in `project.yaml`, or else to the version that agent-team was tested with. Locked entries that did not change are kept. |
| `agent-team update [name...]` | Moves the named libraries and tool sources (all if none) to their newest versions, writes the lock file, then validates every team. Prints one line for each tool source that moved, for example `codegraph v1.6.7 → v1.6.8`. |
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

## Project layout

```text
<project>/.agent-team/
  project.yaml            # libraries to use, default team
  agent-team.lock         # generated: exact commit for each library
  personas/ teams/ fragments/ capabilities/ plugins/   # project layer
  sessions/               # generated output
  state/                  # generated: tool state for each team
```

Add `.agent-team/sessions/` and `.agent-team/state/` to the `.gitignore` of
the project.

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
