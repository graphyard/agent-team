# agent-team

Start a team of coding agents in [herdr](https://github.com/ogulcancelik/herdr).
Each agent runs in its own pane in a new herdr workspace. Claude Code is the
only provider today. The provider layer exists so that other agents (Codex,
Gemini, OpenCode, ...) can be added later.

## Requirements

- [herdr](https://herdr.dev/docs/install/) 0.9 or later
- `jq`
- The CLI for each provider in your team (for example `claude`)

## Usage

Run these commands from inside herdr, in the project the team works on:

```bash
bin/agent-team doctor          # check that the tools are installed
bin/agent-team up              # start teams/default.team in $PWD
bin/agent-team up --team mine --cwd ~/src/project --label project
```

`up` creates a workspace, splits one pane for each agent, and starts each
agent with `herdr agent start`. You can then talk to an agent by name, for
example `herdr agent prompt reviewer "Review the current diff" --wait`.

## Teams

A team file is in `teams/<name>.team`. Each line names one agent:

```text
<name> <provider> [agent args...]
```

- `name` must match `[a-z][a-z0-9_-]{0,31}` and be unique in the herdr server.
- `provider` is a file in `providers/`, without `.sh`.
- Extra arguments go to the agent CLI, for example `reviewer claude --model opus`.

## Providers

A provider is a shell file in `providers/` that sets three variables:

| Variable        | Meaning                                          |
|-----------------|--------------------------------------------------|
| `PROVIDER_KIND` | herdr agent kind for `herdr agent start --kind`  |
| `PROVIDER_CLI`  | executable that must be on `PATH`                |
| `PROVIDER_ARGS` | default arguments for the agent CLI (bash array) |

To add a provider, copy `providers/claude.sh` and change the values. The
herdr CLI reference lists the supported kinds.

## Agent control of herdr

To let agents start and prompt each other, install the herdr skill:

```bash
npx skills add herdrdev/herdr --skill herdr -g
```
