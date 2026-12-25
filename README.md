# agent-team

agent-team sets up and runs a team of coding agents on
[herdr](https://github.com/ogulcancelik/herdr) v2.

## Quick start

You need the programs of [Prerequisites](#prerequisites) and a Claude subscription. [Install](#install)
agent-team, and go to the root of your git repository. A task needs a remote with a commit on its default
branch: the work starts from that commit, and lands with a push. Then set up the project and build the default team:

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

Start the team, and open the terminal of the lead:

```bash
agent-team start "$dir"
agent-team hc "$dir" -- attach lead
```

Type your first task there and press Enter, for example `Add a --version flag to the command line.` The lead asks
you its questions in the same terminal. Press ctrl+\ to detach. The team goes on, and the `attach` line opens the
terminal again.

Stop the team when the work is done:

```bash
agent-team stop "$dir"
```

The [user guide](docs/07-user-guide.md) has each step in detail and [a small
task](docs/07-user-guide.md#a-small-task). The [glossary](docs/08-glossary.md) explains the words.
`agent-team help` lists the commands, and [Commands](docs/20-config-generator.md#10-commands) has their
design.

## How it works

A team is built from personas in libraries (git repositories), a project layer
and an optional session file. `agent-team build` writes a session folder with
the herdr config, one launch script for each member and `manifest.json`. Claude
Code is the only provider today. The design is in
[docs/20-config-generator.md](docs/20-config-generator.md).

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
- `jq`. The steps that make a codegraph index, that restart one member and that
  use the herdr app need it.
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

## Third-party code

The `agent-team` binary holds no third-party code. The core tools come from
tool sources, which the built-in library declares in `library/library.yaml`.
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
