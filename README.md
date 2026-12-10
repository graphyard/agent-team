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
| `agent-team lock` | Resolves new or changed library refs (and a changed core) to commits, checks `requires:`, and writes `agent-team.lock`. Locked entries that did not change are kept. |
| `agent-team update [name...]` | Re-resolves the named libraries (all if none), writes the lock file, then validates every team |
| `agent-team fetch` | Makes sure each locked commit is in the cache |
| `agent-team validate [--team T]` | Merges and checks the schema without writing a session |
| `agent-team build [--team T] [--session-file F] [--id ID]` | Fetches, writes the session folder and prints its path |
| `agent-team explain [--team T] --member M` | Prints the merged persona, then the files that contributed to it |
| `agent-team version` | Prints the version |

Libraries are cached in `~/.cache/agent-team/libs/`. A commit that is in the
cache needs no network access. A build never fetches a ref that is not in the
lock file. Run `update` to move a locked library, or `lock` after you change
`project.yaml`.

## Project layout

```text
<project>/.agent-team/
  project.yaml            # libraries to use, default team
  agent-team.lock         # generated: exact commit for each library
  personas/ teams/ fragments/ capabilities/ plugins/   # project layer
  sessions/               # generated output
```

Add `.agent-team/sessions/` to the `.gitignore` of the project.

## Development

See [CLAUDE.md](CLAUDE.md) for the build, lint and test commands.
