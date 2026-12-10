# ADR 0002: Core tools

- Status: Accepted
- Date: 2026-12-09
- Amends: [ADR 0001](0001-claude-isolation-for-team-members.md) (MCP servers
  of capabilities)

## Decision

Every generated agent gets the plain-english and TokenEconomizer plugins and
the codegraph MCP server, from the core library. TokenEconomizer state is
separate for each team. These are decisions of the owner, made on
2026-12-09.

The capability format grows so that a capability can give these tools:

- `mcp_servers` changes from a list of names to a map of server name to
  `{command, args, env}`. `command` is required. The servers go into
  `claude/mcp.json`. The flags stay `--mcp-config` and
  `--strict-mcp-config`.
- Two capabilities that define the same server name with different settings
  fail the build. The error names both capabilities.
- `env` adds variables to the launch script. `{{...}}` variables are filled
  in, also in the `command`, `args` and `env` of the MCP servers. A
  persona's `env` wins over a capability's. Neither can set
  `DISABLE_AUTOUPDATER` or `CLAUDE_CODE_DISABLE_AUTO_MEMORY`: a capability
  `env` that sets one fails the build, and a persona value for one is
  replaced by the fixed value.
- Two capabilities of one member that set the same `env` variable to
  different values fail the build. The error names both capabilities.
- `tools.allow` and `tools.deny` merge into the lists of the persona: the
  union, sorted. This also sorts the lists of a persona without
  capabilities. An `mcp__<server>__<tool>` rule is valid when a capability
  of the persona defines `<server>` or the broker does. A bad rule of a
  capability names the capability file.
- A capability with no mapping for the provider of the persona is valid
  when it has `mcp_servers`, `env` or `tools`. These keys do not depend on
  the provider. A capability with none of them and no mapping fails the
  build, as before.
- `manifest.json` and `agent-team explain` show the effective configuration
  of each member: the tool rules, env and MCP servers as the member gets
  them from its persona and its capabilities together.

The core library copies the two plugins at fixed commits and ships three
capabilities, `plain-english`, `tokeneconomizer` and `codegraph`. The core
`base` persona lists all three. A project layer can remove one.

TokenEconomizer keeps its state in the session folder. Its tool pruning is
off.

This ADR amends ADR 0001 in one point. ADR 0001 says that the live test must
show no MCP server. A member now has exactly the MCP servers of its
capabilities, and the live test expects exactly those servers. The rest of
ADR 0001 holds: user plugins, user skills, user MCP servers, the built-in
plugins and auto memory stay out.

## Rejected alternatives

- Fetch the plugins from GitHub at `lock` time: not offline, and it needs a
  new kind of library source for repositories that are not agent-team
  libraries.
- Share the user's `~/.tokeneconomizer`: the owner chose separate state.
- Load the user's installed plugins: breaks the isolation of section 3 of
  the design and ADR 0001.

## Rationale

The tools must be the same for each agent and each machine, so they come
from the core library and not from the user's setup. A copy at a fixed
commit works offline and gives the same bytes in each build. To update a
plugin, copy the new version and release agent-team.

A capability is the unit that a persona lists and a project layer can
remove. An MCP server, its environment and the tool rules that it needs
belong together, so one capability defines all of them. A conflict between
two server definitions, or two values of one variable, is a build error,
because a silent choice depends on the order of the capabilities and could
start the wrong program.

The approved `codegraph` capability has no provider mapping. It gives only
an MCP server and a tool rule, so it needs no `claude:` key.

The persona alone no longer tells what a member gets. The manifest and
`explain` show the effective values, so that a reader can see each tool
rule, variable and server without reading `launch`, `settings.json` and
`mcp.json`.

TokenEconomizer tool pruning writes deny rules into the repository's
`.claude/settings.local.json`, which the user's own sessions also read, so
it is off.

## Related

- [Configuration generator design](../20-config-generator.md), sections
  7.6, 8, 9.1, 9.2, 9.4 and 10
- [ADR 0001](0001-claude-isolation-for-team-members.md): Claude isolation for
  team members
